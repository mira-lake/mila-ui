package slider_test

import (
	"slices"
	"testing"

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
