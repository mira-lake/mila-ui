package theme_test

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDFrameBorderZeroAllocs(t *testing.T) {
	std := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
	var sink s.Color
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

	if rest != s.Hex("#2e2e2e") || hover != s.Hex("#454545") || focus != s.Hex("#5c5c5c") {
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

func TestOLEDContainerKeepsKeyboardFocusRing(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	var frameEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(tok.Surface.Canvas)).Children(func() {
			frameEl = ui.Box().
				Label("OLED frame").
				Focusable().
				Style(
					s.Width(280),
					s.Height(140),
					tok.OLEDFrameStyle(tok.Radius.Card, theme.OLEDFrameRest),
					s.FocusVisible(s.BorderColor(tok.OLEDFrameBorder(theme.OLEDFrameFocus))),
				)
			tok.ConfigureFocusRing(frameEl, false)
		})
	}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceBlack))
	h.SettleFrames(1)

	bounds := frameEl.Bounds()
	img := h.Image()
	restEdge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
	midX := int(bounds.X + bounds.W/2)
	topY := int(bounds.Y)
	cornerX := int(bounds.X + 10)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(restEdge); got != want {
		t.Errorf("resting OLED frame mid-border at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(restEdge); got != want {
		t.Errorf("resting OLED frame corner border at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}

	// Tab focuses the container; border elevates uniformly and outer keyboard focus ring remains visible.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("OLED frame") {
		t.Fatal("Tab did not focus OLED frame")
	}
	img = h.Image()
	focusEdge := tok.OLEDFrameBorder(theme.OLEDFrameFocus)
	if got, want := img.RGBAAt(midX, topY), rgbaOf(focusEdge); got != want {
		t.Errorf("focused OLED frame mid-border at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(focusEdge); got != want {
		t.Errorf("focused OLED frame corner border at (%d,%d) = %v, want %v", cornerX, topY, got, want)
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
		t.Errorf("focused OLED frame lost its outer keyboard focus ring above (%d,%d)", midX, topY)
	}
}

func TestDialogBaseOLEDFrame(t *testing.T) {
	for _, r := range []theme.RadiusStyle{theme.RadiusCompact, theme.RadiusSoft, theme.RadiusSharp} {
		for _, m := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
			checkDialogBaseFrame(t, theme.AppearanceOptions{Mode: theme.AppearanceBlack, Radius: r, PanelMaterial: m})
		}
	}
}

func checkDialogBaseFrame(t *testing.T, opts theme.AppearanceOptions) {
	t.Helper()
	tok := theme.ResolveOptions(opts, false)
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		live := theme.TokensOf()
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(220, 80, 120)))
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			backdrop.Style(s.Align(s.Center), s.Justify(s.Center))
			panel.
				Role(ui.RoleDialog).
				Label("OLED Dialog").
				Style(
					s.Size(280, 160),
					s.Padding(16),
					theme.Style(func(cur *theme.Tokens) s.Attr { return cur.Recipes.Floating }),
				).
				MaterialFunc(func() ui.Material { return live.Get().FloatingMaterial() }).
				Children(func() {
					ui.Text("Body")
				})
		})
	}, testkit.WithSize(640, 400), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
	h.SettleFrames(1)

	dlg := h.MustAccessByRole(ui.RoleDialog, "OLED Dialog")
	img := h.Image()
	edge := tok.Border.Floating
	midX := int(dlg.Bounds.X + dlg.Bounds.W/2)
	cornerX := int(dlg.Bounds.X + tok.Radius.Panel + 4)
	topY := int(math.Round(float64(dlg.Bounds.Y)))
	if got, want := img.RGBAAt(midX, topY), rgbaOf(edge); got != want {
		t.Errorf("OLED dialog midline at (%d,%d) = %v, want %v", midX, topY, got, want)
	}
	if got, want := img.RGBAAt(cornerX, topY), rgbaOf(edge); got != want {
		t.Errorf("OLED dialog near-corner edge at (%d,%d) = %v, want %v", cornerX, topY, got, want)
	}
	if got, want := img.RGBAAt(midX, topY+4), rgbaOf(s.Hex("#000000")); got != want {
		t.Errorf("OLED dialog interior at (%d,%d) = %v, want pure black %v", midX, topY+4, got, want)
	}
}

func TestOLEDFrameStyleWithMaterialNilRestoresPureBlack(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	var boxEl ui.Element
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.RGB(40, 80, 120))).Children(func() {
			boxEl = ui.Box().
				Style(s.Size(80, 48), tok.OLEDFrameStyle(tok.Radius.Panel, theme.OLEDFrameRest)).
				Material(solidMaterial(s.RGB(220, 40, 90))).
				Material(tok.FloatingMaterial())
		})
	}, testkit.WithSize(160, 100), testkit.WithMode(theme.AppearanceBlack))
	h.SettleFrames(1)

	bounds := boxEl.Bounds()
	img := h.Image()
	cx, cy := int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2)
	if got, want := img.RGBAAt(cx, cy), (color.RGBA{A: 255}); got != want {
		t.Errorf("OLEDFrameStyle interior after Material(nil) = %v, want opaque pure black %v", got, want)
	}
	if got, want := img.RGBAAt(cx, int(bounds.Y)), rgbaOf(tok.OLEDFrameBorder(theme.OLEDFrameRest)); got != want {
		t.Errorf("OLEDFrameStyle top border after Material(nil) = %v, want %v", got, want)
	}
}

type solidMaterial s.Color

func (m solidMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	p.FillRadii(box, radii, s.Color(m))
}

func rgbaOf(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func TestRunningFrameStyleNil(t *testing.T) {
	defer func() {
		if v := recover(); v != nil {
			t.Errorf("nil tokens panicked: %v", v)
		}
	}()
	if (*theme.Tokens)(nil).RunningFrameStyle(s.Transparent) != (s.Attr{}) {
		t.Error("nil tokens applied a running frame")
	}
}

func TestRunningFrameStylePreservesOLEDGeometry(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	face := tok.Selection.Surface
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(60), s.Background(face), tok.RunningFrameStyle(face))
	}, testkit.WithSize(60, 60), testkit.WithMode(theme.AppearanceBlack))
	for _, y := range []int{0, 30} {
		if got := h.Image().RGBAAt(30, y); got != testkit.ColorFromStyle(face) {
			t.Errorf("row without a border changed at y=%d: %v", y, got)
		}
	}
}
