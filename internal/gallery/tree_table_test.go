package gallery

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableGallerySelectionSortingAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-02")
	d := s.TreeTables.demo(1, false, false)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, s.View, 1440, 1050)
	if !tt.HasText("api-prod") || d.Model.CheckState("api") != ui.CheckMixed {
		t.Fatal("initial hierarchy or mixed state missing")
	}
	mustClick(t, tt, "选择 API gateway")
	if d.Model.CheckedLeafCount() != 2 || d.selectedMonthly() != 2150 {
		t.Fatalf("parent selection double-counted: %d / %d", d.Model.CheckedLeafCount(), d.selectedMonthly())
	}
	mustClick(t, tt, "选择 Platform")
	if d.Model.CheckedLeafCount() != 4 || d.selectedMonthly() != 4450 {
		t.Fatal("whole branch selection failed")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已选 4 项（不含分组） · $4,450/月"); !ok {
		t.Fatalf("missing leaf count and monthly cost: %v", tt.Texts())
	}
	clickGalleryTreeRow(t, tt, "Platform")
	tt.Key(0, ui.KeyLeft)
	if d.Model.IsExpanded("platform") || tt.HasText("api-prod") || d.Model.CheckedLeafCount() != 4 {
		t.Fatal("collapse lost checked descendants or left them visible")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("api-prod") {
		t.Fatal("reopening lost nested open state")
	}
	mustClick(t, tt, "每月费用")
	platform, ok := tt.Find("Platform")
	if !ok {
		t.Fatal("missing sorted parent")
	}
	api, _ := tt.Find("API gateway")
	runners, _ := tt.Find("Build runners")
	data, _ := tt.Find("Data")
	if !(data.Y < platform.Y && platform.Y < runners.Y && runners.Y < api.Y) {
		t.Fatalf("sorting broke hierarchy: data=%v parent=%v runners=%v api=%v", data, platform, runners, api)
	}
	if d.Model.CheckedLeafCount() != 4 {
		t.Fatal("sorting changed checked IDs")
	}
	if got := d.Model.CurrentID(); got != "platform" {
		t.Fatalf("sorting moved the current row to %q", got)
	}
	saveTreeEvidence(t, tt, "tree-selection-sorted.png")
	s.RestoreBrowserLocation("#components/module/table")
	s.activeContentsState().jump(treeTableIDs[1])
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Cascading Selection Tree Table") {
		t.Fatal("module stage not registered")
	}
	if s.TreeTables.demo(1, false, true).Model.CheckedLeafCount() != 1 {
		t.Fatal("module model shared detail selection")
	}
	if s.TreeTables.demo(1, true, false).Model.CheckedLeafCount() != 1 {
		t.Fatal("card preview shared detail selection")
	}
	s.RestoreBrowserLocation("#components/TreeTable-02")
	tt.Frame()
	tt.Advance(time.Second)
	if d.Model.CheckedLeafCount() != 4 || tt.FrameRequested() {
		t.Fatal("detail failed to retain selection or settle")
	}
}

func TestTreeTableGalleryLazyFailureRetryAndInheritedChecks(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-03")
	d := s.TreeTables.demo(2, false, false)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, s.View, 1440, 1050)
	if !tt.HasExactText(treeTableCopy("zh-Hans", "LazyUsage")) {
		t.Fatal("missing guidance for loading the legacy group")
	}
	legacy, ok := tt.Find("Legacy services")
	if !ok {
		t.Fatal("lazy route did not mount the resource rows")
	}
	scrollTree := func(delta float32) {
		tt.Scroll(ui.Point{X: legacy.X + 120, Y: legacy.Y + legacy.H/2}, 0, delta)
	}
	mustClick(t, tt, "选择 Legacy services")
	clickGalleryTreeRow(t, tt, "Legacy services")
	tt.Key(0, ui.KeyRight)
	if d.Pending.Token == 0 {
		scrollTree(100)
		tt.Advance(time.Second)
		mustClick(t, tt, "读取子项")
	}
	first := d.Pending
	if first.ID != "legacy" || d.Model.CheckedLeafCount() != 0 || d.Model.PendingBranchCount() != 1 {
		t.Fatal("unknown descendant selection was claimed as a known total")
	}
	tt.Advance(700 * time.Millisecond)
	if d.Model.LoadState("legacy") != treetable.TreeTableLoadFailed || !tt.HasText("重试读取") {
		t.Fatal("failed load missing retry")
	}
	// The notice is below the last root; use the native table's viewport.
	scrollTree(200)
	tt.Advance(time.Second)
	saveTreeEvidence(t, tt, "tree-lazy-failed.png")
	mustClick(t, tt, "重试读取")
	if d.Pending.Token == first.Token || d.Pending.Token == 0 {
		t.Fatal("retry did not get a new original request")
	}
	tt.Advance(700 * time.Millisecond)
	if d.Model.LoadState("legacy") != treetable.TreeTableReady || d.Model.CheckedLeafCount() != 2 || d.selectedMonthly() != 635 {
		t.Fatal("retry did not load or inherit branch selection")
	}
	if d.Model.PendingBranchCount() != 0 {
		t.Fatal("known children still reported unknown")
	}
	scrollTree(100)
	tt.Advance(time.Second)
	if !tt.HasText("Legacy API") || !tt.HasText("Legacy jobs") {
		t.Fatal("loaded rows missing")
	}
	saveTreeEvidence(t, tt, "tree-lazy-loaded.png")
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("completed load keeps scheduling frames")
	}
}

func TestTreeTableGalleryNarrowThemesAndEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for index := range 3 {
			d := newTreeTableDemo(index)
			d.Reduced.Set(true)
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderTreeTable(index, d, false) })
			}, 1100, 700)
			name := treeTableIDs[index] + map[bool]string{false: "-light.png", true: "-dark.png"}[dark]
			saveTreeEvidence(t, tt, name)
			d.Model.Close()
		}
	}
	d := newTreeTableDemo(2)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderTreeTable(2, d, false) })
	}, 390, 720)
	tt.Scroll(ui.Point{X: 150, Y: 150}, 700, 0)
	header, ok := tt.Find("每月费用")
	if !ok || header.X < 0 || header.X+header.W > 390 {
		t.Fatalf("narrow last column unreachable: %+v", header)
	}
	saveTreeEvidence(t, tt, "tree-narrow-last-column.png")
	d.Model.Close()
}

func TestTreeTableFixtureCloseRejectsPendingAndReleasesClock(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	d := s.TreeTables.demo(2, false, false)
	req, ok := d.Model.RequestChildren("legacy")
	if !ok {
		t.Fatal("request failed")
	}
	d.Pending = req
	s.Close()
	if d.Pending.Token != 0 {
		t.Fatal("fixture retained a pending clock after close")
	}
	if err := d.Model.ReceiveChildren(req, nil, nil); err != treetable.ErrTreeTableStaleRequest {
		t.Fatal("closed original model accepted queued reply")
	}
}

func saveTreeEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	saveNativeEvidence(t, tt, os.Getenv("MILA_TREE_TABLE_EVIDENCE"), name)
}

func clickGalleryTreeRow(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 120 || r.H == 0 {
		t.Fatalf("row %q is not visible: %+v", label, r)
	}
	tt.ClickAt(ui.Point{X: r.X + 120, Y: r.Y + r.H/2})
}

func TestTreeTableResetEmptyAndCurrentAreIndependentOfChecks(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-02")
	d := s.TreeTables.demo(1, false, false)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, s.View, 1440, 1200)
	mustClick(t, tt, "选择 Platform")
	mustClick(t, tt, "每月费用")
	mustClick(t, tt, "恢复原序")
	platform, _ := tt.Find("Platform")
	data, _ := tt.Find("Data")
	if d.Model.Sort().Column != "" || platform.Y >= data.Y || d.Model.CheckedLeafCount() != 4 {
		t.Fatal("reset changed hierarchy or checked IDs")
	}
	clickGalleryTreeRow(t, tt, "Growth")
	if d.Model.CurrentID() != "growth" || d.Model.CheckState("growth") != ui.CheckOff || d.Model.CheckedLeafCount() != 4 {
		t.Fatal("current row became a checkbox fact")
	}
	saveTreeEvidence(t, tt, "tree-current-and-checks.png")
	mustClick(t, tt, "演示空数据")
	if !tt.HasText("暂无数据") || d.Model.CheckedLeafCount() != 0 {
		t.Fatal("empty tree did not replace data")
	}
	for i, code := range treeTableCodes {
		detail := s.treeTableSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example", code)
		}
	}
	saveTreeEvidence(t, tt, "tree-empty-state.png")
	mustClick(t, tt, "演示空数据")
	if !tt.HasText("api-prod") || d.Model.CheckedLeafCount() != 0 {
		t.Fatal("restored tree resurrected omitted choices")
	}
}

func TestTreeTableReplacingSnapshotCancelsPendingLoad(t *testing.T) {
	d := newTreeTableDemo(2)
	t.Cleanup(d.Model.Close)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderTreeTable(2, d, false) }, 1000, 640)
	mustClick(t, tt, "选择 Legacy services")
	clickGalleryTreeRow(t, tt, "Legacy services")
	tt.Key(0, ui.KeyRight)
	if d.Pending.Token == 0 {
		mustClick(t, tt, "读取子项")
	}
	req := d.Pending
	if req.Token == 0 || tt.Timers() == 0 {
		t.Fatal("lazy child request did not start")
	}
	d.Empty.Set(true)
	d.setEmpty(2)
	tt.Frame()
	if tt.Timers() != 0 || !tt.HasText("暂无数据") {
		t.Fatal("empty snapshot left a running request")
	}
	d.Empty.Set(false)
	d.setEmpty(2)
	tt.Advance(time.Second)
	if err := d.Model.ReceiveChildren(req, nil, nil); err != treetable.ErrTreeTableStaleRequest {
		t.Fatalf("obsolete reply accepted: %v", err)
	}
	if d.FailedOnce || d.Model.CheckedLeafCount() != 0 || tt.HasText("重试读取") {
		t.Fatal("old snapshot completed into its replacement")
	}
}

func TestTreeTableRetainsWindowOnUnrelatedReplacement(t *testing.T) {
	d := newTreeTableDemo(1)
	defer d.Model.Close()
	d.Reduced.Set(true)
	rows := make([]treetable.TreeTableRow, 5000)
	for i := range rows {
		id := fmt.Sprintf("resource-%04d", i)
		rows[i] = treetable.TreeTableRow{ID: id, Label: id}
		d.Records[id] = treeResource{ID: id, Name: id, Monthly: i}
	}
	if err := d.Model.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	tt := newGalleryTester(t, func() { renderTreeTable(1, d, false) }, 1080, 660)
	clickGalleryTreeRow(t, tt, "resource-0000")
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	const last = "resource-4999"
	if !tt.HasText(last) || d.Model.CurrentID() != last {
		t.Fatal("last row did not become current and visible")
	}
	requireGalleryRowInView(t, tt, ui.RoleTreeGrid, last)
	mustClick(t, tt, "选择 "+last)
	tt.Advance(time.Second)
	if d.selectedMonthly() != 4999 {
		t.Fatal("last row was not checked")
	}
	before := tt.Stats()
	rows[0] = treetable.TreeTableRow{ID: "data", Label: "Data"}
	if err := d.Model.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(last) || d.Model.CurrentID() != last || d.selectedMonthly() != 4999 {
		t.Fatal("replacing an offscreen row reset the current or checked row")
	}
	requireGalleryRowInView(t, tt, ui.RoleTreeGrid, last)
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Fatalf("unrelated replacement remounted %d nodes", made)
	}
	tt.Key(0, ui.KeyUp)
	if d.Model.CurrentID() != "resource-4998" || d.selectedMonthly() != 4999 {
		t.Fatal("keyboard navigation lost its position or changed checkboxes")
	}
	requireGalleryRowInView(t, tt, ui.RoleTreeGrid, "resource-4998")
}

func TestTreeTableGalleryHeaderColumnsFitAndPreserveSort(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	const (
		headerHorizontalPadding float32 = 20
		sortArrowReserve        float32 = 18
	)
	tok := theme.TokensFor(nil)
	for _, fontFamily := range []string{"", galleryfont.Family} {
		fontName := "system"
		if fontFamily != "" {
			fontName = "geist"
		}
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, locale := range []string{"en", "zh-Hans"} {
				idx, code := 0, treeTableCodes[0]
				t.Run(fmt.Sprintf("%s/%s/%s/%s", fontName, mode, locale, code), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.ConfigureTypeface(fontFamily)
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, ReduceMotion: true}))
					s.RestoreBrowserLocation("#components/" + code)
					d := s.TreeTables.demo(idx, false, false)
					d.Reduced.Set(true)
					tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.SetLocale(locale)
					tt.Frame()

					titleAttr := style.Of(style.Font(fontFamily), style.FontSize(tok.Typography.Body), style.FontWeight(style.Semibold))
					resTitle := treeTableCopy(locale, "Resources")
					monTitle := treeTableCopy(locale, "Monthly")
					nameTitle := treeTableCopy(locale, "Name")
					ownerTitle := treeTableCopy(locale, "Owner")

					nameHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, nameTitle)
					if !ok {
						t.Fatalf("missing Name header %q", nameTitle)
					}
					ownerHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, ownerTitle)
					if !ok {
						t.Fatalf("missing Owner header %q", ownerTitle)
					}
					resHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, resTitle)
					if !ok {
						t.Fatalf("missing Resources header %q", resTitle)
					}
					monHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, monTitle)
					if !ok {
						t.Fatalf("missing Monthly header %q", monTitle)
					}

					if locale == "zh-Hans" && (resHdr.Bounds.W > 111 || monHdr.Bounds.W > 131) {
						t.Errorf("short headers took extra width: %.1f, %.1f", resHdr.Bounds.W, monHdr.Bounds.W)
					}
					resTextW := ui.ShapeText(resTitle, titleAttr, 0).Width
					monTextW := ui.ShapeText(monTitle, titleAttr, 0).Width
					if resHdr.Bounds.W < resTextW+headerHorizontalPadding+sortArrowReserve {
						t.Errorf("Resources header %q too narrow for title + sort arrow: got %.1f, need >= %.1f (text=%.1f)",
							resTitle, resHdr.Bounds.W, resTextW+headerHorizontalPadding+sortArrowReserve, resTextW)
					}
					if monHdr.Bounds.W < monTextW+headerHorizontalPadding+sortArrowReserve {
						t.Errorf("Monthly header %q too narrow for title + sort arrow: got %.1f, need >= %.1f (text=%.1f)",
							monTitle, monHdr.Bounds.W, monTextW+headerHorizontalPadding+sortArrowReserve, monTextW)
					}
					if !(nameHdr.Bounds.X < ownerHdr.Bounds.X && ownerHdr.Bounds.X < resHdr.Bounds.X && resHdr.Bounds.X < monHdr.Bounds.X) {
						t.Errorf("header order/geometry broken: name=%+v owner=%+v res=%+v mon=%+v",
							nameHdr.Bounds, ownerHdr.Bounds, resHdr.Bounds, monHdr.Bounds)
					}

					// Sort by Resource count and verify arrow state, adjacent Monthly cost cell, and nested hierarchy.
					tt.ClickAt(resHdr.Bounds.Center())
					tt.Frame()
					if got := d.Model.Sort(); got.Column != "resources" || got.Descending {
						t.Fatalf("clicking %q did not sort ascending by resources: %+v", resTitle, got)
					}
					if sortedHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, resTitle); !ok || sortedHdr.Sort != ui.SortAscending {
						t.Fatalf("Resources header did not expose ascending sort state: ok=%v hdr=%+v", ok, sortedHdr)
					}
					costCell, ok := tt.AccessByRole(ui.RoleText, "$4,450")
					if !ok {
						t.Fatalf("missing formatted monthly cost cell after sorting by %q", resTitle)
					}
					costAttr := style.Of(style.Font(fontFamily), style.FontSize(tok.Typography.Body), style.FontWeight(500), style.FontFeatures("tnum"))
					wantCostW := ui.ShapeText("$4,450", costAttr, 0).Width
					if costCell.Bounds.X < monHdr.Bounds.X || costCell.Bounds.X+costCell.Bounds.W > monHdr.Bounds.X+monHdr.Bounds.W+0.5 || costCell.Bounds.W+0.5 < wantCostW {
						t.Errorf("monthly cost cell clipped or outside column: cell=%+v monHdr=%+v shapedW=%.1f",
							costCell.Bounds, monHdr.Bounds, wantCostW)
					}
					platformText, ok1 := tt.AccessByRole(ui.RoleText, "Platform")
					apiText, ok2 := tt.AccessByRole(ui.RoleText, "API gateway")
					prodText, ok3 := tt.AccessByRole(ui.RoleText, "api-prod")
					if !ok1 || !ok2 || !ok3 ||
						!(platformText.Bounds.Y < apiText.Bounds.Y && apiText.Bounds.Y < prodText.Bounds.Y) ||
						!(platformText.Bounds.X < apiText.Bounds.X && apiText.Bounds.X < prodText.Bounds.X) {
						t.Errorf("tree hierarchy lost after sorting by %q: platform=%+v api=%+v prod=%+v",
							resTitle, platformText.Bounds, apiText.Bounds, prodText.Bounds)
					}

					// Also sort by Monthly cost and verify ascending sort state and cell visibility.
					tt.ClickAt(monHdr.Bounds.Center())
					tt.Frame()
					if got := d.Model.Sort(); got.Column != "monthly" || got.Descending {
						t.Fatalf("clicking %q did not sort ascending by monthly: %+v", monTitle, got)
					}
					if sortedHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, monTitle); !ok || sortedHdr.Sort != ui.SortAscending {
						t.Fatalf("Monthly header did not expose ascending sort state: ok=%v hdr=%+v", ok, sortedHdr)
					}
					if cell, ok := tt.AccessByRole(ui.RoleText, "$4,450"); !ok || cell.Bounds.X < monHdr.Bounds.X || cell.Bounds.X+cell.Bounds.W > monHdr.Bounds.X+monHdr.Bounds.W+0.5 {
						t.Errorf("monthly cost cell escaped column after sorting by %q: ok=%v cell=%+v monHdr=%+v",
							monTitle, ok, cell.Bounds, monHdr.Bounds)
					}
				})
			}
		}
	}
}

func TestTreeTableGalleryEnglish1100FitsMonthlyCostWithoutClipping(t *testing.T) {
	const (
		headerHorizontalPadding float32 = 20
		sortArrowReserve        float32 = 18
	)
	tok := theme.TokensFor(nil)
	titleAttr := style.Of(style.FontSize(tok.Typography.Body), style.FontWeight(style.Semibold))
	costAttr := style.Of(style.FontSize(tok.Typography.Body), style.FontWeight(500), style.FontFeatures("tnum"))
	monTitle := treeTableCopy("en", "Monthly")
	wantMonHdrW := ui.ShapeText(monTitle, titleAttr, 0).Width + headerHorizontalPadding + sortArrowReserve
	wantCostW := ui.ShapeText("$4,450", costAttr, 0).Width

	for idx, code := range treeTableCodes {
		t.Run(code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = "en"
			s.RestoreBrowserLocation("#components/" + code)
			d := s.TreeTables.demo(idx, false, false)
			d.Reduced.Set(true)
			tt := newGalleryTester(t, s.View, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			grid, ok := tt.AccessByRole(ui.RoleTreeGrid, treeTableCopy("en", "Caption"))
			if !ok {
				t.Fatalf("%s missing treegrid", code)
			}
			monHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, monTitle)
			if !ok {
				t.Fatalf("%s missing Monthly cost column header", code)
			}
			costCell, ok := tt.AccessByRole(ui.RoleText, "$4,450")
			if !ok {
				t.Fatalf("%s missing $4,450 cell", code)
			}
			if monHdr.Bounds.W+0.5 < wantMonHdrW {
				t.Fatalf("%s Monthly cost header clipped at 1100px: gotW=%.1f want>=%.1f hdr=%+v grid=%+v",
					code, monHdr.Bounds.W, wantMonHdrW, monHdr.Bounds, grid.Bounds)
			}
			if costCell.Bounds.W+0.5 < wantCostW || costCell.Bounds.X+costCell.Bounds.W > grid.Bounds.X+grid.Bounds.W+0.5 {
				t.Fatalf("%s $4,450 cell clipped at 1100px: cell=%+v wantW=%.1f grid=%+v",
					code, costCell.Bounds, wantCostW, grid.Bounds)
			}
		})
	}
}

func TestTreeTableGalleryChinesePreservesOriginalColumnWidths(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.locale = "zh-Hans"
	s.RestoreBrowserLocation("#components/TreeTable-01")
	d := s.TreeTables.demo(0, false, false)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, s.View, 1440, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	ownerHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, treeTableCopy("zh-Hans", "Owner"))
	if !ok {
		t.Fatal("missing Chinese Owner column header")
	}
	if ownerHdr.Bounds.W < 135 {
		t.Fatalf("Chinese Owner column width shrank below default 140: gotW=%.1f hdr=%+v", ownerHdr.Bounds.W, ownerHdr.Bounds)
	}
	nameHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, treeTableCopy("zh-Hans", "Name"))
	if !ok {
		t.Fatal("missing Chinese Name column header")
	}
	if nameHdr.Bounds.W < 300 {
		t.Fatalf("Chinese Name column width shrank below default 300: gotW=%.1f hdr=%+v", nameHdr.Bounds.W, nameHdr.Bounds)
	}
}
