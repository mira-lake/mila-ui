package keybindingscore

import (
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

// jsonEntry represents a single override or unbind record in exported keybindings JSON.
type jsonEntry struct {
	Command string `json:"command"`
	Key     string `json:"key"`
	When    string `json:"when,omitempty"`
}

// normalizeWhenJSON normalizes a scope expression for JSON export, returning an
// empty string for global scopes so the "when" property is omitted.
func normalizeWhenJSON(scope string) string {
	s := strings.TrimSpace(scope)
	if shortcutcore.IsGlobalScope(s) {
		return ""
	}
	return s
}

// isModified reports whether a binding is custom or differs from its default
// chord or default scope.
func isModified(custom bool, chord, def shortcutcore.Chord, scope, defaultScope string) bool {
	return custom || !chord.Equal(def) || scope != defaultScope
}

// ModifiedCountFunc counts modified entries in an indexed collection.
func ModifiedCountFunc(n int, modified func(int) bool) int {
	count := 0
	for i := range n {
		if modified(i) {
			count++
		}
	}
	return count
}

// overrideEntriesFunc computes override entries from caller-owned rows without
// copying into []Item.
func overrideEntriesFunc(n int, read func(int) (id string, custom bool, defChord, chord shortcutcore.Chord, defScope, scope string)) []jsonEntry {
	entries := make([]jsonEntry, 0, 8)
	var canonicalEnv shortcutcore.HostEnv
	for i := range n {
		id, custom, defChord, chord, defScope, scope := read(i)
		if !isModified(custom, chord, defChord, scope, defScope) {
			continue
		}
		if !custom && !defChord.IsZero() {
			entries = append(entries, jsonEntry{
				Command: id,
				Key:     "-" + strings.ToLower(defChord.String(canonicalEnv)),
				When:    normalizeWhenJSON(defScope),
			})
		}
		if !chord.IsZero() {
			entries = append(entries, jsonEntry{
				Command: id,
				Key:     strings.ToLower(chord.String(canonicalEnv)),
				When:    normalizeWhenJSON(scope),
			})
		}
	}
	return entries
}

// FormatOverridesJSONFunc formats caller-owned override rows as indented JSON.
func FormatOverridesJSONFunc(n int, read func(int) (id string, custom bool, defChord, chord shortcutcore.Chord, defScope, scope string)) string {
	return marshalEntries(overrideEntriesFunc(n, read))
}

func marshalEntries(entries []jsonEntry) string {
	if len(entries) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.Grow(len(entries)*64 + 4)
	b.WriteString("[\n")
	for i, e := range entries {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString("  {\n    \"command\": ")
		writeJSONString(&b, e.Command)
		b.WriteString(",\n    \"key\": ")
		writeJSONString(&b, e.Key)
		if e.When != "" {
			b.WriteString(",\n    \"when\": ")
			writeJSONString(&b, e.When)
		}
		b.WriteString("\n  }")
	}
	b.WriteString("\n]")
	return b.String()
}

const hexLower = "0123456789abcdef"

func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' && c != '<' && c != '>' && c != '&' {
				i++
				continue
			}
			b.WriteString(s[start:i])
			switch c {
			case '"', '\\':
				b.WriteByte('\\')
				b.WriteByte(c)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				b.WriteString(`\u00`)
				b.WriteByte(hexLower[c>>4])
				b.WriteByte(hexLower[c&0x0f])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteString(s[start:i])
			b.WriteString(`\ufffd`)
			i += size
			start = i
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			b.WriteString(s[start:i])
			b.WriteString(`\u202`)
			b.WriteByte(hexLower[r&0x0f])
			i += size
			start = i
			continue
		}
		i += size
	}
	b.WriteString(s[start:])
	b.WriteByte('"')
}
