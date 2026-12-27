package quotapool_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func pending(tt *testkit.Harness) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

func TestMotionAvailability(t *testing.T) {
	for _, component := range []string{"DetailCard", "Indicator"} {
		for _, pause := range []string{"inactive", "minimized", "scrolled", "hidden-route", "disabled-ancestor", "disabled-after-build"} {
			t.Run(component+"/"+pause, func(t *testing.T) {
				card := component == "DetailCard"
				pool := quotapool.Pool{Label: "Reserve", Refreshing: true, Primary: 65, HasSecondary: true, Secondary: 48}
				scroll := ui.NewScrollState()
				var el ui.Element
				reading := ui.NewSignalFunc(pool, nil)
				hidden, disableParent, disableControl := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
				builds := 0
				tt := testkit.New(t, func() {
					builds++
					ui.ScrollView().Style(s.Width(360), s.Height(170)).TrackScroll(scroll).Scrollbars(false).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Hidden(hidden).Children(func() {
							if card {
								el = quotapool.DetailCard(reading.Get, quotapool.DetailCardOptions{})
							} else {
								el = quotapool.Indicator(reading.Get, quotapool.IndicatorOptions{
									Interactive: true, Variant: quotapool.VariantCornerBadge,
								})
							}
							el.Disabled(disableControl)
							ui.Box().Style(s.Height(400))
						}).Disabled(disableParent)
					})
				}, testkit.WithSize(380, 190), testkit.WithoutTheme())
				tt.Frame()
				pool.Primary = 34
				reading.Set(pool)
				tt.Frame()
				if !pending(tt) {
					t.Fatal("visible control did not start animating")
				}
				applyPause := func(on bool) {
					switch pause {
					case "inactive":
						tt.SetWindowActive(!on)
					case "minimized":
						tt.SetWindowHidden(on)
					case "scrolled":
						scroll.ScrollTo(0, 0)
						if on {
							// Place the control just outside the clip, inside the native paint margin.
							bounds := el.Bounds()
							scroll.ScrollTo(0, bounds.Y+bounds.H+1)
						}
					case "hidden-route":
						hidden.Set(on)
					case "disabled-ancestor":
						disableParent.Set(on)
					case "disabled-after-build":
						disableControl.Set(on)
					}
					tt.SettleFrames(2)
				}
				applyPause(true)
				if pending(tt) {
					t.Fatal("in-flight animation kept requesting frames")
				}
				pool.Primary, pool.Secondary = 89, 12
				reading.Set(pool)
				tt.Frame()
				if pending(tt) {
					t.Fatal("telemetry update started an animation while paused")
				}
				pausedBuilds := builds
				tt.Advance(80 * time.Millisecond)
				if builds != pausedBuilds || pending(tt) {
					t.Fatal("paused control scheduled further work")
				}
				applyPause(false)
				if pending(tt) != card {
					t.Fatalf("on return, frames pending = %t, want %t", pending(tt), card)
				}
				if !card {
					if !tt.HasText("89%") {
						t.Fatal("indicator did not show the latest reading on return")
					}
					pool.Secondary = 72
					reading.Set(pool)
					tt.Frame()
					// The level has settled. Only the longer liquid ripple still paints.
					tt.Advance(300 * time.Millisecond)
				}
				before := bytes.Clone(tt.Image().Pix)
				tt.Advance(80 * time.Millisecond)
				if !pending(tt) || bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("visible animation did not advance after resuming")
				}
				pool.Refreshing = false
				reading.Set(pool)
				tt.Frame()
				tt.Advance(time.Second)
				if pending(tt) {
					t.Fatal("control did not settle after animation finished")
				}
			})
		}
	}
}

func TestIndicatorHoverRippleNeedsKnownLevel(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		pool := quotapool.Pool{Label: "Reserve", Primary: 54, PrimaryUnknown: unknown}
		var element ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				element = quotapool.Indicator(staticPool(pool), quotapool.IndicatorOptions{})
			})
		}, testkit.WithSize(100, 80), testkit.WithoutTheme())
		tt.MoveTo(element.Bounds().Center())
		if pending(tt) == unknown {
			t.Fatalf("unknown = %t: hover ripple pending = %t", unknown, pending(tt))
		}
	}
}

func motionPixels(tt *testkit.Harness, bounds ui.Rect) []byte {
	r := image.Rect(int(bounds.X), int(bounds.Y), int(bounds.X+bounds.W), int(bounds.Y+bounds.H))
	snapshot := image.NewRGBA(r)
	draw.Draw(snapshot, r, tt.Image(), r.Min, draw.Src)
	return snapshot.Pix
}

func TestRefreshMotionOnlyWhileHeaderVisible(t *testing.T) {
	scroll := ui.NewScrollState()
	var element ui.Element
	pool := quotapool.Pool{Label: "Reserve", Primary: 60, Refreshing: true}
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Height(90), s.Width(340)).Scrollbars(false).TrackScroll(scroll).Children(func() {
			ui.Column().Children(func() {
				element = quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{})
				ui.Box().Style(s.Height(200))
			})
		})
	}, testkit.WithSize(360, 130), testkit.WithoutTheme())
	tt.SetLocale("en")
	refresh, ok := tt.AccessByRole(ui.RoleButton, "Refresh quota")
	if !ok || refresh.Bounds.H <= 0 {
		t.Fatal("missing refresh control")
	}
	icon := refresh.Bounds
	bounds := element.Bounds()
	sweep := ui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: 2}
	scroll.ScrollTo(0, icon.Y+icon.H+1)
	tt.Frame()
	if pending(tt) {
		t.Fatalf("visible card body kept its clipped header animating frame=%t anim=%t timers=%d y=%v icon=%v", tt.FrameRequested(), tt.Animating(), tt.Timers(), scroll.Y(), icon)
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	iconBefore, sweepBefore := motionPixels(tt, icon), motionPixels(tt, sweep)
	tt.Advance(120 * time.Millisecond)
	if !pending(tt) || bytes.Equal(iconBefore, motionPixels(tt, icon)) || bytes.Equal(sweepBefore, motionPixels(tt, sweep)) {
		t.Fatal("both the refresh glyph and the top sweep must move when the header returns")
	}
}

func TestRailMotionFollowsOwner(t *testing.T) {
	for _, mode := range []string{"inactive", "reduced", "reduced-while-inactive", "disabled", "hidden-during-exit", "disabled-during-exit"} {
		t.Run(mode, func(t *testing.T) {
			pools := []quotapool.Pool{{ID: "one", Label: "Reserve", Primary: 50, Refreshing: true}}
			var state quotapool.RailState
			hidden, disabled, reduced := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			data := ui.NewSignalFunc(pools, nil)
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
					theme.WithReducedMotion(reduced, func() {
						quotapool.Rail(&state, data, quotapool.RailOptions{})
					}).Style(s.Height(s.Fill))
				}).Disabled(disabled)
			}, testkit.WithSize(480, 240), testkit.WithoutTheme())
			tt.SetLocale("en")
			state.Open("one")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Reserve"); !ok || !pending(tt) {
				t.Fatal("open rail did not show its refreshing card")
			}
			switch mode {
			case "inactive", "reduced-while-inactive":
				reduced.Set(mode == "reduced-while-inactive")
				tt.SetWindowActive(false)
			case "reduced":
				reduced.Set(true)
			case "disabled":
				disabled.Set(true)
			default:
				tt.Key(0, ui.KeyEscape)
				if state.OpenID() != "" || !pending(tt) {
					t.Fatal("expected an outgoing card")
				}
				hidden.Set(mode == "hidden-during-exit")
				disabled.Set(!hidden.Peek())
			}
			tt.SettleFrames(2)
			if pending(tt) {
				t.Fatal("rail kept requesting frames after its owner became unavailable")
			}
			_, open := tt.AccessByRole(ui.RoleDialog, "Reserve")
			if mode == "inactive" || reduced.Peek() {
				if !open || state.OpenID() != "one" {
					t.Fatal("pausing motion lost the pinned selection")
				}
				reduced.Set(false)
				tt.SetWindowActive(true)
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
				button, found := tt.AccessByRole(ui.RoleButton, "Refresh quota")
				if !found || button.Bounds.W <= 0 {
					t.Fatal("missing refresh button in restored card")
				}
				icon := motionPixels(tt, button.Bounds)
				tt.Advance(80 * time.Millisecond)
				if !pending(tt) || bytes.Equal(icon, motionPixels(tt, button.Bounds)) {
					t.Fatal("restored rail did not animate the refresh glyph")
				}
				pools[0].Refreshing = false
				data.Notify()
				tt.Frame()
				tt.Advance(time.Second)
				if pending(tt) {
					t.Fatal("rail kept animating after refresh finished")
				}
			} else if open || state.OpenID() != "" {
				t.Fatal("unavailable rail kept its card open")
			}
		})
	}
}

func TestRailPendingScrollResumesOnVisibleMount(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{})
		})
	}, testkit.WithSize(140, 160), testkit.WithoutTheme())
	mounted.Set(false)
	tt.Frame()
	tt.SetWindowActive(false)
	state.Scroll().ScrollTo(0, 180, ui.Animation{Duration: 200 * time.Millisecond})
	mounted.Set(true)
	tt.SettleFrames(2)
	if pending(tt) {
		t.Fatal("pending scroll kept the inactive rail animating")
	}
	tt.SetWindowActive(true)
	tt.Advance(250 * time.Millisecond)
	if state.Scroll().Y() != 180 || pending(tt) {
		t.Fatalf("visible rail did not settle at the requested offset: y = %v, frames pending = %t", state.Scroll().Y(), pending(tt))
	}
}

func TestIndicatorPairRestoresWaveGeometry(t *testing.T) {
	scroll := ui.NewScrollState()
	levels := ui.NewSignal([2]float64{26, 78})
	var elements [2]ui.Element
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(180), s.Height(85)).Scrollbars(false).TrackScroll(scroll).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Row().Style(s.Padding(4)).Children(func() {
					for i := range 2 {
						elements[i] = quotapool.Indicator(func() quotapool.Pool { return quotapool.Pool{Primary: levels.Get()[i]} }, quotapool.IndicatorOptions{Size: 64, HidePercent: true})
					}
				})
				ui.Box().Style(s.Height(220))
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.Frame()
	bounds := [2]ui.Rect{elements[0].Bounds(), elements[1].Bounds()}
	first, second := motionPixels(tt, bounds[0]), motionPixels(tt, bounds[1])
	if bytes.Equal(first, second) {
		t.Fatal("different levels painted identical waves")
	}
	scroll.ScrollTo(0, 100)
	tt.Frame()
	if bytes.Equal(first, motionPixels(tt, bounds[0])) {
		t.Fatal("first pool remained visible")
	}
	levels.Set([2]float64{78, 26})
	tt.Frame()
	scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(second, motionPixels(tt, bounds[0])) || !bytes.Equal(first, motionPixels(tt, bounds[1])) {
		t.Fatal("restored pools did not paint their swapped levels")
	}
}

func TestScrolledPoolPaintsOnFirstVisibleFrame(t *testing.T) {
	pools := makeTwelvePools()
	pools[8].Primary, pools[8].Secondary, pools[8].Icon = pools[0].Primary, pools[0].Secondary, pools[0].Icon
	var state quotapool.RailState
	tt := testkit.New(t, func() {
		quotapool.Rail(&state, pools, quotapool.RailOptions{})
	}, testkit.WithSize(140, 160), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	source := tt.MustAccessByRole(ui.RoleButton, pools[0].Label).Bounds
	if !tt.MustAccessByRole(ui.RoleButton, pools[8].Label).Offscreen {
		t.Fatal("expected target outside viewport")
	}
	crop := ui.Rect{X: source.X + 5, Y: source.Y + 5, W: source.W - 10, H: source.H - 10}
	before := motionPixels(tt, crop)
	state.Scroll().ScrollTo(0, 8*(quotapool.DefaultSize+10))
	tt.Frame()
	target := tt.MustAccessByRole(ui.RoleButton, pools[8].Label)
	if target.Offscreen || target.Bounds != source || !bytes.Equal(before, motionPixels(tt, crop)) {
		t.Fatalf("scroll-in lost the first paint at %v, target=%v", source, target.Bounds)
	}
}

func TestRailCloseStopsRefreshingCard(t *testing.T) {
	var st quotapool.RailState
	tt := testkit.New(t, func() {
		quotapool.Rail(&st, []quotapool.Pool{{ID: "one", Label: "Reserve", Primary: 65, Refreshing: true}}, quotapool.RailOptions{})
	}, testkit.WithSize(540, 360))
	st.Open("one")
	tt.Advance(300 * time.Millisecond)
	tt.MustAccessByRole(ui.RoleDialog, "Reserve")
	if !pending(tt) {
		t.Fatal("refresh never started")
	}
	st.Reset()
	if tt.Timers() != 0 {
		t.Fatalf("Close retained %d refresh timers", tt.Timers())
	}
	tt.SettleFrames(2)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Reserve"); ok || pending(tt) {
		t.Fatalf("Close left a card or active motion: dialog=%t frames=%t animating=%t timers=%d", ok, tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	st.Open("one")
	tt.Advance(300 * time.Millisecond)
	tt.MustAccessByRole(ui.RoleDialog, "Reserve")
	if !pending(tt) {
		t.Fatal("the next selection did not resume refresh")
	}
}

func TestCloseStopsRailViewport(t *testing.T) {
	for _, mode := range []string{"running", "queued", "unmounted", "horizontal"} {
		t.Run(mode, func(t *testing.T) {
			var st quotapool.RailState
			horizontal := mode == "horizontal"
			mounted := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(mounted, func() {
					quotapool.Rail(&st, makeTwelvePools(), quotapool.RailOptions{Horizontal: horizontal})
				})
			}, testkit.WithSize(180, 170))
			if horizontal {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SettleFrames(3)
			viewport := st.Scroll()
			scroll := func(offset float32, a ...ui.Animation) {
				if horizontal {
					viewport.ScrollTo(offset, 0, a...)
				} else {
					viewport.ScrollTo(0, offset, a...)
				}
			}
			scroll(25)
			tt.SettleFrames(2)
			if mode == "unmounted" {
				mounted.Set(false)
				tt.Frame()
			}
			scroll(210, ui.Animation{Duration: 400 * time.Millisecond})
			if mode == "running" || horizontal {
				tt.Advance(64 * time.Millisecond)
				if !viewport.Scrolling() || viewport.X()+viewport.Y() <= 25 || viewport.X()+viewport.Y() >= 210 {
					t.Fatal("smooth scroll did not start")
				}
			}
			x, y := viewport.X(), viewport.Y()
			st.Reset()
			if tt.Timers() != 0 {
				t.Fatalf("Close left %d timers", tt.Timers())
			}
			if mode == "unmounted" {
				mounted.Set(true)
			}
			tt.Frame()
			if viewport.X() != x || viewport.Y() != y || viewport.Scrolling() {
				t.Fatalf("first layout after Close did not stop at (%g,%g): (%g,%g)", x, y, viewport.X(), viewport.Y())
			}
			tt.Frame()
			if viewport.X() != x || viewport.Y() != y || viewport.Scrolling() || pending(tt) {
				t.Errorf("Close left motion: (%g,%g) became (%g,%g), scrolling=%t pending=%t", x, y, viewport.X(), viewport.Y(), viewport.Scrolling(), pending(tt))
			}
			tt.Advance(time.Second)
			if viewport.X() != x || viewport.Y() != y || pending(tt) {
				t.Fatalf("closed viewport drifted from (%g,%g) to (%g,%g)", x, y, viewport.X(), viewport.Y())
			}
			scroll(73, ui.Animation{Duration: 150 * time.Millisecond})
			tt.Advance(300 * time.Millisecond)
			if viewport != st.Scroll() || viewport.X()+viewport.Y() != 73 || pending(tt) {
				t.Fatal("subsequent scrolling failed to settle")
			}
		})
	}
}
