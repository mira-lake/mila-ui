package composercore

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// TriggerKind identifies a symbol-triggered completion family in a composer draft.
type TriggerKind string

const (
	// TriggerNone indicates no trigger is active.
	TriggerNone TriggerKind = ""
	// TriggerMention ('@') targets workspace files, folders, and symbols.
	TriggerMention TriggerKind = "mention"
	// TriggerEntity ('#') targets live workspace/orchestrator entities such as
	// model/channel profiles and sessions.
	TriggerEntity TriggerKind = "entity"
	// TriggerSkill ('$') targets reusable skills and workflows.
	TriggerSkill TriggerKind = "skill"
	// TriggerCommand ('/') targets leading slash commands at the start of a draft.
	TriggerCommand TriggerKind = "command"
	// TriggerAttachment marks an inline attachment or pasted-snippet anchor
	// (such as "[截图1]" or "[Image 1]") placed directly in the draft.
	TriggerAttachment TriggerKind = "attachment"
	// TriggerVerbatim marks an inline protected literal span delimited by
	// "[[...]]" (or fullwidth "【【...】】") that should be sent without translation.
	TriggerVerbatim TriggerKind = "verbatim"
)

// TriggerSpec configures recognition rules for one trigger symbol.
type TriggerSpec struct {
	Kind              TriggerKind
	Rune              rune
	StartOnly         bool
	AllowSpaceInQuery bool
	RejectDoubleRune  bool
	// RejectSpaceAfter suppresses activation when the trigger rune is
	// immediately followed by a space or tab (such as Markdown "# Heading").
	RejectSpaceAfter bool
}

// ParserConfig customizes trigger specs and category prefixes.
type ParserConfig struct {
	// Triggers replaces the built-in four-symbol trigger specs when non-empty.
	Triggers []TriggerSpec
	// ExtraTriggers registers additional custom triggers (or overrides a
	// built-in trigger sharing the same Rune).
	ExtraTriggers []TriggerSpec
	// CategoryPrefixes maps lowercase shorthand prefixes inside '#' queries to
	// category identifiers (defaults: "m" -> "model", "s" -> "session").
	CategoryPrefixes map[string]string
	// MentionCategoryPrefixes maps shorthand prefixes inside '@' queries to
	// category identifiers (defaults: "f" -> "file", "d" -> "folder").
	MentionCategoryPrefixes map[string]string
}

// ActiveTrigger describes an active symbol-triggered completion span ending at
// the current caret position. ReplaceByteEnd and ReplaceRuneEnd extend to the
// right token boundary when the caret sits in the middle of an existing token.
type ActiveTrigger struct {
	Kind           TriggerKind
	Rune           rune
	RawQuery       string
	Query          string
	CategoryFilter string
	VariantHint    string
	ByteStart      int
	ByteEnd        int
	RuneStart      int
	RuneEnd        int
	ReplaceByteEnd int
	ReplaceRuneEnd int
	// Explicit marks a zero-width anchor opened by a chooser without a typed sigil.
	Explicit bool
}

// LeadingCommand describes a slash command parsed from the start of a draft,
// including any trailing argument text for inline parameter hints.
type LeadingCommand struct {
	Command              string
	Token                string
	Args                 string
	RawArgs              string
	HasSpaceAfterCommand bool
	ByteStart            int
	ByteEnd              int
	RuneStart            int
	RuneEnd              int
}

// Parser parses active completion triggers from composer text and caret offsets.
// A zero-value or nil *Parser behaves identically to NewParser(ParserConfig{}).
type Parser struct {
	byRune                  map[rune]TriggerSpec
	byKind                  map[TriggerKind]TriggerSpec
	categoryPrefixes        map[string]string
	mentionCategoryPrefixes map[string]string
	hasAllowSpace           bool
}

var defaultParser = NewParser(ParserConfig{})

// DefaultTriggers returns a fresh copy of the four built-in trigger specs:
// '@', '#', '$', and '/'.
func DefaultTriggers() []TriggerSpec {
	return []TriggerSpec{
		{
			Kind: TriggerMention,
			Rune: '@',
		},
		{
			Kind:              TriggerEntity,
			Rune:              '#',
			AllowSpaceInQuery: true,
			RejectDoubleRune:  true,
			RejectSpaceAfter:  true,
		},
		{
			Kind: TriggerSkill,
			Rune: '$',
		},
		{
			Kind:             TriggerCommand,
			Rune:             '/',
			StartOnly:        true,
			RejectDoubleRune: true,
		},
	}
}

// DefaultCategoryPrefixes returns a fresh copy of the default '#' shorthand
// category prefix map ("m" -> "model", "s" -> "session").
func DefaultCategoryPrefixes() map[string]string {
	return map[string]string{
		"m": "model",
		"s": "session",
	}
}

// DefaultMentionCategoryPrefixes returns a fresh copy of the default '@' shorthand
// category prefix map ("f" -> "file", "d" -> "folder").
func DefaultMentionCategoryPrefixes() map[string]string {
	return map[string]string{
		"f": "file",
		"d": "folder",
	}
}

// NewParser builds a Parser with the provided configuration.
func NewParser(cfg ParserConfig) *Parser {
	specs := cfg.Triggers
	if len(specs) == 0 {
		specs = DefaultTriggers()
	}
	p := &Parser{
		byRune:                  make(map[rune]TriggerSpec, len(specs)+len(cfg.ExtraTriggers)),
		byKind:                  make(map[TriggerKind]TriggerSpec, len(specs)+len(cfg.ExtraTriggers)),
		categoryPrefixes:        resolveCategoryPrefixes(cfg.CategoryPrefixes, DefaultCategoryPrefixes),
		mentionCategoryPrefixes: resolveCategoryPrefixes(cfg.MentionCategoryPrefixes, DefaultMentionCategoryPrefixes),
	}
	// Build reverse lookups from the final registrations only. For multiple
	// active runes of one kind, the last registration wins.
	all := append(specs[:len(specs):len(specs)], cfg.ExtraTriggers...)
	for _, spec := range all {
		if spec.Rune != 0 && spec.Kind != TriggerNone {
			p.byRune[spec.Rune] = spec
		}
	}
	for _, spec := range all {
		if active, ok := p.byRune[spec.Rune]; ok && spec == active {
			p.byKind[spec.Kind] = spec
			p.hasAllowSpace = p.hasAllowSpace || spec.AllowSpaceInQuery
		}
	}
	return p
}

func resolveCategoryPrefixes(custom map[string]string, defaults func() map[string]string) map[string]string {
	if len(custom) == 0 {
		return defaults()
	}
	prefixes := make(map[string]string, len(custom))
	// Prefer the canonical spelling, then the lexicographically first alias.
	spelling := make(map[string]string, len(custom))
	for k, v := range custom {
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)
		orig, exists := spelling[key]
		if key != "" && val != "" && (!exists || k == key || orig != key && k < orig) {
			spelling[key] = k
			prefixes[key] = val
		}
	}
	return prefixes
}

// TriggerRune returns the default trigger rune for kind, or 0 if unknown.
func TriggerRune(kind TriggerKind) rune {
	return defaultParser.RuneForKind(kind)
}

// RuneForKind returns the configured trigger rune for kind, or 0 if unregistered.
func (p *Parser) RuneForKind(kind TriggerKind) rune {
	p = p.effective()
	if spec, ok := p.byKind[kind]; ok {
		return spec.Rune
	}
	return 0
}

// ParseTriggerWithRefs inspects text at caretRune (a 0-based rune index) and
// returns the active completion trigger immediately preceding the caret, while
// ensuring committed TrackedRef spans followed by prose never reopen a trigger.
func (p *Parser) ParseTriggerWithRefs(text string, caretRune int, refs []TrackedRef) (ActiveTrigger, bool) {
	p = p.effective()
	if text == "" || caretRune <= 0 {
		return ActiveTrigger{}, false
	}
	caretByte, clampedRune := runeToByteOffset(text, caretRune)
	if caretByte == 0 || !isUTF8Boundary(text, caretByte) {
		return ActiveTrigger{}, false
	}

	// Both the query and its forward replacement must stay in the same
	// uncommitted interval, even when references arrive out of order.
	floor, limit := 0, len(text)
	for _, ref := range refs {
		if ref.ByteStart < 0 || ref.ByteEnd > len(text) || ref.ByteEnd <= ref.ByteStart ||
			!isUTF8Boundary(text, ref.ByteStart) || !isUTF8Boundary(text, ref.ByteEnd) {
			continue
		}
		if ref.ByteStart >= caretByte {
			limit = min(limit, ref.ByteStart)
		} else {
			floor = max(floor, ref.ByteEnd)
		}
	}
	pos := caretByte
	curRune := clampedRune
	sawSpace := false

	for pos > floor {
		r, size := utf8.DecodeLastRuneInString(text[:pos])
		if r == '\n' || r == '\r' {
			break
		}
		startByte := pos - size
		startRune := curRune - 1

		if spec, ok := p.byRune[r]; ok && isUTF8Boundary(text, startByte) && (r != utf8.RuneError || size > 1) {
			if (!sawSpace || spec.AllowSpaceInQuery) && p.validTriggerAt(text, startByte, pos, spec) {
				rawQuery := text[pos:caretByte]
				// An earlier query would contain the same invalid whitespace.
				if sawSpace && !validSpaceQuery(rawQuery) {
					break
				}
				query := rawQuery
				categoryFilter := ""
				variantHint := ""
				switch spec.Kind {
				case TriggerEntity:
					categoryFilter, query, variantHint = parseEntityQuery(rawQuery, p.categoryPrefixes)
				case TriggerMention:
					if len(rawQuery) < 3 || !IsDrivePrefix(rawQuery[:2]) || (rawQuery[2] != '/' && rawQuery[2] != '\\') {
						head, rest, found := strings.Cut(rawQuery, ":")
						if category, ok := p.mentionCategoryPrefixes[strings.ToLower(head)]; found && ok {
							categoryFilter, query = category, rest
						}
					}
				}
				replaceByteEnd, replaceRuneEnd := p.scanReplaceEnd(text[:limit], pos, caretByte, clampedRune, spec.Kind)
				return ActiveTrigger{
					Kind:           spec.Kind,
					Rune:           spec.Rune,
					RawQuery:       rawQuery,
					Query:          query,
					CategoryFilter: categoryFilter,
					VariantHint:    variantHint,
					ByteStart:      startByte,
					ByteEnd:        caretByte,
					RuneStart:      startRune,
					RuneEnd:        clampedRune,
					ReplaceByteEnd: replaceByteEnd,
					ReplaceRuneEnd: replaceRuneEnd,
				}, true
			}
		}

		if unicode.IsSpace(r) {
			sawSpace = true
			if !p.hasAllowSpace {
				break
			}
		}

		pos = startByte
		curRune = startRune
	}

	return ActiveTrigger{}, false
}

// IsDrivePrefix reports whether raw is a bare Windows drive designator.
func IsDrivePrefix(raw string) bool {
	return len(raw) == 2 && raw[1] == ':' &&
		((raw[0] >= 'A' && raw[0] <= 'Z') || (raw[0] >= 'a' && raw[0] <= 'z'))
}

// ValidateTrigger reports whether trig still matches text at exact UTF-8 rune
// boundaries before applying a completion or executing an instant command.
func ValidateTrigger(text string, trig ActiveTrigger) bool {
	if trig.Rune == 0 || trig.ByteStart < 0 || trig.ByteEnd < trig.ByteStart || trig.ByteEnd > len(text) {
		return false
	}
	if !isUTF8Boundary(text, trig.ByteStart) || !isUTF8Boundary(text, trig.ByteEnd) {
		return false
	}
	if trig.Explicit && trig.ByteStart != trig.ByteEnd {
		return false
	}
	expected := ""
	if !trig.Explicit {
		expected = string(trig.Rune) + trig.RawQuery
	}
	if text[trig.ByteStart:trig.ByteEnd] != expected {
		return false
	}
	if trig.ReplaceByteEnd != 0 {
		if trig.ReplaceByteEnd < trig.ByteEnd || trig.ReplaceByteEnd > len(text) || !isUTF8Boundary(text, trig.ReplaceByteEnd) {
			return false
		}
	}
	return true
}

// validSpaceQuery rejects obvious prose continuations when a trigger allows
// multi-token space queries (such as double whitespace, tabs, completed
// "#token(variant) prose", or clause punctuation followed by space).
func validSpaceQuery(rawQuery string) bool {
	if rawQuery == "" {
		return true
	}
	var prev rune
	for i, r := range rawQuery {
		if r == '\t' || r == '\n' || r == '\r' {
			return false
		}
		if i > 0 && unicode.IsSpace(r) {
			if unicode.IsSpace(prev) {
				return false
			}
			if prev == ')' || prev == ']' || prev == '}' || prev == ',' || prev == ';' || prev == '!' || prev == '?' || prev == '.' ||
				prev == '，' || prev == '。' || prev == '；' || prev == '！' || prev == '？' || prev == '）' {
				return false
			}
		}
		prev = r
	}
	return true
}

func (p *Parser) scanReplaceEnd(text string, queryStart, caretByte, caretRune int, kind TriggerKind) (int, int) {
	if kind == TriggerMention {
		end := p.mentionEnd(text, queryStart)
		if end >= caretByte {
			return end, caretRune + utf8.RuneCountInString(text[caretByte:end])
		}
	}
	return scanReplaceBody(text, caretByte, caretRune, kind)
}

// mentionEnd accepts one optional category and a drive-qualified path.
// A drive immediately after the sigil takes precedence over a category.
func (p *Parser) mentionEnd(text string, start int) int {
	end, _ := scanReplaceBody(text, start, 0, TriggerMention)
	if end+1 >= len(text) || text[end] != ':' {
		return end
	}
	if !driveAt(text, start, end) {
		if p.mentionCategoryPrefixes[strings.ToLower(text[start:end])] == "" {
			return end
		}
		start = end + 1
		body, _ := scanReplaceBody(text, start, 0, TriggerMention)
		if body == start {
			return end
		}
		end = body
	}
	if driveAt(text, start, end) {
		end, _ = scanReplaceBody(text, end+1, 0, TriggerMention)
	}
	return end
}

func driveAt(text string, start, end int) bool {
	return end+1 < len(text) && IsDrivePrefix(text[start:end+1]) && (text[end+1] == '/' || text[end+1] == '\\')
}

func scanReplaceBody(text string, caretByte, caretRune int, kind TriggerKind) (int, int) {
	pos := caretByte
	runePos := caretRune
	for pos < len(text) {
		r, size := utf8.DecodeRuneInString(text[pos:])
		if unicode.IsSpace(r) || r == '\n' || r == '\r' {
			break
		}
		if r == '.' {
			after := pos + size
			if after >= len(text) {
				break
			}
			nextR, _ := utf8.DecodeRuneInString(text[after:])
			if unicode.IsSpace(nextR) || isSimpleTrailingPunct(nextR) {
				break
			}
		}
		if isReplaceStopRune(r, kind) {
			break
		}
		pos += size
		runePos++
	}
	return pos, runePos
}

func isReplaceStopRune(r rune, kind TriggerKind) bool {
	if kind == TriggerEntity && r == ':' {
		return false
	}
	if isSimpleTrailingPunct(r) {
		return true
	}
	switch r {
	case '(', '[', '{', '<', '>', '`', '（', '「', '『', '【', '《', '〈':
		return true
	default:
		return false
	}
}

func isUTF8Boundary(s string, off int) bool {
	if off == 0 || off == len(s) {
		return true
	}
	if off < 0 || off > len(s) {
		return false
	}
	return utf8.RuneStart(s[off])
}

func clampToRuneBoundary(s string, off int) int {
	if off <= 0 {
		return 0
	}
	if off >= len(s) {
		return len(s)
	}
	for off > 0 && !utf8.RuneStart(s[off]) {
		off--
	}
	return off
}

// DetectLeadingCommand parses a slash command from the start of draft text.
// Only leading horizontal whitespace (' ' or '\t') on line 1 is permitted before
// '/'. Double slashes ("//") and bare "/" return false.
func DetectLeadingCommand(text string) (LeadingCommand, bool) {
	if text == "" {
		return LeadingCommand{}, false
	}
	bytePos := 0
	runePos := 0
	for bytePos < len(text) {
		r, size := utf8.DecodeRuneInString(text[bytePos:])
		if r == ' ' || r == '\t' {
			bytePos += size
			runePos++
			continue
		}
		break
	}
	if bytePos >= len(text) || text[bytePos] != '/' {
		return LeadingCommand{}, false
	}
	startByte := bytePos
	startRune := runePos
	bytePos++ // advance past '/'
	runePos++
	if bytePos >= len(text) {
		return LeadingCommand{}, false
	}
	nextR, _ := utf8.DecodeRuneInString(text[bytePos:])
	if nextR == '/' || unicode.IsSpace(nextR) {
		return LeadingCommand{}, false
	}

	endByte := bytePos
	endRune := runePos
	for endByte < len(text) {
		r, size := utf8.DecodeRuneInString(text[endByte:])
		if unicode.IsSpace(r) {
			break
		}
		endByte += size
		endRune++
	}
	cmd := text[startByte+1 : endByte]
	if cmd == "" {
		return LeadingCommand{}, false
	}
	rawArgs := text[endByte:]
	return LeadingCommand{
		Command:              cmd,
		Token:                text[startByte:endByte],
		Args:                 strings.TrimSpace(rawArgs),
		RawArgs:              rawArgs,
		HasSpaceAfterCommand: len(rawArgs) > 0,
		ByteStart:            startByte,
		ByteEnd:              endByte,
		RuneStart:            startRune,
		RuneEnd:              endRune,
	}, true
}

func (p *Parser) effective() *Parser {
	if p == nil || len(p.byRune) == 0 {
		return defaultParser
	}
	return p
}

func (p *Parser) validTriggerAt(text string, startByte, afterByte int, spec TriggerSpec) bool {
	if spec.StartOnly {
		if !isStartOfDraft(text[:startByte]) {
			return false
		}
	} else if startByte > 0 {
		prevR, _ := utf8.DecodeLastRuneInString(text[:startByte])
		if !isTriggerBoundary(prevR) {
			return false
		}
	}

	if afterByte < len(text) {
		nextR, _ := utf8.DecodeRuneInString(text[afterByte:])
		if spec.RejectDoubleRune && nextR == spec.Rune {
			return false
		}
		if spec.RejectSpaceAfter && (nextR == ' ' || nextR == '\t') {
			return false
		}
	}
	return true
}

func isStartOfDraft(prefix string) bool {
	for _, r := range prefix {
		if r != ' ' && r != '\t' {
			return false
		}
	}
	return true
}

func isTriggerBoundary(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	switch r {
	case '(', '[', '{',
		'（', '「', '『', '【', '《', '〈',
		'，', '。', '、', '：', '；', '！', '？':
		return true
	default:
		return false
	}
}

func parseEntityQuery(raw string, prefixes map[string]string) (categoryFilter, query, variantHint string) {
	idx := strings.IndexByte(raw, ':')
	if idx < 0 {
		return "", raw, ""
	}
	head := raw[:idx]
	rest := raw[idx+1:]
	if cat, ok := prefixes[strings.ToLower(head)]; ok {
		if idx2 := strings.IndexByte(rest, ':'); idx2 >= 0 {
			return cat, rest[:idx2], rest[idx2+1:]
		}
		return cat, rest, ""
	}
	return "", head, rest
}

func runeToByteOffset(s string, runeIdx int) (byteOff int, clampedRune int) {
	if runeIdx <= 0 {
		return 0, 0
	}
	i := 0
	for off := range s {
		if i == runeIdx {
			return off, i
		}
		i++
	}
	return len(s), i
}

func byteToRuneOffset(s string, byteOff int) int {
	if byteOff <= 0 {
		return 0
	}
	if byteOff >= len(s) {
		return utf8.RuneCountInString(s)
	}
	return utf8.RuneCountInString(s[:byteOff])
}
