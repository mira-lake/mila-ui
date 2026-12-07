package gallery

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDContentsShowsSelectionWithALeadingLine(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/module/badge")
	tt := ui.NewTester(s.View, 1280, 900)
	entry1, _ := LookupCatalogCode("Badge-01")
	row, ok := tt.AccessByRole(ui.RoleButton, "跳转到01 · "+sidebarLabel("zh-Hans", entry1))
	if !ok || !row.Checked {
		t.Fatal("the current document section lost its selection semantics")
	}
	b := row.Bounds
	y := int(b.Y + b.H/2)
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
			s.RestoreBrowserLocation("#components/sidebar-icons")
			var heading, viewport ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				s.View(c)
				d := s.documentState()
				heading, viewport = d.heading("usage").Bounds(c), d.Scroll.Bounds(c)
			}, width, 844)
			d := s.documentState()
			// Single-section detail pages hide the right-side TOC and narrow TOC trigger.
			if tt.HasText("本页目录") || s.Browser.InfoOpen {
				t.Fatalf("single-section detail page should hide contents TOC at width=%d", width)
			}
			if d.Active != "usage" {
				t.Fatalf("single-section detail active = %q, want usage", d.Active)
			}
			if heading.Y < viewport.Y-1 || heading.Y > viewport.Y+160 {
				t.Fatalf("heading not aligned with reading viewport: heading=%v viewport=%v", heading, viewport)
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
			tt.Scroll(viewport.X+viewport.W-8, viewport.Y+100, 0, 10000)
			tt.Frame()
			tt.Frame()
			offset := d.Scroll.Y
			s.browserNavigate(86, "~")
			tt.Frame()
			s.BrowserBack()
			tt.Frame()
			if s.sidebarExamples().Forms[1].Selected != "code" || s.sidebarExamples().Forms[1].WithIcons || s.documentState() != d || d.Scroll.Y != offset {
				t.Fatal("returning discarded the document or example state")
			}
		})
	}
}

func TestSidebarDocumentUsageIsGoSyntax(t *testing.T) {
	for index := range sidebarFormIDs {
		d := newSidebarForm(index)
		source := "package example\nfunc view(c *ui.Context) {\n" + sidebarFormCode(index, &d, "zh-Hans") + "\n}"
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
			primary, setting := false, false
			clicks := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(float32(width)).Children(func() {
					s.documentExample(c, documentExampleOptions{ID: "alignment", Label: "Alignment", Code: "value := true", Preview: func() {
						checkbox.Checkbox(c, &primary, checkbox.Options{Label: "Primary visible label"}).Label("Primary control")
					}, Settings: func() {
						ui.Column(c).Children(func() {
							checkbox.Checkbox(c, &setting, checkbox.Options{Label: "Setting visible label"}).Label("Setting control")
							documentTextButton(c, "Reset", ui.Start).Label("Reset action").OnClick(func() { primary = false; clicks++ })
						})
					}, Feedback: func() { ui.Text(c, "Feedback text") }})
				})
			}, width, 700)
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
			if !primary || !setting {
				t.Fatal("settings/preview no longer operate independently")
			}
			if err := tt.Click("Reset action"); err != nil {
				t.Fatal(err)
			}
			if primary || !setting || clicks != 1 {
				t.Fatal("reset targeted another setting or dispatched twice")
			}
		}
	}
}

func TestCheckboxActualPageUsesSharedContentAnchors(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/checkbox")
		tt := ui.NewTester(s.View, width, 844)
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
			var clipped string
			tt := ui.NewTester(func(c *ui.Context) {
				s.View(c)
				clipped = c.Services().ReadClipboard()
			}, width, 900)
			if s.Mode != "module" || s.BrowserLocation() != "#components/module/badge" {
				t.Fatalf("unexpected module state: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
			// Reveal each variant through the contents navigation. Offscreen
			// module sections have no live preview until they enter the window.
			for _, id := range badgeIDs {
				e, _ := LookupCatalogID(id)
				s.activeContentsState().Pending = id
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
			entry5, _ := catalogLocator("Badge-05")
			mustClick(t, tt, "跳转到05 · "+sidebarLabel("zh-Hans", entry5))
			tt.Frame()
			tt.Frame()
			if s.activeContentsState().Active != "badge-presence" || s.Browser.InfoOpen {
				t.Fatalf("module contents jump failed: active=%q drawer=%v", s.activeContentsState().Active, s.Browser.InfoOpen)
			}
			if width < 1200 {
				mustClick(t, tt, "本页目录")
			}
			entry1, _ := catalogLocator("Badge-01")
			mustClick(t, tt, "跳转到01 · "+sidebarLabel("zh-Hans", entry1))
			tt.Frame()
			tt.Frame()

			// Clicking 查看用法 (or the variant heading) opens the Level-3 single page for usage & code.
			if s.activeContentsState().Active != entry1.ID {
				t.Fatalf("return to first form left contents at %s", s.activeContentsState().Active)
			}
			mustClick(t, tt, "查看用法")
			tt.Frame()
			if s.Mode != "" || s.BrowserLocation() != "#components/Badge-01" {
				t.Fatalf("open-single did not navigate to Badge-01: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
			// Scroll to the bottom code section; code starts collapsed by default, copies while collapsed, and expands on demand.
			s.documentState().Scroll.Y = s.documentState().Scroll.MaxY
			tt.Frame()
			if tt.HasText("badge.BadgeBox") || !tt.HasText("展开") || !tt.HasText("复制") {
				t.Fatal("Level-3 detail page missing collapsed Go code footer or utility buttons")
			}
			mustClick(t, tt, "复制：Badge-01 · Go")
			tt.Frame()
			if len(clipped) < 80 || !tt.HasText("已复制") {
				t.Fatalf("copy code while collapsed failed: len=%d", len(clipped))
			}
			mustClick(t, tt, "展开：Badge-01 · Go")
			tt.Frame()
			if !tt.HasText("badge.BadgeBox") || !tt.HasText("收起") {
				t.Fatal("clicking 展开 did not open the code box")
			}
			mustClick(t, tt, "收起：Badge-01 · Go")
			tt.Frame()
			if tt.HasText("badge.BadgeBox") || !tt.HasText("展开") {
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
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetClipboard("previous content")
	tt.FailClipboard(errors.New("clipboard denied"))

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
	tt := ui.NewTester(s.View, 1440, 900)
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
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	for _, code := range []string{"Button-18", "Button-19", "Button-15"} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing %s", code)
		}
		targetLabel := "跳转到" + sidebarBadge(entry) + " · " + sidebarLabel("zh-Hans", entry)
		mustClick(t, tt, targetLabel)
		for range 4 {
			tt.Frame()
		}
		if got := s.activeContentsState().Active; got != entry.ID {
			t.Fatalf("TOC jump to %s settled on Active=%q, want %q", code, got, entry.ID)
		}
	}

	// 2. Clicking "View all N" (browser-module-all) after a single-code search clears s.Query and restores full module & sidebar.
	s.RestoreBrowserLocation("#components/Button-01?q=Button-01")
	tt.Frame()
	if s.Query != "Button-01" {
		t.Fatalf("expected active query Button-01, got %q", s.Query)
	}
	siblings, _ := siblingModuleEntries(catalogEntry(s.Page))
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
