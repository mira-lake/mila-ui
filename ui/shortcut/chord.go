package shortcut

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// Platform selects modifier glyphs, keycap order, and spoken key names.
type Platform uint8

const (
	// PlatformAuto uses the current runtime's native shortcut convention.
	PlatformAuto Platform = iota
	// PlatformStandard uses Windows and Linux key labels (Ctrl, Alt, ⇧, Super).
	PlatformStandard
	// PlatformMac uses macOS key symbols (⌃, ⌥, ⇧, ⌘).
	PlatformMac
)

// Effective resolves PlatformAuto against the active host environment.
func (p Platform) Effective() Platform {
	if p == PlatformMac || p == PlatformStandard {
		return p
	}
	if hostIsMac() {
		return PlatformMac
	}
	return PlatformStandard
}

// ReservedKind classifies shortcuts that operating systems or browsers commonly intercept.
type ReservedKind uint8

const (
	// ReservedNone indicates an ordinary application-available shortcut.
	ReservedNone ReservedKind = iota
	// ReservedSystem indicates an operating-system shortcut that applications rarely receive.
	ReservedSystem
	// ReservedBrowser indicates a shortcut commonly intercepted by web browsers.
	ReservedBrowser
)

const knownModifiers = ui.Ctrl | ui.Alt | ui.Shift | ui.Super

// Chord represents a normalized keyboard shortcut of modifiers and one non-modifier key.
// The zero value represents an unassigned shortcut.
type Chord struct {
	Modifiers ui.Modifiers
	Key       ui.Key
}

// NewChord returns a normalized Chord, clearing modifiers when key is unassigned or unrecordable.
func NewChord(mods ui.Modifiers, key ui.Key) Chord {
	mods &= knownModifiers
	if !IsRecordableKey(key) {
		return Chord{}
	}
	if (key == ui.KeyTab) && (mods&^ui.Shift) == 0 {
		// Plain Tab and Shift+Tab remain focus navigation rather than shortcut bindings.
		return Chord{}
	}
	return Chord{Modifiers: mods, Key: key}
}

// IsZero reports whether c has no assigned shortcut key.
func (c Chord) IsZero() bool {
	return NewChord(c.Modifiers, c.Key).Key == ui.KeyUnknown
}

// Normalized returns c with unknown modifier bits stripped and invalid keys cleared.
func (c Chord) Normalized() Chord {
	return NewChord(c.Modifiers, c.Key)
}

// Equal reports whether c and other represent the same normalized shortcut.
func (c Chord) Equal(other Chord) bool {
	return c.Normalized() == other.Normalized()
}

// HasModifier reports whether c includes at least one modifier key.
func (c Chord) HasModifier() bool {
	return c.Normalized().Modifiers != 0
}

// PrimaryModifier returns the runtime primary shortcut modifier for platform (Command on macOS, Ctrl elsewhere).
func PrimaryModifier(platform Platform) ui.Modifiers {
	if platform.Effective() == PlatformMac {
		return runtimeModifiers(ui.Super)
	}
	return runtimeModifiers(ui.Ctrl)
}

func swapCtrlSuper(mods ui.Modifiers) ui.Modifiers {
	ctrl := mods&ui.Ctrl != 0
	super := mods&ui.Super != 0
	mods &^= ui.Ctrl | ui.Super
	if ctrl {
		mods |= ui.Super
	}
	if super {
		mods |= ui.Ctrl
	}
	return mods
}

// logicalModifiers maps MyGo runtime modifiers into canonical physical modifiers
// where ui.Ctrl is always Control and ui.Super is always Command/Meta/Super.
func logicalModifiers(mods ui.Modifiers) ui.Modifiers {
	m := mods & knownModifiers
	if webMacSwapsCmd() {
		return swapCtrlSuper(m)
	}
	return m
}

// runtimeModifiers maps canonical physical modifiers into MyGo runtime modifiers.
func runtimeModifiers(logical ui.Modifiers) ui.Modifiers {
	m := logical & knownModifiers
	if webMacSwapsCmd() {
		return swapCtrlSuper(m)
	}
	return m
}

func displayModifiers(mods ui.Modifiers, _ Platform) ui.Modifiers {
	return logicalModifiers(mods)
}

// String formats c into a canonical, platform-independent string such as "Ctrl+Shift+K".
// Unassigned chords return an empty string.
func (c Chord) String() string {
	n := c.Normalized()
	if n.IsZero() {
		return ""
	}
	mods := logicalModifiers(n.Modifiers)
	var parts []string
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&ui.Super != 0 {
		parts = append(parts, "Super")
	}
	parts = append(parts, canonicalKeyName(n.Key))
	return strings.Join(parts, "+")
}

// Parts returns ordered keycap labels for c using the target platform's convention.
func (c Chord) Parts(platform Platform) []string {
	n := c.Normalized()
	if n.IsZero() {
		return nil
	}
	parts := ModifierParts(n.Modifiers, platform)
	parts = append(parts, KeyCap(n.Key, platform))
	return parts
}

// Format returns a compact human-readable shortcut hint suitable for menus and search.
func (c Chord) Format(platform Platform) string {
	n := c.Normalized()
	if n.IsZero() {
		return ""
	}
	eff := platform.Effective()
	parts := c.Parts(platform)
	if eff == PlatformMac {
		return strings.Join(parts, "")
	}
	var out []string
	mods := logicalModifiers(n.Modifiers)
	if mods&ui.Ctrl != 0 {
		out = append(out, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		out = append(out, "Alt")
	}
	if mods&ui.Shift != 0 {
		out = append(out, "Shift")
	}
	if mods&ui.Super != 0 {
		out = append(out, "Super")
	}
	out = append(out, KeyCap(n.Key, eff))
	return strings.Join(out, "+")
}

// Spoken returns an accessible phrase such as "Control + Shift + K" or "Command + Shift + K".
func (c Chord) Spoken(platform Platform) string {
	n := c.Normalized()
	if n.IsZero() {
		return ""
	}
	eff := platform.Effective()
	mods := logicalModifiers(n.Modifiers)
	var words []string
	if eff == PlatformMac {
		if mods&ui.Ctrl != 0 {
			words = append(words, "Control")
		}
		if mods&ui.Alt != 0 {
			words = append(words, "Option")
		}
		if mods&ui.Shift != 0 {
			words = append(words, "Shift")
		}
		if mods&ui.Super != 0 {
			words = append(words, "Command")
		}
	} else {
		if mods&ui.Ctrl != 0 {
			words = append(words, "Control")
		}
		if mods&ui.Alt != 0 {
			words = append(words, "Alt")
		}
		if mods&ui.Shift != 0 {
			words = append(words, "Shift")
		}
		if mods&ui.Super != 0 {
			words = append(words, "Super")
		}
	}
	words = append(words, KeySpoken(n.Key))
	return strings.Join(words, " + ")
}

// Reserved reports whether c is commonly intercepted by the operating system or browser.
func (c Chord) Reserved(platform Platform) ReservedKind {
	n := c.Normalized()
	if n.IsZero() {
		return ReservedNone
	}
	eff := platform.Effective()
	mods := logicalModifiers(n.Modifiers)
	if eff == PlatformMac {
		if mods == ui.Super && (n.Key == ui.KeyTab || n.Key == ui.KeySpace || n.Key == ui.KeyQ || n.Key == ui.KeyH) {
			return ReservedSystem
		}
		if mods == (ui.Ctrl|ui.Super) && n.Key == ui.KeyQ {
			return ReservedSystem
		}
	} else {
		if mods == ui.Alt && (n.Key == ui.KeyTab || n.Key == ui.KeyF4) {
			return ReservedSystem
		}
		if mods == (ui.Ctrl|ui.Alt) && n.Key == ui.KeyDelete {
			return ReservedSystem
		}
		if mods == ui.Super && (n.Key == ui.KeyL || n.Key == ui.KeyD || n.Key == ui.KeyTab) {
			return ReservedSystem
		}
	}
	primary := ui.Ctrl
	if eff == PlatformMac {
		primary = ui.Super
	}
	if mods == primary && (n.Key == ui.KeyW || n.Key == ui.KeyT || n.Key == ui.KeyN) {
		return ReservedBrowser
	}
	if mods == (primary|ui.Shift) && (n.Key == ui.KeyN || n.Key == ui.KeyT || n.Key == ui.KeyW) {
		return ReservedBrowser
	}
	if mods == 0 && (n.Key == ui.KeyF11 || n.Key == ui.KeyF12) {
		return ReservedBrowser
	}
	return ReservedNone
}

// ModifierParts returns ordered keycap tokens for held or bound modifiers.
func ModifierParts(mods ui.Modifiers, platform Platform) []string {
	eff := platform.Effective()
	m := logicalModifiers(mods)
	var parts []string
	if eff == PlatformMac {
		if m&ui.Ctrl != 0 {
			parts = append(parts, "⌃")
		}
		if m&ui.Alt != 0 {
			parts = append(parts, "⌥")
		}
		if m&ui.Shift != 0 {
			parts = append(parts, "⇧")
		}
		if m&ui.Super != 0 {
			parts = append(parts, "⌘")
		}
		return parts
	}
	if m&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if m&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if m&ui.Shift != 0 {
		parts = append(parts, "⇧")
	}
	if m&ui.Super != 0 {
		parts = append(parts, "Super")
	}
	return parts
}

// ParseChord parses a shortcut string such as "Ctrl+Shift+K" or "mod+k" for PlatformAuto.
func ParseChord(text string) (Chord, bool) {
	return ParseChordFor(text, PlatformAuto)
}

// ParseChordFor parses a shortcut string using platform to resolve portable "mod" tokens.
// Empty or whitespace-only text parses as the unassigned zero Chord with ok == true.
func ParseChordFor(text string, platform Platform) (Chord, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Chord{}, true
	}
	tokens := splitChordTokens(trimmed)
	if len(tokens) == 0 {
		return Chord{}, false
	}
	var mods ui.Modifiers
	var key ui.Key
	for _, raw := range tokens {
		tok := strings.ToLower(strings.TrimSpace(raw))
		if tok == "" {
			return Chord{}, false
		}
		switch tok {
		case "mod", "primary":
			m := PrimaryModifier(platform)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		case "ctrl", "control", "⌃":
			m := runtimeModifiers(ui.Ctrl)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		case "alt", "opt", "option", "⌥":
			if mods&ui.Alt != 0 {
				return Chord{}, false
			}
			mods |= ui.Alt
		case "shift", "⇧":
			if mods&ui.Shift != 0 {
				return Chord{}, false
			}
			mods |= ui.Shift
		case "super", "meta", "cmd", "command", "win", "⌘":
			m := runtimeModifiers(ui.Super)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		default:
			if key != ui.KeyUnknown {
				return Chord{}, false
			}
			parsed, ok := parseKeyToken(tok)
			if !ok {
				return Chord{}, false
			}
			key = parsed
		}
	}
	if key == ui.KeyUnknown {
		return Chord{}, false
	}
	chord := NewChord(mods, key)
	if chord.IsZero() {
		return Chord{}, false
	}
	return chord, true
}

// MustParseChord parses text with ParseChord and panics if text is malformed.
func MustParseChord(text string) Chord {
	c, ok := ParseChord(text)
	if !ok {
		panic("shortcut: invalid chord " + text)
	}
	return c
}

func splitChordTokens(s string) []string {
	// Support "+"-joined tokens while preserving "+" / "plus" as a trailing key token (e.g. "Ctrl++").
	var out []string
	appendToken := func(token string) {
		token = strings.TrimSpace(token)
		// macOS modifier glyphs can be adjacent to each other and the key.
		for token != "" {
			r, size := utf8.DecodeRuneInString(token)
			if !strings.ContainsRune("⌃⌥⇧⌘", r) {
				break
			}
			out = append(out, token[:size])
			token = strings.TrimSpace(token[size:])
			if token == "" {
				return
			}
		}
		out = append(out, token)
	}
	var cur strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '+' {
			if cur.Len() == 0 {
				out = append(out, "+")
				continue
			}
			appendToken(cur.String())
			cur.Reset()
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		appendToken(cur.String())
	}
	return out
}

// IsFunctionKey reports whether key is one of F1 through F12.
func IsFunctionKey(key ui.Key) bool {
	return key >= ui.KeyF1 && key <= ui.KeyF12
}

// IsRecordableKey reports whether key is a named non-modifier key supported by Chord.
func IsRecordableKey(key ui.Key) bool {
	if key == ui.KeyUnknown {
		return false
	}
	if key >= ui.KeyA && key <= ui.KeyZ {
		return true
	}
	if key >= ui.Key0 && key <= ui.Key9 {
		return true
	}
	if IsFunctionKey(key) {
		return true
	}
	switch key {
	case ui.KeyEnter, ui.KeyEscape, ui.KeyBackspace, ui.KeyTab, ui.KeySpace,
		ui.KeyDelete, ui.KeyInsert, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown,
		ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown,
		ui.KeyMinus, ui.KeyEqual, ui.KeyComma, ui.KeyPeriod, ui.KeySlash,
		ui.KeySemicolon, ui.KeyQuote, ui.KeyBracketLeft, ui.KeyBracketRight,
		ui.KeyBackslash, ui.KeyBackquote, ui.KeyContextMenu, ui.KeyBack, ui.KeyForward:
		return true
	}
	return false
}

var recordableChords = func() []Chord {
	keys := make([]ui.Key, 0, 72)
	// Place Escape, Backspace, and Delete first so cancel/clear keys at mask 0
	// resolve at the front of the slice without registering later chords.
	keys = append(keys,
		ui.KeyEscape, ui.KeyBackspace, ui.KeyDelete,
		ui.KeyEnter, ui.KeyTab, ui.KeySpace,
		ui.KeyInsert, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown,
		ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown,
		ui.KeyMinus, ui.KeyEqual, ui.KeyComma, ui.KeyPeriod, ui.KeySlash,
		ui.KeySemicolon, ui.KeyQuote, ui.KeyBracketLeft, ui.KeyBracketRight,
		ui.KeyBackslash, ui.KeyBackquote, ui.KeyContextMenu, ui.KeyBack, ui.KeyForward,
	)
	for k := ui.KeyA; k <= ui.KeyZ; k++ {
		keys = append(keys, k)
	}
	for k := ui.Key0; k <= ui.Key9; k++ {
		keys = append(keys, k)
	}
	for k := ui.KeyF1; k <= ui.KeyF12; k++ {
		keys = append(keys, k)
	}
	chords := make([]Chord, 0, len(keys)*16)
	for mask := ui.Modifiers(0); mask <= knownModifiers; mask++ {
		for _, k := range keys {
			if k == ui.KeyTab && (mask&^ui.Shift) == 0 {
				continue
			}
			chords = append(chords, Chord{Modifiers: mask, Key: k})
		}
	}
	return chords
}()

// ResolveEventKey extracts the normalized non-modifier key from an InputKeyDown or InputKeyUp event,
// falling back to PhysicalKey or Code when layout translation leaves Key unknown.
func ResolveEventKey(ev ui.InputEvent) ui.Key {
	if ev.Kind != ui.InputKeyDown && ev.Kind != ui.InputKeyUp {
		return ui.KeyUnknown
	}
	if IsRecordableKey(ev.Key) {
		return ev.Key
	}
	if IsRecordableKey(ev.PhysicalKey) {
		return ev.PhysicalKey
	}
	return keyFromCode(ev.Code)
}

// EventChord converts a non-repeating InputKeyDown event into a normalized Chord.
// Text, IME composition, repeat events, bare Tab/Shift+Tab, and modifier-only presses return false.
func EventChord(ev ui.InputEvent) (Chord, bool) {
	if ev.Kind != ui.InputKeyDown || ev.Repeat {
		return Chord{}, false
	}
	key := ResolveEventKey(ev)
	chord := NewChord(ev.Mods, key)
	if chord.IsZero() {
		return Chord{}, false
	}
	return chord, true
}

// MatchEvent reports whether an InputKeyDown event matches target without key repeat.
func MatchEvent(ev ui.InputEvent, target Chord) bool {
	t := target.Normalized()
	if t.IsZero() {
		return false
	}
	got, ok := EventChord(ev)
	return ok && got.Equal(t)
}

func keyFromCode(code ui.KeyCode) ui.Key {
	if code >= ui.CodeKeyA && code <= ui.CodeKeyZ {
		return ui.KeyA + ui.Key(code-ui.CodeKeyA)
	}
	if code >= ui.CodeDigit1 && code <= ui.CodeDigit9 {
		return ui.Key1 + ui.Key(code-ui.CodeDigit1)
	}
	if code == ui.CodeDigit0 {
		return ui.Key0
	}
	if code >= ui.CodeF1 && code <= ui.CodeF12 {
		return ui.KeyF1 + ui.Key(code-ui.CodeF1)
	}
	switch code {
	case ui.CodeEnter, ui.CodeNumpadEnter:
		return ui.KeyEnter
	case ui.CodeEscape:
		return ui.KeyEscape
	case ui.CodeBackspace:
		return ui.KeyBackspace
	case ui.CodeTab:
		return ui.KeyTab
	case ui.CodeSpace:
		return ui.KeySpace
	case ui.CodeMinus, ui.CodeNumpadSubtract:
		return ui.KeyMinus
	case ui.CodeEqual, ui.CodeNumpadEqual, ui.CodeNumpadAdd:
		return ui.KeyEqual
	case ui.CodeBracketLeft:
		return ui.KeyBracketLeft
	case ui.CodeBracketRight:
		return ui.KeyBracketRight
	case ui.CodeBackslash:
		return ui.KeyBackslash
	case ui.CodeSemicolon:
		return ui.KeySemicolon
	case ui.CodeQuote:
		return ui.KeyQuote
	case ui.CodeBackquote:
		return ui.KeyBackquote
	case ui.CodeComma:
		return ui.KeyComma
	case ui.CodePeriod, ui.CodeNumpadDecimal:
		return ui.KeyPeriod
	case ui.CodeSlash, ui.CodeNumpadDivide:
		return ui.KeySlash
	case ui.CodeDelete:
		return ui.KeyDelete
	case ui.CodeInsert:
		return ui.KeyInsert
	case ui.CodeHome:
		return ui.KeyHome
	case ui.CodeEnd:
		return ui.KeyEnd
	case ui.CodePageUp:
		return ui.KeyPageUp
	case ui.CodePageDown:
		return ui.KeyPageDown
	case ui.CodeArrowLeft:
		return ui.KeyLeft
	case ui.CodeArrowRight:
		return ui.KeyRight
	case ui.CodeArrowUp:
		return ui.KeyUp
	case ui.CodeArrowDown:
		return ui.KeyDown
	}
	return ui.KeyUnknown
}

// KeyCap returns the compact visual cap label for key on platform.
func KeyCap(key ui.Key, platform Platform) string {
	if key >= ui.KeyA && key <= ui.KeyZ {
		return string(rune('A' + (key - ui.KeyA)))
	}
	if key >= ui.Key0 && key <= ui.Key9 {
		return string(rune('0' + (key - ui.Key0)))
	}
	if key >= ui.KeyF1 && key <= ui.KeyF9 {
		return "F" + string(rune('1'+(key-ui.KeyF1)))
	}
	switch key {
	case ui.KeyF10:
		return "F10"
	case ui.KeyF11:
		return "F11"
	case ui.KeyF12:
		return "F12"
	case ui.KeyEnter:
		return "↵"
	case ui.KeyEscape:
		if platform.Effective() == PlatformMac {
			return "⎋"
		}
		return "Esc"
	case ui.KeyBackspace:
		return "⌫"
	case ui.KeyDelete:
		if platform.Effective() == PlatformMac {
			return "⌦"
		}
		return "Del"
	case ui.KeyTab:
		return "⇥"
	case ui.KeySpace:
		return "Space"
	case ui.KeyInsert:
		return "Ins"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PgUp"
	case ui.KeyPageDown:
		return "PgDn"
	case ui.KeyLeft:
		return "←"
	case ui.KeyRight:
		return "→"
	case ui.KeyUp:
		return "↑"
	case ui.KeyDown:
		return "↓"
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return `\`
	case ui.KeyBackquote:
		return "`"
	case ui.KeyContextMenu:
		return "Menu"
	case ui.KeyBack:
		return "Back"
	case ui.KeyForward:
		return "Forward"
	}
	return "?"
}

// KeySpoken returns a screen-reader friendly English key name for key.
func KeySpoken(key ui.Key) string {
	if key >= ui.KeyA && key <= ui.KeyZ {
		return string(rune('A' + (key - ui.KeyA)))
	}
	if key >= ui.Key0 && key <= ui.Key9 {
		return string(rune('0' + (key - ui.Key0)))
	}
	if IsFunctionKey(key) {
		return KeyCap(key, PlatformStandard)
	}
	switch key {
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyEscape:
		return "Escape"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyTab:
		return "Tab"
	case ui.KeySpace:
		return "Space"
	case ui.KeyInsert:
		return "Insert"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "Page Up"
	case ui.KeyPageDown:
		return "Page Down"
	case ui.KeyLeft:
		return "Left Arrow"
	case ui.KeyRight:
		return "Right Arrow"
	case ui.KeyUp:
		return "Up Arrow"
	case ui.KeyDown:
		return "Down Arrow"
	case ui.KeyMinus:
		return "Minus"
	case ui.KeyEqual:
		return "Equals"
	case ui.KeyComma:
		return "Comma"
	case ui.KeyPeriod:
		return "Period"
	case ui.KeySlash:
		return "Slash"
	case ui.KeySemicolon:
		return "Semicolon"
	case ui.KeyQuote:
		return "Quote"
	case ui.KeyBracketLeft:
		return "Left Bracket"
	case ui.KeyBracketRight:
		return "Right Bracket"
	case ui.KeyBackslash:
		return "Backslash"
	case ui.KeyBackquote:
		return "Backquote"
	case ui.KeyContextMenu:
		return "Context Menu"
	case ui.KeyBack:
		return "Back"
	case ui.KeyForward:
		return "Forward"
	}
	return "Key"
}

func canonicalKeyName(key ui.Key) string {
	if key >= ui.KeyA && key <= ui.KeyZ {
		return string(rune('A' + (key - ui.KeyA)))
	}
	if key >= ui.Key0 && key <= ui.Key9 {
		return string(rune('0' + (key - ui.Key0)))
	}
	if IsFunctionKey(key) {
		return KeyCap(key, PlatformStandard)
	}
	switch key {
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyEscape:
		return "Escape"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyTab:
		return "Tab"
	case ui.KeySpace:
		return "Space"
	case ui.KeyInsert:
		return "Insert"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PageUp"
	case ui.KeyPageDown:
		return "PageDown"
	case ui.KeyLeft:
		return "ArrowLeft"
	case ui.KeyRight:
		return "ArrowRight"
	case ui.KeyUp:
		return "ArrowUp"
	case ui.KeyDown:
		return "ArrowDown"
	case ui.KeyMinus:
		return "Minus"
	case ui.KeyEqual:
		return "Equal"
	case ui.KeyComma:
		return "Comma"
	case ui.KeyPeriod:
		return "Period"
	case ui.KeySlash:
		return "Slash"
	case ui.KeySemicolon:
		return "Semicolon"
	case ui.KeyQuote:
		return "Quote"
	case ui.KeyBracketLeft:
		return "BracketLeft"
	case ui.KeyBracketRight:
		return "BracketRight"
	case ui.KeyBackslash:
		return "Backslash"
	case ui.KeyBackquote:
		return "Backquote"
	case ui.KeyContextMenu:
		return "ContextMenu"
	case ui.KeyBack:
		return "BrowserBack"
	case ui.KeyForward:
		return "BrowserForward"
	}
	return "Unknown"
}

func parseKeyToken(tok string) (ui.Key, bool) {
	if len(tok) == 1 {
		b := tok[0]
		if b >= 'a' && b <= 'z' {
			return ui.KeyA + ui.Key(b-'a'), true
		}
		if b >= '0' && b <= '9' {
			return ui.Key0 + ui.Key(b-'0'), true
		}
		switch b {
		case '-', '_':
			return ui.KeyMinus, true
		case '=', '+':
			return ui.KeyEqual, true
		case ',':
			return ui.KeyComma, true
		case '.':
			return ui.KeyPeriod, true
		case '/', '?':
			return ui.KeySlash, true
		case ';', ':':
			return ui.KeySemicolon, true
		case '\'', '"':
			return ui.KeyQuote, true
		case '[':
			return ui.KeyBracketLeft, true
		case ']':
			return ui.KeyBracketRight, true
		case '\\':
			return ui.KeyBackslash, true
		case '`', '~':
			return ui.KeyBackquote, true
		}
	}
	switch tok {
	case "f1":
		return ui.KeyF1, true
	case "f2":
		return ui.KeyF2, true
	case "f3":
		return ui.KeyF3, true
	case "f4":
		return ui.KeyF4, true
	case "f5":
		return ui.KeyF5, true
	case "f6":
		return ui.KeyF6, true
	case "f7":
		return ui.KeyF7, true
	case "f8":
		return ui.KeyF8, true
	case "f9":
		return ui.KeyF9, true
	case "f10":
		return ui.KeyF10, true
	case "f11":
		return ui.KeyF11, true
	case "f12":
		return ui.KeyF12, true
	case "enter", "return", "↵":
		return ui.KeyEnter, true
	case "esc", "escape", "⎋":
		return ui.KeyEscape, true
	case "backspace", "⌫":
		return ui.KeyBackspace, true
	case "del", "delete", "⌦":
		return ui.KeyDelete, true
	case "tab", "⇥":
		return ui.KeyTab, true
	case "space", "spacebar":
		return ui.KeySpace, true
	case "ins", "insert":
		return ui.KeyInsert, true
	case "home":
		return ui.KeyHome, true
	case "end":
		return ui.KeyEnd, true
	case "pgup", "pageup":
		return ui.KeyPageUp, true
	case "pgdn", "pagedown":
		return ui.KeyPageDown, true
	case "left", "arrowleft", "←":
		return ui.KeyLeft, true
	case "right", "arrowright", "→":
		return ui.KeyRight, true
	case "up", "arrowup", "↑":
		return ui.KeyUp, true
	case "down", "arrowdown", "↓":
		return ui.KeyDown, true
	case "minus":
		return ui.KeyMinus, true
	case "equal", "equals", "plus":
		return ui.KeyEqual, true
	case "comma":
		return ui.KeyComma, true
	case "period", "dot":
		return ui.KeyPeriod, true
	case "slash":
		return ui.KeySlash, true
	case "semicolon":
		return ui.KeySemicolon, true
	case "quote", "apostrophe":
		return ui.KeyQuote, true
	case "bracketleft", "lbracket":
		return ui.KeyBracketLeft, true
	case "bracketright", "rbracket":
		return ui.KeyBracketRight, true
	case "backslash":
		return ui.KeyBackslash, true
	case "backquote", "grave", "backtick":
		return ui.KeyBackquote, true
	case "contextmenu", "menu":
		return ui.KeyContextMenu, true
	case "browserback", "back":
		return ui.KeyBack, true
	case "browserforward", "forward":
		return ui.KeyForward, true
	}
	return ui.KeyUnknown, false
}
