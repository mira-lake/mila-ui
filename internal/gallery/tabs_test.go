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
			tt := ui.NewTester(s.View, width, 844)
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("original draft")
			mustClick(t, tt, tabsCopy("zh-Hans", "Plan"))
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("plan draft")
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || !tt.HasText("Plan") || tt.HasText("用法与交互") || !tt.Focused("Page notes") {
				t.Fatalf("tab example %s did not switch full locale or lost editor", entry.Code)
			}
			if s.Tabs.Forms[index].Selected != "plan" || s.Tabs.Forms[index].Pages[1].Draft != "plan draft" {
				t.Fatalf("locale replaced tab state in %s", entry.Code)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if s.Tabs.Forms[index].Pages[1].Draft != "" {
				t.Fatalf("locale discarded undo in %s", entry.Code)
			}
			mustClick(t, tt, "Overview")
			mustClick(t, tt, "Page notes")
			if s.Tabs.Forms[index].Pages[0].Draft != "original draft" {
				t.Fatalf("tab switch lost original draft in %s", entry.Code)
			}
			if index == 0 {
				mustClick(t, tt, "Mark plan updated")
				if s.Tabs.Forms[index].Selected != "overview" || !s.Tabs.Forms[index].Notice {
					t.Fatal("attention switched page")
				}
				a, ok := tt.AccessByRole(ui.RoleTab, "Plan")
				if !ok || !strings.Contains(a.Description, "Plan updated") {
					t.Fatal("attention missing native metadata")
				}
				tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
				tt.Advance(time.Second)
				if !tt.HasText("Plan\n" + tabsCopy("en", "PlanNotice")) {
					t.Fatal("hovering the marked page did not reveal the reason")
				}
				mustClick(t, tt, "Reveal plan")
				if s.Tabs.Forms[index].Selected != "plan" || s.Tabs.Forms[index].Notice {
					t.Fatal("host reveal did not select plan")
				}
				// Verify consolidated Tabs-01 toggles (icons, custom accent, 20-tab overflow).
				mustClick(t, tt, tabsCopy("en", "ShowIcons"))
				if !s.Tabs.Forms[index].ShowIcons {
					t.Fatal("ShowIcons toggle failed on Tabs-01")
				}
				mustClick(t, tt, tabsCopy("en", "CustomAccent"))
				if !s.Tabs.Forms[index].CustomAccent {
					t.Fatal("CustomAccent toggle failed on Tabs-01")
				}
				mustClick(t, tt, tabsCopy("en", "OverflowTabs"))
				if !s.Tabs.Forms[index].OverflowTabs || len(s.Tabs.Forms[index].Pages) != 20 {
					t.Fatalf("OverflowTabs toggle failed on Tabs-01: pages=%d", len(s.Tabs.Forms[index].Pages))
				}
				mustClick(t, tt, tabsCopy("en", "OverflowTabs"))
				if s.Tabs.Forms[index].OverflowTabs || len(s.Tabs.Forms[index].Pages) != 3 {
					t.Fatalf("disabling OverflowTabs did not restore 3 pages: pages=%d", len(s.Tabs.Forms[index].Pages))
				}
			}
			mustClick(t, tt, "Disable tabs")
			if !s.Tabs.Forms[index].Disabled || s.Tabs.Previews[index].Disabled || s.Tabs.Forms[(index+1)%len(tabsIDs)].Disabled {
				t.Fatal("settings crossed example owner")
			}
			selected := s.Tabs.Forms[index].Selected
			// Overflow arrows reserve space at narrow widths; choose a visible
			// nonselected neighbor rather than a possibly offscreen last tab.
			disabledTarget := "Plan"
			if selected == "plan" {
				disabledTarget = "Overview"
			}
			mustClick(t, tt, disabledTarget)
			if s.Tabs.Forms[index].Selected != selected {
				t.Fatal("disabled gallery switched tabs")
			}
			s.Close()
		}
	}
}

func TestTabsGalleryDraggableReorderResetAndRoutes(t *testing.T) {
	for _, route := range []string{"#components/Tabs-03", "#components/tabs-draggable", "#components/452"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := ui.NewTester(s.View, 1440, 844)
		if !tt.HasText("可拖拽排序标签页") || !tt.HasText("概览 → 计划 → 备注 → 文件 → 历史") {
			s.Close()
			t.Fatalf("route %s did not open Tabs-03 cleanly: texts=%v", route, tt.Texts())
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-03")
	tt := ui.NewTester(s.View, 1440, 844)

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
	tt.Press(startX, startY)
	tt.Move(dropX, startY)
	tt.Release(dropX, startY)
	tt.Advance(400 * time.Millisecond)

	d := &s.Tabs.Forms[2]
	if d.Pages[2].ID != "overview" || d.Selected != "overview" || d.Pages[2].Draft != "overview memo" {
		t.Fatalf("gallery drag reorder did not move overview cleanly: selected=%q page2=%+v", d.Selected, d.Pages[2])
	}
	if !tt.HasText("计划 → 备注 → 概览 → 文件 → 历史") {
		t.Fatal("gallery live order readout did not reflect drag reorder")
	}

	// Reset tab order restores default order while keeping drafts.
	mustClick(t, tt, "重置标签顺序")
	if d.Pages[0].ID != "overview" || d.Pages[0].Draft != "overview memo" || !tt.HasText("概览 → 计划 → 备注 → 文件 → 历史") {
		t.Fatalf("reset order failed or discarded draft: page0=%+v", d.Pages[0])
	}
}

func TestTabsGalleryCloseAddAndSourceCache(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-02")
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "关闭计划")
	d := &s.Tabs.Forms[1]
	if len(d.Pages) != 2 || d.Selected != "overview" || len(s.Tabs.Previews[1].Pages) != 3 {
		t.Fatal("close changed wrong page or preview owner")
	}
	mustClick(t, tt, "新增标签页")
	if len(d.Pages) != 3 || d.Selected != "extra-1" {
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
				func() { d.Disabled = !d.Disabled },
				func() { d.DisableLast = !d.DisableLast },
				func() { d.Notice = !d.Notice },
				func() { d.ReduceMotion = !d.ReduceMotion },
				func() { d.CompareLine = !d.CompareLine },
				func() { d.CustomAccent = !d.CustomAccent },
				func() { d.ShowIcons = !d.ShowIcons },
				func() { d.OverflowTabs = !d.OverflowTabs },
				func() { d.CompressOverflow = !d.CompressOverflow },
			} {
				change()
				code := tabsCode(index, &d, language)
				if !strings.Contains(code, "Disabled: "+strconv.FormatBool(d.Disabled)) || strings.Contains(code, "Disabled: i == len(model.Pages)-1") != d.DisableLast {
					t.Fatal("source does not match settings")
				}
				if index == 1 && (!strings.Contains(code, "options.OnClose = model.RequestClose") || !strings.Contains(code, "options.OnAdd = model.AddPage")) {
					t.Fatal("source omitted dynamic host wiring")
				}
				if index == 2 && (!strings.Contains(code, "options.Variant = tabs.TabsDeck") || !strings.Contains(code, "options.OnReorder = model.MovePage") || !strings.Contains(code, "options.ReduceMotion = "+strconv.FormatBool(d.ReduceMotion))) {
					t.Fatal("draggable source omitted deck/reorder/reduce-motion wiring")
				}
				if index == 3 {
					wantVariant := "options.Variant = tabs.TabsPlucked"
					if d.CompareLine {
						wantVariant = "options.Variant = tabs.TabsLine"
					}
					if !strings.Contains(code, wantVariant) || !strings.Contains(code, "options.ReduceMotion = "+strconv.FormatBool(d.ReduceMotion)) {
						t.Fatal("plucked source omitted variant or reduce-motion wiring")
					}
					if strings.Contains(code, "options.Accent =") != d.CustomAccent {
						t.Fatal("plucked source accent did not match setting")
					}
				}
				if index == 0 && strings.Contains(code, "items[i].Attention =") != d.Notice {
					t.Fatal("source has stale notice")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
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
	tt := ui.NewTester(s.View, 1440, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Close Plan")
	mustClick(t, tt, "Add tab")
	mustClick(t, tt, "Page notes")
	tt.Type("new page draft")
	mustClick(t, tt, "Tab 1")
	tt.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	d := &s.Tabs.Forms[2]
	if d.Pages[len(d.Pages)-2].ID != "extra-1" {
		t.Fatal("keyboard reorder did not move the added page")
	}
	mustClick(t, tt, "Reset tab order")
	var ids []string
	for _, p := range d.Pages {
		ids = append(ids, p.ID)
	}
	if got := strings.Join(ids, ","); got != "overview,notes,files,history,extra-1" {
		t.Fatalf("reset order changed open pages: %s", got)
	}
	if d.Selected != "extra-1" || d.Pages[4].Draft != "new page draft" {
		t.Fatalf("reset lost the selected draft: selected=%q, page=%+v", d.Selected, d.Pages[4])
	}
	mustClick(t, tt, "Page notes")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Pages[4].Draft != "" {
		t.Fatal("reset order discarded native undo")
	}
}

func TestTabsGalleryRouteChangeClearsPreviousTabFocus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-01")
	tt := ui.NewTester(s.View, 1440, 844)
	tt.SetLocale("en")
	plan, ok := tt.AccessByRole(ui.RoleTab, "Plan")
	if !ok {
		t.Fatal("no Plan tab")
	}
	tt.Move(plan.Bounds.X+plan.Bounds.W/2, plan.Bounds.Y+plan.Bounds.H/2)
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
	if len(s.Tabs.Forms[1].Pages) != 3 || s.Tabs.Forms[1].Selected != "overview" {
		t.Fatal("keyboard input acted on the previous form's focused identity")
	}
	s.RestoreBrowserLocation("#components/Tabs-01")
	tt.Frame()
	if s.Tabs.Forms[0].Selected != "plan" || s.Tabs.Forms[0].Pages[1].Draft != "plan draft" {
		t.Fatal("route change discarded the original form's host state")
	}
}

func TestTabsGalleryPluckedRoutesAndCompareToggle(t *testing.T) {
	for _, route := range []string{"#components/Tabs-04", "#components/tabs-plucked", "#components/817"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := ui.NewTester(s.View, 1440, 844)
		if !tt.HasText("拨弦下划线标签页") || !tt.HasText("架构设计与发布说明") {
			s.Close()
			t.Fatalf("route %s did not open Tabs-04 cleanly", route)
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-04")
	tt := ui.NewTester(s.View, 1440, 844)
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.Variant = tabs.TabsPlucked") {
		t.Fatal("Tabs-04 default code did not use TabsPlucked")
	}
	planPlucked, ok := tt.AccessByRole(ui.RoleTab, "计划")
	if !ok {
		t.Fatal("missing 计划 tab on Tabs-04")
	}
	if planPlucked.Bounds.H != 42 {
		t.Fatalf("TabsPlucked tab height = %v, want 42", planPlucked.Bounds.H)
	}
	mustClick(t, tt, tabsCopy("zh-Hans", "CompareLine"))
	if !s.Tabs.Forms[3].CompareLine {
		t.Fatal("compare TabsLine checkbox did not toggle")
	}
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.Variant = tabs.TabsLine") {
		t.Fatal("CompareLine toggle did not switch generated code to TabsLine")
	}
	planLine, ok := tt.AccessByRole(ui.RoleTab, "计划")
	if !ok || planLine.Bounds.H != 38 {
		t.Fatalf("CompareLine did not switch live tabs to TabsLine height 38: %+v", planLine.Bounds)
	}
	mustClick(t, tt, tabsCopy("zh-Hans", "CustomAccent"))
	if !s.Tabs.Forms[3].CustomAccent {
		t.Fatal("custom accent checkbox did not toggle")
	}
	if !strings.Contains(tabsCode(3, &s.Tabs.Forms[3], "zh-Hans"), "options.Accent = theme.TokensOf(c).Brand.Primary") {
		t.Fatal("CustomAccent toggle did not enable accent in generated code")
	}
	// Switch back to TabsPlucked and verify live CustomAccent + ReduceMotion pixels and idle stop.
	mustClick(t, tt, tabsCopy("zh-Hans", "CompareLine"))
	mustClick(t, tt, tabsCopy("zh-Hans", "ReduceMotion"))
	if !s.Tabs.Forms[3].ReduceMotion {
		t.Fatal("ReduceMotion checkbox did not toggle on Tabs-04")
	}
	ov, ok := tt.AccessByRole(ui.RoleTab, "概览")
	if !ok {
		t.Fatal("missing 概览 tab on Tabs-04")
	}
	tt.Advance(20 * time.Millisecond)
	img := tt.Image()
	brand := theme.TokensFor(theme.Theme(s.Dark)).Brand.Primary
	restY := int(ov.Bounds.Y + ov.Bounds.H - 5.5)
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
	tt.Move(planTab.Bounds.X+planTab.Bounds.W/2, planTab.Bounds.Y+planTab.Bounds.H*0.4)
	_ = tt.Image()
	if tt.FramePending() {
		t.Fatal("ReduceMotion on Tabs-04 still scheduled animation frames on hover")
	}
}
