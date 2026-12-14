package helptip_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHelpTipOLEDIconContrastBrighterThanMuted(t *testing.T) {
	tt := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
			return s.Background(tok.Get().Surface.Canvas)
		})).Children(func() {
			helptip.HelpTip(helptip.Options{
				Variant:  helptip.VariantHelp,
				Label:    prop.Str("Quota help"),
				Title:    prop.Str("Quota"),
				Markdown: prop.Str("Details"),
			})
		})
	}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tt.Frame()
	tok := tt.Tokens().Peek()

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
