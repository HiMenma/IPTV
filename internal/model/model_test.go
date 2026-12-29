package model

import (
	"strings"
	"testing"
	"time"
)

func TestParseConfigType(t *testing.T) {
	for _, s := range []string{"xtream", "m3uNetwork", "m3uLocal", "directLink"} {
		got, err := ParseConfigType(s)
		if err != nil || string(got) != s {
			t.Fatalf("ParseConfigType(%q) = %q, %v", s, got, err)
		}
	}
	if _, err := ParseConfigType("bogus"); err == nil {
		t.Fatal("expected error for unknown configuration type")
	}
}

func TestEncodeCredentialsTrimsExceptFilePath(t *testing.T) {
	raw, err := EncodeCredentials(ConfigXtream, Credentials{
		ServerURL: "  http://example.com:8080  ",
		Username:  " user ",
		Password:  " pass ",
		URL:       "ignored",
	})
	if err != nil {
		t.Fatal(err)
	}
	if raw != `{"serverUrl":"http://example.com:8080","username":"user","password":"pass"}` {
		t.Fatalf("unexpected JSON: %s", raw)
	}
	dec, err := DecodeCredentials(raw)
	if err != nil {
		t.Fatal(err)
	}
	if dec.ServerURL != "http://example.com:8080" || dec.Username != "user" || dec.Password != "pass" {
		t.Fatalf("round trip mismatch: %+v", dec)
	}

	raw, _ = EncodeCredentials(ConfigM3UNetwork, Credentials{URL: "  http://example.com/a.m3u  "})
	if raw != `{"url":"http://example.com/a.m3u"}` {
		t.Fatalf("unexpected network JSON: %s", raw)
	}
	raw, _ = EncodeCredentials(ConfigM3ULocal, Credentials{FilePath: " /tmp/a b.m3u "})
	if raw != `{"filePath":" /tmp/a b.m3u "}` {
		t.Fatalf("filePath must not be trimmed: %s", raw)
	}
	if _, err := EncodeCredentials("nope", Credentials{}); err == nil {
		t.Fatal("expected error for unknown type")
	}
	if _, err := DecodeCredentials(""); err == nil {
		t.Fatal("expected error for empty credentials")
	}
	if _, err := DecodeCredentials("{"); err == nil {
		t.Fatal("expected error for malformed credentials")
	}
}

func TestValidationMessages(t *testing.T) {
	if err := ValidateConfigurationName("   "); err == nil || err.Error() != "Configuration name cannot be empty" {
		t.Fatalf("empty name: %v", err)
	}
	if err := ValidateConfigurationName(strings.Repeat("a", 101)); err == nil || err.Error() != "Configuration name must be 100 characters or less" {
		t.Fatalf("long name: %v", err)
	}
	if err := ValidateConfigurationName(strings.Repeat("a", 100)); err != nil {
		t.Fatalf("100-char name should be valid: %v", err)
	}

	urlCases := []struct {
		in, want string
	}{
		{"", "URL cannot be empty"},
		{"  ", "URL cannot be empty"},
		{"ftp://example.com", "URL must start with http:// or https://"},
		{"example.com", "URL must start with http:// or https://"},
		{"http://", "Invalid URL: missing host"},
	}
	for _, tc := range urlCases {
		if err := ValidateURL(tc.in); err == nil || err.Error() != tc.want {
			t.Errorf("ValidateURL(%q) = %v, want %q", tc.in, err, tc.want)
		}
	}
	if err := ValidateURL("http://example.com:8080/live.m3u"); err != nil {
		t.Fatalf("valid URL rejected: %v", err)
	}
	if err := ValidateURL("https://127.0.0.1/path"); err != nil {
		t.Fatalf("valid IP URL rejected: %v", err)
	}

	if err := ValidateConfiguration("X", ConfigXtream, Credentials{ServerURL: "http://s", Username: "", Password: "p"}); err == nil || err.Error() != "Username is required" {
		t.Fatalf("username: %v", err)
	}
	if err := ValidateConfiguration("X", ConfigXtream, Credentials{ServerURL: "http://s", Username: "u", Password: ""}); err == nil || err.Error() != "Password is required" {
		t.Fatalf("password: %v", err)
	}
	if err := ValidateConfiguration("X", ConfigM3ULocal, Credentials{}); err == nil || err.Error() != "File path cannot be empty" {
		t.Fatalf("file path: %v", err)
	}
	if err := ValidateConfiguration("X", "unknown", Credentials{}); err == nil {
		t.Fatal("expected error for unknown type")
	}
	if err := ValidateConfiguration("X", ConfigM3UNetwork, Credentials{URL: "http://s/a.m3u"}); err != nil {
		t.Fatalf("valid network config rejected: %v", err)
	}
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2026, 3, 9, 12, 0, 0, 0, time.Local)
	cases := []struct {
		at   time.Time
		want string
	}{
		{now.Add(5 * time.Minute), "Just now"},
		{now.Add(-30 * time.Second), "Just now"},
		{now.Add(-5 * time.Minute), "5 min ago"},
		{now.Add(-59 * time.Minute), "59 min ago"},
		{now.Add(-2 * time.Hour), "2 hr ago"},
		{now.Add(-25 * time.Hour), "Yesterday"},
		{time.Date(2026, 1, 2, 10, 0, 0, 0, time.Local), "Jan 2, 2026"},
	}
	for _, tc := range cases {
		got := FormatRelativeTime(FormatTimestamp(tc.at), now)
		if got != tc.want {
			t.Errorf("FormatRelativeTime(%v) = %q, want %q", tc.at, got, tc.want)
		}
	}
	// Legacy Flutter timestamps have no timezone suffix.
	legacy := now.Add(-2 * time.Hour).Format("2006-01-02T15:04:05.000")
	if got := FormatRelativeTime(legacy, now); got != "2 hr ago" {
		t.Errorf("legacy timestamp: got %q", got)
	}
	if got := FormatRelativeTime("not a date", now); got != "Just now" {
		t.Errorf("invalid timestamp: got %q", got)
	}
}

func TestTimestampRoundTripAndFormatDate(t *testing.T) {
	ts := time.Date(2026, 3, 9, 12, 30, 15, 123456789, time.UTC)
	raw := FormatTimestamp(ts)
	parsed, err := ParseTimestamp(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Equal(ts) {
		t.Fatalf("round trip = %v, want %v", parsed, ts)
	}
	if got := FormatDate(raw); got != "Mar 9, 2026" {
		t.Fatalf("FormatDate = %q", got)
	}
	if got := FormatDate("garbage"); got != "garbage" {
		t.Fatalf("FormatDate fallback = %q", got)
	}
}
