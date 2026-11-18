package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestShortcutGalleryKeycapsAndRecorderHostActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShortcutKeys-01")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	keycapChord := shortcut.NewChord(shortcut.PrimaryModifier(shortcut.PlatformAuto), ui.KeyK)
	if _, ok := tt.AccessByRole(ui.RoleGroup, keycapChord.Spoken(shortcut.PlatformAuto)); !ok || !tt.HasText("Shortcut Keycaps") {
		t.Fatal("keycaps detail did not render the accessible palette hint")
	}

	s.RestoreBrowserLocation("#components/ShortcutRecorder-01")
	tt.Frame()
	single := &s.Shortcuts.Forms[1]
	label := "Command Palette: Toggle: " + single.PrimaryChord.Spoken(single.platform())
	trigger, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing standalone recorder %q", label)
	}
	tt.ClickAt(trigger.Bounds.X+8, trigger.Bounds.Y+8)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	want := shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyP)
	if !single.PrimaryChord.Equal(want) || single.PrimaryState.Recording() ||
		!strings.Contains(single.LastChange, "Assigned "+want.Format(single.platform())+" to command.palette") {
		t.Fatalf("standalone form chord=%v, recording=%v, receipt=%q",
			single.PrimaryChord, single.PrimaryState.Recording(), single.LastChange)
	}

	s.RestoreBrowserLocation("#components/ShortcutRecorder-02")
	tt.Frame()
	scoped := &s.Shortcuts.Forms[2]
	target, other := &scoped.Rows[0], &scoped.Rows[2]
	original, candidate := target.Chord, other.Chord
	for _, replace := range []bool{false, true} {
		target.Chord, other.Chord = original, candidate
		scoped.ReplaceOnConflict = replace
		tt.Frame()
		label = "Command Palette: Toggle: " + target.Chord.Spoken(scoped.platform())
		trigger, ok = tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing scoped recorder %q", label)
		}
		tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
		tt.Key(candidate.Modifiers, candidate.Key)
		if !target.State.Candidate().Equal(candidate) || !target.Chord.Equal(original) || !other.Chord.Equal(candidate) {
			t.Fatalf("replace=%v: capture mutated scoped values before confirmation: target=%v, other=%v, candidate=%v",
				replace, target.Chord, other.Chord, target.State.Candidate())
		}
		if err := tt.Click("Use anyway"); err != nil {
			t.Fatal(err)
		}
		wantOther := candidate
		if replace {
			wantOther = shortcut.Chord{}
		}
		if target.State.HasConflict() || !target.Chord.Equal(candidate) || !other.Chord.Equal(wantOther) ||
			!strings.Contains(scoped.LastChange, "overlaps with \"Editor: Find\"") {
			t.Fatalf("replace=%v: host confirmation target=%v, other=%v, conflict=%v, receipt=%q",
				replace, target.Chord, other.Chord, target.State.HasConflict(), scoped.LastChange)
		}
	}
}

func TestShortcutCatalogFormsAndOwnerIsolation(t *testing.T) {
	expected := []struct {
		code string
		id   string
		page int
	}{
		{"ShortcutKeys-01", "shortcut-keys", 602},
		{"ShortcutRecorder-01", "shortcut-recorder", 603},
		{"ShortcutRecorder-02", "shortcut-recorder-conflict", 604},
	}
	for _, want := range expected {
		entry, ok := LookupCatalogCode(want.code)
		if !ok {
			t.Fatalf("LookupCatalogCode(%q) failed", want.code)
		}
		if entry.ID != want.id || entry.Index != want.page {
			t.Fatalf("%s resolved %+v, want id=%q page=%d", want.code, entry, want.id, want.page)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShortcutRecorder-01")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("ShortcutRecorder-01") || !tt.HasText("Shortcut Recorder") {
		t.Fatal("ShortcutRecorder-01 detail view missing heading or code")
	}

	// Start recording on the detail form and record Ctrl+Shift+P.
	s.Shortcuts.Forms[1].PrimaryState.Start()
	tt.Frame()
	if !s.Shortcuts.Forms[1].PrimaryState.Recording() {
		t.Fatal("expected detail recorder to enter recording state")
	}
	// Module and preview owners must remain isolated from detail form state.
	if s.Shortcuts.Modules[1].PrimaryState.Recording() || s.Shortcuts.Previews[1].PrimaryState.Recording() {
		t.Fatal("module/preview owners leaked recording state from detail form")
	}

	// Switch to Chinese and verify ShortcutRecorder-02 renders scoped rows cleanly.
	tt.SetLocale("zh-Hans")
	s.RestoreBrowserLocation("#components/ShortcutRecorder-02")
	tt.Frame()
	if !tt.HasText("ShortcutRecorder-02") || !tt.HasText("分作用域快捷键行") {
		t.Fatal("ShortcutRecorder-02 Chinese view missing expected title")
	}
	// Navigating away from ShortcutRecorder-01 must cancel its active capture on unmount.
	if s.Shortcuts.Forms[1].PrimaryState.Recording() {
		t.Fatal("unmounted ShortcutRecorder-01 failed to cancel active capture")
	}

	// Verify zero-value State renders preview cards without panicking.
	var zeroState State
	zeroTester := ui.NewTester(func(c *ui.Context) {
		for _, want := range expected {
			entry, _ := LookupCatalogCode(want.code)
			c.Key(want.code)
			zeroState.browserPreview(c, entry)
		}
	}, 960, 720)
	zeroTester.Frame()
	if zeroState.Shortcuts.Previews[1].PrimaryChord != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatalf("unexpected preview default chord: %v", zeroState.Shortcuts.Previews[1].PrimaryChord)
	}
}
