package kernelbase

import (
	"strconv"
	"unicode"
	"unicode/utf8"
)

const (
	smallTrackLimit         = 16
	maxRetainedTrackEntries = 256
	maxCleanKeyPart         = 40
	lowerHexDigits          = "0123456789abcdef"
)

// IdentityKey pairs an ID with its 1-based occurrence. Unique IDs survive
// reordering. Items sharing an ID (including "") keep their keys only while
// their relative order and occurrence numbers stay the same.
type IdentityKey struct {
	ID         string
	Occurrence int
}

// Valid reports whether k represents a concrete 1-based identity occurrence.
func (k IdentityKey) Valid() bool {
	return k.Occurrence > 0
}

type occurrenceEntry struct {
	id    string
	count int
}

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small collections stay allocation-free in an inline table; larger collections
// promote to a map that clears on Reset (releasing host strings) and shrinks
// when peak cardinality exceeds 256 entries.
type OccurrenceTracker struct {
	small     [smallTrackLimit]occurrenceEntry
	smallLen  int
	overflow  map[string]int
	peakCount int
}

// Next records one occurrence of id and returns its 1-based IdentityKey.
func (t *OccurrenceTracker) Next(id string) IdentityKey {
	if t == nil {
		return IdentityKey{ID: id, Occurrence: 1}
	}
	if t.overflow == nil {
		for i := range t.smallLen {
			if t.small[i].id == id {
				t.small[i].count++
				return IdentityKey{ID: id, Occurrence: t.small[i].count}
			}
		}
		if t.smallLen < smallTrackLimit {
			t.small[t.smallLen] = occurrenceEntry{id: id, count: 1}
			t.smallLen++
			return IdentityKey{ID: id, Occurrence: 1}
		}
		t.overflow = make(map[string]int, smallTrackLimit*2)
		for i := range t.smallLen {
			t.overflow[t.small[i].id] = t.small[i].count
		}
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	occ := t.overflow[id] + 1
	t.overflow[id] = occ
	if len(t.overflow) > t.peakCount {
		t.peakCount = len(t.overflow)
	}
	return IdentityKey{ID: id, Occurrence: occ}
}

// Reset clears all tracked IDs so no host strings stay pinned in inline storage
// or map buckets, and drops oversized overflow maps to bound retained memory.
func (t *OccurrenceTracker) Reset() {
	if t == nil {
		return
	}
	if t.smallLen > 0 {
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	if t.overflow != nil {
		clear(t.overflow)
		if t.peakCount > maxRetainedTrackEntries {
			t.overflow = nil
		}
	}
	t.peakCount = 0
}

// SmallStringSet stores a set of string IDs with a zero-allocation linear scan
// for small sets (<= 16 entries) and a bounded reusable map for larger sets.
type SmallStringSet struct {
	small     [smallTrackLimit]string
	smallLen  int
	set       map[string]struct{}
	peakCount int
}

// Reset replaces the set contents with ids, releasing all previously retained
// strings and dropping oversized maps once peak cardinality exceeds 256 entries.
func (s *SmallStringSet) Reset(ids []string) {
	if s == nil {
		return
	}
	if s.smallLen > 0 {
		clear(s.small[:s.smallLen])
		s.smallLen = 0
	}
	if s.set != nil {
		clear(s.set)
		if s.peakCount > maxRetainedTrackEntries {
			s.set = nil
			s.peakCount = 0
		}
	}
	if len(ids) == 0 {
		return
	}
	if len(ids) <= smallTrackLimit {
		copy(s.small[:], ids)
		s.smallLen = len(ids)
		return
	}
	if s.set == nil {
		s.set = make(map[string]struct{}, min(len(ids), maxRetainedTrackEntries))
	}
	for _, id := range ids {
		s.set[id] = struct{}{}
	}
	if len(s.set) > s.peakCount {
		s.peakCount = len(s.set)
	}
}

// Contains reports whether id is present in s.
func (s *SmallStringSet) Contains(id string) bool {
	if s == nil {
		return false
	}
	if len(s.set) != 0 {
		_, ok := s.set[id]
		return ok
	}
	for i := range s.smallLen {
		if s.small[i] == id {
			return true
		}
	}
	return false
}

// CleanKeyPart returns s unchanged when it is at most 40 bytes of valid
// printable UTF-8 without '~' or '|'. Other values become '~', their byte
// length, and an FNV-64a digest in base 36 so clean and hashed encodings stay
// disjoint and delimiter-safe.
func CleanKeyPart(s string) string {
	if len(s) <= maxCleanKeyPart && utf8.ValidString(s) {
		clean := true
		for _, r := range s {
			if r == '~' || r == '|' || !unicode.IsPrint(r) {
				clean = false
				break
			}
		}
		if clean {
			return s
		}
	}
	return "~" + strconv.Itoa(len(s)) + "-" + strconv.FormatUint(appendFNV64a(fnvOffset, s), 36)
}

// HashKeyParts returns a 16-character lowercase hexadecimal FNV-64a digest of
// length-framed parts so distinct part sequences produce distinct hash inputs.
// FNV-64a is a compact non-cryptographic 64-bit hash, not a mathematical
// bijection.
func HashKeyParts(parts ...string) string {
	h := uint64(fnvOffset)
	var buf [20]byte
	for _, part := range parts {
		size := strconv.AppendInt(buf[:0], int64(len(part)), 10)
		h = appendFNV64a(h, string(size))
		h = appendFNV64a(h, ":")
		h = appendFNV64a(h, part)
		h = appendFNV64a(h, "\x00")
	}
	return formatHex64(h)
}

const fnvOffset = 14695981039346656037

func appendFNV64a(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	return h
}

// HashKeyString formats the raw bytes of s as a lowercase FNV-64a digest.
func HashKeyString(s string) string {
	return formatHex64(appendFNV64a(fnvOffset, s))
}

func formatHex64(v uint64) string {
	var buf [16]byte
	for i := 15; i >= 0; i-- {
		buf[i] = lowerHexDigits[v&0x0f]
		v >>= 4
	}
	return string(buf[:])
}
