package checkboxcard_test

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxCardsOLEDWhiteCheckAndInlineIconLayout(t *testing.T) {
	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	locked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "with-icon", Label: "Alerts", Description: "Instant delivery across active sessions.", Icon: icons.Bell(), Checked: on},
				{ID: "plain", Label: "Digest", Description: "Daily summary delivered each morning.", Checked: off},
				{ID: "locked", Label: "Webhook", Description: "Requires workspace owner access.", Disabled: true, Checked: locked},
			}, checkboxcard.Options{
				Label:  prop.Str("Channels"),
				Layout: checkboxcard.List,
			})
		})
	}, testkit.WithSize(420, 360), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()
	tok := h.Tokens().Peek()
	img := h.Image()

	// 1. Icon is inline with Title so Description aligns with the plain card's Description axis (not indented by an icon column).
	iconDesc := h.MustFind("Instant delivery across active sessions.")
	plainDesc := h.MustFind("Daily summary delivered each morning.")
	if math.Abs(float64(iconDesc.X-plainDesc.X)) > 2 {
		t.Fatalf("iconed card indented description instead of placing icon inline with title: iconDesc.X=%.1f plainDesc.X=%.1f", iconDesc.X, plainDesc.X)
	}
	if math.Abs(float64(iconDesc.W-plainDesc.W)) > 2 {
		t.Fatalf("iconed card narrowed description width: iconDesc.W=%.1f plainDesc.W=%.1f", iconDesc.W, plainDesc.W)
	}

	// 2. OLED checked mark uses pure-white fill (tok.Text.Primary) with black check.
	card := h.MustAccessByRole(ui.RoleCheckBox, "Alerts")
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
	lockedTitle := h.MustFind("Webhook")
	lockedDesc := h.MustFind("Requires workspace owner access.")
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

func TestWrappedCardIconStaysOnFirstLine(t *testing.T) {
	const long = "Desktop notifications"
	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards([]checkboxcard.Option{
			{ID: "desktop", Label: long, Description: "Immediate", Icon: icons.Bell(), Checked: ui.NewSignal(false)},
			{ID: "mail", Label: "Mail", Description: "Daily", Icon: icons.Bell(), Checked: ui.NewSignal(false)},
		}, checkboxcard.Options{Label: prop.Str("Channels")})
	}, testkit.WithSize(200, 300), testkit.WithMode(theme.AppearanceBlack))
	wrapped := h.MustAccessByRole(ui.RoleCheckBox, long).Bounds
	single := h.MustAccessByRole(ui.RoleCheckBox, "Mail").Bounds
	if wrapped.H <= single.H {
		t.Fatal("expected a wrapped title")
	}
	iconTop := func(card ui.Rect, description string) float32 {
		desc := h.MustFind(description)
		top := card.Y + theme.SpaceInline
		area := ui.Rect{X: desc.X, Y: top, W: theme.IconDefault, H: desc.Y - top}
		bounds, ok := h.PaintedBoundsIn(area, h.Tokens().Peek().Surface.Canvas, 8)
		if !ok {
			t.Fatalf("missing icon above %q", description)
		}
		return float32(bounds.Min.Y) - card.Y
	}
	if delta := iconTop(wrapped, "Immediate") - iconTop(single, "Daily"); math.Abs(float64(delta)) > 1 {
		t.Fatalf("wrapping the title moved its icon by %.1f DIP", delta)
	}
}
