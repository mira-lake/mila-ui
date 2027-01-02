package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FocusOverlayPlan holds painted focus ring geometry and optional outer halo
// color for controls that paint their focus ring in a draw pass under stroke
// elevation. Width <= 0 omits the overlay; Halo.A > 0 paints a 2-DIP outer halo
// expanded by 2 DIP on each side.
type FocusOverlayPlan struct {
	X, Y, W, H, Width, Radius float32
	Ring, Halo                s.Color
}

func isFinite32(v float32) bool { return v-v == 0 }

func isFinitePositiveRect(x, y, w, h float32) bool {
	return isFinite32(x) && isFinite32(y) && isFinite32(w) && isFinite32(h) &&
		isFinite32(x+w) && isFinite32(y+h) && w > 0 && h > 0
}

func clamp01Finite32(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func toolbarFilterWashColor(surf theme.SurfaceTokens, sel theme.SelectionTokens, kind toolbarcore.FilterWashKind) s.Color {
	switch kind {
	case toolbarcore.FilterWashSelectionPressed:
		return sel.SurfacePressed
	case toolbarcore.FilterWashSelectionHover:
		return sel.SurfaceHover
	case toolbarcore.FilterWashSelection:
		return sel.Surface
	case toolbarcore.FilterWashSurfacePressed:
		return surf.Pressed
	default:
		return surf.Hover
	}
}

func toolbarStateAttr(bg, border, text s.Color, applyBg, applyBorder, applyText, includeDisabled bool) s.Attr {
	var attrs [8]s.Attr
	var ovs [3]s.Attr
	na, no := 0, 0
	if applyBg {
		attrs[na], ovs[no] = s.Background(bg), s.Background(bg)
		na++
		no++
	}
	if applyBorder {
		attrs[na] = s.BorderWidth(theme.BorderWidthBase)
		attrs[na+1] = s.BorderColor(border)
		ovs[no] = s.BorderColor(border)
		na += 2
		no++
	}
	if applyText {
		attrs[na], ovs[no] = s.TextColor(text), s.TextColor(text)
		na++
		no++
	}
	if no > 0 {
		ov := s.Of(ovs[:no]...)
		attrs[na] = s.Hover(ov)
		attrs[na+1] = s.Pressed(ov)
		na += 2
		if includeDisabled {
			attrs[na] = s.Disabled(ov)
			na++
		}
	}
	if na == 0 {
		return s.Attr{}
	}
	return s.Of(attrs[:na]...)
}

// ToolbarInlineFace resolves inline toolbar button overrides and cutout color
// using toolbarcore with theme appearance inputs populated from tok.
func ToolbarInlineFace(tok *theme.Tokens, pal toolbarcore.InlineFacePalette, in toolbarcore.InlineFaceInput) (override s.Attr, cutout s.Color) {
	if tok != nil {
		in.DarkMode = tok.Mode == theme.AppearanceDark
		in.StrokeElevation = tok.Traits.StrokeElevation
	}
	res := toolbarcore.ResolveInlineFace(pal, in)
	cutout = menuColor(res.Cutout)
	if res.IsFilter {
		return s.Attr{}, cutout
	}
	return toolbarStateAttr(
		menuColor(res.Background), menuColor(res.Border), menuColor(res.Text),
		res.ApplyBg, res.ApplyBorder, res.ApplyText, in.Disabled,
	), cutout
}

// ToolbarSwitchFace resolves inline toolbar switch style overrides and cutout
// color using toolbarcore with theme appearance inputs populated from tok.
func ToolbarSwitchFace(tok *theme.Tokens, pal toolbarcore.InlineFacePalette, in toolbarcore.SwitchFaceInput) (override s.Attr, cutout s.Color) {
	if tok != nil {
		in.DarkMode = tok.Mode == theme.AppearanceDark
	}
	res := toolbarcore.ResolveSwitchFace(pal, in)
	return toolbarStateAttr(
		menuColor(res.Background), menuColor(res.Border), menuColor(res.Text),
		true, res.ApplyBorder, true, true,
	), menuColor(res.Cutout)
}

// ToolbarOverflowRow resolves row styling and ink colors for a toolbar
// overflow menu entry using toolbarcore with theme appearance inputs from tok.
func ToolbarOverflowRow(tok *theme.Tokens, pal toolbarcore.OverflowFacePalette, in toolbarcore.OverflowFaceInput) (style s.Attr, secondary, mark, cutout s.Color) {
	if tok != nil {
		in.FlatResting = tok.Traits.FlatRestingSurfaces
	}
	in.ContrastNormalText = theme.ContrastNormalText
	res := toolbarcore.ResolveOverflowFace(pal, in)
	fg := menuColor(res.Foreground)
	var attrs [6]s.Attr
	attrs[0] = s.TextColor(fg)
	na := 1
	ovAttr := attrs[0]
	if res.ApplyBackground {
		bg := menuColor(res.Background)
		attrs[1] = s.Background(bg)
		na = 2
		ovAttr = s.Of(attrs[0], attrs[1])
	}
	attrs[na] = s.Hover(ovAttr)
	attrs[na+1] = s.Pressed(ovAttr)
	attrs[na+2] = s.Disabled(ovAttr)
	na += 3
	if !in.Pressed && !res.ApplyBackground && tok != nil {
		hi := in.Highlighted && !in.Disabled
		var rest s.Attr
		if tok.Traits.StrokeElevation {
			rest = s.Shadow(s.BoxShadow{})
			if hi {
				rest = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong)
			}
		} else {
			rest = s.Background(tok.MenuRowSurface(false, hi, false))
		}
		attrs[na] = s.Pressed(rest)
		na++
	}
	secondary, cutout = menuColor(res.Secondary), menuColor(res.Cutout)
	if tok != nil && in.Highlighted && !in.Disabled && !res.ApplyBackground &&
		tok.MenuRowSurface(false, true, in.Pressed) != tok.InteractiveSurface(false, true, in.Pressed) {
		// Small counter digits have partially covered strokes even at their darkest pixel.
		secondary = FitInk(secondary, cutout, theme.ContrastNormalText+0.25, fg)
	}
	return s.Of(attrs[:na]...), secondary, menuColor(res.Mark), cutout
}

func resolveToolbarFilter(stroke bool, focus theme.FocusTokens, controlRadius float32, in toolbarcore.FilterFaceInput) toolbarcore.FilterFaceResult {
	in.StrokeElevation = stroke
	in.FocusOffset = focus.Offset
	in.FocusWidth = focus.Width
	in.StrongBorderW = theme.BorderWidthStrong
	in.ControlRadius = controlRadius
	return toolbarcore.ResolveFilterFace(in)
}

// ToolbarFilterAttr returns the face attribute for an inline filter toolbar item.
func ToolbarFilterAttr(tok *theme.Tokens, in toolbarcore.FilterFaceInput) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	stroke := tok.Traits.StrokeElevation
	res := resolveToolbarFilter(stroke, tok.Focus, tok.Radius.Control, in)
	ink := tok.Text.Secondary
	if res.DisabledInk {
		ink = tok.Disabled.Text
	} else if res.PrimaryInk {
		ink = tok.Text.Primary
	}
	bg, edge := s.Transparent, s.Transparent
	if stroke {
		bg = tok.Surface.Canvas
		if !in.Disabled && (in.Open || in.Hovered || in.Pressed) {
			edge = tok.Border.Strong
		}
	}
	return toolbarStateAttr(bg, edge, ink, true, true, true, true)
}

// ToolbarFilterCutout composites any active filter wash over base for badge
// cutout rings on inline filter toolbar items.
func ToolbarFilterCutout(tok *theme.Tokens, in toolbarcore.FilterFaceInput, base s.Color) s.Color {
	if tok == nil {
		return base
	}
	res := resolveToolbarFilter(tok.Traits.StrokeElevation, tok.Focus, tok.Radius.Control, in)
	if res.Wash == toolbarcore.FilterWashNone {
		return base
	}
	return theme.Composite(toolbarFilterWashColor(tok.Surface, tok.Selection, res.Wash), base)
}

// ToolbarFilterWash returns the wash color and draw guard for an inline filter
// toolbar item's Draw pass.
func ToolbarFilterWash(tok *theme.Tokens, in toolbarcore.FilterFaceInput) (wash s.Color, draw bool) {
	if tok == nil {
		return s.Color{}, false
	}
	res := resolveToolbarFilter(tok.Traits.StrokeElevation, tok.Focus, tok.Radius.Control, in)
	if res.Wash == toolbarcore.FilterWashNone {
		return s.Color{}, false
	}
	return toolbarFilterWashColor(tok.Surface, tok.Selection, res.Wash), true
}

// ToolbarFilterOverlay computes underline and stroke-elevation focus ring
// geometry for an inline filter toolbar item's DrawOver pass.
func ToolbarFilterOverlay(tok *theme.Tokens, in toolbarcore.FilterFaceInput, x, y, w, h float32) (underline RectMarkPlan, ring FocusOverlayPlan) {
	if tok == nil {
		return RectMarkPlan{}, FocusOverlayPlan{}
	}
	stroke := tok.Traits.StrokeElevation
	res := resolveToolbarFilter(stroke, tok.Focus, tok.Radius.Control, in)

	if res.ShowUnderline {
		mark := tok.Selection.Mark
		if res.DisabledMark {
			mark = tok.Disabled.Icon
		}
		if ux, uy, uw, uh, ur, ok := toolbarcore.FilterUnderlineGeometry(x, y, w, h); ok {
			underline = RectMarkPlan{X: ux, Y: uy, W: uw, H: uh, Radius: ur, Color: mark}
		}
	}
	if res.PaintOLEDFocus {
		e := res.OLEDFocusExpand
		if isFinitePositiveRect(x, y, w, h) && isFinite32(e) && isFinite32(res.OLEDFocusWidth) && isFinite32(res.OLEDFocusRadius) {
			bx, by, bw, bh := x-e, y-e, w+2*e, h+2*e
			if isFinitePositiveRect(bx, by, bw, bh) {
				ring = FocusOverlayPlan{
					X: bx, Y: by, W: bw, H: bh,
					Width: res.OLEDFocusWidth, Radius: res.OLEDFocusRadius,
					Ring: tok.Focus.Ring,
				}
			}
		}
	} else if stroke && !in.Disabled && in.FocusVisible {
		ringCol, haloCol := tok.PaintedFocusColors(false)
		ring = buildFocusOverlay(x, y, w, h, tok.Radius.Control, tok.Focus.Width, tok.Focus.Offset, ringCol, haloCol)
	}
	return underline, ring
}

// ToolbarOverflowTriggerAttr returns the state-dependent surface and border
// override attributes for a toolbar overflow trigger.
func ToolbarOverflowTriggerAttr(tok *theme.Tokens, open, hovered, pressed, disabled bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.Traits.StrokeElevation {
		edge := s.Transparent
		if !disabled && (open || hovered || pressed) {
			edge = tok.Border.Strong
		}
		return toolbarStateAttr(tok.Surface.Canvas, edge, s.Color{}, true, true, false, true)
	}
	if !disabled && open {
		ov := s.Background(tok.Surface.Pressed)
		return s.Of(ov, s.Hover(ov), s.Pressed(ov))
	}
	return s.Attr{}
}

// StrokeFocusRingOverlay computes painted focus ring geometry for a control
// under stroke elevation, returning an empty plan otherwise.
func StrokeFocusRingOverlay(tok *theme.Tokens, x, y, w, h, radius float32) FocusOverlayPlan {
	if tok == nil || !tok.Traits.StrokeElevation {
		return FocusOverlayPlan{}
	}
	ring, halo := tok.PaintedFocusColors(false)
	return buildFocusOverlay(x, y, w, h, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

func buildFocusOverlay(x, y, w, h, radius, width, offset float32, ring, halo s.Color) FocusOverlayPlan {
	if !isFinitePositiveRect(x, y, w, h) {
		return FocusOverlayPlan{}
	}
	if !isFinite32(radius) || radius < 0 {
		radius = 0
	}
	if !isFinite32(width) || width <= 0 {
		width = theme.BorderWidthStrong
	}
	if !isFinite32(offset) {
		offset = 0
	}
	expand := offset + width
	bx, by, bw, bh := x-expand, y-expand, w+2*expand, h+2*expand
	rad := max(float32(0), radius+expand)
	if !isFinitePositiveRect(bx, by, bw, bh) || !isFinite32(rad) {
		return FocusOverlayPlan{}
	}
	return FocusOverlayPlan{
		X:      bx,
		Y:      by,
		W:      bw,
		H:      bh,
		Width:  width,
		Radius: rad,
		Ring:   ring,
		Halo:   halo,
	}
}
