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

func TestOLEDFrameBorderZeroAllocs(t *testing.T) {
	std := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
	var sink ui.Color
	allocs := testing.AllocsPerRun(200, func() {
		sink = std.OLEDFrameBorder(theme.OLEDFrameRest)
		sink = std.OLEDFrameBorder(theme.OLEDFrameHover)
		sink = std.OLEDFrameBorder(theme.OLEDFrameFocus)
		sink = hc.OLEDFrameBorder(theme.OLEDFrameRest)
		sink = hc.OLEDFrameBorder(theme.OLEDFrameFocus)
	})
	if sink.A == 0 {
		t.Fatal("unexpected transparent border")
	}
	if allocs != 0 {
		t.Fatalf("OLEDFrameBorder allocated %.1f times per run, want 0", allocs)
	}
}

func TestOLEDFrameBorderStandardAndHighContrast(t *testing.T) {
	std := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	rest := std.OLEDFrameBorder(theme.OLEDFrameRest)
	hover := std.OLEDFrameBorder(theme.OLEDFrameHover)
	focus := std.OLEDFrameBorder(theme.OLEDFrameFocus)

	if rest != ui.Hex("#2e2e2e") || hover != ui.Hex("#454545") || focus != ui.Hex("#5c5c5c") {
		t.Errorf("standard OLED borders = (%v, %v, %v), want (#2e2e2e, #454545, #5c5c5c)", rest, hover, focus)
	}

	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
	hcRest := hc.OLEDFrameBorder(theme.OLEDFrameRest)
	hcHover := hc.OLEDFrameBorder(theme.OLEDFrameHover)
	hcFocus := hc.OLEDFrameBorder(theme.OLEDFrameFocus)
	if hcRest != hc.Border.Base {
		t.Errorf("high-contrast OLED rest border = %v, want Border.Base %v", hcRest, hc.Border.Base)
	}
	if hcHover != hc.Border.Strong {
		t.Errorf("high-contrast OLED hover border = %v, want Border.Strong %v", hcHover, hc.Border.Strong)
	}
	if hcFocus != hc.Focus.Ring {
		t.Errorf("high-contrast OLED focus border = %v, want Focus.Ring %v", hcFocus, hc.Focus.Ring)
	}
	if ratio := theme.ContrastRatio(hcRest, hc.Surface.Canvas); ratio < 3.0 {
		t.Errorf("high-contrast OLED rest border contrast = %.2f, want >= 3.0", ratio)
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

	// Resting OLED table must paint a uniform dark-gray hairline along both top-center and near-corner edges.
	img := tt.Image()
	restEdge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
	midX := int(tblBounds.X + tblBounds.W/2)
	topY := int(tblBounds.Y)
	cornerX := int(tblBounds.X + 10)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(restEdge); got != want {
		t.Errorf("resting OLED table mid-border at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(restEdge); got != want {
		t.Errorf("resting OLED table corner border at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}

	// Tab focuses the table; border elevates uniformly and outer keyboard focus ring remains visible.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("OLED table") {
		t.Fatal("Tab did not focus OLED table")
	}
	img = tt.Image()
	focusEdge := tok.OLEDFrameBorder(theme.OLEDFrameFocus)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(focusEdge); got != want {
		t.Errorf("focused OLED table mid-border at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(focusEdge); got != want {
		t.Errorf("focused OLED table corner border at (%d,%d) = %v, want %v", cornerX, topY, got, want)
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

func TestDialogOLEDFrame(t *testing.T) {
	for _, r := range []theme.RadiusStyle{theme.RadiusCompact, theme.RadiusSoft, theme.RadiusSharp} {
		for _, m := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
			checkDialogFrame(t, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, Radius: r, PanelMaterial: m}))
		}
	}
}

func checkDialogFrame(t *testing.T, app *theme.Appearance) {
	t.Helper()
	tok := app.Tokens()
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Background(ui.RGB(220, 80, 120))
		surface.Dialog(c, &open, surface.DialogOptions{
			Title:       "OLED Dialog",
			Description: "Uniform hairline frame regression",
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
	edge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
	midX := int(dlg.Bounds.X + dlg.Bounds.W/2)
	cornerX := int(dlg.Bounds.X + tok.Radius.Panel + 4)
	topY := int(math.Round(float64(dlg.Bounds.Y)))
	if got, want := img.RGBAAt(midX, topY), rgbaOf(edge); got != want {
		t.Errorf("OLED dialog midline at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(edge); got != want {
		t.Errorf("OLED dialog near-corner edge at (%d,%d) = %v, want %v", cornerX, topY, got, want)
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

func TestApplyOLEDFrameClearsExistingMaterial(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var boxBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Padding(16).Background(ui.RGB(40, 80, 120)).Children(func() {
			el := ui.Box(c).Size(80, 48).Material(solidMaterial(ui.RGB(220, 40, 90)))
			tok.ApplyOLEDFrame(el, tok.Radius.Panel, theme.OLEDFrameRest)
			boxBounds = el.Bounds()
		})
	}, 160, 100)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	cx, cy := int(boxBounds.X+boxBounds.W/2), int(boxBounds.Y+boxBounds.H/2)
	if got, want := img.RGBAAt(cx, cy), (color.RGBA{A: 255}); got != want {
		t.Errorf("ApplyOLEDFrame interior after Material = %v, want opaque pure black %v", got, want)
	}
	if got, want := img.RGBAAt(cx, int(boxBounds.Y)), rgbaOf(tok.OLEDFrameBorder(theme.OLEDFrameRest)); got != want {
		t.Errorf("ApplyOLEDFrame top border after Material = %v, want %v", got, want)
	}
}

type solidMaterial ui.Color

func (m solidMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	p.FillRadii(box, radii, ui.Color(m))
}

func rgbaOf(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
