package keybindingscore_test

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
)

func TestChordNormalizationModifierOrderAndCompare(t *testing.T) {
	// Unknown modifier bits stripped and deterministic modifier order enforced.
	raw := keybindingscore.Chord{Modifiers: keybindingscore.ModSuper | keybindingscore.ModShift | keybindingscore.ModCtrl | keybindingscore.ModAlt | keybindingscore.Modifiers(0xF0), Key: "k"}
	norm := raw.Normalized()
	if norm.Modifiers != (keybindingscore.ModCtrl|keybindingscore.ModAlt|keybindingscore.ModShift|keybindingscore.ModSuper) || norm.Key != "K" {
		t.Fatalf("Normalized = %+v", norm)
	}
	if !raw.HasModifier() || raw.IsZero() || !raw.Equal(norm) {
		t.Fatal("normalized chord predicates failed")
	}
	if got := raw.String(); got != "Ctrl+Alt+Shift+Super+K" {
		t.Fatalf("String = %q", got)
	}
	if got := keybindingscore.OrderedModifiers(raw.Modifiers); !slices.Equal(got, []keybindingscore.Modifiers{
		keybindingscore.ModCtrl, keybindingscore.ModAlt, keybindingscore.ModShift, keybindingscore.ModSuper,
	}) {
		t.Fatalf("OrderedModifiers = %v", got)
	}
	if got := keybindingscore.ModifierTokens(raw.Modifiers); !slices.Equal(got, []string{"Ctrl", "Alt", "Shift", "Super"}) {
		t.Fatalf("ModifierTokens = %v", got)
	}
	if keybindingscore.OrderedModifiers(0) != nil || keybindingscore.ModifierTokens(0) != nil {
		t.Fatal("zero modifiers should return nil")
	}

	// Zero, empty, bare Tab, and Shift+Tab normalize to zero Chord.
	for _, zero := range []keybindingscore.Chord{
		{},
		keybindingscore.NewChord(keybindingscore.ModCtrl, "   "),
		keybindingscore.NewChord(0, "Tab"),
		keybindingscore.NewChord(keybindingscore.ModShift, "tab"),
	} {
		if !zero.IsZero() || zero.String() != "" || zero.HasModifier() {
			t.Errorf("expected zero chord for %+v", zero)
		}
	}
	// Ctrl+Tab remains valid.
	ctrlTab := keybindingscore.NewChord(keybindingscore.ModCtrl, "tab")
	if ctrlTab.IsZero() || ctrlTab.String() != "Ctrl+Tab" {
		t.Fatalf("Ctrl+Tab = %+v (%q)", ctrlTab, ctrlTab.String())
	}

	// CompareChords provides total deterministic ordering.
	chords := []keybindingscore.Chord{
		keybindingscore.NewChord(keybindingscore.ModSuper, "A"),
		keybindingscore.NewChord(keybindingscore.ModCtrl, "Z"),
		{},
		keybindingscore.NewChord(keybindingscore.ModCtrl, "A"),
		keybindingscore.NewChord(0, "F1"),
	}
	slices.SortFunc(chords, keybindingscore.CompareChords)
	wantOrder := []string{"", "F1", "Ctrl+A", "Ctrl+Z", "Super+A"}
	for i, want := range wantOrder {
		if got := chords[i].String(); got != want {
			t.Fatalf("sorted[%d] = %q, want %q", i, got, want)
		}
	}
	if keybindingscore.CompareChords(keybindingscore.Chord{}, keybindingscore.Chord{}) != 0 {
		t.Fatal("zero chords should compare equal")
	}
	if keybindingscore.CompareChords(ctrlTab, keybindingscore.Chord{}) <= 0 {
		t.Fatal("assigned chord should sort after zero chord")
	}
}

func TestParseChordAliasesAndErrors(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"shift+ctrl+k", "Ctrl+Shift+K"},
		{"⌘⇧K", "Shift+Super+K"},
		{"⌃⌥return", "Ctrl+Alt+Enter"},
		{"Control+Option+esc", "Ctrl+Alt+Escape"},
		{"cmd+spacebar", "Super+Space"},
		{"win+f12", "Super+F12"},
		{"Ctrl++", "Ctrl+Equal"},
		{"+", "Equal"},
		{"Alt+left", "Alt+ArrowLeft"},
		{"CustomKey", "CustomKey"},
		{"0", "0"},
		{"A", "A"},
	}
	for _, tc := range valid {
		c, ok := keybindingscore.ParseChord(tc.in)
		if !ok || c.String() != tc.want {
			t.Errorf("ParseChord(%q) = (%q, %v), want (%q, true)", tc.in, c.String(), ok, tc.want)
		}
	}

	invalid := []string{
		"Ctrl+Ctrl+K",
		"Alt+Opt+K",
		"Shift+⇧+K",
		"Cmd+Super+K",
		"Ctrl+A+B",
		"Ctrl+",
		"+K",
		"Ctrl",
		"Tab",
		"Shift+Tab",
	}
	for _, in := range invalid {
		if c, ok := keybindingscore.ParseChord(in); ok {
			t.Errorf("ParseChord(%q) unexpectedly succeeded: %+v", in, c)
		}
	}
}
