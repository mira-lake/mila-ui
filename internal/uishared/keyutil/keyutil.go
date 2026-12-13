// Package keyutil provides deterministic encodings for host-supplied element keys.
package keyutil

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxKeyPart = 40
	maxSafeRaw = 48
)

// KeyPart returns id unchanged when it is at most 40 bytes of valid printable
// UTF-8 without '~' or '|'. Other IDs become '~', their byte length, and an
// FNV-64a digest in base 36.
func KeyPart(id string) string {
	if len(id) <= maxKeyPart && utf8.ValidString(id) {
		clean := true
		for _, r := range id {
			if r == '~' || r == '|' || !unicode.IsPrint(r) {
				clean = false
				break
			}
		}
		if clean {
			return id
		}
	}
	return "~" + strconv.Itoa(len(id)) + "-" + strconv.FormatUint(fnv64a(id), 36)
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
	return fmt.Sprintf("%sh-%016x", prefix, fnv64a(raw))
}

// HashKey returns a length-prefixed FNV-64a digest of parts with prefix.
// Length delimiters keep distinct part sequences from sharing concatenated input.
// When mixing SafeKey and HashKey in one element key space, callers must use
// distinct stable prefixes.
func HashKey(prefix string, parts ...string) string {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(strconv.Itoa(len(part))))
		_, _ = h.Write([]byte{':'})
		_, _ = h.Write([]byte(part))
		_, _ = h.Write([]byte{0})
	}
	return fmt.Sprintf("%sh-%016x", prefix, h.Sum64())
}

func fnv64a(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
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
