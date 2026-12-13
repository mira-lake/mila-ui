// Package keyutil provides deterministic encodings for host-supplied element keys.
package keyutil

import (
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	maxSafeRaw     = 48
	lowerHexDigits = "0123456789abcdef"
)

// KeyPart returns id unchanged when it is at most 40 bytes of valid printable
// UTF-8 without '~' or '|'. Other IDs become '~', their byte length, and an
// FNV-64a digest in base 36.
func KeyPart(id string) string {
	return kernelbase.CleanKeyPart(id)
}

// SafeKey encodes raw with prefix using the default 48-byte inline limit.
// When mixing SafeKey and HashKey in one element key space, callers must use
// distinct stable prefixes.
func SafeKey(prefix, raw string) string {
	return SafeKeyMax(prefix, raw, maxSafeRaw)
}

// SafeKeyMax inlines a nonempty raw value of at most maxLen bytes when it has
// no NUL, CR, LF, braces, ASCII controls, or DEL. Other values use an FNV-64a digest.
func SafeKeyMax(prefix, raw string, maxLen int) string {
	clean := len(raw) > 0 && len(raw) <= maxLen && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return prefix + "k-" + raw
	}
	return prefix + "h-" + formatHex64(fnv64a(raw))
}

// HashKey returns a length-prefixed FNV-64a digest of parts with prefix.
// Length delimiters keep distinct part sequences from sharing concatenated input.
// When mixing SafeKey and HashKey in one element key space, callers must use
// distinct stable prefixes.
func HashKey(prefix string, parts ...string) string {
	return prefix + "h-" + kernelbase.HashKeyParts(parts...)
}

func fnv64a(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

func formatHex64(v uint64) string {
	var buf [16]byte
	for i := 15; i >= 0; i-- {
		buf[i] = lowerHexDigits[v&0x0f]
		v >>= 4
	}
	return string(buf[:])
}

// Indexed pairs a host ID with its position or occurrence. Rows use the
// original ID for equality and format a compact key only for inspection.
type Indexed struct {
	ID    string
	Index int
}

// Occurrences counts duplicate IDs during one traversal of a list.
type Occurrences map[string]int

// Next returns the next zero-based occurrence of id.
func (seen Occurrences) Next(id string) Indexed {
	n := seen[id]
	seen[id] = n + 1
	return Indexed{ID: id, Index: n}
}

// Label formats an occurrence without exposing the host's ID.
func (k Indexed) Label(prefix string) string {
	return HashKey(prefix, k.ID) + "-" + strconv.Itoa(k.Index)
}
