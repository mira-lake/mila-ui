package floatinput_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatingUnderlinedFocusUsesActionInkAndFocusEdge(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					const label = "Endpoint"
					value := ui.NewSignal("")
					h := testkit.New(t, func() {
						toks := theme.TokensOf()
						ui.Column().Style(
							s.Size(s.Fill),
							s.Padding(20),
							s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
						).Children(func() {
							floatinput.Input(value, floatinput.Options{
								Label: prop.Str(label), Icon: icons.Folder, Style: floatinput.Inside,
								Appearance: input.Underlined,
							})
						})
					}, testkit.WithSize(290, 110), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))

					tok := h.Tokens().Peek()
					if ratio := theme.ContrastRatio(tok.Action.InlineText, tok.Surface.Canvas); ratio < theme.ContrastNormalText {
						t.Errorf("focused label contrast %.2f", ratio)
					}

					h.Key(0, ui.KeyTab)
					field, ok := h.AccessByRole(ui.RoleTextField, label)
					if !ok || !field.Focused {
						t.Fatal("native input did not take focus")
					}
					settleRasterScale(t, h)
					r := field.Bounds
					img := h.Image()
					if !areaHasTint(img, ui.Rect{X: r.X, Y: r.Y + 2, W: 100, H: 19}, tok.Action.InlineText, tok.Surface.Canvas) {
						t.Error("floating label is missing the action ink")
					}
					if !areaHasTint(img, ui.Rect{X: r.X - 30, Y: r.Y + 10, W: 27, H: 25}, tok.Action.InlineText, tok.Surface.Canvas) {
						t.Error("leading icon is missing the action ink")
					}
					if !inputContainsColor(img, ui.Rect{X: r.X + 40, Y: r.Y + r.H - 1, W: 50, H: 3}, tok.Focus.Ring) {
						t.Error("underline is missing the focus edge")
					}
				})
			}
		}
	}
}
