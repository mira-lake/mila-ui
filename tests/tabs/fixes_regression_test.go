package tabs_test

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsScrollNarrowCloseDoesNotCoverIcon(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		dirName := "LTR"
		if dir == ui.RightToLeft {
			dirName = "RTL"
		}
		t.Run("auto_cap/"+dirName, func(t *testing.T) {
			selected := ui.NewSignal("a")
			var selectedIDs, closedIDs []string
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Very Long Document Alpha Title", Icon: icons.FileText(), Closable: true},
					{ID: "b", Label: "Very Long Document Beta Title", Icon: icons.FileText(), Closable: true},
				}, tabs.Options{
					Variant:  tabs.Line,
					Overflow: tabs.TabOverflowScroll,
					Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
					OnAdd:    func() {},
					OnSelect: func(id string) { selectedIDs = append(selectedIDs, id) },
					OnClose:  func(id string) { closedIDs = append(closedIDs, id) },
				})
			}, testkit.WithSize(180, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SetDirection(dir)
			h.SettleFrames(4)

			bTab := h.MustAccessByRole(ui.RoleTab, "Very Long Document Beta Title")
			if bTab.Bounds.W <= 0 {
				t.Fatalf("tab B has zero width: %+v", bTab.Bounds)
			}
			clickX := bTab.Bounds.X + min(float32(19), bTab.Bounds.W*0.5)
			if dir == ui.RightToLeft {
				clickX = bTab.Bounds.X + bTab.Bounds.W - min(float32(19), bTab.Bounds.W*0.5)
			}
			h.ClickAt(pt(clickX, bTab.Bounds.Y+bTab.Bounds.H*0.5))
			h.Frame()

			if len(closedIDs) != 0 {
				t.Fatalf("clicking tab B icon area triggered OnClose: closed=%v selected=%v", closedIDs, selectedIDs)
			}
			if selected.Peek() != "b" || !slices.Equal(selectedIDs, []string{"b"}) {
				t.Fatalf("clicking tab B icon area did not select B: selected=%q events=%v", selected.Peek(), selectedIDs)
			}
		})

		t.Run("explicit_small_max_width/"+dirName, func(t *testing.T) {
			for _, maxW := range []float32{40, 50} {
				selected := ui.NewSignal("a")
				var closedIDs []string
				h := testkit.New(t, func() {
					tabs.Tabs(selected, []tabs.Item{
						{ID: "a", Label: "Document Alpha Extended", Icon: icons.FileText(), Closable: true},
						{ID: "b", Label: "Document Beta Extended", Icon: icons.FileText(), Closable: true},
					}, tabs.Options{
						Variant:     tabs.Deck,
						Overflow:    tabs.TabOverflowScroll,
						MaxTabWidth: maxW,
						OnClose:     func(id string) { closedIDs = append(closedIDs, id) },
					})
				}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SetDirection(dir)
				h.SettleFrames(3)

				bTab := h.MustAccessByRole(ui.RoleTab, "Document Beta Extended")
				h.ClickAt(bTab.Bounds.Center())
				h.Frame()
				if len(closedIDs) != 0 || selected.Peek() != "b" {
					t.Fatalf("maxW=%v %s: clicking inactive B failed: selected=%q closed=%v", maxW, dirName, selected.Peek(), closedIDs)
				}
				if maxW == 50 {
					// Active tab at 50 DIP retains a mini close button separated from its icon.
					aTab := h.MustAccessByRole(ui.RoleTab, "Document Beta Extended")
					closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close Document Beta Extended")
					if !ok {
						t.Fatalf("maxW=50 %s: expected active close button", dirName)
					}
					// Leading icon area must lie outside the close button rect.
					iconX := aTab.Bounds.X + 11
					if dir == ui.RightToLeft {
						iconX = aTab.Bounds.X + aTab.Bounds.W - 11
					}
					if closeBtn.Bounds.Contains(pt(iconX, aTab.Bounds.Y+aTab.Bounds.H*0.5)) {
						t.Fatalf("maxW=50 %s: active close button %+v overlaps icon at x=%.1f", dirName, closeBtn.Bounds, iconX)
					}
				}
			}
		})
	}
}

func TestTabsScrollNarrowHidesPagingArrowsInsteadOfZeroViewport(t *testing.T) {
	for _, tc := range []struct {
		name    string
		width   float32
		compact bool
		search  bool
		add     bool
	}{
		{"bare_64", 64, false, false, false},
		{"chrome_140", 140, false, true, true},
		{"compact_72", 72, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			opts := tabs.Options{
				Variant:  tabs.Line,
				Overflow: tabs.TabOverflowScroll,
				Compact:  tc.compact,
			}
			if tc.search {
				opts.Search = &tabs.TabSearchOptions{Label: prop.Str("Search tabs")}
			}
			if tc.add {
				opts.OnAdd = func() {}
			}
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Very Long Tab Title Alpha"},
					{ID: "b", Label: "Very Long Tab Title Beta"},
				}, opts)
			}, testkit.WithSize(tc.width, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)

			if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
				t.Fatalf("%s: paging arrows should hide instead of crushing viewport to zero width", tc.name)
			}
			aTab := h.MustAccessByRole(ui.RoleTab, "Very Long Tab Title Alpha")
			if aTab.Offscreen || aTab.Bounds.W <= 0 {
				t.Fatalf("%s: tab viewport collapsed to zero width: tab=%+v", tc.name, aTab)
			}
			// Keyboard navigation and reveal remain operational without paging buttons.
			for range 4 {
				h.Key(0, ui.KeyTab)
				if h.Focused("Very Long Tab Title Alpha") {
					break
				}
			}
			if !h.Focused("Very Long Tab Title Alpha") {
				t.Fatalf("%s: could not Tab to first tab without arrows", tc.name)
			}
			h.Key(0, ui.KeyRight)
			h.Advance(200 * time.Millisecond)
			if selected.Peek() != "b" {
				t.Fatalf("%s: keyboard right failed without arrows: selected=%q", tc.name, selected.Peek())
			}
			bTab := h.MustAccessByRole(ui.RoleTab, "Very Long Tab Title Beta")
			if bTab.Offscreen {
				t.Fatalf("%s: keyboard-revealed tab Beta remained offscreen: %+v", tc.name, bTab)
			}
			assertNoIdleFrames(t, h)
		})
	}

	t.Run("boundary_widths_no_oscillation", func(t *testing.T) {
		for _, w := range []float32{95, 96, 97} {
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Very Long Tab Title Alpha"},
					{ID: "b", Label: "Very Long Tab Title Beta"},
					{ID: "c", Label: "Very Long Tab Title Gamma"},
					{ID: "d", Label: "Very Long Tab Title Delta"},
				}, tabs.Options{Variant: tabs.Line, Overflow: tabs.TabOverflowScroll})
			}, testkit.WithSize(w, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(time.Second)
			assertNoIdleFrames(t, h)
			_, hasLater := h.AccessByRole(ui.RoleButton, "Scroll to later tabs")
			wantArrows := w >= 96
			if hasLater != wantArrows {
				t.Fatalf("width=%v: hasArrows=%t, want %t", w, hasLater, wantArrows)
			}
		}
	})
}

func TestTabsScrollEmptyTrailingReservesGapInOverflowBudget(t *testing.T) {
	items := []tabs.Item{
		{ID: "a", Label: "Very Long Tab Title Alpha Enough To Cap"},
		{ID: "b", Label: "Very Long Tab Title Beta Enough To Cap"},
	}
	// With MaxTabWidth=100, two tabs + 4 DIP gap = 204 DIP list width.
	// In a 206 DIP bar, an empty Trailing row still adds a 4 DIP gap, leaving 202 DIP viewport.
	t.Run("empty_trailing_triggers_arrows", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:     tabs.Line,
				Overflow:    tabs.TabOverflowScroll,
				MaxTabWidth: 100,
				Trailing:    func() {},
			})
		}, testkit.WithSize(206, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(4)
		if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); !ok {
			t.Fatal("empty trailing slot gap (4 DIP) was omitted from overflow navigation budget")
		}
	})

	t.Run("nil_trailing_fits_without_arrows", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:     tabs.Line,
				Overflow:    tabs.TabOverflowScroll,
				MaxTabWidth: 100,
			})
		}, testkit.WithSize(206, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(4)
		if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
			t.Fatal("nil trailing should not reserve trailing gap")
		}
	})
}

func TestTabsPluckedUnselectedDragReturnRestoresHoverOnMove(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := appearance.Tokens()
	host := tok.Surface.Canvas
	hostRGBA := tabPixel(host)
	seamRGBA := tabPixel(theme.Composite(tok.Border.Subtle, host))

	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Architecture Overview Notes"},
			}, tabs.Options{
				Variant:   tabs.Plucked,
				OnReorder: func(string, int) {},
			})
		})
	}, testkit.WithSize(520, 160), testkit.WithMode(theme.AppearanceLight))
	h.Advance(30 * time.Millisecond)

	bTab := h.MustAccessByRole(ui.RoleTab, "Architecture Overview Notes")
	cx, cy := bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.5
	restY := int(bTab.Bounds.Y + bTab.Bounds.H)

	// Press unselected B, drag 6 DIP (lifting), then release back inside B's home slot.
	h.Press(pt(cx, cy), 0)
	h.MoveTo(pt(cx+6, cy))
	h.Frame()
	h.Release(pt(cx+6, cy))
	h.Advance(250 * time.Millisecond)

	// Moving further inside B without leaving must restore hover string feedback.
	h.MoveTo(pt(cx+12, cy))
	h.Advance(40 * time.Millisecond)
	img := h.Image()
	if countStringPixelsInBand(img, int(bTab.Bounds.X)+14, int(bTab.Bounds.X+bTab.Bounds.W)-14, restY-2, restY+4, restY, hostRGBA, seamRGBA) == 0 {
		t.Fatal("moving pointer inside unselected Plucked tab after return-to-origin drag did not restore hover feedback")
	}
}

func TestTabsHorizontalScrollNotCountedInDragThresholdAndReprojectsLiftedDrag(t *testing.T) {
	makeItems := func() []tabs.Item {
		out := make([]tabs.Item, 12)
		for i := range out {
			out[i] = tabs.Item{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Tab %02d", i)}
		}
		return out
	}

	t.Run("scroll_before_threshold_does_not_trigger_reorder", func(t *testing.T) {
		selected := ui.NewSignal("t0")
		reorders := 0
		h := testkit.New(t, func() {
			tabs.Tabs(selected, makeItems(), tabs.Options{
				Variant:   tabs.Deck,
				OnReorder: func(string, int) { reorders++ },
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		t2 := h.MustAccessByRole(ui.RoleTab, "Tab 02")
		cx, cy := t2.Bounds.Center().X, t2.Bounds.Center().Y
		h.Press(pt(cx, cy), 0)
		// Scroll horizontally while holding without moving pointer past threshold.
		h.Scroll(pt(cx, cy), 140, 0)
		h.Frame()
		// Move pointer by only 1 DIP (< 5 DIP drag threshold) and release.
		h.MoveTo(pt(cx+1, cy))
		h.Release(pt(cx+1, cy))
		h.Frame()

		if reorders != 0 {
			t.Fatalf("horizontal scroll counted toward drag threshold and emitted %d reorders", reorders)
		}
	})

	t.Run("scroll_while_lifted_reprojects_card_to_match_drop_slot", func(t *testing.T) {
		selected := ui.NewSignal("t0")
		order := ui.NewSignalFunc([]string{"t0", "t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t10", "t11"}, slices.Equal)
		var committedTo = -1
		h := testkit.New(t, func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := order.Get()
				out := make([]tabs.Item, len(cur))
				for i, id := range cur {
					out[i] = tabs.Item{ID: id, Label: "Tab " + id}
				}
				return out
			}, tabs.Options{
				Variant: tabs.Deck,
				OnReorder: func(id string, to int) {
					committedTo = to
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), to))
				},
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		t1 := h.MustAccessByRole(ui.RoleTab, "Tab t1")
		cx, cy := t1.Bounds.Center().X, t1.Bounds.Center().Y
		// Lift t1 in the middle of the viewport (outside edge auto-scroll zone).
		h.Press(pt(cx, cy), 0)
		h.MoveTo(pt(cx+10, cy))
		h.Frame()
		liftedBefore := h.MustAccessByRole(ui.RoleTab, "Tab t1").Bounds

		// Scroll horizontally while pointer stays stationary in the middle of the viewport.
		h.Scroll(pt(cx+10, cy), 140, 0)
		h.Frame()
		h.Frame()
		liftedAfter := h.MustAccessByRole(ui.RoleTab, "Tab t1").Bounds

		// The lifted card must stay under the stationary pointer (not scroll 140 DIP away).
		if dx := math.Abs(float64(liftedAfter.X - liftedBefore.X)); dx > 12 {
			t.Fatalf("lifted tab drifted away on horizontal scroll: before=%.1f after=%.1f (dx=%.1f)", liftedBefore.X, liftedAfter.X, dx)
		}

		h.Release(pt(cx+10, cy))
		h.Frame()
		if committedTo <= 1 {
			t.Fatalf("expected drop after forward horizontal scroll to advance slot, got to=%d", committedTo)
		}
	})
}

func TestTabsSecondaryCaptureStealClearsDragPressAndAllowsEnter(t *testing.T) {
	t.Run("outside_middle_press_clears_lifted_drag_and_restores_keyboard_nav", func(t *testing.T) {
		selected := ui.NewSignal("a")
		reorders := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Tab A"},
					{ID: "b", Label: "Tab B"},
					{ID: "c", Label: "Tab C"},
				}, tabs.Options{
					Variant:   tabs.Deck,
					OnReorder: func(string, int) { reorders++ },
				})
				button.Button("Outside Button", button.Options{})
			})
		}, testkit.WithSize(480, 220), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		bx, by, bRest := tabCenter(t, h, "Tab B")
		cx, _, _ := tabCenter(t, h, "Tab C")
		outBtn := h.MustAccessByRole(ui.RoleButton, "Outside Button")

		// Primary press B and drag past threshold to lift.
		h.PressButton(pt(bx, by), 0, 1)
		h.MoveTo(pt(cx, by))
		h.Frame()
		// Move to outside button and middle-click, releasing middle then primary.
		h.MoveTo(outBtn.Bounds.Center())
		h.PressButton(outBtn.Bounds.Center(), 2, 1)
		h.ReleaseButton(outBtn.Bounds.Center(), 2)
		h.ReleaseButton(outBtn.Bounds.Center(), 0)
		h.MoveTo(pt(4, 4))
		h.Frame()

		_, _, bAfter := tabCenter(t, h, "Tab B")
		if dx := math.Abs(float64(bAfter.X - bRest.X)); dx > 1 {
			t.Fatalf("Tab B remained stuck at dragged offset after outside middle steal: rest=%.1f after=%.1f", bRest.X, bAfter.X)
		}
		if reorders != 0 {
			t.Fatalf("unexpected reorder after capture steal: %d", reorders)
		}
		// Focus is still on Tab B; arrow keys must not be swallowed by stale lifted drag.
		h.Key(0, ui.KeyRight)
		h.Frame()
		if selected.Peek() != "c" {
			t.Fatalf("keyboard right swallowed after outside middle capture steal: selected=%q", selected.Peek())
		}
	})

	t.Run("inside_sibling_middle_press_before_lift_allows_subsequent_enter", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Tab A"},
				{ID: "b", Label: "Tab B"},
				{ID: "c", Label: "Tab C"},
			}, tabs.Options{
				Variant:   tabs.Deck,
				OnReorder: func(string, int) {},
			})
		}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		bx, by, _ := tabCenter(t, h, "Tab B")
		cx, cy, _ := tabCenter(t, h, "Tab C")
		// Hold primary on B without lifting, press middle on C, release middle then primary.
		h.PressButton(pt(bx, by), 0, 1)
		h.PressButton(pt(cx, cy), 2, 1)
		h.ReleaseButton(pt(cx, cy), 2)
		h.ReleaseButton(pt(cx, cy), 0)
		h.Frame()

		if !h.Focused("Tab B") {
			t.Fatal("expected focus to remain on Tab B after middle click on C")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if selected.Peek() != "b" {
			t.Fatalf("Enter on focused Tab B was permanently suppressed after sibling middle steal: selected=%q", selected.Peek())
		}
	})

	t.Run("non_reorderable_outside_middle_press_clears_pressed_state", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Tab A"},
					{ID: "b", Label: "Tab B"},
				}, tabs.Options{Variant: tabs.Line})
				button.Button("Outside Button", button.Options{})
			})
		}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		bTab := h.MustAccessByRole(ui.RoleTab, "Tab B")
		outBtn := h.MustAccessByRole(ui.RoleButton, "Outside Button")
		// Sample resting interior pixel (clear of focus ring) before press.
		samplePt := pt(bTab.Bounds.X+bTab.Bounds.W-6, bTab.Bounds.Center().Y)
		restPx := h.Image().RGBAAt(int(samplePt.X), int(samplePt.Y))

		h.PressButton(bTab.Bounds.Center(), 0, 1)
		h.Frame()
		pressedPx := h.Image().RGBAAt(int(samplePt.X), int(samplePt.Y))
		if pressedPx == restPx {
			t.Fatal("precondition failed: pressing Tab B did not change its surface pixel")
		}
		h.MoveTo(outBtn.Bounds.Center())
		h.PressButton(outBtn.Bounds.Center(), 2, 1)
		h.ReleaseButton(outBtn.Bounds.Center(), 2)
		h.ReleaseButton(outBtn.Bounds.Center(), 0)
		h.MoveTo(pt(4, 4))
		h.Frame()

		// Sample immediately BEFORE clicking Outside Button so capture-steal itself is proven to clear press.
		afterPx := h.Image().RGBAAt(int(samplePt.X), int(samplePt.Y))
		if afterPx != restPx {
			t.Fatalf("non-reorderable Tab B retained pressed visual state after capture steal: got %v, want rest %v (pressed %v)", afterPx, restPx, pressedPx)
		}
	})

	t.Run("escape_while_holding_waits_for_release_then_allows_enter", func(t *testing.T) {
		selected := ui.NewSignal("a")
		reorders := 0
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Tab A"},
				{ID: "b", Label: "Tab B"},
				{ID: "c", Label: "Tab C"},
			}, tabs.Options{
				Variant:   tabs.Deck,
				OnReorder: func(string, int) { reorders++ },
			})
		}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		bStart := h.MustAccessByRole(ui.RoleTab, "Tab B")
		bx, by := bStart.Bounds.Center().X, bStart.Bounds.Center().Y
		cx, _, _ := tabCenter(t, h, "Tab C")
		h.PressButton(pt(bx, by), 0, 1)
		h.MoveTo(pt(cx, by))
		h.Frame()
		bLifted := h.MustAccessByRole(ui.RoleTab, "Tab B")
		if math.Abs(float64(bLifted.Bounds.X-bStart.Bounds.X)) < 10 {
			t.Fatalf("precondition failed: Tab B did not lift and displace during drag (start=%.1f now=%.1f)", bStart.Bounds.X, bLifted.Bounds.X)
		}
		h.Key(0, ui.KeyEscape)
		h.Frame()
		// Moving while still holding after Escape must not re-lift or commit.
		h.MoveTo(pt(cx+10, by))
		h.ReleaseButton(pt(cx+10, by), 0)
		h.Frame()
		if reorders != 0 || selected.Peek() != "a" {
			t.Fatalf("Escape cancel leaked reorder=%d or selection=%q", reorders, selected.Peek())
		}
		if !h.Focused("Tab B") {
			t.Fatal("expected Tab B to remain focused after Escape-canceled drag release")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if selected.Peek() != "b" {
			t.Fatalf("Enter after Escape-canceled release did not select Tab B: selected=%q", selected.Peek())
		}
	})
}

func TestTabsPluckedSelectedNeighborUnderlineFollowsDragDisplacement(t *testing.T) {
	accent := s.RGB(210, 40, 80)
	wantRGBA := tabPixel(accent)

	for _, reduceMotion := range []bool{true, false} {
		name := "normal"
		if reduceMotion {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("b")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha Tab"},
					{ID: "b", Label: "Beta Tab"},
					{ID: "c", Label: "Gamma Tab"},
				}, tabs.Options{
					Variant:   tabs.Plucked,
					Accent:    accent,
					OnReorder: func(string, int) {},
				})
			}, testkit.WithSize(520, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduceMotion))
			h.Advance(40 * time.Millisecond)

			ax, ay, _ := tabCenter(t, h, "Alpha Tab")
			_, _, bBefore := tabCenter(t, h, "Beta Tab")
			cx, _, cBefore := tabCenter(t, h, "Gamma Tab")
			restY := int(bBefore.Y + bBefore.H)

			// Drag A from the left past selected B to C and keep holding.
			h.Press(pt(ax, ay), 0)
			h.MoveTo(pt(cBefore.X+cBefore.W-8, ay))
			if reduceMotion {
				h.Frame()
			} else {
				h.Advance(350 * time.Millisecond)
			}

			_, _, bMoved := tabCenter(t, h, "Beta Tab")
			if bMoved.X >= bBefore.X-20 {
				t.Fatalf("selected neighbor B did not displace left during drag: before=%.1f moved=%.1f (cx=%.1f)", bBefore.X, bMoved.X, cx)
			}
			img := h.Image()
			movedCenterX := int(bMoved.X + bMoved.W/2)
			if !hasColorNearY(img, movedCenterX, restY-1, restY+1, wantRGBA) {
				t.Fatalf("Plucked underline missing under displaced selected neighbor B at x=%d (beforeX=%.1f movedX=%.1f)", movedCenterX, bBefore.X, bMoved.X)
			}
		})
	}
}

func TestTabsAttentionNotDuplicatedInAccessibleDescription(t *testing.T) {
	for _, overflow := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		modeName := "scroll"
		if overflow == tabs.TabOverflowCompress {
			modeName = "compress"
		}
		t.Run(modeName, func(t *testing.T) {
			selected := ui.NewSignal("draft")
			attn := ui.NewSignal("Unsaved")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, func() []tabs.Item {
					return []tabs.Item{
						{ID: "draft", Label: "Draft", Attention: attn.Get()},
						{ID: "other", Label: "Other"},
					}
				}, tabs.Options{Overflow: overflow})
			}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
			h.Frame()

			info := h.MustAccessByRole(ui.RoleTab, "Draft")
			if c := strings.Count(info.Description, "Unsaved"); c != 1 {
				t.Fatalf("expected Attention 'Unsaved' once in Description, got %d in %q", c, info.Description)
			}

			attn.Set("Modified")
			h.Frame()
			info = h.MustAccessByRole(ui.RoleTab, "Draft")
			if c := strings.Count(info.Description, "Modified"); c != 1 || strings.Contains(info.Description, "Unsaved") {
				t.Fatalf("updated Attention mismatch: %q", info.Description)
			}

			attn.Set("")
			h.Frame()
			info = h.MustAccessByRole(ui.RoleTab, "Draft")
			if info.Description != "" {
				t.Fatalf("cleared Attention left residual Description: %q", info.Description)
			}
		})
	}
}

func TestTabsCompressDynamicAddedTabHasControlsRelation(t *testing.T) {
	for _, startEmpty := range []bool{false, true} {
		name := "from_non_empty"
		if startEmpty {
			name = "from_empty"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			var initial []tabs.Item
			if !startEmpty {
				initial = []tabs.Item{{ID: "a", Label: "Alpha", Content: func() { ui.Text("Panel A") }}}
			}
			items := ui.NewSignalFunc(initial, nil)
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Overflow: tabs.TabOverflowCompress,
				})
			}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
			h.Frame()

			if startEmpty {
				items.Set([]tabs.Item{{ID: "a", Label: "Alpha", Content: func() { ui.Text("Panel A") }}})
				h.Frame()
				aTab := h.MustAccessByRole(ui.RoleTab, "Alpha")
				if !slices.Contains(aTab.Controls, "Alpha") {
					t.Fatalf("tab Alpha added from empty state in TabOverflowCompress missing Controls relation: %+v", aTab.Controls)
				}
			}
			items.Set([]tabs.Item{
				{ID: "a", Label: "Alpha", Content: func() { ui.Text("Panel A") }},
				{ID: "b", Label: "Beta", Content: func() { ui.Text("Panel B") }},
			})
			h.Frame()
			selected.Set("b")
			h.Frame()

			bTab := h.MustAccessByRole(ui.RoleTab, "Beta")
			if !slices.Contains(bTab.Controls, "Beta") {
				t.Fatalf("dynamically added tab Beta in TabOverflowCompress missing Controls relation: %+v", bTab.Controls)
			}
		})
	}
}

func TestTabsSameFrameReplaceFocusedTabOrPanelRecoversFocus(t *testing.T) {
	for _, overflow := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		ovName := "scroll"
		if overflow == tabs.TabOverflowCompress {
			ovName = "compress"
		}
		for _, panelFocused := range []bool{false, true} {
			focName := "tab_focused"
			if panelFocused {
				focName = "panel_focused"
			}
			t.Run(ovName+"/"+focName+"/delete_replace_sole_tab", func(t *testing.T) {
				selected := ui.NewSignal("a")
				draft := ui.NewSignal("")
				items := ui.NewSignalFunc([]tabs.Item{
					{
						ID:       "a",
						Label:    "Alpha",
						Closable: true,
						Content: func() {
							input.Input(draft, input.Options{Label: prop.Str("Alpha Draft")})
						},
					},
				}, nil)
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{
						Overflow: overflow,
						OnClose: func(string) {
							items.Set([]tabs.Item{
								{ID: "new-tab", Label: "New Tab", Content: func() { ui.Text("Fresh") }},
							})
							selected.Set("new-tab")
						},
					})
				}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
				h.Frame()

				if panelFocused {
					if err := h.Click("Alpha Draft"); err != nil {
						t.Fatal(err)
					}
					items.Set([]tabs.Item{
						{ID: "new-tab", Label: "New Tab", Content: func() { ui.Text("Fresh") }},
					})
					selected.Set("new-tab")
					h.Frame()
				} else {
					h.Key(0, ui.KeyTab)
					if !h.Focused("Alpha") {
						t.Fatal("Tab did not focus Alpha")
					}
					h.Key(0, ui.KeyDelete)
				}

				if !h.Focused("New Tab") {
					t.Fatalf("same-frame replacement lost keyboard focus (selected=%q)", selected.Peek())
				}
			})

			t.Run(ovName+"/"+focName+"/batch_replace_second_tab", func(t *testing.T) {
				selected := ui.NewSignal("b")
				draft := ui.NewSignal("")
				items := ui.NewSignalFunc([]tabs.Item{
					{ID: "a", Label: "Alpha"},
					{
						ID:    "b",
						Label: "Beta",
						Content: func() {
							input.Input(draft, input.Options{Label: prop.Str("Beta Draft")})
						},
					},
				}, nil)
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{Overflow: overflow})
				}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
				h.Frame()

				if panelFocused {
					if err := h.Click("Beta Draft"); err != nil {
						t.Fatal(err)
					}
				} else {
					h.Key(0, ui.KeyTab)
					if !h.Focused("Beta") {
						t.Fatal("Tab did not focus Beta")
					}
				}

				items.Set([]tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "c", Label: "Gamma"},
				})
				selected.Set("c")
				h.Frame()
				if !h.Focused("Gamma") {
					t.Fatalf("same-frame replacement of focused Beta with Gamma lost focus (selected=%q)", selected.Peek())
				}
			})
		}
	}
}

func TestTabsDeckAddButtonDividerRepaintsOnEmptyToggle(t *testing.T) {
	for _, overflow := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		name := "scroll"
		if overflow == tabs.TabOverflowCompress {
			name = "compress"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("")
			items := ui.NewSignalFunc([]tabs.Item(nil), nil)
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant:  tabs.Deck,
					Overflow: overflow,
					OnAdd:    func() {},
				})
			}, testkit.WithSize(440, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			addEmpty := h.MustAccessByRole(ui.RoleButton, "Add tab")
			// DeckAddDividerRect draws a 1 DIP vertical hairline at x = r.X - 2.5, height 16 DIP centered in 28 DIP.
			divRegion := func(b ui.Rect) ui.Rect {
				return ui.Rect{X: max(float32(0), b.X-3), Y: b.Y + b.H*0.5 - 4, W: 2, H: 8}
			}
			imgEmpty := h.Image()

			// Programmatically add a tab without hovering/clicking the add button.
			items.Set([]tabs.Item{{ID: "a", Label: "Alpha"}})
			h.Frame()
			addOne := h.MustAccessByRole(ui.RoleButton, "Add tab")
			imgOne := h.Image()

			// The divider column at mid-height must differ from the rail background just above the divider.
			divX := int(math.Floor(float64(addOne.Bounds.X - 2.5)))
			midY := int(addOne.Bounds.Y + addOne.Bounds.H*0.5)
			topY := int(addOne.Bounds.Y + 2)
			if imgOne.RGBAAt(divX, midY) == imgOne.RGBAAt(divX, topY) && imgOne.RGBAAt(divX+1, midY) == imgOne.RGBAAt(divX+1, topY) {
				t.Fatalf("%s: Deck add-button divider did not paint at x=%d..%d y=%d on empty -> non-empty transition", name, divX, divX+1, midY)
			}

			// Programmatically clear back to empty without hovering/clicking the add button.
			items.Set(nil)
			h.Frame()
			addCleared := h.MustAccessByRole(ui.RoleButton, "Add tab")
			imgCleared := h.Image()
			rEmpty, rCleared := divRegion(addEmpty.Bounds), divRegion(addCleared.Bounds)
			if diff := shiftedRectPixelDiff(imgEmpty, rEmpty, imgCleared, rCleared); diff != 0 {
				t.Fatalf("%s: Deck add-button divider left stale pixels on non-empty -> empty transition (%d diff pixels)", name, diff)
			}
		})
	}
}

func TestTabsSameFrameReplaceDoesNotStealExternalFocus(t *testing.T) {
	for _, ov := range []struct {
		name string
		mode tabs.TabOverflowMode
	}{
		{"scroll", tabs.TabOverflowScroll},
		{"compress", tabs.TabOverflowCompress},
	} {
		for _, extKind := range []string{"editor", "button"} {
			for _, reversed := range []bool{false, true} {
				orderName := "focus_then_replace"
				if reversed {
					orderName = "replace_then_focus"
				}
				t.Run(ov.name+"/on_close_"+orderName+"_external_"+extKind, func(t *testing.T) {
					selected := ui.NewSignal("a")
					items := ui.NewSignalFunc([]tabs.Item{
						{ID: "a", Label: "Alpha", Closable: true},
					}, nil)
					extText := ui.NewSignal("")
					extClicks := 0
					var focusExternal func()
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
							tabs.Tabs(selected, items, tabs.Options{
								Overflow: ov.mode,
								OnClose: func(id string) {
									if reversed {
										items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
										focusExternal()
									} else {
										focusExternal()
										items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
									}
								},
							})
							if extKind == "editor" {
								ed := input.Input(extText, input.Options{Label: prop.Str("External Editor")})
								focusExternal = func() { ed.Focus() }
							} else {
								btn := button.Button("External Action", button.Options{}).OnClick(func() {
									extClicks++
								})
								focusExternal = func() { btn.Focus() }
							}
						})
					}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))
					h.SettleFrames(3)

					h.Key(0, ui.KeyTab)
					h.Frame()
					if !h.Focused("Alpha") {
						t.Fatal("Tab did not focus Alpha")
					}

					h.Key(0, ui.KeyDelete)
					h.Frame()
					if selected.Peek() != "c" {
						t.Fatalf("expected replacement tab c selected, got %q", selected.Peek())
					}
					if extKind == "editor" {
						if !h.Focused("External Editor") {
							t.Fatal("same-frame tab replacement stole focus from External Editor")
						}
						h.Type("ok")
						h.Frame()
						if extText.Peek() != "ok" {
							t.Fatalf("typing after handoff did not land in External Editor: got %q", extText.Peek())
						}
					} else {
						if !h.Focused("External Action") {
							t.Fatal("same-frame tab replacement stole focus from External Action button")
						}
						h.Key(0, ui.KeyEnter)
						h.Frame()
						if extClicks != 1 {
							t.Fatalf("External Action button did not receive Enter after handoff: clicks=%d", extClicks)
						}
					}
				})

				t.Run(ov.name+"/host_event_panel_"+orderName+"_external_"+extKind, func(t *testing.T) {
					selected := ui.NewSignal("a")
					panelDraft := ui.NewSignal("")
					extText := ui.NewSignal("")
					extClicks := 0
					items := ui.NewSignalFunc([]tabs.Item{
						{
							ID:    "a",
							Label: "Alpha",
							Content: func() {
								input.Input(panelDraft, input.Options{Label: prop.Str("Panel Editor")})
							},
						},
					}, nil)
					var focusExternal func()
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
							tabs.Tabs(selected, items, tabs.Options{Overflow: ov.mode})
							if extKind == "editor" {
								ed := input.Input(extText, input.Options{Label: prop.Str("External Editor")})
								focusExternal = func() { ed.Focus() }
							} else {
								btn := button.Button("External Action", button.Options{}).OnClick(func() {
									extClicks++
								})
								focusExternal = func() { btn.Focus() }
							}
							button.Button("Move And Replace", button.Options{}).KeepFocus().OnClick(func() {
								if reversed {
									items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
									focusExternal()
								} else {
									focusExternal()
									items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
								}
							})
						})
					}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
					h.SettleFrames(3)

					clickAccess(h, h.MustAccessByRole(ui.RoleTextField, "Panel Editor"))
					h.Frame()
					if !h.Focused("Panel Editor") {
						t.Fatal("could not focus Panel Editor")
					}

					clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Move And Replace"))
					h.Frame()
					if selected.Peek() != "c" {
						t.Fatalf("expected replacement tab c selected, got %q", selected.Peek())
					}
					if extKind == "editor" {
						if !h.Focused("External Editor") {
							t.Fatal("panel replacement stole focus from External Editor")
						}
						h.Type("hi")
						h.Frame()
						if extText.Peek() != "hi" {
							t.Fatalf("typing did not stay in External Editor: got %q", extText.Peek())
						}
					} else {
						if !h.Focused("External Action") {
							t.Fatal("panel replacement stole focus from External Action")
						}
						h.Key(0, ui.KeyEnter)
						h.Frame()
						if extClicks != 1 {
							t.Fatalf("External Action button did not receive Enter after panel handoff: clicks=%d", extClicks)
						}
					}
				})
			}
		}

		t.Run(ov.name+"/on_close_last_tab_replace_then_focus_does_not_steal_to_add_button", func(t *testing.T) {
			selected := ui.NewSignal("a")
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Closable: true},
			}, nil)
			extClicks := 0
			var focusExternal func()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{
						Overflow: ov.mode,
						OnAdd:    func() {},
						OnClose: func(id string) {
							items.Set(nil)
							focusExternal()
						},
					})
					btn := button.Button("External Action", button.Options{}).OnClick(func() { extClicks++ })
					focusExternal = func() { btn.Focus() }
				})
			}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			h.Key(0, ui.KeyTab)
			h.Frame()
			h.Key(0, ui.KeyDelete)
			h.Frame()
			if selected.Peek() != "" {
				t.Fatalf("expected empty selection after closing last tab, got %q", selected.Peek())
			}
			if !h.Focused("External Action") {
				t.Fatal("FocusAddButton recovery stole focus from External Action button")
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if extClicks != 1 {
				t.Fatalf("External Action did not receive Enter after last-tab close handoff: clicks=%d", extClicks)
			}
		})

		t.Run(ov.name+"/on_close_opens_modal_dialog_does_not_steal_overlay_focus", func(t *testing.T) {
			selected := ui.NewSignal("a")
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Closable: true},
			}, nil)
			dialogOpen := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{
						Overflow: ov.mode,
						OnClose: func(id string) {
							items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
							dialogOpen.Set(true)
						},
					})
					ui.Dialog(dialogOpen, func(panel ui.Element) {
						panel.Role(ui.RoleDialog).Label("Confirm Close").Children(func() {
							button.Button("Dialog Confirm", button.Options{})
						})
					})
				})
			}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			h.Key(0, ui.KeyTab)
			h.Frame()
			h.Key(0, ui.KeyDelete)
			h.Frame()
			if selected.Peek() != "c" {
				t.Fatalf("expected replacement tab c selected, got %q", selected.Peek())
			}
			if !h.Focused("Dialog Confirm") {
				t.Fatal("replacement tab stole focus from newly opened modal dialog overlay")
			}
		})

		t.Run(ov.name+"/on_close_moves_focus_to_trailing_button_does_not_steal", func(t *testing.T) {
			selected := ui.NewSignal("a")
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Closable: true},
			}, nil)
			trailingClicks := 0
			var focusTrailing func()
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Overflow: ov.mode,
					Trailing: func() {
						btn := button.Button("Trailing Action", button.Options{}).OnClick(func() { trailingClicks++ })
						focusTrailing = func() { btn.Focus() }
					},
					OnClose: func(id string) {
						items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
						focusTrailing()
					},
				})
			}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			h.Key(0, ui.KeyTab)
			h.Frame()
			h.Key(0, ui.KeyDelete)
			h.Frame()
			if selected.Peek() != "c" {
				t.Fatalf("expected replacement tab c selected, got %q", selected.Peek())
			}
			if !h.Focused("Trailing Action") {
				t.Fatal("replacement tab stole focus from Trailing Action button")
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if trailingClicks != 1 {
				t.Fatalf("Trailing Action did not receive Enter: clicks=%d", trailingClicks)
			}
		})

		t.Run(ov.name+"/on_close_moves_focus_to_other_surviving_tab_does_not_steal", func(t *testing.T) {
			selected := ui.NewSignal("a")
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Closable: true},
				{ID: "b", Label: "Beta", Closable: true},
				{ID: "c", Label: "Gamma", Closable: true},
			}, nil)
			var h *testkit.Harness
			h = testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Overflow: ov.mode,
					OnClose: func(id string) {
						items.Set([]tabs.Item{
							{ID: "b", Label: "Beta", Closable: true},
							{ID: "c", Label: "Gamma", Closable: true},
						})
						if err := h.Focus("Gamma"); err != nil {
							t.Errorf("focus Gamma failed: %v", err)
						}
					},
				})
			}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Alpha") {
				t.Fatal("Tab did not focus Alpha")
			}
			h.Key(0, ui.KeyDelete)
			h.Frame()
			if selected.Peek() != "b" {
				t.Fatalf("expected Beta selected after closing Alpha, got %q", selected.Peek())
			}
			if !h.Focused("Gamma") {
				t.Fatal("close recovery stole focus from explicitly focused surviving tab Gamma")
			}
		})
	}

	t.Run("search_popover_close_hands_focus_to_external_button_does_not_steal", func(t *testing.T) {
		selected := ui.NewSignal("a")
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Beta", Closable: true},
		}, nil)
		extClicks := 0
		var closeCalls []string
		var focusExternal func()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				tabs.Tabs(selected, items, tabs.Options{
					Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
					OnClose: func(id string) {
						closeCalls = append(closeCalls, id)
						items.Set([]tabs.Item{{ID: "b", Label: "Beta", Closable: true}})
						focusExternal()
					},
				})
				btn := button.Button("External Action", button.Options{}).OnClick(func() { extClicks++ })
				focusExternal = func() { btn.Focus() }
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)

		clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
		h.Frame()
		dlg := h.MustAccessByRole(ui.RoleDialog, "Search tabs")
		focusedClose := false
		for range 12 {
			h.Key(0, ui.KeyTab)
			if btn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Alpha"); ok && btn.Focused {
				focusedClose = true
				break
			}
		}
		if !focusedClose {
			t.Fatal("failed to focus Close Alpha button inside search popover")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if !slices.Equal(closeCalls, []string{"a"}) {
			t.Fatalf("expected Close Alpha to request closing a, got %v", closeCalls)
		}
		if !h.Focused("External Action") {
			t.Fatal("search close focus recovery stole focus from External Action button")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if extClicks != 1 {
			t.Fatalf("External Action did not receive Enter after search close handoff: clicks=%d", extClicks)
		}
	})

	t.Run("search_popover_close_hands_focus_to_other_result_does_not_steal", func(t *testing.T) {
		selected := ui.NewSignal("a")
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Beta", Closable: true},
		}, nil)
		var closeCalls []string
		var h *testkit.Harness
		h = testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				// Narrow scroll cap hides strip close buttons so search result close
				// button names uniquely target the popover buttons.
				MaxTabWidth: 44,
				Search:      &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
				OnClose: func(id string) {
					closeCalls = append(closeCalls, id)
					if id == "a" {
						items.Set([]tabs.Item{{ID: "b", Label: "Beta", Closable: true}})
						if err := h.Focus("Close Beta"); err != nil {
							t.Errorf("focus Close Beta failed: %v", err)
						}
					}
				},
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)

		clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
		h.Frame()
		dlg := h.MustAccessByRole(ui.RoleDialog, "Search tabs")
		focusedClose := false
		for range 12 {
			h.Key(0, ui.KeyTab)
			if btn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Alpha"); ok && btn.Focused {
				focusedClose = true
				break
			}
		}
		if !focusedClose {
			t.Fatal("failed to focus Close Alpha button inside search popover")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if !slices.Equal(closeCalls, []string{"a"}) {
			t.Fatalf("expected Close Alpha to request closing a, got %v", closeCalls)
		}
		closeBeta, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Beta")
		if !ok || !closeBeta.Focused {
			t.Fatalf("search close focus recovery stole focus from surviving result Close Beta: found=%t focused=%t inputFocused=%t",
				ok, closeBeta.Focused, h.MustAccessByRole(ui.RoleTextField, "Search tabs").Focused)
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if !slices.Equal(closeCalls, []string{"a", "b"}) {
			t.Fatalf("Close Beta did not remain interactive after reverse-order handoff: closeCalls=%v", closeCalls)
		}
	})
}

func TestTabsWindowBlurAndInactiveFocusRecovery(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	ringRGBA := tabPixel(appearance.Tokens().Focus.Ring)

	t.Run("inactive_window_does_not_move_focus_on_replacement", func(t *testing.T) {
		for _, useSurfaceBlur := range []bool{false, true} {
			name := "window_active_false"
			if useSurfaceBlur {
				name = "surface_blur"
			}
			t.Run(name, func(t *testing.T) {
				selected := ui.NewSignal("a")
				items := ui.NewSignalFunc([]tabs.Item{
					{ID: "a", Label: "Alpha", Closable: true},
				}, nil)
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{Overflow: tabs.TabOverflowScroll})
				}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))
				h.SettleFrames(3)

				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("Alpha") {
					t.Fatal("Tab did not focus Alpha")
				}

				if useSurfaceBlur {
					h.SetFocused(false)
				} else {
					h.SetWindowActive(false)
				}
				items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
				h.Frame()
				if selected.Peek() != "c" {
					t.Fatalf("expected replacement c selected, got %q", selected.Peek())
				}
				if h.Focused("Replacement") {
					t.Fatal("focus recovery unexpectedly moved focus to Replacement while window was inactive")
				}
			})
		}
	})

	t.Run("surface_blur_and_refocus_preserves_recovery_and_pending_close", func(t *testing.T) {
		for _, pendingClose := range []bool{false, true} {
			name := "direct_replace"
			if pendingClose {
				name = "pending_async_close"
			}
			t.Run(name, func(t *testing.T) {
				selected := ui.NewSignal("a")
				items := ui.NewSignalFunc([]tabs.Item{
					{ID: "a", Label: "Alpha", Closable: true},
				}, nil)
				var closeCalls []string
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{
						Overflow: tabs.TabOverflowScroll,
						OnClose: func(id string) {
							closeCalls = append(closeCalls, id)
						}, // Defer actual removal until after window refocus.
					})
				}, testkit.WithSize(460, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SettleFrames(3)

				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("Alpha") {
					t.Fatal("Tab did not focus Alpha")
				}
				if pendingClose {
					h.Key(0, ui.KeyDelete)
					h.Frame()
					if !slices.Equal(closeCalls, []string{"a"}) {
						t.Fatalf("expected Delete to request closing Alpha, got %v", closeCalls)
					}
				}

				// Dispatch real SurfaceBlur then SurfaceFocus; Alpha remains focused afterward.
				h.SetFocused(false)
				h.SetFocused(true)
				if !h.Focused("Alpha") {
					t.Fatal("Alpha did not retain focus after SurfaceBlur/SurfaceFocus")
				}

				items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
				h.Frame()
				if selected.Peek() != "c" || !h.Focused("Replacement") {
					t.Fatalf("replacement after SurfaceBlur/SurfaceFocus lost focus: selected=%q focused=%t", selected.Peek(), h.Focused("Replacement"))
				}
			})
		}
	})

	t.Run("active_window_reactivation_keeps_keyboard_focus_ring_on_replacement", func(t *testing.T) {
		selected := ui.NewSignal("a")
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
		}, nil)
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{Overflow: tabs.TabOverflowScroll})
		}, testkit.WithSize(460, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SettleFrames(3)

		h.Key(0, ui.KeyTab)
		h.Frame()
		h.SetWindowActive(false)
		h.SetWindowActive(true)
		if !h.Focused("Alpha") {
			t.Fatal("Alpha did not retain focus across inactive/active toggle")
		}
		items.Set([]tabs.Item{{ID: "c", Label: "Replacement"}})
		h.Frame()
		if !h.Focused("Replacement") {
			t.Fatal("Replacement did not recover focus after window reactivated")
		}
		cTab := h.MustAccessByRole(ui.RoleTab, "Replacement")
		img := h.Image()
		cx := int(cTab.Bounds.X + cTab.Bounds.W/2)
		ringPx := 0
		for py := int(cTab.Bounds.Y); py < int(cTab.Bounds.Y)+8; py++ {
			if img.RGBAAt(cx, py) == ringRGBA {
				ringPx++
			}
		}
		if ringPx == 0 {
			t.Fatal("Replacement recovered focus without preserving keyboard focus ring")
		}
	})
}

func TestTabsEmptyThenReloadSelectsFirstItem(t *testing.T) {
	selected := ui.NewSignal("c")
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C"},
	}, nil)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{})
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	h.Frame()
	if selected.Peek() != "c" {
		t.Fatalf("initial selected=%q, want c", selected.Peek())
	}

	items.Set(nil)
	h.Frame()
	if selected.Peek() != "" {
		t.Fatalf("empty selected=%q, want empty", selected.Peek())
	}

	items.Set([]tabs.Item{
		{ID: "x", Label: "X"},
		{ID: "y", Label: "Y"},
		{ID: "z", Label: "Z"},
	})
	h.Frame()
	if selected.Peek() != "x" {
		t.Fatalf("after empty->reload, selected=%q, want first item x", selected.Peek())
	}
}

func TestTabsStripInsetInfiniteGuarded(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.Line, tabs.Plucked} {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, tabs.Options{
				Variant:    variant,
				StripInset: float32(math.Inf(1)),
			})
		}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
		h.Frame()

		aTab := h.MustAccessByRole(ui.RoleTab, "Alpha")
		b := aTab.Bounds
		if math.IsNaN(float64(b.X)) || math.IsInf(float64(b.X), 0) || b.W <= 0 || b.X < 0 || b.X+b.W > 400 {
			t.Fatalf("variant=%d +Inf StripInset corrupted tab layout: %+v", variant, b)
		}
	}
}

func TestTabsRevealOnlyPreservesPendingCloseFocus(t *testing.T) {
	selected := ui.NewSignal("t0")
	raw := make([]tabs.Item, 12)
	for i := range raw {
		raw[i] = tabs.Item{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("D %02d", i), Closable: true}
	}
	items := ui.NewSignalFunc(raw, nil)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		tabs.Tabs(selected, items, tabs.Options{
			Variant:  tabs.Line,
			Overflow: tabs.TabOverflowScroll,
			OnClose: func(id string) {
				// Host removes the closed tab in a posted callback so an already-queued
				// measureStrip/runRevealOnly post runs right before the removal.
				ctx.Post(func() {
					cur := slices.Clone(items.Peek())
					cur = slices.DeleteFunc(cur, func(it tabs.Item) bool { return it.ID == id })
					items.Set(cur)
				})
			},
		})
	}, testkit.WithSize(340, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(200 * time.Millisecond)

	// Hold pointer down on Close D 00, then update an offscreen neighbor's label so
	// watchSelection sets follow=true -> scheduleRevealPass(waitLayout=true); the next
	// Frame's paint queues measureStrip's runRevealOnly post without running an After(0)
	// timer, so release queues OnClose's removal right behind runRevealOnly.
	closeBtn := h.MustAccessByRole(ui.RoleButton, "Close D 00")
	p := closeBtn.Bounds.Center()
	h.Press(p, 0)
	updated := slices.Clone(items.Peek())
	updated[5].Label = "D 50"
	items.Set(updated)
	h.Frame()
	h.Release(p)
	h.Advance(200 * time.Millisecond)

	if selected.Peek() != "t1" {
		t.Fatalf("expected fallback selection t1, got %q", selected.Peek())
	}
	if !h.Focused("D 01") {
		t.Fatalf("runRevealOnly erased pending CloseFocusID before async host removal; focus lost (selected=%q)", selected.Peek())
	}
}

func TestTabsSearchOpenSectionDeduplicatesAndSkipsEmptyIDs(t *testing.T) {
	selected := ui.NewSignal("x")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "x", Label: "X First", Closable: true},
			{ID: "x", Label: "X Duplicate", Closable: true},
			{ID: "", Label: "Empty ID Tab", Closable: true},
		}, tabs.Options{
			OnClose: func(string) {},
			Search:  &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
	h.Frame()

	dlg := h.MustAccessByRole(ui.RoleDialog, "Search tabs")
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Empty ID Tab"); ok {
		t.Fatal("search popover rendered a dead button for empty-ID open tab")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "X First"); !ok {
		t.Fatal("missing valid open tab X First in search popover")
	}
	if !h.HasExactText("1") || h.HasExactText("3") || h.HasExactText("2") {
		t.Fatalf("open tabs badge count did not match deduplicated valid rows: texts=%v", h.Texts())
	}

	// Filtering for text that only matches the non-canonical duplicate must not show a dead row
	// or activate the canonical first tab on Enter.
	h.Type("Duplicate")
	h.Frame()
	dlg = h.MustAccessByRole(ui.RoleDialog, "Search tabs")
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "X Duplicate"); ok {
		t.Fatal("non-canonical duplicate open tab appeared when query matched only duplicate label")
	}

	t.Run("duplicate_enabled_when_first_disabled_and_recent_fallback", func(t *testing.T) {
		sel := ui.NewSignal("other")
		var restored []string
		var selectedEvents []string
		h2 := testkit.New(t, func() {
			tabs.Tabs(sel, []tabs.Item{
				{ID: "x", Label: "X First", Disabled: true},
				{ID: "x", Label: "X Duplicate"},
				{ID: "other", Label: "Other"},
			}, tabs.Options{
				OnSelect: func(id string) { selectedEvents = append(selectedEvents, id) },
				Search: &tabs.TabSearchOptions{
					Label: prop.Str("Search tabs"),
					RecentlyClosed: func() []tabs.TabSearchEntry {
						return []tabs.TabSearchEntry{{ID: "r1", Label: "Duplicate Archive"}}
					},
					OnRestoreClosed: func(id string) { restored = append(restored, id) },
				},
			})
		}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
		h2.SetLocale("en")
		h2.Frame()

		clickAccess(h2, h2.MustAccessByRole(ui.RoleButton, "Search tabs"))
		h2.Frame()
		h2.Type("Duplicate")
		h2.Frame()
		dlg2 := h2.MustAccessByRole(ui.RoleDialog, "Search tabs")
		if _, ok := accessInRect(h2, dlg2.Bounds, ui.RoleButton, "X Duplicate"); ok {
			t.Fatal("duplicate open tab bypassed disabled canonical tab in search list")
		}
		h2.Key(0, ui.KeyEnter)
		h2.Frame()
		if len(selectedEvents) != 0 || sel.Peek() != "other" {
			t.Fatalf("Enter activated disabled/non-canonical duplicate x: selected=%q events=%v", sel.Peek(), selectedEvents)
		}
		if len(restored) != 1 || restored[0] != "r1" {
			t.Fatalf("Enter did not fall back to matching recently closed entry r1: restored=%v", restored)
		}
	})
}

func TestTabsSearchClickNonFocusableAreaThenEscape(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, tabs.Options{
			Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		})
	}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trig := h.MustAccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(h, trig)
	h.Frame()
	h.Type("Alpha")
	h.Frame()

	// Click non-focusable "Open tabs" header inside the popover.
	headerRect, ok := h.Find("Open tabs")
	if !ok {
		t.Fatal("missing Open tabs header inside search popover")
	}
	h.ClickAt(headerRect.Center())
	h.Frame()

	// First Escape must clear the non-empty query and keep popover open (refocusing input).
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); !open {
		t.Fatal("Escape after clicking non-focusable header closed popover instead of clearing query")
	}
	if !h.Focused("Search tabs") {
		t.Fatal("clearing query via Escape did not refocus search input")
	}

	// Click non-focusable header again while query is empty, then press Escape -> close and focus trigger.
	headerRect, ok = h.Find("Open tabs")
	if !ok {
		t.Fatal("missing Open tabs header after clearing query")
	}
	h.ClickAt(headerRect.Center())
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("Escape on empty query did not close popover")
	}
	if !h.Focused("Search tabs") {
		t.Fatal("closing search popover via Escape after clicking non-focusable area did not return focus to trigger")
	}
}

func TestTabsOffscreenSearchShortcutDoesNotLatchOpen(t *testing.T) {
	selected := ui.NewSignal("a")
	outer := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{
					ID:    "a",
					Label: "Alpha",
					Content: func() {
						ui.Column().Style(s.Height(900), s.Justify(s.End)).Children(func() {
							button.Button("Bottom Action", button.Options{})
						})
					},
				},
				{ID: "b", Label: "Beta"},
			}, tabs.Options{
				Search: &tabs.TabSearchOptions{
					Label:          prop.Str("Search tabs"),
					EnableShortcut: true,
				},
			})
		})
	}, testkit.WithSize(480, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)

	// Scroll tab strip completely out of view, focus visible panel button, press Ctrl+Shift+A.
	outer.ScrollTo(0, 760)
	h.SettleFrames(3)
	bottomBtn := h.MustAccessByRole(ui.RoleButton, "Bottom Action")
	clickAccess(h, bottomBtn)
	h.Frame()
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()

	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("offscreen Ctrl+Shift+A opened search dialog")
	}
	trig := h.MustAccessByRole(ui.RoleButton, "Search tabs")
	if trig.Expanded {
		t.Fatal("offscreen Ctrl+Shift+A latched AccessExpanded=true on hidden search trigger")
	}

	// Scrolling back to top must NOT unexpectedly pop open the search dialog or steal focus.
	outer.ScrollTo(0, 0)
	h.SettleFrames(3)
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("scrolling back to top unexpectedly popped open search dialog from offscreen shortcut")
	}

	t.Run("partial_strip_visible_but_trigger_offscreen", func(t *testing.T) {
		sel2 := ui.NewSignal("a")
		outer2 := ui.NewScrollState()
		h2 := testkit.New(t, func() {
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer2).Children(func() {
				tabs.Tabs(sel2, []tabs.Item{
					{
						ID:    "a",
						Label: "Alpha",
						Content: func() {
							ui.Column().Style(s.Height(400), s.Padding(8)).Children(func() {
								button.Button("Visible Panel Action", button.Options{})
							})
						},
					},
					{ID: "b", Label: "Beta"},
				}, tabs.Options{
					Search: &tabs.TabSearchOptions{
						Label:          prop.Str("Search tabs"),
						EnableShortcut: true,
					},
				})
			})
		}, testkit.WithSize(480, 220), testkit.WithReduceMotion(true))
		h2.SetLocale("en")
		h2.SettleFrames(3)

		// Scroll 37 DIP: bottom 1 DIP of the 38 DIP strip stays in view while the centered 28 DIP trigger is offscreen.
		outer2.ScrollTo(0, 37)
		h2.SettleFrames(3)
		t2 := h2.MustAccessByRole(ui.RoleButton, "Search tabs")
		if !t2.Offscreen {
			t.Fatalf("precondition failed: search trigger still onscreen at scrollY=37: %+v", t2)
		}
		panelBtn := h2.MustAccessByRole(ui.RoleButton, "Visible Panel Action")
		clickAccess(h2, panelBtn)
		h2.Frame()
		h2.Key(ui.Ctrl|ui.Shift, ui.KeyA)
		h2.Frame()

		if _, open := h2.AccessByRole(ui.RoleDialog, "Search tabs"); open {
			t.Fatal("partial-strip offscreen trigger shortcut opened search dialog")
		}
		if t2Now := h2.MustAccessByRole(ui.RoleButton, "Search tabs"); t2Now.Selected || t2Now.Expanded {
			t.Fatalf("partial-strip shortcut latched trigger Selected=%t Expanded=%t", t2Now.Selected, t2Now.Expanded)
		}

		// Scrolling back up must NOT pop open the dialog or steal focus from Visible Panel Action.
		outer2.ScrollTo(0, 0)
		h2.SettleFrames(3)
		if _, open := h2.AccessByRole(ui.RoleDialog, "Search tabs"); open {
			t.Fatal("scrolling back up unexpectedly popped open search dialog after partial-strip shortcut")
		}
		if !h2.Focused("Visible Panel Action") {
			t.Fatal("scrolling back up stole focus from Visible Panel Action")
		}
	})
}

func rectPixelDiff(a, b *image.RGBA, r ui.Rect) int {
	minX := max(a.Bounds().Min.X, int(r.X))
	minY := max(a.Bounds().Min.Y, int(r.Y))
	maxX := min(a.Bounds().Max.X, int(math.Ceil(float64(r.X+r.W))))
	maxY := min(a.Bounds().Max.Y, int(math.Ceil(float64(r.Y+r.H))))
	diff := 0
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				diff++
			}
		}
	}
	return diff
}

func shiftedRectPixelDiff(a *image.RGBA, ra ui.Rect, b *image.RGBA, rb ui.Rect) int {
	w := min(int(math.Ceil(float64(ra.W))), int(math.Ceil(float64(rb.W))))
	h := min(int(math.Ceil(float64(ra.H))), int(math.Ceil(float64(rb.H))))
	diff := 0
	for dy := range h {
		for dx := range w {
			ax, ay := int(ra.X)+dx, int(ra.Y)+dy
			bx, by := int(rb.X)+dx, int(rb.Y)+dy
			if ax < a.Bounds().Min.X || ax >= a.Bounds().Max.X || ay < a.Bounds().Min.Y || ay >= a.Bounds().Max.Y {
				continue
			}
			if bx < b.Bounds().Min.X || bx >= b.Bounds().Max.X || by < b.Bounds().Min.Y || by >= b.Bounds().Max.Y {
				continue
			}
			if a.RGBAAt(ax, ay) != b.RGBAAt(bx, by) {
				diff++
			}
		}
	}
	return diff
}

func TestTabPressInterruptedOnBlankSpace(t *testing.T) {
	for _, mode := range []string{"static", "reorder"} {
		t.Run(mode, func(t *testing.T) {
			selected := ui.NewSignal("a")
			opts := tabs.Options{Variant: tabs.Deck}
			if mode == "reorder" {
				opts.OnReorder = func(string, int) {}
			}
			h := testkit.New(t, func() { tabs.Tabs(selected, gestureItems(), opts) }, testkit.WithSize(640, 240), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			x, y, _ := tabCenter(t, h, "Bravo")
			blank := pt(580, 200)
			h.PressButton(pt(x, y), 0, 1)
			if mode == "reorder" {
				h.MoveTo(pt(x+20, y))
			}
			h.PressButton(blank, 2, 1)
			h.Frame()
			h.MoveTo(pt(x, y))
			h.ReleaseButton(pt(x, y), 0)
			h.ReleaseButton(pt(x, y), 2)
			if selected.Peek() != "a" {
				t.Fatal("interrupted press selected tab")
			}
			h.MustClick("Bravo")
			if selected.Peek() != "b" {
				t.Fatal("fresh click blocked")
			}
		})
	}
}

func TestTabSearchRefreshViewport(t *testing.T) {
	for _, mode := range []string{"move", "browse"} {
		t.Run(mode, func(t *testing.T) {
			items := make([]tabs.Item, 40)
			for i := range items {
				items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("File %d", i)}
			}
			data := ui.NewSignalFunc(items, nil)
			selected := ui.NewSignal("0")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, data.Get, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs")}})
			}, testkit.WithSize(720, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
			for range 5 {
				if h.MustAccessByRole(ui.RoleButton, "File 1").Focused {
					break
				}
				h.Key(0, ui.KeyTab)
			}
			row := h.MustAccessByRole(ui.RoleButton, "File 1")
			if !row.Focused || row.Offscreen {
				t.Fatal("missing initial focus")
			}
			if mode == "browse" {
				h.Scroll(row.Bounds.Center(), 0, 650)
				h.Frame()
			}
			items[1], items[39] = items[39], items[1]
			data.Set(items)
			h.Frame()
			row = h.MustAccessByRole(ui.RoleButton, "File 1")
			if row.Offscreen != (mode == "browse") {
				t.Fatalf("offscreen=%v", row.Offscreen)
			}
		})
	}
}
