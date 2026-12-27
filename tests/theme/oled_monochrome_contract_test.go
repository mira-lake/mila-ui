package theme_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDMonochromeContrastAndStateDistinction(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", hc), func(t *testing.T) {
			tok := theme.NewAppearance(theme.AppearanceOptions{
				Mode:         theme.AppearanceBlack,
				HighContrast: hc,
			}).Tokens()

			// 1. All interactive action, selection, focus, surface, and neutral border
			// roles in OLED Pure Black remain strictly monochrome (R == G == B).
			monochromeRoles := []struct {
				name string
				col  s.Color
			}{
				{"Action.Primary", tok.Action.Primary},
				{"Action.PrimaryHover", tok.Action.PrimaryHover},
				{"Action.PrimaryPressed", tok.Action.PrimaryPressed},
				{"Action.OnPrimary", tok.Action.OnPrimary},
				{"Action.InlineText", tok.Action.InlineText},
				{"Action.InlineHover", tok.Action.InlineHover},
				{"Action.Secondary", tok.Action.Secondary},
				{"Action.SecondaryHover", tok.Action.SecondaryHover},
				{"Action.SecondaryPressed", tok.Action.SecondaryPressed},
				{"Action.SecondaryBorder", tok.Action.SecondaryBorder},
				{"Action.SecondaryBorderHover", tok.Action.SecondaryBorderHover},
				{"Action.SecondaryBorderPressed", tok.Action.SecondaryBorderPressed},
				{"Surface.Hover", tok.Surface.Hover},
				{"Surface.Pressed", tok.Surface.Pressed},
				{"Selection.Surface", tok.Selection.Surface},
				{"Selection.SurfaceHover", tok.Selection.SurfaceHover},
				{"Selection.SurfacePressed", tok.Selection.SurfacePressed},
				{"Selection.Border", tok.Selection.Border},
				{"Selection.Mark", tok.Selection.Mark},
				{"Selection.Text", tok.Selection.Text},
				{"Selection.Track", tok.Selection.Track},
				{"Selection.MatchSurface", tok.Selection.MatchSurface},
				{"Selection.ControlFill", tok.Selection.ControlFill},
				{"Selection.ControlInk", tok.Selection.ControlInk},
				{"Focus.Ring", tok.Focus.Ring},
				{"Border.Frame", tok.Border.Frame},
				{"Border.FrameHover", tok.Border.FrameHover},
				{"Border.FrameFocus", tok.Border.FrameFocus},
				{"Border.Floating", tok.Border.Floating},
				{"Border.Control", tok.Border.Control},
				{"Border.Strong", tok.Border.Strong},
			}
			for _, tc := range monochromeRoles {
				if tc.col.R != tc.col.G || tc.col.G != tc.col.B || tc.col.A != 255 {
					t.Errorf("%s = %s, want opaque monochrome gray/black/white", tc.name, theme.FormatHex(tc.col))
				}
			}

			// 2. Text and icon legibility >= 4.5:1 across resting and interactive OLED fills.
			textChecks := []struct {
				name string
				fg   s.Color
				bg   s.Color
				min  float64
			}{
				{"Text.Primary on Canvas", tok.Text.Primary, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Text.Secondary on Canvas", tok.Text.Secondary, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Text.Tertiary on Canvas", tok.Text.Tertiary, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Text.Muted on Canvas", tok.Text.Muted, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Text.Primary on Surface.Hover", tok.Text.Primary, tok.Surface.Hover, theme.ContrastNormalText},
				{"Text.Primary on Surface.Pressed", tok.Text.Primary, tok.Surface.Pressed, theme.ContrastNormalText},
				{"Text.Tertiary on Surface.Hover", tok.Text.Tertiary, tok.Surface.Hover, theme.ContrastNormalText},
				{"Text.Tertiary on Surface.Pressed", tok.Text.Tertiary, tok.Surface.Pressed, theme.ContrastNormalText},
				{"Selection.Text on Selection.Surface", tok.Selection.Text, tok.Selection.Surface, theme.ContrastNormalText},
				{"Selection.Text on Selection.SurfaceHover", tok.Selection.Text, tok.Selection.SurfaceHover, theme.ContrastNormalText},
				{"Selection.Text on Selection.SurfacePressed", tok.Selection.Text, tok.Selection.SurfacePressed, theme.ContrastNormalText},
				{"Text.Tertiary on Selection.SurfaceHover", tok.Text.Tertiary, tok.Selection.SurfaceHover, theme.ContrastNormalText},
				{"Action.OnPrimary on Action.Primary", tok.Action.OnPrimary, tok.Action.Primary, theme.ContrastNormalText},
				{"Action.OnPrimary on Action.PrimaryHover", tok.Action.OnPrimary, tok.Action.PrimaryHover, theme.ContrastNormalText},
				{"Action.OnPrimary on Action.PrimaryPressed", tok.Action.OnPrimary, tok.Action.PrimaryPressed, theme.ContrastNormalText},
				{"Action.InlineText on Canvas", tok.Action.InlineText, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Action.InlineHover on Canvas", tok.Action.InlineHover, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Action.InlineText on Selection.Surface", tok.Action.InlineText, tok.Selection.Surface, theme.ContrastNormalText},
				{"Selection.ControlInk on Selection.ControlFill", tok.Selection.ControlInk, tok.Selection.ControlFill, theme.ContrastNormalText},
				{"Text.Primary on Selection.MatchSurface", tok.Text.Primary, tok.Selection.MatchSurface, theme.ContrastNormalText},
				{"Text.Primary on FilledInput(Hover)", tok.Text.Primary, tok.Surface.Hover, theme.ContrastNormalText},
				{"Text.Muted on FilledInput(Hover)", tok.Text.Muted, tok.Surface.Hover, theme.ContrastNormalText},
				{"Action.DangerText on Canvas", tok.Action.DangerText, tok.Surface.Canvas, theme.ContrastNormalText},
				{"Action.DangerText on DangerSurfaceHover", tok.Action.DangerText, tok.Action.DangerSurfaceHover, theme.ContrastNormalText},
				{"Action.DangerText on DangerSurfacePressed", tok.Action.DangerText, tok.Action.DangerSurfacePressed, theme.ContrastNormalText},
				{"Brand.Text on Canvas", tok.Brand.Text, tok.Surface.Canvas, theme.ContrastNormalText},
			}
			for _, tc := range textChecks {
				if got := theme.ContrastRatio(tc.fg, tc.bg); got < tc.min {
					t.Errorf("text contrast %s (%s on %s) = %.2f:1, want >= %.1f:1",
						tc.name, theme.FormatHex(tc.fg), theme.FormatHex(tc.bg), got, tc.min)
				}
			}

			// 3. Non-text state indicators >= 3.0:1 against adjacent colors.
			nonTextChecks := []struct {
				name string
				fg   s.Color
				bg   s.Color
				min  float64
			}{
				{"Border.Control on Canvas", tok.Border.Control, tok.Surface.Canvas, theme.ContrastNonText},
				{"Border.Floating on Canvas", tok.Border.Floating, tok.Surface.Canvas, theme.ContrastNonText},
				{"Border.Strong on Canvas", tok.Border.Strong, tok.Surface.Canvas, theme.ContrastNonText},
				{"Action.SecondaryBorderHover on SecondaryHover", tok.Action.SecondaryBorderHover, tok.Action.SecondaryHover, theme.ContrastNonText},
				{"Action.SecondaryBorderPressed on SecondaryPressed", tok.Action.SecondaryBorderPressed, tok.Action.SecondaryPressed, theme.ContrastNonText},
				{"Selection.Mark on Selection.Surface", tok.Selection.Mark, tok.Selection.Surface, theme.ContrastNonText},
				{"Selection.Mark on Selection.SurfaceHover", tok.Selection.Mark, tok.Selection.SurfaceHover, theme.ContrastNonText},
				{"Selection.Mark on Selection.SurfacePressed", tok.Selection.Mark, tok.Selection.SurfacePressed, theme.ContrastNonText},
				{"Selection.Border on Selection.Surface", tok.Selection.Border, tok.Selection.Surface, theme.ContrastNonText},
				{"Selection.Border on Selection.SurfaceHover", tok.Selection.Border, tok.Selection.SurfaceHover, theme.ContrastNonText},
				{"Selection.Border on Canvas", tok.Selection.Border, tok.Surface.Canvas, theme.ContrastNonText},
				{"Focus.Ring on Canvas", tok.Focus.Ring, tok.Surface.Canvas, theme.ContrastNonText},
				{"Focus.Ring vs Border.Base", tok.Focus.Ring, tok.Border.Base, theme.ContrastNonText},
				{"Focus.Ring vs Border.Control", tok.Focus.Ring, tok.Border.Control, theme.ContrastNonText},
				{"Focus.InvalidRing on Canvas", tok.Focus.InvalidRing, tok.Surface.Canvas, theme.ContrastNonText},
				{"Action.DangerBorder on Canvas", tok.Action.DangerBorder, tok.Surface.Canvas, theme.ContrastNonText},
				{"Action.DangerBorder on DangerSurfaceHover", tok.Action.DangerBorder, tok.Action.DangerSurfaceHover, theme.ContrastNonText},
				{"Action.DangerBorder on DangerSurfacePressed", tok.Action.DangerBorder, tok.Action.DangerSurfacePressed, theme.ContrastNonText},
				{"Busy primary edge (Border.Base) vs Action.Primary", tok.Border.Base, tok.Action.Primary, theme.ContrastNonText},
				{"Busy primary edge (Border.Base) vs Canvas", tok.Border.Base, tok.Surface.Canvas, theme.ContrastNonText},
				{"Brand.Primary on Canvas", tok.Brand.Primary, tok.Surface.Canvas, theme.ContrastNonText},
			}
			for _, tc := range nonTextChecks {
				if got := theme.ContrastRatio(tc.fg, tc.bg); got < tc.min {
					t.Errorf("non-text contrast %s (%s vs %s) = %.2f:1, want >= %.1f:1",
						tc.name, theme.FormatHex(tc.fg), theme.FormatHex(tc.bg), got, tc.min)
				}
			}

			// 4. Pairwise distinguishability of Selected, Pressed, and Keyboard Focus.
			selectedRow := tok.Recipes.SelectableRow(true, false, false, false, false)
			pressedRow := tok.Recipes.SelectableRow(false, false, true, false, false)
			focusedRow := tok.Recipes.SelectableRow(false, false, false, true, false)

			// Selected vs Pressed: clearly separated fill luminance (even without vertical bar).
			if diff := math.Abs(float64(selectedRow.Fill.R) - float64(pressedRow.Fill.R)); diff < 20 {
				t.Errorf("Selected fill (%s) and Pressed fill (%s) are too close (dR=%.0f < 20)",
					theme.FormatHex(selectedRow.Fill), theme.FormatHex(pressedRow.Fill), diff)
			}
			if ratio := theme.ContrastRatio(selectedRow.Fill, pressedRow.Fill); ratio < 1.35 {
				t.Errorf("Selected fill (%s) vs Pressed fill (%s) ratio = %.2f:1, want >= 1.35:1",
					theme.FormatHex(selectedRow.Fill), theme.FormatHex(pressedRow.Fill), ratio)
			}

			// Selected vs Keyboard Focus: focus does not change fill and owns the focus ring;
			// standard selected rows carry no outer border.
			if selectedRow.Fill == focusedRow.Fill {
				t.Errorf("Selected fill (%s) collided with Focused fill (%s)",
					theme.FormatHex(selectedRow.Fill), theme.FormatHex(focusedRow.Fill))
			}
			if !hc && selectedRow.Border != s.Transparent {
				t.Errorf("standard OLED selected row border = %v, want transparent (outer border reserved for focus)", selectedRow.Border)
			}
			if focusedRow.Border != tok.Focus.Ring {
				t.Errorf("focused row border = %v, want Focus.Ring %v", focusedRow.Border, tok.Focus.Ring)
			}
			if selectedRow.Border == focusedRow.Border {
				t.Errorf("Selected border (%v) collided with Focused border (%v)", selectedRow.Border, focusedRow.Border)
			}

			// Pressed vs Keyboard Focus: distinct fill and distinct border indicator.
			if pressedRow.Fill == focusedRow.Fill {
				t.Errorf("Pressed fill (%s) collided with Focused fill (%s)",
					theme.FormatHex(pressedRow.Fill), theme.FormatHex(focusedRow.Fill))
			}
			if pressedRow.Border == focusedRow.Border {
				t.Errorf("Pressed border (%v) collided with Focused border (%v)", pressedRow.Border, focusedRow.Border)
			}
		})
	}
}

func TestOLEDThreeSurfaceHierarchyRenderedPixels(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", hc), func(t *testing.T) {
			var insetEl, panelEl, floatingEl, controlEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(12),
					s.Gap(8),
					theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.SurfaceCanvas }),
				).Children(func() {
					insetEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Inset }))
					panelEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Panel }))
					floatingEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Floating }))
					controlEl = ui.Box().Style(s.Size(120, 24), theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.Control }))
				})
			}, testkit.WithSize(200, 180), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode:         theme.AppearanceBlack,
				HighContrast: hc,
			}))

			img := h.Image()
			topColor := func(el ui.Element) s.Color {
				b := el.Bounds()
				px := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
				return s.RGB(px.R, px.G, px.B)
			}
			centerColor := func(el ui.Element) s.Color {
				b := el.Bounds()
				px := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
				return s.RGB(px.R, px.G, px.B)
			}

			// All three container surfaces and controls stay strictly pure black inside.
			for name, el := range map[string]ui.Element{
				"Inset": insetEl, "Panel": panelEl, "Floating": floatingEl, "Control": controlEl,
			} {
				if got := centerColor(el); got != s.RGB(0, 0, 0) {
					t.Errorf("%s interior = %s, want #000000", name, theme.FormatHex(got))
				}
			}

			insetEdge := topColor(insetEl)
			panelEdge := topColor(panelEl)
			floatingEdge := topColor(floatingEl)
			controlEdge := topColor(controlEl)

			lInset := theme.RelativeLuminance(insetEdge)
			lPanel := theme.RelativeLuminance(panelEdge)
			lFloating := theme.RelativeLuminance(floatingEdge)
			lControl := theme.RelativeLuminance(controlEdge)

			if !(lInset < lPanel && lPanel < lFloating) {
				t.Errorf("OLED three-surface border ladder violated (Inset < Card < Floating): Inset=%s Panel=%s Floating=%s",
					theme.FormatHex(insetEdge), theme.FormatHex(panelEdge), theme.FormatHex(floatingEdge))
			}
			if !hc && !(lFloating < lControl) {
				t.Errorf("OLED standard Floating (%s) should stay quieter than Control (%s)",
					theme.FormatHex(floatingEdge), theme.FormatHex(controlEdge))
			}
		})
	}
}
