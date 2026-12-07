package helptip_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHelpTipOLEDIconContrastBrighterThanMuted(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			c.Key("oled-help")
			helptip.HelpTip(c, helptip.Options{
				Variant:      helptip.VariantHelp,
				Label:        "Quota help",
				Title:        "Quota",
				Markdown:     "Details",
				ReduceMotion: true,
			})
		})
	}, 120, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Quota help")
	if !ok {
		t.Fatal("missing HelpTip trigger")
	}
	img := tt.Image()
	var peak uint8
	for y := int(btn.Bounds.Y); y < int(btn.Bounds.Y+btn.Bounds.H); y++ {
		for x := int(btn.Bounds.X); x < int(btn.Bounds.X+btn.Bounds.W); x++ {
			px := img.RGBAAt(x, y)
			if px.R > peak {
				peak = px.R
			}
		}
	}
	if peak <= tok.Text.Muted.R {
		t.Fatalf("OLED HelpTip resting icon peak luminance %d did not brighten past Text.Muted (%d)", peak, tok.Text.Muted.R)
	}
}
