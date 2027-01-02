package selectionbar_test

import (
	"math"
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
)

func TestSelectionBarReturnFocusPreservesOuterScroll(t *testing.T) {
	count := ui.NewSignal(2)
	scroll := ui.NewScrollState()
	var retBtn ui.Element

	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(480), s.Height(220)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
				retBtn = ui.Button("Top target")
				ui.Box().Style(s.Height(360))
				selectionbar.Bar(count, []selectionbar.Action{
					{ID: "tag", Label: "Add Tag", OnClick: func() {}},
				}, selectionbar.Options{
					OnClear:     func() { count.Set(0) },
					ReturnFocus: &retBtn,
				})
				ui.Box().Style(s.Height(200))
			})
		})
	}, testkit.WithSize(500, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	scroll.ScrollTo(0, 260)
	h.Frame()
	beforeY := scroll.Y()
	if beforeY < 200 {
		t.Fatalf("expected outer ScrollView scrolled near 260, got %.1f", beforeY)
	}

	h.MustFocus("Clear selection")
	h.Frame()
	beforeY = scroll.Y()
	h.Key(0, ui.KeyEnter)
	h.Frame()

	if !ui.Untrack(retBtn.Focused) {
		t.Fatal("ReturnFocus target did not receive focus")
	}
	if math.Abs(float64(scroll.Y()-beforeY)) > 1 {
		t.Fatalf("ReturnFocus jumped outer ScrollView from %.1f to %.1f", beforeY, scroll.Y())
	}
}

func TestSelectionBarHeldEnterDoesNotRepeatOrLeakToReturnFocus(t *testing.T) {
	t.Run("action-held-enter", func(t *testing.T) {
		count := ui.NewSignal(2)
		clicks := 0
		h := testkit.New(t, func() {
			selectionbar.Bar(count, []selectionbar.Action{
				{ID: "tag", Label: "Add Tag", OnClick: func() { clicks++ }},
			}, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(480, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Add Tag")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if clicks != 1 {
			t.Fatalf("held Enter on action fired OnClick %d times, want 1", clicks)
		}
	})

	t.Run("clear-held-enter-no-leak-and-reusable-return-target", func(t *testing.T) {
		count := ui.NewSignal(2)
		clears := 0
		targetClicks := 0
		var retBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
				retBtn = ui.Button("Return target").OnClick(func() { targetClicks++ })
				selectionbar.Bar(count, []selectionbar.Action{
					{ID: "tag", Label: "Add Tag", OnClick: func() {}},
				}, selectionbar.Options{
					OnClear: func() {
						clears++
						count.Set(0)
					},
					ReturnFocus: &retBtn,
				})
			})
		}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		for round := 1; round <= 2; round++ {
			if count.Peek() == 0 {
				count.Set(2)
				h.Frame()
			}
			h.MustFocus("Clear selection")
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			h.Frame()

			if clears != round {
				t.Fatalf("round %d: clears=%d, want %d", round, clears, round)
			}
			if !ui.Untrack(retBtn.Focused) {
				t.Fatalf("round %d: ReturnFocus target not focused", round)
			}
			if targetClicks != (round-1)*2 {
				t.Fatalf("round %d: held Enter leaked into ReturnFocus target (targetClicks=%d)", round, targetClicks)
			}

			// Normal keyboard Enter and pointer click on reused ReturnFocus target must still work.
			h.Key(0, ui.KeyEnter)
			if err := h.Click("Return target"); err != nil {
				t.Fatalf("round %d: click Return target: %v", round, err)
			}
			if targetClicks != round*2 {
				t.Fatalf("round %d: normal activations on ReturnFocus target broke (targetClicks=%d, want %d)",
					round, targetClicks, round*2)
			}
		}
	})
}

func TestSelectionBarFocusedActionRemoveOrDisableHandsOffFocus(t *testing.T) {
	t.Run("remove-focused-action-hands-off-to-neighbor", func(t *testing.T) {
		count := ui.NewSignal(3)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {}},
			{ID: "c", Label: "Export", OnClick: func() {}},
		}, nil)

		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "c", Label: "Export", OnClick: func() {}},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("removing focused action dropped window focus")
		}
		if !h.Focused("Export") {
			t.Fatal("expected focus to hand off to adjacent action Export")
		}
	})

	t.Run("disable-focused-action-hands-off-to-neighbor", func(t *testing.T) {
		count := ui.NewSignal(3)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {}},
			{ID: "c", Label: "Export", OnClick: func() {}},
		}, nil)

		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", Disabled: true, OnClick: func() {}},
			{ID: "c", Label: "Export", OnClick: func() {}},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("disabling focused action dropped window focus")
		}
		if !h.Focused("Export") {
			t.Fatal("expected focus to hand off to adjacent action Export")
		}
	})

	t.Run("remove-only-action-hands-off-to-clear", func(t *testing.T) {
		count := ui.NewSignal(2)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "b", Label: "Delete", OnClick: func() {}},
		}, nil)

		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set(nil)
		h.Frame()

		if !h.Focused("Clear selection") {
			t.Fatalf("expected focus on Clear selection after removing last action (rootFocusWithin=%v)",
				ui.Untrack(c.Root().FocusWithin))
		}
	})

	t.Run("disable-only-action-without-clear-falls-back-to-return-focus", func(t *testing.T) {
		count := ui.NewSignal(2)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "b", Label: "Delete", OnClick: func() {}},
		}, nil)
		var retBtn ui.Element
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
				retBtn = ui.Button("Return target")
				selectionbar.Bar(count, actions, selectionbar.Options{
					ReturnFocus: &retBtn,
				})
			})
		}, testkit.WithSize(520, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "b", Label: "Delete", Disabled: true, OnClick: func() {}},
		})
		h.Frame()

		if !ui.Untrack(retBtn.Focused) {
			t.Fatalf("expected focus on ReturnFocus target (rootFocusWithin=%v)", ui.Untrack(c.Root().FocusWithin))
		}
	})

	t.Run("keepfocus-toolbar-does-not-steal-external-focus", func(t *testing.T) {
		count := ui.NewSignal(2)
		text := ui.NewSignal("draft")
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {}},
		}, nil)
		var editor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
				editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
				ui.Row().KeepFocus().Children(func() {
					selectionbar.Bar(count, actions, selectionbar.Options{
						OnClear: func() { count.Set(0) },
					})
				})
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		editor.Focus()
		h.Frame()
		actions.Set([]selectionbar.Action{
			{ID: "a", Label: "Archive", Disabled: true, OnClick: func() {}},
		})
		h.Frame()

		if !editor.Focused() {
			t.Fatal("mutating unfocused actions inside KeepFocus toolbar stole editor focus")
		}
	})
}

func TestSelectionBarBusyAndSameBatchAvailabilityHandoff(t *testing.T) {
	t.Run("remove-focused-while-next-becomes-busy-falls-back-to-prev", func(t *testing.T) {
		count := ui.NewSignal(3)
		var actions *ui.Signal[[]selectionbar.Action]
		var retBtn ui.Element
		var c *ui.Context
		actions = ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {
				actions.Set([]selectionbar.Action{
					{ID: "a", Label: "Archive", OnClick: func() {}},
					{ID: "d", Label: "Deploy", Busy: true, OnClick: func() {}},
				})
			}},
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		}, nil)

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				retBtn = ui.Button("Return target")
				selectionbar.Bar(count, actions, selectionbar.Options{
					OnClear:     func() { count.Set(0) },
					ReturnFocus: &retBtn,
				})
			})
		}, testkit.WithSize(520, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Archive") {
			t.Fatalf("expected focus on Archive when Deploy became Busy: rootFocusWithin=%v archive=%v clear=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Archive"), h.Focused("Clear selection"))
		}
	})

	t.Run("disable-focused-while-next-becomes-busy-falls-back-to-prev", func(t *testing.T) {
		count := ui.NewSignal(3)
		var actions *ui.Signal[[]selectionbar.Action]
		var c *ui.Context
		actions = ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {
				actions.Set([]selectionbar.Action{
					{ID: "a", Label: "Archive", OnClick: func() {}},
					{ID: "b", Label: "Delete", Disabled: true, OnClick: func() {}},
					{ID: "d", Label: "Deploy", Busy: true, OnClick: func() {}},
				})
			}},
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		}, nil)

		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Archive") {
			t.Fatalf("expected focus on Archive when Delete disabled and Deploy became Busy: rootFocusWithin=%v archive=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Archive"))
		}
	})

	t.Run("focused-action-becomes-busy-hands-off", func(t *testing.T) {
		count := ui.NewSignal(3)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {}},
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "a", Label: "Archive", OnClick: func() {}},
			{ID: "b", Label: "Delete", Busy: true, OnClick: func() {}},
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Deploy") {
			t.Fatalf("focused action turning Busy dropped focus or missed Deploy: rootFocusWithin=%v deploy=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Deploy"))
		}
	})

	t.Run("same-batch-disable-B-and-enable-D-focuses-D", func(t *testing.T) {
		count := ui.NewSignal(3)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "a", Label: "Archive", Disabled: true, OnClick: func() {}},
			{ID: "b", Label: "Delete", OnClick: func() {}},
			{ID: "d", Label: "Deploy", Disabled: true, OnClick: func() {}},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			selectionbar.Bar(count, actions, selectionbar.Options{
				OnClear: func() { count.Set(0) },
			})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "a", Label: "Archive", Disabled: true, OnClick: func() {}},
			{ID: "b", Label: "Delete", Disabled: true, OnClick: func() {}},
			{ID: "d", Label: "Deploy", Disabled: false, OnClick: func() {}},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Deploy") {
			t.Fatalf("same-batch enable of Deploy was skipped: rootFocusWithin=%v deploy=%v clear=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Deploy"), h.Focused("Clear selection"))
		}
	})
}

func TestSelectionBarReturnFocusGuardNoLeakAndConstantStackDepth(t *testing.T) {
	t.Run("unused-return-focus-does-not-swallow-host-keys", func(t *testing.T) {
		count := ui.NewSignal(2)
		actions := ui.NewSignalFunc([]selectionbar.Action{
			{ID: "b", Label: "Delete", OnClick: func() {}},
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		}, nil)
		hostRepeats := 0
		var other, retBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				other = ui.Button("Other")
				retBtn = ui.Button("Return target").OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEnter && k.Repeat {
						hostRepeats++
						return true
					}
					return false
				})
				selectionbar.Bar(count, actions, selectionbar.Options{
					OnClear:     func() { count.Set(0) },
					ReturnFocus: &retBtn,
				})
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Removing Delete hands focus to Deploy; ReturnFocus was never used.
		h.MustFocus("Delete")
		actions.Set([]selectionbar.Action{
			{ID: "d", Label: "Deploy", OnClick: func() {}},
		})
		h.Frame()
		if !h.Focused("Deploy") {
			t.Fatal("expected focus on Deploy")
		}

		other.Focus()
		h.KeyPress(0, ui.KeyEnter)
		retBtn.Focus()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if hostRepeats != 1 {
			t.Fatalf("unused ReturnFocus target swallowed host Enter repeat: hostRepeats=%d, want 1", hostRepeats)
		}
	})

	t.Run("unmounted-bar-does-not-swallow-shift-space", func(t *testing.T) {
		showBar := ui.NewSignal(true)
		count := ui.NewSignal(2)
		shiftSpaces := 0
		var other, retBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				other = ui.Button("Other")
				retBtn = ui.Button("Return target").OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeySpace && k.Mods == ui.Shift && k.Repeat {
						shiftSpaces++
						return true
					}
					return false
				})
				ui.Show(showBar, func() {
					selectionbar.Bar(count, []selectionbar.Action{
						{ID: "a", Label: "Archive", OnClick: func() {}},
					}, selectionbar.Options{
						OnClear:     func() { count.Set(0) },
						ReturnFocus: &retBtn,
					})
				})
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Clear selection")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		showBar.Set(false)
		h.Frame()

		other.Focus()
		h.KeyPress(ui.Shift, ui.KeySpace)
		retBtn.Focus()
		h.KeyRepeat(ui.Shift, ui.KeySpace)
		h.KeyRelease(ui.Shift, ui.KeySpace)

		if shiftSpaces != 1 {
			t.Fatalf("unmounted bar swallowed Shift+Space repeat on ReturnFocus target: got %d, want 1", shiftSpaces)
		}
	})

	t.Run("100-remounts-constant-onkey-stack-depth", func(t *testing.T) {
		showBar := ui.NewSignal(true)
		count := ui.NewSignal(2)
		var retBtn ui.Element
		var lastDepth int

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				retBtn = ui.Button("Return target").OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeySpace && k.Mods == 0 && !k.Repeat {
						var pcs [256]uintptr
						lastDepth = runtime.Callers(1, pcs[:])
						return true
					}
					return false
				})
				ui.Show(showBar, func() {
					selectionbar.Bar(count, []selectionbar.Action{
						{ID: "a", Label: "Archive", OnClick: func() {}},
					}, selectionbar.Options{
						OnClear:     func() { count.Set(0) },
						ReturnFocus: &retBtn,
					})
				})
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		measure := func() int {
			lastDepth = 0
			retBtn.Focus()
			h.Key(0, ui.KeySpace)
			return lastDepth
		}

		// Round 1 establishes baseline depth after one real ReturnFocus handoff.
		h.MustFocus("Clear selection")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		showBar.Set(false)
		h.Frame()
		firstDepth := measure()
		if firstDepth == 0 {
			t.Fatal("host OnKey did not run on round 1")
		}

		for range 99 {
			count.Set(2)
			showBar.Set(true)
			h.Frame()
			h.MustFocus("Clear selection")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			showBar.Set(false)
			h.Frame()
		}

		finalDepth := measure()
		if finalDepth != firstDepth {
			t.Fatalf("ReturnFocus OnKey stack grew across 100 remounts: round1=%d round100=%d", firstDepth, finalDepth)
		}
	})
}

func TestSelectionBarReturnFocusGuardSurvivesFactUpdatesWhileKeyHeld(t *testing.T) {
	for _, mutation := range []string{"total", "actions", "count"} {
		t.Run(mutation, func(t *testing.T) {
			count := ui.NewSignal(2)
			total := ui.NewSignal(10)
			actions := ui.NewSignalFunc([]selectionbar.Action{
				{ID: "a", Label: "Archive", OnClick: func() {}},
			}, nil)
			targetClicks := 0
			var retBtn ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					retBtn = ui.Button("Return target").OnClick(func() { targetClicks++ })
					selectionbar.Bar(count, actions, selectionbar.Options{
						Total:       total.Get,
						OnClear:     func() { count.Set(0) },
						ReturnFocus: &retBtn,
					})
				})
			}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Clear selection")
			h.KeyPress(0, ui.KeyEnter)
			h.Frame()
			if !ui.Untrack(retBtn.Focused) {
				t.Fatal("ReturnFocus target did not receive focus")
			}

			// Mutate bar facts while Enter is still held down.
			switch mutation {
			case "total":
				total.Set(9)
			case "actions":
				actions.Set(nil)
			case "count":
				count.Set(1)
			}
			h.Advance(450 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)

			if targetClicks != 0 {
				t.Fatalf("mutation=%s: bar fact update disarmed ReturnFocus repeat guard (targetClicks=%d)",
					mutation, targetClicks)
			}
		})
	}
}
