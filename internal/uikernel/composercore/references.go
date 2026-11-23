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

// CloneTrackedRefs returns a deep copy of refs (including Meta maps).
func CloneTrackedRefs(refs []TrackedRef) []TrackedRef {
	if len(refs) == 0 {
		return nil
	}
	out := make([]TrackedRef, len(refs))
	for i, r := range refs {
		r.Meta = cloneMeta(r.Meta)
		out[i] = r
	}
	return out
}

// ValidateRefs validates refs directly against text using each reference's
// recorded ByteStart/ByteEnd (or RuneStart/RuneEnd when byte offsets are unset),
// dropping entries whose text slice does not match Token at valid token
// boundaries or that overlap an earlier valid reference.
func ValidateRefs(text string, refs []TrackedRef) []TrackedRef {
	if text == "" || len(refs) == 0 {
		return nil
	}
	totalRunes := utf8.RuneCountInString(text)
	type indexedRef struct {
		ref   TrackedRef
		start int
		end   int
		index int
	}
	candidates := make([]indexedRef, 0, len(refs))
	for i, ref := range refs {
		if ref.Token == "" {
			continue
		}
		start, end := ref.ByteStart, ref.ByteEnd
		if end <= start && ref.RuneEnd > ref.RuneStart {
			rs := max(0, min(ref.RuneStart, totalRunes))
			re := max(rs, min(ref.RuneEnd, totalRunes))
			start, _ = runeToByteOffset(text, rs)
			end, _ = runeToByteOffset(text, re)
		}
		if start < 0 || end > len(text) || start >= end {
			continue
		}
		if !isUTF8Boundary(text, start) || !isUTF8Boundary(text, end) {
			continue
		}
		if text[start:end] != ref.Token {
			continue
		}
		if !validRefBoundaries(text, start, end, ref.Trigger) {
			continue
		}
		candidates = append(candidates, indexedRef{ref: ref, start: start, end: end, index: i})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].start != candidates[j].start {
			return candidates[i].start < candidates[j].start
		}
		if candidates[i].end != candidates[j].end {
			return candidates[i].end < candidates[j].end
		}
		return candidates[i].index < candidates[j].index
	})
	claimed := make([]byteRange, 0, len(candidates))
	out := make([]TrackedRef, 0, len(candidates))
	for _, c := range candidates {
		br := byteRange{start: c.start, end: c.end}
		if overlapsAny(br, claimed) {
			continue
		}
		claimed = append(claimed, br)
		updated := c.ref
		updated.Meta = cloneMeta(c.ref.Meta)
		updated.ByteStart = c.start
		updated.ByteEnd = c.end
		updated.RuneStart = byteToRuneOffset(text, c.start)
		updated.RuneEnd = byteToRuneOffset(text, c.end)
		out = append(out, updated)
	}
	return out
}

// ReconcileRefsAfterEdit reconciles prev against a text transition from oldText
// to newText using common prefix/suffix edit-range diffing. References strictly
// before or after the edited span are shifted and validated; references
// intersecting the edited span are dropped. When an edit is string-ambiguous
// (for example deleting one of two identical adjacent "#same " tokens),
// newCaretRune (>= 0) disambiguates the edit position; if edit provenance is
// unavailable (newCaretRune < 0), ambiguous bindings are dropped rather than
// misattributing surviving tokens.
func ReconcileRefsAfterEdit(oldText, newText string, newCaretRune int, prev []TrackedRef) []TrackedRef {
	if newText == "" || len(prev) == 0 {
		return nil
	}
	if oldText == "" {
		return ReconcileRefs(newText, prev)
	}
	if oldText == newText {
		return ValidateRefs(newText, prev)
	}

	maxPrefix := 0
	for maxPrefix < len(oldText) && maxPrefix < len(newText) {
		r1, s1 := utf8.DecodeRuneInString(oldText[maxPrefix:])
		r2, s2 := utf8.DecodeRuneInString(newText[maxPrefix:])
		if r1 != r2 || s1 != s2 {
			break
		}
		maxPrefix += s1
	}
	maxSuffix := 0
	for maxSuffix < len(oldText) && maxSuffix < len(newText) {
		r1, s1 := utf8.DecodeLastRuneInString(oldText[:len(oldText)-maxSuffix])
		r2, s2 := utf8.DecodeLastRuneInString(newText[:len(newText)-maxSuffix])
		if r1 != r2 || s1 != s2 {
			break
		}
		maxSuffix += s1
	}

	minLen := min(len(oldText), len(newText))
	delta := len(newText) - len(oldText)

	var beforeLimit, afterLimit int
	resolved := false
	if maxPrefix+maxSuffix <= minLen {
		beforeLimit = maxPrefix
		afterLimit = len(oldText) - maxSuffix
		resolved = true
	} else {
		minEditStart := minLen - maxSuffix
		maxEditStart := maxPrefix
		if newCaretRune >= 0 {
			caretByte, _ := runeToByteOffset(newText, newCaretRune)
			if delta < 0 {
				delLen := -delta
				if caretByte >= minEditStart && caretByte <= maxEditStart {
					beforeLimit = caretByte
					afterLimit = caretByte + delLen
					resolved = true
				}
			} else if delta > 0 {
				insLen := delta
				if caretByte >= minEditStart+insLen && caretByte <= maxEditStart+insLen {
					beforeLimit = caretByte - insLen
					afterLimit = beforeLimit
					resolved = true
				}
			}
		}
		if !resolved {
			beforeLimit = minEditStart
			if delta < 0 {
				afterLimit = maxEditStart - delta
			} else {
				afterLimit = maxEditStart
			}
		}
	}

	oldTotalRunes := utf8.RuneCountInString(oldText)
	shifted := make([]TrackedRef, 0, len(prev))
	for _, ref := range prev {
		if ref.Token == "" {
			continue
		}
		start, end := ref.ByteStart, ref.ByteEnd
		if end <= start && ref.RuneEnd > ref.RuneStart {
			rs := max(0, min(ref.RuneStart, oldTotalRunes))
			re := max(rs, min(ref.RuneEnd, oldTotalRunes))
			start, _ = runeToByteOffset(oldText, rs)
			end, _ = runeToByteOffset(oldText, re)
		}
		if start < 0 || end > len(oldText) || start >= end {
			continue
		}

		if end <= beforeLimit {
			cand := ref
			cand.ByteStart = start
			cand.ByteEnd = end
			shifted = append(shifted, cand)
			continue
		}
		if start >= afterLimit {
			cand := ref
			cand.ByteStart = start + delta
			cand.ByteEnd = end + delta
			shifted = append(shifted, cand)
			continue
		}
		// Intersects edited or ambiguous span: drop cleanly.
	}

	return ValidateRefs(newText, shifted)
}

// ReconcileRefs reconciles previously tracked references against the current
// draft text when prior edit provenance is unavailable.
//
// Each TrackedRef whose exact Token still appears at a valid token boundary is
// retained with updated byte and rune offsets. Any reference whose token was
// edited, broken, or deleted is dropped so stale metadata never leaks into
// submission payloads. If multiple references share an identical token and
// fewer valid occurrences remain in text without edit provenance, those
// ambiguous bindings are dropped rather than risking wrong-entity attribution.
func ReconcileRefs(text string, prev []TrackedRef) []TrackedRef {
	if text == "" || len(prev) == 0 {
		return nil
	}

	type tokenKey struct {
		trigger TriggerKind
		token   string
	}
	tokenCounts := make(map[tokenKey]int, len(prev))
	for _, r := range prev {
		if r.Token != "" {
			tokenCounts[tokenKey{trigger: r.Trigger, token: r.Token}]++
		}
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
		if count := tokenCounts[tokenKey{trigger: ref.Trigger, token: ref.Token}]; count > 1 && len(occ) < count {
			continue
		}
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
	if kind == TriggerAttachment {
		return true
	}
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
