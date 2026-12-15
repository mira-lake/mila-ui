package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconButtonToolbarUsage(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-03")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	// Compare each face to its own surrounding surface. Card, document and
	// consumer can have different backgrounds and still agree on emphasis.
	copyFilled := copyIconHasFill(t, tt)
	entry, _ := LookupCatalogCode("Button-03")
	card := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(s.Appearance.Theme)
		ui.Column().Style(style.Padding(12)).Children(func() { s.browserPreview(entry) })
	}, 400, 120)
	if copyIconHasFill(t, card) != copyFilled {
		t.Fatal("Copy has different resting emphasis in the card and document")
	}

	tt.SetClipboard("previous content")
	mustClick(t, tt, "复制")
	if tt.Clipboard() != "previous content" || !tt.HasText(galleryText("zh-Hans", "buttonSections24", map[string]any{"action": "复制"})) {
		t.Fatal("the status should report the press and leave the clipboard alone")
	}
	tt.SetLocale("en")
	if !tt.HasText("Icon actions") || !tt.HasText("Pressed “Copy”.") {
		t.Fatal("English Button-03 did not translate its heading and previous action")
	}
	if tt.HasText("Square icon buttons with accessible names and tooltips.") {
		t.Fatal("minimal detail page should not render Purpose subtitle under the big title")
	}
	mustClick(t, tt, "Refresh")
	if !tt.HasText("Pressed “Refresh”.") {
		t.Fatal("Button-03 did not report the English action that ran")
	}

	wantCode := compiledExample("Button-03")
	for i, setting := range []struct {
		language          string
		toggle            string
		disabled, reduced bool
	}{
		{"zh-Hans", "", false, false},
		{"zh-Hans", "buttonSpecimen01", true, false},
		{"en", "buttonSpecimen02", true, true},
		{"en", "buttonSpecimen01", false, true},
	} {
		tt.SetLocale(setting.language)
		if setting.toggle != "" {
			mustClick(t, tt, galleryText(setting.language, setting.toggle))
		}
		for _, key := range []string{"buttonSections18", "buttonSections19", "buttonSections20", "buttonSections21", "buttonSections22"} {
			label := galleryText(setting.language, key)
			item, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || item.Disabled != setting.disabled {
				t.Fatalf("setting %d: button %q disabled=%v, found=%v", i, label, item.Disabled, ok)
			}
		}
		actionKey := "documentCodeCopy"
		if i > 0 {
			actionKey = "documentCodeCopied"
		}
		copyLabel := galleryText(setting.language, "codeAction", map[string]any{
			"action": galleryText(setting.language, actionKey), "example": entry.Code + " · Go",
		})
		s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
		tt.Frame()
		tt.SetClipboard("")
		mustClick(t, tt, copyLabel)
		s.documentState().Scroll.ScrollTo(0, 0)
		tt.Frame()
		if code := tt.Clipboard(); code != wantCode {
			t.Fatalf("setting %d: copied code drifted from compiled Button-03:\ngot:\n%s\nwant:\n%s", i, code, wantCode)
		}
		if detail := s.iconButtonDetail(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
			t.Fatalf("setting %d: Button-03 detail drifted (dynamic=%v)", i, detail.BuildCode != nil)
		}
	}
	testCopiedUsage(t, fmt.Sprintf(`package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedIconActions(t *testing.T) {
	last := ""
	copyAction := func() { last = "copy" }
	refresh := func() { last = "refresh" }
	undo := func() { last = "undo" }
	redo := func() { last = "redo" }
	remove := func() { last = "remove" }
	tt := ui.NewTester(func() {
%s
	}, 400, 160)
	defer tt.Close()
	tt.MoveTo(ui.Point{X: 390, Y: 150})
	labels := []string{"Copy", "Refresh", "Undo", "Redo", "Remove"}
	for i, id := range []string{"copy", "refresh", "undo", "redo", "remove"} {
		label := labels[i]
		item, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || item.Disabled { t.Fatalf("copied button %%q: %%+v", label, item) }
		if i == 0 {
			r := item.Bounds
			img, y := tt.Image(), int(r.Y+r.H/2)
			filled := img.RGBAAt(int(r.X)+6, y) != img.RGBAAt(int(r.X+r.W)+2, y)
			if filled != %t { t.Fatal("copied Copy face disagrees with document") }
		}
		last = ""
		tt.ClickAt(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
		if last != id {
			t.Fatalf("clicked %%q, callback=%%q", id, last)
		}
	}
}`, wantCode, copyFilled), "TestCopiedIconActions")
}

func copyIconHasFill(t *testing.T, tt *ui.Tester) bool {
	t.Helper()
	item, ok := tt.AccessByRole(ui.RoleButton, "复制")
	if !ok {
		t.Fatal("missing Copy icon")
	}
	r := item.Bounds
	img, y := tt.Image(), int(r.Y+r.H/2)
	return img.RGBAAt(int(r.X)+6, y) != img.RGBAAt(int(r.X+r.W)+2, y)
}
