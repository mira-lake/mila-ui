package composercore

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Candidate describes one selectable completion entry for a trigger popup.
type Candidate struct {
	ID             string
	Trigger        TriggerKind
	Category       string
	Label          string
	ShortToken     string
	Subtitle       string
	Badge          string
	Description    string
	Keywords       []string
	Variants       []string
	DefaultVariant string
	ArgHint        string
	ReplaceTrigger rune
	// RecentRank orders recently used candidates when queries are empty or
	// scores tie; higher positive values sort earlier and 0 means unranked.
	RecentRank int
	Pinned     bool
	Meta       map[string]string
}

// MatchOptions configures candidate filtering, ranking, and inline variant
// resolution in FilterCandidates.
type MatchOptions struct {
	Trigger        TriggerKind
	CategoryFilter string
	VariantHint    string
	LastVariants   map[string]string
	Limit          int
}

// MatchResult pairs a matched Candidate with its deterministic relevance score,
// resolved inline variant, and original SourceIndex in the input slice.
type MatchResult struct {
	Candidate       Candidate
	Score           int
	SelectedVariant string
	SourceIndex     int
}

// FilterCandidates filters and deterministically ranks candidates against
// query using multi-token fuzzy matching, category filtering, and variant
// resolution.
//
// Ranking order for non-empty queries prefers exact match > exact prefix >
// word-boundary/segment prefix > substring > ordered fuzzy subsequence across
// Label, ShortToken, Subtitle, Keywords, and Description, breaking ties by
// Pinned, RecentRank, and original input order. For an empty query, Pinned
// entries appear first, followed by descending RecentRank and original order.
func FilterCandidates(candidates []Candidate, query string, opts MatchOptions) []MatchResult {
	if len(candidates) == 0 {
		return nil
	}
	categoryFilter := strings.ToLower(strings.TrimSpace(opts.CategoryFilter))
	variantHint := strings.TrimSpace(opts.VariantHint)
	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))

	type scored struct {
		result MatchResult
		index  int
	}
	matched := make([]scored, 0, len(candidates))

	for i, cand := range candidates {
		if opts.Trigger != TriggerNone && cand.Trigger != TriggerNone && cand.Trigger != opts.Trigger {
			continue
		}
		if categoryFilter != "" && !strings.EqualFold(cand.Category, categoryFilter) {
			continue
		}

		lastUsed := ""
		if opts.LastVariants != nil {
			lastUsed = opts.LastVariants[cand.ID]
		}
		selectedVariant, variantScore := resolveVariantWithScore(cand, variantHint, lastUsed)
		if variantHint != "" && variantScore == 0 {
			continue
		}

		if len(tokens) == 0 {
			matched = append(matched, scored{
				result: MatchResult{
					Candidate:       cand,
					Score:           variantScore,
					SelectedVariant: selectedVariant,
					SourceIndex:     i,
				},
				index: i,
			})
			continue
		}

		queryScore, ok := scoreCandidateTokens(cand, tokens)
		if !ok {
			continue
		}
		matched = append(matched, scored{
			result: MatchResult{
				Candidate:       cand,
				Score:           queryScore + variantScore,
				SelectedVariant: selectedVariant,
				SourceIndex:     i,
			},
			index: i,
		})
	}

	sort.SliceStable(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		if a.result.Score != b.result.Score {
			return a.result.Score > b.result.Score
		}
		if a.result.Candidate.Pinned != b.result.Candidate.Pinned {
			return a.result.Candidate.Pinned
		}
		if a.result.Candidate.RecentRank != b.result.Candidate.RecentRank {
			return a.result.Candidate.RecentRank > b.result.Candidate.RecentRank
		}
		return a.index < b.index
	})

	if opts.Limit > 0 && len(matched) > opts.Limit {
		matched = matched[:opts.Limit]
	}
	out := make([]MatchResult, len(matched))
	for i, m := range matched {
		out[i] = m.result
	}
	return out
}

// MatchLeadingCommand detects a leading slash command in text and resolves it
// against command candidates so callers can render inline parameter hints.
func MatchLeadingCommand(text string, candidates []Candidate) (LeadingCommand, Candidate, bool) {
	cmd, ok := DetectLeadingCommand(text)
	if !ok {
		return LeadingCommand{}, Candidate{}, false
	}
	for _, cand := range candidates {
		if cand.Trigger != TriggerNone && cand.Trigger != TriggerCommand {
			continue
		}
		name := normalizeCommandName(cand.ShortToken)
		if name == "" {
			name = normalizeCommandName(cand.Label)
		}
		if name == "" {
			name = normalizeCommandName(cand.ID)
		}
		if strings.EqualFold(name, cmd.Command) {
			return cmd, cand, true
		}
	}
	return cmd, Candidate{}, false
}

// ResolveVariant resolves the active variant for cand from an inline hint,
// a caller-remembered lastUsed value, cand.DefaultVariant, or the first
// supported variant.
func ResolveVariant(cand Candidate, hint, lastUsed string) string {
	v, _ := resolveVariantWithScore(cand, strings.TrimSpace(hint), strings.TrimSpace(lastUsed))
	return v
}

// ResolveVariantMatch resolves the active variant for cand and reports whether
// an explicit non-empty hint matched one of cand.Variants. When hint is empty,
// ok is always true and the resolved default/lastUsed variant is returned. When
// hint is non-empty and unsupported by cand, ("", false) is returned instead of
// falling back to a different variant.
func ResolveVariantMatch(cand Candidate, hint, lastUsed string) (variant string, ok bool) {
	trimmedHint := strings.TrimSpace(hint)
	v, score := resolveVariantWithScore(cand, trimmedHint, strings.TrimSpace(lastUsed))
	if trimmedHint != "" && score == 0 {
		return "", false
	}
	return v, true
}

// FormatInsertToken formats the compact human-readable token inserted into the
// draft when cand is accepted with variant.
func FormatInsertToken(cand Candidate, variant string) string {
	return formatInsertTokenWithRune(cand, variant, TriggerRune(cand.Trigger))
}

func formatInsertTokenWithRune(cand Candidate, variant string, trigRune rune) string {
	if cand.ReplaceTrigger != 0 {
		return string(cand.ReplaceTrigger)
	}
	base := strings.TrimSpace(cand.ShortToken)
	if base == "" {
		base = strings.TrimSpace(cand.Label)
	}
	if base == "" {
		base = strings.TrimSpace(cand.ID)
	}
	prefix := ""
	if trigRune != 0 {
		prefix = string(trigRune)
		base = strings.TrimPrefix(base, prefix)
	}
	variant = strings.TrimSpace(variant)
	if variant != "" {
		return prefix + base + "(" + variant + ")"
	}
	return prefix + base
}

// ApplyCompletion replaces the active trigger span [trig.ByteStart:replaceEnd]
// (where replaceEnd is trig.ReplaceByteEnd when >= trig.ByteEnd, otherwise
// trig.ByteEnd) in text with the formatted completion token (plus a trailing
// space unless cand.ReplaceTrigger is set or a space already follows). It
// returns the updated text, the new rune caret position right after insertion,
// and a TrackedRef binding the inserted span to cand's structured metadata.
//
// When cand.ReplaceTrigger is non-zero (for example, "/mention" -> "@"), no
// trailing space is added and a zero TrackedRef is returned so the replaced
// trigger can immediately activate.
func ApplyCompletion(text string, trig ActiveTrigger, cand Candidate, variant string) (newText string, newCaretRune int, ref TrackedRef) {
	byteStart := clampToRuneBoundary(text, max(0, min(trig.ByteStart, len(text))))
	byteEnd := clampToRuneBoundary(text, max(byteStart, min(trig.ByteEnd, len(text))))
	replaceEnd := byteEnd
	if trig.ReplaceByteEnd >= trig.ByteEnd {
		replaceEnd = clampToRuneBoundary(text, max(byteEnd, min(trig.ReplaceByteEnd, len(text))))
	}
	runeStart := byteToRuneOffset(text, byteStart)

	kind := cand.Trigger
	if kind == TriggerNone {
		kind = trig.Kind
	}
	trigRune := trig.Rune
	if trigRune == 0 {
		trigRune = TriggerRune(kind)
	}
	candCopy := cand
	candCopy.Trigger = kind

	token := formatInsertTokenWithRune(candCopy, variant, trigRune)
	tokenRunes := utf8.RuneCountInString(token)
	prefix := text[:byteStart]
	if trig.Explicit && prefix != "" {
		if last, _ := utf8.DecodeLastRuneInString(prefix); !unicode.IsSpace(last) {
			prefix += " "
			byteStart++
			runeStart++
		}
	}

	suffix := text[replaceEnd:]
	if cand.ReplaceTrigger != 0 {
		newText = prefix + token + suffix
		return newText, runeStart + tokenRunes, TrackedRef{}
	}

	trailing := " "
	advance := 1
	if strings.HasPrefix(suffix, " ") {
		trailing = ""
	}
	newText = prefix + token + trailing + suffix
	newCaretRune = runeStart + tokenRunes + advance

	ref = TrackedRef{
		ID:        cand.ID,
		Trigger:   kind,
		Category:  cand.Category,
		Token:     token,
		Label:     cand.Label,
		Subtitle:  cand.Subtitle,
		Variant:   strings.TrimSpace(variant),
		Meta:      cloneMeta(cand.Meta),
		ByteStart: byteStart,
		ByteEnd:   byteStart + len(token),
		RuneStart: runeStart,
		RuneEnd:   runeStart + tokenRunes,
	}
	return newText, newCaretRune, ref
}

func resolveVariantWithScore(cand Candidate, hint, lastUsed string) (string, int) {
	if len(cand.Variants) == 0 {
		return cand.DefaultVariant, 0
	}
	if hint != "" {
		lowHint := strings.ToLower(hint)
		hintRunes := []rune(lowHint)
		best := ""
		bestScore := 0
		for _, v := range cand.Variants {
			lowV := strings.ToLower(v)
			vRunes := []rune(lowV)
			score := 0
			switch {
			case lowV == lowHint:
				score = 400
			case strings.HasPrefix(lowV, lowHint):
				score = 260 - min(len(vRunes)-len(hintRunes), 40)
			case strings.Contains(lowV, lowHint):
				score = 160
			default:
				if s, ok := fuzzySubsequenceScore(vRunes, hintRunes); ok {
					score = 80 + s/4
				}
			}
			if score > bestScore {
				bestScore = score
				best = v
			}
		}
		if bestScore > 0 {
			return best, bestScore
		}
	}
	if lastUsed != "" {
		for _, v := range cand.Variants {
			if strings.EqualFold(v, lastUsed) {
				return v, 0
			}
		}
	}
	if cand.DefaultVariant != "" {
		for _, v := range cand.Variants {
			if strings.EqualFold(v, cand.DefaultVariant) {
				return v, 0
			}
		}
	}
	return cand.Variants[0], 0
}

type weightedField struct {
	text   string
	weight int
}

func scoreCandidateTokens(cand Candidate, tokens []string) (int, bool) {
	fields := make([]weightedField, 0, 4+len(cand.Keywords))
	if cand.Label != "" {
		fields = append(fields, weightedField{text: cand.Label, weight: 120})
	}
	if cand.ShortToken != "" && cand.ShortToken != cand.Label {
		fields = append(fields, weightedField{text: cand.ShortToken, weight: 90})
	}
	if cand.Subtitle != "" {
		fields = append(fields, weightedField{text: cand.Subtitle, weight: 60})
	}
	for _, kw := range cand.Keywords {
		if kw != "" {
			fields = append(fields, weightedField{text: kw, weight: 40})
		}
	}
	if cand.Description != "" {
		fields = append(fields, weightedField{text: cand.Description, weight: 15})
	}

	total := 0
	for _, tok := range tokens {
		tokRunes := []rune(tok)
		best := 0
		for _, f := range fields {
			if s := scoreField(f.text, tok, tokRunes); s > 0 {
				if weighted := s + f.weight; weighted > best {
					best = weighted
				}
			}
		}
		if best == 0 {
			return 0, false
		}
		total += best
	}
	return total, true
}

func scoreField(rawField, lowTok string, tokRunes []rune) int {
	if rawField == "" || len(tokRunes) == 0 {
		return 0
	}
	lowField := strings.ToLower(rawField)
	if lowField == lowTok {
		return 1000
	}
	rawRunes := []rune(rawField)
	lowRunes := []rune(lowField)
	if len(lowRunes) < len(tokRunes) {
		return 0
	}
	if strings.HasPrefix(lowField, lowTok) {
		return 800 - min(len(lowRunes)-len(tokRunes), 100)
	}
	if pos := findSegmentMatch(rawRunes, lowRunes, tokRunes); pos >= 0 {
		return 650 - min(pos*2, 100)
	}
	if idx := strings.Index(lowField, lowTok); idx >= 0 {
		runePos := utf8.RuneCountInString(lowField[:idx])
		return 450 - min(runePos*2, 100)
	}
	if s, ok := fuzzySubsequenceScore(lowRunes, tokRunes); ok {
		return s
	}
	return 0
}

func findSegmentMatch(rawRunes, lowRunes, tokRunes []rune) int {
	limit := len(lowRunes) - len(tokRunes)
	for i := 1; i <= limit; i++ {
		if !isWordStart(rawRunes, i) {
			continue
		}
		match := true
		for j := range tokRunes {
			if lowRunes[i+j] != tokRunes[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func isWordStart(runes []rune, i int) bool {
	if i <= 0 {
		return true
	}
	prev, cur := runes[i-1], runes[i]
	if isSegmentSeparator(prev) && !isSegmentSeparator(cur) {
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(cur)
}

func isSegmentSeparator(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	switch r {
	case '/', '\\', '-', '_', '.', ':', '·', '(', ')', '[', ']', ',':
		return true
	default:
		return false
	}
}

func fuzzySubsequenceScore(field, tok []rune) (int, bool) {
	if len(tok) == 0 || len(field) < len(tok) {
		return 0, false
	}
	ti := 0
	firstPos := -1
	lastPos := -1
	prevMatch := -2
	consecutive := 0
	boundaries := 0

	for fi, r := range field {
		if r == tok[ti] {
			if firstPos < 0 {
				firstPos = fi
			}
			if fi == prevMatch+1 {
				consecutive++
			}
			if fi == 0 || isSegmentSeparator(field[fi-1]) {
				boundaries++
			}
			prevMatch = fi
			lastPos = fi
			ti++
			if ti == len(tok) {
				break
			}
		}
	}
	if ti < len(tok) {
		return 0, false
	}
	span := lastPos - firstPos + 1
	gaps := span - len(tok)
	score := 220 + consecutive*18 + boundaries*22 - min(gaps*6, 120) - min(firstPos*2, 40)
	if score < 80 {
		score = 80
	}
	if score > 340 {
		score = 340
	}
	return score, true
}

func normalizeCommandName(s string) string {
	return strings.TrimPrefix(strings.TrimSpace(s), "/")
}

func cloneMeta(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
