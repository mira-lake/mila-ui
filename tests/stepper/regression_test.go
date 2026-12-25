package stepper_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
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
