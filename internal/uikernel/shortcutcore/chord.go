package shortcutcore

import (
	"strings"
	"unicode/utf8"
)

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

// Chord represents a normalized keyboard shortcut of modifiers and one non-modifier key.
// The zero value represents an unassigned shortcut.
type Chord struct {
	Modifiers Modifiers
	Key       Key
}

// NewChord returns a normalized Chord, clearing modifiers when key is unassigned or unrecordable.
func NewChord(mods Modifiers, key Key) Chord {
	mods &= knownModifiers
	if !IsRecordableKey(key) {
		return Chord{}
	}
	if key == KeyTab && (mods&^ModShift) == 0 {
		// Plain Tab and Shift+Tab remain focus navigation rather than shortcut bindings.
		return Chord{}
	}
	return Chord{Modifiers: mods, Key: key}
}

// IsZero reports whether c has no assigned shortcut key.
func (c Chord) IsZero() bool {
	return NewChord(c.Modifiers, c.Key).Key == KeyUnknown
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

// String formats c into a canonical, platform-independent string such as "Ctrl+Shift+K".
// Unassigned chords return an empty string.
func (c Chord) String(env HostEnv) string {
	n := c.Normalized()
	if n.Key == KeyUnknown {
		return ""
	}
	if n.Modifiers == 0 {
		return canonicalKeyName(n.Key)
	}
	var parts [5]string
	return strings.Join(append(appendModifierTokens(parts[:0], n.Modifiers, env), canonicalKeyName(n.Key)), "+")
}

// Parts returns ordered keycap labels for c using the target platform's convention.
func (c Chord) Parts(platform Platform, env HostEnv) []string {
	n := c.Normalized()
	if n.Key == KeyUnknown {
		return nil
	}
	return append(AppendModifierParts(nil, n.Modifiers, platform, env), KeyCap(n.Key, platform, env))
}

// Format returns a compact human-readable shortcut hint suitable for menus and search.
func (c Chord) Format(platform Platform, env HostEnv) string {
	n := c.Normalized()
	if n.Key == KeyUnknown {
		return ""
	}
	eff := platform.Effective(env)
	if n.Modifiers == 0 {
		return KeyCap(n.Key, eff, env)
	}
	var parts [5]string
	if eff == PlatformMac {
		return strings.Join(append(appendModifierCaps(parts[:0], n.Modifiers, PlatformMac, env), KeyCap(n.Key, PlatformMac, env)), "")
	}
	return strings.Join(append(appendModifierTokens(parts[:0], n.Modifiers, env), KeyCap(n.Key, PlatformStandard, env)), "+")
}

// Spoken returns an accessible phrase such as "Control + Shift + K" or "Command + Shift + K".
func (c Chord) Spoken(platform Platform, env HostEnv) string {
	n := c.Normalized()
	if n.Key == KeyUnknown {
		return ""
	}
	if n.Modifiers == 0 {
		return KeySpoken(n.Key)
	}
	var parts [5]string
	return strings.Join(append(appendModifierSpoken(parts[:0], n.Modifiers, platform, env), KeySpoken(n.Key)), " + ")
}

// Reserved reports whether c is commonly intercepted by the operating system or browser.
func (c Chord) Reserved(platform Platform, env HostEnv) ReservedKind {
	n := c.Normalized()
	if n.IsZero() {
		return ReservedNone
	}
	eff := platform.Effective(env)
	mods := logicalModifiers(n.Modifiers, env)
	if eff == PlatformMac {
		if mods == ModSuper && (n.Key == KeyTab || n.Key == KeySpace || n.Key == KeyQ || n.Key == KeyH) {
			return ReservedSystem
		}
		if mods == (ModCtrl|ModSuper) && n.Key == KeyQ {
			return ReservedSystem
		}
	} else {
		if mods == ModAlt && (n.Key == KeyTab || n.Key == KeyF4) {
			return ReservedSystem
		}
		if mods == (ModCtrl|ModAlt) && n.Key == KeyDelete {
			return ReservedSystem
		}
		if mods == ModSuper && (n.Key == KeyL || n.Key == KeyD || n.Key == KeyTab) {
			return ReservedSystem
		}
	}
	primary := ModCtrl
	if eff == PlatformMac {
		primary = ModSuper
	}
	if mods == primary && (n.Key == KeyW || n.Key == KeyT || n.Key == KeyN) {
		return ReservedBrowser
	}
	if mods == (primary|ModShift) && (n.Key == KeyN || n.Key == KeyT || n.Key == KeyW) {
		return ReservedBrowser
	}
	if mods == 0 && (n.Key == KeyF11 || n.Key == KeyF12) {
		return ReservedBrowser
	}
	return ReservedNone
}

// ParseChordFor parses a shortcut string using platform and env to resolve
// portable "mod" tokens and runtime modifier bits. Empty or whitespace-only
// text parses as the unassigned zero Chord with ok == true.
func ParseChordFor(text string, platform Platform, env HostEnv) (Chord, bool) {
	s := strings.TrimSpace(text)
	if s == "" {
		return Chord{}, true
	}
	var mods Modifiers
	var key Key
	tokens := 0
	apply := func(raw string) bool {
		tokens++
		// At most 4 distinct modifiers plus 1 non-modifier key can form a chord.
		if tokens > 5 {
			return false
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return false
		}
		if m, ok := parseModifierToken(raw, platform, env); ok {
			if mods&m != 0 {
				return false
			}
			mods |= m
			return true
		}
		if key != KeyUnknown {
			return false
		}
		parsed, ok := parseKeyToken(raw)
		if !ok {
			return false
		}
		key = parsed
		return true
	}
	for {
		// A terminal "+" is a literal key, as in "+" or "Ctrl++".
		if s == "+" {
			if !apply(s) {
				return Chord{}, false
			}
			break
		}
		part, rest, more := strings.Cut(s, "+")
		part = strings.TrimSpace(part)
		if part == "" {
			return Chord{}, false
		}
		// macOS modifier glyphs can be adjacent to each other and the key.
		for part != "" {
			r, size := utf8.DecodeRuneInString(part)
			if r != '⌃' && r != '⌥' && r != '⇧' && r != '⌘' {
				if !apply(part) {
					return Chord{}, false
				}
				break
			}
			if !apply(part[:size]) {
				return Chord{}, false
			}
			part = strings.TrimSpace(part[size:])
		}
		if !more {
			break
		}
		s = strings.TrimSpace(rest)
	}
	if key == KeyUnknown {
		return Chord{}, false
	}
	chord := NewChord(mods, key)
	if chord.IsZero() {
		return Chord{}, false
	}
	return chord, true
}

func parseModifierToken(raw string, platform Platform, env HostEnv) (Modifiers, bool) {
	switch raw {
	case "⌃":
		return runtimeModifiers(ModCtrl, env), true
	case "⌥":
		return ModAlt, true
	case "⇧":
		return ModShift, true
	case "⌘":
		return runtimeModifiers(ModSuper, env), true
	}
	if len(raw) == 0 || len(raw) > 8 {
		return 0, false
	}
	var buf [8]byte
	for i := 0; i < len(raw); i++ {
		b := raw[i]
		if b >= 0x80 {
			return 0, false
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		buf[i] = b
	}
	switch string(buf[:len(raw)]) {
	case "mod", "primary":
		return PrimaryModifier(platform, env), true
	case "ctrl", "control":
		return runtimeModifiers(ModCtrl, env), true
	case "alt", "opt", "option":
		return ModAlt, true
	case "shift":
		return ModShift, true
	case "super", "meta", "cmd", "command", "win":
		return runtimeModifiers(ModSuper, env), true
	}
	return 0, false
}

// RecordableChords returns all valid chords in deterministic capture order,
// registering cancel and clear keys first so they end capture promptly while
// excluding bare Tab and Shift+Tab focus navigation.
func RecordableChords() []Chord {
	keys := make([]Key, 0, keyCount)
	keys = append(keys, KeyEscape, KeyBackspace, KeyDelete)
	// Register cancel and clear keys first, since they end capture.
	for k := Key(1); k < keyCount; k++ {
		if IsRecordableKey(k) && k != KeyEscape && k != KeyBackspace && k != KeyDelete {
			keys = append(keys, k)
		}
	}
	chords := make([]Chord, 0, len(keys)*16)
	for mask := Modifiers(0); mask <= knownModifiers; mask++ {
		for _, k := range keys {
			if k != KeyTab || mask&^ModShift != 0 {
				chords = append(chords, Chord{Modifiers: mask, Key: k})
			}
		}
	}
	return chords
}

// InputKind classifies a normalized keyboard, composition, text, or edit-command event.
type InputKind uint8

const (
	// InputOther represents any non-keyboard event ignored by shortcut capture.
	InputOther InputKind = iota
	// InputKeyDown represents a key press event.
	InputKeyDown
	// InputKeyUp represents a key release event.
	InputKeyUp
	// InputCompose represents an IME preedit update; empty Text ends composition.
	InputCompose
	// InputText represents committed text input.
	InputText
	// InputCommand represents a native edit-menu command (such as "copy" or "undo").
	InputCommand
)

// InputEvent is a toolkit-independent input event consumed by shortcut matching
// and recorder capture.
type InputEvent struct {
	Kind InputKind
	Mods Modifiers
	// UnknownMods reports whether the originating runtime modifiers carried
	// bits outside KnownModifiers so native shortcut delivery matching stays exact.
	UnknownMods bool
	Key         Key
	PhysicalKey Key
	Code        KeyCode
	Repeat      bool
	Text        string
}

// ResolveEventKey extracts the normalized non-modifier key from an InputKeyDown
// or InputKeyUp event, falling back to PhysicalKey or Code when layout
// translation leaves Key unknown.
func ResolveEventKey(ev InputEvent) Key {
	if ev.Kind != InputKeyDown && ev.Kind != InputKeyUp {
		return KeyUnknown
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
func EventChord(ev InputEvent) (Chord, bool) {
	if ev.Kind != InputKeyDown || ev.Repeat || ev.UnknownMods {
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
func MatchEvent(ev InputEvent, target Chord) bool {
	t := target.Normalized()
	if t.IsZero() {
		return false
	}
	got, ok := EventChord(ev)
	return ok && got.Equal(t)
}
