package slider_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestElasticSliderCommitsOncePerEdit(t *testing.T) {
	value := ui.NewSignal(50.0)
	var previews, commits []float64
	h := testkit.New(t, func() {
		slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
			Label:    prop.Str("Level"),
			Step:     5,
			OnChange: func() { previews = append(previews, value.Peek()) },
			OnCommit: func() { commits = append(commits, value.Peek()) },
		})
	}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	pressXY(h, x(25), y)
	for _, v := range []float32{35, 50, 65, 80} {
		moveXY(h, x(v), y)
		if value.Peek() != float64(v) || len(commits) != 0 {
			t.Fatalf("drag at %v: live=%v, commits=%v", v, value.Peek(), commits)
		}
	}
	// Release at a new position moves the pointer before ending capture.
	releaseXY(h, x(85), y)
	h.Frame()
	if !slices.Equal(previews, []float64{25, 35, 50, 65, 80, 85}) || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("drag previews=%v, commits=%v", previews, commits)
	}

	pressXY(h, x(40), y)
	moveXY(h, x(85), y)
	releaseXY(h, x(85), y)
	clickXY(h, x(30), y)
	h.Key(0, ui.KeyRight)
	if !slices.Equal(commits, []float64{85, 30, 35}) {
		t.Fatalf("commits after return-to-start, track click and key step=%v", commits)
	}
}

func TestElasticSliderDiscardsInterruptedPreview(t *testing.T) {
	for _, interrupt := range []string{"cancel", "disable", "hide", "unmount", "remount"} {
		t.Run(interrupt, func(t *testing.T) {
			value := ui.NewSignal(50.0)
			other := ui.NewSignal(30.0)
			useOther := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			commits := 0
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					ui.Column().Hidden(hidden).Disabled(disabled).Children(func() {
						ui.DynamicOn(useOther.Get, func(alt bool) {
							sig := value
							if alt {
								sig = other
							}
							slider.ElasticSlider(sig, 0, 100, slider.ElasticSliderOptions{
								Label:    prop.Str("Level"),
								Step:     5,
								OnCommit: func() { commits++ },
							})
						})
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			x, y := r.X+r.W*.8, r.Y+r.H/2
			pressXY(h, x, y)
			if value.Peek() != 80 || commits != 0 {
				t.Fatalf("press value=%v, commits=%d", value.Peek(), commits)
			}
			switch interrupt {
			case "cancel":
				h.CancelPress()
			case "disable":
				disabled.Set(true)
			case "hide":
				hidden.Set(true)
			case "unmount":
				mounted.Set(false)
			case "remount":
				useOther.Set(true)
			}
			h.Frame()
			h.Frame()
			mounted.Set(true)
			hidden.Set(false)
			disabled.Set(false)
			h.Frame()
			moveXY(h, x+10, y)
			releaseXY(h, x+10, y)
			if value.Peek() != 50 || other.Peek() != 30 || commits != 0 {
				t.Fatalf("interrupted drag: value=%v, rebound=%v, commits=%d", value.Peek(), other.Peek(), commits)
			}
		})
	}
}

func TestElasticSliderRemountWithoutCommitDoesNotCommitOldGesture(t *testing.T) {
	value := ui.NewSignal(50.0)
	enabled := ui.NewSignal(true)
	commits := 0
	commitFn := func() { commits++ }
	h := testkit.New(t, func() {
		ui.DynamicOn(enabled.Get, func(withCommit bool) {
			var cb func()
			if withCommit {
				cb = commitFn
			}
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Level"),
				Step:     5,
				OnCommit: cb,
			})
		})
	}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	x, y := r.X+r.W*.8, r.Y+r.H/2
	pressXY(h, x, y)
	enabled.Set(false)
	h.Frame()
	releaseXY(h, x, y)
	enabled.Set(true)
	h.Frame()
	if commits != 0 {
		t.Fatalf("reinstalling the callback committed an old gesture: %d", commits)
	}
	clickXY(h, r.X+r.W*.3, y)
	if value.Peek() != 30 || commits != 1 {
		t.Fatalf("new click after reinstall: value=%v, commits=%d", value.Peek(), commits)
	}
}

func TestElasticSliderWindowInactivePreservesUnfinishedCommit(t *testing.T) {
	value := ui.NewSignal(50.0)
	var commits []float64
	h := testkit.New(t, func() {
		slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
			Label:    prop.Str("Level"),
			Step:     5,
			OnCommit: func() { commits = append(commits, value.Peek()) },
		})
	}, testkit.WithSize(400, 100))
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	pressXY(h, x(50), y)
	moveXY(h, x(80), y)
	if value.Peek() != 80 || len(commits) != 0 {
		t.Fatalf("preview before inactive: value=%g commits=%v", value.Peek(), commits)
	}
	// Losing active window appearance without releasing must not commit early
	// and must stop pending animation frames.
	h.SetWindowActive(false)
	moveXY(h, x(20), y)
	h.Frame()
	if value.Peek() != 80 || len(commits) != 0 || h.MotionPending() {
		t.Fatalf("window inactive committed early or kept animating: value=%g commits=%v pending=%t",
			value.Peek(), commits, h.MotionPending())
	}
	// Returning active and finishing the drag commits once with the final value.
	h.SetWindowActive(true)
	moveXY(h, x(85), y)
	releaseXY(h, x(85), y)
	h.Frame()
	if value.Peek() != 85 || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("finish after returning active: value=%g commits=%v", value.Peek(), commits)
	}

	// Losing keyboard focus mid-drag (SurfaceBlur) cancels the press and discards preview.
	pressXY(h, x(85), y)
	moveXY(h, x(30), y)
	h.SetFocused(false)
	h.Frame()
	if value.Peek() != 85 || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("SurfaceBlur mid-drag did not discard preview: value=%g commits=%v", value.Peek(), commits)
	}
}

func TestElasticSliderExternalWriteDuringDragWinsAndCancelsCommit(t *testing.T) {
	value := ui.NewSignal(50.0)
	commits := 0
	h := testkit.New(t, func() {
		slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
			Label:    prop.Str("Level"),
			Step:     5,
			OnCommit: func() { commits++ },
		})
	}, testkit.WithSize(400, 100))
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	pressXY(h, x(50), y)
	moveXY(h, x(80), y)
	if value.Peek() != 80 || commits != 0 {
		t.Fatalf("drag setup: value=%g commits=%d", value.Peek(), commits)
	}
	// Host replaces the bound value while pointer capture is still held.
	value.Set(25)
	h.Frame()
	if value.Peek() != 25 || commits != 0 {
		t.Fatalf("host write during drag was overwritten or emitted commit: value=%g commits=%d", value.Peek(), commits)
	}
	// Subsequent stale pointer movement and release from the superseded drag must
	// not overwrite the host's new value or emit a commit.
	moveXY(h, x(90), y)
	releaseXY(h, x(90), y)
	h.Frame()
	if value.Peek() != 25 || commits != 0 {
		t.Fatalf("superseded drag overwrote host value: value=%g commits=%d", value.Peek(), commits)
	}
	// Leaving the control settles cleanly with the host's value indicator at 25%.
	moveXY(h, x(90), r.Y+r.H+40)
	h.Advance(2 * time.Second)
	bg := h.Image().RGBAAt(4, 4)
	if h.MotionPending() || elasticPeakHeightNear(h.Image(), r, bg, x(25), 4) < 38 {
		t.Fatalf("superseded drag did not settle at host value: pending=%t", h.MotionPending())
	}
}

func TestElasticSliderOnCancelInterruptsAndGuards(t *testing.T) {
	for _, interrupt := range []string{"cancel", "disable", "hide", "window-hide", "unmount", "remount"} {
		t.Run(interrupt, func(t *testing.T) {
			value := ui.NewSignal(50.0)
			other := ui.NewSignal(30.0)
			useOther := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			commits, cancels := 0, 0
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					ui.Column().Hidden(hidden).Disabled(disabled).Children(func() {
						ui.DynamicOn(useOther.Get, func(alt bool) {
							sig := value
							if alt {
								sig = other
							}
							slider.ElasticSlider(sig, 0, 100, slider.ElasticSliderOptions{
								Label:    prop.Str("Level"),
								Step:     5,
								OnCommit: func() { commits++ },
								OnCancel: func() { cancels++ },
							})
						})
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			x, y := r.X+r.W*.8, r.Y+r.H/2
			pressXY(h, x, y)
			if value.Peek() != 80 || commits != 0 || cancels != 0 {
				t.Fatalf("press value=%v commits=%d cancels=%d", value.Peek(), commits, cancels)
			}
			switch interrupt {
			case "cancel":
				h.CancelPress()
			case "disable":
				disabled.Set(true)
			case "hide":
				hidden.Set(true)
			case "window-hide":
				h.SetWindowHidden(true)
			case "unmount":
				mounted.Set(false)
			case "remount":
				useOther.Set(true)
			}
			h.Frame()
			h.Frame()
			if value.Peek() != 50 || other.Peek() != 30 || commits != 0 || cancels != 1 {
				t.Fatalf("interrupt %s: value=%v other=%v commits=%d cancels=%d, want 50/30/0/1",
					interrupt, value.Peek(), other.Peek(), commits, cancels)
			}
			// Re-enabling and releasing must not double-fire OnCancel or commit.
			mounted.Set(true)
			hidden.Set(false)
			disabled.Set(false)
			h.SetWindowHidden(false)
			h.Frame()
			releaseXY(h, x, y)
			h.Frame()
			if value.Peek() != 50 || commits != 0 || cancels != 1 {
				t.Fatalf("after recovery %s: value=%v commits=%d cancels=%d", interrupt, value.Peek(), commits, cancels)
			}
		})
	}

	t.Run("no-cancel-on-commit-unchanged-or-external-write", func(t *testing.T) {
		value := ui.NewSignal(50.0)
		commits, cancels := 0, 0
		h := testkit.New(t, func() {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Level"),
				Step:     5,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
		r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
		x := func(v float32) float32 { return r.X + r.W*v/100 }
		y := r.Y + r.H/2

		// Normal commit does not fire OnCancel.
		pressXY(h, x(50), y)
		moveXY(h, x(75), y)
		releaseXY(h, x(75), y)
		h.Frame()
		if value.Peek() != 75 || commits != 1 || cancels != 0 {
			t.Fatalf("normal commit: value=%v commits=%d cancels=%d", value.Peek(), commits, cancels)
		}

		// Canceling when value never changed from drag start does not fire OnCancel.
		pressXY(h, x(75), y)
		h.CancelPress()
		h.Frame()
		if value.Peek() != 75 || commits != 1 || cancels != 0 {
			t.Fatalf("unchanged cancel: value=%v commits=%d cancels=%d", value.Peek(), commits, cancels)
		}

		// External write mid-drag preserves new host value and suppresses OnCancel.
		pressXY(h, x(75), y)
		moveXY(h, x(40), y)
		value.Set(20)
		h.Frame()
		releaseXY(h, x(40), y)
		h.Frame()
		if value.Peek() != 20 || commits != 1 || cancels != 0 {
			t.Fatalf("external write: value=%v commits=%d cancels=%d", value.Peek(), commits, cancels)
		}
	})
}
