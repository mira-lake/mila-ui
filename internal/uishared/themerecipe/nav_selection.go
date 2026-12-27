package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RectMarkPlan holds the geometry, ink, corner radius, and draw guard for a
// single rectangular indicator bar painted in a draw pass.
type RectMarkPlan struct {
	// X is the left edge of the indicator bar in DIP.
	X float32
	// Y is the top edge of the indicator bar in DIP.
	Y float32
	// W is the width of the indicator bar in DIP.
	W float32
	// H is the height of the indicator bar in DIP.
	H float32
	// Radius is the corner radius of the indicator bar in DIP.
	Radius float32
	// Color is the unresolved or resolved fill color for the indicator bar.
	Color s.Color
	// Draw reports whether the indicator bar should be painted.
	Draw bool
}

// ColorDrawPlan holds a single paint color and draw guard.
type ColorDrawPlan struct {
	// Color is the ink or fill color to paint when Draw is true.
	Color s.Color
	// Draw reports whether the color should be painted.
	Draw bool
}

// FlatSelectedRowOverlayPlan holds the resolved border ink and selection-mark
// inline inset for a flat selected row overlay.
type FlatSelectedRowOverlayPlan struct {
	// Edge is the resolved perimeter stroke color, or zero when omitted.
	Edge s.Color
	// MarkInset is the inline-start inset of the selection mark in DIP.
	MarkInset float32
}

// SelectableRowAttr returns the interactive fill, border, and hover attributes
// for a selectable path or choice row.
func SelectableRowAttr(tok *theme.Tokens, active, pressed, disabled bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if disabled {
		return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent))
	}
	if tok.Traits.StrokeElevation {
		edge, hoverEdge := s.Transparent, tok.Border.Strong
		if active {
			edge, hoverEdge = tok.Selection.Border, tok.Selection.Border
		}
		if pressed {
			edge, hoverEdge = tok.Text.Primary, tok.Text.Primary
		}
		return s.Of(
			s.Background(tok.Surface.Canvas),
			s.BorderColor(edge),
			s.Hover(s.BorderColor(hoverEdge)),
		)
	}
	return s.Of(
		tok.InteractiveStyle(active, false, pressed),
		s.Hover(tok.InteractiveStyle(active, true, pressed)),
	)
}

// PathRowSelectionMark returns the leading selection mark geometry for a
// selectable path row under stroke elevation.
func PathRowSelectionMark(tok *theme.Tokens, x, y, w, h float32, rtl bool) RectMarkPlan {
	if tok == nil || !tok.Traits.StrokeElevation || w <= 0 || h <= 0 {
		return RectMarkPlan{}
	}
	col := tok.Selection.Mark
	if col.A == 0 {
		return RectMarkPlan{}
	}
	const (
		barW   float32 = 3
		insetX float32 = 3
		rad    float32 = 1.5
	)
	insetY := float32(5)
	if h <= 2*insetY {
		insetY = h * 0.22
	}
	mx := x + insetX
	if rtl {
		mx = x + w - insetX - barW
	}
	left, right := max(x, mx), min(x+w, mx+barW)
	if right <= left {
		return RectMarkPlan{}
	}
	return RectMarkPlan{
		X:      left,
		Y:      y + insetY,
		W:      right - left,
		H:      h - 2*insetY,
		Radius: min(rad, (right-left)/2),
		Color:  col,
		Draw:   true,
	}
}

// ConfirmActionStyle returns the confirm action override attributes for create
// actions or flat resting surfaces, and an empty attribute otherwise.
func ConfirmActionStyle(tok *theme.Tokens, willCreate, disabled bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	flat := tok.Traits.FlatRestingSurfaces
	if !willCreate && !flat {
		return s.Of()
	}
	restFill, restInk, restEdge := confirmActionFace(tok.Surface, tok.Border, tok.Text, tok.Action, tok.Selection, tok.Status.Info, tok.Disabled, willCreate, disabled, flat, false, false)
	hoverFill, hoverInk, hoverEdge := confirmActionFace(tok.Surface, tok.Border, tok.Text, tok.Action, tok.Selection, tok.Status.Info, tok.Disabled, willCreate, disabled, flat, true, false)
	pressFill, pressInk, pressEdge := confirmActionFace(tok.Surface, tok.Border, tok.Text, tok.Action, tok.Selection, tok.Status.Info, tok.Disabled, willCreate, disabled, flat, true, true)
	return s.Of(
		s.Background(restFill), s.TextColor(restInk), s.BorderColor(restEdge),
		s.Hover(s.Background(hoverFill), s.TextColor(hoverInk), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(pressFill), s.TextColor(pressInk), s.BorderColor(pressEdge)),
	)
}

func confirmActionFace(
	surf theme.SurfaceTokens,
	border theme.BorderTokens,
	text theme.TextTokens,
	action theme.ActionTokens,
	sel theme.SelectionTokens,
	info theme.Tone,
	dis theme.DisabledTokens,
	willCreate, disabled, flat, hovered, pressed bool,
) (fill, ink, edge s.Color) {
	if disabled {
		return dis.Surface, dis.Text, dis.Border
	}
	fill, ink, edge = action.Primary, action.OnPrimary, sel.Border
	hover, press := action.PrimaryHover, action.PrimaryPressed
	if willCreate {
		fill, ink, edge = info.Fill, info.OnFill, info.Border
		hover, press = info.FillHover, info.FillPressed
	}
	if flat {
		outEdge := edge
		if pressed {
			outEdge = text.Primary
		} else if hovered {
			outEdge = border.Strong
		}
		return surf.Canvas, text.Primary, outEdge
	}
	switch {
	case pressed:
		fill = press
	case hovered:
		fill = hover
	}
	return fill, ink, fill
}

// StrokeSelectionOutline returns the selection border ink and draw guard for
// chips or choices that paint a selection outline only under stroke elevation.
func StrokeSelectionOutline(tok *theme.Tokens) ColorDrawPlan {
	if tok == nil || !tok.Traits.StrokeElevation {
		return ColorDrawPlan{}
	}
	return ColorDrawPlan{Color: tok.Selection.Border, Draw: true}
}

// StrokeControlRadius returns a Control corner-radius attribute under stroke
// elevation, and an empty attribute otherwise.
func StrokeControlRadius(tok *theme.Tokens) s.Attr {
	if tok != nil && tok.Traits.StrokeElevation {
		return s.Radius(tok.Radius.Control)
	}
	return s.Attr{}
}

// FlatSelectedRowOverlay returns the resolved perimeter border ink and leading
// selection-mark inset for a selected flat reorderable row.
func FlatSelectedRowOverlay(
	tok *theme.Tokens,
	native *ui.Theme,
	selection theme.SelectionTokens,
	accent, trayBg s.Color,
	hovered, disabled bool,
) FlatSelectedRowOverlayPlan {
	if tok == nil || !tok.Traits.StrokeElevation {
		return FlatSelectedRowOverlayPlan{}
	}
	fill := selection.Surface
	if hovered && !disabled {
		fill = selection.SurfaceHover
	}
	rf, rt := fill, trayBg
	if native != nil {
		if rf.Themed() {
			rf = native.Resolve(rf)
		}
		if rt.Themed() {
			rt = native.Resolve(rt)
		}
	}
	bg := theme.Composite(rf, rt)
	rawEdge := selection.Border
	if accent.IsSet() {
		ra := accent
		if tok.Native != nil && ra.Themed() {
			ra = tok.Native.Resolve(ra)
		}
		if ra.SRGB().A != 0 {
			rb, rbg, rm := selection.Border, bg, selection.Mark
			if tok.Native != nil {
				if rb.Themed() {
					rb = tok.Native.Resolve(rb)
				}
				if rbg.Themed() {
					rbg = tok.Native.Resolve(rbg)
				}
				if rm.Themed() {
					rm = tok.Native.Resolve(rm)
				}
			}
			rawEdge = fitInk(rb, rbg, theme.ContrastNonText+0.05, rm)
		}
	}
	if native != nil && rawEdge.Themed() {
		rawEdge = native.Resolve(rawEdge)
	}
	return FlatSelectedRowOverlayPlan{Edge: rawEdge, MarkInset: 2}
}

// GripRestingFill returns the resting fill color for a drag grip button.
func GripRestingFill(tok *theme.Tokens, flatSurface bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Mode != theme.AppearanceLight && !flatSurface {
		return tok.Surface.Inset
	}
	return s.Transparent
}

func fitInk(preferred, backdrop s.Color, minContrast float64, fallback s.Color) s.Color {
	passes := func(c s.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
	if passes(preferred) {
		return preferred
	}
	pole := theme.ContrastPole(backdrop)
	if !passes(pole) {
		return pole
	}
	preferred = theme.WithAlpha8(preferred, 255)
	if passes(preferred) {
		return preferred
	}
	end := pole
	luminance := theme.RelativeLuminance(backdrop)
	if fallback.A == 255 && passes(fallback) &&
		(theme.RelativeLuminance(pole) > luminance) == (theme.RelativeLuminance(fallback) > luminance) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := preferred.Mix(end, mid); passes(candidate) {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}
