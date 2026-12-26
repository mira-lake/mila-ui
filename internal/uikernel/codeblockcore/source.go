package codeblockcore

import (
	"strings"
	"unicode/utf8"
)

// SourceUpdateKind classifies how a new source snapshot relates to the previous one.
type SourceUpdateKind uint8

const (
	// SourceUnchanged indicates the snapshot bytes are identical to the active source.
	SourceUnchanged SourceUpdateKind = iota
	// SourceInitial indicates the first snapshot installed on a zero-value state.
	SourceInitial
	// SourceAppended indicates the new snapshot extends the previous non-empty snapshot.
	SourceAppended
	// SourcePrefixed indicates leading bytes were restored ahead of the previous snapshot.
	SourcePrefixed
	// SourceUnrelated indicates a replacement snapshot unrelated to the previous stream.
	SourceUnrelated
)

// SourceMeta summarizes line and encoding properties scanned from a source snapshot.
type SourceMeta struct {
	Lines       int
	PrefixLines int
	PureLF      bool
	ValidUTF8   bool
}

// ClassifySourceTransition classifies a transition from prevSource to nextSource
// in a single prefix pass. When detectPrefix is true and nextSource does not
// extend prevSource, it also checks for a unique, line-aligned leading prefix
// restored ahead of prevSource and returns its byte length.
func ClassifySourceTransition(ready bool, prevSource, nextSource string, detectPrefix bool) (SourceUpdateKind, int) {
	if ready && prevSource == nextSource {
		return SourceUnchanged, 0
	}
	if !ready {
		return SourceInitial, 0
	}
	if prevSource != "" {
		if strings.HasPrefix(nextSource, prevSource) {
			return SourceAppended, 0
		}
		if detectPrefix {
			if prefix := restoredPrefix(prevSource, nextSource); prefix != "" {
				return SourcePrefixed, len(prefix)
			}
		}
	}
	return SourceUnrelated, 0
}

// restoredPrefix detects a unique, line-aligned leading prefix restored ahead
// of non-empty prevSource in nextSource (where nextSource does not already
// start with prevSource). Overlapping duplicate occurrences are rejected.
func restoredPrefix(prevSource, nextSource string) string {
	i := strings.Index(nextSource, prevSource)
	if i <= 0 {
		return ""
	}
	if strings.Contains(nextSource[i+1:], prevSource) {
		return ""
	}
	before := nextSource[:i]
	if strings.HasSuffix(before, "\n") || (strings.HasSuffix(before, "\r") && !strings.HasPrefix(prevSource, "\n")) {
		return before
	}
	return ""
}

// ScanSource indexes CRLF breaks, logical line count, prefix line count, and
// UTF-8/LF purity for source, reusing breaks when its capacity stays bounded.
func ScanSource(breaks []int, source string, prefixBytes int) ([]int, SourceMeta) {
	breaks = breaks[:0]
	if prefixBytes < 0 {
		prefixBytes = 0
	} else if prefixBytes > len(source) {
		prefixBytes = len(source)
	}
	meta := SourceMeta{
		Lines:     1,
		PureLF:    true,
		ValidUTF8: utf8.ValidString(source),
	}
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\r':
			meta.PureLF = false
			meta.Lines++
			if i < prefixBytes {
				meta.PrefixLines++
			}
			if i+1 < len(source) && source[i+1] == '\n' {
				breaks = append(breaks, i-len(breaks))
				i++
			}
		case '\n':
			meta.Lines++
			if i < prefixBytes {
				meta.PrefixLines++
			}
		}
	}
	if cap(breaks) > 1024 && cap(breaks) > 4*len(breaks) {
		breaks = append([]int(nil), breaks...)
	}
	return breaks, meta
}

// AppendLFInfo checks whether tail can be incrementally appended to an LF-only
// UTF-8 snapshot and returns the number of added newlines.
// The native buffer normalizes CR and inherits the preceding line ending on
// append, so tail edits are limited to complete UTF-8 in LF-only snapshots.
func AppendLFInfo(pureLF, validUTF8 bool, tail string) (addedLines int, ok bool) {
	if !pureLF || !validUTF8 || strings.IndexByte(tail, '\r') >= 0 || !utf8.ValidString(tail) {
		return 0, false
	}
	return strings.Count(tail, "\n"), true
}

// RawOffset maps a normalized editor buffer byte offset back to the exact raw
// source byte offset, clamping out-of-range offsets to [0, sourceLen].
func RawOffset(sourceLen int, breaks []int, viewOffset int) int {
	if sourceLen <= 0 {
		return 0
	}
	maxView := sourceLen - len(breaks)
	if maxView <= 0 {
		return 0
	}
	if viewOffset < 0 {
		viewOffset = 0
	} else if viewOffset > maxView {
		viewOffset = maxView
	}
	lo, hi := 0, len(breaks)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if breaks[mid] < viewOffset {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return viewOffset + lo
}

// ViewOffset maps a raw source byte offset (including CRLF) to the normalized
// editor buffer byte offset, clamping out-of-range offsets to [0, sourceLen-len(breaks)].
// A CRLF is one display newline; offsets inside it resolve to that newline's start.
func ViewOffset(sourceLen int, breaks []int, rawOffset int) int {
	if sourceLen <= 0 {
		return 0
	}
	if rawOffset < 0 {
		rawOffset = 0
	} else if rawOffset > sourceLen {
		rawOffset = sourceLen
	}
	lo, hi := 0, len(breaks)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if breaks[mid]+mid < rawOffset {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return rawOffset - lo
}

// HasTrailingEmptyLine reports whether source ends with a newline that produces
// a trailing empty display line whose phantom line number should be masked.
func HasTrailingEmptyLine(source string, lines int) bool {
	return lines > 1 && len(source) > 0 && (source[len(source)-1] == '\n' || source[len(source)-1] == '\r')
}
