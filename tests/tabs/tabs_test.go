package tabs_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsNativeSelectionAndCloseIsolation(t *testing.T) {
	selected := ui.NewSignal("one")
	ids := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	closed := ""

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := ids.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				id := id
				items[i] = tabs.Item{
					ID:       id,
					Label:    id,
					Disabled: id == "two",
					Closable: true,
					Content:  func() { ui.Text("panel " + id) },
				}
			}
			return items
		}, tabs.Options{
			OnClose: func(id string) { closed = id },
		})
	}, testkit.WithSize(390, 300))

	if selected.Peek() != "one" {
		t.Fatal(selected.Peek())
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("one") {
		t.Fatal("Tab entry")
	}
	h.Key(0, ui.KeyRight)
	if selected.Peek() != "three" || !h.Focused("three") {
		t.Fatalf("native arrow: %q", selected.Peek())
	}
	h.Key(0, ui.KeyHome)
	if selected.Peek() != "one" {
		t.Fatal("Home")
	}
	if err := h.Click("关闭three"); err != nil {
		t.Fatal(err)
	}
	if closed != "three" || selected.Peek() != "one" {
		t.Fatalf("close selected inactive tab: %q %q", closed, selected.Peek())
	}
	selected.Set("three")
	h.Frame()
	if !h.HasText("panel three") || h.HasText("panel one") {
		t.Fatal("host selection")
	}
	if !h.Focused("one") {
		t.Fatal("host selection moved keyboard focus")
	}
}

func TestTabsKeepNativeDraftUndoAcrossSwitchReorderAndLocale(t *testing.T) {
	selected := ui.NewSignal("one")
	order := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	drafts := [3]*ui.Signal[string]{
		ui.NewSignal(""),
		ui.NewSignal(""),
		ui.NewSignal(""),
	}
	panels := map[string]func(){
		"one":   func() { input.Input(drafts[0], input.Options{Label: prop.Str("notes one")}) },
		"two":   func() { input.Input(drafts[1], input.Options{Label: prop.Str("notes two")}) },
		"three": func() { input.Input(drafts[2], input.Options{Label: prop.Str("notes three")}) },
	}
	notice := ui.NewSignal("")
	renamed := ui.NewSignal(false)

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			curOrder := order.Get()
			curNotice := notice.Get()
			curRenamed := renamed.Get()
			items := make([]tabs.Item, len(curOrder))
			for i, id := range curOrder {
				label := id
				if curRenamed {
					label = "renamed " + id
				}
				items[i] = tabs.Item{
					ID:      id,
					Label:   label,
					Content: panels[id],
				}
				if id == "two" {
					items[i].Attention = curNotice
				}
			}
			return items
		}, tabs.Options{})
	}, testkit.WithSize(390, 260))

	if err := h.Click("notes one"); err != nil {
		t.Fatal(err)
	}
	h.Type("first draft")
	if err := h.Click("two"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("notes two"); err != nil {
		t.Fatal(err)
	}
	h.Type("second draft")
	_ = h.Click("one")
	_ = h.Click("notes one")
	h.Key(ui.Ctrl, ui.KeyZ)
	if drafts[0].Peek() != "" || drafts[1].Peek() != "second draft" {
		t.Fatalf("switch discarded native undo: %q %q", drafts[0].Peek(), drafts[1].Peek())
	}
	h.Type("retained")
	notice.Set("Plan updated")
	h.Frame()
	if selected.Peek() != "one" || !h.Focused("notes one") {
		t.Fatal("attention stole selection/focus")
	}
	a, ok := h.AccessByRole(ui.RoleTab, "two")
	if !ok || !strings.Contains(a.Description, "Plan updated") || a.Selected {
		t.Fatalf("attention metadata or selection: ok=%t tab=%+v", ok, a)
	}
	order.Set([]string{"three", "two", "one"})
	renamed.Set(true)
	h.Frame()
	h.SetLocale("en")
	if selected.Peek() != "one" || drafts[0].Peek() != "retained" || !h.Focused("notes one") {
		t.Fatal("reorder/rename/locale replaced original editor")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if drafts[0].Peek() != "" {
		t.Fatal("reorder or locale discarded undo")
	}
	selected.Set("two")
	h.Frame()
	if !h.HasText("notes two") || h.HasText("notes one") || drafts[1].Peek() != "second draft" {
		t.Fatal("host selection lost original panel")
	}
}

func TestTabsRevealStaysInsideHorizontalStrip(t *testing.T) {
	items := make([]tabs.Item, 12)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, tc := range []struct {
			width, top float32
			initial    string
		}{
			{390, 600, "0"},
			{390, 600, "11"},
			{300, 600, "0"},
			{540, 30, "0"},
		} {
			t.Run(fmt.Sprintf("%s/%g/start=%s", direction, tc.width, tc.initial), func(t *testing.T) {
				selected := ui.NewSignal(tc.initial)
				outer := ui.NewScrollState()
				h := testkit.New(t, func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer).Children(func() {
						ui.Box().Style(s.Height(tc.top))
						tabs.Tabs(selected, items, tabs.Options{})
						ui.Box().Style(s.Height(600))
					})
				}, testkit.WithSize(tc.width, 300))
				h.SetDirection(direction)

				// Check the first reveal and both edges once the controls have settled.
				for _, id := range []string{"11", "0", "11"} {
					selected.Set(id)
					h.Frame()
					label := "Document " + id
					if box := h.MustFind(label); box.W <= 0 || box.X < 0 || box.X+box.W > tc.width {
						t.Fatalf("%s outside the strip on selection: %+v", label, box)
					}
					h.Frame()
					assertRevealedTab(t, h, label, tc.width)
					h.Advance(time.Second)
					if y := ui.Untrack(outer.Y); y != 0 {
						t.Fatalf("programmatic selection scrolled the outer page: %v", y)
					}
					assertRevealedTab(t, h, label, tc.width)
				}
			})
		}
	}
}

func assertRevealedTab(t *testing.T, h *testkit.Harness, label string, width float32) {
	t.Helper()
	// Accessibility bounds are clipped to zero when the outer page hides
	// the strip. Find reports the full box even then.
	tab := h.MustFind(label)
	if !h.MustAccessByRole(ui.RoleTab, label).Selected {
		t.Fatalf("%s is not selected", label)
	}
	left := h.MustFind("向前浏览标签页")
	right := h.MustFind("向后浏览标签页")
	if left.X > right.X {
		left, right = right, left
	}
	start := max(float32(0), left.X+left.W+theme.SpaceMicro)
	end := min(width, right.X-theme.SpaceMicro)
	if tab.W <= 0 || tab.X < start || tab.X+tab.W > end {
		t.Fatalf("%s bounds %+v outside horizontal viewport [%g, %g]", label, tab, start, end)
	}
}

func TestTabsCloseActiveInactiveLastAndAdd(t *testing.T) {
	selected := ui.NewSignal("two")
	ids := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	closed := []string{}
	next := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := ids.Get()
				items := make([]tabs.Item, len(cur))
				for i, id := range cur {
					items[i] = tabs.Item{ID: id, Label: id, Closable: true}
				}
				return items
			}, tabs.Options{
				OnClose: func(id string) {
					closed = append(closed, id)
					cur := slices.Clone(ids.Peek())
					for i, x := range cur {
						if x == id {
							cur = append(cur[:i], cur[i+1:]...)
							break
						}
					}
					ids.Set(cur)
				},
				OnAdd: func() {
					next++
					id := fmt.Sprintf("extra-%d", next)
					ids.Set(append(slices.Clone(ids.Peek()), id))
					selected.Set(id)
				},
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(390, 240))

	h.Key(0, ui.KeyTab)
	if !h.Focused("two") {
		t.Fatal("native group did not enter selected tab")
	}
	h.Key(0, ui.KeyDelete)
	if selected.Peek() != "three" || len(ids.Peek()) != 2 || closed[0] != "two" || !h.Focused("three") {
		t.Fatalf("active close fallback/focus: %q %v focused=%t", selected.Peek(), ids.Peek(), h.Focused("three"))
	}
	if err := h.Click("关闭one"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "three" || closed[1] != "one" || !h.Focused("three") {
		t.Fatal("inactive close changed page")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("新增标签页") {
		t.Fatal("close buttons added unwanted Tab stops")
	}
	_ = h.Click("关闭three")
	if selected.Peek() != "" || len(ids.Peek()) != 0 || !h.Focused("新增标签页") {
		t.Fatalf("last close did not return to add: selected=%q len=%d focused=%t", selected.Peek(), len(ids.Peek()), h.Focused("新增标签页"))
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "extra-1" || len(ids.Peek()) != 1 {
		t.Fatal("host add not reflected")
	}
}

func TestTabsDisabledMissingSelectionAndOverflow(t *testing.T) {
	for _, width := range []float32{180, 390, 1440} {
		selected := ui.NewSignal("missing")
		disabled := ui.NewSignal(false)
		allDisabled := ui.NewSignal(false)
		closes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				tabs.Tabs(selected, func() []tabs.Item {
					allDis := allDisabled.Get()
					items := make([]tabs.Item, 10)
					for i := range items {
						i := i
						items[i] = tabs.Item{
							ID:       fmt.Sprint(i),
							Label:    fmt.Sprintf("Page %d long label", i),
							Disabled: allDis || i == 1,
							Closable: true,
							Content:  func() { ui.Text(fmt.Sprintf("body %d", i)) },
						}
					}
					return items
				}, tabs.Options{
					MaxTabWidth:  width - 24,
					DisabledFunc: disabled.Get,
					OnClose:      func(string) { closes++ },
				})
			})
		}, testkit.WithSize(width, 300))

		if selected.Peek() != "0" {
			t.Fatalf("unknown selection was not normalized: got %q", selected.Peek())
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyRight)
		if selected.Peek() != "2" {
			t.Fatal("did not skip disabled tab")
		}
		h.Key(0, ui.KeyEnd)
		h.Advance(time.Second)
		a, ok := h.AccessByRole(ui.RoleTab, "Page 9 long label")
		if selected.Peek() != "9" || !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
			t.Fatalf("selected tab not scrolled into host %v: %+v", width, a)
		}
		disabled.Set(true)
		h.Frame()
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyDelete)
		if selected.Peek() != "9" || closes != 0 {
			t.Fatal("disabled component handled navigation/close")
		}
		disabled.Set(false)
		allDisabled.Set(true)
		h.Frame()
		if selected.Peek() != "" || h.HasText("body 0") || h.HasText("body 9") {
			t.Fatal("all-disabled tabs exposed an active page")
		}
		allDisabled.Set(false)
		h.Frame()
		h.SetDirection(ui.RightToLeft)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyLeft)
		if selected.Peek() != "2" {
			t.Fatalf("RTL native navigation: got %q, want 2", selected.Peek())
		}
		h.Advance(time.Second)
		before := h.Stats().Frames
		h.Advance(time.Second)
		if h.Stats().Frames != before || framePending(h) {
			t.Fatal("idle tabs keep rebuilding")
		}
	}
}

func TestTabsCloseRequestPreservesHostSelectionAndCanBeDeclined(t *testing.T) {
	selected := ui.NewSignal("two")
	ids := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	accept := false
	requests := 0

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := ids.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{ID: id, Label: id, Closable: true}
			}
			return items
		}, tabs.Options{
			OnClose: func(id string) {
				requests++
				if accept {
					cur := slices.Clone(ids.Peek())
					for i, x := range cur {
						if x == id {
							cur = append(cur[:i], cur[i+1:]...)
							break
						}
					}
					ids.Set(cur)
					selected.Set("one")
				}
			},
		})
	}, testkit.WithSize(390, 200))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDelete)
	if requests != 1 || selected.Peek() != "two" || len(ids.Peek()) != 3 {
		t.Fatal("component removed a declined page")
	}
	accept = true
	h.Key(0, ui.KeyDelete)
	if requests != 2 || selected.Peek() != "one" || len(ids.Peek()) != 2 || !h.Focused("one") {
		t.Fatalf("component overwrote host-selected close destination: req=%d sel=%q len=%d foc=%t", requests, selected.Peek(), len(ids.Peek()), h.Focused("one"))
	}
}

func TestTabsInactivePointerCloseKeepsEditorFocus(t *testing.T) {
	selected := ui.NewSignal("one")
	draft := ui.NewSignal("")
	request := ""
	accept := false
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "one", Label: "One", Content: func() {
			input.Input(draft, input.Options{Label: prop.Str("Draft")})
		}},
		{ID: "two", Label: "Two", Closable: true},
	}, nil)

	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			OnClose: func(id string) {
				request = id
				if accept {
					items.Set(slices.Clone(items.Peek()[:1]))
				}
			},
		})
	}, testkit.WithSize(390, 260))

	if err := h.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	h.Type("first")
	if err := h.Click("关闭Two"); err != nil {
		t.Fatal(err)
	}
	if request != "two" || selected.Peek() != "one" || !h.Focused("Draft") {
		t.Fatalf("declined close interrupted active editing: request=%q, selected=%q, editor focused=%t", request, selected.Peek(), h.Focused("Draft"))
	}
	h.Type(" second")
	if draft.Peek() != "first second" {
		t.Fatalf("typing after a declined close wrote %q", draft.Peek())
	}
	accept = true
	request = ""
	if err := h.Click("关闭Two"); err != nil {
		t.Fatal(err)
	}
	if request != "two" || len(items.Peek()) != 1 || selected.Peek() != "one" || !h.Focused("Draft") {
		t.Fatalf("approved inactive close interrupted editing: request=%q, pages=%d, selected=%q, editor focused=%t", request, len(items.Peek()), selected.Peek(), h.Focused("Draft"))
	}
}

func TestTabsTooltipOnlyForClippedLabelOrAttention(t *testing.T) {
	const title = "A long tab document title with useful context"
	const notice = "Plan updated"
	selected := ui.NewSignal("short")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30)).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "short", Label: "Overview"},
				{ID: "attention", Label: "Plan", Attention: notice},
				{ID: "long", Label: title},
			}, tabs.Options{MaxTabWidth: 110, ReduceMotion: true})
		})
	}, testkit.WithSize(390, 300))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Overview") {
		t.Fatal("keyboard entry did not focus the first tab")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Overview"); ok {
		t.Fatal("a fully visible tab repeated its name on focus")
	}
	h.Key(0, ui.KeyRight)
	if !h.Focused("Plan") {
		t.Fatal("arrow key did not move native focus")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Plan\n"+notice); !ok {
		t.Fatal("attention tooltip did not show its reason")
	}
	h.Key(0, ui.KeyRight)
	if _, ok := h.AccessByRole(ui.RoleTooltip, title); !ok {
		t.Fatal("clipped label lost its full-title tooltip")
	}
}

func TestTabsHostRemovalRecoversLostTabOrPanelFocus(t *testing.T) {
	for _, editorFocused := range []bool{false, true} {
		t.Run(fmt.Sprint(editorFocused), func(t *testing.T) {
			selected := ui.NewSignal("active")
			draft := ui.NewSignal("")
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "left", Label: "Left"},
				{ID: "active", Label: "Active", Content: func() {
					input.Input(draft, input.Options{Label: prop.Str("Draft")})
				}},
				{ID: "right", Label: "Right"},
			}, nil)

			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{})
			}, testkit.WithSize(440, 240))

			if editorFocused {
				if err := h.Click("Draft"); err != nil {
					t.Fatal(err)
				}
			} else if err := h.Click("Active"); err != nil {
				t.Fatal(err)
			}
			cur := slices.Clone(items.Peek())
			items.Set(append(cur[:1], cur[2:]...))
			h.Frame()
			if selected.Peek() != "right" || !h.Focused("Right") {
				t.Fatalf("selected=%q, right focused=%v after removal", selected.Peek(), h.Focused("Right"))
			}
		})
	}
}
