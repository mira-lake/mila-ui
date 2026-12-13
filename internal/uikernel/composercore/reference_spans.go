package composercore

import "sort"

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
	// Resolve the requested positions in ascending order, writing the byte
	// offsets back into their original spans. The scan stops at the last
	// requested rune or the end of the text, whichever comes first.
	sort.Slice(runeOffsets, func(i, j int) bool {
		return *runeOffsets[i] < *runeOffsets[j]
	})
	bytePos, runePos := 0, 0
	for _, offset := range runeOffsets {
		bytes, runes := runeToByteOffset(text[bytePos:], *offset-runePos)
		bytePos += bytes
		runePos += runes
		*offset = bytePos
	}
	valid := spans[:0]
	for _, span := range spans {
		if span.start >= 0 && span.start < span.end && span.end <= len(text) {
			valid = append(valid, span)
		}
	}
	return valid
}
