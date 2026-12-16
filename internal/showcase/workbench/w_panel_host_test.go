package workbench_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchCrossPaneFileRevealAndHighlightToggleSelection(t *testing.T) {
	state := workbench.New()
	defer state.Close()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		state.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1600, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("文件")
	divider, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing tool divider")
	}
	dragWorkbenchDivider(tt, divider.Bounds, -240)
	tt.Frame()
	tt.Frame()
	click("标签页打开")
	click("view.go")
	click("标签页打开")
	click("视图与筛选")
	click("联动扫光提示")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	divider, ok = tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
	if !ok {
		t.Fatal("missing tool divider after resize")
	}
	for _, name := range []string{"README.md", "view.go"} {
		tab, found := tt.AccessByRole(ui.RoleTab, name)
		if !found || tab.Selected || tab.Bounds.X >= divider.Bounds.X {
			t.Fatalf("expected inactive workspace tab %q, got %+v", name, tab)
		}
		tt.ClickAt(tab.Bounds.Center())
		tt.Frame()
		var row ui.AccessInfo
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleTreeItem && node.Bounds.X > divider.Bounds.X && (node.Name == name || strings.HasPrefix(node.Name, name+" · ")) {
				row = node
				break
			}
		}
		if !row.Selected || row.Offscreen {
			t.Fatalf("workspace tab %q did not select a visible inspector row, got %+v", name, row)
		}
		before := wbCloneRectPixels(t, tt.Image(), row.Bounds)
		tt.Advance(260 * time.Millisecond)
		if diff := wbMaxChannelDiff(before, wbCloneRectPixels(t, tt.Image(), row.Bounds)); diff != 0 {
			t.Fatalf("disabled reveal changed %q pixels by %d", name, diff)
		}
	}
}

func TestWorkbenchCollaborationPanelAndOverviewBridgeRuntimePreference(t *testing.T) {
	state := workbench.New()
	defer state.Close()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		state.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	check := func(want bool) {
		t.Helper()
		region, found := tt.AccessByRole(ui.RoleRegion, "协同")
		if !found {
			t.Fatal("missing collaboration panel")
		}
		toggle, found := tt.AccessByRole(ui.RoleButton, "显示运行形态")
		if !found || toggle.Checked != want {
			t.Fatalf("runtime tag toggle checked=%v, found=%v, want %v", toggle.Checked, found, want)
		}
		for _, label := range []string{"运行类型：Agent", "运行类型：CLI"} {
			r, ok := tt.Find(label)
			visible := ok && !region.Bounds.Intersect(r).Empty()
			if visible != want {
				t.Fatalf("%q visible=%v, want %v", label, visible, want)
			}
		}
	}
	click("协作")
	check(false)
	click("显示运行形态")
	check(true)
	click("会话信息")
	click("打开协作")
	check(true)
}
