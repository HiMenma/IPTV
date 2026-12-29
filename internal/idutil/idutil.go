// Package idutil provides the small UUID helpers the IPTV player needs.
// IDs are deterministic for parsed channels (UUIDv5) so favorites and history
// survive a playlist refresh, and random for new configurations (UUIDv4).
package idutil

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// NamespaceDNS is the RFC 4122 DNS namespace, the namespace the legacy Flutter
// player used when deriving channel IDs.
const NamespaceDNS = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

// ErrInvalidUUID is returned when a UUID string cannot be parsed.
var ErrInvalidUUID = errors.New("invalid UUID")

// NewV4 returns a random (version 4) UUID in canonical lowercase form.
func NewV4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing means the platform has no entropy source;
		// there is nothing sensible left to do.
		panic(fmt.Sprintf("idutil: crypto/rand failed: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return format(b)
}

// NewV5 returns the name-based (version 5) UUID of name in namespace, as
// RFC 4122 specifies: SHA-1 over the namespace bytes followed by name.
// It panics when namespace is not a UUID, since namespaces are constants.
func NewV5(namespace, name string) string {
	ns, err := parse(namespace)
	if err != nil {
		panic(fmt.Sprintf("idutil: invalid namespace %q: %v", namespace, err))
	}
	h := sha1.New()
	h.Write(ns[:])
	h.Write([]byte(name))
	sum := h.Sum(nil)
	var b [16]byte
	copy(b[:], sum[:16])
	b[6] = (b[6] & 0x0f) | 0x50
	b[8] = (b[8] & 0x3f) | 0x80
	return format(b)
}

// Valid reports whether s is a UUID in canonical hyphenated form.
func Valid(s string) bool {
	_, err := parse(s)
	return err == nil
}

func parse(s string) ([16]byte, error) {
	var b [16]byte
	raw := s
	if len(raw) == 38 && raw[0] == '{' && raw[37] == '}' {
		raw = raw[1:37]
	}
	raw = strings.ReplaceAll(raw, "-", "")
	if len(raw) != 32 {
		return b, ErrInvalidUUID
	}
	if _, err := hex.Decode(b[:], []byte(raw)); err != nil {
		return b, ErrInvalidUUID
	}
	return b, nil
}

func format(b [16]byte) string {
	var dst [36]byte
	hex.Encode(dst[0:8], b[0:4])
	dst[8] = '-'
	hex.Encode(dst[9:13], b[4:6])
	dst[13] = '-'
	hex.Encode(dst[14:18], b[6:8])
	dst[18] = '-'
	hex.Encode(dst[19:23], b[8:10])
	dst[23] = '-'
	hex.Encode(dst[24:36], b[10:16])
	return string(dst[:])
}
