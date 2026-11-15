package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestShortcutCatalogFormsAndOwnerIsolation(t *testing.T) {
	expected := []struct {
		code string
		id   string
		page int
	}{
		{"ShortcutKeys-01", "shortcut-keys", 581},
		{"ShortcutRecorder-01", "shortcut-recorder", 582},
		{"ShortcutRecorder-02", "shortcut-recorder-conflict", 583},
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
