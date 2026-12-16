package kernelbase

import (
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	smallTrackLimit         = 16
	maxRetainedTrackEntries = 256
	maxCleanKeyPart         = 40
	lowerHexDigits          = "0123456789abcdef"
)

// IdentityKey uniquely identifies an item by caller ID and 1-based duplicate
// occurrence so lookups remain stable across reorders and distinguish duplicate
// or empty IDs.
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
	return "~" + strconv.Itoa(len(s)) + "-" + strconv.FormatUint(fnv64a(s), 36)
}

// HashKeyParts returns a 16-character lowercase hexadecimal FNV-64a digest of
// length-framed parts so distinct part sequences produce distinct hash inputs.
// FNV-64a is a compact non-cryptographic 64-bit hash, not a mathematical
// bijection.
func HashKeyParts(parts ...string) string {
	h := fnv.New64a()
	var lenBuf [20]byte
	var colon [1]byte = [1]byte{':'}
	var nul [1]byte
	for _, part := range parts {
		_, _ = h.Write(strconv.AppendInt(lenBuf[:0], int64(len(part)), 10))
		_, _ = h.Write(colon[:])
		_, _ = h.Write([]byte(part))
		_, _ = h.Write(nul[:])
	}
	return formatHex64(h.Sum64())
}

// encodeScopedKey encodes (prefix, k) with a length-framed prefix and
// CleanKeyPart-encoded ID so distinct (prefix, ID) boundaries never alias and
// embedded NUL bytes, delimiters, or oversized IDs stay compact and safe.
func encodeScopedKey(prefix string, k IdentityKey) string {
	part := CleanKeyPart(k.ID)
	var preLenBuf [20]byte
	preLen := strconv.AppendInt(preLenBuf[:0], int64(len(prefix)), 10)
	var occBuf [20]byte
	occ := strconv.AppendInt(occBuf[:0], int64(k.Occurrence), 10)
	var b strings.Builder
	b.Grow(len(preLen) + 1 + len(prefix) + 1 + len(part) + 1 + len(occ))
	b.Write(preLen)
	b.WriteByte(':')
	b.WriteString(prefix)
	b.WriteByte('|')
	b.WriteString(part)
	b.WriteByte('|')
	b.Write(occ)
	return b.String()
}

// encodeOccurrence encodes an explicit or implicit/positional occurrence key
// with a length-framed prefix and CleanKeyPart-encoded ID so distinct
// (prefix, explicit, id, occurrence) tuples stay separated across boundaries.
func encodeOccurrence(prefix, id string, explicit bool, occurrence int) string {
	part := CleanKeyPart(id)
	var preLenBuf [20]byte
	preLen := strconv.AppendInt(preLenBuf[:0], int64(len(prefix)), 10)
	var occBuf [20]byte
	occ := strconv.AppendInt(occBuf[:0], int64(occurrence), 10)
	var b strings.Builder
	b.Grow(len(preLen) + 1 + len(prefix) + 3 + len(part) + 1 + len(occ))
	b.Write(preLen)
	b.WriteByte(':')
	b.WriteString(prefix)
	if explicit {
		b.WriteString("|e|")
	} else {
		b.WriteString("|a|")
	}
	b.WriteString(part)
	b.WriteByte('|')
	b.Write(occ)
	return b.String()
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
