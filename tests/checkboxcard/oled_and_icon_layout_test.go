package checkboxcard_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxCardsOLEDWhiteCheckAndInlineIconLayout(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	on, off, locked := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Children(func() {
			checkboxcard.CheckboxCards(c, []checkboxcard.Option{
				{ID: "with-icon", Label: "Alerts", Description: "Instant delivery across active sessions.", Icon: icons.Bell(), Checked: &on},
				{ID: "plain", Label: "Digest", Description: "Daily summary delivered each morning.", Checked: &off},
				{ID: "locked", Label: "Webhook", Description: "Requires workspace owner access.", Disabled: true, Checked: &locked},
			}, checkboxcard.Options{
				Label:  "Channels",
				Layout: checkboxcard.List,
			})
		})
	}, 420, 360)
	tt.Frame()
	img := tt.Image()

	// 1. Icon is inline with Title so Description aligns with the plain card's Description axis (not indented by an icon column).
	iconDesc, ok := tt.Find("Instant delivery across active sessions.")
	if !ok {
		t.Fatal("missing Alerts description")
	}
	plainDesc, ok := tt.Find("Daily summary delivered each morning.")
	if !ok {
		t.Fatal("missing Digest description")
	}
	if math.Abs(float64(iconDesc.X-plainDesc.X)) > 2 {
		t.Fatalf("iconed card indented description instead of placing icon inline with title: iconDesc.X=%.1f plainDesc.X=%.1f", iconDesc.X, plainDesc.X)
	}
	if math.Abs(float64(iconDesc.W-plainDesc.W)) > 2 {
		t.Fatalf("iconed card narrowed description width: iconDesc.W=%.1f plainDesc.W=%.1f", iconDesc.W, plainDesc.W)
	}

	// 2. OLED checked mark uses pure-white fill (tok.Text.Primary) with black check.
	card, ok := tt.AccessByRole(ui.RoleCheckBox, "Alerts")
	if !ok {
		t.Fatal("missing Alerts card")
	}
	wantWhite := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	foundWhiteMark := false
	for y := int(card.Bounds.Y + 8); y < int(card.Bounds.Y+40); y++ {
		for x := int(card.Bounds.X + 8); x < int(card.Bounds.X+40); x++ {
			if img.RGBAAt(x, y) == wantWhite {
				foundWhiteMark = true
				break
			}
		}
		if foundWhiteMark {
			break
		}
	}
	if !foundWhiteMark {
		t.Fatalf("OLED checked checkbox card missing pure-white indicator fill %v", wantWhite)
	}

	// 3. Disabled card keeps title brighter than description in OLED.
	lockedTitle, ok := tt.Find("Webhook")
	if !ok {
		t.Fatal("missing locked title")
	}
	lockedDesc, ok := tt.Find("Requires workspace owner access.")
	if !ok {
		t.Fatal("missing locked description")
	}
	peakLum := func(r ui.Rect) uint8 {
		var best uint8
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				px := img.RGBAAt(x, y)
				if px.R > best {
					best = px.R
				}
			}
		}
		return best
	}
	if peakLum(lockedTitle) <= peakLum(lockedDesc) {
		t.Fatalf("disabled OLED card title luminance (%d) not brighter than description (%d)", peakLum(lockedTitle), peakLum(lockedDesc))
	}
}
