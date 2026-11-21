package tabs_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsNativeSelectionAndCloseIsolation(t *testing.T) {
	selected := "one"
	ids := []string{"one", "two", "three"}
	closed := ""
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(ids))
		for i, id := range ids {
			items[i] = tabs.TabItem{ID: id, Label: id, Disabled: id == "two", Closable: true, Content: func(c *ui.Context) { ui.Text(c, "panel "+id) }}
		}
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{OnClose: func(id string) { closed = id }})
	}, 390, 300)
	if selected != "one" {
		t.Fatal(selected)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("one") {
		t.Fatal("Tab entry")
	}
	tt.Key(0, ui.KeyRight)
	if selected != "three" || !tt.Focused("three") {
		t.Fatalf("native arrow: %q", selected)
	}
	tt.Key(0, ui.KeyHome)
	if selected != "one" {
		t.Fatal("Home")
	}
	if err := tt.Click("关闭three"); err != nil {
		t.Fatal(err)
	}
	if closed != "three" || selected != "one" {
		t.Fatalf("close selected inactive tab: %q %q", closed, selected)
	}
	selected = "three"
	tt.Frame()
	if !tt.HasText("panel three") || tt.HasText("panel one") {
		t.Fatal("host selection")
	}
	if !tt.Focused("one") {
		t.Fatal("host selection moved keyboard focus")
	}
}

func TestTabsKeepNativeDraftUndoAcrossSwitchReorderAndLocale(t *testing.T) {
	selected := "one"
	order := []string{"one", "two", "three"}
	drafts := [3]string{}
	notice := ""
	renamed := false
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			idx := map[string]int{"one": 0, "two": 1, "three": 2}[id]
			label := id
			if renamed {
				label = "renamed " + id
			}
			items[i] = tabs.TabItem{ID: id, Label: label, Content: func(c *ui.Context) { input.Input(c, &drafts[idx], input.InputOptions{Label: "notes " + id}) }}
			if id == "two" {
				items[i].Attention = notice
			}
		}
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{})
	}, 390, 260)
	if err := tt.Click("notes one"); err != nil {
		t.Fatal(err)
	}
	tt.Type("first draft")
	if err := tt.Click("two"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("notes two"); err != nil {
		t.Fatal(err)
	}
	tt.Type("second draft")
	tt.Click("one")
	tt.Click("notes one")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if drafts[0] != "" || drafts[1] != "second draft" {
		t.Fatalf("switch discarded native undo: %#v", drafts)
	}
	tt.Type("retained")
	notice = "Plan updated"
	tt.Frame()
	if selected != "one" || !tt.Focused("notes one") {
		t.Fatal("attention stole selection/focus")
	}
	a, ok := tt.AccessByRole(ui.RoleTab, "two")
	if !ok || !strings.Contains(a.Description, notice) || a.Checked {
		t.Fatalf("attention metadata or selection: ok=%t tab=%+v", ok, a)
	}
	order = []string{"three", "two", "one"}
	renamed = true
	tt.Frame()
	tt.SetLocale("en")
	if selected != "one" || drafts[0] != "retained" || !tt.Focused("notes one") {
		t.Fatal("reorder/rename/locale replaced original editor")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if drafts[0] != "" {
		t.Fatal("reorder or locale discarded undo")
	}
	selected = "two"
	tt.Frame()
	if !tt.HasText("notes two") || tt.HasText("notes one") || drafts[1] != "second draft" {
		t.Fatal("host selection lost original panel")
	}
}

func TestTabsRevealStaysInsideHorizontalStrip(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		selected := "0"
		var outer ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Scroll(c).Fill().TrackScroll(&outer).Children(func() {
				ui.Box(c).Height(600)
				items := make([]tabs.TabItem, 12)
				for i := range items {
					items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
				}
				tabs.Tabs(c, &selected, items, tabs.TabsOptions{})
				ui.Box(c).Height(600)
			})
		}, 390, 300)
		tt.SetDirection(direction)
		selected = "11"
		tt.Frame()
		tt.Advance(time.Second)
		if outer.Y != 0 {
			t.Fatalf("programmatic selection scrolled the outer page: %v", outer.Y)
		}
		a, ok := tt.AccessByRole(ui.RoleTab, "Document 11")
		if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 391 {
			t.Fatalf("programmatic selection did not reveal inside the strip: %+v", a)
		}
	}
}

func TestTabsCloseActiveInactiveLastAndAdd(t *testing.T) {
	selected := "two"
	ids := []string{"one", "two", "three"}
	closed := []string{}
	next := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]tabs.TabItem, len(ids))
			for i, id := range ids {
				items[i] = tabs.TabItem{ID: id, Label: id, Closable: true}
			}
			tabs.Tabs(c, &selected, items, tabs.TabsOptions{OnClose: func(id string) {
				closed = append(closed, id)
				for i, x := range ids {
					if x == id {
						ids = append(ids[:i], ids[i+1:]...)
						break
					}
				}
			}, OnAdd: func() { next++; id := fmt.Sprintf("extra-%d", next); ids = append(ids, id); selected = id }})
			ui.Button(c, "Outside")
		})
	}, 390, 240)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("two") {
		t.Fatal("native group did not enter selected tab")
	}
	tt.Key(0, ui.KeyDelete)
	if selected != "three" || len(ids) != 2 || closed[0] != "two" || !tt.Focused("three") {
		t.Fatalf("active close fallback/focus: %q %v", selected, ids)
	}
	if err := tt.Click("关闭one"); err != nil {
		t.Fatal(err)
	}
	if selected != "three" || closed[1] != "one" || !tt.Focused("three") {
		t.Fatal("inactive close changed page")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("新增标签页") {
		t.Fatal("close buttons added unwanted Tab stops")
	}
	tt.Click("关闭three")
	if selected != "" || len(ids) != 0 || !tt.Focused("新增标签页") {
		t.Fatal("last close did not return to add")
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "extra-1" || len(ids) != 1 {
		t.Fatal("host add not reflected")
	}
}

func TestTabsDisabledMissingSelectionAndOverflow(t *testing.T) {
	for _, width := range []int{180, 390, 1440} {
		selected := "missing"
		disabled, allDisabled := false, false
		closes := 0
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Padding(12).Children(func() {
				items := make([]tabs.TabItem, 10)
				for i := range items {
					items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Page %d long label", i), Disabled: allDisabled || i == 1, Closable: true, Content: func(c *ui.Context) { ui.Text(c, fmt.Sprintf("body %d", i)) }}
				}
				tabs.Tabs(c, &selected, items, tabs.TabsOptions{MaxTabWidth: float32(width) - 24, Disabled: disabled, OnClose: func(string) { closes++ }})
			})
		}, width, 300)
		if selected != "0" {
			t.Fatal("unknown selection was not normalized")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if selected != "2" {
			t.Fatal("did not skip disabled tab")
		}
		tt.Key(0, ui.KeyEnd)
		tt.Advance(time.Second)
		a, ok := tt.AccessByRole(ui.RoleTab, "Page 9 long label")
		if selected != "9" || !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
			t.Fatalf("selected tab not scrolled into host %d: %+v", width, a)
		}
		disabled = true
		tt.Frame()
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyDelete)
		if selected != "9" || closes != 0 {
			t.Fatal("disabled component handled navigation/close")
		}
		disabled = false
		allDisabled = true
		tt.Frame()
		if selected != "" || tt.HasText("body 0") || tt.HasText("body 9") {
			t.Fatal("all-disabled tabs exposed an active page")
		}
		allDisabled = false
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyLeft)
		if selected != "2" {
			t.Fatal("RTL native navigation")
		}
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("idle tabs keep rebuilding")
		}
	}
}

func TestTabsCloseRequestPreservesHostSelectionAndCanBeDeclined(t *testing.T) {
	selected := "two"
	ids := []string{"one", "two", "three"}
	accept := false
	requests := 0
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(ids))
		for i, id := range ids {
			items[i] = tabs.TabItem{ID: id, Label: id, Closable: true}
		}
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{OnClose: func(id string) {
			requests++
			if accept {
				for i, x := range ids {
					if x == id {
						ids = append(ids[:i], ids[i+1:]...)
						break
					}
				}
				selected = "one"
			}
		}})
	}, 390, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDelete)
	if requests != 1 || selected != "two" || len(ids) != 3 {
		t.Fatal("component removed a declined page")
	}
	accept = true
	tt.Key(0, ui.KeyDelete)
	if requests != 2 || selected != "one" || len(ids) != 2 || !tt.Focused("one") {
		t.Fatal("component overwrote host-selected close destination")
	}
}

func TestTabsInactivePointerCloseKeepsEditorFocus(t *testing.T) {
	selected, draft, request := "one", "", ""
	accept := false
	items := []tabs.TabItem{
		{ID: "one", Label: "One", Content: func(c *ui.Context) {
			input.Input(c, &draft, input.InputOptions{Label: "Draft"})
		}},
		{ID: "two", Label: "Two", Closable: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{OnClose: func(id string) {
			request = id
			if accept {
				items = items[:1]
			}
		}})
	}, 390, 260)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("first")
	if err := tt.Click("关闭Two"); err != nil {
		t.Fatal(err)
	}
	if request != "two" || selected != "one" || !tt.Focused("Draft") {
		t.Fatalf("declined close interrupted active editing: request=%q, selected=%q, editor focused=%t", request, selected, tt.Focused("Draft"))
	}
	tt.Type(" second")
	if draft != "first second" {
		t.Fatalf("typing after a declined close wrote %q", draft)
	}
	accept = true
	request = ""
	if err := tt.Click("关闭Two"); err != nil {
		t.Fatal(err)
	}
	if request != "two" || len(items) != 1 || selected != "one" || !tt.Focused("Draft") {
		t.Fatalf("approved inactive close interrupted editing: request=%q, pages=%d, selected=%q, editor focused=%t", request, len(items), selected, tt.Focused("Draft"))
	}
}

func TestTabsTooltipOnlyForClippedLabelOrAttention(t *testing.T) {
	const title = "A long tab document title with useful context"
	const notice = "Plan updated"
	selected := "short"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(30).Children(func() {
			tabs.Tabs(c, &selected, []tabs.TabItem{
				{ID: "short", Label: "Overview"},
				{ID: "attention", Label: "Plan", Attention: notice},
				{ID: "long", Label: title},
			}, tabs.TabsOptions{MaxTabWidth: 110, ReduceMotion: true})
		})
	}, 390, 300)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Overview") {
		t.Fatal("keyboard entry did not focus the first tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Overview"); ok {
		t.Fatal("a fully visible tab repeated its name on focus")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Plan") {
		t.Fatal("arrow key did not move native focus")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Plan\n"+notice); !ok {
		t.Fatal("attention tooltip did not show its reason")
	}
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, title); !ok {
		t.Fatal("clipped label lost its full-title tooltip")
	}
}

func TestTabsHostRemovalRecoversLostTabOrPanelFocus(t *testing.T) {
	for _, editorFocused := range []bool{false, true} {
		t.Run(fmt.Sprint(editorFocused), func(t *testing.T) {
			selected := "active"
			var draft string
			items := []tabs.TabItem{
				{ID: "left", Label: "Left"},
				{ID: "active", Label: "Active", Content: func(c *ui.Context) {
					input.Input(c, &draft, input.InputOptions{Label: "Draft"})
				}},
				{ID: "right", Label: "Right"},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, items, tabs.TabsOptions{})
			}, 440, 240)
			if editorFocused {
				if err := tt.Click("Draft"); err != nil {
					t.Fatal(err)
				}
			} else if err := tt.Click("Active"); err != nil {
				t.Fatal(err)
			}
			items = append(items[:1], items[2:]...)
			tt.Frame()
			if selected != "right" || !tt.Focused("Right") {
				t.Fatalf("selected=%q, right focused=%v after removal", selected, tt.Focused("Right"))
			}
		})
	}
}
