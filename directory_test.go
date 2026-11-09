package mila_test

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestDirectoryNativeDraftAndAdoption(t *testing.T) {
	open := true
	draft := "/synthetic"
	view := mila.DirectoryPickerState{Selected: -1}
	nav, used := "", ""
	cancel := 0
	o := mila.DirectoryOptions{Labels: mila.DirectoryLabels{Title: "Directory", Path: "Path", Go: "Go", Parent: "Parent", Cancel: "Cancel", Use: "Use", Close: "Close", Listing: "Listing"}, ListingPath: "/synthetic", Confirmed: true, CanUse: true, Navigate: func(p string) { nav = p }, Use: func(p string) { used = p }, Cancel: func() { cancel++ }}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(true)); mila.DirectoryPicker(c, &open, &draft, &view, o) }, 390, 844)
	tt.Click("Path")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("/合成 空格/资料")
	tt.Compose("候选", 2)
	tt.Key(0, ui.KeyEnter)
	if nav != "" || used != "" {
		t.Fatalf("IME action nav=%q used=%q draft=%q", nav, used, draft)
	}
	tt.Compose("", 0)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != draft {
		t.Fatalf("copy %q want %q", tt.Clipboard(), draft)
	}
	before := draft
	tt.SetClipboard(`D:\Synthetic space\中文`)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != before {
		t.Fatalf("undo %q want %q", draft, before)
	}
	tt.Click("Go")
	if nav != draft || used != "" {
		t.Fatal("navigation adopted or wrong path")
	}
	o.Loading = true
	tt.Frame()
	tt.Click("Use")
	if used != "" {
		t.Fatal("adopted pending location")
	}
	o.Loading = false
	o.Error = "Synthetic denied"
	tt.Frame()
	tt.Click("Use")
	if used != "" {
		t.Fatal("adopted failed location")
	}
	o.Error = ""
	tt.Frame()
	tt.Click("Use")
	if used != "/synthetic" {
		t.Fatalf("used draft instead of verified listing: %q", used)
	}
	tt.Key(0, ui.KeyEscape)
	if open || cancel != 1 {
		t.Fatalf("dismiss open %v cancel %d", open, cancel)
	}
}
