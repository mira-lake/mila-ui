package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type CheckedPlan struct {
	Fill, Ink, Edge, Hover, Pressed s.Color
	Weight                          s.Attr
}

func CheckedToggle(tok *theme.Tokens, busy bool) CheckedPlan {
	if tok == nil {
		return CheckedPlan{}
	}
	face := CheckedPlan{Fill: tok.Selection.Surface, Ink: tok.Selection.Text, Edge: tok.Selection.Border}
	if tok.Traits.StrokeElevation {
		face.Ink, face.Edge, face.Weight = tok.Text.Primary, tok.Text.Primary, s.FontWeight(s.Semibold)
	}
	if busy {
		face.Hover, face.Pressed = face.Fill, face.Fill
		return face
	}
	face.Hover, face.Pressed = tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
	return face
}

// Only symbolic ink needs native resolution. Keep concrete wide-gamut colors intact.
type toggleResolver func(s.Color) s.Color

func (resolve toggleResolver) ink(col s.Color) s.Color {
	if resolve != nil && col.Themed() {
		return resolve(col)
	}
	return col
}

func ToggleFill(tok *theme.Tokens, native *ui.Theme) s.Color {
	if tok == nil {
		return s.Color{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	fill := tok.Selection.Surface
	if tok.Mode == theme.AppearanceLight {
		fill = tok.Selection.SurfacePressed
	}
	return theme.Composite(resolve.ink(fill), resolve.ink(tok.Surface.Base))
}

func ToggleFeedback(tok *theme.Tokens, native *ui.Theme, activeFill s.Color, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	if tok.Traits.StrokeElevation {
		return resolve.ink(tok.InteractiveSurface(true, hovered, pressed))
	}
	if pressed {
		return theme.Composite(resolve.ink(tok.Selection.SurfaceHover), activeFill)
	}
	if hovered {
		return theme.Composite(resolve.ink(tok.Selection.Surface), activeFill)
	}
	return activeFill
}

type ToggleLabelPlan struct {
	Ink          s.Color
	Hover, Focus s.Attr
}

func ToggleLabel(tok *theme.Tokens, activeFill s.Color, on, iconOnly bool) ToggleLabelPlan {
	if tok == nil {
		return ToggleLabelPlan{}
	}
	strokeElevation := tok.Traits.StrokeElevation
	light := tok.Mode == theme.AppearanceLight
	trackBg := tok.Surface.Inset

	activeInkFits := func() bool {
		var resolve toggleResolver
		if tok.Native != nil {
			resolve = tok.Native.Resolve
		}
		candidate := resolve.ink(tok.Action.InlineHover)
		if theme.ContrastRatio(candidate, activeFill) < theme.ContrastNormalText {
			return false
		}
		if iconOnly {
			return true
		}
		var hoverFill, pressFill s.Color
		if strokeElevation {
			hoverFill = resolve.ink(tok.InteractiveSurface(true, true, false))
			pressFill = resolve.ink(tok.InteractiveSurface(true, false, true))
		} else {
			hoverFill = theme.Composite(resolve.ink(tok.Selection.Surface), activeFill)
			pressFill = theme.Composite(resolve.ink(tok.Selection.SurfaceHover), activeFill)
		}
		return theme.ContrastRatio(candidate, hoverFill) >= theme.ContrastNormalText && theme.ContrastRatio(candidate, pressFill) >= theme.ContrastNormalText
	}
	ink := tok.Text.Muted
	if on {
		ink = tok.Text.Primary
		if light && !tok.HighContrast && activeInkFits() {
			ink = tok.Action.InlineHover
		}
	}

	var hoverAttr, focusVisAttr s.Attr
	if !on {
		highlightInk := tok.Text.Primary
		if strokeElevation {
			highlightInk = tok.Text.Secondary
			hoverAttr = s.Hover(s.TextColor(highlightInk))
		} else if light {
			hoverBg := tok.Surface.Canvas
			if hoverBg == trackBg {
				hoverBg = tok.Surface.Raised
			}
			hoverAttr = s.Hover(s.Background(hoverBg), s.TextColor(highlightInk))
		} else {
			hoverAttr = s.Hover(s.Background(tok.Action.GhostHover), s.TextColor(highlightInk))
		}
		focusVisAttr = s.FocusVisible(s.TextColor(highlightInk))
	} else {
		hoverAttr = s.Hover(s.Background(s.Transparent))
	}

	return ToggleLabelPlan{ink, hoverAttr, focusVisAttr}
}

type CapsulePlan struct {
	Fill, Edge s.Color
}

func ToggleCapsule(tok *theme.Tokens, native *ui.Theme, activeFill s.Color, disabled bool) CapsulePlan {
	if tok == nil {
		return CapsulePlan{}
	}
	strokeElevation := tok.Traits.StrokeElevation
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	activeEdge := resolve.ink(tok.Selection.Border)
	if strokeElevation {
		activeEdge = resolve.ink(tok.Text.Primary)
	}
	if disabled {
		activeFill, activeEdge = resolve.ink(tok.Disabled.Border), resolve.ink(tok.Disabled.Border)
		if strokeElevation {
			activeFill, activeEdge = resolve.ink(tok.Disabled.Surface), resolve.ink(tok.Disabled.Icon)
		}
	}

	return CapsulePlan{activeFill, activeEdge}
}

func ToggleHoverEdge(tok *theme.Tokens, on bool) EdgePlan {
	if tok == nil {
		return EdgePlan{}
	}
	if tok.Traits.StrokeElevation && !on {
		return EdgePlan{theme.BorderWidthBase, tok.Action.GhostBorderHover}
	}
	return EdgePlan{}
}

type ToggleFocusPlan struct {
	Color           s.Color
	Width, BarWidth float32
}

func ToggleFocus(tok *theme.Tokens, native *ui.Theme, focusBackdrop s.Color, on, joinedRun bool, width float32) ToggleFocusPlan {
	if tok == nil {
		return ToggleFocusPlan{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	focusColor := resolve.ink(tok.Focus.Ring)
	textPrimary := resolve.ink(tok.Text.Primary)
	if on && theme.ContrastRatio(focusColor, focusBackdrop) < theme.ContrastNonText &&
		theme.ContrastRatio(textPrimary, focusBackdrop) >= theme.ContrastNonText {
		focusColor = textPrimary
	}
	focusWidth := tok.Focus.Width
	if !isFinite32(focusWidth) || focusWidth <= 0 {
		focusWidth = theme.BorderWidthStrong
	}

	if !isFinite32(width) {
		width = 0
	}
	plan := ToggleFocusPlan{Color: focusColor, Width: focusWidth}
	if joinedRun && !tok.Traits.StrokeElevation {
		plan.BarWidth = max(float32(12), min(width-12, 24))
	}
	return plan
}
