package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsGalleryFormsLocalesAndSettings(t *testing.T) {
	for index, id := range tabsIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Code != fmt.Sprintf("Tabs-%02d", index+1) || entry.Index != tabsCatalogIndex(index) || entry.Legacy {
			t.Fatalf("tab registration mismatch for %s: %+v", id, entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := newGalleryTester(t, s.View, float32(width), 844)
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("original draft")
			mustClick(t, tt, tabsCopy("zh-Hans", "Plan"))
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("plan draft")
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || !tt.HasText("Plan") || tt.HasText("用法与交互") || !tt.Focused("Page notes") {
				t.Fatalf("tab example %s did not switch full locale or lost editor", entry.Code)
			}
			if s.Tabs.Forms[index].Selected.Peek() != "plan" || (*s.Tabs.Forms[index].Pages.Peek())[1].Draft.Peek() != "plan draft" {
				t.Fatalf("locale replaced tab state in %s", entry.Code)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if (*s.Tabs.Forms[index].Pages.Peek())[1].Draft.Peek() != "" {
				t.Fatalf("locale discarded undo in %s", entry.Code)
			}
			mustClick(t, tt, "Overview")
			mustClick(t, tt, "Page notes")
			if (*s.Tabs.Forms[index].Pages.Peek())[0].Draft.Peek() != "original draft" {
				t.Fatalf("tab switch lost original draft in %s", entry.Code)
			}
			if index == 0 {
				mustClick(t, tt, "Mark plan updated")
				if s.Tabs.Forms[index].Selected.Peek() != "overview" || !s.Tabs.Forms[index].Notice.Peek() {
					t.Fatal("attention switched page")
				}
				a, ok := tt.AccessByRole(ui.RoleTab, "Plan")
				if !ok || !strings.Contains(a.Description, "Plan updated") {
					t.Fatal("attention missing native metadata")
				}
				tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				tt.Advance(time.Second)
				if !tt.HasText("Plan\n" + tabsCopy("en", "PlanNotice")) {
					t.Fatal("hovering the marked page did not reveal the reason")
				}
				mustClick(t, tt, "Reveal plan")
				if s.Tabs.Forms[index].Selected.Peek() != "plan" || s.Tabs.Forms[index].Notice.Peek() {
					t.Fatal("host reveal did not select plan")
				}
				// Verify consolidated Tabs-01 toggles (icons, custom accent, 20-tab overflow).
				mustClick(t, tt, tabsCopy("en", "ShowIcons"))
				if !s.Tabs.Forms[index].ShowIcons.Peek() {
					t.Fatal("ShowIcons toggle failed on Tabs-01")
				}
				mustClick(t, tt, tabsCopy("en", "CustomAccent"))
				if !s.Tabs.Forms[index].CustomAccent.Peek() {
					t.Fatal("CustomAccent toggle failed on Tabs-01")
				}
				mustClick(t, tt, tabsCopy("en", "OverflowTabs"))
				if !s.Tabs.Forms[index].OverflowTabs.Peek() || len(*s.Tabs.Forms[index].Pages.Peek()) != 20 {
					t.Fatalf("OverflowTabs toggle failed on Tabs-01: pages=%d", len(*s.Tabs.Forms[index].Pages.Peek()))
				}
				mustClick(t, tt, tabsCopy("en", "OverflowTabs"))
				if s.Tabs.Forms[index].OverflowTabs.Peek() || len(*s.Tabs.Forms[index].Pages.Peek()) != 3 {
					t.Fatalf("disabling OverflowTabs did not restore 3 pages: pages=%d", len(*s.Tabs.Forms[index].Pages.Peek()))
				}
			}
			mustClick(t, tt, "Disable tabs")
			if !s.Tabs.Forms[index].Disabled.Peek() || s.Tabs.Previews[index].Disabled.Peek() || s.Tabs.Forms[(index+1)%len(tabsIDs)].Disabled.Peek() {
				t.Fatal("settings crossed example owner")
			}
			selected := s.Tabs.Forms[index].Selected.Peek()
			// Overflow arrows reserve space at narrow widths; choose a visible
			// nonselected neighbor rather than a possibly offscreen last tab.
			disabledTarget := "Plan"
			if selected == "plan" {
				disabledTarget = "Overview"
			}
			mustClick(t, tt, disabledTarget)
			if s.Tabs.Forms[index].Selected.Peek() != selected {
				t.Fatal("disabled gallery switched tabs")
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestTabsGalleryDraggableReorderResetAndRoutes(t *testing.T) {
	for _, route := range []string{"#components/Tabs-03", "#components/tabs-draggable", "#components/452"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := newGalleryTester(t, s.View, 1440, 844)
		if !tt.HasText("可拖拽排序标签页") || !tt.HasText("概览 → 计划 → 备注 → 文件 → 历史") {
			s.Close()
			t.Fatalf("route %s did not open Tabs-03 cleanly: texts=%v", route, tt.Texts())
		}
		tt.Close()
		s.Close()
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-03")
	tt := newGalleryTester(t, s.View, 1440, 844)
	mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
	tt.Type("overview memo")

	// Drag "概览" right past "计划" and "备注".
	ov, ok := tt.AccessByRole(ui.RoleTab, "概览")
	if !ok {
		t.Fatal("missing 概览 tab")
	}
	notes, ok := tt.AccessByRole(ui.RoleTab, "备注")
	if !ok {
		t.Fatal("missing 备注 tab")
	}
	startX, startY := ov.Bounds.X+ov.Bounds.W/2, ov.Bounds.Y+ov.Bounds.H/2
	dropX := notes.Bounds.X + notes.Bounds.W - ov.Bounds.W/2 + 6
	tt.Press(ui.Point{X: startX, Y: startY}, 0)
	tt.MoveTo(ui.Point{X: dropX, Y: startY})
	tt.Release(ui.Point{X: dropX, Y: startY})
	tt.Advance(400 * time.Millisecond)
	d := &s.Tabs.Forms[2]
	if (*d.Pages.Peek())[2].ID != "overview" || d.Selected.Peek() != "overview" || (*d.Pages.Peek())[2].Draft.Peek() != "overview memo" {
		t.Fatalf("gallery drag reorder did not move overview cleanly: selected=%q page2=%+v", d.Selected.Peek(), (*d.Pages.Peek())[2])
	}
	if !tt.HasText("计划 → 备注 → 概览 → 文件 → 历史") {
		t.Fatal("gallery live order readout did not reflect drag reorder")
	}

	// Reset tab order restores default order while keeping drafts.
	mustClick(t, tt, "重置标签顺序")
	if (*d.Pages.Peek())[0].ID != "overview" || (*d.Pages.Peek())[0].Draft.Peek() != "overview memo" || !tt.HasText("概览 → 计划 → 备注 → 文件 → 历史") {
		t.Fatalf("reset order failed or discarded draft: page0=%+v", (*d.Pages.Peek())[0])
	}
}

func TestTabsGalleryCloseAddAndSourceCache(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-02")
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "关闭计划")
	d := &s.Tabs.Forms[1]
	if len(*d.Pages.Peek()) != 2 || d.Selected.Peek() != "overview" || len(*s.Tabs.Previews[1].Pages.Peek()) != 3 {
		t.Fatal("close changed wrong page or preview owner")
	}
	mustClick(t, tt, "新增标签页")
	if len(*d.Pages.Peek()) != 3 || d.Selected.Peek() != "extra-1" {
		t.Fatal("add did not select fresh ID")
	}
	tt.SetLocale("en")
	if !tt.HasText("Tab 1") {
		t.Fatal("dynamic host-owned demo label did not translate")
	}
	for index := range tabsIDs {
		d := newTabsDemo(index)
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			for _, change := range []func(){
				func() { d.Disabled.Set(!d.Disabled.Peek()) },
				func() { d.DisableLast.Set(!d.DisableLast.Peek()) },
				func() { d.Notice.Set(!d.Notice.Peek()) },
				func() { d.ReduceMotion.Set(!d.ReduceMotion.Peek()) },
				func() { d.CompareLine.Set(!d.CompareLine.Peek()) },
				func() { d.CustomAccent.Set(!d.CustomAccent.Peek()) },
				func() { d.ShowIcons.Set(!d.ShowIcons.Peek()) },
				func() { d.OverflowTabs.Set(!d.OverflowTabs.Peek()) },
				func() { d.CompressOverflow.Set(!d.CompressOverflow.Peek()) },
			} {
				change()
				code := tabsCode(index, &d, language)
				if !strings.Contains(code, "Disabled: "+strconv.FormatBool(d.Disabled.Peek())) || strings.Contains(code, "Disabled: i == len(pages)-1") != d.DisableLast.Peek() {
					t.Fatal("source does not match settings")
				}
				if index == 1 && (!strings.Contains(code, "options.OnClose = model.RequestClose") || !strings.Contains(code, "options.OnAdd = model.AddPage")) {
					t.Fatal("source omitted dynamic host wiring")
				}
				if index == 2 && (!strings.Contains(code, "options.Variant = tabs.Deck") || !strings.Contains(code, "options.OnReorder = model.MovePage") || !strings.Contains(code, "options.ReduceMotion = "+strconv.FormatBool(d.ReduceMotion.Peek()))) {
					t.Fatal("draggable source omitted deck/reorder/reduce-motion wiring")
				}
				if index == 3 {
					wantVariant := "options.Variant = tabs.Plucked"
					if d.CompareLine.Peek() {
						wantVariant = "options.Variant = tabs.Line"
					}
					if !strings.Contains(code, wantVariant) || !strings.Contains(code, "options.ReduceMotion = "+strconv.FormatBool(d.ReduceMotion.Peek())) {
						t.Fatal("plucked source omitted variant or reduce-motion wiring")
					}
					if strings.Contains(code, "options.AccentFunc =") != d.CustomAccent.Peek() {
						t.Fatal("plucked source accent did not match setting")
					}
				}
				if index == 0 && strings.Contains(code, "items[i].Attention =") != d.Notice.Peek() {
					t.Fatal("source has stale notice")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if allocs := testing.AllocsPerRun(100, func() { tabsCode(index, &d, language) }); allocs != 0 {
					t.Fatal("unchanged source rebuilt")
				}
			}
		}
	}
}

func TestTabsMessagesHaveBothLanguages(t *testing.T) {
	for _, key := range []string{
		"navTabs", "tabsOverview", "tabsPlan", "tabsNotes", "tabsFiles", "tabsActivity",
		"tabsSettings", "tabsHistory", "tabsSearch", "tabsResources", "tabsModels", "tabsMembers",
		"tabsPermissions", "tabsIntegrations", "tabsReports", "tabsNotifications", "tabsAudit",
		"tabsVersions", "tabsBranches", "tabsChanges", "tabsConsole", "tabsNewPage", "tabsNavigation",
		"tabsBody", "tabsPreviewBody", "tabsDraft", "tabsDraftHint", "tabsPlanNotice", "tabsEmpty",
		"tabsUsage", "tabsDisabled", "tabsDisableLast", "tabsMarkPlan", "tabsOpenPlan",
		"tabsClearNotice", "tabsCompareLine", "tabsCompressOverflow", "tabsCustomAccent", "tabsOrderSummary", "tabsOverflowTabs", "tabsPluckedHint",
		"tabsPluckedIntegrations", "tabsPluckedReleaseNotes", "tabsReorderHint", "tabsReduceMotion",
		"tabsResetOrder", "tabsShowIcons", "tabsContractTitle", "tabsContract",
	} {
		for _, lang := range []string{"zh-Hans", "en"} {
			if _, actual, ok := galleryCatalog.Message(lang, key); !ok || actual != lang {
				t.Fatalf("%s missing %s", lang, key)
			}
		}
	}
	for _, id := range tabsIDs {
		for _, field := range []string{"name", "purpose"} {
			key := "catalog_" + strings.ReplaceAll(id, "-", "_") + "_" + field
			for _, lang := range []string{"zh-Hans", "en"} {
				if _, actual, ok := galleryCatalog.Message(lang, key); !ok || actual != lang {
					t.Fatalf("%s missing %s", lang, key)
				}
			}
		}
	}
}

func TestTabsGalleryResetOrderPreservesOpenPages(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-03")
	tt := newGalleryTester(t, s.View, 1440, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Close Plan")
	mustClick(t, tt, "Add tab")
	mustClick(t, tt, "Page notes")
	tt.Type("new page draft")
	mustClick(t, tt, "Tab 1")
	tt.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	d := &s.Tabs.Forms[2]
	if (*d.Pages.Peek())[len(*d.Pages.Peek())-2].ID != "extra-1" {
		t.Fatal("keyboard reorder did not move the added page")
	}
	mustClick(t, tt, "Reset tab order")
	var ids []string
	for _, p := range *d.Pages.Peek() {
		ids = append(ids, p.ID)
	}
	if got := strings.Join(ids, ","); got != "overview,notes,files,history,extra-1" {
		t.Fatalf("reset order changed open pages: %s", got)
	}
	if d.Selected.Peek() != "extra-1" || (*d.Pages.Peek())[4].Draft.Peek() != "new page draft" {
		t.Fatalf("reset lost the selected draft: selected=%q, page=%+v", d.Selected.Peek(), (*d.Pages.Peek())[4])
	}
	mustClick(t, tt, "Page notes")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if (*d.Pages.Peek())[4].Draft.Peek() != "" {
		t.Fatal("reset order discarded native undo")
	}
}

func TestTabsGalleryRouteChangeClearsPreviousTabFocus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-01")
	tt := newGalleryTester(t, s.View, 1440, 844)
	tt.SetLocale("en")
	plan, ok := tt.AccessByRole(ui.RoleTab, "Plan")
	if !ok {
		t.Fatal("no Plan tab")
	}
	tt.MoveTo(ui.Point{X: plan.Bounds.X + plan.Bounds.W/2, Y: plan.Bounds.Y + plan.Bounds.H/2})
	tt.Advance(time.Second)
	mustClick(t, tt, "Plan")
	mustClick(t, tt, "Page notes")
	tt.Type("plan draft")
	mustClick(t, tt, "Plan")
	if !tt.Focused("Plan") {
		t.Fatal("plan was not focused on the original form")
	}
	s.RestoreBrowserLocation("#components/Tabs-02")
	tt.Frame()
	if tt.Focused("Plan") {
		t.Fatal("focused tab leaked into another form")
	}
	tt.Key(0, ui.KeyDelete)
	if len(*s.Tabs.Forms[1].Pages.Peek()) != 3 || s.Tabs.Forms[1].Selected.Peek() != "overview" {
		t.Fatal("keyboard input acted on the previous form's focused identity")
	}
	s.RestoreBrowserLocation("#components/Tabs-01")
	tt.Frame()
	if s.Tabs.Forms[0].Selected.Peek() != "plan" || (*s.Tabs.Forms[0].Pages.Peek())[1].Draft.Peek() != "plan draft" {
		t.Fatal("route change discarded the original form's host state")
	}
}

func TestTabsGalleryEditorFocusDoesNotFollowHistory(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-02")
	tt := newGalleryTester(t, s.View, 1440, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Page notes")
	tt.Type("first")
	if !tt.Focused("Page notes") {
		t.Fatal("source editor was not focused")
	}
	s.RestoreBrowserHistory("#components/Tabs-03")
	tt.Frame()
	tt.Type("next")
	if tt.Focused("Page notes") || (*s.Tabs.Forms[2].Pages.Peek())[0].Draft.Peek() != "" {
		t.Fatal("input followed the editor's position to an unrelated form")
	}
	if (*s.Tabs.Forms[1].Pages.Peek())[0].Draft.Peek() != "first" {
		t.Fatal("leaving the form lost its draft")
	}
}

func TestTabsGalleryPluckedRoutesAndCompareToggle(t *testing.T) {
	for _, route := range []string{"#components/Tabs-04", "#components/tabs-plucked", "#components/817"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := newGalleryTester(t, s.View, 1440, 844)
		if !tt.HasText("拨弦下划线标签页") || !tt.HasText("架构设计与发布说明") {
			s.Close()
			t.Fatalf("route %s did not open Tabs-04 cleanly", route)
		}
		tt.Close()
		s.Close()
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-04")
	tt := newGalleryTester(t, s.View, 1440, 844)
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.Variant = tabs.Plucked") {
		t.Fatal("Tabs-04 default code did not use TabsPlucked")
	}
	planPlucked, ok := tt.AccessByRole(ui.RoleTab, "计划")
	if !ok {
		t.Fatal("missing 计划 tab on Tabs-04")
	}
	if planPlucked.Bounds.H != 36 {
		t.Fatalf("TabsPlucked tab height = %v, want 36", planPlucked.Bounds.H)
	}
	mustClick(t, tt, tabsCopy("zh-Hans", "CompareLine"))
	if !s.Tabs.Forms[3].CompareLine.Peek() {
		t.Fatal("compare TabsLine checkbox did not toggle")
	}
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.Variant = tabs.Line") {
		t.Fatal("CompareLine toggle did not switch generated code to TabsLine")
	}
	planLine, ok := tt.AccessByRole(ui.RoleTab, "计划")
	if !ok || planLine.Bounds.H != 38 {
		t.Fatalf("CompareLine did not switch live tabs to TabsLine height 38: %+v", planLine.Bounds)
	}
	mustClick(t, tt, tabsCopy("zh-Hans", "CustomAccent"))
	if !s.Tabs.Forms[3].CustomAccent.Peek() {
		t.Fatal("custom accent checkbox did not toggle")
	}
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.AccentFunc = func() style.Color { return tokens.Get().Brand.Primary }") {
		t.Fatal("CustomAccent toggle did not enable accent in generated code")
	}
	// Switch back to TabsPlucked and verify live CustomAccent + ReduceMotion pixels and idle stop.
	mustClick(t, tt, tabsCopy("zh-Hans", "CompareLine"))
	mustClick(t, tt, tabsCopy("zh-Hans", "ReduceMotion"))
	if !s.Tabs.Forms[3].ReduceMotion.Peek() {
		t.Fatal("ReduceMotion checkbox did not toggle on Tabs-04")
	}
	ov, ok := tt.AccessByRole(ui.RoleTab, "概览")
	if !ok {
		t.Fatal("missing 概览 tab on Tabs-04")
	}
	tt.Advance(20 * time.Millisecond)
	img := tt.Image()
	brand := theme.TokensFor(theme.Theme(s.Dark)).Brand.Primary
	restY := int(ov.Bounds.Y + ov.Bounds.H)
	foundBrand := false
	for py := restY - 2; py <= restY+2; py++ {
		c := img.RGBAAt(int(ov.Bounds.X+ov.Bounds.W/2), py)
		if c.R == brand.R && c.G == brand.G && c.B == brand.B {
			foundBrand = true
			break
		}
	}
	if !foundBrand {
		t.Fatalf("CustomAccent did not paint brand accent color on live Tabs-04 selected string: dark=%v brand=%v bounds=%+v sample=%v",
			s.Dark, brand, ov.Bounds, img.RGBAAt(int(ov.Bounds.X+ov.Bounds.W/2), restY))
	}
	// Let the control checkboxes settle before checking that hovering a tab schedules zero frames.
	tt.Advance(time.Second)
	planTab, _ := tt.AccessByRole(ui.RoleTab, "计划")
	tt.MoveTo(ui.Point{X: planTab.Bounds.X + planTab.Bounds.W/2, Y: planTab.Bounds.Y + planTab.Bounds.H*0.4})
	_ = tt.Image()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("ReduceMotion on Tabs-04 still scheduled animation frames on hover")
	}
}

func TestTabsEditorSurvivesUpdatesAndReorder(t *testing.T) {
	d := newTabsDemo(2)
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() { renderTabs(2, &d, false) })
	}, 760, 480)
	mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
	tt.Type("draft")
	page := (*d.Pages.Peek())[0]
	d.reorder(page.ID, 2)
	d.DisableLast.Set(true)
	tt.Frame()
	tt.SetLocale("en")
	if !tt.Focused("Page notes") || !tt.HasText("Overview") || d.Selected.Peek() != page.ID || page.Draft.Peek() != "draft" {
		t.Fatalf("reordering or relabeling replaced the editor: focused=%t selected=%q draft=%q", tt.Focused("Page notes"), d.Selected.Peek(), page.Draft.Peek())
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if page.Draft.Peek() != "" {
		t.Fatal("editor undo history lost on item update")
	}
}

func TestTabsEditorSearchRestoresClosedPage(t *testing.T) {
	d := newTabsDemo(0)
	d.CompressOverflow.Set(true)
	d.syncBasicOverflow()
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() { renderTabs(0, &d, false) })
	}, 920, 580)
	tt.SetLocale("en")
	mustClick(t, tt, "Overview")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if !tt.Focused("Search tabs") {
		t.Fatal("tab shortcut lost search focus")
	}
	tt.Type("workspace/plan")
	mustClick(t, tt, "Close Plan")
	if len(*d.Pages.Peek()) != 19 || len(*d.Closed.Peek()) != 1 || (*d.Closed.Peek())[0].ID != "plan" || d.Selected.Peek() != "overview" {
		t.Fatal("closing the search match changed the wrong page")
	}
	if !tt.HasText("Recently closed") {
		t.Fatal("closed entry missing from filtered results")
	}
	mustClick(t, tt, "Plan")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleDialog, "Search tabs"); open || len(*d.Pages.Peek()) != 20 || len(*d.Closed.Peek()) != 0 || d.Selected.Peek() != "plan" {
		t.Fatalf("search restore failed: selected=%q recent=%d open=%v", d.Selected.Peek(), len(*d.Closed.Peek()), open)
	}
}

func TestTabsGalleryCompressionPreservesEditor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	d := &s.Tabs.Forms[0]
	page := (*d.Pages.Peek())[0]
	for _, compressed := range []bool{true, false} {
		mustClick(t, tt, "Page notes")
		tt.Type("draft")
		mustClick(t, tt, tabsCopy("en", "CompressOverflow"))
		if d.CompressOverflow.Peek() != compressed || d.Selected.Peek() != page.ID || page.Draft.Peek() != "draft" {
			t.Fatalf("compression change lost the page: compressed=%t selected=%q draft=%q", compressed, d.Selected.Peek(), page.Draft.Peek())
		}
		for _, label := range []string{"Add tab", "Search tabs"} {
			item, ok := tt.AccessByRole(ui.RoleButton, label)
			if ok != compressed || ok && (item.Offscreen || item.Disabled) {
				t.Fatalf("compressed=%t: %q available=%t offscreen=%t disabled=%t", compressed, label, ok, item.Offscreen, item.Disabled)
			}
		}
		mustClick(t, tt, "Page notes")
		tt.Key(ui.Ctrl, ui.KeyZ)
		if page.Draft.Peek() != "" {
			t.Fatalf("editor lost undo when compression changed to %t", compressed)
		}
	}
	mustClick(t, tt, "Overview")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	if _, open := tt.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("uncompressed strip retained its search shortcut")
	}
	tt.Key(0, ui.KeyDelete)
	if d.Selected.Peek() != page.ID || len(*d.Pages.Peek()) != 20 {
		t.Fatal("uncompressed tab was closable")
	}
	mustClick(t, tt, tabsCopy("en", "CompressOverflow"))
	mustClick(t, tt, "Overview")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	if !tt.Focused("Search tabs") {
		t.Fatal("search shortcut did not return with the compressed strip")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Disable tabs")
	add, ok := tt.AccessByRole(ui.RoleButton, "Add tab")
	if !ok || !add.Disabled {
		t.Fatal("add control did not follow the disabled strip")
	}
	tt.ClickAt(add.Bounds.Center())
	if len(*d.Pages.Peek()) != 20 {
		t.Fatal("disabled add button created a new page")
	}
	mustClick(t, tt, "Disable tabs")
	mustClick(t, tt, "Add tab")
	if len(*d.Pages.Peek()) != 21 || d.Selected.Peek() != (*d.Pages.Peek())[20].ID {
		t.Fatal("re-enabled add button did not select a new page")
	}
}

func TestTabsCompressedAddFollowsPagesAndRecoversFocus(t *testing.T) {
	d := newTabsDemo(0)
	d.CompressOverflow.Set(true)
	d.Pages.Set(new((*d.Pages.Peek())[:2]))
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() { renderTabs(0, &d, false) })
	}, 760, 480)
	tt.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tab, tabOK := tt.AccessByRole(ui.RoleTab, "Plan")
		add, addOK := tt.AccessByRole(ui.RoleButton, "Add tab")
		gap := add.Bounds.X - tab.Bounds.X - tab.Bounds.W
		if dir == ui.RightToLeft {
			gap = tab.Bounds.X - add.Bounds.X - add.Bounds.W
		}
		if !tabOK || !addOK || gap < 0 || gap > 20 {
			t.Errorf("add button did not follow the last tab: tab=%+v add=%+v", tab.Bounds, add.Bounds)
		}
	}
	mustClick(t, tt, "Plan")
	tt.Key(0, ui.KeyDelete)
	if !tt.Focused("Overview") {
		t.Fatal("focus did not return to the remaining tab")
	}
	tt.Key(0, ui.KeyDelete)
	if len(*d.Pages.Peek()) != 0 || !tt.Focused("Add tab") {
		t.Fatal("closing the final tab did not focus the add control")
	}
	tt.Key(0, ui.KeyEnter)
	if len(*d.Pages.Peek()) != 1 || d.Selected.Peek() != "extra-1" {
		t.Fatal("keyboard add after closing all tabs failed")
	}
}

func TestTabsCompressedAddCancelsOnDisable(t *testing.T) {
	d := newTabsDemo(0)
	d.CompressOverflow.Set(true)
	d.syncBasicOverflow()
	parentDisabled := ui.NewSignal(false)
	disableOnRelease := false
	tt := newGalleryTester(t, func() {
		ui.Column().Disabled(parentDisabled).ObserveInput(func(ev ui.InputEvent) {
			if disableOnRelease && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
				parentDisabled.Set(true)
			}
		}).Children(func() { renderTabs(0, &d, false) })
	}, 760, 480)
	tt.SetLocale("en")
	add, ok := tt.AccessByRole(ui.RoleButton, "Add tab")
	if !ok || add.Offscreen || add.Disabled {
		t.Fatal("missing add control")
	}
	p := add.Bounds.Center()
	tt.Press(p, 0)
	disableOnRelease = true
	tt.Release(p)
	if !parentDisabled.Peek() || len(*d.Pages.Peek()) != 20 {
		t.Fatal("add ignored ancestor disable at release")
	}
	disableOnRelease = false
	parentDisabled.Set(false)
	tt.Frame()
	tt.Press(p, 0)
	d.Disabled.Set(true)
	tt.Frame()
	d.Disabled.Set(false)
	tt.Frame()
	tt.Release(p)
	if len(*d.Pages.Peek()) != 20 {
		t.Fatal("re-enabling the strip resumed a canceled press")
	}
	search, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok || search.Offscreen {
		t.Fatal("missing search control")
	}
	for _, button := range []int{1, 2} {
		tt.PressButton(search.Bounds.Center(), 0, 1)
		tt.PressButton(p, button, 1)
		tt.ReleaseButton(p, 0)
		tt.ReleaseButton(p, button)
		if len(*d.Pages.Peek()) != 20 {
			t.Fatalf("add accepted a primary release after button %d took capture", button)
		}
	}
	mustClick(t, tt, "Add tab")
	if len(*d.Pages.Peek()) != 21 {
		t.Fatal("a fresh add press failed")
	}
}

func TestTabsCopiedContentTracksPages(t *testing.T) {
	d := newTabsDemo(0)
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedTabsPageUpdates(t *testing.T) {
	type page struct {
		ID, Label, Description string
		Draft *ui.Signal[string]
	}
	draft := ui.NewSignal("")
	model := struct {
		Pages *ui.Signal[[]page]
		SelectedID *ui.Signal[string]
	}{
		Pages: ui.NewSignalFunc([]page{{"first", "Before", "Original body", draft}}, nil),
		SelectedID: ui.NewSignal("first"),
	}
	shown := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(shown.Get, func() {
` + tabsCode(0, &d, "en") + `
		})
	}, 480, 320)
	defer tt.Close()
	if err := tt.Click("Page notes"); err != nil { t.Fatal(err) }
	tt.Type("editing")
	model.Pages.Set([]page{{"first", "After", "Updated body", draft}})
	tt.Frame()
	if !tt.HasText("After") || tt.HasText("Before") || !tt.HasText("Updated body") || tt.HasText("Original body") {
		t.Error("page snapshot did not update both the tab and its body")
	}
	if !tt.Focused("Page notes") || draft.Peek() != "editing" { t.Fatal("live editor replaced") }
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "" { t.Fatal("description update reset editor history") }

	replacement := ui.NewSignal("replacement")
	model.Pages.Set([]page{{"first", "After", "Replacement body", replacement}})
	tt.Frame()
	if !tt.HasText("Replacement body") || tt.HasText("Updated body") { t.Fatal("draft replacement kept stale content") }
	draft.Set("stale")
	tt.Frame()
	if editor, ok := tt.AccessNamed("Page notes"); !ok || editor.Value != "replacement" {
		t.Fatalf("replacement editor shows %q", editor.Value)
	}
	if err := tt.Click("Page notes"); err != nil { t.Fatal(err) }
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new draft")
	if replacement.Peek() != "new draft" || draft.Peek() != "stale" { t.Fatal("input still bound to the previous draft") }

	shown.Set(false)
	tt.Frame()
	replacement.Set("updated while hidden")
	model.Pages.Set([]page{{"first", "Restored", "Restored body", replacement}})
	shown.Set(true)
	tt.Frame()
	editor, ok := tt.AccessNamed("Page notes")
	if !tt.HasExactText("Restored") || !tt.HasText("Restored body") || tt.HasText("Replacement body") || !ok || editor.Value != "updated while hidden" {
		t.Fatal("remount did not show the current page")
	}
}
`
	testCopiedUsage(t, source, "TestCopiedTabsPageUpdates")
}
