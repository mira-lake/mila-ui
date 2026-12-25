package actioncluster_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterChainedDisableBeforeActivation(t *testing.T) {
	for _, via := range []string{"pointer", "enter", "space", "shortcut", "idle"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			var calls []string
			var blurs int
			h := testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					ui.Button("Other").OnFocus(func(focused bool) {
						if !focused {
							blurs++
						}
					})
					items := sampleItems(&calls)
					items[0].KeepOpen = via == "shortcut"
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:    prop.Str("Open"),
						OnSelect: func(id string) { calls = append(calls, id) },
					}).Disabled(disabled)
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()
			item, ok := h.AccessNamed("Quick note")
			if !ok {
				t.Fatal("missing item")
			}
			at := item.Bounds.Center()
			switch via {
			case "pointer":
				h.Press(at, 0)
			case "shortcut":
				if err := h.Focus("Other"); err != nil {
					t.Fatal(err)
				}
			case "enter", "space":
				if err := h.Focus("Quick note"); err != nil {
					t.Fatal(err)
				}
				if via == "space" {
					h.KeyPress(0, ui.KeySpace)
				}
			}
			disabled.Set(true)
			// Deliver the activation before a paint can observe the change.
			switch via {
			case "pointer":
				h.Release(at)
			case "enter":
				h.Key(0, ui.KeyEnter)
			case "space":
				h.KeyRelease(0, ui.KeySpace)
			case "shortcut":
				h.Key(0, ui.Key1)
			case "idle":
				h.Frame()
			}
			if open.Peek() || len(calls) != 0 || h.Focused("Open") {
				t.Fatalf("disabled trigger: open=%v, calls=%v, focused=%v", open.Peek(), calls, h.Focused("Open"))
			}
			if via == "shortcut" && (blurs != 0 || !h.Focused("Other")) {
				t.Fatalf("disabled shortcut moved focus away from the other control %d times", blurs)
			}
			disabled.Set(false)
			if err := h.Click("Open"); err != nil {
				t.Fatal(err)
			}
			if !open.Peek() {
				t.Fatal("re-enabled trigger did not reopen")
			}
			h.Key(0, ui.KeyDown)
			if !h.Focused("Quick note") {
				t.Fatal("first enabled item did not receive focus")
			}
			h.Key(0, ui.KeyEnter)
			if via == "shortcut" {
				if !open.Peek() || !h.Focused("Quick note") {
					t.Fatal("KeepOpen item lost focus after activation")
				}
				h.Key(0, ui.KeyEscape)
			}
			if open.Peek() || !h.Focused("Open") || len(calls) != 2 || calls[0] != "note" || calls[1] != "action:note" {
				t.Fatalf("after reopening: open=%v, focused=%v, calls=%v", open.Peek(), h.Focused("Open"), calls)
			}
		})
	}
}

func TestClusterDisabledLayersAndContract(t *testing.T) {
	open := ui.NewSignal(false)
	chain, ancestor := ui.NewSignal(false), ui.NewSignal(false)
	var calls []string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Disabled(ancestor).Children(func() {
			actioncluster.Cluster(open, sampleItems(&calls), actioncluster.Options{
				Label: prop.Str("Open"), HoverOpen: true,
			}).Disabled(chain)
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	checkDisabled := func() {
		t.Helper()
		h.Frame()
		trigger, ok := h.AccessNamed("Open")
		if !ok || !trigger.Disabled {
			t.Fatal("disabled trigger is not exposed as disabled")
		}
		h.MoveTo(trigger.Bounds.Center())
		h.Advance(250 * time.Millisecond)
		h.ClickAt(trigger.Bounds.Center())
		if open.Peek() || h.Focused("Open") {
			t.Fatal("disabled trigger opened or received focus")
		}
		h.MoveTo(ui.Point{X: 8, Y: 8})
	}
	chain.Set(true)
	checkDisabled()
	ancestor.Set(true)
	chain.Set(false)
	checkDisabled()
	ancestor.Set(false)
	h.Frame()
	trigger, ok := h.AccessNamed("Open")
	if !ok {
		t.Fatal("missing trigger")
	}
	h.Press(trigger.Bounds.Center(), 0)
	chain.Set(true)
	h.Release(trigger.Bounds.Center())
	if open.Peek() || h.Focused("Open") {
		t.Fatal("trigger activated or retained focus after disable during press")
	}
	chain.Set(false)
	if err := h.Click("Open"); err != nil {
		t.Fatal(err)
	}
	item, ok := h.AccessNamed("Unavailable")
	if !ok || !item.Disabled {
		t.Fatal("disabled item did not retain its own disabled state")
	}
	h.ClickAt(item.Bounds.Center())
	h.Key(0, ui.Key2)
	if !open.Peek() || len(calls) > 0 {
		t.Fatalf("disabled item acted: open=%v, calls=%v", open.Peek(), calls)
	}

	// Native Disabled contract via AssertDisabledContractWith.
	toggles := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			op := ui.NewSignal(false)
			ui.Watch(op.Get, func(on, prev bool) {
				if on != prev {
					toggles++
				}
			})
			return actioncluster.Cluster(op, []actioncluster.Item{
				{ID: "note", Label: "Quick note"},
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
			})
		},
		Trigger: func(h *testkit.Harness) {
			h.ClickAt(h.MustAccessNamed("Open").Bounds.Center())
		},
		Fires: func() int { return toggles },
	})
}

func TestClusterDisabledStopsPulsingOverlayAndResumesOnReopen(t *testing.T) {
	for _, mode := range []string{"chained", "ancestor"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			items := []actioncluster.Item{
				{ID: "sync", Label: "Sync", Status: actioncluster.StatusSuccess, Pulse: true},
			}
			h := testkit.New(t, func() {
				box := ui.Box().Style(fillCenter())
				if mode == "ancestor" {
					box.Disabled(disabled)
				}
				box.Children(func() {
					el := actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
					})
					if mode == "chained" {
						el.Disabled(disabled)
					}
				})
			}, testkit.WithSize(480, 360))
			h.Advance(400 * time.Millisecond)
			if !open.Peek() || (!h.Animating() && !h.FrameRequested() && h.Timers() == 0) {
				t.Fatalf("expected active pulsing overlay: open=%v anim=%v req=%v timers=%d",
					open.Peek(), h.Animating(), h.FrameRequested(), h.Timers())
			}

			disabled.Set(true)
			h.SettleFrames(2)
			if open.Peek() || h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("disabled trigger left overlay or pulse active: open=%v anim=%v req=%v timers=%d",
					open.Peek(), h.Animating(), h.FrameRequested(), h.Timers())
			}
			before := h.Stats().Frames
			h.Advance(time.Second)
			if h.Stats().Frames != before {
				t.Fatalf("disabled cluster scheduled %d extra frames", h.Stats().Frames-before)
			}

			disabled.Set(false)
			h.Frame()
			if err := h.Click("Open"); err != nil {
				t.Fatal(err)
			}
			h.Advance(400 * time.Millisecond)
			if !open.Peek() || (!h.Animating() && !h.FrameRequested() && h.Timers() == 0) {
				t.Fatalf("reopened cluster did not resume pulse: open=%v anim=%v req=%v timers=%d",
					open.Peek(), h.Animating(), h.FrameRequested(), h.Timers())
			}
		})
	}
}
