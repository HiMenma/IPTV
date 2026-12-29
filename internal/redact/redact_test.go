package redact

import (
	"strings"
	"testing"
)

func TestURLRedactsAllCredentialLocations(t *testing.T) {
	in := "HTTP://User:Pass@Example.COM:8080/live/alice/secret/123.m3u8?username=alice&password=secret&token=abc&foo=bar#frag"
	want := "HTTP://***@Example.COM:8080/live/***/***/123.m3u8?username=***&password=***&token=***&foo=bar#frag"
	got := URL(in)
	if got != want {
		t.Fatalf("URL() = %q, want %q", got, want)
	}
	if strings.Contains(got, "alice") || strings.Contains(got, "secret") || strings.Contains(got, "User:Pass") {
		t.Fatalf("secret leaked: %q", got)
	}
	if again := URL(got); again != got {
		t.Fatalf("redaction is not idempotent: %q -> %q", got, again)
	}
}

func TestURLQueryKeysCaseInsensitiveAndDecoded(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://host/path?PassWord=secret", "https://host/path?PassWord=***"},
		{"https://host/path?api%5Fkey=abc&x=1", "https://host/path?api%5Fkey=***&x=1"},
		{"https://host/path?USER=alice", "https://host/path?USER=***"},
		{"https://host/path?PassWord=secret&api_key=abc&USER=alice&Keep=Me", "https://host/path?PassWord=***&api_key=***&USER=***&Keep=Me"},
	}
	for _, tc := range cases {
		if got := URL(tc.in); got != tc.want {
			t.Errorf("URL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestURLPathPrefixes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"http://h/live/user/pass/1.ts", "http://h/live/***/***/1.ts"},
		{"http://h/movie/user/pass/1.mp4", "http://h/movie/***/***/1.mp4"},
		{"http://h/series/user/pass/1.mkv", "http://h/series/***/***/1.mkv"},
		// Fewer than three segments after the prefix is left untouched.
		{"http://h/live/user/pass", "http://h/live/user/pass"},
		{"http://h/live/user/pass?x=1", "http://h/live/user/pass?x=1"},
		// Other paths are not touched.
		{"http://h/other/user/pass/1.ts", "http://h/other/user/pass/1.ts"},
		{"http://h/live/***/***/1.ts", "http://h/live/***/***/1.ts"},
		{"not a url", "not a url"},
		{"http://h:8080/live/u/p/1.ts", "http://h:8080/live/***/***/1.ts"},
	}
	for _, tc := range cases {
		if got := URL(tc.in); got != tc.want {
			t.Errorf("URL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTextRedactsEmbeddedURLs(t *testing.T) {
	in := "DioException [x]: http://host/live/u/p/1.m3u8 (retry) and https://host/x?token=abc, done"
	want := "DioException [x]: http://host/live/***/***/1.m3u8 (retry) and https://host/x?token=***, done"
	if got := Text(in); got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}
	if got := Text("no urls here"); got != "no urls here" {
		t.Fatalf("Text changed plain text: %q", got)
	}
	if got := Text(""); got != "" {
		t.Fatalf("Text empty = %q", got)
	}
	// Multiple occurrences in one string.
	in = "first http://h/live/a/b/c second http://h/live/d/e/f"
	got := Text(in)
	if strings.Contains(got, "/a/") || strings.Contains(got, "/d/") {
		t.Fatalf("embedded credentials leaked: %q", got)
	}
	if got != "first http://h/live/***/***/c second http://h/live/***/***/f" {
		t.Fatalf("Text() = %q", got)
	}
}

func TestTextDirectURLAndIdempotence(t *testing.T) {
	in := "http://u:p@h/live/a/b/c.m3u8?password=p"
	once := Text(in)
	want := "http://***@h/live/***/***/c.m3u8?password=***"
	if once != want {
		t.Fatalf("Text() = %q, want %q", once, want)
	}
	if twice := Text(once); twice != once {
		t.Fatalf("Text not idempotent: %q", twice)
	}
}
