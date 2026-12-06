package slider_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestElasticSliderCommitsOncePerEdit(t *testing.T) {
	value := 50.0
	var previews, commits []float64
	tt := ui.NewTester(func(c *ui.Context) {
		slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{
			Label:        "Level",
			Step:         5,
			ReduceMotion: true,
			OnChange:     func() { previews = append(previews, value) },
			OnCommit:     func() { commits = append(commits, value) },
		})
	}, 400, 100)
	r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	tt.Press(x(25), y)
	for _, v := range []float32{35, 50, 65, 80} {
		tt.Move(x(v), y)
		if value != float64(v) || len(commits) != 0 {
			t.Fatalf("drag at %v: live=%v, commits=%v", v, value, commits)
		}
	}
	// The release itself moves the pointer again. MyGo applies this last
	// sample before ending capture, even though no Move event drew it.
	tt.Release(x(85), y)
	tt.Frame()
	if !slices.Equal(previews, []float64{25, 35, 50, 65, 80, 85}) || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("drag previews=%v, commits=%v", previews, commits)
	}

	tt.Press(x(40), y)
	tt.Move(x(85), y)
	tt.Release(x(85), y)
	tt.ClickAt(x(30), y)
	tt.Key(0, ui.KeyRight)
	if !slices.Equal(commits, []float64{85, 30, 35}) {
		t.Fatalf("commits after return-to-start, track click and key step=%v", commits)
	}
}

func TestElasticSliderDiscardsInterruptedPreview(t *testing.T) {
	for _, interrupt := range []string{"cancel", "disable", "hide", "unmount", "rebind"} {
		t.Run(interrupt, func(t *testing.T) {
			value, other := 50.0, 30.0
			source := &value
			mounted, hidden, disabled := true, false, false
			commits := 0
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					ui.Column(c).Hidden(hidden).Disabled(disabled).Children(func() {
						slider.ElasticSlider(c, source, 0, 100, slider.ElasticSliderOptions{
							Label: "Level", Step: 5, ReduceMotion: true,
							OnCommit: func() { commits++ },
						})
					})
				}
			}, 400, 100)
			r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
			x, y := r.X+r.W*.8, r.Y+r.H/2
			tt.Press(x, y)
			if value != 80 || commits != 0 {
				t.Fatalf("press value=%v, commits=%d", value, commits)
			}
			switch interrupt {
			case "cancel":
				tt.CancelPress()
			case "disable":
				disabled = true
			case "hide":
				hidden = true
			case "unmount":
				mounted = false
			case "rebind":
				source = &other
			}
			tt.Frame()
			tt.Frame()
			mounted, hidden, disabled = true, false, false
			tt.Frame()
			tt.Move(x+10, y)
			tt.Release(x+10, y)
			if value != 50 || other != 30 || commits != 0 {
				t.Fatalf("interrupted drag: value=%v, rebound=%v, commits=%d", value, other, commits)
			}
		})
	}
}

func TestElasticSliderDoesNotCommitAWithdrawnCallback(t *testing.T) {
	value := 50.0
	enabled, commits := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		opts := slider.ElasticSliderOptions{Label: "Level", Step: 5, ReduceMotion: true}
		if enabled {
			opts.OnCommit = func() { commits++ }
		}
		slider.ElasticSlider(c, &value, 0, 100, opts)
	}, 400, 100)
	r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
	x, y := r.X+r.W*.8, r.Y+r.H/2
	tt.Press(x, y)
	enabled = false
	tt.Frame()
	tt.Release(x, y)
	enabled = true
	tt.Frame()
	if commits != 0 {
		t.Fatalf("reinstalling the callback committed an old gesture: %d", commits)
	}
	tt.ClickAt(r.X+r.W*.3, y)
	if value != 30 || commits != 1 {
		t.Fatalf("new click after reinstall: value=%v, commits=%d", value, commits)
	}
}

func TestElasticSliderWindowInactivePreservesUnfinishedCommit(t *testing.T) {
	value := 50.0
	var commits []float64
	tt := ui.NewTester(func(c *ui.Context) {
		slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{
			Label:    "Level",
			Step:     5,
			OnCommit: func() { commits = append(commits, value) },
		})
	}, 400, 100)
	r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	tt.Press(x(50), y)
	tt.Move(x(80), y)
	if value != 80 || len(commits) != 0 {
		t.Fatalf("preview before inactive: value=%g commits=%v", value, commits)
	}
	// Losing active window appearance without releasing must not commit early
	// and must stop pending animation frames.
	tt.SetWindowActive(false)
	tt.Frame()
	if value != 80 || len(commits) != 0 || tt.FramePending() {
		t.Fatalf("window inactive committed early or kept animating: value=%g commits=%v pending=%t",
			value, commits, tt.FramePending())
	}
	// Returning active and finishing the drag commits once with the final value.
	tt.SetWindowActive(true)
	tt.Move(x(85), y)
	tt.Release(x(85), y)
	tt.Frame()
	if value != 85 || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("finish after returning active: value=%g commits=%v", value, commits)
	}

	// Losing keyboard focus mid-drag (SurfaceBlur) cancels the press and discards preview.
	tt.Press(x(85), y)
	tt.Move(x(30), y)
	tt.SetFocused(false)
	tt.Frame()
	if value != 85 || !slices.Equal(commits, []float64{85}) {
		t.Fatalf("SurfaceBlur mid-drag did not discard preview: value=%g commits=%v", value, commits)
	}
}

func TestElasticSliderExternalWriteDuringDragWinsAndCancelsCommit(t *testing.T) {
	value := 50.0
	commits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{
			Label:    "Level",
			Step:     5,
			OnCommit: func() { commits++ },
		})
	}, 400, 100)
	r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
	x := func(v float32) float32 { return r.X + r.W*v/100 }
	y := r.Y + r.H/2

	tt.Press(x(50), y)
	tt.Move(x(80), y)
	if value != 80 || commits != 0 {
		t.Fatalf("drag setup: value=%g commits=%d", value, commits)
	}
	// Host replaces the bound float64 value while pointer capture is still held.
	value = 25
	tt.Frame()
	if value != 25 || commits != 0 {
		t.Fatalf("host write during drag was overwritten or emitted commit: value=%g commits=%d", value, commits)
	}
	// Subsequent stale pointer movement and release from the superseded drag must
	// not overwrite the host's new value or emit a commit.
	tt.Move(x(90), y)
	tt.Release(x(90), y)
	tt.Frame()
	if value != 25 || commits != 0 {
		t.Fatalf("superseded drag overwrote host value: value=%g commits=%d", value, commits)
	}
	// Leaving the control settles cleanly with the host's value indicator at 25%.
	tt.Move(x(90), r.Y+r.H+40)
	tt.Advance(2 * time.Second)
	bg := tt.Image().RGBAAt(4, 4)
	if tt.FramePending() || elasticPeakHeightNear(tt.Image(), r, bg, x(25), 4) < 38 {
		t.Fatalf("superseded drag did not settle at host value: pending=%t", tt.FramePending())
	}
}

func TestElasticSliderOnCancelInterruptsAndGuards(t *testing.T) {
	for _, interrupt := range []string{"cancel", "disable", "hide", "window-hide", "unmount", "rebind"} {
		t.Run(interrupt, func(t *testing.T) {
			value, other := 50.0, 30.0
			source := &value
			mounted, hidden, disabled := true, false, false
			commits, cancels := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					ui.Column(c).Hidden(hidden).Disabled(disabled).Children(func() {
						slider.ElasticSlider(c, source, 0, 100, slider.ElasticSliderOptions{
							Label: "Level", Step: 5, ReduceMotion: true,
							OnCommit: func() { commits++ },
							OnCancel: func() { cancels++ },
						})
					})
				}
			}, 400, 100)
			r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
			x, y := r.X+r.W*.8, r.Y+r.H/2
			tt.Press(x, y)
			if value != 80 || commits != 0 || cancels != 0 {
				t.Fatalf("press value=%v commits=%d cancels=%d", value, commits, cancels)
			}
			switch interrupt {
			case "cancel":
				tt.CancelPress()
			case "disable":
				disabled = true
			case "hide":
				hidden = true
			case "window-hide":
				tt.SetWindowHidden(true)
			case "unmount":
				mounted = false
			case "rebind":
				source = &other
			}
			tt.Frame()
			tt.Frame()
			if value != 50 || other != 30 || commits != 0 || cancels != 1 {
				t.Fatalf("interrupt %s: value=%v other=%v commits=%d cancels=%d, want 50/30/0/1",
					interrupt, value, other, commits, cancels)
			}
			// Re-enabling and releasing must not double-fire OnCancel or commit.
			mounted, hidden, disabled = true, false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Release(x, y)
			tt.Frame()
			if value != 50 || commits != 0 || cancels != 1 {
				t.Fatalf("after recovery %s: value=%v commits=%d cancels=%d", interrupt, value, commits, cancels)
			}
		})
	}

	t.Run("no-cancel-on-commit-unchanged-or-external-write", func(t *testing.T) {
		value := 50.0
		commits, cancels := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{
				Label: "Level", Step: 5, ReduceMotion: true,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		}, 400, 100)
		r := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
		x := func(v float32) float32 { return r.X + r.W*v/100 }
		y := r.Y + r.H/2

		// Normal commit does not fire OnCancel.
		tt.Press(x(50), y)
		tt.Move(x(75), y)
		tt.Release(x(75), y)
		tt.Frame()
		if value != 75 || commits != 1 || cancels != 0 {
			t.Fatalf("normal commit: value=%v commits=%d cancels=%d", value, commits, cancels)
		}

		// Canceling when value never changed from drag start does not fire OnCancel.
		tt.Press(x(75), y)
		tt.CancelPress()
		tt.Frame()
		if value != 75 || commits != 1 || cancels != 0 {
			t.Fatalf("unchanged cancel: value=%v commits=%d cancels=%d", value, commits, cancels)
		}

		// External write mid-drag preserves new host value and suppresses OnCancel.
		tt.Press(x(75), y)
		tt.Move(x(40), y)
		value = 20
		tt.Frame()
		tt.Release(x(40), y)
		tt.Frame()
		if value != 20 || commits != 1 || cancels != 0 {
			t.Fatalf("external write: value=%v commits=%d cancels=%d", value, commits, cancels)
		}
	})
}
