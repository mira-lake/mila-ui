package shortcut

import (
	"strconv"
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
	// Swapping Control and Super is its own inverse.
	return logicalModifiers(logical)
}

type modifierName struct {
	bit            ui.Modifiers
	token, macCap  string
	standardCap    string
	standardSpoken string
	macSpoken      string
}

var modifierNames = [...]modifierName{
	{ui.Ctrl, "Ctrl", "⌃", "Ctrl", "Control", "Control"},
	{ui.Alt, "Alt", "⌥", "Alt", "Alt", "Option"},
	{ui.Shift, "Shift", "⇧", "⇧", "Shift", "Shift"},
	{ui.Super, "Super", "⌘", "Super", "Super", "Command"},
}

func (m modifierName) cap(platform Platform) string {
	if platform == PlatformMac {
		return m.macCap
	}
	return m.standardCap
}

// String formats c into a canonical, platform-independent string such as "Ctrl+Shift+K".
// Unassigned chords return an empty string.
func (c Chord) String() string {
	n := c.Normalized()
	if n.Key == ui.KeyUnknown {
		return ""
	}
	var parts [5]string
	return strings.Join(append(appendModifierTokens(parts[:0], n.Modifiers), canonicalKeyName(n.Key)), "+")
}

// Parts returns ordered keycap labels for c using the target platform's convention.
func (c Chord) Parts(platform Platform) []string {
	n := c.Normalized()
	if n.Key == ui.KeyUnknown {
		return nil
	}
	return append(ModifierParts(n.Modifiers, platform), KeyCap(n.Key, platform))
}

// Format returns a compact human-readable shortcut hint suitable for menus and search.
func (c Chord) Format(platform Platform) string {
	n := c.Normalized()
	if n.Key == ui.KeyUnknown {
		return ""
	}
	var parts [5]string
	if platform.Effective() == PlatformMac {
		return strings.Join(append(appendModifierCaps(parts[:0], n.Modifiers, PlatformMac), KeyCap(n.Key, PlatformMac)), "")
	}
	return strings.Join(append(appendModifierTokens(parts[:0], n.Modifiers), KeyCap(n.Key, PlatformStandard)), "+")
}

// Spoken returns an accessible phrase such as "Control + Shift + K" or "Command + Shift + K".
func (c Chord) Spoken(platform Platform) string {
	n := c.Normalized()
	if n.Key == ui.KeyUnknown {
		return ""
	}
	eff, mods := platform.Effective(), logicalModifiers(n.Modifiers)
	var parts [5]string
	out := parts[:0]
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			word := m.standardSpoken
			if eff == PlatformMac {
				word = m.macSpoken
			}
			out = append(out, word)
		}
	}
	return strings.Join(append(out, KeySpoken(n.Key)), " + ")
}

func appendModifierTokens(dst []string, mods ui.Modifiers) []string {
	mods = logicalModifiers(mods)
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			dst = append(dst, m.token)
		}
	}
	return dst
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
	return appendModifierCaps(nil, mods, platform.Effective())
}

func appendModifierCaps(dst []string, mods ui.Modifiers, platform Platform) []string {
	mods = logicalModifiers(mods)
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			dst = append(dst, m.cap(platform))
		}
	}
	return dst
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
	var tokens []string
	for {
		// A terminal "+" is a literal key, as in "+" or "Ctrl++".
		if s == "+" {
			return append(tokens, s)
		}
		part, rest, more := strings.Cut(s, "+")
		part = strings.TrimSpace(part)
		if part == "" {
			return nil
		}
		// macOS modifier glyphs can be adjacent to each other and the key.
		for part != "" {
			r, size := utf8.DecodeRuneInString(part)
			if !strings.ContainsRune("⌃⌥⇧⌘", r) {
				tokens = append(tokens, part)
				break
			}
			tokens = append(tokens, part[:size])
			part = strings.TrimSpace(part[size:])
		}
		if !more {
			return tokens
		}
		s = strings.TrimSpace(rest)
	}
}

// IsFunctionKey reports whether key is one of F1 through F12.
func IsFunctionKey(key ui.Key) bool {
	return key >= ui.KeyF1 && key <= ui.KeyF12
}

// IsRecordableKey reports whether key is a named non-modifier key supported by Chord.
func IsRecordableKey(key ui.Key) bool {
	return key >= ui.KeyA && key <= ui.KeyZ || key >= ui.Key0 && key <= ui.Key9 ||
		IsFunctionKey(key) || key < ui.Key(len(namedKeys)) && namedKeys[key].token != ""
}

var recordableChords = func() []Chord {
	keys := []ui.Key{ui.KeyEscape, ui.KeyBackspace, ui.KeyDelete}
	// Register cancel and clear keys first, since they end capture.
	for k := ui.Key(1); k < ui.Key(len(namedKeys)); k++ {
		if IsRecordableKey(k) && k != ui.KeyEscape && k != ui.KeyBackspace && k != ui.KeyDelete {
			keys = append(keys, k)
		}
	}
	chords := make([]Chord, 0, len(keys)*16)
	for mask := ui.Modifiers(0); mask <= knownModifiers; mask++ {
		for _, k := range keys {
			if k != ui.KeyTab || mask&^ui.Shift != 0 {
				chords = append(chords, Chord{Modifiers: mask, Key: k})
			}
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
	if code >= ui.CodeNumpad1 && code <= ui.CodeNumpad9 {
		return ui.Key1 + ui.Key(code-ui.CodeNumpad1)
	}
	if code == ui.CodeDigit0 || code == ui.CodeNumpad0 {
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
	case ui.CodeContextMenu:
		return ui.KeyContextMenu
	}
	return ui.KeyUnknown
}

// A named key's storage token and cap are accepted by the
// parser. Keep additional aliases here with their display and storage forms.
var namedKeys = [ui.KeyForward + 1]struct {
	token, cap, macCap, spoken, aliases string
}{
	ui.KeyEnter:        {"Enter", "↵", "", "", "return"},
	ui.KeyEscape:       {"Escape", "Esc", "⎋", "", ""},
	ui.KeyBackspace:    {"Backspace", "⌫", "", "", ""},
	ui.KeyTab:          {"Tab", "⇥", "", "", ""},
	ui.KeySpace:        {"Space", "", "", "", "spacebar"},
	ui.KeyDelete:       {"Delete", "Del", "⌦", "", ""},
	ui.KeyInsert:       {"Insert", "Ins", "", "", ""},
	ui.KeyHome:         {"Home", "", "", "", ""},
	ui.KeyEnd:          {"End", "", "", "", ""},
	ui.KeyPageUp:       {"PageUp", "PgUp", "", "Page Up", ""},
	ui.KeyPageDown:     {"PageDown", "PgDn", "", "Page Down", ""},
	ui.KeyLeft:         {"ArrowLeft", "←", "", "Left Arrow", "left"},
	ui.KeyRight:        {"ArrowRight", "→", "", "Right Arrow", "right"},
	ui.KeyUp:           {"ArrowUp", "↑", "", "Up Arrow", "up"},
	ui.KeyDown:         {"ArrowDown", "↓", "", "Down Arrow", "down"},
	ui.KeyMinus:        {"Minus", "-", "", "", "_"},
	ui.KeyEqual:        {"Equal", "=", "", "Equals", "+ plus"},
	ui.KeyComma:        {"Comma", ",", "", "", ""},
	ui.KeyPeriod:       {"Period", ".", "", "", "dot"},
	ui.KeySlash:        {"Slash", "/", "", "", "?"},
	ui.KeySemicolon:    {"Semicolon", ";", "", "", ":"},
	ui.KeyQuote:        {"Quote", "'", "", "", `" apostrophe`},
	ui.KeyBracketLeft:  {"BracketLeft", "[", "", "Left Bracket", "lbracket"},
	ui.KeyBracketRight: {"BracketRight", "]", "", "Right Bracket", "rbracket"},
	ui.KeyBackslash:    {"Backslash", `\`, "", "", ""},
	ui.KeyBackquote:    {"Backquote", "`", "", "", "~ grave backtick"},
	ui.KeyContextMenu:  {"ContextMenu", "Menu", "", "Context Menu", ""},
	ui.KeyBack:         {"BrowserBack", "Back", "", "Back", ""},
	ui.KeyForward:      {"BrowserForward", "Forward", "", "Forward", ""},
}

func basicKeyName(key ui.Key) string {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0' + key - ui.Key0))
	case IsFunctionKey(key):
		return "F" + strconv.Itoa(int(key-ui.KeyF1)+1)
	}
	return ""
}

// KeyCap returns the compact visual cap label for key on platform.
func KeyCap(key ui.Key, platform Platform) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= ui.Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "?"
	}
	names := namedKeys[key]
	if names.macCap != "" && platform.Effective() == PlatformMac {
		return names.macCap
	}
	if names.cap != "" {
		return names.cap
	}
	return names.token
}

// KeySpoken returns a screen-reader friendly English key name for key.
func KeySpoken(key ui.Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= ui.Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "Key"
	}
	if spoken := namedKeys[key].spoken; spoken != "" {
		return spoken
	}
	return namedKeys[key].token
}

func canonicalKeyName(key ui.Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	return namedKeys[key].token // The chord is already normalized.
}

var parsedKeys = func() map[string]ui.Key {
	keys := make(map[string]ui.Key)
	for k := ui.Key(1); k < ui.Key(len(namedKeys)); k++ {
		names := namedKeys[k]
		for _, name := range []string{basicKeyName(k), names.token, names.cap, names.macCap} {
			if name != "" {
				keys[strings.ToLower(name)] = k
			}
		}
		for _, alias := range strings.Fields(names.aliases) {
			keys[alias] = k
		}
	}
	return keys
}()

func parseKeyToken(tok string) (ui.Key, bool) {
	key, ok := parsedKeys[tok]
	return key, ok
}
