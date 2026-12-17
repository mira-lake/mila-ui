package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDrawerSourceDoesNotAllocateWhenUnchanged(t *testing.T) {
	right := compiledExample("Drawer-01")
	left := compiledExample("Drawer-02")
	if right == left {
		t.Fatal("left and right sources are identical")
	}
	if !strings.Contains(right, "surface.DrawerRight") || !strings.Contains(left, "surface.DrawerLeft") {
		t.Fatalf("drawer sides mismatch:\nright:\n%s\nleft:\n%s", right, left)
	}
	s := New()
	defer s.Close()
	for i, code := range []string{"Drawer-01", "Drawer-02"} {
		want := compiledExample(code)
		detail := s.drawerSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if allocs := testing.AllocsPerRun(50, func() { _ = compiledExample(code) }); allocs != 0 {
			t.Fatalf("compiledExample(%q) allocated: %g", code, allocs)
		}
	}
}

func TestDrawerGalleryForms(t *testing.T) {
	for i := range drawerIDs {
		code := []string{"Drawer-01", "Drawer-02"}[i]
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != drawerIDs[i] || entry.NavigationModule != "抽屉" {
			t.Fatal("missing identity")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "consumer.go", "package example\nfunc view() {\n"+compiledExample(code)+"\n}\n", parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		d := drawerDemo{}
		tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderDrawer(i, &d) }, 1000, 700)
		tt.SetLocale("en")
		wantTitle, _, wantSave, _ := drawerSceneStrings(i, "en")
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		tt.Type("Night reading")
		panel, ok := tt.AccessByRole(ui.RoleDialog, wantTitle)
		if !ok {
			t.Fatalf("drawer %s (%q) is missing", code, wantTitle)
		}
		saveBefore, ok := tt.Find(wantSave)
		if !ok {
			t.Fatalf("fixed save action %q is missing", wantSave)
		}
		tt.Wheel(ui.Point{X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.H / 2}, 0, 240, false, 0)
		tt.Advance(time.Second)
		offset := d.Scroll.Y()
		saveAfter, ok := tt.Find(wantSave)
		if offset <= 0 || !ok || saveAfter != saveBefore {
			t.Fatalf("wheel did not scroll just the body: offset %v, save before %+v and after %+v", offset, saveBefore, saveAfter)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if d.Open.Peek() || d.Draft.Peek() != "Night reading" {
			t.Fatalf("host state: %+v", d)
		}
		mustClick(t, tt, "Open panel")
		tt.Advance(time.Second)
		if d.Scroll.Y() != offset {
			t.Fatalf("reopening changed scroll offset from %v to %v", offset, d.Scroll.Y())
		}
		mustClick(t, tt, wantSave)
		tt.Advance(time.Second)
		if !d.Saved.Peek() || d.Open.Peek() {
			t.Fatal("explicit save failed")
		}
	}
}

func TestDrawerDistinctRightPreferencesAndLeftOutline(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run("right-preferences/"+lang, func(t *testing.T) {
			d := drawerDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				renderDrawer(0, &d)
			}, 1000, 760)
			tt.SetLocale(lang)
			mustClick(t, tt, galleryText(lang, "drawerOpen"))
			tt.Advance(time.Second)

			if tt.HasText(fmt.Sprintf("01 · %s", galleryText(lang, "drawerSection"))) {
				t.Fatal("right drawer still renders repeated placeholder paragraphs")
			}
			preview := galleryText(lang, "drawerParagraph")
			before, ok := tt.Find(preview)
			if !ok || before.H <= 0 {
				t.Fatal("missing reading preview")
			}
			d.WrapLines.Set(false)
			tt.Frame()
			single, ok := tt.Find(preview)
			if !ok || single.H <= 0 || single.H >= before.H {
				t.Fatalf("turning off wrapping should shorten preview: %v -> %v", before, single)
			}
			d.WrapLines.Set(true)
			tt.Frame()
			mustClick(t, tt, "18")
			mustClick(t, tt, galleryText(lang, "settingsDemoDensityCompact"))
			if d.BodySize.Peek() != "section" || d.Density.Peek() != "compact" {
				t.Fatalf("preferences did not update: bodySize=%q density=%q", d.BodySize.Peek(), d.Density.Peek())
			}
		})

		t.Run("left-outline/"+lang, func(t *testing.T) {
			d := drawerDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderDrawer(1, &d)
			}, 1000, 760)
			tt.SetLocale(lang)
			mustClick(t, tt, galleryText(lang, "drawerOpen"))
			tt.Advance(time.Second)

			if tt.HasText(fmt.Sprintf("01 · %s", galleryText(lang, "drawerSection"))) {
				t.Fatal("left drawer still renders repeated placeholder paragraphs")
			}
			for i, keyboard := range []bool{false, true} {
				d.Scroll.ScrollTo(0, 0)
				tt.Advance(time.Second)
				idx := len(drawerOutlineChapters) - 1 - i
				label := fmt.Sprintf("%02d · %s", idx+1, galleryText(lang, drawerOutlineChapters[idx].titleKey))
				btn, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || btn.Bounds.Empty() {
					t.Fatalf("missing chapter button %q", label)
				}
				if keyboard {
					if err := tt.Focus(label); err != nil {
						t.Fatal(err)
					}
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.ClickAt(btn.Bounds.Center())
				}
				tt.Advance(time.Second)
				heading, ok := tt.AccessByRole(ui.RoleHeading, label)
				if !ok || heading.Offscreen || heading.Bounds.Empty() || d.ActiveChapter.Peek() != idx || d.Scroll.Y() <= 0 {
					t.Fatalf("chapter %q was not brought into view: %+v offset=%v", label, heading, d.Scroll.Y())
				}
			}
		})
	}
}

func TestDrawerReadingScaleFollowsTypography(t *testing.T) {
	d := drawerDemo{}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, Typography: theme.TypographyOptions{BaseSize: 16, ReadingFont: "Georgia"}})
	tt := newGalleryTester(t, func() {
		theme.WithAppearance(app, func() { renderDrawer(0, &d) })
	}, 1080, 900)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "drawerOpen"))
	tt.Advance(time.Second)
	if !tt.HasExactText("20") || tt.HasExactText("14") {
		t.Fatalf("drawer sizes did not follow the reading scale: %v", tt.Texts())
	}
	mustClick(t, tt, "20")
	if d.BodySize.Peek() != "section" {
		t.Fatal("largest displayed size does not select the section font")
	}
}
