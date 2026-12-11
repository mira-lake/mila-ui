package tabs_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPluckedCustomAccentHoverStrokeContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface.Canvas),
					s.Padding(16),
				).Children(func() {
					tabs.Tabs(selected, []tabs.Item{
						{ID: "a", Label: "Overview"},
						{ID: "b", Label: "History"},
					}, tabs.Options{
						Variant: tabs.Plucked,
						Accent:  s.Hex("#B88CFF"),
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithAppearanceOptions(opts))
			h.SetScale(3)
			tab, ok := h.AccessByRole(ui.RoleTab, "History")
			if !ok {
				t.Fatal("missing inactive tab")
			}
			r := tab.Bounds
			before := h.Image()
			h.MoveTo(pt(r.X+r.W*.35, r.Y+r.H*.4))
			h.Advance(360 * time.Millisecond)
			img := h.Image()
			peak := 1.0
			changed := 0
			for y := int(3 * (r.Y + r.H - 3)); y < int(3*(r.Y+r.H+3)); y++ {
				for x := int(3 * (r.X + 12)); x < int(3*(r.X+r.W-12)); x++ {
					p := img.RGBAAt(x, y)
					if p == before.RGBAAt(x, y) {
						continue
					}
					changed++
					peak = max(peak, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), tok.Surface.Canvas))
				}
			}
			if changed == 0 {
				t.Fatalf("hover stroke painted no changed pixels over baseline")
			}
			if peak < theme.ContrastNonText {
				t.Errorf("hover stroke contrast %.4f", peak)
			}
		})
	}
}

func contrastAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}
