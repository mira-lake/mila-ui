package motion_test

import (
	"bytes"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNumericTextDirectionBudgetAndSettling(t *testing.T) {
	value := ui.NewSignal(12.0)
	text := ui.NewMemo(func() string { return strconv.Itoa(int(value.Get())) })

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			motion.NumericText(text, value, motion.NumericOptions{
				Tempo: motion.NumericCompact,
			}).Style(s.FontSize(14), s.FontWeight(600))
		})
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

	if h.Animating() || h.FrameRequested() {
		t.Fatal("initial numeric mount should not schedule animation frames")
	}

	// Increment triggers a pure paint-time rolling transition and settles cleanly.
	value.Set(13)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("incrementing numeric value did not start a transition")
	}

	var midUp []byte
	h.AssertBudget("numeric-roll-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(48 * time.Millisecond)
		midUp = slices.Clone(h.Image().Pix)
		h.SettleMotion(2 * time.Second)
	})

	settledUp := slices.Clone(h.Image().Pix)
	if bytes.Equal(midUp, settledUp) {
		t.Fatal("midpoint increment frame matched settled frame; digits did not animate")
	}

	// Unchanged value schedules zero frames.
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("unchanged numeric value scheduled animation frames")
	}

	// Decrement rolls in the opposite direction and settles cleanly.
	value.Set(12)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("decrementing numeric value did not start a transition")
	}
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("numeric decrement transition did not settle")
	}
}

func TestNumericTextMotionGuardsAndNoStaleReplay(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		optReduce, sysReduce, disable, hide bool
	}{
		{name: "instance-reduce", optReduce: true},
		{name: "system-reduce", sysReduce: true},
		{name: "disabled-ancestor", disable: true},
		{name: "window-hidden", hide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(4.0)
			text := ui.NewMemo(func() string { return strconv.Itoa(int(value.Get())) })
			optReduce := ui.NewSignal(tc.optReduce)
			disabled := ui.NewSignal(tc.disable)

			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20)).Disabled(disabled).Children(func() {
					theme.WithReducedMotion(optReduce, func() {
						motion.NumericText(text, value, motion.NumericOptions{
							Tempo: motion.NumericDefault,
						}).Style(s.FontSize(14))
					})
				})
			}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysReduce))

			if tc.hide {
				h.SetWindowHidden(true)
			}
			value.Set(9)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: changing value under guard scheduled animation frames (animating=%v requested=%v)",
					tc.name, h.Animating(), h.FrameRequested())
			}

			// Re-enabling motion without a new value change must not replay a stale transition.
			optReduce.Set(false)
			disabled.Set(false)
			if tc.sysReduce {
				h.SetReduceMotion(false)
			}
			if tc.hide {
				h.SetWindowHidden(false)
			}
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: restoring motion replayed a stale transition", tc.name)
			}
		})
	}
}

func TestNumericTextNonFiniteResetsBaseline(t *testing.T) {
	type reading struct {
		text  string
		value float64
	}
	st := ui.NewSignal(reading{"42%", 42.0})

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			motion.NumericText(
				func() string { return st.Get().text },
				func() float64 { return st.Get().value },
				motion.NumericOptions{
					Tempo: motion.NumericMetric,
				},
			).Style(s.FontSize(14))
		})
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

	// Switching to a non-finite unknown placeholder does not roll.
	st.Set(reading{"—", math.NaN()})
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("non-finite value should not trigger numeric rolling")
	}

	// Returning to a finite reading after an unknown gap does not replay from 42.
	st.Set(reading{"18%", 18.0})
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("first finite value after non-finite gap should not replay stale transition")
	}
}

func TestNumericTextFormatOnlyChangeSkipsRollWithoutBreakingNextChange(t *testing.T) {
	type reading struct {
		text  string
		value float64
	}
	st := ui.NewSignal(reading{"10", 10.0})

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			motion.NumericText(
				func() string { return st.Get().text },
				func() float64 { return st.Get().value },
				motion.NumericOptions{
					Tempo: motion.NumericCompact,
				},
			).Style(s.FontSize(14))
		})
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

	// Formatting-only change with equal numeric value must not roll.
	st.Set(reading{"10.0", 10.0})
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("same-value formatting change should not animate")
	}
	if !h.HasText("10.0") {
		t.Fatal("formatted text 10.0 missing")
	}

	// Next genuine value change must still roll cleanly from "10.0" -> "11.0".
	st.Set(reading{"11.0", 11.0})
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("subsequent numeric value change after format-only sync did not animate")
	}
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("subsequent roll did not settle")
	}
}

func TestNumericTextAnimateFormatChangesAndInheritFeatures(t *testing.T) {
	text := ui.NewSignal("10")
	value := ui.NewSignal(10.0)
	anim := ui.Animation{Duration: 240 * time.Millisecond}

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.FontFeatures("pnum")).Children(func() {
			motion.NumericText(text, value, motion.NumericOptions{
				Animation:            &anim,
				InheritFontFeatures:  true,
				AnimateFormatChanges: true,
			})
		})
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

	text.Set("10.0")
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("AnimateFormatChanges=true did not roll on format change")
	}
	h.SettleMotion(time.Second)
}

func TestNumericTextSettlesOnMidFlightDisableAndNegativeDuration(t *testing.T) {
	t.Run("mid-flight-disable", func(t *testing.T) {
		const ms = time.Millisecond
		for _, tc := range []struct {
			name      string
			animation ui.Animation
			wait      time.Duration
		}{
			{"delay", ui.Animation{Duration: 100 * ms, Delay: time.Second}, 400 * ms},
			{"delayed-curve", ui.Animation{Duration: 100 * ms, Delay: time.Second}, 1030 * ms},
			{"physical-spring", ui.Animation{Spring: ui.SpringOptions{Stiffness: 1, Damping: .1}}, 500 * ms},
		} {
			t.Run(tc.name, func(t *testing.T) {
				type reading struct {
					label string
					value float64
				}
				st := ui.NewSignal(reading{"1", 1.0})
				disabled := ui.NewSignal(false)

				h := testkit.New(t, func() {
					row := ui.Row()
					row.Children(func() {
						motion.NumericText(
							func() string { return st.Get().label },
							func() float64 { return st.Get().value },
							motion.NumericOptions{Animation: &tc.animation},
						)
					})
					row.Disabled(disabled)
				}, testkit.WithSize(120, 40), testkit.WithMode(theme.AppearanceDark))

				st.Set(reading{"2", 2})
				h.Frame()
				h.Advance(tc.wait)
				if !h.Animating() && !h.FrameRequested() {
					t.Fatal("expected an active native roll before disabling")
				}

				disabled.Set(true)
				h.Frame()
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("mid-flight disable left roll running (animating=%v requested=%v)",
						h.Animating(), h.FrameRequested())
				}

				disabled.Set(false)
				h.Frame()
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatal("re-enabling replayed a previous roll")
				}

				st.Set(reading{"3", 3})
				h.Frame()
				if !h.Animating() && !h.FrameRequested() {
					t.Fatal("new finite value did not roll after re-enabling")
				}
			})
		}
	})

	t.Run("negative-duration-instant", func(t *testing.T) {
		type reading struct {
			label string
			value float64
		}
		st := ui.NewSignal(reading{"1", 1.0})
		instantAnim := ui.Animation{Duration: -1, Delay: time.Second}

		h := testkit.New(t, func() {
			motion.NumericText(
				func() string { return st.Get().label },
				func() float64 { return st.Get().value },
				motion.NumericOptions{Animation: &instantAnim},
			)
		}, testkit.WithSize(120, 40), testkit.WithMode(theme.AppearanceDark))

		st.Set(reading{"2", 2})
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("negative Animation.Duration scheduled frames")
		}
	})
}

func TestApplyNumericAttachesNativeTransition(t *testing.T) {
	label := ui.NewSignal("10")
	value := ui.NewSignal(10.0)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16)).Children(func() {
			motion.ApplyNumeric(ui.Text(label).Style(s.FontSize(14)), value, motion.NumericOptions{
				Tempo: motion.NumericCompact,
			})
		})
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

	if h.Animating() || h.FrameRequested() {
		t.Fatal("initial ApplyNumeric scheduled frames")
	}
	value.Set(11)
	label.Set("11")
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("ApplyNumeric did not roll on numeric text change")
	}
	h.SettleMotion(2 * time.Second)
}

func TestNumericTextUnitCarryoverDirectionRollUpOnlyAndCallerDraw(t *testing.T) {
	// Measure vertical center-of-mass of bright pixels inside r at an early roll
	// frame: transitioning from a wide string ("999K") to a narrower one ("1M")
	// shifts outgoing ink upward when rolling UP (smaller Y center) and downward
	// when rolling DOWN (larger Y center).
	rollCentroidY := func(fromText string, fromVal float64, toText string, toVal float64, rollUpOnly bool) float64 {
		type reading struct {
			text string
			val  float64
		}
		st := ui.NewSignal(reading{fromText, fromVal})
		anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.Linear}
		var el ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.RGB(0, 0, 0)), s.Padding(16),
			).Children(func() {
				el = motion.NumericText(
					func() string { return st.Get().text },
					func() float64 { return st.Get().val },
					motion.NumericOptions{
						Animation:  &anim,
						RollUpOnly: rollUpOnly,
					},
				).Style(s.FontSize(28), s.FontWeight(700), s.TextColor(s.RGB(255, 255, 255)))
			})
		}, testkit.WithSize(200, 90), testkit.WithoutTheme())
		defer h.Close()

		st.Set(reading{toText, toVal})
		h.Frame()
		h.Advance(60 * time.Millisecond)

		img := h.Image()
		r := el.Bounds()
		var sumY, sumW float64
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				w := float64(max(c.R, c.G, c.B))
				if w > 10 {
					sumY += float64(y) * w
					sumW += w
				}
			}
		}
		if sumW == 0 {
			t.Fatalf("no visible ink during roll %q -> %q", fromText, toText)
		}
		return sumY / sumW
	}

	t.Run("unit-carryover-999K-to-1M-rolls-up", func(t *testing.T) {
		// Compare 999K -> 1M (increasing value: 999_000 -> 1_000_000) against
		// 999K -> 1M forced down via decreasing numeric value (1_000_000 -> 999_000).
		// At 20% linear progress, the outgoing wider "999K" dominates ink (80% alpha),
		// so upward exit puts the ink centroid strictly higher (smaller Y) than downward exit.
		upY := rollCentroidY("999K", 999_000, "1M", 1_000_000, false)
		downY := rollCentroidY("999K", 1_000_000, "1M", 999_000, false)
		if upY >= downY-2 {
			t.Fatalf("999K -> 1M did not roll upward relative to decreasing value: upY=%.2f downY=%.2f", upY, downY)
		}
	})

	t.Run("roll-up-only-on-decrease", func(t *testing.T) {
		// Decreasing 1_000_000 -> 999_000 with RollUpOnly=true must match upward
		// roll direction rather than downward roll direction.
		downY := rollCentroidY("999K", 1_000_000, "1M", 999_000, false)
		upOnlyY := rollCentroidY("999K", 1_000_000, "1M", 999_000, true)
		upRefY := rollCentroidY("999K", 999_000, "1M", 1_000_000, false)
		if math.Abs(upOnlyY-upRefY) > 0.5 {
			t.Fatalf("RollUpOnly decrease centroid %.2f diverged from upward reference %.2f (down=%.2f)",
				upOnlyY, upRefY, downY)
		}
		if upOnlyY >= downY-2 {
			t.Fatalf("RollUpOnly did not reverse downward roll: upOnlyY=%.2f downY=%.2f", upOnlyY, downY)
		}
	})

	t.Run("caller-draw-coexists-with-disabled-probe", func(t *testing.T) {
		type reading struct {
			text string
			val  float64
		}
		st := ui.NewSignal(reading{"10", 10})
		disabled := ui.NewSignal(false)
		marker := s.RGB(20, 220, 80)
		var el ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.RGB(0, 0, 0)), s.Padding(12),
			).Disabled(disabled).Children(func() {
				el = motion.NumericText(
					func() string { return st.Get().text },
					func() float64 { return st.Get().val },
					motion.NumericOptions{Tempo: motion.NumericCompact},
				).Style(s.FontSize(18), s.TextColor(s.RGB(255, 255, 255))).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 8, H: 8}, marker, 0)
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithoutTheme())

		b := el.Bounds()
		if px := h.Image().RGBAAt(int(b.X+2), int(b.Y+2)); px.G < 180 {
			t.Fatalf("caller Draw on NumericText was clobbered: pixel=%v", px)
		}
		st.Set(reading{"20", 20})
		h.Frame()
		h.Advance(40 * time.Millisecond)
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("expected NumericText animating before disabling")
		}
		disabled.Set(true)
		h.Frame()
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("caller Draw clobbered NumericText disabled probe")
		}
	})
}

func TestApplyNumericReactiveSuppressionOnSameNode(t *testing.T) {
	label := ui.NewSignal("10")
	value := ui.NewSignal(10.0)
	reduce := ui.NewSignal(false)
	textMounts := 0
	var node ui.Element

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.RGB(0, 0, 0)), s.Padding(16),
			).Children(func() {
				textMounts++
				node = motion.ApplyNumeric(
					ui.Text(label).Style(s.FontSize(22), s.TextColor(s.RGB(255, 255, 255))),
					value,
					motion.NumericOptions{
						Tempo: motion.NumericCompact,
					},
				)
			})
		})
	}, testkit.WithSize(200, 80), testkit.WithoutTheme())

	if textMounts != 1 || !node.Valid() {
		t.Fatalf("unexpected mount count %d", textMounts)
	}

	// Normal change rolls smoothly on the mounted text node.
	value.Set(20)
	label.Set("20")
	h.Frame()
	h.Advance(40 * time.Millisecond)
	midRoll := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	settled20 := slices.Clone(h.Image().Pix)
	if bytes.Equal(midRoll, settled20) {
		t.Fatal("expected ApplyNumeric to animate 10 -> 20 before suppression")
	}

	// Mid-roll local ReduceMotion snaps immediately on the exact same node.
	value.Set(30)
	label.Set("30")
	h.Frame()
	h.Advance(32 * time.Millisecond)
	reduce.Set(true)
	h.Frame()
	snapped30 := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	if !bytes.Equal(snapped30, h.Image().Pix) {
		t.Fatal("local ReduceMotion did not snap active ApplyNumeric transition immediately")
	}

	// Subsequent update while ReduceMotion=true renders settled immediately without crossfade.
	value.Set(40)
	label.Set("40")
	h.Frame()
	immediate40 := slices.Clone(h.Image().Pix)
	h.Advance(16 * time.Millisecond)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("suppressed ApplyNumeric remained animating after instant settle")
	}
	if !bytes.Equal(immediate40, h.Image().Pix) {
		t.Fatal("suppressed ApplyNumeric crossfaded instead of snapping to 40")
	}

	// Re-enable motion, then transition mid-roll into NaN -> snaps immediately to "—".
	reduce.Set(false)
	h.Frame()
	value.Set(50)
	label.Set("50")
	h.Frame()
	h.Advance(32 * time.Millisecond)
	value.Set(math.NaN())
	label.Set("—")
	h.Frame()
	snappedDash := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	if !bytes.Equal(snappedDash, h.Image().Pix) {
		t.Fatal("NaN value did not snap active ApplyNumeric transition immediately")
	}

	// Recover from NaN to finite 60 without rolling from "—", then roll 60 -> 70.
	value.Set(60)
	label.Set("60")
	h.Frame()
	snapped60 := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	if !bytes.Equal(snapped60, h.Image().Pix) {
		t.Fatal("first finite value after NaN rolled instead of snapping")
	}

	value.Set(70)
	label.Set("70")
	h.Frame()
	h.Advance(40 * time.Millisecond)
	mid70 := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	if bytes.Equal(mid70, h.Image().Pix) {
		t.Fatal("ApplyNumeric did not resume rolling on 60 -> 70 after NaN recovery")
	}
	if textMounts != 1 {
		t.Fatalf("ApplyNumeric remounted native text node: mounts=%d", textMounts)
	}
}

func TestNumericTextMidRollWatchRerunPreservesFrameLoop(t *testing.T) {
	type reading struct {
		text string
		val  float64
	}
	st := ui.NewSignal(reading{"10", 10})
	disabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.RGB(0, 0, 0)), s.Padding(12),
		).Disabled(disabled).Children(func() {
			motion.NumericText(
				func() string { return st.Get().text },
				func() float64 { return st.Get().val },
				motion.NumericOptions{Tempo: motion.NumericCompact},
			).Style(s.FontSize(18), s.TextColor(s.RGB(255, 255, 255)))
		})
	}, testkit.WithSize(200, 80), testkit.WithoutTheme())

	if h.Animating() || h.FrameRequested() {
		t.Fatal("initial mount of NumericText scheduled frames unexpectedly")
	}

	// Start a roll 10 -> 20.
	st.Set(reading{"20", 20})
	h.Frame()
	h.Advance(32 * time.Millisecond)
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("expected NumericText animating after value change")
	}

	// Trigger a second reactive watch re-run mid-roll with unchanged formatted
	// text (val changes 20 -> 20.001) so the watch callback re-runs without
	// starting a new roll. The mount-scoped FrameLoop must survive.
	st.Set(reading{"20", 20.001})
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("second watch re-run prematurely stopped NumericText animation")
	}

	// Now disable the ancestor mid-roll: the surviving FrameLoop must detect
	// the disabled ancestor and settle immediately.
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("NumericText FrameLoop died after second watch re-run and missed mid-roll ancestor disable")
	}
	h.AssertClean()
}

func TestNumericChangingDigitCount(t *testing.T) {
	for _, pair := range [][2]string{{"19", "9"}, {"109", "9"}, {"1,000", "999"}, {"9", "19"}, {"9", "109"}, {"999", "1,000"}} {
		t.Run(pair[0]+"-to-"+pair[1], func(t *testing.T) {
			v := ui.NewSignal(0)
			h := testkit.New(t, func() {
				motion.NumericText(func() string { return pair[v.Get()] }, func() float64 { return float64(v.Get()) }, motion.NumericOptions{Animation: &ui.Animation{Duration: time.Second, Delay: time.Second}}).Style(s.Width(160), s.FontSize(22))
			}, testkit.WithSize(160, 48))
			before := h.SnapshotRGBA()
			v.Set(1)
			h.Advance(0)
			if !testkit.ImagesEqual(before, h.SnapshotRGBA()) {
				t.Fatal("first frame mixed old and new digits")
			}
		})
	}
}

func TestApplyNumericSuppression(t *testing.T) {
	for _, reason := range []string{"disabled", "disable-midway", "format", "repeat-format", "invalid", "invalid-label-first", "reduce-midway"} {
		t.Run(reason, func(t *testing.T) {
			txt := ui.NewSignal("1000")
			val := ui.NewSignal(1000.0)
			if reason == "invalid" || reason == "invalid-label-first" {
				val.Set(math.NaN())
				txt.Set("—")
			}
			dis := ui.NewSignal(reason == "disabled")
			reduce := ui.NewSignal(false)
			anim := ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.Linear}
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduce, func() {
					ui.Column().Disabled(dis).Children(func() {
						motion.ApplyNumeric(ui.Text(txt), val, motion.NumericOptions{Animation: &anim})
					})
				})
			}, testkit.WithSize(160, 48))
			switch reason {
			case "format", "repeat-format":
				txt.Set("1,000")
				if reason == "repeat-format" {
					h.Frame()
					h.Advance(60 * time.Millisecond)
					txt.Set("1 000")
				}
			case "invalid-label-first":
				txt.Set("2")
				val.Set(2)
			default:
				val.Set(2)
				txt.Set("2")
			}
			h.Frame()
			if reason == "reduce-midway" || reason == "disable-midway" {
				h.Advance(80 * time.Millisecond)
				if !h.Animating() {
					t.Fatal("no initial roll")
				}
				if reason == "reduce-midway" {
					reduce.Set(true)
				} else {
					dis.Set(true)
				}
				h.Frame()
			}
			before := h.SnapshotRGBA()
			h.Advance(16 * time.Millisecond)
			if (reason == "disabled" || reason == "invalid" || reason == "invalid-label-first") && h.Animating() {
				t.Error("suppressed update started a roll")
			}
			h.SettleMotion(time.Second)
			if !testkit.ImagesEqual(before, h.SnapshotRGBA()) {
				t.Error("suppressed text changed pixels")
			}
			dis.Set(false)
			reduce.Set(false)
			h.Frame()
			val.Set(3)
			txt.Set("3")
			h.Frame()
			h.Advance(80 * time.Millisecond)
			mid := h.SnapshotRGBA()
			h.SettleMotion(time.Second)
			if testkit.ImagesEqual(mid, h.SnapshotRGBA()) {
				t.Error("next numeric change did not roll")
			}
		})
	}
}

func TestApplyNumericSharedSource(t *testing.T) {
	value := ui.NewSignal(1.0)
	h := testkit.New(t, func() {
		motion.ApplyNumeric(ui.Text(func() string { return strconv.Itoa(int(value.Get())) }), value, motion.NumericOptions{})
	}, testkit.WithSize(160, 48))
	value.Set(2)
	h.Frame()
	if !h.Animating() {
		t.Fatal("shared source did not roll")
	}
}

func TestApplyNumericDeferredLabel(t *testing.T) {
	for _, signedZero := range []bool{false, true} {
		value := ui.NewSignalFunc(1., func(a, b float64) bool { return math.Float64bits(a) == math.Float64bits(b) })
		label := ui.NewSignal("1")
		var el ui.Element
		h := testkit.New(t, func() {
			el = motion.ApplyNumeric(ui.Text(label), value, motion.NumericOptions{Animation: &ui.Animation{Duration: 500 * time.Millisecond}})
		}, testkit.WithSize(160, 48))
		value.Set(0)
		if signedZero {
			value.Set(math.Copysign(0, -1))
		} else {
			el.Repaint()
			h.Frame()
		}
		label.Set("0")
		h.Frame()
		h.Advance(80 * time.Millisecond)
		mid := h.SnapshotRGBA()
		h.SettleMotion(time.Second)
		if testkit.ImagesEqual(mid, h.SnapshotRGBA()) {
			t.Errorf("roll lost (signed zero=%v)", signedZero)
		}
	}
}

func TestAsyncNumericText(t *testing.T) {
	var text *ui.AsyncSource[string]
	var value *ui.AsyncSource[float64]
	h := testkit.New(t, func() {
		label, ts := ui.NewAsyncSource[string]()
		number, vs := ui.NewAsyncSource[float64]()
		text, value = ts, vs
		motion.NumericText(label, number.Get, motion.NumericOptions{})
	})
	text.Resolve("42")
	h.Frame()
	if h.HasText("42") {
		t.Fatal("label applied before value was ready")
	}
	value.Resolve(42)
	h.Frame()
	if h.Animating() || !h.HasText("42") {
		t.Fatal("first numeric label did not settle immediately")
	}
}

func TestPendingTextMotionGetters(t *testing.T) {
	type record struct {
		title  string
		amount float64
	}
	for _, kind := range []string{"blur", "reveal", "key", "numeric", "value", "apply", "swap"} {
		t.Run(kind, func(t *testing.T) {
			var src *ui.AsyncSource[*record]
			h := testkit.New(t, func() {
				data, supply := ui.NewAsyncSource[*record]()
				src = supply
				title := func() string { return data.Get().title }
				amount := func() float64 { return data.Get().amount }
				switch kind {
				case "blur", "reveal":
					motion.BlurOutUp(title, motion.BlurOutUpOptions{RevealOnMount: kind == "reveal"})
				case "key":
					motion.BlurOutUp("42", motion.BlurOutUpOptions{Key: func() any { return amount() }})
				case "numeric":
					motion.NumericText(title, 42.0, motion.NumericOptions{AnimateFormatChanges: true})
				case "value":
					motion.NumericText(title, amount, motion.NumericOptions{})
				case "apply":
					motion.ApplyNumeric(ui.Text(title), amount, motion.NumericOptions{})
				case "swap":
					motion.TextSwap(title, motion.TextSwapOptions{})
				}
			})
			src.Resolve(&record{"42", 42})
			h.Frame()
			if kind == "reveal" {
				if !h.Animating() {
					t.Fatal("missing initial reveal")
				}
				h.SettleMotion(time.Second)
			}
			if !h.HasText("42") || h.Animating() {
				t.Fatal("expected settled text after first result")
			}
			src.Resolve(&record{"43", 43})
			h.Frame()
			if !h.Animating() {
				t.Fatal("second result did not animate")
			}
			h.SettleMotion(time.Second)
			want := "43"
			if kind == "key" {
				want = "42"
			}
			if !h.HasText(want) {
				t.Fatalf("missing final text %q", want)
			}
		})
	}
}
