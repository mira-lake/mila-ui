package stepper_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperIconsStyleShowsIconOnPendingUnknownAndCheckOnDone(t *testing.T) {
	cropMarker := func(t *testing.T, item stepper.StepItem) []byte {
		t.Helper()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Padding(8)).Children(func() {
				stepper.Stepper([]stepper.StepItem{item}, stepper.Options{Style: stepper.Icons})
			})
		}, testkit.WithSize(280, 80), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		img := h.Image()
		// Crop the 32x32 leading region containing the step marker.
		out := make([]byte, 0, 32*32*4)
		for y := 8; y < 40; y++ {
			for x := 8; x < 40; x++ {
				p := img.RGBAAt(x, y)
				out = append(out, p.R, p.G, p.B, p.A)
			}
		}
		return out
	}

	pendingWithIcon := cropMarker(t, stepper.StepItem{ID: "s", Title: "Step", State: status.Pending, Icon: icons.Star()})
	unknownWithIcon := cropMarker(t, stepper.StepItem{ID: "s", Title: "Step", State: status.Unknown, Icon: icons.Star()})
	unknownNoIcon := cropMarker(t, stepper.StepItem{ID: "s", Title: "Step", State: status.Unknown})
	if bytes.Equal(unknownWithIcon, unknownNoIcon) {
		t.Fatal("stepper.Icons dropped supplied Icon on Unknown step and fell back to minus")
	}
	if !bytes.Equal(unknownWithIcon, pendingWithIcon) {
		t.Fatal("stepper.Icons rendered Unknown step differently from Pending step with the same Icon")
	}

	doneWithIcon := cropMarker(t, stepper.StepItem{ID: "s", Title: "Step", State: status.Done, Icon: icons.Star()})
	doneNoIcon := cropMarker(t, stepper.StepItem{ID: "s", Title: "Step", State: status.Done})
	if !bytes.Equal(doneWithIcon, doneNoIcon) {
		t.Fatal("stepper.Icons replaced Done checkmark with supplied Icon")
	}
}

func TestStepperStateSetCurrentDoesNotInvalidateStepItems(t *testing.T) {
	var st stepper.State
	if err := st.Replace([]stepper.StepItem{
		{ID: "a", Title: "First", State: status.Done},
		{ID: "b", Title: "Second", State: status.Pending},
	}, "a"); err != nil {
		t.Fatal(err)
	}

	itemsReads := 0
	currentReads := 0
	h := testkit.New(t, func() {
		ui.Effect(func() {
			_ = st.StepItems()
			itemsReads++
		})
		ui.Effect(func() {
			_ = st.Current()
			currentReads++
		})
	}, testkit.WithSize(200, 100), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	beforeItems := itemsReads
	beforeCurrent := currentReads
	if !st.SetCurrent("b") {
		t.Fatal("SetCurrent failed")
	}
	h.Frame()

	if currentReads <= beforeCurrent {
		t.Fatalf("SetCurrent did not notify Current observers: before=%d after=%d", beforeCurrent, currentReads)
	}
	if itemsReads != beforeItems {
		t.Fatalf("SetCurrent unnecessarily re-triggered StepItems observers: before=%d after=%d", beforeItems, itemsReads)
	}
}

func TestStepperCurrentVisualFeedbackAcrossLayoutsAndStates(t *testing.T) {
	type layoutCase struct {
		name        string
		vertical    bool
		labelsBelow bool
		style       stepper.Style
		interactive bool
	}
	layouts := []layoutCase{
		{"vertical-interactive", true, false, stepper.Numbers, true},
		{"vertical-readonly", true, false, stepper.Numbers, false},
		{"inline-interactive", false, false, stepper.Numbers, true},
		{"inline-readonly", false, false, stepper.Numbers, false},
		{"below-interactive", false, true, stepper.Numbers, true},
		{"below-readonly", false, true, stepper.Numbers, false},
		{"dots-interactive", false, false, stepper.Dots, true},
		{"dots-readonly", false, false, stepper.Dots, false},
	}
	states := []struct {
		name  string
		state status.State
	}{
		{"pending", status.Pending},
		{"failed", status.Failed},
		{"running", status.Running},
		{"done", status.Done},
	}
	for _, lc := range layouts {
		for _, sc := range states {
			t.Run(lc.name+"/"+sc.name, func(t *testing.T) {
				cur := ui.NewSignal("a")
				items := []stepper.StepItem{
					{ID: "a", Title: "Alpha", State: sc.state},
					{ID: "b", Title: "Beta", State: sc.state},
				}
				opts := stepper.Options{
					Current:     cur.Get,
					Vertical:    lc.vertical,
					LabelsBelow: lc.labelsBelow,
					Style:       lc.style,
				}
				if lc.interactive {
					opts.OnSelect = func(string) {}
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
						stepper.Stepper(items, opts)
					})
				}, testkit.WithSize(460, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SettleFrames(2)

				before := bytes.Clone(h.Image().Pix)
				cur.Set("b")
				h.SettleFrames(2)
				after := h.Image().Pix
				if bytes.Equal(before, after) {
					t.Fatalf("%s/%s: moving Current from a to b produced identical pixels", lc.name, sc.name)
				}
			})
		}
	}
}

func TestStepperNoOpMutationsAndSingleDetailUpdateAllocs(t *testing.T) {
	for _, count := range []int{4, 32, 128} {
		t.Run(fmt.Sprintf("steps=%d", count), func(t *testing.T) {
			var model stepper.State
			items := make([]stepper.StepItem, count)
			for i := range count {
				items[i] = stepper.StepItem{
					ID:     fmt.Sprintf("step-%03d", i),
					Title:  fmt.Sprintf("Step %d", i+1),
					Detail: fmt.Sprintf("Detail %d", i+1),
					State:  status.Pending,
				}
			}
			if err := model.Replace(items, "step-000"); err != nil {
				t.Fatal(err)
			}
			currentCalls := 0
			h := testkit.New(t, func() {
				stepper.Stepper(model.StepItems, stepper.Options{
					Current: func() string {
						currentCalls++
						return model.Current()
					},
					OnSelect: func(string) {},
				})
			}, testkit.WithSize(720, 160), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			updateSame := testing.AllocsPerRun(5, func() {
				model.Update("step-000", status.Pending, "Detail 1")
				h.Frame()
			})
			beforeCurCalls := currentCalls
			setCurSame := testing.AllocsPerRun(5, func() {
				model.SetCurrent("step-000")
				h.Frame()
			})
			curCallsDelta := currentCalls - beforeCurCalls

			replaceSame := testing.AllocsPerRun(5, func() {
				if err := model.Replace(items, "step-000"); err != nil {
					t.Fatal(err)
				}
				h.Frame()
			})

			flip := false
			oneDetail := testing.AllocsPerRun(5, func() {
				flip = !flip
				if flip {
					model.Update("step-000", status.Pending, "Detail 1 alt")
				} else {
					model.Update("step-000", status.Pending, "Detail 1")
				}
				h.Frame()
			})

			t.Logf("steps=%d allocs: updateSame=%.1f setCurSame=%.1f (curCalls=%d) replaceSame=%.1f oneDetail=%.1f",
				count, updateSame, setCurSame, curCallsDelta, replaceSame, oneDetail)

			if updateSame != 0 {
				t.Errorf("steps=%d: no-op Update allocated %.1f objects, want 0", count, updateSame)
			}
			if setCurSame != 0 || curCallsDelta != 0 {
				t.Errorf("steps=%d: no-op SetCurrent allocated %.1f objects (curCalls=%d), want 0", count, setCurSame, curCallsDelta)
			}
			if count == 128 && oneDetail > 40 {
				t.Errorf("steps=128: single-step Detail update allocated %.1f objects, want <= 40", oneDetail)
			}
		})
	}
}

func TestStepperDisabledStepKeepsRunningAnimationConsistentAcrossLayouts(t *testing.T) {
	type layoutCase struct {
		name        string
		vertical    bool
		labelsBelow bool
		style       stepper.Style
		interactive bool
	}
	layouts := []layoutCase{
		{"inline-interactive", false, false, stepper.Numbers, true},
		{"below-interactive", false, true, stepper.Numbers, true},
		{"dots-interactive", false, false, stepper.Dots, true},
		{"vertical-interactive", true, false, stepper.Numbers, true},
		{"readonly", false, false, stepper.Numbers, false},
	}
	for _, lc := range layouts {
		t.Run(lc.name, func(t *testing.T) {
			stepperDisabled := ui.NewSignal(false)
			items := []stepper.StepItem{
				{ID: "run", Title: "Running", State: status.Running, Disabled: true},
			}
			opts := stepper.Options{
				Vertical:    lc.vertical,
				LabelsBelow: lc.labelsBelow,
				Style:       lc.style,
			}
			if lc.interactive {
				opts.OnSelect = func(string) {}
			}
			h := testkit.New(t, func() {
				stepper.Stepper(items, opts).Disabled(stepperDisabled)
			}, testkit.WithSize(320, 140))
			h.SettleFrames(2)

			before := bytes.Clone(h.Image().Pix)
			h.Advance(180 * time.Millisecond)
			if bytes.Equal(before, h.Image().Pix) {
				t.Fatalf("%s: disabled step paused running status animation", lc.name)
			}

			// Whole-stepper disable must still pause the running animation promptly.
			stepperDisabled.Set(true)
			h.SettleFrames(2)
			snap := bytes.Clone(h.Image().Pix)
			h.Advance(200 * time.Millisecond)
			if !bytes.Equal(snap, h.Image().Pix) || h.Timers() != 0 || h.FrameRequested() {
				t.Fatalf("%s: whole-stepper disable failed to pause running animation (timers=%d frame=%v)",
					lc.name, h.Timers(), h.FrameRequested())
			}
		})
	}
}

func TestStepperStateReplaceAtomicSnapshotAndNoOpSubscribers(t *testing.T) {
	t.Run("step-items-observer-sees-consistent-current-and-survives-reentrancy", func(t *testing.T) {
		var st stepper.State
		if err := st.Replace([]stepper.StepItem{{ID: "a", Title: "A", State: status.Pending}}, "a"); err != nil {
			t.Fatal(err)
		}

		type pair struct{ firstID, currentID string }
		var seen []pair
		reenter := false
		h := testkit.New(t, func() {
			ui.WatchFunc(st.StepItems, func(items, _ []stepper.StepItem) {
				if len(items) == 0 {
					return
				}
				cur := st.Current()
				seen = append(seen, pair{items[0].ID, cur})
				if reenter && items[0].ID == "b" {
					reenter = false
					if err := st.Replace([]stepper.StepItem{{ID: "c", Title: "C", State: status.Done}}, "c"); err != nil {
						t.Errorf("reentrant Replace failed: %v", err)
					}
				}
			}, nil)
		}, testkit.WithSize(200, 100), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		seen = nil

		// Direct Replace outside an event batch must update both fields before waking observers.
		if err := st.Replace([]stepper.StepItem{{ID: "b", Title: "B", State: status.Running}}, "b"); err != nil {
			t.Fatal(err)
		}
		for _, p := range seen {
			if p.firstID != p.currentID {
				t.Fatalf("StepItems observer saw torn snapshot: %+v (all=%+v)", p, seen)
			}
		}

		// Re-entrant Replace inside observer must not be overwritten by the outer Replace.
		if err := st.Replace([]stepper.StepItem{{ID: "a", Title: "A", State: status.Pending}}, "a"); err != nil {
			t.Fatal(err)
		}
		reenter = true
		if err := st.Replace([]stepper.StepItem{{ID: "b", Title: "B", State: status.Running}}, "b"); err != nil {
			t.Fatal(err)
		}
		if items := st.StepItems(); len(items) != 1 || items[0].ID != "c" || st.Current() != "c" {
			t.Fatalf("outer Replace clobbered reentrant Replace: items=%+v current=%q", items, st.Current())
		}
	})

	t.Run("identical-replace-does-not-notify-subscribers", func(t *testing.T) {
		var st stepper.State
		items := []stepper.StepItem{
			{ID: "a", Title: "First", State: status.Done},
			{ID: "b", Title: "Second", State: status.Pending},
		}
		if err := st.Replace(items, "a"); err != nil {
			t.Fatal(err)
		}

		itemsReads := 0
		currentReads := 0
		h := testkit.New(t, func() {
			ui.Effect(func() {
				_ = st.StepItems()
				itemsReads++
			})
			ui.Effect(func() {
				_ = st.Current()
				currentReads++
			})
		}, testkit.WithSize(200, 100), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		beforeItems, beforeCurrent := itemsReads, currentReads
		if err := st.Replace(items, "a"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if itemsReads != beforeItems || currentReads != beforeCurrent {
			t.Fatalf("identical Replace notified subscribers: items %d->%d current %d->%d",
				beforeItems, itemsReads, beforeCurrent, currentReads)
		}
	})
}
