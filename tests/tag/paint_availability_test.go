package tag_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestSpinningIconPaintAvailability(t *testing.T) {
	for _, kind := range []string{"tag", "checkable"} {
		t.Run(kind, func(t *testing.T) {
			on := ui.NewSignal(true)
			paused := ui.NewSignal("")
			left := ui.NewSignal(float32(0))
			top := ui.NewSignal(float32(0))
			const clipW, clipH = float32(160), float32(64)

			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					scroll := ui.ScrollView().
						Style(s.Size(s.Px(clipW), s.Px(clipH)), s.Overflow(s.ScrollBoth)).
						Scrollbars(false)
					scroll.Disabled(func() bool { return paused.Get() == "ancestor" || paused.Get() == "late ancestor" })
					scroll.Children(func() {
						o := tag.Options{
							Icon:         icons.ArrowRight(),
							Spin:         true,
							DisabledFunc: func() bool { return paused.Get() == "explicit" },
						}
						var el ui.Element
						if kind == "tag" {
							el = tag.Tag("Active", o)
						} else {
							el = tag.CheckableTag(on, "Active", o)
						}
						el.Style(
							s.Position(s.Absolute),
							s.Dynamic(func() s.Attr { return s.Of(s.Left(left.Get()), s.Top(top.Get())) }),
						)
						if kind == "tag" {
							// Chained disabled applied after construction.
							el.Disabled(func() bool { return paused.Get() == "explicit" || paused.Get() == "chained" })
						} else {
							el.Disabled(func() bool { return paused.Get() == "explicit" || paused.Get() == "chained" })
						}
					})
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"} {
				paused.Set(reason)
				switch reason {
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					tt.SetWindowHidden(true)
				case "past right":
					left.Set(clipW + 2)
				case "past bottom":
					top.Set(clipH + 2)
				}
				tt.SettleFrames(2)
				if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
					t.Fatalf("%s: expected zero timers/frames when paused, got timers=%d frameRequested=%v animating=%v",
						reason, tt.Timers(), tt.FrameRequested(), tt.Animating())
				}
				beforePainted := tt.Stats().Painted
				tt.Advance(250 * time.Millisecond)
				if got := tt.Stats().Painted - beforePainted; got != 0 {
					t.Fatalf("%s: %d extra painted nodes while paused", reason, got)
				}

				paused.Set("")
				left.Set(0)
				top.Set(0)
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				tt.Frame()
				beforePainted = tt.Stats().Painted
				tt.Advance(250 * time.Millisecond)
				if tt.Stats().Painted == beforePainted {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		tt := testkit.New(t, func() {
			motion.Adopt(ui.NewSignal(motion.Policy{MaxFPS: fps}))
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				tag.Tag("Spin", tag.Options{Icon: icons.ArrowRight(), Spin: true})
			})
		}, testkit.WithSize(400, 250))

		tt.Advance(time.Second)
		// Pure paint budget during a full second of spinning: zero Made, zero Measured.
		delta := tt.AssertBudget("spinning tag 1s budget", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			tt.Advance(time.Second)
		})
		want := 20
		if fps == 2 {
			want = 2
		}
		if delta.Frames != want {
			t.Errorf("MaxFPS=%v: got %d wakeups in one second, want %d", fps, delta.Frames, want)
		}
	}
}
