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
					MaxTabWidth: width - 24,
					OnClose:     func(string) { closes++ },
				}).Disabled(disabled)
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
		if h.Stats().Frames != before || h.MotionPending() {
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
			}, tabs.Options{MaxTabWidth: 110})
		})
	}, testkit.WithSize(390, 300), testkit.WithReduceMotion(true))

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

func TestTabsSelectionWidthStableAndCloseHoverDistinct(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.Card, tabs.Line} {
		t.Run(fmt.Sprintf("width-stable/%d", variant), func(t *testing.T) {
			selected := ui.NewSignal("overview")
			items := []tabs.Item{
				{ID: "overview", Label: "Overview", Closable: true},
				{ID: "plan", Label: "Plan", Closable: true},
				{ID: "notes", Label: "Notes", Closable: true},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{Variant: variant, OnClose: func(string) {}})
				})
			}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			ovBefore := h.MustAccessByRole(ui.RoleTab, "Overview").Bounds
			planBefore := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds
			notesBefore := h.MustAccessByRole(ui.RoleTab, "Notes").Bounds

			if err := h.Click("Plan"); err != nil {
				t.Fatal(err)
			}
			h.Frame()

			ovAfter := h.MustAccessByRole(ui.RoleTab, "Overview").Bounds
			planAfter := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds
			notesAfter := h.MustAccessByRole(ui.RoleTab, "Notes").Bounds

			checkSteady := func(name string, a, b ui.Rect) {
				t.Helper()
				if dx := a.X - b.X; dx < -0.5 || dx > 0.5 {
					t.Errorf("%s X shifted on selection change: before=%.2f after=%.2f", name, a.X, b.X)
				}
				if dw := a.W - b.W; dw < -0.5 || dw > 0.5 {
					t.Errorf("%s width jumped on selection change: before=%.2f after=%.2f", name, a.W, b.W)
				}
			}
			checkSteady("Overview", ovBefore, ovAfter)
			checkSteady("Plan", planBefore, planAfter)
			checkSteady("Notes", notesBefore, notesAfter)
		})
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run("close-hover/"+string(mode), func(t *testing.T) {
			selected := ui.NewSignal("overview")
			items := []tabs.Item{
				{ID: "overview", Label: "Overview", Closable: true},
				{ID: "plan", Label: "Plan", Closable: true},
			}
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Card, OnClose: func(string) {}})
				})
			}, testkit.WithSize(520, 160), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			planTab := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds
			closeBtn := h.MustAccessByRole(ui.RoleButton, "Close Plan").Bounds

			// Hover the tab body away from the close button, then move onto the close button.
			h.MoveTo(ui.Point{X: planTab.X + 12, Y: planTab.Y + planTab.H/2})
			h.Frame()
			imgTabHover := h.Image()
			tabBg := imgTabHover.RGBAAt(int(closeBtn.X+2), int(closeBtn.Y+2))

			h.MoveTo(closeBtn.Center())
			h.Frame()
			imgCloseHover := h.Image()
			diffPixels := 0
			for y := int(closeBtn.Y); y < int(closeBtn.Y+closeBtn.H); y++ {
				for x := int(closeBtn.X); x < int(closeBtn.X+closeBtn.W); x++ {
					if imgCloseHover.RGBAAt(x, y) != imgTabHover.RGBAAt(x, y) {
						diffPixels++
					}
				}
			}
			if diffPixels == 0 {
				t.Fatalf("mode=%s hovering Close Plan painted no visual change over hovered tab fill %v", mode, tabBg)
			}
		})
	}
}

func TestTabsInheritedTypographyWideBarNoEllipsisAndStableWidth(t *testing.T) {
	measureOverview := func(t *testing.T, letterSpacing float32, maxTabW float32) (ovW, planX float32, ovAfterW, planAfterX float32, labelTruncated bool) {
		t.Helper()
		selected := ui.NewSignal("overview")
		items := []tabs.Item{
			{ID: "overview", Label: "Overview", Closable: true},
			{ID: "plan", Label: "Plan", Closable: true},
			{ID: "notes", Label: "Notes", Closable: true},
		}
		h := testkit.New(t, func() {
			box := ui.Column().Style(s.Width(s.Fill), s.Padding(16))
			if letterSpacing > 0 {
				box.Style(s.LetterSpacing(letterSpacing))
			}
			box.Children(func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant:     tabs.Card,
					MaxTabWidth: maxTabW,
					OnClose:     func(string) {},
				})
			})
		}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		ovBefore := h.MustAccessByRole(ui.RoleTab, "Overview").Bounds
		planBefore := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds

		// Measure actual letter-spaced semibold text width by hovering a non-clipped tab
		// and also checking visible label bounds against natural letter-spaced rendering.
		if err := h.Click("Plan"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		ovAfter := h.MustAccessByRole(ui.RoleTab, "Overview").Bounds
		planAfter := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds

		// Check whether a clipped-label tooltip appears when hovering Overview.
		h.MoveTo(ovAfter.Center())
		h.Advance(time.Second)
		_, clippedTip := h.AccessByRole(ui.RoleTooltip, "Overview")
		return ovBefore.W, planBefore.X, ovAfter.W, planAfter.X, clippedTip
	}

	plainW, _, plainAfterW, _, _ := measureOverview(t, 0, 0)
	spacedW, spacedPlanX, spacedAfterW, spacedPlanAfterX, spacedClipped := measureOverview(t, 3, 0)

	// Ancestor LetterSpacing(3) adds ~21 DIP across "Overview"; the tab must grow
	// to fit the inherited typography rather than locking to unspaced theme width.
	if spacedW <= plainW+10 {
		t.Fatalf("inherited LetterSpacing(3) did not widen tab beyond unspaced width: plain=%.2f spaced=%.2f", plainW, spacedW)
	}
	if spacedClipped {
		t.Fatal("wide bar with inherited LetterSpacing(3) falsely clipped Overview")
	}
	if d := spacedW - spacedAfterW; d < -0.5 || d > 0.5 {
		t.Fatalf("Overview width jumped under inherited LetterSpacing(3): before=%.2f after=%.2f", spacedW, spacedAfterW)
	}
	if d := spacedPlanX - spacedPlanAfterX; d < -0.5 || d > 0.5 {
		t.Fatalf("Plan X shifted under inherited LetterSpacing(3): before=%.2f after=%.2f", spacedPlanX, spacedPlanAfterX)
	}
	if d := plainW - plainAfterW; d < -0.5 || d > 0.5 {
		t.Fatalf("plain Overview width jumped: before=%.2f after=%.2f", plainW, plainAfterW)
	}

	// MaxTabWidth clamping must still shrink the tab when constrained.
	if _, _, _, _, clipped := measureOverview(t, 3, (plainW+spacedW)/2); !clipped {
		t.Fatal("missing tooltip for label clipped by inherited spacing")
	}
	cappedW, _, _, _, _ := measureOverview(t, 3, 96)
	if cappedW > 96.5 {
		t.Fatalf("MaxTabWidth(96) did not constrain tab with inherited LetterSpacing(3): got %.2f", cappedW)
	}

	// Ancestor font replacement and TextSystem UI-family replacement must both
	// refresh the bold width reservation without locking to the initial font.
	selected := ui.NewSignal("overview")
	fontFamily := ui.NewSignal("")
	items := []tabs.Item{
		{ID: "overview", Label: "iiiiii", Closable: true},
		{ID: "plan", Label: "Plan", Closable: true},
	}
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(16),
			s.Dynamic(func() s.Attr {
				if fam := fontFamily.Get(); fam != "" {
					return s.Font(fam)
				}
				return s.Attr{}
			}),
		).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant: tabs.Card,
				OnClose: func(string) {},
			})
		})
	}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	t.Cleanup(func() {
		ctx.TextSystem().SetUIFamily("")
		h.SetLocale("")
	})
	ctx.TextSystem().SetUIFamily("sans-serif")
	h.SetLocale("en")
	h.Frame()
	beforeFontW := h.MustAccessByRole(ui.RoleTab, "iiiiii").Bounds.W
	fontFamily.Set("monospace")
	h.Frame()
	afterAncestorFontW := h.MustAccessByRole(ui.RoleTab, "iiiiii").Bounds.W
	if afterAncestorFontW <= beforeFontW+4 {
		t.Fatalf("ancestor s.Font(monospace) did not widen narrow-glyph tab: before=%.2f after=%.2f", beforeFontW, afterAncestorFontW)
	}
	fontFamily.Set("")
	h.Frame()
	ctx.TextSystem().SetUIFamily("monospace")
	h.SetLocale("ja")
	h.Frame()
	afterSysFontW := h.MustAccessByRole(ui.RoleTab, "iiiiii").Bounds.W
	if afterSysFontW <= beforeFontW+4 {
		t.Fatalf("TextSystem.SetUIFamily(monospace) relayout did not widen narrow-glyph tab: before=%.2f after=%.2f", beforeFontW, afterSysFontW)
	}
	if err := h.Click("Plan"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	afterSelectW := h.MustAccessByRole(ui.RoleTab, "iiiiii").Bounds.W
	if d := afterSysFontW - afterSelectW; d < -0.5 || d > 0.5 {
		t.Fatalf("monospace tab width jumped on selection change: before=%.2f after=%.2f", afterSysFontW, afterSelectW)
	}
}
