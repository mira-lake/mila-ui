package theme_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestOLEDCornerSpecZeroAllocs(t *testing.T) {
	std := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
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
	std := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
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

	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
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

func TestPaintCornerBracketsExtremeGeometry(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	spec := tok.OLEDCornerSpec(false, theme.CornerBracketFocus)
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	// Nil painter must be a safe no-op.
	theme.PaintCornerBrackets(nil, ui.Rect{W: 40, H: 40}, 4, spec)

	var smallBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(12).Background(tok.Surface.Canvas).Children(func() {
			// Tiny box triggers the single-stroke fast path (W <= 2*Arm && H <= 2*Arm).
			box := ui.Box(c).Size(20, 20).Background(tok.Surface.Canvas).DrawOver(func(p *ui.Painter, r ui.Rect) {
				theme.PaintCornerBrackets(p, ui.Rect{W: 0, H: 20}, 4, spec)
				theme.PaintCornerBrackets(p, ui.Rect{X: nan, Y: 0, W: 20, H: 20}, 4, spec)
				theme.PaintCornerBrackets(p, ui.Rect{W: inf, H: 20}, nan, spec)
				theme.PaintCornerBrackets(p, r, 4, theme.CornerBracketSpec{Arm: nan, Bracket: spec.Bracket})
				theme.PaintCornerBrackets(p, r, 4, theme.CornerBracketSpec{Arm: inf, Bracket: spec.Bracket})
				theme.PaintCornerBrackets(p, r, 4, spec)
			})
			smallBounds = box.Bounds()
		})
	}, 100, 100)
	tt.Frame()
	tt.Frame()

	img := tt.Image()
	midX := int(smallBounds.X + smallBounds.W/2)
	topY := int(smallBounds.Y)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(spec.Bracket); got != want {
		t.Errorf("small-box single-stroke fast path top pixel (%d,%d) = %v, want %v", midX, topY, got, want)
	}
}

func TestTableOLEDKeepsKeyboardFocusRing(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var list ui.ListState
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160},
		{ID: "status", Title: "Status", Width: 120},
	}
	var tblBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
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

	// Tab focuses the table; outer keyboard focus ring must paint cleanly without
	// overwriting the focused corner brackets or mid-border.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("OLED table") {
		t.Fatal("Tab did not focus OLED table")
	}
	img = tt.Image()
	focusSpec := tok.OLEDCornerSpec(true, theme.CornerBracketFocus)
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(focusSpec.Bracket); got != want {
		t.Errorf("focused OLED table corner bracket at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}
	wantRing := rgbaOf(tok.Focus.Ring)
	foundOuterRing := false
	for dy := 1; dy <= int(tok.Focus.Offset+tok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == wantRing {
			foundOuterRing = true
			break
		}
	}
	if !foundOuterRing {
		t.Errorf("focused OLED table lost its outer keyboard focus ring above (%d,%d)", midX, topY)
	}
}

func TestDialogOLEDCornerBrackets(t *testing.T) {
	for _, r := range []theme.RadiusStyle{theme.RadiusCompact, theme.RadiusSoft, theme.RadiusSharp} {
		for _, m := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
			checkDialogBrackets(t, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, Radius: r, PanelMaterial: m}))
		}
	}
}
func checkDialogBrackets(t *testing.T, app *theme.Appearance) {
	t.Helper()
	tok := app.Tokens()
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Background(ui.RGB(220, 80, 120))
		surface.Dialog(c, &open, surface.DialogOptions{
			Title:       "OLED Dialog",
			Description: "Corner bracket regression",
		}, func() {
			ui.Text(c, "Body")
		}, nil, nil)
	}, 640, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Frame()

	dlg, ok := tt.AccessByRole(ui.RoleDialog, "OLED Dialog")
	if !ok {
		t.Fatal("missing dialog")
	}
	img := tt.Image()
	spec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
	midX := int(dlg.Bounds.X + dlg.Bounds.W/2)
	cornerX := int(dlg.Bounds.X + tok.Radius.Panel + 4)
	topY := int(math.Round(float64(dlg.Bounds.Y)))
	if got, want := img.RGBAAt(midX, topY), rgbaOf(spec.MidBorder); got != want {
		t.Errorf("OLED dialog midline at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(spec.Bracket); got != want {
		t.Errorf("OLED dialog corner bracket at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}
	if got, want := img.RGBAAt(midX, topY+4), rgbaOf(ui.Hex("#000000")); got != want {
		t.Errorf("OLED dialog interior at (%d,%d) = %v, want pure black %v", midX, topY+4, got, want)
	}
}

func TestToolbarSelectedOLEDKeepsFocusRing(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var bar toolbar.State
	checkedAll := true
	checkedOpen := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			toolbar.Toolbar(c, &bar, []toolbar.Group{
				{
					ID: "filters",
					Items: []toolbar.Item{
						{ID: "all", Label: "All", Variant: toolbar.VariantFilter, Checked: &checkedAll, ShowLabel: true, OnClick: func() {}},
						{ID: "open", Label: "Open", Variant: toolbar.VariantFilter, Checked: &checkedOpen, ShowLabel: true, OnClick: func() {}},
					},
				},
			}, toolbar.Options{Label: "Filters"})
		})
	}, 360, 120)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()

	bounds, ok := tt.Find("All")
	if !ok {
		t.Fatal("missing selected toolbar filter item")
	}
	if !tt.Focused("All") {
		t.Fatal("Tab did not focus selected toolbar filter item")
	}
	img := tt.Image()
	midX := int(bounds.X + bounds.W/2)
	topY := int(bounds.Y)
	wantRing := rgbaOf(tok.Focus.Ring)
	foundRing := false
	for dy := 1; dy <= int(tok.Focus.Offset+tok.Focus.Width)+2; dy++ {
		if img.RGBAAt(midX, topY-dy) == wantRing {
			foundRing = true
			break
		}
	}
	if !foundRing {
		t.Errorf("selected OLED toolbar filter item lost its outer keyboard focus ring above (%d,%d)", midX, topY)
	}
}

func rgbaOf(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
