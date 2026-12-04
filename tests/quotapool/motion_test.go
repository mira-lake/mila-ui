package quotapool_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestMotionAvailability(t *testing.T) {
	for _, component := range []string{"DetailCard", "Indicator"} {
		for _, pause := range []string{"inactive", "minimized", "scrolled", "hidden-route", "disabled-ancestor", "disabled-after-build"} {
			t.Run(component+"/"+pause, func(t *testing.T) {
				card := component == "DetailCard"
				pool := quotapool.Pool{Label: "Reserve", Refreshing: true, Primary: 65, HasSecondary: true, Secondary: 48}
				var scroll ui.ScrollState
				var bounds ui.Rect
				var hidden, disableParent, disableControl bool
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					ui.Scroll(c).Width(360).Height(170).TrackScroll(&scroll).Scrollbars(false).Children(func() {
						ui.Column(c).FillWidth().Padding(8).Hidden(hidden).Children(func() {
							var el ui.Element
							if card {
								el = quotapool.DetailCard(c, pool, quotapool.DetailCardOptions{})
							} else {
								el = quotapool.Indicator(c, pool, quotapool.IndicatorOptions{
									Interactive: true, Variant: quotapool.VariantCornerBadge,
								})
							}
							bounds = el.Disabled(disableControl).Bounds()
							ui.Box(c).Height(400)
						}).Disabled(disableParent)
					})
				}, 380, 190)
				tt.Frame()
				pool.Primary = 34
				tt.Frame()
				if !tt.FramePending() {
					t.Fatal("visible control did not start animating")
				}
				applyPause := func(on bool) {
					switch pause {
					case "inactive":
						tt.SetWindowActive(!on)
					case "minimized":
						tt.SetWindowHidden(on)
					case "scrolled":
						scroll.Y = 0
						if on {
							// Place the control just outside the clip, inside the native paint margin.
							scroll.Y = bounds.Y + bounds.H + 1
						}
					case "hidden-route":
						hidden = on
					case "disabled-ancestor":
						disableParent = on
					case "disabled-after-build":
						disableControl = on
					}
					tt.Frame()
				}
				applyPause(true)
				if tt.FramePending() {
					t.Fatal("in-flight animation kept requesting frames")
				}
				pool.Primary, pool.Secondary = 89, 12
				tt.Frame()
				if tt.FramePending() {
					t.Fatal("telemetry update started an animation while paused")
				}
				pausedBuilds := builds
				tt.Advance(80 * time.Millisecond)
				if builds != pausedBuilds || tt.FramePending() {
					t.Fatal("paused control scheduled further work")
				}
				applyPause(false)
				if tt.FramePending() != card {
					t.Fatalf("on return, frames pending = %t, want %t", tt.FramePending(), card)
				}
				if !card {
					if !tt.HasText("89%") {
						t.Fatal("indicator did not show the latest reading on return")
					}
					pool.Secondary = 72
					tt.Frame()
					// The level has settled. Only the longer liquid ripple still paints.
					tt.Advance(300 * time.Millisecond)
				}
				before := bytes.Clone(tt.Image().Pix)
				tt.Advance(80 * time.Millisecond)
				if !tt.FramePending() || bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("visible animation did not advance after resuming")
				}
				pool.Refreshing = false
				tt.Frame()
				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("control did not settle after animation finished")
				}
			})
		}
	}
}

func TestIndicatorHoverRippleNeedsKnownLevel(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		pool := quotapool.Pool{Label: "Reserve", Primary: 54, PrimaryUnknown: unknown}
		var bounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Padding(12).Children(func() {
				bounds = quotapool.Indicator(c, pool, quotapool.IndicatorOptions{}).Bounds()
			})
		}, 100, 80)
		tt.Move(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if tt.FramePending() == unknown {
			t.Fatalf("unknown = %t: hover ripple pending = %t", unknown, tt.FramePending())
		}
	}
}

func motionPixels(tt *ui.Tester, bounds ui.Rect) []byte {
	r := image.Rect(int(bounds.X), int(bounds.Y), int(bounds.X+bounds.W), int(bounds.Y+bounds.H))
	snapshot := image.NewRGBA(r)
	draw.Draw(snapshot, r, tt.Image(), r.Min, draw.Src)
	return snapshot.Pix
}

func TestRefreshMotionOnlyWhileHeaderVisible(t *testing.T) {
	var scroll ui.ScrollState
	var bounds ui.Rect
	pool := quotapool.Pool{Label: "Reserve", Primary: 60, Refreshing: true}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Height(90).Width(340).Scrollbars(false).TrackScroll(&scroll).Children(func() {
			ui.Column(c).Children(func() {
				bounds = quotapool.DetailCard(c, pool, quotapool.DetailCardOptions{}).Bounds()
				ui.Box(c).Height(200)
			})
		})
	}, 360, 130)
	tt.SetLocale("en")
	refresh, ok := tt.AccessByRole(ui.RoleButton, "Refresh quota")
	if !ok || refresh.Bounds.H <= 0 {
		t.Fatal("missing refresh control")
	}
	icon := refresh.Bounds
	sweep := ui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: 2}
	scroll.Y = icon.Y + icon.H + 1
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("visible card body kept its clipped header animating")
	}
	scroll.Y = 0
	tt.Frame()
	iconBefore, sweepBefore := motionPixels(tt, icon), motionPixels(tt, sweep)
	tt.Advance(120 * time.Millisecond)
	if !tt.FramePending() || bytes.Equal(iconBefore, motionPixels(tt, icon)) || bytes.Equal(sweepBefore, motionPixels(tt, sweep)) {
		t.Fatal("both the refresh glyph and the top sweep must move when the header returns")
	}
}

func TestRailMotionFollowsOwner(t *testing.T) {
	for _, mode := range []string{"inactive", "reduced", "reduced-while-inactive", "disabled", "hidden-during-exit", "disabled-during-exit"} {
		t.Run(mode, func(t *testing.T) {
			pools := []quotapool.Pool{{ID: "one", Label: "Reserve", Primary: 50, Refreshing: true}}
			var state quotapool.RailState
			var hidden, disabled, reduced bool
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Fill().Hidden(hidden).Children(func() {
					quotapool.Rail(c, &state, pools, quotapool.RailOptions{ReduceMotion: reduced})
				}).Disabled(disabled)
			}, 480, 240)
			tt.SetLocale("en")
			state.Open("one")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Reserve"); !ok || !tt.FramePending() {
				t.Fatal("open rail did not show its refreshing card")
			}
			switch mode {
			case "inactive", "reduced-while-inactive":
				reduced = mode == "reduced-while-inactive"
				tt.SetWindowActive(false)
			case "reduced":
				reduced = true
			case "disabled":
				disabled = true
			default:
				tt.Key(0, ui.KeyEscape)
				if state.OpenID != "" || !tt.FramePending() {
					t.Fatal("expected an outgoing card")
				}
				hidden = mode == "hidden-during-exit"
				disabled = !hidden
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("rail kept requesting frames after its owner became unavailable")
			}
			_, open := tt.AccessByRole(ui.RoleDialog, "Reserve")
			if mode == "inactive" || reduced {
				if !open || state.OpenID != "one" {
					t.Fatal("pausing motion lost the pinned selection")
				}
				reduced = false
				tt.SetWindowActive(true)
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
				button, found := tt.AccessByRole(ui.RoleButton, "Refresh quota")
				if !found || button.Bounds.W <= 0 {
					t.Fatal("missing refresh button in restored card")
				}
				icon := motionPixels(tt, button.Bounds)
				tt.Advance(80 * time.Millisecond)
				if !tt.FramePending() || bytes.Equal(icon, motionPixels(tt, button.Bounds)) {
					t.Fatal("restored rail did not animate the refresh glyph")
				}
				pools[0].Refreshing = false
				tt.Frame()
				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("rail kept animating after refresh finished")
				}
			} else if open || state.OpenID != "" {
				t.Fatal("unavailable rail kept its card open")
			}
		})
	}
}

func TestRailPendingScrollResumesOnVisibleMount(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{})
		}
	}, 140, 160)
	mounted = false
	tt.Frame()
	tt.SetWindowActive(false)
	state.Scroll.ScrollTo(0, 180, ui.Animation{Duration: 200 * time.Millisecond})
	mounted = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("pending scroll kept the inactive rail animating")
	}
	tt.SetWindowActive(true)
	tt.Advance(250 * time.Millisecond)
	if state.Scroll.Y != 180 || tt.FramePending() {
		t.Fatalf("visible rail did not settle at the requested offset: y = %v, frames pending = %t", state.Scroll.Y, tt.FramePending())
	}
}

func TestIndicatorPairRestoresWaveGeometry(t *testing.T) {
	var scroll ui.ScrollState
	levels := [2]float64{26, 78}
	var bounds [2]ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Width(180).Height(85).Scrollbars(false).TrackScroll(&scroll).Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				ui.Row(c).Padding(4).Children(func() {
					for i, level := range levels {
						bounds[i] = quotapool.Indicator(c, quotapool.Pool{Primary: level}, quotapool.IndicatorOptions{Size: 64, ReduceMotion: true, HidePercent: true}).Bounds()
					}
				})
				ui.Box(c).Height(220)
			})
		})
	}, 200, 100)
	tt.Frame()
	first, second := motionPixels(tt, bounds[0]), motionPixels(tt, bounds[1])
	if bytes.Equal(first, second) {
		t.Fatal("different levels painted identical waves")
	}
	scroll.Y = 100
	tt.Frame()
	if bytes.Equal(first, motionPixels(tt, bounds[0])) {
		t.Fatal("first pool remained visible")
	}
	levels[0], levels[1] = levels[1], levels[0]
	tt.Frame()
	scroll.Y = 0
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(second, motionPixels(tt, bounds[0])) || !bytes.Equal(first, motionPixels(tt, bounds[1])) {
		t.Fatal("restored pools did not paint their swapped levels")
	}
}
