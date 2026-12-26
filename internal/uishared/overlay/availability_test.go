package overlay

import (
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAvailabilityDuringEnter(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(false)
	var sample *AvailabilityGate
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			transition := &ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.Linear}}
			el := ui.Box().Style(s.Size(40), ui.Animate(transition), s.Enter(s.Opacity(0)))
			sample = TrackAvailability(el, nil, nil)
		})
	}, 120, 120)
	defer tt.Close()
	show.Set(true)
	tt.Frame()
	if a := sample.Peek(); !a.InView || a.BeforeLayout || a.Disabled || !a.CanAnimate() {
		t.Errorf("entering: %+v", a)
	}
	tt.Advance(200 * time.Millisecond)
	if !sample.Peek().CanAct() {
		t.Error("entry still blocked after paint")
	}
}

func TestAvailabilityDuringPageFade(t *testing.T) {
	ui.TakeTurn(t)
	opacity := ui.NewSignal(float32(0))
	var sample *AvailabilityGate
	tt := ui.NewTester(func() {
		// Other components may have installed frame hooks before InView.
		ui.AfterFrame(func() {})
		ui.Column().Style(s.Size(100), s.Opacity(opacity)).Children(func() {
			sample = TrackAvailability(ui.Box().Style(s.Size(40)), ui.NewSignal(false), nil)
			ui.AfterFrame(func() {
				if !sample.Peek().CanAnimate() {
					t.Error("animation blocked before viewport update")
				}
			})
		})
	}, 120, 120)
	defer tt.Close()
	for range 3 {
		if a := sample.Peek(); !a.InView || a.BeforeLayout || a.Disabled || !a.CanAnimate() || a.CanAct() {
			t.Fatalf("transparent page: %+v", a)
		}
		tt.Frame()
	}
	opacity.Set(1)
	tt.Frame()
	if !sample.Peek().CanAct() {
		t.Error("page still blocked after paint")
	}
}

func TestModalSurvivesPageFade(t *testing.T) {
	ui.TakeTurn(t)
	opacity := ui.NewSignal(float32(0))
	open := ui.NewSignal(true)
	var live func() bool
	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(100), s.Opacity(opacity)).Children(func() {
			MountModalHost(ui.Current(), open, func(_, el ui.Element, guard func() bool) {
				live = guard
				panel = el.Modal().Style(s.Size(70))
			})
		})
	}, 240, 180)
	defer tt.Close()
	tt.Frame()
	if !open.Peek() || !panel.Valid() {
		t.Fatal("transparent host lost its panel")
	}
	if live() || !open.Peek() {
		t.Fatal("input check accepted or closed a transparent host")
	}
	opacity.Set(1)
	tt.Frame()
	if !live() {
		t.Fatal("painted host unavailable")
	}
}

func TestAvailabilityAlreadyVisible(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(false)
	var sample, leaf, unchecked *AvailabilityGate
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			el := ui.Box().Style(s.Size(40))
			text := ui.Text("leaf")
			_ = TrackAvailability(el, nil, nil)
			_ = text.InView(ui.InViewOptions{})
			ui.Show(show, func() {
				sample = TrackAvailability(el, nil, nil)
				leaf = TrackAvailability(text, ui.NewSignal(false), nil)
				unchecked = TrackAvailability(text, nil, nil)
			})
		})
	}, 200, 120)
	defer tt.Close()
	show.Set(true)
	ui.Flush()
	if !sample.Peek().CanAct() || !leaf.Peek().CanAct() || unchecked.Peek().CanAct() {
		t.Fatalf("container=%+v leaf=%+v unchecked=%+v", sample.Peek(), leaf.Peek(), unchecked.Peek())
	}
	show.Set(false)
	ui.Flush()
	if sample.Peek().CanAnimate() || leaf.Peek().CanAct() {
		t.Fatal("disposed readers still available")
	}
}

// MyGo has no public counter for the per-window AfterFrame list.
func frameHookCount(c *ui.Context) int {
	hooks := reflect.ValueOf(c).Elem().FieldByName("e").Elem().FieldByName("hooks")
	if hooks.IsNil() {
		return 0
	}
	return hooks.Elem().Elem().FieldByName("fns").Len()
}

func TestSharedFrameHooks(t *testing.T) {
	for _, layout := range []bool{false, true} {
		name := "availability"
		if layout {
			name = "layout"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			show := ui.NewSignal(false)
			var c *ui.Context
			tt := ui.NewTester(func() {
				c = ui.Current()
				ui.Show(show, func() {
					for range 512 {
						el := ui.Box().Style(s.Size(4))
						if layout {
							WatchAnchorLayout(el)
						} else {
							TrackAvailability(el, nil, nil)
						}
					}
				})
			}, 100, 100)
			defer tt.Close()
			base := frameHookCount(c)
			for range 3 {
				show.Set(true)
				ui.Flush()
				if n := frameHookCount(c) - base; n > 1 {
					t.Errorf("mounted hooks=%d", n)
				}
				for frame := 1; frame <= 3; frame++ {
					tt.Frame()
					if n := frameHookCount(c) - base; n != 1 {
						t.Fatalf("frame %d hooks=%d, want 1", frame, n)
					}
				}
				show.Set(false)
				ui.Flush()
				if n := frameHookCount(c) - base; n > 1 {
					t.Fatalf("remaining hooks=%d", n)
				}
			}
		})
	}
}

func BenchmarkOverlayBatch(b *testing.B) {
	for _, layout := range []bool{false, true} {
		name := "availability"
		if layout {
			name = "layout"
		}
		b.Run(name, func(b *testing.B) {
			ui.TakeTurn(b)
			show := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ui.Show(show, func() {
					for range 1000 {
						el := ui.Box().Style(s.Size(4))
						if layout {
							WatchAnchorLayout(el)
						} else {
							TrackAvailability(el, nil, nil)
						}
					}
				})
			}, 100, 100)
			defer tt.Close()
			for b.Loop() {
				show.Set(true)
				tt.Frame()
				show.Set(false)
				tt.Frame()
			}
		})
	}
}

func TestTransparentEntryAllowsAnimationOnly(t *testing.T) {
	ui.TakeTurn(t)
	opacity := ui.NewSignal(float32(0))
	var sample *AvailabilityGate
	tt := ui.NewTester(func() {
		el := ui.Box().Style(s.Size(40), s.Opacity(opacity))
		sample = TrackAvailability(el, nil, nil)
	}, 120, 120)
	defer tt.Close()
	if a := sample.Peek(); !a.CanAnimate() || a.CanAct() || a.Disabled {
		t.Fatalf("transparent entry: %+v", a)
	}
	opacity.Set(1)
	tt.Frame()
	if !sample.Peek().CanAct() {
		t.Error("still blocked after paint")
	}
}

func TestFrameHookSurvivesFirstOwner(t *testing.T) {
	ui.TakeTurn(t)
	lead := ui.NewSignal(false)
	follow := ui.NewSignal(false)
	x := ui.NewSignal(float32(0))
	var sample *AvailabilityGate
	var layout *AnchorLayout
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Show(lead, func() { TrackAvailability(ui.Box().Style(s.Size(4)), nil, nil) })
		ui.Show(follow, func() {
			el := ui.Box().Style(s.Size(8), s.X(x))
			sample = TrackAvailability(el, nil, nil)
			layout = WatchAnchorLayout(el)
		})
	}, 100, 100)
	defer tt.Close()
	base := frameHookCount(c)
	lead.Set(true)
	follow.Set(true)
	ui.Flush()
	lead.Set(false)
	ui.Flush()
	tt.Frame()
	if !sample.Peek().CanAct() || frameHookCount(c) != base+1 {
		t.Fatal("first owner took other registrations with it")
	}
	x.Set(12)
	tt.Frame()
	if got := layout.Bounds().Peek().X; got != 12 {
		t.Errorf("translated x=%v", got)
	}
	follow.Set(false)
	ui.Flush()
	if frameHookCount(c) > base+1 {
		t.Error("owner cleanup added another frame hook")
	}
}
