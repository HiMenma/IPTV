// Package relay runs a loopback HTTP proxy that sends playback requests with
// configurable User-Agent, Referer and Cookie headers.
//
// MyGo's ui.Video opens URLs through the system media framework and offers no
// API for custom HTTP headers. The relay fills that gap: video.OpenURL is
// given a localhost URL, the relay fetches the upstream resource with the
// configured headers, and streams non-playlist responses (media files, HLS
// segments, keys) straight through. HLS playlists are rewritten so every URI
// they reference (variant playlists, segments, keys, maps and other URI
// attributes) also points back through the relay with the same headers.
package relay

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent matches the header sent by the legacy Flutter player.
const DefaultUserAgent = "VLC/3.0.12 LibVLC/3.0.12"

// MaxUserAgentLength is the longest User-Agent value the UI accepts.
const MaxUserAgentLength = 512

// MaxRefererLength is the longest Referer value the UI accepts.
const MaxRefererLength = 2048

// MaxCookieLength is the longest Cookie value the UI accepts.
const MaxCookieLength = 8192

const maxManifestBytes = 16 << 20

var uriAttrPattern = regexp.MustCompile(`(?i)(^|[:,])URI="([^"]*)"`)

var hopHeaders = map[string]bool{
	"Connection":          true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"Te":                  true,
	"Trailer":             true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
}

// HeaderConfig is the set of headers sent with every upstream playback
// request. Empty Referer and Cookie mean the header is omitted.
type HeaderConfig struct {
	UserAgent string
	Referer   string
	Cookie    string
}

// Server is a running loopback relay. Create it with New or NewWithHeaders
// and stop it with Close.
type Server struct {
	httpServer *http.Server
	client     *http.Client
	baseURL    string
	pathPrefix string

	mu      sync.RWMutex
	headers HeaderConfig
}

// NormalizeUserAgent trims surrounding space and strips line breaks. An empty
// result falls back to DefaultUserAgent. It never returns a value that could
// break out of an HTTP header.
func NormalizeUserAgent(ua string) string {
	ua = stripHeaderBreaks(ua)
	if ua == "" {
		return DefaultUserAgent
	}
	if len(ua) > MaxUserAgentLength {
		ua = ua[:MaxUserAgentLength]
	}
	return ua
}

// NormalizeReferer trims surrounding space and strips line breaks. An empty
// result disables the Referer header.
func NormalizeReferer(ref string) string {
	ref = stripHeaderBreaks(ref)
	if len(ref) > MaxRefererLength {
		ref = ref[:MaxRefererLength]
	}
	return ref
}

// NormalizeCookie trims surrounding space and strips line breaks. An empty
// result disables the Cookie header.
func NormalizeCookie(cookie string) string {
	cookie = stripHeaderBreaks(cookie)
	if len(cookie) > MaxCookieLength {
		cookie = cookie[:MaxCookieLength]
	}
	return cookie
}

func stripHeaderBreaks(v string) string {
	v = strings.TrimSpace(v)
	return strings.NewReplacer("\r", "", "\n", "").Replace(v)
}

func normalizeHeaders(h HeaderConfig) HeaderConfig {
	return HeaderConfig{
		UserAgent: NormalizeUserAgent(h.UserAgent),
		Referer:   NormalizeReferer(h.Referer),
		Cookie:    NormalizeCookie(h.Cookie),
	}
}

// New starts a relay on an ephemeral loopback port. userAgent may be empty,
// in which case DefaultUserAgent is used. Referer and Cookie are not sent.
func New(userAgent string) (*Server, error) {
	return NewWithHeaders(HeaderConfig{UserAgent: userAgent})
}

// NewWithHeaders starts a relay on an ephemeral loopback port with the given
// headers applied to every upstream request.
func NewWithHeaders(headers HeaderConfig) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("relay: listen: %w", err)
	}
	token := make([]byte, 12)
	if _, err := rand.Read(token); err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("relay: token: %w", err)
	}

	s := &Server{
		headers:    normalizeHeaders(headers),
		pathPrefix: "/r/" + hex.EncodeToString(token) + "/",
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	s.client = &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("relay: stopped after 10 redirects")
			}
			s.applyHeaders(req)
			return nil
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc(s.pathPrefix, s.handle)
	s.httpServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	s.baseURL = "http://" + ln.Addr().String() + s.pathPrefix
	go func() { _ = s.httpServer.Serve(ln) }()
	return s, nil
}

// Close stops the relay and closes idle upstream connections.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.client.CloseIdleConnections()
	return s.httpServer.Close()
}

// BaseURL is the loopback prefix the relay listens on.
func (s *Server) BaseURL() string {
	if s == nil {
		return ""
	}
	return s.baseURL
}

// SetHeaders changes the headers sent on subsequent upstream requests.
func (s *Server) SetHeaders(headers HeaderConfig) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.headers = normalizeHeaders(headers)
	s.mu.Unlock()
}

// Headers returns the headers currently sent upstream.
func (s *Server) Headers() HeaderConfig {
	if s == nil {
		return HeaderConfig{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.headers
}

// SetUserAgent changes the User-Agent sent on subsequent upstream requests,
// leaving Referer and Cookie untouched.
func (s *Server) SetUserAgent(ua string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.headers.UserAgent = NormalizeUserAgent(ua)
	s.mu.Unlock()
}

// UserAgent returns the User-Agent currently sent upstream.
func (s *Server) UserAgent() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.headers.UserAgent
}

// Wrap returns the relay URL for raw. Only http and https URLs are wrapped;
// anything else (or an already wrapped URL) is returned unchanged.
//
// The upstream file name is appended after the encoded target so the URL
// still ends in extensions such as .m3u8. Android's NuPlayer (and some HTTP
// stack heuristics) pick HTTPLiveSource over GenericSource by the URL string
// rather than Content-Type, and would otherwise treat an opaque base64 URL
// as progressive download instead of HLS. handle() ignores this suffix.
func (s *Server) Wrap(raw string) string {
	if s == nil || raw == "" {
		return raw
	}
	if strings.HasPrefix(raw, s.baseURL) {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return raw
	}
	u.Fragment = ""
	return s.baseURL + base64.RawURLEncoding.EncodeToString([]byte(u.String())) + nameHint(u.Path)
}

// nameHint returns a "/<file>" suffix from an upstream URL path containing
// only safe URL characters, or "" when the path has no usable file name.
func nameHint(path string) string {
	base := path
	if i := strings.LastIndexByte(base, '/'); i >= 0 {
		base = base[i+1:]
	}
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	h := strings.Trim(b.String(), ".")
	if len(h) > 80 {
		h = h[len(h)-80:]
	}
	if h == "" {
		return ""
	}
	return "/" + h
}

func (s *Server) applyHeaders(req *http.Request) {
	s.mu.RLock()
	h := s.headers
	s.mu.RUnlock()
	req.Header.Set("User-Agent", h.UserAgent)
	req.Header.Set("Accept", "*/*")
	if h.Referer != "" {
		req.Header.Set("Referer", h.Referer)
	}
	if h.Cookie != "" {
		req.Header.Set("Cookie", h.Cookie)
	}
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, s.pathPrefix)
	// Ignore the optional file-name hint segment appended by Wrap.
	enc := rest
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		enc = rest[:i]
	}
	if enc == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		http.Error(w, "bad stream id", http.StatusBadRequest)
		return
	}
	target, err := url.Parse(string(raw))
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		http.Error(w, "bad stream url", http.StatusBadRequest)
		return
	}

	upstream, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		http.Error(w, "bad upstream request", http.StatusBadRequest)
		return
	}
	s.applyHeaders(upstream)
	if rng := r.Header.Get("Range"); rng != "" {
		upstream.Header.Set("Range", rng)
	}
	if ir := r.Header.Get("If-Range"); ir != "" {
		upstream.Header.Set("If-Range", ir)
	}

	resp, err := s.client.Do(upstream)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		http.Error(w, "Bad Gateway: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	br := bufio.NewReaderSize(resp.Body, 64*1024)
	prefix, _ := br.Peek(64)
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	path := strings.ToLower(target.Path)
	isManifest := strings.HasPrefix(stripBOM(prefix), "#EXTM3U") ||
		strings.Contains(ct, "mpegurl") ||
		strings.HasSuffix(path, ".m3u8") ||
		strings.HasSuffix(path, ".m3u")

	if isManifest {
		body, err := io.ReadAll(io.LimitReader(br, maxManifestBytes+1))
		if err != nil {
			if r.Context().Err() == nil {
				http.Error(w, "Bad Gateway: "+err.Error(), http.StatusBadGateway)
			}
			return
		}
		if len(body) > maxManifestBytes {
			http.Error(w, "Gateway Error: playlist too large", http.StatusBadGateway)
			return
		}
		rewritten := s.rewriteManifest(body, resp.Request.URL)
		copyResponseHeaders(w.Header(), resp.Header)
		w.Header().Set("Content-Length", strconv.Itoa(len(rewritten)))
		w.Header().Del("Content-Encoding")
		w.Header().Del("ETag")
		w.WriteHeader(resp.StatusCode)
		if r.Method != http.MethodHead {
			_, _ = w.Write(rewritten)
		}
		return
	}

	copyResponseHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	if r.Method == http.MethodHead {
		return
	}
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 64*1024)
	for {
		n, readErr := br.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			return
		}
	}
}

func copyResponseHeaders(dst, src http.Header) {
	for key, values := range src {
		canonical := http.CanonicalHeaderKey(key)
		if hopHeaders[canonical] {
			continue
		}
		for _, v := range values {
			dst.Add(key, v)
		}
	}
}

func stripBOM(b []byte) string {
	return strings.TrimPrefix(string(b), "\ufeff")
}

func (s *Server) rewriteManifest(body []byte, base *url.URL) []byte {
	text := strings.TrimPrefix(string(body), "\ufeff")
	lines := strings.Split(text, "\n")
	changed := false
	for i, raw := range lines {
		line := raw
		cr := ""
		if strings.HasSuffix(line, "\r") {
			line = strings.TrimSuffix(line, "\r")
			cr = "\r"
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			rewritten := uriAttrPattern.ReplaceAllStringFunc(line, func(m string) string {
				sub := uriAttrPattern.FindStringSubmatch(m)
				if len(sub) < 3 || sub[2] == "" {
					return m
				}
				orig := sub[2]
				if strings.HasPrefix(orig, "data:") || strings.HasPrefix(orig, "skd:") {
					return m
				}
				wrapped := s.rewriteRef(base, orig)
				if wrapped == orig {
					return m
				}
				changed = true
				return sub[1] + `URI="` + wrapped + `"`
			})
			lines[i] = rewritten + cr
			continue
		}
		wrapped := s.rewriteRef(base, trimmed)
		if wrapped != trimmed {
			changed = true
			lines[i] = wrapped + cr
		} else {
			lines[i] = line + cr
		}
	}
	if !changed {
		return []byte(text)
	}
	return []byte(strings.Join(lines, "\n"))
}

func (s *Server) rewriteRef(base *url.URL, ref string) string {
	u, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	abs := base.ResolveReference(u)
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return ref
	}
	abs.Fragment = ""
	return s.Wrap(abs.String())
}
