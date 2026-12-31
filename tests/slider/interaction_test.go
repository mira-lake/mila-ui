package slider_test

import (
	"image"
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

func TestDecimalUpperStop(t *testing.T) {
	v := ui.NewSignal(.1)
	changes := 0
	h := testkit.New(t, func() {
		slider.Input(v, 0, .3, slider.SliderInputOptions{Options: slider.Options{Label: prop.Str("Level"), Step: .1, OnChange: func() { changes++ }}, InputLabel: prop.Str("Number")})
	}, testkit.WithSize(320, 140))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("0.3")
	h.Key(0, ui.KeyEnter)
	if v.Peek() != .3 || changes != 1 {
		t.Errorf("enter %g changes %d", v.Peek(), changes)
	}
	h.MustFocus("Level")
	h.Key(0, ui.KeyEnd)
	if v.Peek() != .3 || changes != 1 {
		t.Errorf("end %g changes %d", v.Peek(), changes)
	}
}

func TestElasticKeyAcceptance(t *testing.T) {
	v := ui.NewSignal(80.)
	commits := 0
	replacement := 80.
	h := testkit.New(t, func() {
		slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5, OnChange: func() { v.Set(replacement) }, OnCommit: func() { commits++ }})
	})
	h.MustFocus("Level")
	h.Key(0, ui.KeyRight)
	replacement = 20
	h.Key(0, ui.KeyRight)
	if commits != 0 || v.Peek() != 20 {
		t.Errorf("host override %g commits %d", v.Peek(), commits)
	}
	replacement = 25
	h.Key(0, ui.KeyRight)
	if commits != 1 {
		t.Errorf("accepted key commits %d", commits)
	}
}

func TestCollapsedTrack(t *testing.T) {
	for _, width := range []int{16, 20, 21} {
		v := ui.NewSignal(50.)
		h := testkit.New(t, func() {
			slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Level")})
		}, testkit.WithSize(float32(width), 80))
		a := sliderAccess(t, h, ui.RoleSlider, "Level")
		x, y := sliderPoint(a, .5)
		clickXY(h, x, y)
		if v.Peek() != 50 {
			t.Errorf("width %d wrote %g", width, v.Peek())
		}
		h.Key(0, ui.KeyRight)
		if v.Peek() != 51 {
			t.Errorf("width %d key %g", width, v.Peek())
		}
	}
}

func TestOverlapDirectionSwitch(t *testing.T) {
	low, high := ui.NewSignal(20.), ui.NewSignal(20.)
	h := testkit.New(t, func() { slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Budget"), Step: 10}) }, testkit.WithSize(220, 100))
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleGroup, "Budget"), .2)
	pressXY(h, x, y)
	h.SetDirection(ui.RightToLeft)
	releaseXY(h, x, y)
	if low.Peek() != 20 || high.Peek() != 20 {
		t.Errorf("direction change %g..%g", low.Peek(), high.Peek())
	}
}

func TestDistantMirroredDrag(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, scale := range []float32{1, -1, -.5} {
			v := ui.NewSignal(50.)
			h := testkit.New(t, func() {
				slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level")}).Style(s.Width(280), s.Pose(s.Transform{ScaleX: scale, ScaleY: 1}))
			}, testkit.WithSize(400, 120))
			h.SetDirection(dir)
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			y := r.Y + r.H/2
			pressXY(h, r.X+r.W/2, y)
			for _, x := range []float32{2e9, -2e9, math.MaxFloat32, -math.MaxFloat32} {
				moveXY(h, x, y)
				want := 0.
				if (x*scale > 0) != (dir == ui.RightToLeft) {
					want = 100
				}
				if v.Peek() != want {
					t.Errorf("scale %g direction %v x %g got %g want %g", scale, dir, x, v.Peek(), want)
				}
			}
			h.CancelPress()
		}
	}
}

func TestBubbleAnchorAndFormatting(t *testing.T) {
	for _, pair := range []bool{false, true} {
		v, hi := ui.NewSignal(50.), ui.NewSignal(90.)
		top := ui.NewSignal(float32(80))
		unit := ui.NewSignal("level")
		calls := 0
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Position(s.Absolute), s.Left(24), s.Top(top), s.Width(272), s.Padding(6)).Children(func() {
				o := slider.Options{Label: prop.Str("Level"), FormatBubble: func(float64) string { calls++; return unit.Get() }}
				if pair {
					slider.RangeSlider(v, hi, 0, 100, o)
				} else {
					slider.Slider(v, 0, 100, o)
				}
			})
		}, testkit.WithSize(320, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		calls = 0
		for i := 1; i <= 50; i++ {
			v.Set(float64(i))
			h.Frame()
		}
		if calls != 0 {
			t.Errorf("pair %t closed calls %d", pair, calls)
		}
		h.Key(0, ui.KeyTab)
		h.Frame()
		unit.Set("units")
		h.Frame()
		if !h.HasText("units") {
			t.Errorf("formatter not reactive %v", h.Texts())
		}
		hits := func(y int) int {
			return countMatchingPixels(h.Image(), image.Rect(116, y-36, 204, y), uiColorRGBA(tok.Text.Primary), 12)
		}
		if hits(80) < 60 {
			t.Fatal("missing initial bubble")
		}
		top.Set(160)
		h.Frame()
		h.Frame()
		if hits(80) > 20 || hits(160) < 60 {
			t.Errorf("pair %t old %d new %d", pair, hits(80), hits(160))
		}
		h.Advance(time.Second)
		if h.MotionPending() {
			t.Error("idle bubble pending")
		}
	}
}

func TestBubbleScopedFont(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	opts.Typography.UIFont = "monospace"
	app := theme.NewAppearance(opts)
	tok := app.Tokens()
	v := ui.NewSignal(50.)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(80, 24), s.Width(s.Fill)).Children(func() {
			theme.WithAppearance(app, func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Level"), FormatBubble: func(float64) string { return "iiiiiiiiiiiiiiii" }})
			}).Style(s.Width(s.Fill))
		})
	}, testkit.WithSize(440, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Frame()
	for _, scale := range []float32{1, 1.5} {
		h.SetPreferences(ui.Preferences{TextScale: scale, ReduceMotion: true})
		h.Frame()
		img := h.Image()
		left, right := 440, 0
		for y := 35; y < 80; y++ {
			for x := 0; x < 440; x++ {
				if colorClose(img.RGBAAt(x, y), uiColorRGBA(tok.Text.Primary), 12) {
					left = min(left, x)
					right = max(right, x)
				}
			}
		}
		if right-left < 70 {
			t.Fatalf("missing bubble %d..%d", left, right)
		}
		// Narrow glyphs in the scoped monospace face span the measured capsule.
		if n := countMatchingPixels(img, image.Rect(left+8, 49, left+26, 65), uiColorRGBA(tok.Surface.Canvas), 100); n == 0 {
			t.Errorf("missing leading glyphs at scale %g (%d..%d)", scale, left, right)
		}
	}
}

func TestContinuousThumbClick(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		v := ui.NewSignal(29.)
		changes := 0
		h := testkit.New(t, func() {
			slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Value"), OnChange: func() { changes++ }})
		}, testkit.WithSize(220, 100))
		h.SetDirection(dir)
		a := sliderAccess(t, h, ui.RoleSlider, "Value")
		x, y := sliderPoint(a, .29)
		if dir == ui.RightToLeft {
			x = a.Bounds.W - x
		}
		clickXY(h, x, y)
		if changes != 0 || v.Peek() != 29 {
			t.Errorf("center click %v got %.17g, %d changes", dir, v.Peek(), changes)
		}
	}
}

func TestCollapsedRange(t *testing.T) {
	v, hi := ui.NewSignal(20.), ui.NewSignal(80.)
	h := testkit.New(t, func() { slider.RangeSlider(v, hi, 0, 100, slider.Options{Label: prop.Str("Budget")}) }, testkit.WithSize(16, 80))
	r := sliderAccess(t, h, ui.RoleGroup, "Budget").Bounds
	clickXY(h, r.X+r.W/2, r.Y+10)
	if v.Peek() != 20 || hi.Peek() != 80 {
		t.Errorf("collapsed range %g..%g", v.Peek(), hi.Peek())
	}
}

func TestRangeRemountDropsOldPointerFocus(t *testing.T) {
	low, high := ui.NewSignal(20.), ui.NewSignal(80.)
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Budget")})
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	pt := sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Bounds.Center()
	h.ClickAt(pt)
	mounted.Set(false)
	h.Frame()
	h.Frame()
	mounted.Set(true)
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.HasText("20") {
		t.Fatalf("keyboard remount lost bubble: %v", h.Texts())
	}
}

func BenchmarkBubbleUpdates(b *testing.B) {
	for _, state := range []string{"closed", "open"} {
		b.Run(state, func(b *testing.B) {
			v := ui.NewSignal(50.)
			tt := ui.NewTester(func() { slider.Slider(v, 0, 100, slider.Options{}) }, 220, 100)
			defer tt.Close()
			if state == "open" {
				tt.Key(0, ui.KeyTab)
			}
			for b.Loop() {
				v.Set(99 - v.Peek())
				tt.Frame()
			}
		})
	}
}

func TestGrabThumbOffCenter(t *testing.T) {
	v := ui.NewSignal(50.)
	h := testkit.New(t, func() { slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Level"), Step: 1}) }, testkit.WithSize(320, 100))
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleSlider, "Level"), .5)
	pressXY(h, x+6, y)
	if v.Peek() != 50 {
		t.Errorf("press moved thumb to %v", v.Peek())
	}
	releaseXY(h, x+36, y)
	if v.Peek() != 60 {
		t.Errorf("30px drag ended at %v", v.Peek())
	}
}

func TestArrowFromBetweenStops(t *testing.T) {
	v := ui.NewSignal(23.)
	h := testkit.New(t, func() {
		slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5})
	})
	h.MustFocus("Level")
	h.Key(0, ui.KeyRight)
	if v.Peek() != 25 {
		t.Errorf("right from 23 reached %v", v.Peek())
	}
	v.Set(22)
	h.Frame()
	h.Key(0, ui.KeyLeft)
	if v.Peek() != 20 {
		t.Errorf("left from 22 reached %v", v.Peek())
	}
}

func TestGrabRangeThumbOffCenter(t *testing.T) {
	low, high := ui.NewSignal(50.), ui.NewSignal(90.)
	h := testkit.New(t, func() { slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Level"), Step: 1}) }, testkit.WithSize(320, 100))
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleGroup, "Level"), .5)
	clickXY(h, x+6, y)
	if low.Peek() != 50 || high.Peek() != 90 {
		t.Errorf("press moved range to %v..%v", low.Peek(), high.Peek())
	}
}

func TestDecimalArrowStops(t *testing.T) {
	for _, kind := range []string{"single", "range", "elastic"} {
		t.Run(kind, func(t *testing.T) {
			v := ui.NewSignal(.3)
			label := "Level"
			h := testkit.New(t, func() {
				o := slider.Options{Label: prop.Str("Level"), Step: .1}
				switch kind {
				case "single":
					slider.Slider(v, 0, 1, o)
				case "range":
					slider.RangeSlider(v, ui.NewSignal(1.), 0, 1, o)
					label = "Level minimum"
				case "elastic":
					slider.ElasticSlider(v, 0, 1, slider.ElasticSliderOptions{Label: o.Label, Step: .1})
				}
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus(label)
			for _, tc := range []struct{ start, left, right float64 }{
				{0, 0, .1}, {.3, .2, .4}, {math.Nextafter(.3, 1), .2, .4},
				{math.Nextafter(.3, 0), .2, .4}, {.34, .3, .4}, {.36, .3, .4}, {1, .9, 1},
			} {
				for _, dir := range []struct {
					key  ui.Key
					want float64
				}{{ui.KeyLeft, tc.left}, {ui.KeyRight, tc.right}} {
					v.Set(tc.start)
					h.Frame()
					h.Key(0, dir.key)
					if got := v.Peek(); got != dir.want {
						t.Errorf("from %g key %v got %g, want %g", tc.start, dir.key, got, dir.want)
					}
				}
			}
		})
	}
}
