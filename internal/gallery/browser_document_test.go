package gallery

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The page heading can share its label with the former stage heading in English.
func assertSinglePageHeading(t *testing.T, tt *ui.Tester, code, locale, stageTitle string) {
	t.Helper()
	entry, ok := LookupCatalogCode(code)
	if !ok {
		t.Fatalf("unknown catalog code %s", code)
	}
	title := displayName(locale, entry)
	count := 0
	for _, node := range tt.AccessAll() {
		if node.Role != ui.RoleHeading {
			continue
		}
		switch node.Name {
		case title:
			count++
		case stageTitle:
			t.Fatalf("%s still repeats the localized heading %q", code, stageTitle)
		}
	}
	if count != 1 {
		t.Fatalf("%s has %d headings named %q, want one", code, count, title)
	}
}

func TestOLEDContentsShowsSelectionWithALeadingLine(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/module/badge")
	tt := newGalleryTester(t, s.View, 1280, 900)
	entry1, _ := LookupCatalogCode("Badge-01")
	row, ok := tt.AccessByRole(ui.RoleButton, "跳转到01 · "+sidebarLabel("zh-Hans", entry1))
	if !ok || !row.Checked {
		t.Fatal("the current document section lost its selection semantics")
	}
	b := row.Bounds
	y := galleryPixel(b.Y + b.H/2)
	im := tt.Image()
	if face := im.RGBAAt(int(b.X+b.W-8), y); face != (color.RGBA{A: 255}) {
		t.Errorf("current section filled the row with %v", face)
	}
	if edge := im.RGBAAt(int(b.X+5), y); edge != (color.RGBA{168, 168, 168, 255}) {
		t.Errorf("leading selection mark = %v", edge)
	}
	for _, pt := range [][2]int{{int(b.X), y}, {int(b.X + 5), y - 9}, {int(b.X + 5), y + 8}} {
		if got := im.RGBAAt(pt[0], pt[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("selection mark extends into the focus perimeter at %v: %v", pt, got)
		}
	}
}

func TestBrowserDocumentNavigationAndExampleStructure(t *testing.T) {
	for _, width := range []int{1440, 1180, 768, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Sidebar-02")
			tt := newGalleryTester(t, s.View, float32(width), 844)
			d := s.documentState()
			heading, viewport := d.heading("usage").Bounds(), d.viewport.Bounds()
			// Single-section detail pages hide the right-side TOC and narrow TOC trigger.
			if tt.HasText("本页目录") || s.Browser.InfoOpen {
				t.Fatalf("single-section detail page should hide contents TOC at width=%d", width)
			}
			if d.Active != "usage" {
				t.Fatalf("single-section detail active = %q, want usage", d.Active)
			}
			entry := catalogEntry("Sidebar-02")
			pageTitle, ok := tt.AccessByRole(ui.RoleHeading, displayName(s.currentLocale(), entry))
			if !ok {
				t.Fatalf("missing page header title at width=%d", width)
			}
			headerBottom := pageTitle.Bounds.Y + pageTitle.Bounds.H
			if heading.Y < viewport.Y-1 || heading.Y < headerBottom-1 || heading.Y > headerBottom+48 || heading.Y+heading.H > viewport.Y+viewport.H {
				t.Fatalf("heading not aligned with reading viewport: heading=%v headerBottom=%g viewport=%v", heading, headerBottom, viewport)
			}
			preview, ok := tt.AccessByRole(ui.RoleTree, "图标侧栏示例")
			if !ok {
				t.Fatal("real icon variant missing")
			}
			settings, ok := tt.AccessByRole(ui.RoleCheckBox, "显示图标")
			if !ok || settings.Bounds.Y < preview.Bounds.Y+preview.Bounds.H {
				t.Fatal("demo settings were inserted above or inside the preview")
			}
			mustClick(t, tt, "代码展示")
			mustClick(t, tt, "显示图标")
			if s.sidebarExamples().Forms[1].Selected != "code" || s.sidebarExamples().Forms[0].Selected != "buttons" || tt.HasText("Icon: icons.") {
				t.Fatal("variant state leaked or its matching usage did not update")
			}
			if tt.HasText("已切换") || tt.HasText("用法节选") {
				t.Fatal("old counter or detached usage panel remains")
			}
			if tt.HasText("跳转到API") {
				t.Fatal("minimal detail page should not render removed API prose section")
			}
			tt.Scroll(ui.Point{X: viewport.X + viewport.W - 8, Y: viewport.Y + 100}, 0, 10000)
			tt.Frame()
			tt.Frame()
			offset := d.Scroll.Y()
			s.browserNavigate("Button-01", "~")
			tt.Frame()
			s.BrowserBack()
			tt.Frame()
			if s.sidebarExamples().Forms[1].Selected != "code" || s.sidebarExamples().Forms[1].WithIcons || s.documentState() != d || d.Scroll.Y() != offset {
				t.Fatal("returning discarded the document or example state")
			}
		})
	}
}

func TestSidebarDocumentUsageIsGoSyntax(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range sidebarFormIDs {
		code := s.sidebarDetail(index).resolveCode()
		source := "package example\nfunc view() {\n" + code + "\n}"
		if _, err := parser.ParseFile(token.NewFileSet(), "sidebar-example.go", source, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// Related regions align their visible content, while nested code retains a
// deliberate reading inset and text actions keep a separate usable hit area.
func TestExampleReadingFlowContentAnchors(t *testing.T) {
	for _, width := range []int{320, 960} {
		for _, dark := range []bool{false, true} {
			s := &State{}
			primary, setting := ui.NewSignal(false), ui.NewSignal(false)
			clicks := 0
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(float32(width))).Children(func() {
					s.documentExample(documentExampleOptions{ID: "alignment", Label: "Alignment", Code: "value := true", Preview: func() {
						checkbox.Checkbox(primary, checkbox.Options{Label: prop.Str("Primary visible label")}).Label("Primary control")
					}, Settings: func() {
						ui.Column().Children(func() {
							checkbox.Checkbox(setting, checkbox.Options{Label: prop.Str("Setting visible label")}).Label("Setting control")
							documentTextButton("Reset", style.Start).Label("Reset action").OnClick(func() { primary.Set(false); clicks++ })
						})
					}, Feedback: func() { ui.Text("Feedback text") }})
				})
			}, float32(width), 700)
			get := func(name string) ui.Rect {
				r, ok := tt.Find(name)
				if !ok {
					t.Fatalf("missing %s", name)
				}
				return r
			}
			choice, _ := tt.AccessByRole(ui.RoleCheckBox, "Primary control")
			control, _ := tt.AccessByRole(ui.RoleCheckBox, "Setting control")
			// Preview centers inside the open frameless stage.
			centerDiff := math.Abs(float64((choice.Bounds.X + choice.Bounds.W/2) - float32(width)/2))
			if centerDiff > 2 {
				t.Fatalf("preview not horizontally centered at %d: bounds=%v", width, choice.Bounds)
			}
			// Settings, feedback, and code headers share the same reading edge.
			for name, r := range map[string]ui.Rect{"settings heading": get(galleryText("zh-Hans", "documentExample01")), "reset visible text": get("Reset"), "code heading": get("Go"), "feedback text": get("Feedback text")} {
				if math.Abs(float64(r.X-control.Bounds.X)) > .1 {
					t.Fatalf("%s edge=%g differs from settings=%g", name, r.X, control.Bounds.X)
				}
			}
			if tt.HasText("value := true") {
				t.Fatal("code should start collapsed by default")
			}
			mustClick(t, tt, "展开")
			code := get("value := true")
			if code.X <= get("Go").X || code.X+code.W > float32(width) {
				t.Fatalf("nested code reading inset=%v", code)
			}
			action, _ := tt.AccessByRole(ui.RoleButton, "Reset action")
			text := get("Reset")
			if action.Bounds.W < 44 || action.Bounds.X > text.X || action.Bounds.X+action.Bounds.W < text.X+text.W {
				t.Fatal("visible alignment sacrificed text-action hit area")
			}
			if err := tt.Click("Primary control"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Setting control"); err != nil {
				t.Fatal(err)
			}
			if !primary.Peek() || !setting.Peek() {
				t.Fatal("settings/preview no longer operate independently")
			}
			if err := tt.Click("Reset action"); err != nil {
				t.Fatal(err)
			}
			if primary.Peek() || !setting.Peek() || clicks != 1 {
				t.Fatal("reset targeted another setting or dispatched twice")
			}
		}
	}
}

func TestCheckboxActualPageUsesSharedContentAnchors(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Checkbox-01")
		tt := newGalleryTester(t, s.View, float32(width), 844)
		preview, pok := tt.AccessByRole(ui.RoleCheckBox, "显示行号")
		settings, sok := tt.AccessByRole(ui.RoleCheckBox, "禁用当前示例")
		reset, rok := tt.Find("恢复初始选项")
		code, cok := tt.Find("Go")
		if !pok || !sok || !rok || !cok || settings.Bounds.X != reset.X || code.Y < settings.Bounds.Y {
			t.Fatalf("actual page anchors at%d: preview=%v setting=%v reset=%v code=%v", width, preview.Bounds, settings.Bounds, reset, code)
		}
		s.Close()
	}
}

func TestBrowserModulePageRendersCleanStylesAndDetailCodeControlsWork(t *testing.T) {
	for _, width := range []int{1440, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/module/badge")
			tt := newGalleryTester(t, s.View, float32(width), 900)
			if s.Mode != "module" || s.BrowserLocation() != "#components/module/badge" {
				t.Fatalf("unexpected module state: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
			// Reveal each variant through the contents navigation. Offscreen
			// module sections have no live preview until they enter the window.
			for _, id := range badgeIDs {
				e, _ := lookupCatalogKeyForTest(id)
				s.activeContentsState().jump(e.Code)
				tt.Frame()
				if !tt.HasText(e.Code) {
					t.Fatalf("missing badge variant %s on module page", e.Code)
				}
			}
			// Level-2 module page showcases pure control styles only — no settings, code blocks, or contract prose.
			_, settingsShown := tt.Find(galleryText("zh-Hans", "documentExample01"))
			if tt.HasText("Agent 阅读") || settingsShown || tt.HasText("控件合同") {
				t.Fatal("Level-2 module page leaked Level-3 usage settings, code block, or contract prose")
			}

			// C-zone / contents drawer still navigates smoothly across variants on the Level-2 page.
			if width < 1200 {
				mustClick(t, tt, "本页目录")
			}
			entry5, _ := LookupCatalogCode("Badge-05")
			mustClick(t, tt, "跳转到05 · "+sidebarLabel("zh-Hans", entry5))
			tt.Frame()
			tt.Frame()
			if s.activeContentsState().Active != entry5.Code || s.Browser.InfoOpen {
				t.Fatalf("module contents jump failed: active=%q drawer=%v", s.activeContentsState().Active, s.Browser.InfoOpen)
			}
			if width < 1200 {
				mustClick(t, tt, "本页目录")
			}
			entry1, _ := LookupCatalogCode("Badge-01")
			mustClick(t, tt, "跳转到01 · "+sidebarLabel("zh-Hans", entry1))
			tt.Frame()
			tt.Frame()

			// Clicking 查看用法 (or the variant heading) opens the Level-3 single page for usage & code.
			if s.activeContentsState().Active != entry1.Code {
				t.Fatalf("return to first form left contents at %s", s.activeContentsState().Active)
			}
			mustClick(t, tt, "查看用法")
			tt.Frame()
			if s.Mode != "" || s.BrowserLocation() != "#components/Badge-01" {
				t.Fatalf("open-single did not navigate to Badge-01: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
			// Scroll to the bottom code section; code starts collapsed by default, copies while collapsed, and expands on demand.
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			tt.Frame()
			if tt.HasText("badge.Box") || !tt.HasText("展开") || !tt.HasText("复制") {
				t.Fatal("Level-3 detail page missing collapsed Go code footer or utility buttons")
			}
			mustClick(t, tt, "复制：Badge-01 · Go")
			tt.Frame()
			if clipped := tt.Clipboard(); len(clipped) < 80 || !tt.HasText("已复制") {
				t.Fatalf("copy code while collapsed failed: len=%d", len(clipped))
			}
			mustClick(t, tt, "展开：Badge-01 · Go")
			tt.Frame()
			if !tt.HasText("badge.Box") || !tt.HasText("收起") {
				t.Fatal("clicking 展开 did not open the code box")
			}
			mustClick(t, tt, "收起：Badge-01 · Go")
			tt.Frame()
			if tt.HasText("badge.Box") || !tt.HasText("展开") {
				t.Fatal("clicking 收起 on Level-3 page did not collapse the code box")
			}

			// Step siblings and return to Level-2 module page.
			mustClick(t, tt, "下一项")
			tt.Frame()
			if s.BrowserLocation() != "#components/Badge-02" {
				t.Fatalf("sibling next did not advance to Badge-02: %q", s.BrowserLocation())
			}
			mustClick(t, tt, "查看全部 6 项")
			tt.Frame()
			if s.Mode != "module" || s.BrowserLocation() != "#components/module/badge" {
				t.Fatalf("view-all did not return to module page: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
		})
	}
}

func TestBrowserDocumentCodeUsesClipboardReceipt(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffStats-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetClipboard("previous content")
	tt.FailClipboard(errors.New("clipboard denied"))

	// Scroll the bottom code footer into the viewport before activating Copy.
	s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
	tt.Frame()
	mustClick(t, tt, "复制：DiffStats-01 · Go")
	tt.Frame()
	if tt.Clipboard() != "previous content" || tt.HasText("已复制") || !tt.HasText("复制失败") {
		t.Fatal("a refused clipboard write must show its failure and leave the old clipboard intact")
	}

	tt.FailClipboard(nil)
	mustClick(t, tt, "复制失败")
	tt.Frame()
	if tt.Clipboard() == "previous content" || tt.Clipboard() == "" || !tt.HasText("已复制") {
		t.Fatal("a successful retry must write the snippet and confirm the copy")
	}

	tt.FailClipboard(errors.New("clipboard denied again"))
	mustClick(t, tt, "已复制")
	tt.Frame()
	if tt.HasText("已复制") || !tt.HasText("复制失败") {
		t.Fatal("a later refusal must replace the previous success feedback")
	}
}

func TestStepperModuleExcludesUpdateContract(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/stepper")
	tt := newGalleryTester(t, s.View, 1440, 900)
	if tt.HasText(stepCopy("zh-Hans", "UpdatesContract")) {
		t.Fatal("module stage contains step update API contract")
	}
	s.RestoreBrowserLocation("#components/Stepper-03")
	tt.Frame()
	if tt.HasText(stepCopy("zh-Hans", "UpdatesContract")) {
		t.Fatal("minimal detail page should not render removed update contract prose")
	}
}

func TestBrowserModuleLazyTOCJumpsAndViewAllClearsQuery(t *testing.T) {
	// 1. Clicking a late/bottom section in a large lazy-mounted module TOC reliably highlights that section.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/button")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	for _, code := range []string{"PixelButton-01", "SlideConfirm-01", "Button-12"} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing %s", code)
		}
		targetLabel := "跳转到" + sidebarBadge(entry) + " · " + sidebarLabel("zh-Hans", entry)
		mustClick(t, tt, targetLabel)
		for range 4 {
			tt.Frame()
		}
		if got := s.activeContentsState().Active; got != entry.Code {
			t.Fatalf("TOC jump to %s settled on Active=%q, want %q", code, got, entry.Code)
		}
	}

	// 2. Clicking "View all N" (browser-module-all) after a single-code search clears s.Query and restores full module & sidebar.
	s.RestoreBrowserLocation("#components/Button-01?q=Button-01")
	tt.Frame()
	if s.Query != "Button-01" {
		t.Fatalf("expected active query Button-01, got %q", s.Query)
	}
	siblings, _ := siblingModuleEntries(catalogEntry(s.Code))
	mustClick(t, tt, galleryText("zh-Hans", "moduleViewAll", map[string]any{"count": len(siblings)}))
	tt.Frame()
	if s.Query != "" {
		t.Fatalf("moduleViewAll did not clear active search query: %q", s.Query)
	}
	if s.Mode != "module" || s.BrowserLocation() != "#components/module/button" {
		t.Fatalf("moduleViewAll navigated to mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}

	// 3. Home catalog overview at 1440x900 balances 4-card sections as 2x2 instead of 3+1 orphan rows.
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	tt.Frame()
	foundFoundation := false
	for _, sub := range s.Browser.catalogPlan.subsections {
		if len(sub.entries) == 4 {
			if sub.columns != 2 {
				t.Fatalf("4-card section %q used %d columns at 1440px, want 2 (balanced 2x2)", sub.key, sub.columns)
			}
			rows := s.Browser.catalogPlan.rows[sub.firstRow:sub.endRow]
			if len(rows) != 2 || len(rows[0].entries) != 2 || len(rows[1].entries) != 2 {
				t.Fatalf("4-card section %q rows unbalanced: len=%d", sub.key, len(rows))
			}
			if sub.module == "设计基础" {
				foundFoundation = true
			}
		}
	}
	if !foundFoundation {
		t.Fatal("did not verify 设计基础 4-card section in Home catalog plan")
	}
}

// A jump can arrive before the document has a viewport, or while a
// different heading is still being revealed. Only the latest jump wins.
func TestDocumentHeadingJumpsFollowTheMountedViewport(t *testing.T) {
	s := &State{}
	d := s.documentState()
	d.jump("second")
	width := ui.NewSignal(float32(480))
	outline := []documentOutlineItem{{ID: "first", Title: "First"}, {ID: "second", Title: "Second"}, {ID: "third", Title: "Third"}}
	var builds int
	tt := newGalleryTester(t, func() {
		builds++
		scroll := ui.ScrollView().Ref(&d.viewport).TrackScroll(d.Scroll).Style(style.Width(style.Fill), style.Height(style.Fill))
		scroll.Children(func() {
			col := ui.Column().Style(style.Width(width.Get), style.NoShrink(true))
			col.Children(func() {
				for _, sec := range outline {
					s.documentSection(d, nil, sec.ID, sec.Title, false, func() { ui.Column().Style(style.Height(340), style.NoShrink(true)) })
				}
			})
			s.trackDocumentScroll(d, width, outline, col.Size())
		})
	}, 480, 220, ui.TesterOptions{ReduceMotion: true})
	assertCurrent := func(id string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if d.Active != id || d.selected.Peek() != id || d.Pending != "" || math.Abs(float64(d.heading(id).Bounds().Y-d.viewport.Bounds().Y)) > 1 {
			t.Fatalf("jump to %s left active=%q selected=%q pending=%q scroll=%v title=%v", id, d.Active, d.selected.Peek(), d.Pending, d.Scroll.Y(), d.heading(id).Bounds())
		}
	}
	assertCurrent("second")
	first := *d.heading("first")
	d.jump("third")
	d.jump("first")
	assertCurrent("first")
	d.jump("third")
	assertCurrent("third")
	d.Scroll.ScrollTo(0, 0)
	assertCurrent("first")
	if builds != 1 || !first.Valid() || first != *d.heading("first") {
		t.Fatal("a jump replaced the document")
	}
}

func TestModuleMeasurementsFollowLanguageAndTypography(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/button")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := s.activeContentsState()
	entries := browserModuleEntries(s.Browser.Module)
	jump := func(code string) {
		t.Helper()
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatal(code)
		}
		d.jump(entry.Code)
		for range 4 {
			tt.Frame()
		}
		heading, viewport := d.heading(entry.Code).Bounds(), d.viewport.Bounds()
		if heading.Empty() || viewport.Empty() || math.Abs(float64(heading.Y-viewport.Y)) > 2 || d.Active != entry.Code {
			t.Errorf("%s did not align, heading=%v viewport=%v active=%q", code, heading, viewport, d.Active)
		}
	}
	check := func(change func()) {
		t.Helper()
		jump("Button-01")
		first := &d.moduleSections[0]
		estimate := estimatedModuleSectionHeight(entries[0])
		if !first.mounted || first.height == estimate {
			t.Fatalf("expected measured first section, height=%v estimate=%v", first.height, estimate)
		}
		jump("Button-12")
		if first.mounted {
			t.Fatal("first section is still mounted after jump")
		}
		change()
		tt.Frame()
		if first.height != estimate {
			t.Errorf("offscreen section retained old measurement %v, want estimate %v", first.height, estimate)
		}
		jump("HoldButton-03")
	}
	check(func() { tt.SetLocale("en") })
	check(func() {
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
			Typography: theme.TypographyOptions{UIFont: "monospace", BaseSize: 16},
		}))
	})
	check(func() { tt.SetLocale("zh-Hans") })
}

func TestBrowserDetailKeepsOneComponentHeading(t *testing.T) {
	for _, code := range []string{"Button-10", "ModelPicker-02", "Timer-01"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.UseScreenReader()
			for _, width := range []float32{1280, 760} {
				tt.Resize(width, 900)
				for _, locale := range []string{"en", "zh-Hans"} {
					tt.SetLocale(locale)
					tt.Frame()
					detail, _, _ := s.entryContent(catalogEntry(code))
					stages := detail.Stages
					assertSinglePageHeading(t, tt, code, locale, stages[0].Title)
					if len(stages) > 1 {
						if _, ok := tt.AccessByRole(ui.RoleHeading, stages[1].Title); !ok {
							t.Fatalf("missing distinct heading %q", stages[1].Title)
						}
					}
				}
			}
		})
	}
}
