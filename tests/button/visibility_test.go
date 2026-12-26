package button_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSplitIconTriggerHasInk(t *testing.T) {
	h := testkit.New(t, func() {
		button.SplitButton(ui.NewSignal(false), "Main", button.SplitOptions{MenuLabel: prop.Str("Options"), Button: button.Options{Icon: icons.Play, Style: button.Style{IconOnly: true}}})
	})
	p := h.MustFind("Options").Center()
	img := h.Image()
	x, y := int(p.X), int(p.Y)
	for i := -6; i <= 6; i++ {
		for j := -6; j <= 6; j++ {
			if img.At(x+i, y+j) != img.At(x, y) {
				return
			}
		}
	}
	t.Fatal("empty menu trigger")
}

func TestButtonOffscreenMotion(t *testing.T) {
	for _, kind := range []string{"expand", "rotate"} {
		t.Run(kind, func(t *testing.T) {
			on := ui.NewSignal(false)
			angle := ui.NewSignal(float32(0))
			h := testkit.New(t, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(500)).Children(func() {
					if kind == "expand" {
						button.ExpandingIconButton("Action", icons.Play(), button.Style{Selected: on.Get})
					} else {
						button.Button("Action", button.Options{Icon: icons.Play, IconAngle: angle.Get})
					}
				})
			}, testkit.WithSize(240, 80))
			h.Advance(time.Second)
			on.Set(true)
			angle.Set(90)
			h.Frame()
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Error("animation running outside viewport")
			}
		})
	}
}

func TestButtonNilProgressStops(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			o := button.Options{Progress: true, Style: button.Style{Busy: prop.True}}
			button.ToggleButton(nil, "Test", o)
			button.ModeButton(nil, [2]button.ButtonMode{{Icon: icons.Play, Label: prop.Str("Play")}, {}}, o.Style)
			button.MenuButton(nil, "Menu", o)
			button.SplitButton(nil, "Split", button.SplitOptions{Button: o, MenuLabel: prop.Str("More")})
		})
	})
	h.Advance(time.Second)
	before := h.Stats().Painted
	h.Advance(time.Second)
	if extra := h.Stats().Painted - before; extra != 0 {
		t.Errorf("extra paints %d", extra)
	}
}

func TestButtonNonfiniteAngle(t *testing.T) {
	angle := ui.NewSignal(float32(math.NaN()))
	h := testkit.New(t, func() { button.Button("Action", button.Options{Icon: icons.Play, IconAngle: angle.Get}) })
	for _, v := range []float32{90, float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN())} {
		angle.Set(v)
		h.Advance(time.Second)
	}
	h.AssertClean()
}
