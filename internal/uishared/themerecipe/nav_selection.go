package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RectMarkPlan holds the geometry, ink, and corner radius for a rectangular
// indicator bar painted in a draw pass. W <= 0 omits the bar.
type RectMarkPlan struct {
	X, Y, W, H, Radius float32
	Color              s.Color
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
	if disabled {
		face := s.Of(s.Background(tok.Disabled.Surface), s.TextColor(tok.Disabled.Text), s.BorderColor(tok.Disabled.Border))
		return s.Of(face, s.Hover(face), s.Pressed(face))
	}
	fill, ink, edge := tok.Action.Primary, tok.Action.OnPrimary, tok.Selection.Border
	hover, press := tok.Action.PrimaryHover, tok.Action.PrimaryPressed
	if willCreate {
		fill, ink, edge = tok.Status.Info.Fill, tok.Status.Info.OnFill, tok.Status.Info.Border
		hover, press = tok.Status.Info.FillHover, tok.Status.Info.FillPressed
	}
	if flat {
		canvas, text := tok.Surface.Canvas, tok.Text.Primary
		return s.Of(
			s.Background(canvas), s.TextColor(text), s.BorderColor(edge),
			s.Hover(s.Background(canvas), s.TextColor(text), s.BorderColor(tok.Border.Strong)),
			s.Pressed(s.Background(canvas), s.TextColor(text), s.BorderColor(text)),
		)
	}
	return s.Of(
		s.Background(fill), s.TextColor(ink), s.BorderColor(fill),
		s.Hover(s.Background(hover), s.TextColor(ink), s.BorderColor(hover)),
		s.Pressed(s.Background(press), s.TextColor(ink), s.BorderColor(press)),
	)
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
	accent s.Color,
	flush, inset, hovered, disabled bool,
) (edge s.Color, markInset float32) {
	if tok == nil || !tok.Traits.StrokeElevation {
		return s.Color{}, 0
	}
	rawEdge := selection.Border
	if accent.IsSet() {
		ra := accent
		if tok.Native != nil && ra.Themed() {
			ra = tok.Native.Resolve(ra)
		}
		if ra.SRGB().A != 0 {
			trayBg := tok.Surface.Canvas
			if !flush {
				trayFill := tok.Surface.Subtle
				if inset {
					trayFill = tok.Surface.Inset
				}
				tf, tc := trayFill, tok.Surface.Canvas
				if tok.Native != nil {
					if tf.Themed() {
						tf = tok.Native.Resolve(tf)
					}
					if tc.Themed() {
						tc = tok.Native.Resolve(tc)
					}
				}
				trayBg = theme.Composite(tf, tc)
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
			rawEdge = FitInk(rb, rbg, theme.ContrastNonText+0.05, rm)
		}
	}
	if native != nil && rawEdge.Themed() {
		rawEdge = native.Resolve(rawEdge)
	}
	return rawEdge, 2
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
