package slideconfirm_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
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
						opts := slideconfirm.Options{OnConfirm: func() { calls++ }}
						slideconfirm.Confirm(first, "First", opts)
						slideconfirm.Confirm(second, "Second", opts)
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
						slideconfirm.Confirm(k.owner, "Publish", slideconfirm.Options{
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
							slideconfirm.Confirm(done, "Remove", slideconfirm.Options{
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
			slideconfirm.Confirm(sig, "Archive", slideconfirm.Options{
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
			slider = slideconfirm.Confirm(done, "Commit", slideconfirm.Options{}).Disabled(chained)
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
			slideconfirm.Confirm(ui.NewSignal(false), "Slide to remove", slideconfirm.Options{})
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
		slideconfirm.Confirm(done, "Publish", slideconfirm.Options{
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
		if testkit.MotionPending(tt) {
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

func TestSlideConfirmTextShapeCacheHitAndInvalidation(t *testing.T) {
	done := ui.NewSignal(false)
	labelSig := ui.NewSignal("直 Slide")
	mounted := ui.NewSignal(true)
	widthSig := ui.NewSignal(float32(320))
	var (
		slider ui.Element
		ctx    *ui.Context
	)

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted, func() {
			slider = slideconfirm.Confirm(done, labelSig, slideconfirm.Options{
				ArmedLabel: prop.Str("Release to archive"),
			}).Style(s.Width(widthSig.Get))
		})
	}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("zh-Hans")

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	// Steady repaint with unchanged text/width/RTL/scale/generation must reuse cached layout.
	r := slider.Bounds()
	start := slideHandleCenter(r, false)
	madeBefore := textSys.LayoutsMade()
	tt.AssertBudget("steady hover repaint without rebuild or reshape", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		tt.MoveTo(start)
		tt.Frame()
		tt.MoveTo(ui.Point{X: r.X + r.W + 12, Y: start.Y})
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("steady hover repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Locale change bumps TextSystem.Generation() for the same CJK label ("直") and must
	// invalidate the cached label layout rather than drawing stale glyphs.
	zhCached := tt.SnapshotRGBA()
	genBefore := textSys.Generation()
	madeBefore = textSys.LayoutsMade()
	tt.SetLocale("ja")
	if textSys.Generation() == genBefore {
		t.Fatalf("SetLocale(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
	}
	if textSys.LayoutsMade() <= madeBefore {
		t.Fatalf("SetLocale(ja) kept stale cached label layout: LayoutsMade %d -> %d", madeBefore, textSys.LayoutsMade())
	}
	jaCached := tt.SnapshotRGBA()

	renderRef := func(loc string) *testkit.Harness {
		ref := testkit.New(t, func() {
			slideconfirm.Confirm(ui.NewSignal(false), "直 Slide", slideconfirm.Options{
				ArmedLabel: prop.Str("Release to archive"),
			}).Style(s.Width(320))
		}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))
		ref.SetLocale(loc)
		return ref
	}
	zhRef := renderRef("zh-Hans").SnapshotRGBA()
	jaRef := renderRef("ja").SnapshotRGBA()
	if !testkit.ImagesEqual(jaCached, jaRef) {
		t.Fatal("locale-switched slideconfirm pixels do not match fresh ja reference")
	}
	if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaCached) {
		t.Fatal("locale-switched slideconfirm kept zh-Hans glyph pixels after switching to ja")
	}

	// Drag to mid-track where percentage label paints, verify steady cache hit and locale invalidation.
	tt.SetLocale("zh-Hans")
	r = slider.Bounds()
	start = slideHandleCenter(r, false)
	mid := ui.Point{X: r.X + r.W*.55, Y: start.Y}
	tt.Press(start, 0)
	tt.MoveTo(mid)
	tt.Frame()
	madeBefore = textSys.LayoutsMade()
	tt.AssertBudget("steady drag percentage without rebuild or reshape", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		slider.Repaint()
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("steady drag percentage repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
	}
	pctGenBefore := textSys.Generation()
	pctMadeBefore := textSys.LayoutsMade()
	tt.SetLocale("ja")
	if textSys.Generation() == pctGenBefore || textSys.LayoutsMade() <= pctMadeBefore {
		t.Fatalf("drag percentage cache did not invalidate on TextSystem.Generation change: gen %d->%d made %d->%d",
			pctGenBefore, textSys.Generation(), pctMadeBefore, textSys.LayoutsMade())
	}
	tt.Release(mid)
	tt.Frame()

	// Verify invalidation across text, width, RTL, scale, and mode changes without panics or lag.
	labelSig.Set("Slide to delete permanently")
	tt.Frame()
	if !tt.HasText("Slide to delete permanently") {
		t.Fatal("label update did not propagate after cached paint")
	}
	widthSig.Set(220)
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.SetScale(2)
	tt.Frame()
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()

	testkit.AssertCleanUnmount(t, tt, mounted)
}
