package picker_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestSearchSelectionConfirmationAndCancellation(t *testing.T) {
	query, selected, count := "", "missing", 0
	loading, failed, disabled := false, false, false
	options := []picker.SearchOption{{ID: "a", Label: "重复名称", Group: "本地"}, {ID: "b", Label: "重复名称", Group: "其它"}, {ID: "c", Label: "长中文候选", Group: "其它"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			errText := ""
			if failed {
				errText = "合成错误"
			}
			c.Key("search")
			_, id, ok := picker.SearchSelect(c, &query, selected, options, picker.SearchOptions{Label: "搜索", Loading: loading, Error: errText, Disabled: disabled})
			if ok {
				selected = id
				count++
			}
			ui.Button(c, "其它焦点")
		})
	}, 390, 500)
	if err := tt.Click("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("无结果")
	if selected != "missing" || count != 0 || !tt.HasText("没有匹配项") {
		t.Fatalf("query committed or missing empty state: %q/%d %v", selected, count, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("没有匹配项") || selected != "missing" || !tt.Focused("搜索") {
		t.Fatal("escape failed to cancel with input focus")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("长中文")
	if selected != "missing" {
		t.Fatal("typing changed selection")
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "c" || count != 1 {
		t.Fatalf("confirmation %q count %d", selected, count)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("重复")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "b" || count != 2 {
		t.Fatalf("duplicate label identity %q count %d", selected, count)
	}
	for _, state := range []string{"loading", "error"} {
		loading = state == "loading"
		failed = state == "error"
		tt.Frame()
		tt.Click("搜索")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if selected != "b" || count != 2 {
			t.Fatal("unavailable directory committed")
		}
		tt.Key(0, ui.KeyEscape)
	}
	disabled = true
	tt.Frame()
	tt.Click("搜索")
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if selected != "b" || count != 2 {
		t.Fatal("disabled search committed")
	}
}

func TestSearchSelectFollowsLocaleAndHonorsExplicitCopy(t *testing.T) {
	query := ""
	options := picker.SearchOptions{Label: "Directory"}
	tt := ui.NewTester(func(c *ui.Context) {
		picker.SearchSelect(c, &query, "", nil, options)
	}, 450, 320)
	check := func(placeholder, status string) {
		t.Helper()
		input, ok := tt.AccessByRole(ui.RoleComboBox, "Directory")
		if !ok || input.Placeholder != placeholder {
			t.Fatalf("combobox placeholder = %+v, want %q", input, placeholder)
		}
		if !tt.HasText(status) {
			t.Fatalf("missing %q in %v", status, tt.Texts())
		}
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Directory")
	check("搜索候选…", "没有匹配项")
	tt.SetLocale("en")
	check("Search options…", "No matches")
	options.Loading = true
	tt.Frame()
	check("Search options…", "Loading options…")
	options.Loading, options.Error = false, "offline"
	tt.Frame()
	check("Search options…", "Couldn’t load options: offline")
	options.Placeholder, options.LoadingText, options.ErrorPrefix, options.EmptyText = "Find an entry", "Reading projects…", "Host error: ", "No projects"
	tt.Frame()
	check("Find an entry", "Host error: offline")
	options.Loading, options.Error = true, ""
	tt.Frame()
	check("Find an entry", "Reading projects…")
	options.Loading = false
	tt.Frame()
	check("Find an entry", "No projects")
}

func TestChoicesInNarrowContainer(t *testing.T) {
	mode, tab := 0, 0
	long := "这是用于验证窄容器自动换行的较长中文显示名称"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(220).Padding(12).Gap(12).Children(func() {
			seg := ui.SegmentedBase(c, &mode, 2)
			seg.Track.Wrap().Children(func() {
				for i, label := range []string{"简短", long} {
					segmented.StyleChoice(c, seg.Segment(i), i == mode).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
			tabs := ui.TabsBase(c, &tab, 2)
			tabs.List.Wrap().Children(func() {
				for i, label := range []string{"页一", long + "页"} {
					segmented.StyleChoice(c, tabs.Tab(i), i == tab).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
		})
	}, 390, 500)
	for _, label := range []string{long, long + "页"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.X+r.W > 220 || r.H < 28 {
			t.Fatalf("long label not wrapped in container %+v", r)
		}
	}
	if err := tt.Click(long); err != nil {
		t.Fatal(err)
	}
	if mode != 1 {
		t.Fatal("wrapped segment not selectable")
	}
}

func TestWaveSearchSelectRebindRetainsOnlyCallerQuery(t *testing.T) {
	oldQuery, newQuery, selected := "", "", ""
	query := &oldQuery
	options := []picker.SearchOption{{ID: "a", Label: "Alpha"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("choice")
		if _, id, ok := picker.SearchSelect(c, query, selected, options, picker.SearchOptions{Label: "Choice"}); ok {
			selected = id
		}
	}, 320, 400)
	pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
	tt.Type("Al")
	query = &newQuery
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if oldQuery != "Al" || newQuery != "" || selected != "" || tt.HasText("Alpha") {
		t.Fatalf("replacement inherited an open search: old=%q new=%q selected=%q", oldQuery, newQuery, selected)
	}
}
