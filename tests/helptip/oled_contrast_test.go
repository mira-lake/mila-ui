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

func TestHelpTipShortcutKeycapsReadableWithQuietBorders(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tt := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(s.Fill), s.Padding(20), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).Children(func() {
					helptip.HelpTip(helptip.Options{
						Variant:  helptip.VariantHelp,
						Label:    prop.Str("Shortcut help"),
						Title:    prop.Str("Navigation & Shortcuts"),
						Markdown: prop.Str("Filter live or drill straight in."),
						Width:    272,
						Sections: []helptip.Section{
							{
								Heading: "Navigation",
								Shortcuts: []helptip.ShortcutItem{
									{Label: "Move selection", Keys: []string{"↑", "↓"}},
									{Label: "Go to parent", Keys: []string{"⌫"}},
									{Label: "Confirm target", Keys: []string{"↵"}},
								},
							},
						},
					})
				})
			}, testkit.WithSize(420, 320), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			btn, ok := tt.AccessByRole(ui.RoleButton, "Shortcut help")
			if !ok {
				t.Fatal("missing Shortcut help trigger")
			}
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			tt.Frame()

			tok := tt.Tokens().Peek()
			img := tt.Image()
			wantBorder := theme.Composite(tok.Border.Subtle, tok.Surface.Inset)
			checked := 0
			for _, node := range tt.AccessAll() {
				if node.Role != ui.RoleGroup {
					continue
				}
				switch node.Name {
				case "Up Arrow", "Down Arrow", "Backspace", "Enter":
				default:
					continue
				}
				checked++
				b := node.Bounds
				borderPx := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
				if absDiffU8(borderPx.R, wantBorder.R) > 2 || absDiffU8(borderPx.G, wantBorder.G) > 2 || absDiffU8(borderPx.B, wantBorder.B) > 2 {
					t.Errorf("key %q top border = %v, want quiet border %v", node.Name, borderPx, wantBorder)
				}
				bg := tok.Surface.Inset
				bestCR := 0.0
				for y := int(b.Y) + 2; y < int(b.Y+b.H)-2; y++ {
					for x := int(b.X) + 2; x < int(b.X+b.W)-2; x++ {
						px := img.RGBAAt(x, y)
						if cr := theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg); cr > bestCR {
							bestCR = cr
						}
					}
				}
				if bestCR < theme.ContrastNormalText {
					t.Errorf("key %q glyph contrast on Inset = %.2f:1, want >= %.1f:1", node.Name, bestCR, theme.ContrastNormalText)
				}
			}
			if checked != 4 {
				t.Fatalf("checked %d symbol keycaps, want 4", checked)
			}
		})
	}
}

func absDiffU8(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
