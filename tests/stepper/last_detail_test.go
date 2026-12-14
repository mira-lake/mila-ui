package stepper_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestHorizontalInlineStepperLastStepDetailStaysWithinViewport(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "plan", Title: "Plan", Detail: "Define target scope", State: status.StatusDone},
		{ID: "build", Title: "Build", Detail: "Compile release bundle", State: status.StatusDone},
		{ID: "verify", Title: "Verify", Detail: "Run automated checks", State: status.StatusRunning},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to production channels", State: status.StatusPending},
	}

	var stepperEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			stepperEl = stepper.Stepper(items, stepper.Options{
				Label: prop.Str("Release steps"),
				Style: stepper.StepperNumbers,
			})
		})
	}, testkit.WithSize(720, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("initial mount left pending frame after settling")
	}
	stepperBounds := stepperEl.Bounds()

	detail, ok := h.Find("Roll out package to production channels")
	if !ok {
		t.Fatal("missing last step detail text")
	}
	if detail.W < 100 {
		t.Fatalf("last step detail collapsed too narrow: %+v (stepper=%+v)", detail, stepperBounds)
	}
	if detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("last step detail overflowed stepper right edge: detail=%+v stepper=%+v", detail, stepperBounds)
	}
}

func TestHorizontalInlineStepperWidthCalibrationResizeHideAndIdle(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "plan", Title: "Plan", Detail: "Scope", State: status.StatusDone},
		{ID: "build", Title: "Build", Detail: "Compile", State: status.StatusDone},
		{ID: "verify", Title: "Verify", Detail: "Check", State: status.StatusPending},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to production channels", State: status.StatusPending},
	}

	hidden := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	hostW := ui.NewSignal(float32(720))
	var stepperEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Style(
			s.Width(func() s.Length { return s.Px(hostW.Get()) }),
			s.Padding(20),
		).Children(func() {
			stepperEl = stepper.Stepper(items, stepper.Options{
				Label: prop.Str("Release steps"),
				Style: stepper.StepperNumbers,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(800, 220), testkit.WithReduceMotion(true))

	// Hidden mount must not spin.
	if h.FrameRequested() {
		t.Fatal("initially hidden stepper left a pending frame")
	}
	h.AssertBudget("hidden-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
	if h.FrameRequested() {
		t.Fatal("hidden stepper spun while idle")
	}

	// Reveal at wide width (680 > minTotal 592): converges with no extra pending frame.
	hidden.Set(false)
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("revealed stepper left a pending frame")
	}
	stepperBounds := stepperEl.Bounds()
	detail, ok := h.Find("Roll out package to production channels")
	if !ok || detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("revealed wide stepper detail out of bounds: detail=%+v stepper=%+v ok=%v", detail, stepperBounds, ok)
	}

	// Window hidden must not spin.
	h.SetWindowHidden(true)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("window-hidden stepper left a pending frame")
	}
	h.AssertBudget("window-hidden-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
	h.SetWindowHidden(false)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("window-shown stepper left a pending frame")
	}

	// Resize across critical width (below minTotal 592, then back above).
	hostW.Set(460)
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("narrowed stepper left a pending frame")
	}
	hostW.Set(740)
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("widened stepper left a pending frame")
	}
	stepperBounds = stepperEl.Bounds()
	detail, ok = h.Find("Roll out package to production channels")
	if !ok || detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("widened stepper detail out of bounds: detail=%+v stepper=%+v ok=%v", detail, stepperBounds, ok)
	}

	// Disabled state remains settled with zero pending frames.
	disabled.Set(true)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("disabled stepper left a pending frame")
	}
	h.AssertBudget("disabled-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
}

func TestHorizontalInlineStepperDisabledSameFrameNarrowCalibratesWidth(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "prepare", Title: "Prepare", Detail: "Check release manifest", State: status.StatusDone},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to channels", State: status.StatusPending},
	}

	hostW := ui.NewSignal(float32(750))
	disabled := ui.NewSignal(false)
	var stepperEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(hostW.Get()) })).Children(func() {
			stepperEl = stepper.Stepper(items, stepper.Options{
				Label: prop.Str("Release steps"),
				Style: stepper.StepperNumbers,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(800, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("initial 750 DIP mount left a pending frame")
	}

	// Narrow from 750 DIP to 400 DIP on the exact same frame Disabled becomes true.
	hostW.Set(400)
	disabled.Set(true)
	h.SettleFrames(2)
	if h.FrameRequested() {
		t.Fatal("same-frame narrow + disabled left a pending frame")
	}
	stepperBounds := stepperEl.Bounds()

	detail, ok := h.Find("Roll out package to channels")
	if !ok {
		t.Fatal("missing last step detail text after narrowing while disabled")
	}
	visibleLeft := max(detail.X, stepperBounds.X)
	visibleRight := min(detail.X+detail.W, stepperBounds.X+stepperBounds.W)
	visibleW := visibleRight - visibleLeft
	if visibleW <= 0 {
		t.Fatalf("last step detail has zero visible width after 750->400 same-frame disable: detail=%+v stepper=%+v", detail, stepperBounds)
	}
	if detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("last step detail overflowed 400 DIP disabled stepper right edge: detail=%+v stepper=%+v", detail, stepperBounds)
	}

	h.AssertBudget("disabled-calibrated-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
}
