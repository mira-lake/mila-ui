package toggle_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestBusyPaintAvailability(t *testing.T) {
	reasons := []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"}
	for _, kind := range []string{"switch", "row", "autosave"} {
		t.Run(kind, func(t *testing.T) {
			for _, reason := range reasons {
				t.Run(reason, func(t *testing.T) {
					on := ui.NewSignal(false)
					field := status.PreferenceField[bool]{Known: true, State: status.Saving}
					rev := ui.NewSignal(0)
					paused := ui.NewSignal(false)
					left := ui.NewSignal[float32](0)
					top := ui.NewSignal[float32](0)

					const clipW, clipH float32 = 160, 64
					paints := 0
					h := testkit.New(t, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
							paints++
						}).Children(func() {
							scroll := ui.Box().
								Style(s.Width(clipW), s.Height(clipH), s.Overflow(s.ScrollBoth)).
								Scrollbars(false)
							if reason == "ancestor" {
								scroll.Disabled(paused)
							}
							scroll.Children(func() {
								var disFn func() bool
								if reason == "explicit" {
									disFn = paused.Get
								}
								var el ui.Element
								switch kind {
								case "switch":
									el = toggle.Switch(on, toggle.SwitchOptions{Busy: true, DisabledFunc: disFn})
								case "row":
									el = toggle.SwitchRow(on, toggle.SwitchRowOptions{
										Title:  "Setting",
										Switch: toggle.SwitchOptions{Busy: true, DisabledFunc: disFn},
									})
								default:
									el = toggle.AutoSaveSwitch(&field, toggle.AutoSaveSwitchOptions{
										FieldFunc: func() *status.PreferenceField[bool] {
											rev.Get()
											return &field
										},
										Title:        "Setting",
										DisabledFunc: disFn,
										OnSave:       func(status.PreferenceChange) { t.Fatal("paint dispatched a save") },
									})
								}
								el.Style(
									s.Position(s.Absolute),
									s.Dynamic(func() s.Attr { return s.Of(s.Left(left.Get()), s.Top(top.Get())) }),
								)
								if reason == "chained" {
									el.Disabled(paused)
								}
							})
							if reason == "late ancestor" {
								scroll.Disabled(paused)
							}
						})
					}, testkit.WithSize(clipW+20, clipH+24))

					paused.Set(true)
					switch reason {
					case "inactive":
						h.SetWindowActive(false)
					case "hidden":
						h.SetWindowHidden(true)
					case "past right":
						left.Set(clipW + 2)
					case "past bottom":
						top.Set(clipH + 2)
					}
					next := !on.Peek()
					on.Set(next)
					field.Value = next
					rev.Set(rev.Peek() + 1)
					h.Frame()
					h.Frame()
					before := paints
					h.Advance(250 * time.Millisecond)
					if paints != before || motionPending(h) {
						t.Fatalf("%s: %d further paints, frame=%t anim=%t timers=%d", reason, paints-before, h.FrameRequested(), h.Animating(), h.Timers())
					}

					paused.Set(false)
					left.Set(0)
					top.Set(0)
					h.SetWindowActive(true)
					h.SetWindowHidden(false)
					h.Frame()
					before = paints
					h.Advance(250 * time.Millisecond)
					if paints == before {
						t.Fatalf("%s: visible indicator did not resume", reason)
					}
				})
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		on := ui.NewSignal(false)
		paints := 0
		h := testkit.New(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: fps})
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{Busy: true})
			}).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				paints++
			})
		}, testkit.WithSize(400, 250))
		// Measure across 3 s, an exact multiple of both 75 ms (40 paints) and 500 ms (6 paints).
		h.Advance(time.Second)
		before := paints
		h.Advance(3 * time.Second)
		want := 40
		if fps == 2 {
			want = 6
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in 3s, want %d", fps, got, want)
		}
	}
}
