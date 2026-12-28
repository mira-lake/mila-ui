package slider_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestElasticAsyncColor(t *testing.T) {
	var src *ui.AsyncSource[s.Color]
	h := testkit.New(t, func() {
		fill, source := ui.NewAsyncSource[s.Color]()
		src = source
		slider.ElasticSlider(ui.NewSignal(50.), 0, 100, slider.ElasticSliderOptions{
			Label: prop.Str("Level"), Color: fill.Get,
		})
	}, testkit.WithSize(320, 100))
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
	if h.MotionPending() {
		t.Fatal("color changes started motion")
	}
}

func TestElasticAsyncColorPendingRollback(t *testing.T) {
	for _, mode := range []string{"window", "hidden", "offscreen"} {
		t.Run(mode, func(t *testing.T) {
			value, hidden := ui.NewSignal(50.), ui.NewSignal(false)
			top := ui.NewSignal(float32(40))
			cancels := 0
			h := testkit.New(t, func() {
				fill, _ := ui.NewAsyncSource[s.Color]()
				ui.Button("Outside")
				ui.Column().Hidden(hidden).Style(s.Position(s.Absolute), s.Top(top), s.Width(320)).Children(func() {
					slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"), Color: fill.Get,
						OnCommit: func() { t.Error("interrupted drag committed") },
						OnCancel: func() { cancels++ },
					}).KeepFocus()
				})
			}, testkit.WithSize(360, 140))
			h.MustFocus("Outside")
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			x, y := r.X+r.W/4, r.Y+r.H/2
			pressXY(h, x, y)
			if value.Peek() != 25 || sliderAccess(t, h, ui.RoleSlider, "Level").Focused {
				t.Fatal("expected an active drag without slider focus")
			}
			switch mode {
			case "window":
				h.SetWindowHidden(true)
			case "hidden":
				hidden.Set(true)
			case "offscreen":
				top.Set(400)
			}
			h.SettleFrames(3)
			if value.Peek() != 50 || cancels != 1 {
				t.Errorf("pending color blocked rollback: value=%g cancels=%d", value.Peek(), cancels)
			}
			h.SetWindowHidden(false)
			hidden.Set(false)
			top.Set(40)
			h.SettleFrames(2)
			releaseXY(h, x, y)
			if value.Peek() != 50 || cancels != 1 {
				t.Errorf("after release: value=%g cancels=%d", value.Peek(), cancels)
			}
		})
	}
}

func TestElasticAsyncColorPendingMotion(t *testing.T) {
	for _, mode := range []string{"reduced", "inactive", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			reduced := ui.NewSignal(false)
			h := testkit.New(t, func() {
				fill, _ := ui.NewAsyncSource[s.Color]()
				theme.WithReducedMotion(reduced, func() {
					slider.ElasticSlider(ui.NewSignal(50.), 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Level"), Color: fill.Get,
					})
				})
			}, testkit.WithSize(320, 100))
			r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
			moveXY(h, r.X+r.W/2, r.Y+r.H/2)
			h.Advance(32 * time.Millisecond)
			if !h.MotionPending() {
				t.Fatal("expected hover motion")
			}
			switch mode {
			case "reduced":
				reduced.Set(true)
			case "inactive":
				h.SetWindowActive(false)
			case "window-hidden":
				h.SetWindowHidden(true)
			}
			h.SettleFrames(2)
			if h.MotionPending() {
				t.Fatal("pending color blocked motion cancellation")
			}
		})
	}
}

func TestElasticAsyncColorPendingTheme(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	tokens := ui.NewSignal(tok)
	var src *ui.AsyncSource[s.Color]
	h := testkit.New(t, func() {
		fill, source := ui.NewAsyncSource[s.Color]()
		src = source
		theme.WithTokens(tokens, func() {
			slider.ElasticSlider(ui.NewSignal(50.), 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("Level"), Color: fill.Get,
			})
		})
	}, testkit.WithSize(320, 100))
	h.SettleFrames(4)
	r := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	updated := *tok
	updated.Text.Primary = s.RGB(240, 96, 32)
	tokens.Set(&updated)
	h.SettleFrames(2)
	if got := h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != uiColorRGBA(updated.Text.Primary) {
		t.Errorf("pending color blocked theme update: marker=%v", got)
	}
	h.AssertBudget("first color equals fallback", testkit.Budget{Painted: testkit.Zero}, func() {
		src.Resolve(s.Color{})
		h.Frame()
	})
}

func TestElasticAsyncColorSwitch(t *testing.T) {
	useNew := ui.NewSignal(false)
	fill := s.RGB(240, 96, 32)
	var src *ui.AsyncSource[s.Color]
	var el ui.Element
	h := testkit.New(t, func() {
		next, source := ui.NewAsyncSource[s.Color]()
		src = source
		el = slider.ElasticSlider(ui.NewSignal(50.), 0, 100, slider.ElasticSliderOptions{
			Color: func() s.Color {
				if useNew.Get() {
					return next.Get()
				}
				return fill
			},
		})
	}, testkit.WithSize(320, 100))
	h.SettleFrames(4)
	useNew.Set(true)
	// An unrelated paint while the new source is pending must not replace
	// the last committed color, even if the next sample compares equal.
	el.Repaint()
	h.Frame()
	src.Resolve(fill)
	h.Frame()
	r := el.LayoutBounds()
	if got := h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != uiColorRGBA(fill) {
		t.Errorf("same color after source change: got %v, want %v", got, uiColorRGBA(fill))
	}
}

func BenchmarkElasticColorUpdate(b *testing.B) {
	one, two := s.RGB(240, 96, 32), s.RGB(120, 90, 24)
	fill := ui.NewSignal(one)
	tt := ui.NewTester(func() {
		slider.ElasticSlider(nil, 0, 100, slider.ElasticSliderOptions{Color: fill.Get})
	}, 320, 100)
	defer tt.Close()
	tt.Frame()
	for b.Loop() {
		one, two = two, one
		fill.Set(one)
		ui.Flush()
	}
}
