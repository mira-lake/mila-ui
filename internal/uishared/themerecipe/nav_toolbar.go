package themerecipe

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FocusRingPlan holds the native focus ring configuration for a control that
// switches between native rings and painted rings under stroke elevation.
type FocusRingPlan struct {
	// Color is the focus ring color.
	Color s.Color
	// Offset is the native focus ring offset in DIP.
	Offset float32
	// NativeRing reports whether the element's native focus ring should be enabled.
	NativeRing bool
}

// FocusRingOverlayPlan holds optional painted focus halo and ring geometry for
// controls that paint their focus ring in a draw pass under stroke elevation.
type FocusRingOverlayPlan struct {
	// HX is the halo bounding-box X coordinate in DIP.
	HX float32
	// HY is the halo bounding-box Y coordinate in DIP.
	HY float32
	// HW is the halo bounding-box width in DIP.
	HW float32
	// HH is the halo bounding-box height in DIP.
	HH float32
	// HRadius is the halo corner radius in DIP.
	HRadius float32
	// Halo is the halo stroke color.
	Halo s.Color
	// DrawHalo reports whether the outer halo stroke should be painted.
	DrawHalo bool
	// FX is the focus ring bounding-box X coordinate in DIP.
	FX float32
	// FY is the focus ring bounding-box Y coordinate in DIP.
	FY float32
	// FW is the focus ring bounding-box width in DIP.
	FW float32
	// FH is the focus ring bounding-box height in DIP.
	FH float32
	// FWidth is the focus ring stroke width in DIP.
	FWidth float32
	// FRadius is the focus ring corner radius in DIP.
	FRadius float32
	// Ring is the focus ring stroke color.
	Ring s.Color
	// DrawFocus reports whether the focus ring stroke should be painted.
	DrawFocus bool
}

// ToolbarFacePlan holds the resolved style override and badge cutout color for
// an inline toolbar button or switch.
type ToolbarFacePlan struct {
	// Override carries the background, border, text, and state layer overrides.
	Override s.Attr
	// Cutout is the resolved background color underneath corner badges.
	Cutout s.Color
}

// ToolbarOverflowRowPlan holds the resolved style attribute and semantic inks
// for a toolbar overflow menu row.
type ToolbarOverflowRowPlan struct {
	// Style is the dynamic row style bundle.
	Style s.Attr
	// Secondary is the supporting text and shortcut ink color.
	Secondary s.Color
	// Mark is the selection check mark ink color.
	Mark s.Color
	// Cutout is the badge cutout backing color.
	Cutout s.Color
}

func colorFromRGBA8(r, g, b, a uint8) s.Color {
	if r == 0 && g == 0 && b == 0 && a == 0 {
		return s.Transparent
	}
	return theme.SRGBA8(r, g, b, a)
}

func isFinite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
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

// ToolbarInlineFace resolves inline toolbar button overrides and cutout color
// using toolbarcore with theme appearance inputs populated from tok.
func ToolbarInlineFace(tok *theme.Tokens, pal toolbarcore.InlineFacePalette, in toolbarcore.InlineFaceInput) ToolbarFacePlan {
	if tok != nil {
		in.DarkMode = tok.Mode == theme.AppearanceDark
		in.StrokeElevation = tok.Traits.StrokeElevation
	}
	res := toolbarcore.ResolveInlineFace(pal, in)
	plan := ToolbarFacePlan{Cutout: colorFromRGBA8(res.Cutout.R, res.Cutout.G, res.Cutout.B, res.Cutout.A)}
	if res.IsFilter {
		return plan
	}
	var attrs [8]s.Attr
	var ovs [3]s.Attr
	na, no := 0, 0
	if res.ApplyBg {
		bg := colorFromRGBA8(res.Background.R, res.Background.G, res.Background.B, res.Background.A)
		attrs[na] = s.Background(bg)
		na++
		ovs[no] = s.Background(bg)
		no++
	}
	if res.ApplyBorder {
		border := colorFromRGBA8(res.Border.R, res.Border.G, res.Border.B, res.Border.A)
		attrs[na] = s.BorderWidth(theme.BorderWidthBase)
		na++
		attrs[na] = s.BorderColor(border)
		na++
		ovs[no] = s.BorderColor(border)
		no++
	}
	if res.ApplyText {
		text := colorFromRGBA8(res.Text.R, res.Text.G, res.Text.B, res.Text.A)
		attrs[na] = s.TextColor(text)
		na++
		ovs[no] = s.TextColor(text)
		no++
	}
	if no > 0 {
		ov := s.Of(ovs[:no]...)
		attrs[na] = s.Hover(ov)
		na++
		attrs[na] = s.Pressed(ov)
		na++
		if in.Disabled {
			attrs[na] = s.Disabled(ov)
			na++
		}
	}
	if na > 0 {
		plan.Override = s.Of(attrs[:na]...)
	}
	return plan
}

// ToolbarSwitchFace resolves inline toolbar switch style overrides and cutout
// color using toolbarcore with theme appearance inputs populated from tok.
func ToolbarSwitchFace(tok *theme.Tokens, pal toolbarcore.InlineFacePalette, in toolbarcore.SwitchFaceInput) ToolbarFacePlan {
	if tok != nil {
		in.DarkMode = tok.Mode == theme.AppearanceDark
	}
	res := toolbarcore.ResolveSwitchFace(pal, in)
	bg := colorFromRGBA8(res.Background.R, res.Background.G, res.Background.B, res.Background.A)
	fg := colorFromRGBA8(res.Text.R, res.Text.G, res.Text.B, res.Text.A)
	var attrs [8]s.Attr
	var ovs [3]s.Attr
	na, no := 0, 0
	attrs[na] = s.Background(bg)
	na++
	attrs[na] = s.TextColor(fg)
	na++
	ovs[no] = s.Background(bg)
	no++
	ovs[no] = s.TextColor(fg)
	no++
	if res.ApplyBorder {
		border := colorFromRGBA8(res.Border.R, res.Border.G, res.Border.B, res.Border.A)
		attrs[na] = s.BorderWidth(theme.BorderWidthBase)
		na++
		attrs[na] = s.BorderColor(border)
		na++
		ovs[no] = s.BorderColor(border)
		no++
	}
	ov := s.Of(ovs[:no]...)
	attrs[na] = s.Hover(ov)
	na++
	attrs[na] = s.Pressed(ov)
	na++
	attrs[na] = s.Disabled(ov)
	na++
	return ToolbarFacePlan{
		Override: s.Of(attrs[:na]...),
		Cutout:   colorFromRGBA8(res.Cutout.R, res.Cutout.G, res.Cutout.B, res.Cutout.A),
	}
}

// ToolbarOverflowRow resolves row styling and ink colors for a toolbar
// overflow menu entry using toolbarcore with theme appearance inputs from tok.
func ToolbarOverflowRow(tok *theme.Tokens, pal toolbarcore.OverflowFacePalette, in toolbarcore.OverflowFaceInput) ToolbarOverflowRowPlan {
	if tok != nil {
		in.FlatResting = tok.Traits.FlatRestingSurfaces
	}
	in.ContrastNormalText = theme.ContrastNormalText
	res := toolbarcore.ResolveOverflowFace(pal, in)
	fg := colorFromRGBA8(res.Foreground.R, res.Foreground.G, res.Foreground.B, res.Foreground.A)
	var attrs [6]s.Attr
	na := 0
	attrs[na] = s.TextColor(fg)
	na++
	ovAttr := s.TextColor(fg)
	if res.ApplyBackground {
		bg := colorFromRGBA8(res.Background.R, res.Background.G, res.Background.B, res.Background.A)
		attrs[na] = s.Background(bg)
		na++
		ovAttr = s.Of(s.TextColor(fg), s.Background(bg))
	}
	attrs[na] = s.Hover(ovAttr)
	na++
	attrs[na] = s.Pressed(ovAttr)
	na++
	attrs[na] = s.Disabled(ovAttr)
	na++
	if !in.Pressed && !res.ApplyBackground && tok != nil {
		hi := in.Highlighted && !in.Disabled
		var rest s.Attr
		if tok.Traits.StrokeElevation {
			rest = s.Shadow(s.BoxShadow{})
			if hi {
				rest = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong)
			}
		} else {
			rest = s.Background(tok.InteractiveSurface(false, hi, false))
		}
		attrs[na] = s.Pressed(rest)
		na++
	}
	return ToolbarOverflowRowPlan{
		Style:     s.Of(attrs[:na]...),
		Secondary: colorFromRGBA8(res.Secondary.R, res.Secondary.G, res.Secondary.B, res.Secondary.A),
		Mark:      colorFromRGBA8(res.Mark.R, res.Mark.G, res.Mark.B, res.Mark.A),
		Cutout:    colorFromRGBA8(res.Cutout.R, res.Cutout.G, res.Cutout.B, res.Cutout.A),
	}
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
	ov := s.Of(s.Background(bg), s.BorderColor(edge), s.TextColor(ink))
	return s.Of(
		s.Background(bg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(edge),
		s.TextColor(ink),
		s.Hover(ov),
		s.Pressed(ov),
		s.Disabled(ov),
	)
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
func ToolbarFilterWash(tok *theme.Tokens, in toolbarcore.FilterFaceInput) ColorDrawPlan {
	if tok == nil {
		return ColorDrawPlan{}
	}
	res := resolveToolbarFilter(tok.Traits.StrokeElevation, tok.Focus, tok.Radius.Control, in)
	if res.Wash == toolbarcore.FilterWashNone {
		return ColorDrawPlan{}
	}
	return ColorDrawPlan{
		Color: toolbarFilterWashColor(tok.Surface, tok.Selection, res.Wash),
		Draw:  true,
	}
}

// ToolbarFilterOverlay computes underline and stroke-elevation focus ring
// geometry for an inline filter toolbar item's DrawOver pass.
func ToolbarFilterOverlay(tok *theme.Tokens, in toolbarcore.FilterFaceInput, x, y, w, h float32) (underline RectMarkPlan, ring FocusRingOverlayPlan) {
	if tok == nil {
		return RectMarkPlan{}, FocusRingOverlayPlan{}
	}
	stroke := tok.Traits.StrokeElevation
	res := resolveToolbarFilter(stroke, tok.Focus, tok.Radius.Control, in)

	if res.ShowUnderline {
		mark := tok.Selection.Mark
		if res.DisabledMark {
			mark = tok.Disabled.Icon
		}
		if ux, uy, uw, uh, ur, ok := toolbarcore.FilterUnderlineGeometry(x, y, w, h); ok {
			underline = RectMarkPlan{X: ux, Y: uy, W: uw, H: uh, Radius: ur, Color: mark, Draw: true}
		}
	}
	if res.PaintOLEDFocus {
		e := res.OLEDFocusExpand
		bx, by, bw, bh := x-e, y-e, w+2*e, h+2*e
		if isFinite32(bx) && isFinite32(by) && isFinite32(bw) && isFinite32(bh) && bw > 0 && bh > 0 {
			ring = FocusRingOverlayPlan{
				FX: bx, FY: by, FW: bw, FH: bh,
				FWidth: res.OLEDFocusWidth, FRadius: res.OLEDFocusRadius,
				Ring: tok.Focus.Ring, DrawFocus: true,
			}
		}
	} else if stroke && !in.Disabled && in.FocusVisible {
		ringCol, haloCol := tok.PaintedFocusColors(false)
		ring = buildFocusRingOverlay(x, y, w, h, tok.Radius.Control, tok.Focus.Width, tok.Focus.Offset, ringCol, haloCol)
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
		ov := s.Of(s.Background(tok.Surface.Canvas), s.BorderColor(edge))
		return s.Of(
			s.Background(tok.Surface.Canvas),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			s.Hover(ov),
			s.Pressed(ov),
			s.Disabled(ov),
		)
	}
	if !disabled && open {
		ov := s.Background(tok.Surface.Pressed)
		return s.Of(ov, s.Hover(ov), s.Pressed(ov))
	}
	return s.Attr{}
}

// ControlFocusRing returns the native focus ring configuration for a control
// that disables its native ring under stroke elevation.
func ControlFocusRing(tok *theme.Tokens, offset float32) FocusRingPlan {
	if tok == nil {
		return FocusRingPlan{Offset: offset, NativeRing: true}
	}
	return FocusRingPlan{
		Color:      tok.Focus.Ring,
		Offset:     offset,
		NativeRing: !tok.Traits.StrokeElevation,
	}
}

// StrokeFocusRingOverlay computes painted focus ring geometry for a control
// under stroke elevation, returning an empty plan otherwise.
func StrokeFocusRingOverlay(tok *theme.Tokens, x, y, w, h, radius float32) FocusRingOverlayPlan {
	if tok == nil || !tok.Traits.StrokeElevation {
		return FocusRingOverlayPlan{}
	}
	ring, halo := tok.PaintedFocusColors(false)
	return buildFocusRingOverlay(x, y, w, h, radius, tok.Focus.Width, tok.Focus.Offset, ring, halo)
}

func buildFocusRingOverlay(x, y, w, h, radius, width, offset float32, ring, halo s.Color) FocusRingOverlayPlan {
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	expand := offset + width
	fx, fy, fw, fh := x-expand, y-expand, w+2*expand, h+2*expand
	ringRadius := max(float32(0), radius+expand)
	plan := FocusRingOverlayPlan{
		FX:        fx,
		FY:        fy,
		FW:        fw,
		FH:        fh,
		FWidth:    width,
		FRadius:   ringRadius,
		Ring:      ring,
		DrawFocus: true,
	}
	if halo.A > 0 {
		const haloWidth = float32(2)
		plan.HX = fx - haloWidth
		plan.HY = fy - haloWidth
		plan.HW = fw + 2*haloWidth
		plan.HH = fh + 2*haloWidth
		plan.HRadius = ringRadius + haloWidth
		plan.Halo = halo
		plan.DrawHalo = true
	}
	return plan
}
