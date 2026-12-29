package composercore

import (
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TrackedRef binds an inserted completion token in a draft to its candidate's
// structured metadata and current text offsets. FullToken records the canonical
// unshortened token (with trigger prefix and variant) when Token displays a
// compact short name inline.
type TrackedRef struct {
	ID        string
	Trigger   TriggerKind
	Category  string
	Token     string
	FullToken string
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

// CloneTrackedRefs returns a deep copy of refs (including Meta maps).
func CloneTrackedRefs(refs []TrackedRef) []TrackedRef {
	if len(refs) == 0 {
		return nil
	}
	out := make([]TrackedRef, len(refs))
	for i, r := range refs {
		r.Meta = CloneMeta(r.Meta)
		out[i] = r
	}
	return out
}

// ValidateRefs returns non-overlapping references whose tokens match text at
// valid boundaries. A recorded byte span with end > start takes precedence
// over the rune span, which is clamped to the text. Earlier starts win, then
// shorter spans, then input order for exact ties. The result is in start order
// and owns its metadata.
func ValidateRefs(text string, refs []TrackedRef) []TrackedRef {
	if text == "" || len(refs) == 0 {
		return nil
	}
	rawCandidates := recordedRefSpans(text, refs)
	candidates := rawCandidates[:0]
	for _, span := range rawCandidates {
		ref := &refs[span.index]
		if isUTF8Boundary(text, span.start) && isUTF8Boundary(text, span.end) &&
			text[span.start:span.end] == ref.Token && validRefBoundaries(text, span.start, span.end, ref.Trigger) {
			candidates = append(candidates, span)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.start != b.start {
			return a.start < b.start
		}
		if a.end != b.end {
			return a.end < b.end
		}
		return a.index < b.index
	})
	out := make([]TrackedRef, 0, len(candidates))
	lastByte, lastRune := 0, 0
	for _, span := range candidates {
		if span.start < lastByte {
			continue
		}
		ref := refs[span.index]
		ref.ByteStart, ref.ByteEnd = span.start, span.end
		ref.RuneStart = lastRune + utf8.RuneCountInString(text[lastByte:span.start])
		ref.RuneEnd = ref.RuneStart + utf8.RuneCountInString(ref.Token)
		ref.Meta = CloneMeta(ref.Meta)
		out = append(out, ref)
		lastByte, lastRune = span.end, ref.RuneEnd
	}
	return out
}

// ReconcileRefsAfterEdit reconciles prev against a text transition from oldText
// to newText using common prefix/suffix edit-range diffing. References strictly
// before or after the edited span are shifted and validated; references
// intersecting the edited span are dropped, except for unique attachment
// tokens preserved across a host refresh. When an edit is string-ambiguous
// (for example deleting one of two identical adjacent "#same " tokens),
// newCaretRune (>= 0) disambiguates the edit position; if edit provenance is
// unavailable (newCaretRune < 0), ambiguous bindings are dropped rather than
// misattributing surviving tokens.
//
// When the edited span falls strictly after the final reference and prev is
// already canonical and valid against newText, ReconcileRefsAfterEdit may
// return a capacity-capped read-only view sharing prev's backing array and Meta
// maps. Callers must treat the returned slice and its Meta maps as read-only
// (clone before mutating elements or metadata); appending to the returned slice
// is safe and will not overwrite prev's spare capacity.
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

	minLen := min(len(oldText), len(newText))
	maxPrefix := 0
	for maxPrefix < minLen {
		if b := oldText[maxPrefix]; b < utf8.RuneSelf {
			if b != newText[maxPrefix] {
				break
			}
			maxPrefix++
			continue
		}
		r1, s1 := utf8.DecodeRuneInString(oldText[maxPrefix:])
		r2, s2 := utf8.DecodeRuneInString(newText[maxPrefix:])
		if r1 != r2 || s1 != s2 {
			break
		}
		maxPrefix += s1
	}
	maxSuffix := 0
	for maxSuffix < minLen {
		if b := oldText[len(oldText)-1-maxSuffix]; b < utf8.RuneSelf {
			if b != newText[len(newText)-1-maxSuffix] {
				break
			}
			maxSuffix++
			continue
		}
		r1, s1 := utf8.DecodeLastRuneInString(oldText[:len(oldText)-maxSuffix])
		r2, s2 := utf8.DecodeLastRuneInString(newText[:len(newText)-maxSuffix])
		if r1 != r2 || s1 != s2 {
			break
		}
		maxSuffix += s1
	}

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

	if refsUnchangedInPrefix(newText, beforeLimit, prev) {
		return prev[:len(prev):len(prev)]
	}

	var oldEnds, newEnds map[string]int
	var recovered []TrackedRef
	shifted := make([]TrackedRef, 0, len(prev))
	for _, span := range recordedRefSpans(oldText, prev) {
		ref := prev[span.index]
		switch {
		case span.end <= beforeLimit:
		case span.start >= afterLimit:
			span.start += delta
			span.end += delta
		default:
			// A host refresh can change the prose on both sides of an intact anchor.
			if newCaretRune >= 0 || ref.Trigger != TriggerAttachment {
				continue
			}
			if oldEnds == nil {
				oldEnds, newEnds = attachmentEnds(oldText, prev), attachmentEnds(newText, prev)
			}
			end := newEnds[ref.Token]
			if oldEnds[ref.Token] != span.end || end <= 0 {
				continue
			}
			ref.ByteStart, ref.ByteEnd = end-len(ref.Token), end
			recovered = append(recovered, ref)
			continue
		}
		ref.ByteStart, ref.ByteEnd = span.start, span.end
		shifted = append(shifted, ref)
	}

	// A unique token can be formed from prose and a shorter file name.
	// Leave the known locations on either side of the edit intact.
	if len(recovered) > 0 {
		fixed := ValidateRefs(newText, shifted)
		shifted = fixed
		for _, candidate := range recovered {
			i := sort.Search(len(fixed), func(i int) bool { return fixed[i].ByteEnd > candidate.ByteStart })
			if i == len(fixed) || fixed[i].ByteStart >= candidate.ByteEnd {
				shifted = append(shifted, candidate)
			}
		}
	}
	return ValidateRefs(newText, shifted)
}

// A name contained in a longer label is not a separate occurrence.
// Partial overlaps have no unambiguous owner, so neither label is recoverable.
func attachmentEnds(text string, refs []TrackedRef) map[string]int {
	ends := make(map[string]int)
	var previous string
	end := 0
	for start := range text {
		var token string
		for i := range refs {
			r := &refs[i]
			if r.Trigger == TriggerAttachment && len(r.Token) > len(token) && strings.HasPrefix(text[start:], r.Token) {
				token = r.Token
			}
		}
		if token == "" || start+len(token) <= end {
			continue
		}
		next := start + len(token)
		if start < end {
			ends[previous], ends[token] = -1, -1
		} else if ends[token] != 0 {
			ends[token] = -1
		} else {
			ends[token] = next
		}
		previous, end = token, next
	}
	return ends
}

// refsUnchangedInPrefix reports whether prev is already canonical, sorted,
// non-overlapping, and strictly within newText[:beforeLimit] with unchanged
// token boundaries and rune offsets.
func refsUnchangedInPrefix(text string, beforeLimit int, refs []TrackedRef) bool {
	if len(refs) == 0 {
		return false
	}
	lastEnd := refs[len(refs)-1].ByteEnd
	if lastEnd <= 0 || lastEnd > beforeLimit || lastEnd > len(text) {
		return false
	}
	lastByte, lastRune := 0, 0
	for i := range refs {
		r := &refs[i]
		if r.Token == "" || r.ByteStart < lastByte || r.ByteStart >= r.ByteEnd || r.ByteEnd > beforeLimit || r.ByteEnd > len(text) {
			return false
		}
		if !isUTF8Boundary(text, r.ByteStart) || !isUTF8Boundary(text, r.ByteEnd) {
			return false
		}
		if text[r.ByteStart:r.ByteEnd] != r.Token || !validRefBoundaries(text, r.ByteStart, r.ByteEnd, r.Trigger) {
			return false
		}
		wantRuneStart := lastRune + utf8.RuneCountInString(text[lastByte:r.ByteStart])
		wantRuneEnd := wantRuneStart + utf8.RuneCountInString(r.Token)
		if r.RuneStart != wantRuneStart || r.RuneEnd != wantRuneEnd {
			return false
		}
		lastByte, lastRune = r.ByteEnd, wantRuneEnd
	}
	return true
}

// ComputeHighlights returns sorted, non-overlapping HighlightSpans covering:
//  1. Every valid TrackedRef present in text (preserving its index in refs).
//  2. Any manually typed leading slash command recognized by knownCommand, when supplied.
//  3. Any manually typed '@path' or '$skill' tokens at valid word boundaries.
func ComputeHighlights(text string, refs []TrackedRef, knownCommand func(string) bool) []HighlightSpan {
	return ComputeHighlightsWithOptions(text, refs, knownCommand, false)
}

// ComputeHighlightsWithOptions extends ComputeHighlights with optional
// detection of inline "[[...]]" (and fullwidth "【【...】】") verbatim spans.
func ComputeHighlightsWithOptions(text string, refs []TrackedRef, knownCommand func(string) bool, includeVerbatim bool) []HighlightSpan {
	if text == "" {
		return nil
	}

	spans := make([]HighlightSpan, 0, len(refs)+4)
	overlaps := func(start, end int) bool {
		for _, s := range spans {
			if start < s.ByteEnd && s.ByteStart < end {
				return true
			}
		}
		return false
	}

	// 1. Add spans for tracked refs that match text at their recorded offsets.
	maxEnd := 0
	for i, ref := range refs {
		if ref.Token == "" || ref.ByteStart < 0 || ref.ByteEnd > len(text) || ref.ByteStart >= ref.ByteEnd {
			continue
		}
		if !isUTF8Boundary(text, ref.ByteStart) || !isUTF8Boundary(text, ref.ByteEnd) || text[ref.ByteStart:ref.ByteEnd] != ref.Token {
			continue
		}
		// Reconciled refs arrive in order. For overlapping inputs the first
		// accepted ref in the caller's order owns the bytes.
		if ref.ByteStart < maxEnd && overlaps(ref.ByteStart, ref.ByteEnd) {
			continue
		}
		maxEnd = max(maxEnd, ref.ByteEnd)
		spans = append(spans, HighlightSpan{
			ByteStart: ref.ByteStart,
			ByteEnd:   ref.ByteEnd,
			Kind:      ref.Trigger,
			Category:  ref.Category,
			RefIndex:  i,
		})
	}

	// 2. Highlight manually typed leading known slash command.
	if knownCommand != nil {
		if cmd, ok := DetectLeadingCommand(text); ok {
			if !overlaps(cmd.ByteStart, cmd.ByteEnd) && knownCommand(cmd.Command) {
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

	// 2b. Highlight paired [[...]] verbatim literal blocks when enabled.
	if includeVerbatim {
		blocks := ScanVerbatimSpans(text)
		spans = slices.Grow(spans, len(blocks))
		protected := spans
		if len(blocks) > 0 && len(protected) > 0 {
			sortHighlights(protected)
		}
		// Blocks are already disjoint and ordered. Only earlier priority
		// classes can claim their bytes.
		for _, vsp := range blocks {
			for len(protected) > 0 && protected[0].ByteEnd <= vsp.RawByteStart {
				protected = protected[1:]
			}
			if len(protected) > 0 && protected[0].ByteStart < vsp.RawByteEnd {
				continue
			}
			spans = append(spans, HighlightSpan{
				RuneStart: vsp.RawRuneStart,
				RuneEnd:   vsp.RawRuneEnd,
				ByteStart: vsp.RawByteStart,
				ByteEnd:   vsp.RawByteEnd,
				Kind:      TriggerVerbatim,
				Category:  "verbatim",
				RefIndex:  -1,
			})
		}
	}

	sortHighlights(spans)
	lastByte, lastRune := 0, 0
	for i := range spans {
		s := &spans[i]
		s.RuneStart = lastRune + utf8.RuneCountInString(text[lastByte:s.ByteStart])
		s.RuneEnd = s.RuneStart + utf8.RuneCountInString(text[s.ByteStart:s.ByteEnd])
		lastByte, lastRune = s.ByteEnd, s.RuneEnd

	}

	// 3. Highlight manually typed @mention and $skill tokens.
	claimed := spans
	nClaimed := len(claimed)
	for pos, runePos := 0, 0; pos < len(text); {
		start, runeStart := pos, runePos
		r, size := utf8.DecodeRuneInString(text[pos:])
		pos += size
		runePos++
		if r != '@' && r != '$' {
			continue
		}
		if start > 0 {
			prevR, _ := utf8.DecodeLastRuneInString(text[:start])
			if !isTriggerBoundary(prevR) {
				continue
			}
		}
		end := scanManualTokenEnd(text, pos, r)
		if end == pos {
			continue
		}
		runePos += utf8.RuneCountInString(text[pos:end])
		pos = end
		for len(claimed) > 0 && claimed[0].ByteEnd <= start {
			claimed = claimed[1:]
		}
		if (len(claimed) == 0 || end <= claimed[0].ByteStart) && validTrailingBoundary(text, end) {
			kind := TriggerMention
			category := "file"
			if r == '$' {
				kind = TriggerSkill
				category = "skill"
			}
			spans = append(spans, HighlightSpan{
				RuneStart: runeStart,
				RuneEnd:   runePos,
				ByteStart: start,
				ByteEnd:   end,
				Kind:      kind,
				Category:  category,
				RefIndex:  -1,
			})
		}
	}

	if nClaimed > 0 && len(spans) > nClaimed {
		sortHighlights(spans)
	}
	return spans
}

func sortHighlights(spans []HighlightSpan) {
	sort.Slice(spans, func(i, j int) bool { return spans[i].ByteStart < spans[j].ByteStart })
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
	end := bodyStart
	if triggerRune == '@' {
		if firstR == '@' || unicode.IsSpace(firstR) || isSimpleTrailingPunct(firstR) {
			return bodyStart
		}
		end = defaultParser.mentionEnd(text, bodyStart)
	} else {
		// Exclude currency literals and doubled skill sigils.
		if !unicode.IsLetter(firstR) {
			return bodyStart
		}
		for end < len(text) {
			r, size := utf8.DecodeRuneInString(text[end:])
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' || r == '/') {
				break
			}
			end += size
		}
	}
	// A run of periods can leave a category colon without a body.
	for end > bodyStart && (text[end-1] == '.' || text[end-1] == ':') {
		end--
	}
	return end
}
