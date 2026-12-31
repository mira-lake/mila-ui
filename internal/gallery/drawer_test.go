package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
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
		if !ok || entry.key != drawerIDs[i] || entry.NavigationModule != "抽屉" {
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

func TestDrawerReadingTargets(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Drawer-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	d := &s.Drawers.Forms[0]
	open := validationTarget(t, tt, ui.RoleButton, "Open panel")
	tt.ClickAt(open.Bounds.Center())
	tt.Advance(time.Second)
	tt.Type("Evening notes")
	if d.Draft.Peek() != "Evening notes" || !tt.HasExactText("Evening notes") {
		t.Fatal("workspace name did not update the live preview")
	}

	size := validationTarget(t, tt, ui.RoleRadio, "18")
	compact := validationTarget(t, tt, ui.RoleRadio, "Compact")
	serif := validationTarget(t, tt, ui.RoleRadio, "Serif reading stack")
	wrap := validationTarget(t, tt, ui.RoleSwitch, "Wrap lines")
	save := validationTarget(t, tt, ui.RoleButton, "Save preferences")
	paragraph := func() ui.Rect {
		return validationTarget(t, tt, ui.RoleText, galleryText("en", "drawerParagraph")).Bounds
	}
	before := paragraph()
	for _, target := range []ui.AccessInfo{size, serif, compact, wrap} {
		tt.ClickAt(target.Bounds.Center())
		got := validationTarget(t, tt, target.Role, target.Name)
		if !got.Focused || got.Checked != (target.Role == ui.RoleRadio) {
			t.Errorf("click at original %q bounds %v reached %+v", target.Name, target.Bounds, got)
		}
		if target.Name == serif.Name && (d.BodySize.Peek() != "section" || d.Density.Peek() != "comfortable" || d.FontStack.Peek() != "serif") {
			t.Fatal("did not preview the largest comfortable serif sample")
		}
		after := paragraph()
		if target.Name == size.Name && after.H <= before.H ||
			(target.Name == compact.Name || target.Name == wrap.Name) && after.H >= before.H {
			t.Errorf("unexpected preview height after %q: %v -> %v", target.Name, before, after)
		}
		before = after
		checkValidationTargets(t, tt, size, compact, serif, wrap, save)
	}
	tt.ClickAt(save.Bounds.Center())
	tt.Advance(time.Second)
	receipt := validationTarget(t, tt, ui.RoleStatus, "Preferences saved")
	if !d.Saved.Peek() || d.Open.Peek() || !tt.Focused(open.Name) || receipt.Bounds.Y < open.Bounds.Y+open.Bounds.H+theme.SpaceInline {
		t.Fatalf("save did not return to the trigger with a separate receipt: %v, %v", open.Bounds, receipt.Bounds)
	}
	checkValidationTargets(t, tt, open)
	tt.ClickAt(open.Bounds.Center())
	tt.Advance(time.Second)
	if d.Draft.Peek() != "Evening notes" || d.BodySize.Peek() != "section" || d.Density.Peek() != "compact" || d.FontStack.Peek() != "serif" || d.WrapLines.Peek() {
		t.Fatal("reopening lost reading preferences")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.Open.Peek() || !tt.Focused(open.Name) {
		t.Fatal("Escape did not return focus to the trigger")
	}
}

func TestDrawerReadingKeyboardAfterResize(t *testing.T) {
	d := drawerDemo{}
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}})
	tt := newGalleryTester(t, func() {
		theme.WithAppearance(app, func() { renderDrawer(0, &d) })
	}, 1280, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, "Open panel")
	tt.SetZoom(1.25)
	tt.Resize(860, 650)
	tt.Frame()
	footer := validationTarget(t, tt, ui.RoleButton, "Save preferences")
	for _, name := range []string{"18", "Comfortable", "Follow UI font", "Wrap lines"} {
		tt.Key(0, ui.KeyTab)
		tt.Advance(time.Second)
		role := ui.RoleRadio
		if name == "Wrap lines" {
			role = ui.RoleSwitch
		}
		control, ok := tt.AccessByRole(role, name)
		if !ok || !control.Focused || control.Offscreen || control.Bounds.Y+control.Bounds.H > footer.Bounds.Y {
			t.Fatalf("expected visible focus on %q above footer %v, got %+v", name, footer.Bounds, control)
		}
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyTab)
	if d.WrapLines.Peek() || !tt.Focused(footer.Name) {
		t.Fatal("wrap and save keyboard path failed")
	}
	checkValidationTargets(t, tt, footer)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !d.Saved.Peek() || d.Open.Peek() || !tt.Focused("Open panel") {
		t.Fatal("keyboard save did not return to the launcher")
	}
	validationTarget(t, tt, ui.RoleStatus, "Preferences saved")
}

func TestDrawerReadingFirstLayout(t *testing.T) {
	d := drawerDemo{}
	tt := newGalleryTester(t, func() { renderDrawer(0, &d) }, 1060, 1040, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, "Open panel")
	compact := validationTarget(t, tt, ui.RoleRadio, "Compact")
	tt.Frame()
	checkValidationTargets(t, tt, compact)
	title := strings.TrimSpace(strings.Repeat("Evening notes ", 10))
	tt.Type(title)
	long := validationTarget(t, tt, ui.RoleText, title)
	moved := validationTarget(t, tt, ui.RoleRadio, "Compact")
	if moved.Bounds.Y <= compact.Bounds.Y {
		t.Fatal("long title did not expand the reading card")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Notes")
	short := validationTarget(t, tt, ui.RoleText, "Notes")
	if short.Bounds.H >= long.Bounds.H {
		t.Fatalf("title did not reflow: %v -> %v", long.Bounds, short.Bounds)
	}
	checkValidationTargets(t, tt, compact)
	tt.Frame()
	checkValidationTargets(t, tt, compact)
}

func TestDrawerReadingScrollAfterLayoutChange(t *testing.T) {
	d := drawerDemo{}
	options := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := newGalleryTester(t, func() {
		theme.WithOptions(options, func() { renderDrawer(0, &d) })
	}, 1040, 660, reducedMotionTesterOptions)
	var previous float32
	for _, tc := range []struct {
		language string
		width    float32
		mode     theme.AppearanceMode
		base     float32
	}{
		{"en", 1040, theme.AppearanceDark, 0},
		{"zh-Hans", 700, theme.AppearanceLight, 0},
		{"en", 1100, theme.AppearanceBlack, theme.BaseSizeMax},
		{"en", 1040, theme.AppearanceDark, 0},
	} {
		tt.SetLocale(tc.language)
		tt.Resize(tc.width, 660)
		options.Set(theme.AppearanceOptions{Mode: tc.mode, Typography: theme.TypographyOptions{BaseSize: tc.base}})
		tt.Frame()
		open := galleryText(tc.language, "drawerOpen")
		mustClick(t, tt, open)
		initial := d.Scroll.MaxY()
		tt.Frame()
		limit := d.Scroll.MaxY()
		want := min(previous, limit)
		if limit <= 0 || initial != limit || d.Scroll.Y() != want {
			t.Errorf("%+v: first range %v, settled %v, offset %v, want %v", tc, initial, limit, d.Scroll.Y(), want)
		}
		d.Scroll.ScrollTo(0, math.MaxFloat32)
		tt.Frame()
		compact := validationTarget(t, tt, ui.RoleRadio, galleryText(tc.language, "settingsDemoDensityCompact"))
		wrap := validationTarget(t, tt, ui.RoleSwitch, galleryText(tc.language, "switchLabel"))
		tt.ClickAt(wrap.Bounds.Center())
		if !tt.Focused(wrap.Name) || d.WrapLines.Peek() == wrap.Checked {
			t.Fatal("wrap control was not reachable at the end of the drawer")
		}
		previous = d.Scroll.Y()
		tt.Key(0, ui.KeyEscape)
		mustClick(t, tt, open)
		checkValidationTargets(t, tt, compact, wrap)
		tt.Frame()
		checkValidationTargets(t, tt, compact, wrap)
		tt.Key(0, ui.KeyEscape)
	}
}

func TestDrawerOutlineKeyboardReturnShowsNote(t *testing.T) {
	d := drawerDemo{}
	tt := newGalleryTester(t, func() { renderDrawer(1, &d) }, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "drawerOpen"))
	tt.Advance(time.Second)
	mustClick(t, tt, "04 · "+galleryText("en", drawerOutlineChapters[3].titleKey))
	for range 4 {
		tt.Key(ui.Shift, ui.KeyTab)
	}
	tt.Advance(time.Second)
	note, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "drawerOutlineNote"))
	if !ok || !note.Focused || note.Bounds.H < note.UnclippedBounds.H {
		t.Fatalf("note clipped on return: %+v", note)
	}
}

func TestDrawerNewDraftClearsSavedReceipt(t *testing.T) {
	d := drawerDemo{}
	tt := newGalleryTester(t, func() { renderDrawer(0, &d) }, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Open panel")
	tt.Advance(time.Second)
	mustClick(t, tt, "Save preferences")
	tt.Advance(time.Second)
	mustClick(t, tt, "Open panel")
	tt.Advance(time.Second)
	tt.Type("Revised draft")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.Draft.Peek() != "Revised draft" || tt.HasExactText("Preferences saved") {
		t.Fatal("saved receipt no longer matches draft")
	}
}
