package shortcutcore

import "strings"

// HostEnv describes host runtime conventions that affect PlatformAuto
// resolution, macOS web Ctrl/Super modifier mapping, and macOS Edit-menu
// command capture.
type HostEnv struct {
	// IsMac reports whether the active host uses macOS shortcut conventions.
	IsMac bool
	// SwapCtrlSuper reports whether the host runtime swaps physical Control and
	// Command/Super bits (as on macOS browser targets where DOM metaKey maps to
	// runtime Ctrl and ctrlKey maps to runtime Super).
	SwapCtrlSuper bool
	// DarwinEditCommands reports whether native macOS Edit-menu commands
	// (copy, cut, paste, selectAll, undo, redo) may arrive in place of key-down.
	DarwinEditCommands bool
}

// Platform selects modifier glyphs, keycap order, and spoken key names.
type Platform uint8

const (
	// PlatformAuto uses the active host environment's native shortcut convention.
	PlatformAuto Platform = iota
	// PlatformStandard uses Windows and Linux key labels (Ctrl, Alt, Shift, Super).
	PlatformStandard
	// PlatformMac uses macOS key symbols (⌃, ⌥, ⇧, ⌘).
	PlatformMac
)

// Effective resolves PlatformAuto against env.
func (p Platform) Effective(env HostEnv) Platform {
	if p == PlatformMac || p == PlatformStandard {
		return p
	}
	if env.IsMac {
		return PlatformMac
	}
	return PlatformStandard
}

// Modifiers is a bitmask of keyboard modifier keys.
type Modifiers uint8

const (
	// ModShift represents the Shift modifier.
	ModShift Modifiers = 1 << iota
	// ModCtrl represents the Control modifier (or physical Command on swapped macOS web).
	ModCtrl
	// ModAlt represents the Alt / Option modifier.
	ModAlt
	// ModSuper represents Command on macOS and Super / Windows elsewhere (or physical Control on swapped macOS web).
	ModSuper
)

const knownModifiers = ModShift | ModCtrl | ModAlt | ModSuper

// Key identifies a layout-resolved keyboard key.
type Key uint16

// Named keyboard keys supported by Chord.
const (
	KeyUnknown Key = iota
	KeyEnter
	KeyEscape
	KeyBackspace
	KeyTab
	KeySpace
	KeyDelete
	KeyInsert
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyMinus
	KeyEqual
	KeyComma
	KeyPeriod
	KeySlash
	KeySemicolon
	KeyQuote
	KeyBracketLeft
	KeyBracketRight
	KeyBackslash
	KeyBackquote
	KeyContextMenu
	Key0
	Key1
	_ // Key2
	_ // Key3
	_ // Key4
	_ // Key5
	_ // Key6
	_ // Key7
	_ // Key8
	Key9
	KeyA
	_ // KeyB
	KeyC
	KeyD
	_ // KeyE
	_ // KeyF
	_ // KeyG
	KeyH
	_ // KeyI
	keyJ
	keyK
	KeyL
	_ // KeyM
	KeyN
	_ // KeyO
	keyP
	KeyQ
	_ // KeyR
	keyS
	KeyT
	_ // KeyU
	KeyV
	KeyW
	KeyX
	_ // KeyY
	KeyZ
	KeyBack
	KeyForward
)

const keyCount = KeyForward + 1

// KeyCode identifies a physical key position using USB HID Keyboard/Keypad
// Page (0x07) usage IDs.
type KeyCode uint16

// USB HID Keyboard/Keypad Page (0x07) usage IDs used for physical fallback
// and left/right modifier tracking.
const (
	codeUnknown        KeyCode = 0x00
	codeKeyA           KeyCode = 0x04
	codeKeyZ           KeyCode = 0x1D
	codeDigit1         KeyCode = 0x1E
	codeDigit9         KeyCode = 0x26
	codeDigit0         KeyCode = 0x27
	codeEnter          KeyCode = 0x28
	codeEscape         KeyCode = 0x29
	codeBackspace      KeyCode = 0x2A
	codeTab            KeyCode = 0x2B
	codeSpace          KeyCode = 0x2C
	codeMinus          KeyCode = 0x2D
	codeEqual          KeyCode = 0x2E
	codeBracketLeft    KeyCode = 0x2F
	codeBracketRight   KeyCode = 0x30
	codeBackslash      KeyCode = 0x31
	codeSemicolon      KeyCode = 0x33
	codeQuote          KeyCode = 0x34
	codeBackquote      KeyCode = 0x35
	codeComma          KeyCode = 0x36
	codePeriod         KeyCode = 0x37
	codeSlash          KeyCode = 0x38
	codeF1             KeyCode = 0x3A
	codeF12            KeyCode = 0x45
	codeInsert         KeyCode = 0x49
	codeHome           KeyCode = 0x4A
	codePageUp         KeyCode = 0x4B
	codeDelete         KeyCode = 0x4C
	codeEnd            KeyCode = 0x4D
	codePageDown       KeyCode = 0x4E
	codeArrowRight     KeyCode = 0x4F
	codeArrowLeft      KeyCode = 0x50
	codeArrowDown      KeyCode = 0x51
	codeArrowUp        KeyCode = 0x52
	codeNumpadDivide   KeyCode = 0x54
	codeNumpadSubtract KeyCode = 0x56
	codeNumpadAdd      KeyCode = 0x57
	codeNumpadEnter    KeyCode = 0x58
	codeNumpad1        KeyCode = 0x59
	codeNumpad9        KeyCode = 0x61
	codeNumpad0        KeyCode = 0x62
	codeNumpadDecimal  KeyCode = 0x63
	codeContextMenu    KeyCode = 0x65
	codeNumpadEqual    KeyCode = 0x67
	codeControlLeft    KeyCode = 0xE0
	codeShiftLeft      KeyCode = 0xE1
	codeAltLeft        KeyCode = 0xE2
	codeSuperLeft      KeyCode = 0xE3
	codeControlRight   KeyCode = 0xE4
	codeShiftRight     KeyCode = 0xE5
	codeAltRight       KeyCode = 0xE6
	codeSuperRight     KeyCode = 0xE7
)

func keyFromCode(code KeyCode) Key {
	if code >= codeKeyA && code <= codeKeyZ {
		return KeyA + Key(code-codeKeyA)
	}
	if code >= codeDigit1 && code <= codeDigit9 {
		return Key1 + Key(code-codeDigit1)
	}
	if code >= codeNumpad1 && code <= codeNumpad9 {
		return Key1 + Key(code-codeNumpad1)
	}
	if code == codeDigit0 || code == codeNumpad0 {
		return Key0
	}
	if code >= codeF1 && code <= codeF12 {
		return KeyF1 + Key(code-codeF1)
	}
	switch code {
	case codeEnter, codeNumpadEnter:
		return KeyEnter
	case codeEscape:
		return KeyEscape
	case codeBackspace:
		return KeyBackspace
	case codeTab:
		return KeyTab
	case codeSpace:
		return KeySpace
	case codeMinus, codeNumpadSubtract:
		return KeyMinus
	case codeEqual, codeNumpadEqual, codeNumpadAdd:
		return KeyEqual
	case codeBracketLeft:
		return KeyBracketLeft
	case codeBracketRight:
		return KeyBracketRight
	case codeBackslash:
		return KeyBackslash
	case codeSemicolon:
		return KeySemicolon
	case codeQuote:
		return KeyQuote
	case codeBackquote:
		return KeyBackquote
	case codeComma:
		return KeyComma
	case codePeriod, codeNumpadDecimal:
		return KeyPeriod
	case codeSlash, codeNumpadDivide:
		return KeySlash
	case codeDelete:
		return KeyDelete
	case codeInsert:
		return KeyInsert
	case codeHome:
		return KeyHome
	case codeEnd:
		return KeyEnd
	case codePageUp:
		return KeyPageUp
	case codePageDown:
		return KeyPageDown
	case codeArrowLeft:
		return KeyLeft
	case codeArrowRight:
		return KeyRight
	case codeArrowUp:
		return KeyUp
	case codeArrowDown:
		return KeyDown
	case codeContextMenu:
		return KeyContextMenu
	}
	return KeyUnknown
}

// Static string slices keep basicKeyName strictly zero-allocation across
// letters, digits, and F1..F12.
var (
	letterNames   = [26]string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}
	digitNames    = [10]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	functionNames = [12]string{"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12"}
)

// A named key's storage token and cap are accepted by the parser. Keep
// additional aliases here with their display and storage forms.
var namedKeys = [keyCount]struct {
	token, cap, macCap, spoken, aliases string
}{
	KeyEnter:        {"Enter", "↵", "", "", "return"},
	KeyEscape:       {"Escape", "Esc", "⎋", "", ""},
	KeyBackspace:    {"Backspace", "⌫", "", "", ""},
	KeyTab:          {"Tab", "⇥", "", "", ""},
	KeySpace:        {"Space", "", "", "", "spacebar"},
	KeyDelete:       {"Delete", "Del", "⌦", "", ""},
	KeyInsert:       {"Insert", "Ins", "", "", ""},
	KeyHome:         {"Home", "", "", "", ""},
	KeyEnd:          {"End", "", "", "", ""},
	KeyPageUp:       {"PageUp", "PgUp", "", "Page Up", ""},
	KeyPageDown:     {"PageDown", "PgDn", "", "Page Down", ""},
	KeyLeft:         {"ArrowLeft", "←", "", "Left Arrow", "left"},
	KeyRight:        {"ArrowRight", "→", "", "Right Arrow", "right"},
	KeyUp:           {"ArrowUp", "↑", "", "Up Arrow", "up"},
	KeyDown:         {"ArrowDown", "↓", "", "Down Arrow", "down"},
	KeyMinus:        {"Minus", "-", "", "", "_"},
	KeyEqual:        {"Equal", "=", "", "Equals", "+ plus"},
	KeyComma:        {"Comma", ",", "", "", ""},
	KeyPeriod:       {"Period", ".", "", "", "dot"},
	KeySlash:        {"Slash", "/", "", "", "?"},
	KeySemicolon:    {"Semicolon", ";", "", "", ":"},
	KeyQuote:        {"Quote", "'", "", "", `" apostrophe`},
	KeyBracketLeft:  {"BracketLeft", "[", "", "Left Bracket", "lbracket"},
	KeyBracketRight: {"BracketRight", "]", "", "Right Bracket", "rbracket"},
	KeyBackslash:    {"Backslash", `\`, "", "", ""},
	KeyBackquote:    {"Backquote", "`", "", "", "~ grave backtick"},
	KeyContextMenu:  {"ContextMenu", "Menu", "", "Context Menu", ""},
	KeyBack:         {"BrowserBack", "Back", "", "Back", ""},
	KeyForward:      {"BrowserForward", "Forward", "", "Forward", ""},
}

func basicKeyName(key Key) string {
	switch {
	case key >= KeyA && key <= KeyZ:
		return letterNames[key-KeyA]
	case key >= Key0 && key <= Key9:
		return digitNames[key-Key0]
	case IsFunctionKey(key):
		return functionNames[key-KeyF1]
	}
	return ""
}

// IsFunctionKey reports whether key is one of F1 through F12.
func IsFunctionKey(key Key) bool {
	return key >= KeyF1 && key <= KeyF12
}

// IsRecordableKey reports whether key is a named non-modifier key supported by Chord.
func IsRecordableKey(key Key) bool {
	return key >= KeyA && key <= KeyZ || key >= Key0 && key <= Key9 ||
		IsFunctionKey(key) || key < Key(len(namedKeys)) && namedKeys[key].token != ""
}

// KeyCap returns the compact visual cap label for key on platform.
func KeyCap(key Key, platform Platform, env HostEnv) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "?"
	}
	names := namedKeys[key]
	if names.macCap != "" && platform.Effective(env) == PlatformMac {
		return names.macCap
	}
	if names.cap != "" {
		return names.cap
	}
	return names.token
}

// KeySpoken returns a screen-reader friendly English key name for key.
func KeySpoken(key Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "Key"
	}
	if spoken := namedKeys[key].spoken; spoken != "" {
		return spoken
	}
	return namedKeys[key].token
}

func canonicalKeyName(key Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	return namedKeys[key].token // The chord is already normalized.
}

// DefaultKbdSpokenLabel maps a single visual keycap glyph or abbreviation to
// its default spoken English label, or returns "" when text is self-describing.
func DefaultKbdSpokenLabel(text string) string {
	switch text {
	case "⌘":
		return "Command"
	case "⌥":
		return "Option"
	case "⌃", "Ctrl":
		return "Control"
	case "⇧":
		return "Shift"
	case "⏎", "↵", "⌤":
		return "Enter"
	case "⎋", "Esc":
		return "Escape"
	case "⌫":
		return "Backspace"
	case "⌦", "Del":
		return "Delete"
	case "⇥":
		return "Tab"
	case "←":
		return "Left Arrow"
	case "→":
		return "Right Arrow"
	case "↑":
		return "Up Arrow"
	case "↓":
		return "Down Arrow"
	case "Ins":
		return "Insert"
	case "PgUp":
		return "Page Up"
	case "PgDn":
		return "Page Down"
	}
	return ""
}

// parseKeyToken resolves a trimmed raw key token without allocating on ASCII or
// known symbol inputs.
func parseKeyToken(raw string) (Key, bool) {
	if len(raw) == 0 || len(raw) > 32 {
		return KeyUnknown, false
	}
	var buf [32]byte
	ascii := true
	for i := 0; i < len(raw); i++ {
		b := raw[i]
		if b >= 0x80 {
			ascii = false
			break
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		buf[i] = b
	}
	if ascii {
		return lookupKeyToken(string(buf[:len(raw)]))
	}
	// Known non-ASCII keycap symbols (↵, ⎋, ⌫, ⇥, ⌦, ←, →, ↑, ↓) are caseless.
	if key, ok := lookupKeyToken(raw); ok {
		return key, true
	}
	return lookupKeyToken(strings.ToLower(raw))
}

func lookupKeyToken(tok string) (Key, bool) {
	if len(tok) == 1 {
		b := tok[0]
		if b >= 'a' && b <= 'z' {
			return KeyA + Key(b-'a'), true
		}
		if b >= '0' && b <= '9' {
			return Key0 + Key(b-'0'), true
		}
	}
	switch tok {
	case "f1":
		return KeyF1, true
	case "f2":
		return KeyF2, true
	case "f3":
		return KeyF3, true
	case "f4":
		return KeyF4, true
	case "f5":
		return KeyF5, true
	case "f6":
		return KeyF6, true
	case "f7":
		return KeyF7, true
	case "f8":
		return KeyF8, true
	case "f9":
		return KeyF9, true
	case "f10":
		return KeyF10, true
	case "f11":
		return KeyF11, true
	case "f12":
		return KeyF12, true
	case "enter", "↵", "return":
		return KeyEnter, true
	case "escape", "esc", "⎋":
		return KeyEscape, true
	case "backspace", "⌫":
		return KeyBackspace, true
	case "tab", "⇥":
		return KeyTab, true
	case "space", "spacebar":
		return KeySpace, true
	case "delete", "del", "⌦":
		return KeyDelete, true
	case "insert", "ins":
		return KeyInsert, true
	case "home":
		return KeyHome, true
	case "end":
		return KeyEnd, true
	case "pageup", "pgup":
		return KeyPageUp, true
	case "pagedown", "pgdn":
		return KeyPageDown, true
	case "arrowleft", "←", "left":
		return KeyLeft, true
	case "arrowright", "→", "right":
		return KeyRight, true
	case "arrowup", "↑", "up":
		return KeyUp, true
	case "arrowdown", "↓", "down":
		return KeyDown, true
	case "minus", "-", "_":
		return KeyMinus, true
	case "equal", "=", "+", "plus":
		return KeyEqual, true
	case "comma", ",":
		return KeyComma, true
	case "period", ".", "dot":
		return KeyPeriod, true
	case "slash", "/", "?":
		return KeySlash, true
	case "semicolon", ";", ":":
		return KeySemicolon, true
	case "quote", "'", `"`, "apostrophe":
		return KeyQuote, true
	case "bracketleft", "[", "lbracket":
		return KeyBracketLeft, true
	case "bracketright", "]", "rbracket":
		return KeyBracketRight, true
	case "backslash", `\`:
		return KeyBackslash, true
	case "backquote", "`", "~", "grave", "backtick":
		return KeyBackquote, true
	case "contextmenu", "menu":
		return KeyContextMenu, true
	case "browserback", "back":
		return KeyBack, true
	case "browserforward", "forward":
		return KeyForward, true
	}
	return KeyUnknown, false
}

// PrimaryModifier returns the runtime primary shortcut modifier for platform
// (Command on macOS, Ctrl elsewhere), honoring macOS web Ctrl/Super swapping.
func PrimaryModifier(platform Platform, env HostEnv) Modifiers {
	if platform.Effective(env) == PlatformMac {
		return runtimeModifiers(ModSuper, env)
	}
	return runtimeModifiers(ModCtrl, env)
}

func swapCtrlSuper(mods Modifiers) Modifiers {
	ctrl := mods&ModCtrl != 0
	super := mods&ModSuper != 0
	mods &^= ModCtrl | ModSuper
	if ctrl {
		mods |= ModSuper
	}
	if super {
		mods |= ModCtrl
	}
	return mods
}

// logicalModifiers maps runtime modifiers into canonical physical modifiers
// where ModCtrl is always Control and ModSuper is always Command/Meta/Super.
func logicalModifiers(mods Modifiers, env HostEnv) Modifiers {
	m := mods & knownModifiers
	if env.SwapCtrlSuper {
		return swapCtrlSuper(m)
	}
	return m
}

// runtimeModifiers maps canonical physical modifiers into runtime modifiers.
func runtimeModifiers(logical Modifiers, env HostEnv) Modifiers {
	// Swapping Control and Super is its own inverse.
	return logicalModifiers(logical, env)
}

type modifierName struct {
	bit            Modifiers
	token, macCap  string
	standardCap    string
	standardSpoken string
	macSpoken      string
}

// Canonical modifier order follows Ctrl, Alt/Option, Shift, Super/Command
// (matching macOS ⌃⌥⇧⌘ and standard Ctrl+Alt+Shift+Super ordering).
var modifierNames = [...]modifierName{
	{ModCtrl, "Ctrl", "⌃", "Ctrl", "Control", "Control"},
	{ModAlt, "Alt", "⌥", "Alt", "Alt", "Option"},
	{ModShift, "Shift", "⇧", "Shift", "Shift", "Shift"},
	{ModSuper, "Super", "⌘", "Super", "Super", "Command"},
}

func (m modifierName) cap(platform Platform) string {
	if platform == PlatformMac {
		return m.macCap
	}
	return m.standardCap
}

// AppendModifierParts appends ordered platform keycap tokens for mods into dst.
func AppendModifierParts(dst []string, mods Modifiers, platform Platform, env HostEnv) []string {
	return appendModifierCaps(dst, mods, platform.Effective(env), env)
}

// ModifierSpoken formats held or bound modifiers as a screen-reader phrase.
func ModifierSpoken(mods Modifiers, platform Platform, env HostEnv) string {
	var parts [4]string
	seq := appendModifierSpoken(parts[:0], mods, platform, env)
	switch len(seq) {
	case 0:
		return ""
	case 1:
		return seq[0]
	default:
		return strings.Join(seq, " + ")
	}
}

func appendModifierTokens(dst []string, mods Modifiers, env HostEnv) []string {
	mods = logicalModifiers(mods, env)
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			dst = append(dst, m.token)
		}
	}
	return dst
}

func appendModifierSpoken(dst []string, mods Modifiers, platform Platform, env HostEnv) []string {
	eff, logical := platform.Effective(env), logicalModifiers(mods, env)
	for _, m := range modifierNames {
		if logical&m.bit != 0 {
			word := m.standardSpoken
			if eff == PlatformMac {
				word = m.macSpoken
			}
			dst = append(dst, word)
		}
	}
	return dst
}

func appendModifierCaps(dst []string, mods Modifiers, platform Platform, env HostEnv) []string {
	mods = logicalModifiers(mods, env)
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			dst = append(dst, m.cap(platform))
		}
	}
	return dst
}

// KeyCapItem describes one ordered keycap in a rendered chord sequence.
type KeyCapItem struct {
	// ModBit is the logical modifier bit for modifier caps, or 0 for the main key.
	ModBit Modifiers
	// Label is the compact visual text for the cap.
	Label string
	// Held reports whether this cap is physically held.
	Held bool
}

// AppendKeyCaps appends the ordered modifier and key cap descriptors for a
// normalized chord into dst without allocating when cap(dst) >= 5.
func AppendKeyCaps(dst []KeyCapItem, chord Chord, heldMods Modifiers, keyHeld bool, platform Platform, env HostEnv) []KeyCapItem {
	n := chord.Normalized()
	if n.Key == KeyUnknown {
		return dst
	}
	eff := platform.Effective(env)
	mods := logicalModifiers(n.Modifiers, env)
	held := logicalModifiers(heldMods, env)
	for _, m := range modifierNames {
		if mods&m.bit != 0 {
			dst = append(dst, KeyCapItem{
				ModBit: m.bit,
				Label:  m.cap(eff),
				Held:   held&m.bit != 0,
			})
		}
	}
	return append(dst, KeyCapItem{
		Label: KeyCap(n.Key, eff, env),
		Held:  keyHeld,
	})
}
