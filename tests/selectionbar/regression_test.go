package selectionbar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
)

func TestBarAncestorDisabledBetweenPressAndReleaseBlocksNoFrame(t *testing.T) {
	t.Run("action button", func(t *testing.T) {
		count := ui.NewSignal(3)
		parentDisabled := ui.NewSignal(false)
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Disabled(parentDisabled.Get).Style(s.Padding(16)).Children(func() {
				selectionbar.Bar(count, []selectionbar.Action{
					{ID: "archive", Label: "Archive", OnClick: func() { clicks++ }},
				}, selectionbar.Options{
					OnClear: func() {},
				})
			})
		}, testkit.WithSize(500, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		box := h.MustFind("Archive")
		center := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
		// Press -> ancestor disable -> release on button with NO Frame() in between.
		h.Press(center, 0)
		parentDisabled.Set(true)
		h.Release(center)
		if clicks != 0 {
			t.Fatalf("disabled ancestor release still fired Action OnClick: clicks=%d", clicks)
		}

		// Re-enable, press, disable ancestor, release OFF-button, re-enable, then Tab->Enter.
		parentDisabled.Set(false)
		h.Frame()
		h.Press(center, 0)
		parentDisabled.Set(true)
		h.Release(ui.Point{X: 2, Y: 2})
		parentDisabled.Set(false)
		h.Frame()
		for i := 0; i < 6 && !h.Focused("Archive"); i++ {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Archive") {
			t.Fatal("Archive button did not regain focus after re-enable")
		}
		h.Key(0, ui.KeyEnter)
		if clicks != 1 {
			t.Fatalf("off-button aborted release swallowed subsequent keyboard Enter: clicks=%d", clicks)
		}
	})

	t.Run("clear button", func(t *testing.T) {
		count := ui.NewSignal(3)
		parentDisabled := ui.NewSignal(false)
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Disabled(parentDisabled.Get).Style(s.Padding(16)).Children(func() {
				selectionbar.Bar(count, []selectionbar.Action{
					{ID: "archive", Label: "Archive", OnClick: func() {}},
				}, selectionbar.Options{
					OnClear: func() { clears++ },
				})
			})
		}, testkit.WithSize(500, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		box := h.MustFind("Clear selection")
		center := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
		h.Press(center, 0)
		parentDisabled.Set(true)
		h.Release(center)
		if clears != 0 {
			t.Fatalf("disabled ancestor release still fired OnClear: clears=%d", clears)
		}

		// Off-button aborted release must not swallow later keyboard activation.
		parentDisabled.Set(false)
		h.Frame()
		h.Press(center, 0)
		parentDisabled.Set(true)
		h.Release(ui.Point{X: 2, Y: 2})
		parentDisabled.Set(false)
		h.Frame()
		for i := 0; i < 6 && !h.Focused("Clear selection"); i++ {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Clear selection") {
			t.Fatal("Clear button did not regain focus after re-enable")
		}
		h.Key(0, ui.KeyEnter)
		if clears != 1 {
			t.Fatalf("off-button aborted release swallowed subsequent Clear keyboard Enter: clears=%d", clears)
		}
	})

	t.Run("count zero exit window blocks clear and action", func(t *testing.T) {
		count := ui.NewSignal(2)
		clears := 0
		actions := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				selectionbar.Bar(count, []selectionbar.Action{
					{ID: "archive", Label: "Archive", OnClick: func() { actions++ }},
				}, selectionbar.Options{
					OnClear: func() { clears++ },
				})
			})
		}, testkit.WithSize(500, 200))
		h.SetLocale("en")
		h.Frame()
		h.SettleMotion(time.Second)

		// Press Clear, set count -> 0 (no Frame), release: must not fire OnClear.
		clearBox := h.MustFind("Clear selection")
		clearCenter := ui.Point{X: clearBox.X + clearBox.W/2, Y: clearBox.Y + clearBox.H/2}
		h.Press(clearCenter, 0)
		count.Set(0)
		h.Release(clearCenter)
		if clears != 0 {
			t.Fatalf("OnClear fired after Count became zero before Frame: clears=%d", clears)
		}

		// Re-open, press Archive, start exit animation (still mounted mid-fade), release: must not fire.
		count.Set(2)
		h.Frame()
		h.SettleMotion(time.Second)
		actBox := h.MustFind("Archive")
		actCenter := ui.Point{X: actBox.X + actBox.W/2, Y: actBox.Y + actBox.H/2}
		h.Press(actCenter, 0)
		count.Set(0)
		h.Frame()
		h.Advance(32 * time.Millisecond)
		h.Release(actCenter)
		if actions != 0 {
			t.Fatalf("Action fired during exit window: actions=%d", actions)
		}
		h.Advance(300 * time.Millisecond)
	})
}

func TestBarVisibleThenOffscreenSuppressesCountAndNounContentTransition(t *testing.T) {
	count := ui.NewSignal(2)
	spacerH := ui.NewSignal(float32(0))

	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(460), s.Height(120)).Children(func() {
			ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
				return s.Height(spacerH.Get())
			}))
			selectionbar.Bar(count, []selectionbar.Action{
				{ID: "apply", Label: "Apply", OnClick: func() {}},
			}, selectionbar.Options{
				Total:      constInt(20),
				Noun:       prop.Str("item"),
				NounPlural: prop.Str("items"),
				OnClear:    func() {},
			})
		})
	}, testkit.WithSize(500, 160))
	h.SetLocale("en")
	h.Frame()
	h.SettleMotion(time.Second)

	// Confirm the bar is onscreen and settled at "2 items".
	if !h.HasText("2") || !h.HasText("items") {
		t.Fatalf("expected initial visible bar at 2 items: %v", h.Texts())
	}

	// Push bar offscreen below the ScrollView clip.
	spacerH.Set(600)
	h.Frame()
	h.Frame() // Flush InView -> DynamicOn swap to plain text.
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("offscreen bar did not settle: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}

	// Offscreen 2 -> 3 (count only) and 1 -> 2 (count + noun) must not start any animation.
	for _, next := range []int{3, 1, 2} {
		count.Set(next)
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("offscreen update to count=%d started animation/timer: anim=%v req=%v timers=%d",
				next, h.Animating(), h.FrameRequested(), h.Timers())
		}
		before := h.Stats().Frames
		h.Advance(400 * time.Millisecond)
		if h.Stats().Frames != before {
			t.Fatalf("offscreen update to count=%d rendered %d extra frames", next, h.Stats().Frames-before)
		}
	}

	// Bring bar back onscreen and start a live ContentTransition, then push it offscreen mid-flight.
	spacerH.Set(0)
	h.Frame()
	h.Frame()
	count.Set(5)
	h.Frame()
	if !h.Animating() {
		t.Fatal("expected visible count transition 2 -> 5 to animate")
	}

	spacerH.Set(600)
	h.Frame()
	h.Frame() // Flush InView -> DynamicOn unmount of in-flight ContentTransition.
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("mid-flight offscreen scroll kept content transition alive: anim=%v req=%v timers=%d",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
	before := h.Stats().Frames
	h.Advance(500 * time.Millisecond)
	if h.Stats().Frames != before {
		t.Fatalf("mid-flight offscreen bar rendered %d extra frames after swap", h.Stats().Frames-before)
	}
}

func TestBarUnchangedSnapshotDoesNotRebroadcastOnViewportToggle(t *testing.T) {
	measureBindings := func(actionCount int) int {
		count := ui.NewSignal(3)
		spacerH := ui.NewSignal(float32(0))
		actions := make([]selectionbar.Action, actionCount)
		for i := range actions {
			actions[i] = selectionbar.Action{
				ID:      fmt.Sprintf("act-%d", i),
				Label:   fmt.Sprintf("Action %d", i),
				OnClick: func() {},
			}
		}
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(860), s.Height(120)).Children(func() {
				ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					return s.Height(spacerH.Get())
				}))
				selectionbar.Bar(count, actions, selectionbar.Options{
					Total:      constInt(20),
					Noun:       prop.Str("item"),
					NounPlural: prop.Str("items"),
					OnClear:    func() {},
				})
			})
		}, testkit.WithSize(900, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		h.SettleMotion(time.Second)

		before := h.Stats().Bindings
		spacerH.Set(600)
		h.Frame()
		h.Frame()
		spacerH.Set(0)
		h.Frame()
		h.Frame()
		return h.Stats().Bindings - before
	}

	b1 := measureBindings(1)
	b8 := measureBindings(8)
	if b8 > b1 {
		t.Fatalf("unchanged snapshot rebroadcast across action buttons on viewport toggle: 1-action bindings=%d, 8-action bindings=%d", b1, b8)
	}
}

func TestBarActionKeyCollisionAcrossSuffixedIDs(t *testing.T) {
	for _, tc := range []struct {
		name string
		ids  []string
	}{
		{"duplicate_then_suffixed", []string{"x", "x", "x#1"}},
		{"suffixed_then_duplicate", []string{"x#1", "x", "x"}},
		{"nested_suffixes", []string{"x", "x", "x#1", "x#1#1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := ui.NewSignal(2)
			hits := make([]int, len(tc.ids))
			actions := make([]selectionbar.Action, len(tc.ids))
			for i, id := range tc.ids {
				idx := i
				actions[i] = selectionbar.Action{
					ID:      id,
					Label:   fmt.Sprintf("Act %d", i),
					OnClick: func() { hits[idx]++ },
				}
			}
			h := testkit.New(t, func() {
				selectionbar.Bar(count, actions, selectionbar.Options{
					OnClear: func() {},
				})
			}, testkit.WithSize(640, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			for i := range tc.ids {
				label := fmt.Sprintf("Act %d", i)
				btn := h.MustAccessByRole(ui.RoleButton, label)
				h.ClickAt(testkit.AccessCenter(btn))
				if hits[i] != 1 {
					t.Fatalf("action %d (%q) click count = %d, want 1 (all hits=%v)", i, label, hits[i], hits)
				}
			}
		})
	}
}

func TestBarDynamicActionSwapDuringPressDoesNotMisrouteSuffixedKey(t *testing.T) {
	t.Run("reordered_with_duplicate_x_before_x_hash_1", func(t *testing.T) {
		count := ui.NewSignal(2)
		var hitX1, hitX2, hitB int
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "x", Label: "Item 1", OnClick: func() { hitX1++ }},
			{ID: "x#1", Label: "Item 2", OnClick: func() { hitB++ }},
			{ID: "y", Label: "Item 3", OnClick: func() {}},
		}, nil)
		h := testkit.New(t, func() {
			selectionbar.Bar(count, actions, selectionbar.Options{OnClear: func() {}})
		}, testkit.WithSize(640, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Press the second button ("x#1"), then swap to [x, x, x#1] while pressed.
		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Item 2"))
		h.Press(pt, 0)
		actions.Set([]selectionbar.Action{
			{ID: "x", Label: "Item 1", OnClick: func() { hitX1++ }},
			{ID: "x", Label: "Item 2", OnClick: func() { hitX2++ }},
			{ID: "x#1", Label: "Item 3", OnClick: func() { hitB++ }},
		})
		h.Frame()
		h.Release(pt)
		if hitX2 != 0 || hitX1 != 0 {
			t.Fatalf("press on x#1 misrouted to duplicate x action: hitX1=%d hitX2=%d hitB=%d", hitX1, hitX2, hitB)
		}
	})

	t.Run("removed_x_hash_1_replaced_by_duplicate_x", func(t *testing.T) {
		count := ui.NewSignal(2)
		var hitX1, hitX2, hitB int
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "x", Label: "Item 1", OnClick: func() { hitX1++ }},
			{ID: "x#1", Label: "Item 2", OnClick: func() { hitB++ }},
			{ID: "y", Label: "Item 3", OnClick: func() {}},
		}, nil)
		h := testkit.New(t, func() {
			selectionbar.Bar(count, actions, selectionbar.Options{OnClear: func() {}})
		}, testkit.WithSize(640, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Item 2"))
		h.Press(pt, 0)
		actions.Set([]selectionbar.Action{
			{ID: "x", Label: "Item 1", OnClick: func() { hitX1++ }},
			{ID: "x", Label: "Item 2", OnClick: func() { hitX2++ }},
			{ID: "y", Label: "Item 3", OnClick: func() {}},
		})
		h.Frame()
		h.Release(pt)
		if hitX2 != 0 || hitX1 != 0 || hitB != 0 {
			t.Fatalf("press on removed x#1 fired replacement duplicate x: hitX1=%d hitX2=%d hitB=%d", hitX1, hitX2, hitB)
		}
	})
}
