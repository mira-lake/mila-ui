// Package keybindingscore provides headless keyboard shortcut normalization,
// modifier ordering, scope conflict detection, search/group filtering, override
// export, and reset logic without any UI toolkit dependencies.
package keybindingscore

import (
	"cmp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Modifiers is a bitmask of canonical logical keyboard modifiers.
type Modifiers uint8

const (
	// ModCtrl represents the Control modifier.
	ModCtrl Modifiers = 1 << iota
	// ModAlt represents the Alt / Option modifier.
	ModAlt
	// ModShift represents the Shift modifier.
	ModShift
	// ModSuper represents the Command / Meta / Super modifier.
	ModSuper
)

const knownModifiers = ModCtrl | ModAlt | ModShift | ModSuper

var canonicalModifierOrder = [...]struct {
	bit   Modifiers
	token string
}{
	{ModCtrl, "Ctrl"},
	{ModAlt, "Alt"},
	{ModShift, "Shift"},
	{ModSuper, "Super"},
}

// OrderedModifiers returns the active canonical modifiers in deterministic
// Ctrl, Alt, Shift, Super order.
func OrderedModifiers(mods Modifiers) []Modifiers {
	mods &= knownModifiers
	if mods == 0 {
		return nil
	}
	out := make([]Modifiers, 0, 4)
	for _, m := range canonicalModifierOrder {
		if mods&m.bit != 0 {
			out = append(out, m.bit)
		}
	}
	return out
}

// ModifierTokens returns canonical modifier names ("Ctrl", "Alt", "Shift",
// "Super") in deterministic order.
func ModifierTokens(mods Modifiers) []string {
	mods &= knownModifiers
	if mods == 0 {
		return nil
	}
	out := make([]string, 0, 4)
	for _, m := range canonicalModifierOrder {
		if mods&m.bit != 0 {
			out = append(out, m.token)
		}
	}
	return out
}

// Chord represents a normalized, platform-independent keyboard shortcut of
// canonical modifiers and one non-empty key token. The zero value represents
// an unassigned shortcut.
type Chord struct {
	Modifiers Modifiers
	Key       string
}

// NewChord returns a normalized Chord with unknown modifier bits stripped,
// key canonicalized, and unassigned or focus-navigation-only keys (bare Tab
// and Shift+Tab) cleared to the zero Chord.
func NewChord(mods Modifiers, key string) Chord {
	mods &= knownModifiers
	canon := canonicalKeyToken(key)
	if canon == "" {
		return Chord{}
	}
	if canon == "Tab" && mods&^ModShift == 0 {
		return Chord{}
	}
	return Chord{Modifiers: mods, Key: canon}
}

// Normalized returns c in canonical form.
func (c Chord) Normalized() Chord {
	return NewChord(c.Modifiers, c.Key)
}

// IsZero reports whether c has no assigned shortcut key.
func (c Chord) IsZero() bool {
	return c.Normalized().Key == ""
}

// Equal reports whether c and other represent the same normalized shortcut.
func (c Chord) Equal(other Chord) bool {
	return c.Normalized() == other.Normalized()
}

// HasModifier reports whether c includes at least one canonical modifier.
func (c Chord) HasModifier() bool {
	return c.Normalized().Modifiers != 0
}

// String formats c into a canonical, modifier-ordered string such as
// "Ctrl+Shift+K". Unassigned chords return an empty string.
func (c Chord) String() string {
	n := c.Normalized()
	if n.Key == "" {
		return ""
	}
	var parts [5]string
	seq := parts[:0]
	for _, m := range canonicalModifierOrder {
		if n.Modifiers&m.bit != 0 {
			seq = append(seq, m.token)
		}
	}
	seq = append(seq, n.Key)
	return strings.Join(seq, "+")
}

// CompareChords orders normalized chords deterministically: zero chords sort
// before assigned chords, then by canonical modifier bitmask, then by key token.
func CompareChords(a, b Chord) int {
	na, nb := a.Normalized(), b.Normalized()
	if na.Key == "" || nb.Key == "" {
		switch {
		case na.Key == nb.Key:
			return 0
		case na.Key == "":
			return -1
		default:
			return 1
		}
	}
	if d := cmp.Compare(na.Modifiers, nb.Modifiers); d != 0 {
		return d
	}
	return cmp.Compare(na.Key, nb.Key)
}

// ParseChord parses a shortcut string such as "Shift+Ctrl+k" or "⌘⇧K" into a
// normalized Chord. Empty or whitespace-only text parses as the zero Chord with
// ok == true. Duplicate modifiers, missing keys, multiple keys, or focus-only
// Tab/Shift+Tab return ok == false.
func ParseChord(text string) (Chord, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Chord{}, true
	}
	tokens := splitChordTokens(trimmed)
	if len(tokens) == 0 {
		return Chord{}, false
	}
	var mods Modifiers
	var key string
	for _, raw := range tokens {
		tok := strings.ToLower(strings.TrimSpace(raw))
		if tok == "" {
			return Chord{}, false
		}
		switch tok {
		case "ctrl", "control", "⌃":
			if mods&ModCtrl != 0 {
				return Chord{}, false
			}
			mods |= ModCtrl
		case "alt", "opt", "option", "⌥":
			if mods&ModAlt != 0 {
				return Chord{}, false
			}
			mods |= ModAlt
		case "shift", "⇧":
			if mods&ModShift != 0 {
				return Chord{}, false
			}
			mods |= ModShift
		case "super", "meta", "cmd", "command", "win", "⌘":
			if mods&ModSuper != 0 {
				return Chord{}, false
			}
			mods |= ModSuper
		default:
			if key != "" {
				return Chord{}, false
			}
			canon := canonicalKeyToken(raw)
			if canon == "" {
				return Chord{}, false
			}
			key = canon
		}
	}
	if key == "" {
		return Chord{}, false
	}
	chord := NewChord(mods, key)
	if chord.IsZero() {
		return Chord{}, false
	}
	return chord, true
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
		// macOS modifier symbols can appear adjacent to each other and the key.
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

var namedKeyCanon = map[string]string{
	"enter":          "Enter",
	"return":         "Enter",
	"escape":         "Escape",
	"esc":            "Escape",
	"backspace":      "Backspace",
	"tab":            "Tab",
	"space":          "Space",
	"spacebar":       "Space",
	"delete":         "Delete",
	"del":            "Delete",
	"insert":         "Insert",
	"ins":            "Insert",
	"home":           "Home",
	"end":            "End",
	"pageup":         "PageUp",
	"pgup":           "PageUp",
	"pagedown":       "PageDown",
	"pgdn":           "PageDown",
	"arrowleft":      "ArrowLeft",
	"left":           "ArrowLeft",
	"arrowright":     "ArrowRight",
	"right":          "ArrowRight",
	"arrowup":        "ArrowUp",
	"up":             "ArrowUp",
	"arrowdown":      "ArrowDown",
	"down":           "ArrowDown",
	"minus":          "Minus",
	"-":              "Minus",
	"_":              "Minus",
	"equal":          "Equal",
	"=":              "Equal",
	"+":              "Equal",
	"plus":           "Equal",
	"comma":          "Comma",
	",":              "Comma",
	"period":         "Period",
	".":              "Period",
	"dot":            "Period",
	"slash":          "Slash",
	"/":              "Slash",
	"?":              "Slash",
	"semicolon":      "Semicolon",
	";":              "Semicolon",
	":":              "Semicolon",
	"quote":          "Quote",
	"'":              "Quote",
	`"`:              "Quote",
	"apostrophe":     "Quote",
	"bracketleft":    "BracketLeft",
	"[":              "BracketLeft",
	"lbracket":       "BracketLeft",
	"bracketright":   "BracketRight",
	"]":              "BracketRight",
	"rbracket":       "BracketRight",
	"backslash":      "Backslash",
	`\`:              "Backslash",
	"backquote":      "Backquote",
	"`":              "Backquote",
	"~":              "Backquote",
	"grave":          "Backquote",
	"backtick":       "Backquote",
	"contextmenu":    "ContextMenu",
	"menu":           "ContextMenu",
	"browserback":    "BrowserBack",
	"back":           "BrowserBack",
	"browserforward": "BrowserForward",
	"forward":        "BrowserForward",
}

func canonicalKeyToken(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if len(s) == 1 {
		b := s[0]
		if b >= 'a' && b <= 'z' {
			return string(b - ('a' - 'A'))
		}
		if (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') {
			return s
		}
	}
	low := strings.ToLower(s)
	if len(low) >= 2 && len(low) <= 3 && low[0] == 'f' {
		if n, err := strconv.Atoi(low[1:]); err == nil && n >= 1 && n <= 12 {
			return "F" + strconv.Itoa(n)
		}
	}
	if canon, ok := namedKeyCanon[low]; ok {
		return canon
	}
	return s
}
