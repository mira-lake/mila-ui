package composer_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueOverviewResizesWhileOpen(t *testing.T) {
	var state composer.State
	t.Cleanup(state.Close)
	state.EnqueueBlock("alpha", nil, nil)
	tt := testkit.NewToolbar(t, 300, 540, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	})
	click(t, tt, "Manage queue and batch merge")
	tt.MustFocus("Clear all")
	made := tt.Stats().Made
	width := func() float32 {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 alpha")
		if !ok {
			t.Fatal("missing overview row")
		}
		if !tt.Focused("Clear all") {
			t.Error("lost focused action during resize")
		}
		if n := tt.Stats().Made - made; n != 0 {
			t.Errorf("resize created %d nodes", n)
		}
		return row.Bounds.W
	}
	compact := width()
	tt.Resize(390, 540)
	if wide := width(); wide <= compact {
		t.Fatalf("overview did not grow with available room: %v to %v", compact, wide)
	}
	tt.Resize(300, 540)
	if got := width(); got != compact {
		t.Fatalf("overview did not shrink: %v, want %v", got, compact)
	}
}

func TestQueueScrollReleasesRemovalAnchor(t *testing.T) {
	f, tt := setupOrchestration(t, 490, 480, func(f *orchFixture) {
		for _, name := range []string{"alpha", "beta", "gamma", "delta", "epsilon"} {
			f.state.EnqueueBlock(name, nil, nil)
		}
	})
	t.Cleanup(f.state.Close)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	center := func(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }
	tt.Scroll(center(queuePillBounds(t, tt, "#1 alpha")), 2000, 0)
	last := queuePillBounds(t, tt, "#5 epsilon")
	prev := queuePillBounds(t, tt, "#4 delta")
	tt.MoveTo(center(prev))
	click(t, tt, "Remove block")
	if got := queuePillBounds(t, tt, "#4 epsilon"); got != prev {
		t.Fatalf("successor moved: %v, want %v", got, prev)
	}
	tt.Scroll(center(prev), -30, 0)
	tt.Scroll(center(prev), 2000, 0)
	if got := queuePillBounds(t, tt, "#4 epsilon"); got != last {
		t.Fatalf("stale space at scroll end: %v, want %v", got, last)
	}
}

func TestQueueDragWithinTargetKeepsBindingsLocal(t *testing.T) {
	moves := func(n int) int {
		f, tt := setupOrchestration(t, 960, 480, func(f *orchFixture) {
			for i := range n {
				f.state.EnqueueBlock(fmt.Sprintf("item%d", i), nil, nil)
			}
		})
		t.Cleanup(f.state.Close)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		src := queuePillBounds(t, tt, "#1 item0")
		next := queuePillBounds(t, tt, "#2 item1")
		y := src.Y + src.H/2
		tt.Press(ui.Point{X: src.X + 12, Y: y}, 0)
		x := next.X + next.W/2
		tt.MoveTo(ui.Point{X: x, Y: y})
		from := queuePillBounds(t, tt, "#1 item0")
		before := tt.Stats().Bindings
		tt.MoveTo(ui.Point{X: x + 2, Y: y})
		delta := tt.Stats().Bindings - before
		if to := queuePillBounds(t, tt, "#1 item0"); to.X != from.X+2 {
			t.Fatal("the source did not follow the pointer")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Release(ui.Point{X: x + 2, Y: y})
		return delta
	}
	short, long := moves(4), moves(40)
	t.Logf("binding runs for one move: short=%d long=%d", short, long)
	if long > short {
		t.Fatalf("move within one target ran %d bindings on long rail vs %d on short rail", long, short)
	}
}

func TestQueueCheckboxFeedback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			state.EnqueueBlock("alpha", nil, nil)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(24)).Children(func() {
					composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
				})
			}, 740, 550)
			click(t, tt, "Manage queue and batch merge")
			tt.Advance(200 * time.Millisecond)
			row, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 alpha")
			if !ok {
				t.Fatal("missing overview checkbox")
			}
			r := row.Bounds
			at := ui.Point{X: r.X + 15, Y: r.Y + r.H/2}
			edge := func() bool {
				img := tt.Image()
				y := int(at.Y)
				bg := img.RGBAAt(int(at.X), y)
				ink := theme.Composite(app.Tokens().Border.Strong, s.RGB(bg.R, bg.G, bg.B))
				for x := int(r.X) + 4; x < int(r.X)+11; x++ {
					if testkit.ColorNear(img.RGBAAt(x, y), ink) {
						return true
					}
				}
				return false
			}
			if edge() {
				t.Fatal("checkbox unexpectedly hot before hover")
			}
			tt.MoveTo(at)
			if !edge() {
				t.Error("checkbox missing hover border")
			}
			img := tt.Image()
			tt.Press(at, 0)
			tt.Advance(100 * time.Millisecond)
			pressed := tt.Image()
			changed := false
			for x := int(r.X) + 4; x < int(r.X)+11; x++ {
				y := int(at.Y)
				if img.RGBAAt(x, y) != pressed.RGBAAt(x, y) {
					changed = true
				}
			}
			if !changed {
				t.Error("checkbox missing press feedback")
			}
			tt.Release(at)
		})
	}
}
