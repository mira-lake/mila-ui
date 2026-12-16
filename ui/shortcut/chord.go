package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

// Platform selects modifier glyphs, keycap order, and spoken key names.
type Platform uint8

const (
	// PlatformAuto uses the current runtime's native shortcut convention.
	PlatformAuto Platform = iota
	// PlatformStandard uses Windows and Linux key labels (Ctrl, Alt, Shift, Super).
	PlatformStandard
	// PlatformMac uses macOS key symbols (⌃, ⌥, ⇧, ⌘).
	PlatformMac
)

// Effective resolves PlatformAuto against the active host environment.
func (p Platform) Effective() Platform {
	return fromCorePlatform(toCorePlatform(p).Effective(hostEnv()))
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
	// Modifiers holds the normalized modifier key bitmask (Ctrl, Alt, Shift, Super).
	Modifiers ui.Modifiers
	// Key is the non-modifier primary key; zero represents an unassigned shortcut.
	Key ui.Key
}

// ChordSource is a static or reactive source of a shortcut Chord.
type ChordSource interface {
	Chord | func() Chord | *ui.Signal[Chord] | *ui.Memo[Chord]
}

// NewChord returns a normalized Chord, clearing modifiers when key is unassigned or unrecordable.
func NewChord(mods ui.Modifiers, key ui.Key) Chord {
	return fromCoreChord(shortcutcore.NewChord(toCoreMods(mods), toCoreKey(key)))
}

// IsZero reports whether c has no assigned shortcut key.
func (c Chord) IsZero() bool {
	return toCoreChord(c).IsZero()
}

// Normalized returns c with unknown modifier bits stripped and invalid keys cleared.
func (c Chord) Normalized() Chord {
	return fromCoreChord(toCoreChord(c).Normalized())
}

// Equal reports whether c and other represent the same normalized shortcut.
func (c Chord) Equal(other Chord) bool {
	return toCoreChord(c).Equal(toCoreChord(other))
}

// HasModifier reports whether c includes at least one modifier key.
func (c Chord) HasModifier() bool {
	return toCoreChord(c).HasModifier()
}

// PrimaryModifier returns the runtime primary shortcut modifier for platform (Command on macOS, Ctrl elsewhere).
func PrimaryModifier(platform Platform) ui.Modifiers {
	return fromCoreMods(shortcutcore.PrimaryModifier(toCorePlatform(platform), hostEnv()))
}

// String formats c into a canonical, platform-independent string such as "Ctrl+Shift+K".
// Unassigned chords return an empty string.
func (c Chord) String() string {
	return toCoreChord(c).String(hostEnv())
}

// Parts returns ordered keycap labels for c using the target platform's convention.
func (c Chord) Parts(platform Platform) []string {
	return toCoreChord(c).Parts(toCorePlatform(platform), hostEnv())
}

// Format returns a compact human-readable shortcut hint suitable for menus and search.
func (c Chord) Format(platform Platform) string {
	return toCoreChord(c).Format(toCorePlatform(platform), hostEnv())
}

// Spoken returns an accessible phrase such as "Control + Shift + K" or "Command + Shift + K".
func (c Chord) Spoken(platform Platform) string {
	return toCoreChord(c).Spoken(toCorePlatform(platform), hostEnv())
}

// Reserved reports whether c is commonly intercepted by the operating system or browser.
func (c Chord) Reserved(platform Platform) ReservedKind {
	switch toCoreChord(c).Reserved(toCorePlatform(platform), hostEnv()) {
	case shortcutcore.ReservedSystem:
		return ReservedSystem
	case shortcutcore.ReservedBrowser:
		return ReservedBrowser
	default:
		return ReservedNone
	}
}

// ModifierParts returns ordered keycap tokens for held or bound modifiers.
func ModifierParts(mods ui.Modifiers, platform Platform) []string {
	return shortcutcore.AppendModifierParts(nil, toCoreMods(mods), toCorePlatform(platform), hostEnv())
}

// ParseChord parses a shortcut string such as "Ctrl+Shift+K" or "mod+k" for PlatformAuto.
func ParseChord(text string) (Chord, bool) {
	return ParseChordFor(text, PlatformAuto)
}

// ParseChordFor parses a shortcut string using platform to resolve portable "mod" tokens.
// Empty or whitespace-only text parses as the unassigned zero Chord with ok == true.
func ParseChordFor(text string, platform Platform) (Chord, bool) {
	ch, ok := shortcutcore.ParseChordFor(text, toCorePlatform(platform), hostEnv())
	if !ok {
		return Chord{}, false
	}
	return fromCoreChord(ch), true
}

// MustParseChord parses text with ParseChord and panics if text is malformed.
func MustParseChord(text string) Chord {
	c, ok := ParseChord(text)
	if !ok {
		panic("shortcut: invalid chord " + text)
	}
	return c
}

// IsFunctionKey reports whether key is one of F1 through F12.
func IsFunctionKey(key ui.Key) bool {
	return shortcutcore.IsFunctionKey(toCoreKey(key))
}

// IsRecordableKey reports whether key is a named non-modifier key supported by Chord.
func IsRecordableKey(key ui.Key) bool {
	return shortcutcore.IsRecordableKey(toCoreKey(key))
}

var recordableChords = func() []Chord {
	coreChords := shortcutcore.RecordableChords()
	out := make([]Chord, len(coreChords))
	for i, ch := range coreChords {
		out[i] = fromCoreChord(ch)
	}
	return out
}()

// ResolveEventKey extracts the normalized non-modifier key from an InputKeyDown or InputKeyUp event,
// falling back to Physical or Code when layout translation leaves Key unknown.
func ResolveEventKey(ev ui.InputEvent) ui.Key {
	return fromCoreKey(shortcutcore.ResolveEventKey(toCoreInputEvent(ev)))
}

// EventChord converts a non-repeating InputKeyDown event into a normalized Chord.
// Text, IME composition, repeat events, bare Tab/Shift+Tab, and modifier-only presses return false.
func EventChord(ev ui.InputEvent) (Chord, bool) {
	ch, ok := shortcutcore.EventChord(toCoreInputEvent(ev))
	if !ok {
		return Chord{}, false
	}
	return fromCoreChord(ch), true
}

// MatchEvent reports whether an InputKeyDown event matches target without key repeat.
func MatchEvent(ev ui.InputEvent, target Chord) bool {
	return shortcutcore.MatchEvent(toCoreInputEvent(ev), toCoreChord(target))
}
