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

// ParserConfig customizes trigger specs and '#' shorthand category prefixes.
type ParserConfig struct {
	// Triggers replaces the built-in four-symbol trigger specs when non-empty.
	Triggers []TriggerSpec
	// ExtraTriggers registers additional custom triggers (or overrides a
	// built-in trigger sharing the same Rune).
	ExtraTriggers []TriggerSpec
	// CategoryPrefixes maps lowercase shorthand prefixes inside '#' queries to
	// category identifiers (defaults: "m" -> "model", "s" -> "session").
	CategoryPrefixes map[string]string
}

// ActiveTrigger describes an active symbol-triggered completion span ending at
// the current caret position.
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
	byRune           map[rune]TriggerSpec
	byKind           map[TriggerKind]TriggerSpec
	categoryPrefixes map[string]string
	hasAllowSpace    bool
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
			Kind:             TriggerEntity,
			Rune:             '#',
			RejectDoubleRune: true,
			RejectSpaceAfter: true,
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

// NewParser builds a Parser with the provided configuration.
func NewParser(cfg ParserConfig) *Parser {
	specs := cfg.Triggers
	if len(specs) == 0 {
		specs = DefaultTriggers()
	}
	p := &Parser{
		byRune:           make(map[rune]TriggerSpec, len(specs)+len(cfg.ExtraTriggers)),
		byKind:           make(map[TriggerKind]TriggerSpec, len(specs)+len(cfg.ExtraTriggers)),
		categoryPrefixes: DefaultCategoryPrefixes(),
	}
	addSpec := func(s TriggerSpec) {
		if s.Rune == 0 || s.Kind == TriggerNone {
			return
		}
		p.byRune[s.Rune] = s
		p.byKind[s.Kind] = s
		if s.AllowSpaceInQuery {
			p.hasAllowSpace = true
		}
	}
	for _, s := range specs {
		addSpec(s)
	}
	for _, s := range cfg.ExtraTriggers {
		addSpec(s)
	}
	if len(cfg.CategoryPrefixes) > 0 {
		p.categoryPrefixes = make(map[string]string, len(cfg.CategoryPrefixes))
		for k, v := range cfg.CategoryPrefixes {
			key := strings.ToLower(strings.TrimSpace(k))
			val := strings.TrimSpace(v)
			if key != "" && val != "" {
				p.categoryPrefixes[key] = val
			}
		}
	}
	return p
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

// ParseTrigger parses an active trigger at caretRune using the default parser.
func ParseTrigger(text string, caretRune int) (ActiveTrigger, bool) {
	return defaultParser.ParseTrigger(text, caretRune)
}

// ParseTrigger inspects text at caretRune (a 0-based rune index) and returns
// the active completion trigger immediately preceding the caret, if any.
func (p *Parser) ParseTrigger(text string, caretRune int) (ActiveTrigger, bool) {
	p = p.effective()
	if text == "" || caretRune <= 0 {
		return ActiveTrigger{}, false
	}
	caretByte, clampedRune := runeToByteOffset(text, caretRune)
	if caretByte == 0 {
		return ActiveTrigger{}, false
	}

	pos := caretByte
	curRune := clampedRune
	sawSpace := false

	for pos > 0 {
		r, size := utf8.DecodeLastRuneInString(text[:pos])
		if r == '\n' || r == '\r' {
			break
		}
		startByte := pos - size
		startRune := curRune - 1

		if spec, ok := p.byRune[r]; ok {
			if (!sawSpace || spec.AllowSpaceInQuery) && p.validTriggerAt(text, startByte, pos, spec) {
				rawQuery := text[pos:caretByte]
				query := rawQuery
				categoryFilter := ""
				variantHint := ""
				if spec.Kind == TriggerEntity {
					categoryFilter, query, variantHint = parseEntityQuery(rawQuery, p.categoryPrefixes)
				}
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
