package button_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSlideConfirmCaptureReplacement(t *testing.T) {
	for _, secondary := range []int{1, 2} {
		for _, same := range []bool{true, false} {
			t.Run(fmt.Sprintf("button=%d/same=%t", secondary, same), func(t *testing.T) {
				first, second := ui.NewSignal(false), ui.NewSignal(false)
				calls := 0
				tt := testkit.New(t, func() {
					ui.Column().Children(func() {
						opts := button.SlideConfirmOptions{OnConfirm: func() { calls++ }}
						button.SlideConfirm(first, "First", opts)
						button.SlideConfirm(second, "Second", opts)
					})
				}, testkit.WithSize(360, 140))
				a := tt.MustAccessByRole(ui.RoleSlider, "First").Bounds
				b := tt.MustAccessByRole(ui.RoleSlider, "Second").Bounds
				if same {
					b = a
				}
				ptA := slideHandleCenter(a, false)
				ptB := ui.Point{X: b.X + b.W - 20, Y: b.Center().Y}
				tt.Press(ptA, 0)
				tt.MoveTo(ui.Point{X: ptB.X, Y: ptA.Y})
				tt.PressButton(ptB, secondary, 1)
				tt.ReleaseButton(ptB, 0)
				tt.ReleaseButton(ptB, secondary)
				if first.Peek() || second.Peek() || calls != 0 {
					t.Fatal("a stolen press confirmed")
				}
				for _, name := range []string{"First", "Second"} {
					if now := tt.MustAccessByRole(ui.RoleSlider, name).Now; now != 0 {
						t.Fatalf("%s retained progress %v after losing capture", name, now)
					}
				}
				tt.Press(slideHandleCenter(b, false), 0)
				tt.Release(ptB)
				if calls != 1 {
					t.Fatalf("new drag delivered %d confirmations", calls)
				}
			})
		}
	}
}

func TestSlideConfirmRechecksScheduledRelease(t *testing.T) {
	for _, change := range []string{"owner", "target", "ancestor", "chained", "threshold", "focus"} {
		t.Run(change, func(t *testing.T) {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			owner := ui.NewSignal(a)
			key := ui.NewSignal("first")
			parent, chained := ui.NewSignal(false), ui.NewSignal(false)
			threshold := ui.NewSignal(float32(.7))
			calls := 0
			var next ui.Element
			tt := testkit.New(t, func() {
				c := ui.Current()
				ui.Column().Disabled(parent).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp {
						// Run before the action posted by the release handler.
						c.Post(func() {
							switch change {
							case "owner":
								owner.Set(b)
							case "target":
								key.Set("second")
							case "ancestor":
								parent.Set(true)
							case "chained":
								chained.Set(true)
							case "threshold":
								threshold.Set(.98)
							case "focus":
								next.Focus()
							}
						})
					}
				}).Children(func() {
					type slideKey struct {
						owner     *ui.Signal[bool]
						key       string
						threshold float32
					}
					ui.DynamicOn(func() slideKey {
						return slideKey{owner: owner.Get(), key: key.Get(), threshold: threshold.Get()}
					}, func(k slideKey) {
						button.SlideConfirm(k.owner, "Publish", button.SlideConfirmOptions{
							TargetKey: k.key, Threshold: k.threshold,
							ArmedLabel: prop.Str("Release"), OnConfirm: func() { calls++ },
						}).Disabled(chained)
					})
					next = ui.Button("Other")
				})
			}, testkit.WithSize(360, 140))
			r := tt.MustAccessByRole(ui.RoleSlider, "Publish").Bounds
			end := ui.Point{X: r.X + r.W*.76, Y: r.Center().Y}
			tt.Press(slideHandleCenter(r, false), 0)
			tt.MoveTo(end)
			if !tt.HasText("Release") {
				t.Fatal("custom threshold did not arm")
			}
			tt.Release(end)
			if calls != 0 || a.Peek() || b.Peek() {
				t.Fatalf("stale release confirmed after %s change", change)
			}
		})
	}
}

func TestSlideConfirmStopsBusyWake(t *testing.T) {
	for _, stop := range []string{"idle", "reduced", "system", "parent", "chained", "hidden", "clipped", "unmounted"} {
		t.Run(stop, func(t *testing.T) {
			done, busy := ui.NewSignal(true), ui.NewSignal(true)
			off := ui.NewSignal(false)
			whenOff := func(name string) bool { return off.Get() && name == stop }
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Width(360), s.Height(90), s.Overflow(s.Clip)).Disabled(func() bool { return whenOff("parent") }).Children(func() {
					ui.Show(func() bool { return !whenOff("unmounted") }, func() {
						theme.WithReducedMotion(ui.NewMemo(func() bool { return whenOff("reduced") }), func() {
							button.SlideConfirm(done, "Remove", button.SlideConfirmOptions{
								Busy: busy.Get,
							}).Disabled(func() bool { return whenOff("chained") }).Hidden(func() bool { return whenOff("hidden") }).Style(s.Dynamic(func() s.Attr {
								if whenOff("clipped") {
									return s.Translate(160, 0)
								}
								return s.Translate(0, 0)
							}))
						})
					})
				})
			}, testkit.WithSize(360, 90))
			tt.Advance(time.Second)
			if tt.Timers() != 1 {
				t.Fatalf("visible spinner has %d timers", tt.Timers())
			}
			switch stop {
			case "idle":
				busy.Set(false)
			case "system":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			default:
				off.Set(true)
			}
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("stopped spinner left %d timers", tt.Timers())
			}
		})
	}
}

func TestSlideConfirmBusyRetargetKeepsVisibleArcMoving(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	owner := ui.NewSignal(a)
	busy := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(sig *ui.Signal[bool]) {
			button.SlideConfirm(sig, "Archive", button.SlideConfirmOptions{
				Busy: busy.Get, BusyLabel: prop.Str("Archiving"),
			})
		})
	}, testkit.WithSize(360, 90))
	tt.Advance(time.Second)
	owner.Set(b)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(120 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("the visible busy arc stopped after a change of owner")
	}
	a.Set(true)
	busy.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.MustAccessByRole(ui.RoleSlider, "Archive").Disabled {
		t.Fatal("finishing the previous owner affected the current slide")
	}
}

func TestSlideConfirmHostFocusAndIndependentDisabledBindings(t *testing.T) {
	done := ui.NewSignal(false)
	parentDis, chained := ui.NewSignal(false), ui.NewSignal(true)
	var slider ui.Element
	tt := testkit.New(t, func() {
		ui.Box().Disabled(parentDis).Children(func() {
			slider = button.SlideConfirm(done, "Commit", button.SlideConfirmOptions{}).Disabled(chained)
		})
	}, testkit.WithSize(360, 90))
	for _, state := range []struct{ parent, chained bool }{
		{true, true}, {false, true}, {true, false}, {false, false},
	} {
		parentDis.Set(state.parent)
		chained.Set(state.chained)
		tt.Frame()
		slider.Focus()
		tt.Frame()
		info := tt.MustAccessByRole(ui.RoleSlider, "Commit")
		off := state.parent || state.chained
		if info.Disabled != off || info.Focused == off || info.Focusable == off {
			t.Fatalf("parent=%t chained=%t disabled=%t focused=%t focusable=%t", state.parent, state.chained, info.Disabled, info.Focused, info.Focusable)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if done.Peek() == off {
			t.Fatalf("parent=%t chained=%t committed=%t", state.parent, state.chained, done.Peek())
		}
	}
}

func TestSlideConfirmSubtreeThemeFirstPaint(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false).Native
	dark := theme.Resolve(theme.AppearanceDark, false).Native
	current := ui.NewSignal(light)
	tt := testkit.New(t, func() {
		ui.Themed(current).Children(func() {
			button.SlideConfirm(ui.NewSignal(false), "Slide to remove", button.SlideConfirmOptions{})
		})
	}, testkit.WithSize(360, 80), testkit.WithReduceMotion(true))
	for _, native := range []*ui.Theme{dark, light} {
		current.Set(native)
		tt.Frame()
		first := bytes.Clone(tt.Image().Pix)
		tt.Frame()
		if !bytes.Equal(first, tt.Image().Pix) {
			t.Fatal("slide colors lagged the subtree theme by one paint")
		}
	}
}

func TestSlideConfirmDetentAndReturnStayPaintOnly(t *testing.T) {
	done := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		button.SlideConfirm(done, "Publish", button.SlideConfirmOptions{
			ArmedLabel: prop.Str("Release to publish"), Threshold: .70,
		})
	}, testkit.WithSize(360, 90))
	r := tt.MustAccessByRole(ui.RoleSlider, "Publish").Bounds
	start := slideHandleCenter(r, false)
	pt := ui.Point{X: r.X + r.W*.68, Y: start.Y}
	tt.Press(start, 0)
	tt.MoveTo(pt)
	if !tt.HasText("Release to publish") {
		t.Fatal("the slide did not arm at the custom detent")
	}
	zero := 0
	paintOnly := testkit.Budget{Made: &zero, Measured: &zero, Arranged: &zero}
	checkMotion := func(phase string) {
		t.Helper()
		before := bytes.Clone(tt.Image().Pix)
		tt.AssertBudget(phase, paintOnly, func() { tt.Advance(100 * time.Millisecond) })
		if bytes.Equal(before, tt.Image().Pix) || done.Peek() {
			t.Fatalf("%s did not move independently of confirmation", phase)
		}
		tt.Advance(time.Second)
		if motionPending(tt) {
			t.Fatalf("%s did not settle", phase)
		}
	}
	checkMotion("dock")
	if now := tt.MustAccessByRole(ui.RoleSlider, "Publish").Now; now >= 100 || now < 70 {
		t.Fatalf("docking changed the pointer's progress to %v", now)
	}
	tt.MoveTo(r.Center())
	if tt.HasText("Release to publish") {
		t.Fatal("retreat did not release the detent")
	}
	tt.Release(r.Center())
	checkMotion("return")
}
