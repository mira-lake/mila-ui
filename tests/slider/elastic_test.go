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
			if got := elasticInk(h, dark); math.Abs(float64(got.Max.X-base.Max.X)) > 1 || math.Abs(float64(got.Dy()-base.Dy())) > 1 || framePending(h) {
				t.Fatalf("did not settle: middle %+v end %+v pending %t", middle, got, framePending(h))
			}
			pressXY(h, 302, 48)
			moveXY(h, 370, 48)
			reduced.Set(true)
			h.Frame()
			if got := elasticInk(h, dark); got != base || framePending(h) {
				t.Fatalf("instance reduced motion did not snap to rest: got %+v base %+v pending=%t", got, base, framePending(h))
			}
			releaseXY(h, 370, 48)
			reduced.Set(false)
			h.SetPreferences(ui.Preferences{ReduceMotion: true})
			pressXY(h, 302, 48)
			moveXY(h, 370, 48)
			if got := elasticInk(h, dark); got != base || framePending(h) {
				t.Fatalf("system reduced motion did not stay at rest: got %+v base %+v pending=%t", got, base, framePending(h))
			}
			releaseXY(h, 370, 48)
			h.SetPreferences(ui.Preferences{})
			pressXY(h, 250, 48)
			h.Advance(80 * time.Millisecond)
			hidden.Set(true)
			h.Frame()
			h.Advance(2 * time.Second)
			if framePending(h) {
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
				if value.Peek() != 0 || framePending(h) {
					t.Fatalf("cancel did not preserve endpoint and settle: value=%g pending=%t", value.Peek(), framePending(h))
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
			if !sameTrack() || framePending(h) {
				t.Fatalf("foreign capture deformed bars, pending %t", framePending(h))
			}
			releaseXY(h, x, y)
			h.Advance(time.Second)
			if sameTrack() || framePending(h) {
				t.Fatalf("ordinary hover did not settle at a crest, pending %t", framePending(h))
			}
			if value.Peek() != 100 || changes != 0 || h.Focused("Level") {
				t.Fatalf("foreign capture or hover edited/focused the slider: value=%g changes=%d", value.Peek(), changes)
			}
			for _, btn := range []int{1, 2} {
				h.PressButton(ui.Point{X: x, Y: y}, btn, 1)
				moveXY(h, a.X-16, y)
				h.Advance(time.Second)
				if !sameTrack() || framePending(h) || value.Peek() != 100 || changes != 0 {
					t.Fatalf("button %d pulled or edited the slider: value=%g changes=%d pending=%t", btn, value.Peek(), changes, framePending(h))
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
			if framePending(h) {
				t.Fatal("hover fade-out did not settle")
			}
		})
	}
}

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
			if got := markerHeight(); got != restMarkerH || framePending(h) {
				t.Fatalf("value marker did not return to rest: got=%d rest=%d pending=%t", got, restMarkerH, framePending(h))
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
			r := sliderAccess(t, h, ui.RoleSlider, "Custom").Bounds
			img := h.Image()
			bg := img.RGBAAt(4, 4)
			if got := elasticCountGridTicks(img, r, bg); got != tc.want {
				t.Fatalf("segments=%d slim=%t: got %d grid ticks, want %d", tc.segments, tc.slim, got, tc.want)
			}
			if framePending(h) {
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
		if value.Peek() != 42 || changes != 0 || framePending(h) {
			t.Fatalf("segment remount to %d disrupted control: value=%g changes=%d pending=%t",
				next, value.Peek(), changes, framePending(h))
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
			if !framePending(h) {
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
			if restFilledH >= recentTrailH || restFilledH <= restEmptyH || framePending(h) {
				t.Fatalf("did not settle cleanly: restFilled=%d restEmpty=%d recent=%d pending=%t",
					restFilledH, restEmptyH, recentTrailH, framePending(h))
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
			if got := elasticPeakHeightNear(h.Image(), r, bg, posX(40), 5); math.Abs(float64(got-restEmptyH)) > 1 || framePending(h) {
				t.Fatalf("reverse drag did not settle to empty rest: got=%d restEmpty=%d pending=%t",
					got, restEmptyH, framePending(h))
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
			if framePending(h) {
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
			if framePending(h) {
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
			if got := elasticPeakHeightNear(h.Image(), r, bg, probeX, 3); got >= activeProbeH || framePending(h) {
				t.Fatalf("keyboard wake did not settle: settled=%d active=%d pending=%t", got, activeProbeH, framePending(h))
			}

			// External host updates synchronize immediately without spurious wake frames.
			value.Set(80)
			h.Frame()
			if framePending(h) {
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
			if !framePending(h) {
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
			if framePending(h) {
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
			if landH <= settledLandH || framePending(h) {
				t.Fatalf("distant click landing did not ripple and settle: initial=%d settled=%d pending=%t",
					landH, settledLandH, framePending(h))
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
	if framePending(h) {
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
	r := sliderAccess(t, h, ui.RoleSlider, "NaN").Bounds
	img := h.Image()
	bg := img.RGBAAt(4, 4)
	// View sampling clamps NaN to a finite resting position without mutating host state.
	if !math.IsNaN(value.Peek()) || framePending(h) {
		t.Fatalf("NaN host value mutated or left frames pending: value=%g pending=%t", value.Peek(), framePending(h))
	}
	if height := elasticPeakHeightNear(img, r, bg, r.X+2, 6); height < 38 {
		t.Fatalf("NaN value did not render finite start indicator: h=%d", height)
	}
	value.Set(60)
	h.Frame()
	if height := elasticPeakHeightNear(h.Image(), r, bg, r.X+r.W*0.60, 4); height < 38 || framePending(h) {
		t.Fatalf("failed to recover after finite value returned: h=%d pending=%t", height, framePending(h))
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
	if !framePending(h) {
		t.Fatal("resize crossing density threshold dropped the active wake")
	}
	h.Advance(2 * time.Second)
	if framePending(h) {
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
