package appearance_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceSandboxInputPreviewFieldSurface(t *testing.T) {
	lightWhite := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			v := ui.NewSignal(theme.AppearanceOptions{Mode: mode})
			policy := ui.NewSignal(motion.Policy{})
			width := ui.NewSignal(appearance.ReadingWidthRegular)
			st := appearance.ThemePickerState{PreviewExpanded: ui.NewSignal(true)}
			tt := testkit.New(t, func() {
				appearance.ThemePicker(&st, v, appearance.ThemePickerOptions{
					Motion:       policy.Get,
					ReadingWidth: width.Get,
					OnChange:     v.Set,
				})
			}, testkit.WithMode(mode), testkit.WithSize(840, 1200), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SettleMotion(time.Second)

			hint := tt.MustFind("Type to preview")
			// The hint text node uses Grow(1), so its trailing interior is blank background.
			pxX := int(hint.X + hint.W - 4)
			pxY := int(hint.Y + hint.H/2)
			got := tt.Image().RGBAAt(pxX, pxY)

			tok := theme.ResolveOptions(v.Peek(), false)
			want := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 0xFF}
			if mode == theme.AppearanceLight {
				want = lightWhite
			} else if mode == theme.AppearanceBlack {
				want = color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 0xFF}
			}
			if got != want {
				t.Fatalf("%s sandbox input preview pixel = %v, want %v (hint=%+v)", mode, got, want, hint)
			}
		})
	}
}
