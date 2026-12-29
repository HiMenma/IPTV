package relay

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func localClient() *http.Client {
	return &http.Client{Transport: &http.Transport{}}
}

func readBody(t *testing.T, resp *http.Response, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(data)
}

func TestWrapForwardsUserAgentAcceptAndRange(t *testing.T) {
	var mu sync.Mutex
	var gotPath, gotQuery, gotUA, gotAccept, gotRange, gotReferer, gotCookie string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		gotRange = r.Header.Get("Range")
		gotReferer = r.Header.Get("Referer")
		gotCookie = r.Header.Get("Cookie")
		mu.Unlock()
		if r.Header.Get("Range") == "bytes=10-19" {
			w.Header().Set("Content-Range", "bytes 10-19/100")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte("0123456789"))
			return
		}
		_, _ = w.Write([]byte("full"))
	}))
	defer upstream.Close()

	srv, err := New("CustomUA/1.0")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()

	wrapped := srv.Wrap(upstream.URL + "/seg.ts?token=abc")
	if !strings.HasPrefix(wrapped, "http://127.0.0.1:") {
		t.Fatalf("wrapped URL is not loopback: %q", wrapped)
	}
	req, _ := http.NewRequest(http.MethodGet, wrapped, nil)
	req.Header.Set("Range", "bytes=10-19")
	resp, err := localClient().Do(req)
	body := readBody(t, resp, err)
	if resp.StatusCode != http.StatusPartialContent || body != "0123456789" {
		t.Fatalf("status=%d body=%q", resp.StatusCode, body)
	}
	if resp.Header.Get("Content-Range") != "bytes 10-19/100" {
		t.Fatalf("Content-Range not forwarded: %q", resp.Header.Get("Content-Range"))
	}
	mu.Lock()
	defer mu.Unlock()
	if gotPath != "/seg.ts" || gotQuery != "token=abc" {
		t.Fatalf("upstream got %s?%s", gotPath, gotQuery)
	}
	if gotUA != "CustomUA/1.0" {
		t.Fatalf("upstream User-Agent = %q", gotUA)
	}
	if gotAccept != "*/*" {
		t.Fatalf("upstream Accept = %q", gotAccept)
	}
	if gotRange != "bytes=10-19" {
		t.Fatalf("upstream Range = %q", gotRange)
	}
	if gotReferer != "" || gotCookie != "" {
		t.Fatalf("unexpected optional headers: Referer=%q Cookie=%q", gotReferer, gotCookie)
	}
}

func TestManifestRewriteRoutesVariantSegmentsAndKeys(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]string{} // path -> User-Agent
	record := func(r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("User-Agent")
		mu.Unlock()
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record(r)
		switch r.URL.Path {
		case "/dir/master.m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = w.Write([]byte("#EXTM3U\n" +
				"#EXT-X-VERSION:3\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=800000\n" +
				"low/index.m3u8\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"a\",NAME=\"en\",URI=\"audio/en.m3u8\"\n"))
		case "/dir/low/index.m3u8":
			_, _ = w.Write([]byte("#EXTM3U\n" +
				"#EXT-X-TARGETDURATION:4\n" +
				"#EXT-X-KEY:METHOD=AES-128,URI=\"/keys/k.bin\"\n" +
				"#EXT-X-MAP:URI=\"init.mp4\"\n" +
				"#EXTINF:4.0,\n" +
				"seg1.ts?part=1\n"))
		case "/dir/audio/en.m3u8":
			_, _ = w.Write([]byte("#EXTM3U\n#EXTINF:2.0,\na.ts\n"))
		case "/keys/k.bin":
			_, _ = w.Write([]byte("KEY"))
		case "/dir/low/init.mp4":
			_, _ = w.Write([]byte("INIT"))
		case "/dir/low/seg1.ts":
			if r.URL.RawQuery != "part=1" {
				t.Errorf("segment query = %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte("SEGMENT"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	srv, err := New("RelayUA/2.0")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()
	client := localClient()

	master := fetch(t, client, srv.Wrap(upstream.URL+"/dir/master.m3u8"))
	if strings.Contains(master, "\nlow/index.m3u8") {
		t.Fatalf("variant URI was not rewritten:\n%s", master)
	}
	if !strings.Contains(master, srv.BaseURL()) {
		t.Fatalf("manifest has no relay URLs:\n%s", master)
	}
	variantLine := manifestURIs(master)[0]
	variant := fetch(t, client, variantLine)
	if strings.Contains(variant, "\nseg1.ts") || !strings.Contains(variant, srv.BaseURL()) {
		t.Fatalf("variant manifest not rewritten:\n%s", variant)
	}
	segments := manifestURIs(variant)
	if len(segments) != 1 {
		t.Fatalf("expected one segment URI line, got %v", segments)
	}
	if body := fetch(t, client, segments[0]); body != "SEGMENT" {
		t.Fatalf("segment body = %q", body)
	}
	attrs := uriAttrValues(variant)
	if len(attrs) != 2 {
		t.Fatalf("expected key and map URI attributes, got %v\n%s", attrs, variant)
	}
	if body := fetch(t, client, attrs[0]); body != "KEY" {
		t.Fatalf("key body = %q", body)
	}
	if body := fetch(t, client, attrs[1]); body != "INIT" {
		t.Fatalf("map body = %q", body)
	}
	// The audio rendition URI from an attribute of the master playlist.
	masterAttrs := uriAttrValues(master)
	if len(masterAttrs) != 1 {
		t.Fatalf("expected audio URI attribute, got %v", masterAttrs)
	}
	audio := fetch(t, client, masterAttrs[0])
	if !strings.Contains(audio, srv.BaseURL()) {
		t.Fatalf("audio manifest not rewritten:\n%s", audio)
	}

	mu.Lock()
	defer mu.Unlock()
	wantPaths := []string{"/dir/master.m3u8", "/dir/low/index.m3u8", "/dir/audio/en.m3u8", "/keys/k.bin", "/dir/low/init.mp4", "/dir/low/seg1.ts"}
	for _, p := range wantPaths {
		if ua := seen[p]; ua != "RelayUA/2.0" {
			t.Errorf("upstream %s User-Agent = %q", p, ua)
		}
	}
}

func TestManifestRelativeURIsResolveAgainstRedirectTarget(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]string{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("User-Agent")
		mu.Unlock()
		switch r.URL.Path {
		case "/start.m3u8":
			http.Redirect(w, r, "/final/live.m3u8", http.StatusFound)
		case "/final/live.m3u8":
			_, _ = w.Write([]byte("#EXTM3U\n#EXTINF:1,\nseg.ts\n"))
		case "/final/seg.ts":
			_, _ = w.Write([]byte("DATA"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	srv, err := New("RedirectUA/3.0")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()
	client := localClient()
	manifest := fetch(t, client, srv.Wrap(upstream.URL+"/start.m3u8"))
	uris := manifestURIs(manifest)
	if len(uris) != 1 {
		t.Fatalf("expected one segment URI, got %v\n%s", uris, manifest)
	}
	if body := fetch(t, client, uris[0]); body != "DATA" {
		t.Fatalf("segment body = %q", body)
	}
	mu.Lock()
	defer mu.Unlock()
	if seen["/start.m3u8"] != "RedirectUA/3.0" || seen["/final/live.m3u8"] != "RedirectUA/3.0" || seen["/final/seg.ts"] != "RedirectUA/3.0" {
		t.Fatalf("User-Agent not applied across redirects: %v", seen)
	}
}

func TestUserAgentUpdateAndNormalization(t *testing.T) {
	if got := NormalizeUserAgent(""); got != DefaultUserAgent {
		t.Fatalf("empty normalized to %q", got)
	}
	if got := NormalizeUserAgent("  Agent/1\r\nX-Injected: yes  "); strings.ContainsAny(got, "\r\n") || got != "Agent/1X-Injected: yes" {
		t.Fatalf("normalized = %q", got)
	}
	if got := NormalizeUserAgent(strings.Repeat("a", MaxUserAgentLength+10)); len(got) != MaxUserAgentLength {
		t.Fatalf("length = %d", len(got))
	}

	var mu sync.Mutex
	var lastUA string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastUA = r.Header.Get("User-Agent")
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()
	srv, err := New("")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()
	client := localClient()
	fetch(t, client, srv.Wrap(upstream.URL+"/a.ts"))
	mu.Lock()
	first := lastUA
	mu.Unlock()
	if first != DefaultUserAgent {
		t.Fatalf("default User-Agent = %q", first)
	}
	srv.SetUserAgent("Updated/9.0")
	fetch(t, client, srv.Wrap(upstream.URL+"/b.ts"))
	mu.Lock()
	second := lastUA
	mu.Unlock()
	if second != "Updated/9.0" || srv.UserAgent() != "Updated/9.0" {
		t.Fatalf("updated User-Agent = %q", second)
	}
}

func TestRefererAndCookieForwardedAcrossManifestAndRedirects(t *testing.T) {
	type seenHeaders struct {
		ua, referer, cookie string
	}
	var mu sync.Mutex
	seen := map[string]seenHeaders{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = seenHeaders{
			ua:      r.Header.Get("User-Agent"),
			referer: r.Header.Get("Referer"),
			cookie:  r.Header.Get("Cookie"),
		}
		mu.Unlock()
		switch r.URL.Path {
		case "/start.m3u8":
			http.Redirect(w, r, "/final/live.m3u8", http.StatusFound)
		case "/final/live.m3u8":
			_, _ = w.Write([]byte("#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"k.bin\"\n#EXTINF:1,\nseg.ts\n"))
		case "/final/seg.ts":
			_, _ = w.Write([]byte("SEG"))
		case "/final/k.bin":
			_, _ = w.Write([]byte("KEY"))
		case "/plain.ts":
			_, _ = w.Write([]byte("PLAIN"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	want := seenHeaders{ua: "PlayUA/1.0", referer: "https://ref.example/watch?id=1", cookie: "sid=abc; theme=dark"}
	srv, err := NewWithHeaders(HeaderConfig{UserAgent: want.ua, Referer: want.referer, Cookie: want.cookie})
	if err != nil {
		t.Fatalf("NewWithHeaders: %v", err)
	}
	defer srv.Close()
	if got := srv.Headers(); got.UserAgent != want.ua || got.Referer != want.referer || got.Cookie != want.cookie {
		t.Fatalf("Headers() = %+v", got)
	}
	client := localClient()

	manifest := fetch(t, client, srv.Wrap(upstream.URL+"/start.m3u8"))
	if uris := manifestURIs(manifest); len(uris) != 1 {
		t.Fatalf("expected one segment URI, got %v\n%s", uris, manifest)
	} else if body := fetch(t, client, uris[0]); body != "SEG" {
		t.Fatalf("segment body = %q", body)
	}
	attrs := uriAttrValues(manifest)
	if len(attrs) != 1 {
		t.Fatalf("expected one key URI, got %v\n%s", attrs, manifest)
	}
	if body := fetch(t, client, attrs[0]); body != "KEY" {
		t.Fatalf("key body = %q", body)
	}

	mu.Lock()
	for _, path := range []string{"/start.m3u8", "/final/live.m3u8", "/final/seg.ts", "/final/k.bin"} {
		if got := seen[path]; got != want {
			t.Errorf("%s headers = %+v, want %+v", path, got, want)
		}
	}
	mu.Unlock()

	// Updating headers applies to subsequent requests; clearing Referer and
	// Cookie removes them from the upstream request.
	srv.SetHeaders(HeaderConfig{UserAgent: "PlayUA/2.0"})
	if body := fetch(t, client, srv.Wrap(upstream.URL+"/plain.ts")); body != "PLAIN" {
		t.Fatalf("plain body = %q", body)
	}
	mu.Lock()
	got := seen["/plain.ts"]
	mu.Unlock()
	if got.ua != "PlayUA/2.0" || got.referer != "" || got.cookie != "" {
		t.Fatalf("headers after SetHeaders = %+v", got)
	}
	if got := srv.Headers(); got.UserAgent != "PlayUA/2.0" || got.Referer != "" || got.Cookie != "" {
		t.Fatalf("Headers() after SetHeaders = %+v", got)
	}

	// SetUserAgent leaves Referer and Cookie untouched.
	srv.SetHeaders(HeaderConfig{UserAgent: "PlayUA/2.0", Referer: want.referer, Cookie: want.cookie})
	srv.SetUserAgent("PlayUA/3.0")
	if got := srv.Headers(); got.UserAgent != "PlayUA/3.0" || got.Referer != want.referer || got.Cookie != want.cookie {
		t.Fatalf("Headers() after SetUserAgent = %+v", got)
	}
}

func TestNormalizeRefererAndCookie(t *testing.T) {
	if got := NormalizeReferer(""); got != "" {
		t.Fatalf("empty Referer normalized to %q", got)
	}
	if got := NormalizeReferer("  https://ref.example/a\r\nb  "); strings.ContainsAny(got, "\r\n") || got != "https://ref.example/ab" {
		t.Fatalf("normalized Referer = %q", got)
	}
	if got := NormalizeReferer(strings.Repeat("r", MaxRefererLength+5)); len(got) != MaxRefererLength {
		t.Fatalf("Referer length = %d", len(got))
	}
	if got := NormalizeCookie(""); got != "" {
		t.Fatalf("empty Cookie normalized to %q", got)
	}
	if got := NormalizeCookie("  a=1; b=2\r\nX: y  "); strings.ContainsAny(got, "\r\n") || got != "a=1; b=2X: y" {
		t.Fatalf("normalized Cookie = %q", got)
	}
	if got := NormalizeCookie(strings.Repeat("c", MaxCookieLength+5)); len(got) != MaxCookieLength {
		t.Fatalf("Cookie length = %d", len(got))
	}

	srv, err := NewWithHeaders(HeaderConfig{UserAgent: "", Referer: "  https://r.example/  ", Cookie: " a=1 "})
	if err != nil {
		t.Fatalf("NewWithHeaders: %v", err)
	}
	defer srv.Close()
	if got := srv.Headers(); got.UserAgent != DefaultUserAgent || got.Referer != "https://r.example/" || got.Cookie != "a=1" {
		t.Fatalf("normalized Headers() = %+v", got)
	}
	plain, err := New("PlainUA/1.0")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer plain.Close()
	if got := plain.Headers(); got.UserAgent != "PlainUA/1.0" || got.Referer != "" || got.Cookie != "" {
		t.Fatalf("New Headers() = %+v", got)
	}
}

func TestWrapLeavesUnsupportedURLsAlone(t *testing.T) {
	srv, err := New("UA")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()
	for _, raw := range []string{"", "rtsp://example.com/live", "file:///tmp/a.mp4", "not a url"} {
		if got := srv.Wrap(raw); got != raw {
			t.Fatalf("Wrap(%q) = %q", raw, got)
		}
	}
	wrapped := srv.Wrap("http://example.com/a.m3u8")
	if !strings.HasSuffix(wrapped, "/a.m3u8") {
		t.Fatalf("wrapped HLS URL lost .m3u8 hint: %q", wrapped)
	}
	if again := srv.Wrap(wrapped); again != wrapped {
		t.Fatalf("already wrapped URL changed: %q -> %q", wrapped, again)
	}
	var nilSrv *Server
	if got := nilSrv.Wrap("http://example.com/a"); got != "http://example.com/a" {
		t.Fatalf("nil server Wrap = %q", got)
	}
}

func TestUpstreamFailureReturnsBadGateway(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	srv, err := New("UA")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()
	resp, err := localClient().Get(srv.Wrap("http://" + addr + "/video.ts"))
	if err != nil {
		t.Fatalf("relay request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusBadGateway || !strings.Contains(string(body), "Bad Gateway") {
		t.Fatalf("status=%d body=%q", resp.StatusCode, body)
	}
}

func fetch(t *testing.T, client *http.Client, rawURL string) string {
	t.Helper()
	resp, err := client.Get(rawURL)
	return readBody(t, resp, err)
}

// manifestURIs returns non-comment URI lines of a rewritten playlist.
func manifestURIs(manifest string) []string {
	var out []string
	for _, line := range strings.Split(manifest, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// uriAttrValues returns the URI attribute values in playlist tag lines.
func uriAttrValues(manifest string) []string {
	var out []string
	for _, line := range strings.Split(manifest, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if !strings.HasPrefix(line, "#") {
			continue
		}
		for _, m := range uriAttrPattern.FindAllStringSubmatch(line, -1) {
			if len(m) >= 3 {
				out = append(out, m[2])
			}
		}
	}
	return out
}

func TestWrapNameHintPreservesExtensionAndIgnoresSuffix(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dir/master.m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = w.Write([]byte("#EXTM3U\nseg1.ts\n"))
			return
		}
		_, _ = w.Write([]byte("SEG"))
	}))
	defer upstream.Close()
	srv, err := New("UA")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer srv.Close()

	m := srv.Wrap(upstream.URL + "/dir/master.m3u8?token=a/b")
	if !strings.HasSuffix(m, "/master.m3u8") {
		t.Fatalf("Wrap hint = %q, want .m3u8 suffix", m)
	}
	body := fetch(t, localClient(), m)
	if !strings.Contains(body, srv.BaseURL()) || !strings.Contains(body, "/seg1.ts") {
		t.Fatalf("manifest not rewritten with .ts hint: %q", body)
	}
	if got := fetch(t, localClient(), srv.Wrap(upstream.URL+"/seg.ts?x=1")); got != "SEG" {
		t.Fatalf("segment body = %q", got)
	}
	if got := nameHint("/a/b/c.m3u8"); got != "/c.m3u8" {
		t.Fatalf("nameHint = %q", got)
	}
	if got := nameHint("/"); got != "" {
		t.Fatalf("nameHint root = %q", got)
	}
	if got := nameHint("/a b%2F.m3u8"); strings.ContainsAny(got, " /") && strings.Count(got, "/") != 1 {
		t.Fatalf("nameHint unsafe chars = %q", got)
	}
}
