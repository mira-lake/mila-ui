package composercore

import (
	"cmp"
	"slices"
	"sort"
)

type refSpan struct {
	start, end int
	index      int
}

// recordedRefSpans resolves nonempty references to in-bounds byte spans in
// input order. Only rune-based endpoints need to participate in the text scan.
func recordedRefSpans(text string, refs []TrackedRef) []refSpan {
	spans := make([]refSpan, len(refs))
	var runeOffsets []*int
	for i := range refs {
		ref := &refs[i]
		if ref.Token == "" {
			continue
		}
		span := &spans[i]
		*span = refSpan{start: ref.ByteStart, end: ref.ByteEnd, index: i}
		if span.end <= span.start && ref.RuneEnd > ref.RuneStart {
			span.start, span.end = max(0, ref.RuneStart), max(0, ref.RuneEnd)
			if runeOffsets == nil {
				runeOffsets = make([]*int, 0, 2*len(refs))
			}
			runeOffsets = append(runeOffsets, &span.start, &span.end)
		}
	}
	sort.

		// Resolve the requested positions in ascending order, writing the byte
		// offsets back into their original spans. The scan stops at the last
		// requested rune or the end of the text, whichever comes first.
		Slice(runeOffsets, func(_i, _j int) bool {
			return func(a, b *int) int { return cmp.Compare(*a, *b) }(runeOffsets[_i], runeOffsets[_j]) < 0
		})
	bytePos, runePos := 0, 0
	for _, offset := range runeOffsets {
		bytes, runes := runeToByteOffset(text[bytePos:], *offset-runePos)
		bytePos += bytes
		runePos += runes
		*offset = bytePos
	}
	return slices.DeleteFunc(spans, func(span refSpan) bool {
		return span.start < 0 || span.start >= span.end || span.end > len(text)
	})
}
