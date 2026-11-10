package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestAdvancedRetainsNativeEditorAndHiddenCommands(t *testing.T) {
	open := true
	value := "initial"
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Children(func() {
			AdvancedSettings(c, "Advanced", &open, func() {
				c.Key("draft")
				ui.TextInput(c, &value).Label("Draft").OnShortcut(ui.Ctrl, ui.KeyK, func() { calls++ })
			})
			ui.Button(c, "Outside")
		})
	}, 390, 844)
	tt.Click("Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	tt.Click("Advanced")
	tt.Key(ui.Ctrl, ui.KeyK)
	if calls != 0 {
		t.Fatal("hidden command handled")
	}
	tt.Click("Advanced")
	tt.Click("Draft")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value == "edited" {
		t.Fatal("unmounted native undo")
	}
}
func TestSettingsEscapeLayersAndStableTargets(t *testing.T) {
	var s SettingsLayoutState
	var query string
	var selected SettingsTarget
	var returns int
	entries := []SettingsEntry{{ID: "a", Label: "same", Target: SettingsTarget{Page: "a"}}, {ID: "b", Label: "same", Target: SettingsTarget{Page: "b"}}}
	menu := false
	choice := "one"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		SettingsLayout(c, &s, SettingsLayoutOptions{Width: 390, Query: &query, Current: "a", Sections: []SettingsSection{{ID: "group", Label: "Group", Entries: entries}}, Results: entries, SearchLabel: "Search", EmptyLabel: "Empty", DirectoryLabel: "Directory", ReturnLabel: "Return", OnReturn: func() { returns++ }, OnSelect: func(x SettingsTarget) { selected = x }}, func(w float32) {
			anchor := ui.Button(c, "Menu").OnClick(func() { menu = true })
			Popover(c, anchor, &menu, func() { ui.Select(c, &choice, []string{"one", "two"}).Label("Inner choice") })
		}).FillHeight()
	}, 390, 844)
	if err := tt.Click("Menu"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Inner choice"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if !menu || choice != "one" || returns != 0 {
		t.Fatal("select Escape leaked through popover")
	}
	tt.Key(0, ui.KeyEscape)
	if menu || returns != 0 {
		t.Fatalf("popover Escape leaked menu=%v returns=%d", menu, returns)
	}
	tt.Click("Directory")
	tt.Click("Search")
	tt.Type("query")
	tt.Key(0, ui.KeyEscape)
	if query != "" || !s.DirectoryOpen {
		t.Fatal("search escape closed directory")
	}
	tt.Key(0, ui.KeyEscape)
	if s.DirectoryOpen || !tt.Focused("Directory") || returns != 0 {
		t.Fatal("directory Escape/focus")
	}
	tt.Key(0, ui.KeyEscape)
	if returns != 1 {
		t.Fatal("return intent missing")
	}
	// Identical labels and reversed ordering must still use exact caller target.
	entries[0], entries[1] = entries[1], entries[0]
	tt.Frame()
	tt.Click("Directory")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if selected.Page != "b" {
		t.Fatalf("stable target=%+v", selected)
	}
}

func TestSettingsRecorderCanSuspendAncestorEscape(t *testing.T) {
	for _, suspend := range []bool{false, true} {
		t.Run(fmt.Sprint(suspend), func(t *testing.T) {
			var layout SettingsLayoutState
			var query string
			returns := 0
			model := ShortcutsSettingsState{Known: true, Actions: []SettingsShortcut{{ID: "send", Label: "发送消息"}}}
			tt := ui.NewTester(func(c *ui.Context) {
				SettingsLayout(c, &layout, SettingsLayoutOptions{Width: 900, Query: &query,
					SuspendEscape: suspend && model.Recording != "", OnReturn: func() { returns++ }}, func(float32) {
					ShortcutsSettings(c, &model, ShortcutsSettingsOptions{Width: 640})
					ui.Button(c, "普通焦点")
				}).FillHeight()
			}, 900, 844)
			if err := tt.Click("未绑定"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			if !suspend {
				if returns != 1 || model.Recording == "" {
					t.Fatal("baseline ancestor priority changed")
				}
				return
			}
			if returns != 0 || model.Recording != "" {
				t.Fatal("Escape escaped the visible recorder")
			}
			if err := tt.Click("普通焦点"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			if returns != 1 {
				t.Fatal("ordinary Escape was not restored")
			}
		})
	}
}
func TestFeedbackGeometryAndLocationCancel(t *testing.T) {
	state := Unchanged
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { SettingFeedbackSlot(c, 64, state, "local receipt"); ui.Button(c, "Next") })
	}, 390, 844)
	before, _ := tt.Find("Next")
	for _, x := range []SaveState{Saving, SaveFailed, SaveUnknown, Confirmed} {
		state = x
		tt.Frame()
		r, _ := tt.Find("Next")
		if r != before {
			t.Fatalf("feedback moved next: %v -> %v", before, r)
		}
	}
	var location SettingsLocation
	location.Begin(SettingsTarget{Page: "a", Field: "late"})
	location.Cancel()
	consumed := false
	tt = ui.NewTester(func(c *ui.Context) {
		consumed = location.Arrive(SettingsTarget{Page: "a", Field: "late"}, ui.Button(c, "late"), true)
	}, 390, 844)
	if consumed || tt.Focused("late") {
		t.Fatal("cancelled target stole focus")
	}
}

func TestSettingsIndependentScrolling(t *testing.T) {
	var layout SettingsLayoutState
	var query string
	var bodyScroll ui.ScrollState
	var entries []SettingsEntry
	for i := 0; i < 40; i++ {
		id := fmt.Sprint(i)
		entries = append(entries, SettingsEntry{ID: id, Label: "Page " + id, Target: SettingsTarget{Page: id}})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		SettingsLayout(c, &layout, SettingsLayoutOptions{Width: 1000, Query: &query, SearchLabel: "Search", Sections: []SettingsSection{{ID: "pages", Label: "Pages", Entries: entries}}}, func(w float32) {
			SettingsPage(c, true, &bodyScroll, func() {
				for range 100 {
					ui.Text(c, "Body line")
				}
			})
		}).FillHeight()
	}, 1000, 900)
	tt.Scroll(100, 700, 0, 500)
	tt.Frame()
	if layout.DirectoryScroll.Y <= 0 || bodyScroll.Y != 0 {
		t.Fatalf("directory scroll=%+v body=%+v", layout.DirectoryScroll, bodyScroll)
	}
	y := layout.DirectoryScroll.Y
	tt.Scroll(800, 700, 0, 500)
	tt.Frame()
	if bodyScroll.Y <= 0 || layout.DirectoryScroll.Y != y {
		t.Fatal("scroll regions coupled")
	}
}

func TestSettingsLongResultDoesNotClipOrOverlap(t *testing.T) {
	var layout SettingsLayoutState
	query := "配置"
	label := "系统命令行与第三方扩展程序的默认运行配置"
	detail := "工作台设置／程序专属设置／原生配置／上下文与记忆／后台任务及精细权限控制／当前字段的完整来源与作用范围"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		SettingsLayout(c, &layout, SettingsLayoutOptions{
			Width: 1000, Query: &query, SearchLabel: "Search",
			Results: []SettingsEntry{
				{ID: "long", Label: label, Detail: detail, Target: SettingsTarget{Page: "long"}},
				{ID: "next", Label: "下一项", Target: SettingsTarget{Page: "next"}},
			},
		}, func(float32) {}).FillHeight()
	}, 1000, 900)
	first, ok := tt.Find(detail)
	if !ok {
		t.Fatal("long result detail missing")
	}
	next, ok := tt.Find("下一项")
	if !ok || first.Y+first.H > next.Y {
		t.Fatalf("long detail overlaps next entry: detail=%+v next=%+v", first, next)
	}
	caption, ok := tt.Find(label)
	if !ok {
		t.Fatal("long result caption missing")
	}
	// Compare with unbounded native text at the same width, not clipped AX labels.
	measurement := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Width(caption.W).Children(func() {
			ui.Text(c, label).FontWeight(500).LineHeight(1.5)
			ui.Text(c, detail).FontSize(FontCaption).LineHeight(1.5)
		})
	}, 400, 500)
	fullCaption, _ := measurement.Find(label)
	fullDetail, _ := measurement.Find(detail)
	if caption.H < fullCaption.H || first.H < fullDetail.H {
		t.Fatalf("result text clipped: caption %v/%v, detail %v/%v", caption.H, fullCaption.H, first.H, fullDetail.H)
	}
}
