package picker_test

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchSelectionConfirmationAndCancellation(t *testing.T) {
	query := ui.NewSignal("")
	selected := ui.NewSignal("missing")
	count := 0
	loading := ui.NewSignal(false)
	failed := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	options := []picker.SearchOption{
		{ID: "a", Label: "重复名称", Group: "本地"},
		{ID: "b", Label: "重复名称", Group: "其它"},
		{ID: "c", Label: "长中文候选", Group: "其它"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			picker.SearchSelect(query, selected, options, picker.SearchOptions{
				Label:        "搜索",
				LoadingFunc:  loading.Get,
				DisabledFunc: disabled.Get,
				ErrorFunc: func() string {
					if failed.Get() {
						return "合成错误"
					}
					return ""
				},
				OnSelect: func(id string) {
					selected.Set(id)
					count++
				},
			})
			ui.Button("其它焦点")
		})
	}, testkit.WithSize(390, 500), testkit.WithMode(theme.AppearanceDark))

	h.MustClick("搜索")
	h.Type("无结果")
	if selected.Peek() != "missing" || count != 0 || !h.HasText("没有匹配项") {
		t.Fatalf("query committed or missing empty state: %q/%d %v", selected.Peek(), count, h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("没有匹配项") || selected.Peek() != "missing" || !h.Focused("搜索") {
		t.Fatal("escape failed to cancel with input focus")
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("长中文")
	if selected.Peek() != "missing" {
		t.Fatal("typing changed selection")
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "c" || count != 1 {
		t.Fatalf("confirmation %q count %d", selected.Peek(), count)
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("重复")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || count != 2 {
		t.Fatalf("duplicate label identity %q count %d", selected.Peek(), count)
	}
	for _, state := range []string{"loading", "error"} {
		loading.Set(state == "loading")
		failed.Set(state == "error")
		h.Frame()
		h.MustClick("搜索")
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnter)
		if selected.Peek() != "b" || count != 2 {
			t.Fatal("unavailable directory committed")
		}
		h.Key(0, ui.KeyEscape)
	}
	disabled.Set(true)
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "搜索")
	h.Type("x")
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || count != 2 {
		t.Fatal("disabled search committed")
	}
}

func TestSearchSelectRetainsRowsAcrossGroupAndAvailabilityChanges(t *testing.T) {
	items := make([]picker.SearchOption, 12)
	for i := range items {
		id := strconv.Itoa(i)
		items[i] = picker.SearchOption{ID: id, Label: "Item " + id, Group: []string{"Near", "Far"}[i%2]}
	}
	options := ui.NewSignalFunc(items, nil)
	blocked := ui.NewSignalFunc(map[string]string{}, nil)
	var selected string
	h := testkit.New(t, func() {
		picker.SearchSelect(ui.NewSignal(""), "", options, picker.SearchOptions{
			Label: "Directory", BlockedReasonFunc: blocked.Get,
			OnSelect: func(id string) { selected = id },
		})
	}, testkit.WithSize(480, 640))
	h.MustClick("Directory")
	near := 0
	for _, text := range h.Texts() {
		if text == "Near" {
			near++
		}
	}
	if near != 6 {
		t.Fatalf("repeated group headings = %d, want 6", near)
	}
	items[1].Label = "Renamed"
	items[2].Group = "Far"
	options.Notify()
	blocked.Set(map[string]string{"0": "Unavailable"})
	h.Frame()
	if !h.HasExactText("Renamed") || h.HasExactText("Item 1") {
		t.Fatalf("row label did not follow the catalog: %v", h.Texts())
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected != "1" {
		t.Fatalf("first enabled choice = %q, want 1", selected)
	}
}

func TestSearchSelectFollowsLocaleAndHonorsExplicitCopy(t *testing.T) {
	query := ui.NewSignal("")
	loading := ui.NewSignal(false)
	errText := ui.NewSignal("")
	ph := ui.NewSignal("")
	loadText := ui.NewSignal("")
	errPrefix := ui.NewSignal("")
	emptyText := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.SearchSelect(query, "", []picker.SearchOption(nil), picker.SearchOptions{
			Label:           "Directory",
			LoadingFunc:     loading.Get,
			ErrorFunc:       errText.Get,
			PlaceholderFunc: ph.Get,
			LoadingTextFunc: loadText.Get,
			ErrorPrefixFunc: errPrefix.Get,
			EmptyTextFunc:   emptyText.Get,
		})
	}, testkit.WithSize(450, 320))

	check := func(placeholder, status string) {
		t.Helper()
		inp, ok := h.AccessByRole(ui.RoleComboBox, "Directory")
		if !ok || inp.Placeholder != placeholder {
			t.Fatalf("combobox placeholder = %+v, want %q", inp, placeholder)
		}
		if !h.HasText(status) {
			t.Fatalf("missing %q in %v", status, h.Texts())
		}
	}
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Directory")
	check("搜索候选…", "没有匹配项")
	h.SetLocale("en")
	check("Search options…", "No matches")
	loading.Set(true)
	h.Frame()
	check("Search options…", "Loading options…")
	loading.Set(false)
	errText.Set("offline")
	h.Frame()
	check("Search options…", "Couldn’t load options: offline")
	ph.Set("Find an entry")
	loadText.Set("Reading projects…")
	errPrefix.Set("Host error: ")
	emptyText.Set("No projects")
	h.Frame()
	check("Find an entry", "Host error: offline")
	loading.Set(true)
	errText.Set("")
	h.Frame()
	check("Find an entry", "Reading projects…")
	loading.Set(false)
	h.Frame()
	check("Find an entry", "No projects")
}

func TestChoicesInNarrowContainer(t *testing.T) {
	mode := ui.NewSignal(0)
	tab := ui.NewSignal(0)
	long := "这是用于验证窄容器自动换行的较长中文显示名称"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(220), s.Padding(12), s.Gap(12)).Children(func() {
			seg := ui.SegmentedBase(mode)
			seg.Group.Style(s.Wrap(true)).Children(func() {
				for i, label := range []string{"简短", long} {
					idx := i
					segmented.StyleChoice(seg.Segment(), func() bool { return mode.Get() == idx }).
						Label(label).
						Children(func() { ui.Text(label) })
				}
			})
			tabs := ui.TabsBase(tab)
			tabs.List.Style(s.Wrap(true)).Children(func() {
				for i, label := range []string{"页一", long + "页"} {
					idx := i
					segmented.StyleChoice(tabs.Tab(), func() bool { return tab.Get() == idx }).
						Label(label).
						Children(func() { ui.Text(label) })
				}
			})
		})
	}, testkit.WithSize(390, 500), testkit.WithMode(theme.AppearanceDark))

	for _, label := range []string{long, long + "页"} {
		r, ok := h.Find(label)
		if !ok || r.X < 0 || r.X+r.W > 220 || r.H < 28 {
			t.Fatalf("long label not wrapped in container %+v", r)
		}
	}
	h.MustClick(long)
	if mode.Peek() != 1 {
		t.Fatal("wrapped segment not selectable")
	}
}

func TestSearchSelectRebindRetainsOnlyCallerQuery(t *testing.T) {
	oldQuery := ui.NewSignal("")
	newQuery := ui.NewSignal("")
	activeQuery := ui.NewSignal(oldQuery)
	selected := ui.NewSignal("")
	options := []picker.SearchOption{{ID: "a", Label: "Alpha"}}
	h := testkit.New(t, func() {
		picker.SearchSelect(oldQuery, selected, options, picker.SearchOptions{
			Label:     "Choice",
			QueryFunc: activeQuery.Get,
			OnSelect:  func(id string) { selected.Set(id) },
		})
	}, testkit.WithSize(320, 400))

	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
	h.Type("Al")
	activeQuery.Set(newQuery)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if oldQuery.Peek() != "Al" || newQuery.Peek() != "" || selected.Peek() != "" || h.HasText("Alpha") {
		t.Fatalf("replacement inherited an open search: old=%q new=%q selected=%q", oldQuery.Peek(), newQuery.Peek(), selected.Peek())
	}
}
