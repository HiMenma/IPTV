package idutil

import (
	"regexp"
	"testing"
)

func TestNewV5MatchesRFC4122Vector(t *testing.T) {
	got := NewV5(NamespaceDNS, "www.example.com")
	want := "2ed6657d-e927-568b-95e1-2665a8aea6a2"
	if got != want {
		t.Fatalf("NewV5 = %s, want %s", got, want)
	}
}

func TestNewV5DeterministicAndDistinct(t *testing.T) {
	a := NewV5(NamespaceDNS, "config:News:http://example.com/live")
	b := NewV5(NamespaceDNS, "config:News:http://example.com/live")
	c := NewV5(NamespaceDNS, "config:News:http://example.com/other")
	if a != b {
		t.Fatalf("same input produced different IDs: %s vs %s", a, b)
	}
	if a == c {
		t.Fatalf("different input produced same ID: %s", a)
	}
	if !Valid(a) {
		t.Fatalf("NewV5 returned invalid UUID %q", a)
	}
	if len(a) != 36 || a[14] != '5' {
		t.Fatalf("unexpected version/format: %s", a)
	}
}

func TestNewV4FormatAndUniqueness(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := NewV4()
		if !re.MatchString(id) {
			t.Fatalf("NewV4 returned malformed UUID %q", id)
		}
		if seen[id] {
			t.Fatalf("NewV4 repeated %q", id)
		}
		seen[id] = true
	}
}

func TestValid(t *testing.T) {
	if !Valid("6ba7b810-9dad-11d1-80b4-00c04fd430c8") {
		t.Fatal("canonical UUID should be valid")
	}
	if !Valid("{6BA7B810-9DAD-11D1-80B4-00C04FD430C8}") {
		t.Fatal("braced uppercase UUID should be valid")
	}
	for _, bad := range []string{"", "not-a-uuid", "6ba7b8109dad11d180b400c04fd430c", "zzzzzzzz-9dad-11d1-80b4-00c04fd430c8"} {
		if Valid(bad) {
			t.Fatalf("Valid(%q) = true, want false", bad)
		}
	}
}
