package expandabletext_test

import (
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOpaqueFadeMatchesAlphaMaskThroughReversal(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		var images [2][]*image.RGBA
		for mode := range images {
			tok := theme.ResolveOptions(options, false)
			bg := tok.Surface.Base
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(bg)).Children(func() {
					o := expandabletext.Options{Lines: 3}
					if mode == 1 {
						o.FadeBackground = func() s.Color { return bg }
					}
					expandabletext.Text(open, strings.Repeat("Keep every word and the original line breaks.\n", 12), o)
				})
			}, testkit.WithSize(380, 400), testkit.WithAppearanceOptions(options))
			h.Advance(time.Second)
			images[mode] = append(images[mode], h.Image())
			open.Set(true)
			h.Frame()
			h.Advance(80 * time.Millisecond)
			images[mode] = append(images[mode], h.Image())
			open.Set(false)
			h.Frame()
			h.Advance(60 * time.Millisecond)
			images[mode] = append(images[mode], h.Image())
			h.Advance(time.Second)
			images[mode] = append(images[mode], h.Image())
			if h.FrameRequested() || h.Animating() {
				t.Fatal("fade kept requesting frames after reversal settled")
			}
		}
		for phase, masked := range images[0] {
			painted := images[1][phase]
			largest := 0
			for i, value := range masked.Pix {
				delta := int(value) - int(painted.Pix[i])
				if delta < 0 {
					delta = -delta
				}
				largest = max(largest, delta)
			}
			// The two compositing paths quantize coverage separately; allow
			// less than 2.4% channel error while retaining every pixel position.
			if largest > 6 {
				t.Errorf("mode=%v highContrast=%t phase=%d maxDifference=%d", options.Mode, options.HighContrast, phase, largest)
			}
		}
	}
}

func TestFoldedFadeRemeasuresAfterResize(t *testing.T) {
	for _, tc := range []struct {
		name       string
		background s.Color
	}{
		{"transparent", s.Color{}},
		{"translucent", s.RGBA(255, 255, 255, .5)},
		{"opaque", s.RGB(255, 255, 255)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			value := strings.Repeat("The complete sentence stays available. ", 4)
			h := testkit.New(t, func() {
				expandabletext.Text(open, value, expandabletext.Options{
					Lines: 2, FadeBackground: func() s.Color { return tc.background },
				}).Style(s.MaxWidth(s.Percent(100)))
			}, testkit.WithSize(180, 500), testkit.WithReduceMotion(true))
			h.Frame()
			if _, ok := h.Find("展开更多"); !ok {
				t.Fatal("narrow text should overflow")
			}
			h.Resize(900, 500)
			h.Frame()
			if _, ok := h.Find("展开更多"); ok {
				t.Fatal("widened text kept the folded disclosure")
			}
			h.Resize(180, 500)
			h.Frame()
			if _, ok := h.Find("展开更多"); !ok {
				t.Fatal("narrowed text did not restore the disclosure")
			}
			if open.Peek() || h.FrameRequested() || h.Animating() {
				t.Fatal("resize changed host intent or kept requesting frames")
			}
		})
	}
}
