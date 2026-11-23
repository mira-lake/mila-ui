package theme_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDCornerSpecZeroAllocs(t *testing.T) {
	std := theme.TokensForAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	hc := theme.TokensForAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}))
	var sink theme.CornerBracketSpec
	allocs := testing.AllocsPerRun(200, func() {
		sink = std.OLEDCornerSpec(false, theme.CornerBracketRest)
		sink = std.OLEDCornerSpec(true, theme.CornerBracketHover)
		sink = std.OLEDCornerSpec(true, theme.CornerBracketFocus)
		sink = hc.OLEDCornerSpec(false, theme.CornerBracketRest)
		sink = hc.OLEDCornerSpec(true, theme.CornerBracketFocus)
	})
	if sink.Arm <= 0 {
		t.Fatal("unexpected empty spec")
	}
	if allocs != 0 {
		t.Fatalf("OLEDCornerSpec allocated %.1f times per run, want 0", allocs)
	}
}

func TestOLEDCornerSpecStandardAndHighContrast(t *testing.T) {
	std := theme.TokensForAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	restCard := std.OLEDCornerSpec(false, theme.CornerBracketRest)
	hoverPanel := std.OLEDCornerSpec(true, theme.CornerBracketHover)
	focusPanel := std.OLEDCornerSpec(true, theme.CornerBracketFocus)

	if restCard.Arm != 14 || focusPanel.Arm != 18 {
		t.Fatalf("arms = (%v, %v), want (14, 18)", restCard.Arm, focusPanel.Arm)
	}
	for _, spec := range []theme.CornerBracketSpec{restCard, hoverPanel, focusPanel} {
		if spec.StrokeWidth != theme.BorderWidthBase {
			t.Errorf("stroke width = %v, want constant %v (no thickening)", spec.StrokeWidth, theme.BorderWidthBase)
		}
	}
	if restCard.MidBorder == hoverPanel.MidBorder || hoverPanel.MidBorder == focusPanel.MidBorder {
		t.Errorf("expected distinct rest/hover/focus midlines: %v / %v / %v", restCard.MidBorder, hoverPanel.MidBorder, focusPanel.MidBorder)
	}
	if focusPanel.Bracket != ui.Hex("#ffffff") {
		t.Errorf("focused bracket = %v, want pure white", focusPanel.Bracket)
	}

	hc := theme.TokensForAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}))
	hcRest := hc.OLEDCornerSpec(false, theme.CornerBracketRest)
	hcFocus := hc.OLEDCornerSpec(true, theme.CornerBracketFocus)
	if hcRest.MidBorder != hc.Border.Base {
		t.Errorf("high-contrast OLED rest midline = %v, want Border.Base %v", hcRest.MidBorder, hc.Border.Base)
	}
	if hcFocus.MidBorder != hc.Focus.Ring {
		t.Errorf("high-contrast OLED focus midline = %v, want Focus.Ring %v", hcFocus.MidBorder, hc.Focus.Ring)
	}
	if ratio := theme.ContrastRatio(hcRest.MidBorder, hc.Surface.Canvas); ratio < 3.0 {
		t.Errorf("high-contrast OLED rest midline contrast = %.2f, want >= 3.0", ratio)
	}
	if hcRest.Bracket != ui.Hex("#ffffff") || hcFocus.Bracket != ui.Hex("#ffffff") {
		t.Errorf("high-contrast OLED brackets must stay pure white")
	}
}

func TestTableOLEDKeepsKeyboardFocusRing(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensForAppearance(app)
	var list ui.ListState
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160},
		{ID: "status", Title: "Status", Width: 120},
	}
	var tblBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			tbl := ui.Table(c, &list, cols, 2, func(row, col int) {
				ui.Text(c, "Cell")
			}).Height(140)
			table.ApplyStyle(c, tbl, "OLED table")
			tblBounds = tbl.Bounds()
		})
	}, 420, 220)
	tt.Frame()
	tt.Frame()

	// Resting OLED table must paint corner brackets near its top-left edge and dark-gray midline at top-center.
	img := tt.Image()
	restSpec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
	midX := int(tblBounds.X + tblBounds.W/2)
	topY := int(tblBounds.Y)
	cornerX := int(tblBounds.X + 10)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(restSpec.MidBorder); got != want {
		t.Errorf("resting OLED table mid-border at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(restSpec.Bracket); got != want {
		t.Errorf("resting OLED table corner bracket at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}

	// Tab focuses the table; native keyboard focus ring must NOT be erased by OLED corner brackets.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("OLED table") {
		t.Fatal("Tab did not focus OLED table")
	}
	img = tt.Image()
	wantRing := rgbaOf(tok.Focus.Ring)
	foundRing := false
	for dy := 0; dy < 3; dy++ {
		if img.RGBAAt(midX, topY+dy) == wantRing {
			foundRing = true
			break
		}
	}
	if !foundRing {
		t.Errorf("focused OLED table lost its keyboard focus ring around (%d,%d): top pixels = %v, %v",
			midX, topY, img.RGBAAt(midX, topY), img.RGBAAt(midX, topY+1))
	}
}

func rgbaOf(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
