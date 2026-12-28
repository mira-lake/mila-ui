package slider_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestElasticSliderUnfilledHoverGlowAndMarkerBreath(t *testing.T) {
	for _, slim := range []bool{false, true} {
		t.Run(fmt.Sprintf("slim=%t", slim), func(t *testing.T) {
			value := ui.NewSignal(40.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"),
						Slim:  slim,
						Color: func() s.Color { return s.RGB(240, 96, 32) },
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceBlack))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			y := r.Y + r.H/2
			unfilledX := r.X + r.W*0.80
			markerX := r.X + r.W*0.40

			brightestNear := func(cx float32) color.RGBA {
				img := h.Image()
				best := color.RGBA{}
				bestL := -1.0
				for dx := -6; dx <= 6; dx++ {
					px := img.RGBAAt(int(math.Round(float64(cx)))+dx, int(y))
					if l := elasticRelLum(px); l > bestL {
						bestL = l
						best = px
					}
				}
				return best
			}
			markerHeight := func() int {
				img := h.Image()
				cx := int(math.Round(float64(markerX)))
				top, bot := int(r.Y+r.H), int(r.Y)
				for py := int(r.Y); py < int(r.Y+r.H); py++ {
					p := img.RGBAAt(cx, py)
					if int(p.R)-int(p.B) > 80 {
						top = min(top, py)
						bot = max(bot, py)
					}
				}
				if bot < top {
					return 0
				}
				return bot - top + 1
			}

			restUnfilled := brightestNear(unfilledX)
			restMarkerH := markerHeight()

			// Hovering on the unfilled side lights up a vivid neutral specular wave
			// without bleeding the custom accent hue past the value marker.
			moveXY(h, unfilledX, y)
			h.Advance(300 * time.Millisecond)
			hoverUnfilled := brightestNear(unfilledX)
			if int(hoverUnfilled.R) < int(restUnfilled.R)+70 {
				t.Fatalf("unfilled hover glow too dim: rest=%v hover=%v", restUnfilled, hoverUnfilled)
			}
			if hoverUnfilled.R != hoverUnfilled.B {
				t.Fatalf("unfilled hover leaked custom accent hue: %v", hoverUnfilled)
			}

			// Hovering directly over the value indicator gently lifts it as part of the wave.
			moveXY(h, markerX, y)
			h.Advance(300 * time.Millisecond)
			hoverMarkerH := markerHeight()
			if hoverMarkerH <= restMarkerH {
				t.Fatalf("value marker stayed static under hover: rest=%d hover=%d", restMarkerH, hoverMarkerH)
			}

			// Leaving returns the marker to its resting height cleanly.
			moveXY(h, markerX, r.Y+r.H+40)
			h.Advance(1 * time.Second)
			if got := markerHeight(); got != restMarkerH || h.MotionPending() {
				t.Fatalf("value marker did not return to rest: got=%d rest=%d pending=%t", got, restMarkerH, h.MotionPending())
			}
		})
	}
}

func TestElasticSliderUltraNarrowBounds(t *testing.T) {
	for _, width := range []float32{0, 1, 4, 6, 8, 12} {
		for _, slim := range []bool{false, true} {
			for _, val := range []float64{0, 50, 100} {
				t.Run(fmt.Sprintf("w=%g/slim=%t/v=%g", width, slim, val), func(t *testing.T) {
					v := ui.NewSignal(val)
					h := testkit.New(t, func() {
						tok := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill), s.Padding(16),
							s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
						).Children(func() {
							slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{
								Label: prop.Str("Tiny"),
								Slim:  slim,
							}).Style(s.Width(width))
						})
					}, testkit.WithSize(120, 100), testkit.WithMode(theme.AppearanceLight))
					r := sliderAccess(t, h, ui.RoleSlider, "Tiny").Bounds
					img := h.Image()
					bg := img.RGBAAt(2, 2)
					y := int(r.Y + r.H/2)
					for x := 0; x < img.Bounds().Dx(); x++ {
						if img.RGBAAt(x, y) == bg {
							continue
						}
						if width == 0 {
							t.Fatalf("zero-width slider painted pixel at x=%d", x)
						}
						if float32(x) < r.X-1 || float32(x) > r.X+r.W+1 {
							t.Fatalf("ultra-narrow slider painted outside bounds %+v at x=%d", r, x)
						}
					}
					if width >= 12 {
						bars, inside := 0, false
						for x := int(r.X); x < int(r.X+r.W); x++ {
							hit := img.RGBAAt(x, y) != bg
							if hit && !inside {
								bars++
							}
							inside = hit
						}
						if bars < 2 {
							t.Fatalf("width=%g slim=%t v=%g collapsed ticks into %d blob(s)", width, slim, val, bars)
						}
					}
				})
			}
		}
	}
}

func elasticCountGridTicks(img *image.RGBA, r ui.Rect, bg color.RGBA) int {
	bars, inside := 0, false
	for x := int(r.X); x < int(r.X+r.W); x++ {
		top, bot := int(r.Y+r.H), int(r.Y)
		for py := int(r.Y); py < int(r.Y+r.H); py++ {
			if img.RGBAAt(x, py) != bg {
				top = min(top, py)
				bot = max(bot, py)
			}
		}
		h := 0
		if bot >= top {
			h = bot - top + 1
		}
		// Count only grid-tick columns, excluding the tall value indicator (36..44 DIP).
		hit := h > 0 && h < 34
		if hit && !inside {
			bars++
		}
		inside = hit
	}
	return bars
}

func elasticPeakHeightNear(img *image.RGBA, r ui.Rect, bg color.RGBA, cx float32, radius int) int {
	center := int(math.Round(float64(cx)))
	best := 0
	for dx := -radius; dx <= radius; dx++ {
		x := center + dx
		if x < int(r.X) || x >= int(r.X+r.W) {
			continue
		}
		top, bot := int(r.Y+r.H), int(r.Y)
		for py := int(r.Y); py < int(r.Y+r.H); py++ {
			if img.RGBAAt(x, py) != bg {
				top = min(top, py)
				bot = max(bot, py)
			}
		}
		if bot >= top && bot-top+1 > best {
			best = bot - top + 1
		}
	}
	return best
}

func TestElasticSliderCustomSegmentsAndClamping(t *testing.T) {
	cases := []struct {
		name     string
		slim     bool
		segments int
		want     int
	}{
		{"standard-default", false, 0, 48},
		{"slim-default", true, 0, 56},
		{"negative-default", false, -8, 48},
		{"custom-16", false, 16, 16},
		{"custom-32", true, 32, 32},
		{"custom-64", true, 64, 64},
		{"clamp-low", false, 3, 12},
		{"clamp-high", true, 128, 64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(50.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label:    prop.Str("Custom"),
						Slim:     tc.slim,
						Segments: tc.segments,
					}).Style(s.Width(384))
				})
			}, testkit.WithSize(480, 120), testkit.WithMode(theme.AppearanceLight))
			// The availability gate publishes inherited disablement after the first paint.
			h.Frame()
			r := sliderAccess(t, h, ui.RoleSlider, "Custom").Bounds
			img := h.Image()
			bg := img.RGBAAt(4, 4)
			if got := elasticCountGridTicks(img, r, bg); got != tc.want {
				t.Fatalf("segments=%d slim=%t: got %d grid ticks, want %d", tc.segments, tc.slim, got, tc.want)
			}
			if h.MotionPending() {
				t.Fatal("initial render kept frames pending")
			}
		})
	}

	// Remounting across Segments densities preserves value and zero idle frames.
	value := ui.NewSignal(42.0)
	segments := ui.NewSignal(24)
	changes := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(segments.Get, func(seg int) {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Density"),
				Segments: seg,
				OnChange: func() { changes++ },
			}).Style(s.Width(336))
		})
	}, testkit.WithSize(420, 100))
	for _, next := range []int{64, 16, 0, 36} {
		segments.Set(next)
		h.Frame()
		// Remounting publishes the new gate's initial paint on the next turn.
		h.Frame()
		if value.Peek() != 42 || changes != 0 || h.MotionPending() {
			t.Fatalf("segment remount to %d disrupted control: value=%g changes=%d pending=%t",
				next, value.Peek(), changes, h.MotionPending())
		}
	}
}

func TestElasticSliderWakeTrailGradualSettleAndCap(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			value := ui.NewSignal(15.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Wake"),
						Color: func() s.Color { return s.RGB(240, 96, 32) },
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceBlack))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			r := sliderAccess(t, h, ui.RoleSlider, "Wake").Bounds
			y := r.Y + r.H/2
			posX := func(pct float32) float32 {
				if rtl {
					return r.X + r.W*(1-pct/100)
				}
				return r.X + r.W*(pct/100)
			}
			img := h.Image()
			bg := img.RGBAAt(4, 4)
			restEmptyH := elasticPeakHeightNear(img, r, bg, posX(50), 5)

			// Slow forward drag from 15% to 75% leaves a tapered trailing wake
			// behind the value indicator that shrinks gradually one bar after another.
			pressXY(h, posX(15), y)
			for pct := float32(20); pct <= 75; pct += 5 {
				h.Advance(35 * time.Millisecond)
				moveXY(h, posX(pct), y)
			}
			releaseXY(h, posX(75), y)
			// Move pointer vertically away so hover wave fades and the swept wake stands alone.
			moveXY(h, posX(75), r.Y+r.H+40)
			h.Advance(25 * time.Millisecond)
			afterDrag := h.Image()
			recentTrailH := elasticPeakHeightNear(afterDrag, r, bg, posX(65), 5)
			olderTrailH := elasticPeakHeightNear(afterDrag, r, bg, posX(25), 5)
			if recentTrailH <= olderTrailH {
				t.Fatalf("expected tapered wake behind slow drag: recent(65%%)=%d older(25%%)=%d", recentTrailH, olderTrailH)
			}
			if !h.MotionPending() {
				t.Fatal("expected trailing settle animation frames after drag")
			}

			// Advancing mid-settle lowers the trail smoothly without snapping immediately.
			h.Advance(140 * time.Millisecond)
			midSettle := h.Image()
			midTrailH := elasticPeakHeightNear(midSettle, r, bg, posX(65), 5)
			if midTrailH >= recentTrailH {
				t.Fatalf("wake trail did not shrink during settle: before=%d mid=%d", recentTrailH, midTrailH)
			}

			// Full settle returns cleanly to resting geometry with zero pending frames.
			h.Advance(2 * time.Second)
			settled := h.Image()
			restFilledH := elasticPeakHeightNear(settled, r, bg, posX(65), 5)
			if restFilledH >= recentTrailH || restFilledH <= restEmptyH || h.MotionPending() {
				t.Fatalf("did not settle cleanly: restFilled=%d restEmpty=%d recent=%d pending=%t",
					restFilledH, restEmptyH, recentTrailH, h.MotionPending())
			}

			// Slow reverse drag from 75% back to 25% eases newly unfilled bars down
			// rather than dropping them to resting empty height in a single frame.
			pressXY(h, posX(75), y)
			for pct := float32(70); pct >= 25; pct -= 5 {
				h.Advance(30 * time.Millisecond)
				moveXY(h, posX(pct), y)
			}
			releaseXY(h, posX(25), y)
			moveXY(h, posX(25), r.Y+r.H+40)
			h.Advance(25 * time.Millisecond)
			reverseTrailH := elasticPeakHeightNear(h.Image(), r, bg, posX(40), 5)
			if reverseTrailH <= restEmptyH+2 {
				t.Fatalf("reverse drag dropped bar immediately instead of easing down: reverse=%d restEmpty=%d",
					reverseTrailH, restEmptyH)
			}
			h.Advance(2 * time.Second)
			if got := elasticPeakHeightNear(h.Image(), r, bg, posX(40), 5); math.Abs(float64(got-restEmptyH)) > 1 || h.MotionPending() {
				t.Fatalf("reverse drag did not settle to empty rest: got=%d restEmpty=%d pending=%t",
					got, restEmptyH, h.MotionPending())
			}

			// Fast full-range fling stays strictly capped below the tall value indicator
			// and tapers instead of lifting the entire track into a flat wall.
			pressXY(h, posX(5), y)
			h.Advance(16 * time.Millisecond)
			moveXY(h, posX(95), y)
			releaseXY(h, posX(95), y)
			moveXY(h, posX(95), r.Y+r.H+40)
			h.Advance(16 * time.Millisecond)
			fling := h.Image()
			indicatorH := elasticPeakHeightNear(fling, r, bg, posX(95), 4)
			nearHeadH := elasticPeakHeightNear(fling, r, bg, posX(85), 5)
			farBehindH := elasticPeakHeightNear(fling, r, bg, posX(20), 5)
			if !(nearHeadH < indicatorH-4 && nearHeadH > farBehindH) {
				t.Fatalf("fast fling violated restrained cap or taper: indicator=%d nearHead=%d farBehind=%d",
					indicatorH, nearHeadH, farBehindH)
			}
			h.Advance(2 * time.Second)
			if h.MotionPending() {
				t.Fatal("fast fling did not settle to idle")
			}
		})
	}
}

func TestElasticSliderKeyboardWakeAndExternalQuietSync(t *testing.T) {
	for _, step := range []float64{5, 0.5} {
		t.Run(fmt.Sprintf("step=%g", step), func(t *testing.T) {
			value := ui.NewSignal(40.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"),
						Step:  step,
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			h.Key(0, ui.KeyTab)
			h.Frame()
			if h.MotionPending() {
				t.Fatal("focus alone should not keep frames pending")
			}

			// Sample the crossed tick behind the new indicator position for multi-bar
			// steps, or the immediate visible neighbor for single-bar steps.
			bg := h.Image().RGBAAt(4, 4)
			probeX := r.X + r.W*float32((40+step)/100) + r.W/48
			if step >= 5 {
				probeX = r.X + r.W*float32(42)/100
			}
			restProbeH := elasticPeakHeightNear(h.Image(), r, bg, probeX, 3)

			// Keyboard step produces a visible local ripple that settles cleanly.
			h.Key(0, ui.KeyRight)
			if value.Peek() != 40+step {
				t.Fatalf("keyboard step failed: got %g want %g", value.Peek(), 40+step)
			}
			activeProbeH := elasticPeakHeightNear(h.Image(), r, bg, probeX, 3)
			if activeProbeH <= restProbeH+1 {
				t.Fatalf("keyboard step produced no visible ripple: rest=%d active=%d", restProbeH, activeProbeH)
			}
			h.Advance(2 * time.Second)
			if got := elasticPeakHeightNear(h.Image(), r, bg, probeX, 3); got >= activeProbeH || h.MotionPending() {
				t.Fatalf("keyboard wake did not settle: settled=%d active=%d pending=%t", got, activeProbeH, h.MotionPending())
			}

			// External host updates synchronize immediately without spurious wake frames.
			value.Set(80)
			h.Frame()
			if h.MotionPending() {
				t.Fatal("external host update launched spurious wake animation")
			}
			if height := elasticPeakHeightNear(h.Image(), r, bg, r.X+r.W*0.80, 4); height < 38 {
				t.Fatalf("external host update did not move value indicator: h=%d", height)
			}
		})
	}
}

func TestElasticSliderWakeStopsOnInactiveHiddenDisabledAndReduced(t *testing.T) {
	for _, mode := range []string{"inactive", "window-hidden", "hidden", "ancestor-disabled", "reduced"} {
		t.Run(mode, func(t *testing.T) {
			value := ui.NewSignal(20.0)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					ui.Column().Style(s.Width(336)).Hidden(hidden).Disabled(disabled).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
								Label: prop.Str("Guarded"),
							})
						})
					})
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight))
			r := sliderAccess(t, h, ui.RoleSlider, "Guarded").Bounds
			y := r.Y + r.H/2
			pressXY(h, r.X+r.W*0.20, y)
			h.Advance(24 * time.Millisecond)
			moveXY(h, r.X+r.W*0.70, y)
			releaseXY(h, r.X+r.W*0.70, y)
			moveXY(h, r.X+r.W*0.70, r.Y+r.H+40)
			if !h.MotionPending() {
				t.Fatal("expected active wake animation before interruption")
			}
			switch mode {
			case "inactive":
				h.SetWindowActive(false)
			case "window-hidden":
				h.SetWindowHidden(true)
			case "hidden":
				hidden.Set(true)
			case "ancestor-disabled":
				disabled.Set(true)
			case "reduced":
				reduced.Set(true)
			}
			h.Frame()
			h.Frame()
			if h.MotionPending() {
				t.Fatalf("mode %q left animation frames pending", mode)
			}
		})
	}
}

func TestElasticSliderDistantClickSnapsMidTrackAndRipplesLanding(t *testing.T) {
	for _, tc := range []struct {
		name      string
		start     float64
		clickPct  float32
		midFilled bool
	}{
		{"backward-90-to-10", 90, 10, false},
		{"forward-10-to-90", 10, 90, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.start)
			fill := s.RGB(240, 96, 32)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Jump"),
						Color: func() s.Color { return fill },
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceBlack))
			r := sliderAccess(t, h, ui.RoleSlider, "Jump").Bounds
			y := r.Y + r.H/2
			bg := h.Image().RGBAAt(4, 4)

			// Click far across the track and move the pointer vertically away so
			// hover does not obscure the landing neighborhood.
			clickX := r.X + r.W*(tc.clickPct/100)
			clickXY(h, clickX, y)
			moveXY(h, clickX, r.Y+r.H+40)
			img := h.Image()

			// Mid-track (50%) lies outside the landing ripple and must already be
			// at its resting height and fill color on the first frame.
			midX := r.X + r.W*0.50
			midH := elasticPeakHeightNear(img, r, bg, midX, 5)
			midCol := img.RGBAAt(int(math.Round(float64(midX+r.W/96))), int(y))
			if tc.midFilled {
				if midH < 21 || midH > 23 || int(midCol.R)-int(midCol.B) < 80 {
					t.Fatalf("forward distant click left mid-track off rest: h=%d col=%v", midH, midCol)
				}
			} else {
				if midH < 15 || midH > 17 || midCol.R != midCol.B {
					t.Fatalf("backward distant click left mid-track fading instead of snapped to empty rest: h=%d col=%v", midH, midCol)
				}
			}

			// The landing neighborhood shows a compact local ripple that settles cleanly.
			landNearX := clickX + r.W/48
			if tc.clickPct > 50 {
				landNearX = clickX - r.W/48
			}
			landH := elasticPeakHeightNear(img, r, bg, landNearX, 3)
			h.Advance(2 * time.Second)
			settledLandH := elasticPeakHeightNear(h.Image(), r, bg, landNearX, 3)
			if landH <= settledLandH || h.MotionPending() {
				t.Fatalf("distant click landing did not ripple and settle: initial=%d settled=%d pending=%t",
					landH, settledLandH, h.MotionPending())
			}
		})
	}
}

func TestElasticSliderContinuousBackwardDragFadesTrailingBarsMidDrag(t *testing.T) {
	value := ui.NewSignal(85.0)
	fill := s.RGB(240, 96, 32)
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("Reverse"),
				Color: func() s.Color { return fill },
			}).Style(s.Width(336))
		})
	}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceBlack))
	r := sliderAccess(t, h, ui.RoleSlider, "Reverse").Bounds
	y := r.Y + r.H/2
	posX := func(pct float32) float32 { return r.X + r.W*(pct/100) }

	// Sample the brightest pixel on a bar near pct along the midline.
	warmthAt := func(img *image.RGBA, pct float32) int {
		cx := int(math.Round(float64(posX(pct))))
		best := -1
		for dx := -4; dx <= 4; dx++ {
			p := img.RGBAAt(cx+dx, int(y))
			if diff := int(p.R) - int(p.B); diff > best {
				best = diff
			}
		}
		return best
	}

	filledWarmth := warmthAt(h.Image(), 70)
	// Continuous spaced backward moves without releasing must keep fading
	// earlier exited bars (70%) while the pointer is still moving toward 20%.
	pressXY(h, posX(85), y)
	for pct := float32(80); pct >= 20; pct -= 5 {
		h.Advance(35 * time.Millisecond)
		moveXY(h, posX(pct), y)
	}
	midDragImg := h.Image()
	earlyExitedWarmth := warmthAt(midDragImg, 70)
	recentExitedWarmth := warmthAt(midDragImg, 28)
	if !(earlyExitedWarmth < filledWarmth/3 && earlyExitedWarmth < recentExitedWarmth) {
		t.Fatalf("continuous reverse drag stalled earlier bar fade while still moving: filled=%d early(70%%)=%d recent(28%%)=%d",
			filledWarmth, earlyExitedWarmth, recentExitedWarmth)
	}
	releaseXY(h, posX(20), y)
	h.Advance(2 * time.Second)
	if h.MotionPending() {
		t.Fatal("continuous reverse drag did not settle after release")
	}
}

func TestElasticSliderNaNValueRendersDeterministicallyAndRecovers(t *testing.T) {
	value := ui.NewSignal(math.NaN())
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("NaN"),
			}).Style(s.Width(336))
		})
	}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight))
	// The availability gate publishes inherited disablement after the first paint.
	h.Frame()
	acc := sliderAccess(t, h, ui.RoleSlider, "NaN")
	if acc.Now != 0 {
		t.Fatalf("NaN slider accessibility Now = %v, want finite lower bound 0", acc.Now)
	}
	r := acc.Bounds
	img := h.Image()
	bg := img.RGBAAt(4, 4)
	// View sampling clamps NaN to a finite resting position without mutating host state.
	if !math.IsNaN(value.Peek()) || h.MotionPending() {
		t.Fatalf("NaN host value mutated or left frames pending: value=%g pending=%t", value.Peek(), h.MotionPending())
	}
	if height := elasticPeakHeightNear(img, r, bg, r.X+2, 6); height < 38 {
		t.Fatalf("NaN value did not render finite start indicator: h=%d", height)
	}
	value.Set(60)
	h.Frame()
	if height := elasticPeakHeightNear(h.Image(), r, bg, r.X+r.W*0.60, 4); height < 38 || h.MotionPending() {
		t.Fatalf("failed to recover after finite value returned: h=%d pending=%t", height, h.MotionPending())
	}
}

func TestElasticSliderResizeAcrossDensityBoundaryWithInput(t *testing.T) {
	value := ui.NewSignal(25.0)
	width := ui.NewSignal(float32(336))
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("Resize"),
			}).Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) }))
		})
	}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight))
	r := sliderAccess(t, h, ui.RoleSlider, "Resize").Bounds
	y := r.Y + r.H/2
	pressXY(h, r.X+r.W*0.25, y)
	// Cross below the narrow-density threshold (48 * 3.6 = 172.8 DIP) on the
	// same frame as a live drag edit; queued wake must survive and settle cleanly.
	width.Set(120)
	h.Advance(24 * time.Millisecond)
	moveXY(h, r.X+120*0.75, y)
	releaseXY(h, r.X+120*0.75, y)
	moveXY(h, r.X+120*0.75, r.Y+r.H+40)
	if !h.MotionPending() {
		t.Fatal("resize crossing density threshold dropped the active wake")
	}
	h.Advance(2 * time.Second)
	if h.MotionPending() {
		t.Fatal("resized slider did not settle to idle")
	}
}

func TestElasticSliderBoundsValidationAndExtremeValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		lo, hi float64
	}{
		{"equal", 50, 50},
		{"reversed", 100, 0},
	} {
		t.Run("panics-"+tc.name, func(t *testing.T) {
			panicked := false
			func() {
				defer func() {
					if recover() != nil {
						panicked = true
					}
				}()
				v := ui.NewSignal(tc.lo)
				testkit.New(t, func() {
					slider.ElasticSlider(v, tc.lo, tc.hi, slider.ElasticSliderOptions{Label: prop.Str("Invalid")})
				}, testkit.WithSize(320, 100))
			}()
			if !panicked {
				t.Fatalf("expected panic for bounds [%g, %g]", tc.lo, tc.hi)
			}
		})
	}

	for _, rtl := range []bool{false, true} {
		for _, tc := range []struct {
			name     string
			val      float64
			wantFrac float32
		}{
			{"below-min", -25, 0},
			{"at-min", 0, 0},
			{"at-max", 100, 1},
			{"above-max", 150, 1},
			{"nan", math.NaN(), 0},
		} {
			t.Run(fmt.Sprintf("rtl=%t/%s", rtl, tc.name), func(t *testing.T) {
				v := ui.NewSignal(tc.val)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
						s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
					).Children(func() {
						slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{
							Label: prop.Str("Clamp"),
						}).Style(s.Width(336))
					})
				}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				r := sliderAccess(t, h, ui.RoleSlider, "Clamp").Bounds
				img := h.Image()
				bg := img.RGBAAt(4, 4)
				vis := tc.wantFrac
				if rtl {
					vis = 1 - vis
				}
				wantX := r.X + max(float32(2), min(r.W-2, vis*r.W))
				if height := elasticPeakHeightNear(img, r, bg, wantX, 6); height < 38 {
					t.Fatalf("marker missing near expected edge x=%g (vis=%g): peak h=%d", wantX, vis, height)
				}
			})
		}
	}
}

func TestElasticNeverVisibleKeyboard(t *testing.T) {
	v := ui.NewSignal(40.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level")})
		})
	}, testkit.WithSize(320, 5))
	h.SettleFrames(3)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	if v.Peek() != 40 {
		t.Fatal(v.Peek())
	}
}

func TestElasticOffscreenTracksWindow(t *testing.T) {
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Position(s.Absolute), s.Top(400), s.Width(320)).Children(func() {
			slider.ElasticSlider(ui.NewSignal(0.), 0, 100, slider.ElasticSliderOptions{Color: func() s.Color { calls++; return s.Color{} }})
		})
	}, testkit.WithSize(400, 120))
	h.SettleFrames(4)
	before := calls
	h.SetWindowActive(false)
	h.SettleFrames(2)
	if calls == before {
		t.Fatal("offscreen watcher missed window state")
	}
}

func TestElasticAsyncColor(t *testing.T) {
	var src *ui.AsyncSource[s.Color]
	h := testkit.New(t, func() {
		fill, source := ui.NewAsyncSource[s.Color]()
		src = source
		slider.ElasticSlider(ui.NewSignal(50.), 0, 100, slider.ElasticSliderOptions{
			Label: prop.Str("Level"), Color: fill.Get,
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	marker := func() color.RGBA {
		return h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	}
	fallback := marker()
	fill := s.RGB(240, 96, 32)
	src.Resolve(fill)
	h.Frame()
	if got := marker(); got != uiColorRGBA(fill) || got == fallback {
		t.Errorf("first color at rest = %v, want %v (pending %v)", got, uiColorRGBA(fill), fallback)
	}
	src.Resolve(s.Color{})
	h.Frame()
	if got := marker(); got != fallback {
		t.Errorf("unset color = %v, want %v", got, fallback)
	}
}

func TestElasticAsyncColorPendingDisable(t *testing.T) {
	value, disabled := ui.NewSignal(50.), ui.NewSignal(false)
	cancels := 0
	h := testkit.New(t, func() {
		fill, _ := ui.NewAsyncSource[s.Color]()
		slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
			Label: prop.Str("Level"), Color: fill.Get,
			OnCommit: func() { t.Error("disabled drag committed") },
			OnCancel: func() { cancels++ },
		}).Disabled(disabled)
	}, testkit.WithSize(320, 100))
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	pressXY(h, r.X+r.W/4, r.Y+r.H/2)
	if value.Peek() == 50 {
		t.Fatal("drag did not start")
	}
	disabled.Set(true)
	h.SettleFrames(3)
	if value.Peek() != 50 || cancels != 1 {
		t.Errorf("pending color blocked rollback: value=%g cancels=%d", value.Peek(), cancels)
	}
}
