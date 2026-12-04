package stepper_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHorizontalInlineStepperLastStepDetailStaysWithinViewport(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "plan", Title: "Plan", Detail: "Define target scope", State: status.StatusDone},
		{ID: "build", Title: "Build", Detail: "Compile release bundle", State: status.StatusDone},
		{ID: "verify", Title: "Verify", Detail: "Run automated checks", State: status.StatusRunning},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to production channels", State: status.StatusPending},
	}

	var stepperBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			stepperBounds = stepper.Stepper(c, items, stepper.Options{
				Label:        "Release steps",
				Style:        stepper.StepperNumbers,
				ReduceMotion: true,
			}).Bounds()
		})
	}, 720, 220)
	if tt.FramePending() {
		t.Fatal("initial mount left pending frame after settling")
	}

	detail, ok := tt.Find("Roll out package to production channels")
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

	// Start with an initially hidden container, then reveal, then resize across
	// minTotal (4 * 148 = 592) in both directions, and verify zero pending frames.
	hidden := true
	disabled := false
	hostW := float32(720)
	builds := 0
	var stepperBounds ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Hidden(hidden).Width(hostW).Padding(20).Children(func() {
			stepperBounds = stepper.Stepper(c, items, stepper.Options{
				Label:        "Release steps",
				Style:        stepper.StepperNumbers,
				Disabled:     disabled,
				ReduceMotion: true,
			}).Bounds()
		})
	}, 800, 220)

	// Hidden mount must not spin.
	beforeIdle := builds
	if tt.FramePending() {
		t.Fatal("initially hidden stepper left a pending frame")
	}
	tt.Advance(200 * time.Millisecond)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("hidden stepper rebuilt while idle: before=%d after=%d pending=%v", beforeIdle, builds, tt.FramePending())
	}

	// Reveal at wide width (680 > minTotal 592): converges with no extra pending frame.
	hidden = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("revealed stepper left a pending frame")
	}
	detail, ok := tt.Find("Roll out package to production channels")
	if !ok || detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("revealed wide stepper detail out of bounds: detail=%+v stepper=%+v ok=%v", detail, stepperBounds, ok)
	}

	// Window hidden / disabled must not spin.
	tt.SetWindowHidden(true)
	beforeHidden := builds
	if tt.FramePending() {
		t.Fatal("window-hidden stepper left a pending frame")
	}
	tt.Advance(200 * time.Millisecond)
	if builds != beforeHidden || tt.FramePending() {
		t.Fatalf("window-hidden stepper spun: before=%d after=%d", beforeHidden, builds)
	}
	tt.SetWindowHidden(false)
	if tt.FramePending() {
		t.Fatal("window-shown stepper left a pending frame")
	}

	// Resize across critical width (below minTotal 592, then back above).
	hostW = 460
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("narrowed stepper left a pending frame")
	}
	hostW = 740
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("widened stepper left a pending frame")
	}
	detail, ok = tt.Find("Roll out package to production channels")
	if !ok || detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("widened stepper detail out of bounds: detail=%+v stepper=%+v ok=%v", detail, stepperBounds, ok)
	}

	// Disabled state remains settled with zero pending frames.
	disabled = true
	tt.Frame()
	beforeDisabled := builds
	if tt.FramePending() {
		t.Fatal("disabled stepper left a pending frame")
	}
	tt.Advance(200 * time.Millisecond)
	if builds != beforeDisabled || tt.FramePending() {
		t.Fatalf("disabled stepper rebuilt while idle: before=%d after=%d", beforeDisabled, builds)
	}
}

func TestHorizontalInlineStepperDisabledSameFrameNarrowCalibratesWidth(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "prepare", Title: "Prepare", Detail: "Check release manifest", State: status.StatusDone},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to channels", State: status.StatusPending},
	}

	hostW := float32(750)
	disabled := false
	builds := 0
	var stepperBounds ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(hostW).Children(func() {
			stepperBounds = stepper.Stepper(c, items, stepper.Options{
				Label:        "Release steps",
				Style:        stepper.StepperNumbers,
				Disabled:     disabled,
				ReduceMotion: true,
			}).Bounds()
		})
	}, 800, 220)
	if tt.FramePending() {
		t.Fatal("initial 750 DIP mount left a pending frame")
	}

	// Narrow from 750 DIP to 400 DIP on the exact same frame Disabled becomes true.
	hostW = 400
	disabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("same-frame narrow + disabled left a pending frame")
	}

	detail, ok := tt.Find("Roll out package to channels")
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

	// Remains idle once calibrated.
	beforeIdle := builds
	tt.Advance(200 * time.Millisecond)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("disabled calibrated stepper rebuilt while idle: before=%d after=%d pending=%v", beforeIdle, builds, tt.FramePending())
	}
}
