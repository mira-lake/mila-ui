package composercore

import (
	"cmp"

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

// ItemKey identifies an occurrence in a host-provided catalog. Occurrences
// start at one so the zero key means no item, even when the host ID is empty.
type ItemKey struct {
	ID         string
	Occurrence int
}

// ItemOccurrences counts equal IDs in source order, before filtering or sorting.
type ItemOccurrences map[string]int

// Next returns the key for the next occurrence of id.
func (seen ItemOccurrences) Next(id string) ItemKey {
	seen[id]++
	return ItemKey{ID: id, Occurrence: seen[id]}
}

// MatchOptions configures candidate filtering, ranking, and inline variant
// resolution in RankCandidates.
type MatchOptions struct {
	Trigger        TriggerKind
	CategoryFilter string
	VariantHint    string
	LastVariants   map[ItemKey]string
	Limit          int
}

// Match identifies a ranked entry in the source slice and its resolved variant.
type Match struct {
	Key             ItemKey
	Score           int
	SelectedVariant string
	SourceIndex     int
	pinned          bool
	recentRank      int
}

// RankCandidates reads each item through candidate in source order and
// returns the matches against query after category and variant filtering.
//
// Each query token contributes its best weighted score across Label, ShortToken,
// Subtitle, Keywords, and Description. Fields match by exact text, prefix,
// segment prefix, substring, or ordered subsequence. A matching variant hint
// adds to the score. Ties prefer pinned items, higher RecentRank, then source
// order. A positive Limit truncates the sorted matches.
func RankCandidates[T any](items []T, candidate func(T) Candidate, query string, opts MatchOptions) []Match {
	if len(items) == 0 {
		return nil
	}
	categoryFilter := strings.ToLower(strings.TrimSpace(opts.CategoryFilter))
	variantHint := strings.TrimSpace(opts.VariantHint)
	var tokens []matchToken
	for text := range strings.FieldsSeq(strings.ToLower(query)) {
		tokens = append(tokens, matchToken{text: text, runes: []rune(text)})
	}

	seen := make(ItemOccurrences, len(items))
	matched := []Match{}
	for i := range items {
		cand := candidate(items[i])
		key := seen.Next(cand.ID)
		if opts.Trigger != TriggerNone && cand.Trigger != TriggerNone && cand.Trigger != opts.Trigger {
			continue
		}
		if categoryFilter != "" && !strings.EqualFold(cand.Category, categoryFilter) {
			continue
		}

		selectedVariant, variantScore := resolveVariantWithScore(cand, variantHint, opts.LastVariants[key])
		if variantHint != "" && variantScore == 0 {
			continue
		}

		score := variantScore
		if len(tokens) > 0 {
			queryScore, ok := scoreCandidateTokens(&cand, tokens)
			if !ok {
				continue
			}
			score += queryScore
		}
		matched = append(matched, Match{
			Key:             key,
			Score:           score,
			SelectedVariant: selectedVariant,
			SourceIndex:     i,
			pinned:          cand.Pinned,
			recentRank:      cand.RecentRank,
		})
	}
	sort.SliceStable(matched, func(_i, _j int) bool {
		return func(a, b Match) int {
			if a.Score != b.Score {
				return cmp.Compare(b.Score, a.Score)
			}
			if a.pinned != b.pinned {
				if a.pinned {
					return -1
				}
				return 1
			}
			return cmp.Compare(b.recentRank, a.recentRank)
		}(matched[_i], matched[_j]) < 0
	},
	)

	if opts.Limit > 0 && len(matched) > opts.Limit {
		matched = matched[:opts.Limit]
	}
	return matched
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
		FullToken: token,
		Label:     cand.Label,
		Subtitle:  cand.Subtitle,
		Variant:   strings.TrimSpace(variant),
		Meta:      CloneMeta(cand.Meta),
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

type matchToken struct {
	text  string
	runes []rune
}

func scoreCandidateTokens(cand *Candidate, tokens []matchToken) (int, bool) {
	total := 0
	for _, tok := range tokens {
		best := 0
		consider := func(text string, weight int) {
			if s := scoreField(text, tok.text, tok.runes); s > 0 {
				best = max(best, s+weight)
			}
		}
		consider(cand.Label, 120)
		if cand.ShortToken != cand.Label {
			consider(cand.ShortToken, 90)
		}
		consider(cand.Subtitle, 60)
		for _, kw := range cand.Keywords {
			consider(kw, 40)
		}
		consider(cand.Description, 15)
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
	if isASCII(rawField) && isASCII(lowTok) {
		return scoreASCII(rawField, lowTok)
	}
	return scoreRunes(rawField, lowTok, tokRunes)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// scoreASCII uses byte positions throughout because both inputs are ASCII.
func scoreASCII(field, token string) int {
	first, last, next := -1, -1, 0
	consecutive, boundaries := 0, 0
	for i := 0; i < len(field) && next < len(token); i++ {
		ch := field[i]
		if 'A' <= ch && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		if ch != token[next] {
			continue
		}
		if first < 0 {
			first = i
		} else if last+1 == i {
			consecutive++
		}
		if i == 0 || isSegmentSeparator(rune(field[i-1])) {
			boundaries++
		}
		last = i
		next++
	}
	if next < len(token) {
		return 0
	}
	substring := -1
	for i := first; i <= len(field)-len(token); i++ {
		if !strings.EqualFold(field[i:i+len(token)], token) {
			continue
		}
		if i == 0 {
			if len(field) == len(token) {
				return 1000
			}
			return 800 - min(len(field)-len(token), 100)
		}
		prev, cur := rune(field[i-1]), rune(field[i])
		if isSegmentSeparator(prev) && !isSegmentSeparator(cur) || unicode.IsLower(prev) && unicode.IsUpper(cur) {
			return 650 - min(i*2, 100)
		}
		if substring < 0 {
			substring = i
		}
	}
	if substring >= 0 {
		return 450 - min(substring*2, 100)
	}
	return subsequenceScore(first, last, len(token), consecutive, boundaries)
}

func scoreRunes(rawField, lowTok string, tokRunes []rune) int {
	rawRunes := []rune(rawField)
	lowRunes := make([]rune, len(rawRunes))
	for i, r := range rawRunes {
		lowRunes[i] = unicode.ToLower(r)
	}
	lowField := string(lowRunes)
	if lowField == lowTok {
		return 1000
	}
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
	return subsequenceScore(firstPos, lastPos, len(tok), consecutive, boundaries), true
}

func subsequenceScore(firstPos, lastPos, length, consecutive, boundaries int) int {
	gaps := lastPos - firstPos + 1 - length
	score := 220 + consecutive*18 + boundaries*22 - min(gaps*6, 120) - min(firstPos*2, 40)
	if score < 80 {
		score = 80
	}
	if score > 340 {
		score = 340
	}
	return score
}

// CloneMeta returns an independent copy of metadata, or nil for an empty map.
func CloneMeta(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
