package gallery

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableGallerySelectionSortingAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-02")
	d := s.TreeTables.demo(1, false, false)
	d.Reduced = true
	tt := ui.NewTester(s.View, 1440, 1050)
	if !tt.HasText("api-prod") || d.Model.CheckState("api") != ui.CheckMixed {
		t.Fatal("initial hierarchy or mixed state missing")
	}
	mustClick(t, tt, "选择 API gateway")
	if d.Model.CheckedLeafCount() != 2 || d.SelectedMonthly != 2150 {
		t.Fatalf("parent selection double-counted: %d / %d", d.Model.CheckedLeafCount(), d.SelectedMonthly)
	}
	mustClick(t, tt, "选择 Platform")
	if d.Model.CheckedLeafCount() != 4 || d.SelectedMonthly != 4450 {
		t.Fatal("whole branch selection failed")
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
	s.activeContentsState().Pending = treeTableIDs[1]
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
	if d.Model.CheckedLeafCount() != 4 || tt.FramePending() {
		t.Fatal("detail failed to retain selection or settle")
	}
}

func TestTreeTableGalleryLazyFailureRetryAndInheritedChecks(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-03")
	d := s.TreeTables.demo(2, false, false)
	d.Reduced = true
	tt := ui.NewTester(s.View, 1440, 1050)
	legacy, ok := tt.Find("Legacy services")
	if !ok {
		t.Fatal("lazy route did not mount the resource rows")
	}
	scrollTree := func(delta float32) {
		tt.Scroll(legacy.X+120, legacy.Y+legacy.H/2, 0, delta)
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
	if d.Model.LoadState("legacy") != treetable.TreeTableReady || d.Model.CheckedLeafCount() != 2 || d.SelectedMonthly != 635 {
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
	if tt.FramePending() {
		t.Fatal("completed load keeps scheduling frames")
	}
}

func TestTreeTableGalleryNarrowThemesAndEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for index := range 3 {
			d := newTreeTableDemo(index)
			d.Reduced = true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() { renderTreeTable(c, index, d, false) })
			}, 1100, 700)
			name := treeTableIDs[index] + map[bool]string{false: "-light.png", true: "-dark.png"}[dark]
			saveTreeEvidence(t, tt, name)
			d.Model.Close()
		}
	}
	d := newTreeTableDemo(2)
	d.Reduced = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() { renderTreeTable(c, 2, d, false) })
	}, 390, 720)
	tt.Scroll(150, 150, 700, 0)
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
	tt.ClickAt(r.X+120, r.Y+r.H/2)
}

func TestTreeTableResetEmptyAndCurrentAreIndependentOfChecks(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TreeTable-02")
	d := s.TreeTables.demo(1, false, false)
	d.Reduced = true
	tt := ui.NewTester(s.View, 1440, 1200)
	mustClick(t, tt, "选择 Platform")
	mustClick(t, tt, "每月费用")
	mustClick(t, tt, "恢复原序")
	platform, _ := tt.Find("Platform")
	data, _ := tt.Find("Data")
	if d.Model.Sort.Column != "" || platform.Y >= data.Y || d.Model.CheckedLeafCount() != 4 {
		t.Fatal("reset changed hierarchy or checked IDs")
	}
	clickGalleryTreeRow(t, tt, "Growth")
	if d.Model.CurrentID() != "growth" || d.Model.CheckState("growth") != ui.CheckOff || d.Model.CheckedLeafCount() != 4 {
		t.Fatal("current row became a checkbox fact")
	}
	saveTreeEvidence(t, tt, "tree-current-and-checks.png")
	mustClick(t, tt, "演示空数据")
	if !tt.HasText("暂无数据") || d.Model.CheckedLeafCount() != 0 || !strings.Contains(treeTableCode(1, d), "[]treetable.TreeTableRow{}") {
		t.Fatal("empty tree did not replace data and matching usage")
	}
	saveTreeEvidence(t, tt, "tree-empty-state.png")
	mustClick(t, tt, "演示空数据")
	if !tt.HasText("api-prod") || d.Model.CheckedLeafCount() != 0 {
		t.Fatal("restored tree resurrected omitted choices")
	}
}
