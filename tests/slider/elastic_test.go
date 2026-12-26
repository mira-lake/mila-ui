package slider_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func elasticInk(h *testkit.Harness, dark bool) image.Rectangle {
	img := h.Image()
	r := image.Rectangle{}
	for y := 25; y < 90; y++ {
		for x := 5; x < img.Bounds().Dx()-5; x++ {
			p := img.RGBAAt(x, y)
			ink := p.R < 100
			if dark {
				ink = p.R > 160
			}
			if ink {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func saveElastic(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	if dir := os.Getenv("MILA_ELASTIC_EVIDENCE"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, h.Image())
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}

func TestElasticSliderNativeScaleAndIndependentInstances(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			value := ui.NewSignal(60.0)
			other := ui.NewSignal(25.0)
			disabled := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label:    prop.Str("Volume"),
						Slim:     slim,
						Step:     5,
						OnChange: func() { changes++ },
					}).Disabled(disabled)
					slider.ElasticSlider(other, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Other")})
				})
			}, testkit.WithSize(400, 180), testkit.WithMode(theme.AppearanceLight))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			a := sliderAccess(t, h, ui.RoleSlider, "Volume")
			if a.Min != 0 || a.Max != 100 || a.Step != 5 {
				t.Fatalf("scale %+v", a)
			}
			clickXY(h, a.Bounds.X+a.Bounds.W*.7, a.Bounds.Y+24)
			want := 70.0
			if rtl {
				want = 30
			}
			if value.Peek() != want || changes != 1 || other.Peek() != 25 {
				t.Fatalf("pointer %g changes %d other %g", value.Peek(), changes, other.Peek())
			}
			h.Key(0, ui.KeyRight)
			if rtl {
				want -= 5
			} else {
				want += 5
			}
			if value.Peek() != want {
				t.Fatal("native directional step")
			}
			h.Key(0, ui.KeyEnd)
			if value.Peek() != 100 {
				t.Fatal("End")
			}
			pressXY(h, a.Bounds.X+a.Bounds.W*.5, a.Bounds.Y+24)
			moveXY(h, a.Bounds.X-40, a.Bounds.Y+24)
			want = 0
			if rtl {
				want = 100
			}
			if value.Peek() != want {
				t.Fatal("endpoint exceeded")
			}
			releaseXY(h, a.Bounds.X-40, a.Bounds.Y+24)
			disabled.Set(true)
			h.Frame()
			before := changes
			h.Key(0, ui.KeyHome)
			clickXY(h, 140, 24)
			if value.Peek() != want || changes != before {
				t.Fatal("disabled edited")
			}
			disabled.Set(false)
			value.Set(45)
			h.Frame()
			if changes != before || other.Peek() != 25 {
				t.Fatal("external adoption emitted change or leaked state")
			}
		}
	}
}

func TestElasticSliderRenderedSpringReducedMotionAndRest(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			mode := theme.AppearanceLight
			if dark {
				mode = theme.AppearanceDark
			}
			value := ui.NewSignal(100.0)
			reduced := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					ui.Column().Style(s.Width(280)).Hidden(hidden).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
								Label: prop.Str("Level"),
								Slim:  slim,
							})
						})
					})
				})
			}, testkit.WithSize(420, 140), testkit.WithMode(mode))
			base := elasticInk(h, dark)
			resting := 40
			if slim {
				resting = 36
			}
			if base.Dy() < resting-1 || base.Dy() > resting+1 {
				t.Fatalf("baseline geometry %+v want dy~%d", base, resting)
			}
			bars, inside := 0, false
			img := h.Image()
			for x := 5; x < img.Bounds().Dx()-5; x++ {
				pixel := img.RGBAAt(x, 48)
				ink := pixel.R < 100
				if dark {
					ink = pixel.R > 160
				}
				if ink && !inside {
					bars++
				}
				inside = ink
			}
			wantBars := 48
			if slim {
				wantBars = 56
			}
			if bars != wantBars {
				t.Fatalf("segment density: got %d want %d", bars, wantBars)
			}

			saveElastic(t, h, fmt.Sprintf("slim-%t-dark-%t-idle", slim, dark))
			pressXY(h, 302, 48)
			moveXY(h, 370, 48)
			h.Advance(200 * time.Millisecond)
			h.Frame()
			pulled := elasticInk(h, dark)
			if pulled.Max.X <= base.Max.X+4 || pulled.Dy() < base.Dy()+2 || value.Peek() != 100 {
				t.Fatalf("no spring deformation base %+v pulled %+v value %g", base, pulled, value.Peek())
			}
			saveElastic(t, h, fmt.Sprintf("slim-%t-dark-%t-pull", slim, dark))
			releaseXY(h, 370, 48)
			h.Advance(80 * time.Millisecond)
			h.Frame()
			middle := elasticInk(h, dark)
			saveElastic(t, h, fmt.Sprintf("slim-%t-dark-%t-return", slim, dark))
			h.Advance(2 * time.Second)
			h.Frame()
			if got := elasticInk(h, dark); math.Abs(float64(got.Max.X-base.Max.X)) > 1 || math.Abs(float64(got.Dy()-base.Dy())) > 1 || h.MotionPending() {
				t.Fatalf("did not settle: middle %+v end %+v pending %t", middle, got, h.MotionPending())
			}
			pressXY(h, 302, 48)
			moveXY(h, 370, 48)
			reduced.Set(true)
			h.Frame()
			if got := elasticInk(h, dark); got != base || h.MotionPending() {
				t.Fatalf("instance reduced motion did not snap to rest: got %+v base %+v pending=%t", got, base, h.MotionPending())
			}
			releaseXY(h, 370, 48)
			reduced.Set(false)
			h.SetPreferences(ui.Preferences{ReduceMotion: true})
			pressXY(h, 302, 48)
			moveXY(h, 370, 48)
			if got := elasticInk(h, dark); got != base || h.MotionPending() {
				t.Fatalf("system reduced motion did not stay at rest: got %+v base %+v pending=%t", got, base, h.MotionPending())
			}
			releaseXY(h, 370, 48)
			h.SetPreferences(ui.Preferences{})
			pressXY(h, 250, 48)
			h.Advance(80 * time.Millisecond)
			hidden.Set(true)
			h.Frame()
			h.Advance(2 * time.Second)
			if h.MotionPending() {
				t.Fatal("hidden control keeps frames pending")
			}
		}
	}
}

func TestElasticSliderDensityChangePreservesValue(t *testing.T) {
	value := ui.NewSignal(45.0)
	slim := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(slim.Get, func(isSlim bool) {
			slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Volume"),
				Slim:     isSlim,
				OnChange: func() { changes++ },
			}).Style(s.Width(280))
		})
	}, testkit.WithSize(360, 100))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Volume") {
		t.Fatal("native focus unavailable")
	}
	for _, size := range []bool{true, false, true} {
		slim.Set(size)
		before := changes
		h.Frame()
		if value.Peek() != 45 || changes != before {
			t.Fatal("density remount altered value or emitted an edit")
		}
	}
	h.MustFocus("Volume")
	h.Key(0, ui.KeyRight)
	if value.Peek() != 46 || changes != 1 {
		t.Fatal("native keys lost after density remounts")
	}
}

func TestElasticSliderFiniteDistantPointer(t *testing.T) {
	for _, scale := range []float32{1, .5} {
		for _, slim := range []bool{false, true} {
			t.Run(fmt.Sprintf("scale=%g/slim=%t", scale, slim), func(t *testing.T) {
				value := ui.NewSignal(50.0)
				h := testkit.New(t, func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"),
						Slim:  slim,
					}).Style(s.Width(280), s.Pose(s.Transform{ScaleX: scale, ScaleY: 1}))
				}, testkit.WithSize(400, 120))
				r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
				y := r.Y + r.H/2
				pressXY(h, r.X+r.W/2, y)
				for _, endpoint := range []struct {
					x    float32
					want float64
				}{{math.MaxFloat32, 100}, {-math.MaxFloat32, 0}} {
					moveXY(h, endpoint.x, y)
					h.Image()
					if value.Peek() != endpoint.want {
						t.Fatalf("distant pointer set value to %g, want %g", value.Peek(), endpoint.want)
					}
				}
				h.CancelPress()
				h.Advance(2 * time.Second)
				if value.Peek() != 0 || h.MotionPending() {
					t.Fatalf("cancel did not preserve endpoint and settle: value=%g pending=%t", value.Peek(), h.MotionPending())
				}
			})
		}
	}
}

func TestElasticSliderRestingStaircaseAndFocusedStretch(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("slim=%t/rtl=%t", slim, rtl), func(t *testing.T) {
				segments := 48
				if slim {
					segments = 56
				}
				value := ui.NewSignal(50.0)
				fill := s.RGB(240, 96, 32)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
						s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
					).Children(func() {
						slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
							Label: prop.Str("Level"),
							Slim:  slim,
							Color: func() s.Color { return fill },
						}).Style(s.Width(336))
					})
				}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceDark))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				h.Key(0, ui.KeyTab)
				r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
				y := r.Y + r.H/2
				pitch := r.W / float32(segments)
				direction := float32(1)
				if rtl {
					direction = -1
				}
				img := h.Image()
				bg := img.RGBAAt(4, 4)
				tickHeight := func(x float32) int {
					cx := int(math.Round(float64(x)))
					top, bot := int(r.Y+r.H), int(r.Y)
					for py := int(r.Y); py < int(r.Y+r.H); py++ {
						if img.RGBAAt(cx, py) != bg {
							top = min(top, py)
							bot = max(bot, py)
						}
					}
					if bot < top {
						return 0
					}
					return bot - top + 1
				}
				// Verify resting hierarchy: active cursor peak > filled body > distant empty tick.
				activeX := r.X + r.W/2
				filledFarX := r.X + r.W/2 - direction*pitch*6.5
				emptyFarX := r.X + r.W/2 + direction*pitch*6.5
				hActive := tickHeight(activeX)
				hFilled := tickHeight(filledFarX)
				hEmpty := tickHeight(emptyFarX)
				if !(hActive >= hFilled+12 && hFilled > hEmpty && hEmpty >= 5) {
					t.Fatalf("resting tick hierarchy off: active=%d filled=%d empty=%d", hActive, hFilled, hEmpty)
				}
				// Verify color contrast between filled and empty ends.
				filledSample := img.RGBAAt(int(math.Round(float64(filledFarX))), int(y))
				emptySample := img.RGBAAt(int(math.Round(float64(emptyFarX))), int(y))
				if filledSample == emptySample || filledSample.R <= emptySample.R+40 {
					t.Fatalf("filled vs empty color distinction too weak: filled=%v empty=%v", filledSample, emptySample)
				}

				end := r.X + r.W/2 + direction*r.W/2
				outside := end + direction*65
				pressXY(h, end-direction, y)
				moveXY(h, outside, y)
				h.Advance(180 * time.Millisecond)
				if value.Peek() != 100 || !h.Focused("Level") {
					t.Fatalf("pull changed endpoint semantics: value=%g focus=%t", value.Peek(), h.Focused("Level"))
				}
				img = h.Image()
				var bars, ring image.Rectangle
				for py := int(r.Y) - 5; py < int(r.Y+r.H)+5; py++ {
					for px := int(r.X) - 20; px < int(r.X+r.W)+20; px++ {
						pixel := img.RGBAAt(px, py)
						p := image.Rect(px, py, px+1, py+1)
						switch {
						case pixel.R > 170 && pixel.B < 120:
							bars = bars.Union(p)
						case pixel.B > 190 && pixel.R < 150:
							ring = ring.Union(p)
						}
					}
				}
				if bars.Empty() || ring.Empty() || !bars.In(ring.Inset(1)) {
					t.Fatalf("ring does not contain focused pull: bars=%v ring=%v", bars, ring)
				}
				releaseXY(h, outside, y)
			})
		}
	}
}

func TestElasticSliderHoverFollowsPointerOwnership(t *testing.T) {
	for _, slim := range []bool{false, true} {
		t.Run(fmt.Sprintf("slim=%t", slim), func(t *testing.T) {
			value := ui.NewSignal(100.0)
			changes := 0
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label:    prop.Str("Level"),
						Slim:     slim,
						OnChange: func() { changes++ },
					}).Style(s.Width(280))
					ui.Box().Style(s.Height(24))
					ui.Button("Other")
				})
			}, testkit.WithSize(420, 150), testkit.WithMode(theme.AppearanceLight))
			base := h.Image()
			a := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			sameTrack := func() bool {
				got := h.Image()
				for y := int(a.Y); y < int(a.Y+a.H); y++ {
					for x := int(a.X) - 16; x < int(a.X+a.W)+16; x++ {
						if got.RGBAAt(x, y) != base.RGBAAt(x, y) {
							return false
						}
					}
				}
				return true
			}
			x, y := a.X+a.W/2, a.Y+a.H/2
			button := sliderAccess(t, h, ui.RoleButton, "Other").Bounds
			pressXY(h, button.X+button.W/2, button.Y+button.H/2)
			moveXY(h, x, y)
			h.Frame()
			h.Advance(time.Second)
			if !sameTrack() || h.MotionPending() {
				t.Fatalf("foreign capture deformed bars, pending %t", h.MotionPending())
			}
			releaseXY(h, x, y)
			h.Advance(time.Second)
			if sameTrack() || h.MotionPending() {
				t.Fatalf("ordinary hover did not settle at a crest, pending %t", h.MotionPending())
			}
			if value.Peek() != 100 || changes != 0 || h.Focused("Level") {
				t.Fatalf("foreign capture or hover edited/focused the slider: value=%g changes=%d", value.Peek(), changes)
			}
			for _, btn := range []int{1, 2} {
				h.PressButton(ui.Point{X: x, Y: y}, btn, 1)
				moveXY(h, a.X-16, y)
				h.Advance(time.Second)
				if !sameTrack() || h.MotionPending() || value.Peek() != 100 || changes != 0 {
					t.Fatalf("button %d pulled or edited the slider: value=%g changes=%d pending=%t", btn, value.Peek(), changes, h.MotionPending())
				}
				h.ReleaseButton(ui.Point{X: a.X - 16, Y: y}, btn)
			}
		})
	}
}

func elasticRelLum(c color.RGBA) float64 {
	chanLum := func(v uint8) float64 {
		f := float64(v) / 255.0
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*chanLum(c.R) + 0.7152*chanLum(c.G) + 0.0722*chanLum(c.B)
}

func elasticContrast(a, b color.RGBA) float64 {
	la, lb := elasticRelLum(a), elasticRelLum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func elasticColorDist(a, b color.RGBA) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}

func TestElasticSliderQuietContrastAcrossThreeThemes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, slim := range []bool{false, true} {
			value := ui.NewSignal(50.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"),
						Slim:  slim,
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(mode))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			img := h.Image()
			bg := img.RGBAAt(4, 4)
			emptyX := int(math.Round(float64(r.X + r.W*0.88)))
			cursorX := int(math.Round(float64(r.X + r.W*0.50)))
			y := int(r.Y + r.H/2)
			sampleNear := func(cx int) color.RGBA {
				best := bg
				bestCR := 1.0
				for dx := -8; dx <= 8; dx++ {
					px := img.RGBAAt(cx+dx, y)
					if cr := elasticContrast(px, bg); cr > bestCR {
						bestCR = cr
						best = px
					}
				}
				return best
			}
			emptyCR := elasticContrast(sampleNear(emptyX), bg)
			cursorCR := elasticContrast(sampleNear(cursorX), bg)
			if emptyCR < 3.0 || cursorCR < 10.0 {
				t.Fatalf("mode=%v slim=%t contrast off: empty=%.2f:1 (want >=3.0) cursor=%.2f:1 (want >=10.0)",
					mode, slim, emptyCR, cursorCR)
			}
		}
	}
}

func TestElasticSliderValueMarkerSeparatesFillDuringHover(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("slim=%t/rtl=%t", slim, rtl), func(t *testing.T) {
				value := ui.NewSignal(50.0)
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
				direction := float32(1)
				if rtl {
					h.SetDirection(ui.RightToLeft)
					direction = -1
				}
				r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
				segments := 48
				if slim {
					segments = 56
				}
				pitch := r.W / float32(segments)
				center, y := r.X+r.W/2, r.Y+r.H/2
				filledX, emptyX := center-direction*1.5*pitch, center+direction*1.5*pitch
				markerCenter := func(img *image.RGBA) float32 {
					t.Helper()
					total, weight := float32(0), float32(0)
					// Only the long value line reaches this high with fill ink.
					for x := int(r.X); x < int(r.X+r.W); x++ {
						p := img.RGBAAt(x, int(r.Y)+7)
						w := float32(int(p.R) - int(p.B))
						if w > 0 {
							total += (float32(x) + .5) * w
							weight += w
						}
					}
					if weight == 0 {
						t.Fatal("value marker is missing above the tick field")
					}
					return total / weight
				}
				rest := markerCenter(h.Image())
				moveXY(h, emptyX, y)
				h.Advance(time.Second)
				img := h.Image()
				if hovered := markerCenter(img); math.Abs(float64(hovered-rest)) > .2 {
					t.Fatalf("hover moved the value line: rest=%g hover=%g", rest, hovered)
				}
				fill := img.RGBAAt(int(math.Round(float64(filledX))), int(y))
				empty := img.RGBAAt(int(math.Round(float64(emptyX))), int(y))
				if int(fill.R)-int(fill.B) < 100 || empty.R != empty.B || empty.R < 80 {
					t.Fatalf("hover blurred the fill boundary: filled=%v unfilled=%v", fill, empty)
				}

				value.Set(50.5)
				h.Frame()
				want := center + direction*r.W*.005
				// Less than one tick of value change still moves the marker.
				if got := markerCenter(h.Image()); math.Abs(float64(got-want)) > .45 || math.Abs(float64(got-rest)) < 1 {
					t.Fatalf("marker position %g, want %g after moving from %g", got, want, rest)
				}
			})
		}
	}
}

func TestElasticSliderNarrowWidthPreservesSeparation(t *testing.T) {
	for _, width := range []float32{72, 48} {
		for _, slim := range []bool{false, true} {
			t.Run(fmt.Sprintf("w=%g/slim=%t", width, slim), func(t *testing.T) {
				value := ui.NewSignal(100.0)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Padding(16),
						s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
					).Children(func() {
						slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
							Label: prop.Str("Narrow"),
							Slim:  slim,
						}).Style(s.Width(width))
					})
				}, testkit.WithSize(160, 100), testkit.WithMode(theme.AppearanceLight))
				r := sliderAccess(t, h, ui.RoleSlider, "Narrow").Bounds
				img := h.Image()
				bg := img.RGBAAt(2, 2)
				y := int(r.Y + r.H/2)
				bars, inside := 0, false
				for x := int(r.X); x < int(r.X+r.W); x++ {
					hit := img.RGBAAt(x, y) != bg
					if hit && !inside {
						bars++
					}
					inside = hit
				}
				if bars < 6 {
					t.Fatalf("narrow width %g slim=%t merged ticks into %d blobs (want >= 6 separated ticks)", width, slim, bars)
				}
			})
		}
	}
}

func TestElasticSliderDisabledHierarchyMonotonic(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, slim := range []bool{false, true} {
			value := ui.NewSignal(50.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Disabled"),
						Slim:  slim,
					}).Disabled(true).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(mode))
			r := sliderAccess(t, h, ui.RoleSlider, "Disabled").Bounds
			img := h.Image()
			bg := img.RGBAAt(4, 4)
			y := int(r.Y + r.H/2)
			segments := 48
			if slim {
				segments = 56
			}
			pitch := r.W / float32(segments)
			sampleTick := func(idx int) color.RGBA {
				cx := int(math.Round(float64(r.X + (float32(idx)+0.5)*pitch)))
				return img.RGBAAt(cx, y)
			}
			filledNeighbor := sampleTick(segments/2 - 1)
			emptyNeighbor := sampleTick(segments / 2)
			emptyFar := sampleTick(segments - 2)
			dFilled := elasticColorDist(filledNeighbor, bg)
			dEmptyNear := elasticColorDist(emptyNeighbor, bg)
			dEmptyFar := elasticColorDist(emptyFar, bg)
			if !(dFilled > dEmptyNear && dEmptyNear >= dEmptyFar && dEmptyFar > 0) {
				t.Fatalf("mode=%v slim=%t disabled hierarchy inverted: filled=%v(d=%d) emptyNear=%v(d=%d) emptyFar=%v(d=%d)",
					mode, slim, filledNeighbor, dFilled, emptyNeighbor, dEmptyNear, emptyFar, dEmptyFar)
			}
		}
	}
}

func TestElasticSliderWaveFollowsAndFadesInPlace(t *testing.T) {
	for _, slim := range []bool{false, true} {
		t.Run(fmt.Sprintf("slim=%t", slim), func(t *testing.T) {
			value := ui.NewSignal(15.0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"),
						Slim:  slim,
					}).Style(s.Width(336))
				})
			}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			y := r.Y + r.H/2
			hoverX := r.X + r.W*0.88
			midX := r.X + r.W*0.50

			colHeight := func(x float32) int {
				img := h.Image()
				bg := img.RGBAAt(4, 4)
				cx := int(math.Round(float64(x)))
				best := 0
				for dx := -6; dx <= 6; dx++ {
					top, bot := int(r.Y+r.H), int(r.Y)
					for py := int(r.Y); py < int(r.Y+r.H); py++ {
						if img.RGBAAt(cx+dx, py) != bg {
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
			midRestH := colHeight(midX)

			// Hover at 88% until crest settles, then sweep directly to 50%.
			moveXY(h, hoverX, y)
			h.Advance(300 * time.Millisecond)
			hoverPeakH := colHeight(hoverX)
			if hoverPeakH <= midRestH+10 {
				t.Fatalf("hover crest did not rise at 88%%: hover=%d midRest=%d", hoverPeakH, midRestH)
			}
			// Horizontal tracking follows the pointer directly without lag.
			moveXY(h, midX, y)
			if from, to := colHeight(hoverX), colHeight(midX); to <= midRestH+10 || from >= to {
				t.Fatalf("crest lagged behind pointer move: from=%d to=%d midRest=%d", from, to, midRestH)
			}
			// Returning to 88% and leaving vertically fades in place without sweeping across 50%.
			moveXY(h, hoverX, y)
			h.Advance(300 * time.Millisecond)
			moveXY(h, hoverX, r.Y+r.H+40)
			for _, dt := range []time.Duration{40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond} {
				h.Advance(dt)
				if midH := colHeight(midX); midH > midRestH+1 {
					t.Fatalf("leaving from 88%% swept hover crest across midpoint 50%%: midH=%d want<=%d", midH, midRestH+1)
				}
			}
			h.Advance(1 * time.Second)
			if h.MotionPending() {
				t.Fatal("hover fade-out did not settle")
			}
		})
	}
}

func TestElasticSliderCallerHoverMoveAndObserveInputPreserveInternals(t *testing.T) {
	t.Run("hover_and_observe_input", func(t *testing.T) {
		val := ui.NewSignal(50.0)
		callerHover := false
		callerObs := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(20)).Children(func() {
				slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label: prop.Str("Gain"),
				}).
					OnHover(func(in bool) { callerHover = in }).
					ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown {
							callerObs++
						}
					})
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Advance(300 * time.Millisecond)

		r := h.MustAccessByRole(ui.RoleSlider, "Gain").Bounds
		y := r.Y + r.H/2
		bg := h.Image().RGBAAt(2, 2)
		colHeight := func(x float32) int {
			img := h.Image()
			cx := int(math.Round(float64(x)))
			best := 0
			for dx := -6; dx <= 6; dx++ {
				top, bot := int(r.Y+r.H), int(r.Y)
				for py := int(r.Y); py < int(r.Y+r.H); py++ {
					if img.RGBAAt(cx+dx, py) != bg {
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

		hoverX := r.X + r.W*0.88
		restH := colHeight(hoverX)
		moveXY(h, hoverX, y)
		h.Advance(300 * time.Millisecond)
		hoverH := colHeight(hoverX)

		if !callerHover {
			t.Fatal("caller OnHover was not notified")
		}
		if hoverH <= restH+8 {
			t.Fatalf("caller OnHover clobbered ElasticSlider hover crest: rest=%d hover=%d", restH, hoverH)
		}

		// Verify ObserveInput works for caller while preserving painted focus ring while held.
		tok := theme.Resolve(theme.AppearanceLight, false)
		focusColor := uiColorRGBA(tok.Focus.Ring)
		ringBox := image.Rect(int(r.X)-10, int(r.Y)-10, int(r.X+r.W)+10, int(r.Y+r.H)+10).Intersect(h.Image().Bounds())
		unfocusedRing := countMatchingPixels(h.Image(), ringBox, focusColor, 18)

		h.Key(0, ui.KeyTab)
		h.Frame()
		tabRing := countMatchingPixels(h.Image(), ringBox, focusColor, 18)
		if tabRing <= unfocusedRing+20 {
			t.Fatalf("keyboard Tab did not paint ElasticSlider focus ring: unfocused=%d tab=%d", unfocusedRing, tabRing)
		}

		pressXY(h, r.X+r.W*0.5, y)
		h.Frame()
		heldRing := countMatchingPixels(h.Image(), ringBox, focusColor, 18)
		if heldRing <= unfocusedRing+20 {
			t.Fatalf("caller ObserveInput broke ElasticSlider focus ring during press: unfocused=%d tab=%d held=%d", unfocusedRing, tabRing, heldRing)
		}
		releaseXY(h, r.X+r.W*0.5, y)
		if callerObs == 0 {
			t.Fatal("caller ObserveInput did not receive pointer down")
		}
	})

	t.Run("caller_pointer_move", func(t *testing.T) {
		val := ui.NewSignal(50.0)
		callerMoves := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(20)).Children(func() {
				slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label: prop.Str("Pan"),
				}).
					OnPointerMove(func(_, _ float32) { callerMoves++ })
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Frame()

		r := h.MustAccessByRole(ui.RoleSlider, "Pan").Bounds
		y := r.Y + r.H/2
		moveXY(h, r.X+r.W*0.3, y)
		moveXY(h, r.X+r.W*0.7, y)
		if callerMoves == 0 {
			t.Fatal("caller OnPointerMove did not receive pointer moves over ElasticSlider")
		}
	})
}

func TestElasticEndpointKeyKeepsPointerRelease(t *testing.T) {
	for _, tc := range []struct {
		key, inward ui.Key
		end, next   float64
	}{
		{ui.KeyLeft, ui.KeyRight, 0, 5}, {ui.KeyHome, ui.KeyRight, 0, 5},
		{ui.KeyRight, ui.KeyLeft, 100, 95}, {ui.KeyEnd, ui.KeyLeft, 100, 95},
	} {
		v := ui.NewSignal(50.)
		commits := 0
		h := testkit.New(t, func() {
			slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5, OnCommit: func() { commits++ }})
		}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
		r := h.MustAccessByRole(ui.RoleSlider, "Level").Bounds
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		h.Press(p, 0)
		p.X = r.X + r.W*float32(tc.end)/100
		h.MoveTo(p)
		h.Frame()
		h.Key(0, tc.key)
		h.Release(p)
		h.Frame()
		if commits != 1 || v.Peek() != tc.end {
			t.Errorf("key %v release: commits=%d value=%g", tc.key, commits, v.Peek())
		}
		h.Key(0, tc.inward)
		h.Frame()
		if commits != 2 || v.Peek() != tc.next {
			t.Errorf("key %v next: commits=%d value=%g", tc.key, commits, v.Peek())
		}
	}
}
