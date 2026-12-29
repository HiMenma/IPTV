// Package redact removes credentials from URLs and from error text before it
// is logged or shown to the user. It is a port of the legacy log redactor.
package redact

import (
	"net/url"
	"strings"
)

// sensitiveQueryKeys are query parameter names whose values are secret. Keys
// are compared after lowercasing.
var sensitiveQueryKeys = map[string]bool{
	"username": true,
	"user":     true,
	"password": true,
	"pass":     true,
	"passwd":   true,
	"pwd":      true,
	"token":    true,
	"auth":     true,
	"apikey":   true,
	"api_key":  true,
	"key":      true,
	"secret":   true,
	"mac":      true,
}

var secretPathPrefixes = map[string]bool{
	"live":   true,
	"movie":  true,
	"series": true,
}

// URL redacts credentials from a single URL: userinfo, sensitive query values
// and the username/password segments after /live/, /movie/ or /series/ when at
// least one more segment follows. Everything else keeps its original spelling.
// Redacting an already redacted URL returns it unchanged.
func URL(raw string) string {
	i := strings.Index(raw, "://")
	if i <= 0 {
		return raw
	}
	scheme := raw[:i]
	rest := raw[i+3:]

	fragment := ""
	if j := strings.IndexByte(rest, '#'); j >= 0 {
		fragment = rest[j:]
		rest = rest[:j]
	}
	query := ""
	if j := strings.IndexByte(rest, '?'); j >= 0 {
		query = rest[j:]
		rest = rest[:j]
	}

	authority := rest
	path := ""
	if j := strings.IndexByte(rest, '/'); j >= 0 {
		authority = rest[:j]
		path = rest[j:]
	}
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = "***" + authority[at:]
	}

	return scheme + "://" + authority + redactPath(path) + redactQuery(query) + fragment
}

func redactPath(path string) string {
	if path == "" {
		return path
	}
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		if !secretPathPrefixes[strings.ToLower(seg)] {
			continue
		}
		var nonEmpty []int
		for j := i + 1; j < len(segs); j++ {
			if segs[j] != "" {
				nonEmpty = append(nonEmpty, j)
			}
		}
		// A playlist URL has the user, the password and at least the stream
		// file after /live/. Two segments are left alone so ordinary paths
		// that happen to start with "live" are not mangled.
		if len(nonEmpty) >= 3 {
			segs[nonEmpty[0]] = "***"
			segs[nonEmpty[1]] = "***"
		}
		// Only the first stream prefix is meaningful in a URL.
		break
	}
	return strings.Join(segs, "/")
}

func redactQuery(query string) string {
	if query == "" {
		return query
	}
	prefix := ""
	q := query
	if strings.HasPrefix(q, "?") {
		prefix = "?"
		q = q[1:]
	}
	parts := strings.Split(q, "&")
	for i, part := range parts {
		eq := strings.IndexByte(part, '=')
		if eq <= 0 {
			continue
		}
		key := part[:eq]
		check := key
		if decoded, err := url.QueryUnescape(key); err == nil {
			check = decoded
		}
		if sensitiveQueryKeys[strings.ToLower(check)] {
			parts[i] = key + "=***"
		}
	}
	return prefix + strings.Join(parts, "&")
}

// Text redacts every URL embedded in free-form text, such as an exception
// message. The text around the URLs is kept as is.
func Text(s string) string {
	var b strings.Builder
	changed := false
	last := 0
	for i := 0; i < len(s); {
		start, sep := findURLStart(s, i)
		if start < 0 {
			break
		}
		end := sep + 3
		for end < len(s) && !isURLTerminator(s[end]) {
			end++
		}
		token := s[start:end]
		trimmed := strings.TrimRight(token, ".,;:!?")
		tail := token[len(trimmed):]
		redacted := URL(trimmed)
		if redacted != trimmed {
			changed = true
		}
		b.WriteString(s[last:start])
		b.WriteString(redacted)
		b.WriteString(tail)
		last = end
		i = end
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// findURLStart finds the next "scheme://" at or after from, returning the
// index where the scheme begins and where "://" begins.
func findURLStart(s string, from int) (int, int) {
	for i := from; i+2 < len(s); i++ {
		if s[i] == ':' && s[i+1] == '/' && s[i+2] == '/' {
			start := i
			for start > from && isSchemeChar(s[start-1]) {
				start--
			}
			if start < i && isSchemeStart(s[start]) {
				return start, i
			}
			i += 2
		}
	}
	return -1, -1
}

func isSchemeStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSchemeChar(c byte) bool {
	return isSchemeStart(c) || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'
}

func isURLTerminator(c byte) bool {
	switch c {
	case ' ', '\t', '\r', '\n', '"', '\'', '<', '>', '`', '(', ')', '[', ']', '{', '}', '|', '\\', '^':
		return true
	}
	return false
}
