package composercore

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TrackedRef binds an inserted completion token in a draft to its candidate's
// structured metadata and current text offsets.
type TrackedRef struct {
	ID        string
	Trigger   TriggerKind
	Category  string
	Token     string
	Label     string
	Subtitle  string
	Variant   string
	Meta      map[string]string
	RuneStart int
	RuneEnd   int
	ByteStart int
	ByteEnd   int
}

// HighlightSpan describes one non-overlapping inline semantic highlight span
// inside a composer draft. RefIndex points into the reconciled TrackedRef slice
// or is -1 for manually typed tokens.
type HighlightSpan struct {
	RuneStart int
	RuneEnd   int
	ByteStart int
	ByteEnd   int
	Kind      TriggerKind
	Category  string
	RefIndex  int
}

type byteRange struct {
	start int
	end   int
}

// ReconcileRefs reconciles previously tracked references against the current
// draft text after arbitrary user edits.
//
// Each TrackedRef whose exact Token still appears at a valid token boundary is
// retained with updated byte and rune offsets. Any reference whose token was
// edited, broken, or deleted is dropped so stale metadata never leaks into
// submission payloads. Duplicate identical tokens are matched deterministically
// in document order without overlapping spans.
func ReconcileRefs(text string, prev []TrackedRef) []TrackedRef {
	if text == "" || len(prev) == 0 {
		return nil
	}

	type orderedRef struct {
		ref   TrackedRef
		index int
	}
	ordered := make([]orderedRef, len(prev))
	for i, r := range prev {
		ordered[i] = orderedRef{ref: r, index: i}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].ref.ByteStart != ordered[j].ref.ByteStart {
			return ordered[i].ref.ByteStart < ordered[j].ref.ByteStart
		}
		return ordered[i].index < ordered[j].index
	})

	claimed := make([]byteRange, 0, len(prev))
	out := make([]TrackedRef, 0, len(prev))

	for _, item := range ordered {
		ref := item.ref
		if ref.Token == "" {
			continue
		}
		occ := findValidTokenOccurrences(text, ref.Token, ref.Trigger)
		bestIdx := -1
		bestDist := 0
		for idx, span := range occ {
			if overlapsAny(span, claimed) {
				continue
			}
			dist := absInt(span.start - ref.ByteStart)
			if bestIdx < 0 || dist < bestDist {
				bestIdx = idx
				bestDist = dist
			}
		}
		if bestIdx < 0 {
			continue
		}
		chosen := occ[bestIdx]
		claimed = append(claimed, chosen)
		updated := ref
		updated.Meta = cloneMeta(ref.Meta)
		updated.ByteStart = chosen.start
		updated.ByteEnd = chosen.end
		updated.RuneStart = byteToRuneOffset(text, chosen.start)
		updated.RuneEnd = byteToRuneOffset(text, chosen.end)
		out = append(out, updated)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ByteStart != out[j].ByteStart {
			return out[i].ByteStart < out[j].ByteStart
		}
		return out[i].ByteEnd < out[j].ByteEnd
	})
	return out
}

// ComputeHighlights returns sorted, non-overlapping HighlightSpans covering:
//  1. Every valid TrackedRef present in text (preserving its index in refs).
//  2. Any manually typed leading slash command matching knownCommands.
//  3. Any manually typed '@path' or '$skill' tokens at valid word boundaries.
func ComputeHighlights(text string, refs []TrackedRef, knownCommands []string) []HighlightSpan {
	if text == "" {
		return nil
	}

	spans := make([]HighlightSpan, 0, len(refs)+4)
	claimed := make([]byteRange, 0, len(refs)+4)

	// 1. Add spans for tracked refs that match text at their recorded offsets.
	for i, ref := range refs {
		if ref.Token == "" || ref.ByteStart < 0 || ref.ByteEnd > len(text) || ref.ByteStart >= ref.ByteEnd {
			continue
		}
		if text[ref.ByteStart:ref.ByteEnd] != ref.Token {
			continue
		}
		r := byteRange{start: ref.ByteStart, end: ref.ByteEnd}
		if overlapsAny(r, claimed) {
			continue
		}
		claimed = append(claimed, r)
		spans = append(spans, HighlightSpan{
			RuneStart: byteToRuneOffset(text, ref.ByteStart),
			RuneEnd:   byteToRuneOffset(text, ref.ByteEnd),
			ByteStart: ref.ByteStart,
			ByteEnd:   ref.ByteEnd,
			Kind:      ref.Trigger,
			Category:  ref.Category,
			RefIndex:  i,
		})
	}

	// 2. Highlight manually typed leading known slash command.
	if len(knownCommands) > 0 {
		if cmd, ok := DetectLeadingCommand(text); ok && isKnownCommand(cmd.Command, knownCommands) {
			r := byteRange{start: cmd.ByteStart, end: cmd.ByteEnd}
			if !overlapsAny(r, claimed) {
				claimed = append(claimed, r)
				spans = append(spans, HighlightSpan{
					RuneStart: cmd.RuneStart,
					RuneEnd:   cmd.RuneEnd,
					ByteStart: cmd.ByteStart,
					ByteEnd:   cmd.ByteEnd,
					Kind:      TriggerCommand,
					Category:  "command",
					RefIndex:  -1,
				})
			}
		}
	}

	// 3. Highlight manually typed @mention and $skill tokens.
	for pos := 0; pos < len(text); {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if r != '@' && r != '$' {
			pos += size
			continue
		}
		if pos > 0 {
			prevR, _ := utf8.DecodeLastRuneInString(text[:pos])
			if !isTriggerBoundary(prevR) {
				pos += size
				continue
			}
		}
		end := scanManualTokenEnd(text, pos+size, r)
		if end <= pos+size {
			pos += size
			continue
		}
		br := byteRange{start: pos, end: end}
		if !overlapsAny(br, claimed) && validTrailingBoundary(text, end) {
			claimed = append(claimed, br)
			kind := TriggerMention
			category := "file"
			if r == '$' {
				kind = TriggerSkill
				category = "skill"
			}
			spans = append(spans, HighlightSpan{
				RuneStart: byteToRuneOffset(text, pos),
				RuneEnd:   byteToRuneOffset(text, end),
				ByteStart: pos,
				ByteEnd:   end,
				Kind:      kind,
				Category:  category,
				RefIndex:  -1,
			})
		}
		pos = end
	}

	sort.Slice(spans, func(i, j int) bool {
		if spans[i].ByteStart != spans[j].ByteStart {
			return spans[i].ByteStart < spans[j].ByteStart
		}
		return spans[i].ByteEnd < spans[j].ByteEnd
	})
	return spans
}

func findValidTokenOccurrences(text, token string, kind TriggerKind) []byteRange {
	var out []byteRange
	offset := 0
	for offset <= len(text)-len(token) {
		idx := strings.Index(text[offset:], token)
		if idx < 0 {
			break
		}
		start := offset + idx
		end := start + len(token)
		if validRefBoundaries(text, start, end, kind) {
			out = append(out, byteRange{start: start, end: end})
		}
		offset = start + 1
	}
	return out
}

func validRefBoundaries(text string, start, end int, kind TriggerKind) bool {
	if kind == TriggerCommand {
		if !isStartOfDraft(text[:start]) {
			return false
		}
	} else if start > 0 {
		prevR, _ := utf8.DecodeLastRuneInString(text[:start])
		if !isTriggerBoundary(prevR) {
			return false
		}
	}
	return validTrailingBoundary(text, end)
}

func validTrailingBoundary(text string, end int) bool {
	if end >= len(text) {
		return true
	}
	nextR, size := utf8.DecodeRuneInString(text[end:])
	if unicode.IsSpace(nextR) {
		return true
	}
	// An ASCII period closes a sentence when followed by EOF, whitespace, or
	// closing punctuation, but extending "@file.go" into "@file.go.bak" breaks
	// the token.
	if nextR == '.' {
		afterDot := end + size
		if afterDot >= len(text) {
			return true
		}
		afterR, _ := utf8.DecodeRuneInString(text[afterDot:])
		return unicode.IsSpace(afterR) || isSimpleTrailingPunct(afterR)
	}
	return isSimpleTrailingPunct(nextR)
}

func isSimpleTrailingPunct(r rune) bool {
	switch r {
	case ')', ']', '}', ',', ';', ':', '!', '?', '"', '\'',
		'）', '」', '』', '】', '》', '〉',
		'，', '。', '、', '：', '；', '！', '？', '”', '’':
		return true
	default:
		return false
	}
}

func scanManualTokenEnd(text string, bodyStart int, triggerRune rune) int {
	if bodyStart >= len(text) {
		return bodyStart
	}
	firstR, _ := utf8.DecodeRuneInString(text[bodyStart:])
	if triggerRune == '$' {
		// Prevent currency literals like "$100" or "$$math$$" from being
		// highlighted as manual skill tokens.
		if !unicode.IsLetter(firstR) {
			return bodyStart
		}
	} else if triggerRune == '@' {
		if firstR == '@' || unicode.IsSpace(firstR) || isSimpleTrailingPunct(firstR) {
			return bodyStart
		}
	}

	end := bodyStart
	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])
		if !isManualTokenBodyRune(r, triggerRune) {
			break
		}
		end += size
	}
	// Trim trailing sentence periods or colons (for example "@toolbar.go." or
	// "$go-engineering:").
	for end > bodyStart {
		r, size := utf8.DecodeLastRuneInString(text[bodyStart:end])
		if r == '.' || r == ':' {
			end -= size
			continue
		}
		break
	}
	return end
}

func isManualTokenBodyRune(r rune, triggerRune rune) bool {
	if unicode.IsSpace(r) || isSimpleTrailingPunct(r) {
		return false
	}
	if triggerRune == '$' {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' || r == '/'
	}
	// '@' path/symbol token body.
	switch r {
	case '(', '[', '{', '<', '>', '`', '（', '「', '『', '【', '《', '〈':
		return false
	default:
		return true
	}
}

func isKnownCommand(cmd string, known []string) bool {
	for _, k := range known {
		if strings.EqualFold(normalizeCommandName(k), cmd) {
			return true
		}
	}
	return false
}

func overlapsAny(r byteRange, existing []byteRange) bool {
	for _, e := range existing {
		if r.start < e.end && e.start < r.end {
			return true
		}
	}
	return false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
