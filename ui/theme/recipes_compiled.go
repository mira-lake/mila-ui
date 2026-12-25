package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
)

const readingHeadingBaseline float32 = 14

// ReadingHeadingRatios defines the H1 through H6 heading size multipliers
// relative to the 14-DIP reading body baseline shared across reading surfaces.
var ReadingHeadingRatios = [6]float32{
	2,
	22 / readingHeadingBaseline,
	18 / readingHeadingBaseline,
	16 / readingHeadingBaseline,
	1,
	1,
}

// RowSurface holds resolved interactive row paint colors for one state sample.
type RowSurface struct {
	// Fill is the row background fill color for the sampled interaction state.
	Fill s.Color
	// Border is the row perimeter stroke color for the sampled interaction state.
	Border s.Color
	// Ink is the primary label foreground color on Fill.
	Ink s.Color
	// MutedInk is the contrast-checked supporting text color on Fill.
	MutedInk s.Color
}

type rowRecipeColors struct {
	ready           bool
	flatResting     bool
	strongBorders   bool
	strokeElevation bool
	highContrast    bool
	canvas          s.Color
	hover           s.Color
	pressed         s.Color
	selSurface      s.Color
	selHover        s.Color
	selPressed      s.Color
	selBorder       s.Color
	selText         s.Color
	borderSubtle    s.Color
	borderBase      s.Color
	focusRing       s.Color
	textPrimary     s.Color
	textSecondary   s.Color
	textMuted       s.Color
	disabledText    s.Color
}

// Recipes holds precompiled style bundles built once per immutable Tokens
// snapshot. Returning a recipe from theme.Style lets MyGo intern one style ID
// across matching elements and handle hover, press, focus-visible, checked,
// invalid, and disabled states with zero reactive bindings.
type Recipes struct {
	// Panel is the precompiled container bundle matching Tokens.PanelStyle.
	Panel s.Attr
	// Inset is the precompiled recessed cavity bundle matching Tokens.InsetStyle.
	Inset s.Attr
	// Control is the precompiled bordered control frame bundle matching Tokens.ControlStyle.
	Control s.Attr
	// Floating is the precompiled elevated overlay bundle matching Tokens.FloatingStyle.
	Floating s.Attr
	// PopupPanel is the precompiled popup container bundle with high-contrast control border promotion.
	PopupPanel s.Attr
	// SurfaceCanvas applies Surface.Canvas as an element background.
	SurfaceCanvas s.Attr
	// SurfaceBase applies Surface.Base as an element background.
	SurfaceBase s.Attr
	// SurfaceSubtle applies Surface.Subtle as an element background.
	SurfaceSubtle s.Attr
	// Disabled is the precompiled unavailable-state bundle matching Tokens.DisabledStyle.
	Disabled s.Attr
	// ButtonNeutral is the precompiled secondary button bundle with hover, press, and disabled states.
	ButtonNeutral s.Attr
	// ButtonPrimary is the precompiled primary button bundle with hover, press, and disabled states.
	ButtonPrimary s.Attr
	// ButtonQuiet is the precompiled ghost button bundle with transparent rest and hover, press, and disabled states.
	ButtonQuiet s.Attr
	// ButtonDanger is the precompiled quiet destructive button bundle with hover, press, and disabled states.
	ButtonDanger s.Attr
	// ButtonSelected is the precompiled bordered selected-button bundle with hover, press, and disabled states.
	ButtonSelected s.Attr
	// ButtonQuietSelected is the precompiled quiet selected-button bundle using SelectionOutline for borders.
	ButtonQuietSelected s.Attr
	// ButtonNeutralIconOnly is the precompiled transparent-rest neutral icon-button bundle with hover, press, and disabled states.
	ButtonNeutralIconOnly s.Attr
	// ButtonPrimaryIconOnly is the precompiled filled primary icon-button bundle with hover, press, and disabled states.
	ButtonPrimaryIconOnly s.Attr
	// ButtonQuietIconOnly is the precompiled ghost icon-button bundle with hover, press, and disabled states.
	ButtonQuietIconOnly s.Attr
	// ButtonDangerIconOnly is the precompiled transparent-rest destructive icon-button bundle with hover, press, and disabled states.
	ButtonDangerIconOnly s.Attr
	// MenuItem is the precompiled interactive menu-item row bundle with hover, press, focus-visible, and disabled states.
	MenuItem s.Attr
	// InputSurface is the precompiled text-input surface bundle covering hover, focus-within, invalid, and disabled states.
	InputSurface s.Attr
	// TreeRow is the precompiled interactive tree-row bundle covering hover, press, checked selection, focus-visible, and disabled states.
	TreeRow s.Attr
	// Caption sets Typography.Caption font size with Text.Tertiary ink.
	Caption s.Attr
	// MicroCaption sets Typography.Micro font size with Text.Tertiary ink.
	MicroCaption s.Attr
	// PrimaryLabel sets Typography.Label font size with Text.Primary ink.
	PrimaryLabel s.Attr
	// DangerCaption sets Typography.Caption font size with Status.Danger.Text ink.
	DangerCaption s.Attr
	// MutedBody sets Typography.Body font size with Text.Muted ink.
	MutedBody s.Attr
	// MutedCaption sets Typography.Caption font size with Text.Muted ink.
	MutedCaption s.Attr
	// LabelTip is the precompiled inverse floating label tooltip bundle.
	LabelTip s.Attr
	// EditorInk configures text, placeholder, caret, selection, and disabled ink roles for text editors.
	EditorInk s.Attr
	// MutedAction styles quiet action text with Text.Muted at rest and Text.Primary on hover and focus-visible.
	MutedAction s.Attr
	// CompactBare is the precompiled unframed compact control bundle for dense toolbars and strips.
	CompactBare s.Attr
	// CompactFramed is the precompiled resting-bordered compact control bundle for dense toolbars and strips; border strokes apply only when Traits.StrokeElevation is enabled.
	CompactFramed s.Attr
	// CompactActive is the precompiled active/selected compact control bundle; Selection.Border strokes apply only when Traits.StrokeElevation is enabled.
	CompactActive s.Attr

	stamp uint64
	row   rowRecipeColors

	// Dialog is the precompiled modal dialog surface bundle (overlay fill,
	// panel corners, appearance-aware border, modal shadow, and dark top rim).
	Dialog s.Attr
	// FloatingOpaque is the precompiled opaque floating card/popover bundle
	// using Surface.OverlayOpaque without backdrop blur.
	FloatingOpaque s.Attr
	// QuietInteractive is the precompiled quiet interactive control bundle with
	// resting transparency/flat canvas, hover, press, checked, focus-visible,
	// and disabled states.
	QuietInteractive s.Attr
}

func recipeStamp(tok *Tokens) uint64 {
	if tok == nil {
		return 0
	}
	var h uint64 = 14695981039346656037
	mix := func(v uint64) {
		h ^= v
		h *= 1099511628211
	}
	mixF := func(f float32) { mix(uint64(math.Float32bits(f))) }
	mixC := func(c s.Color) {
		mix(uint64(c.R) | uint64(c.G)<<8 | uint64(c.B)<<16 | uint64(c.A)<<24)
	}
	mixSh := func(sh ShadowSpec) {
		mixF(sh.X)
		mixF(sh.Y)
		mixF(sh.Blur)
		mixF(sh.Spread)
		mixC(sh.Color)
	}
	mixF(tok.Typography.Caption)
	mixF(tok.Typography.Micro)
	mixF(tok.Typography.Label)
	mixF(tok.Typography.Body)
	mixF(tok.Radius.Control)
	mixF(tok.Radius.Card)
	mixF(tok.Radius.Panel)
	mixC(tok.Text.Primary)
	mixC(tok.Text.Secondary)
	mixC(tok.Text.Tertiary)
	mixC(tok.Text.Muted)
	mixC(tok.Text.OnInverse)
	mixC(tok.Status.Danger.Text)
	mixC(tok.Disabled.Text)
	mixC(tok.Disabled.Icon)
	mixC(tok.Disabled.Surface)
	mixC(tok.Disabled.Border)
	mixC(tok.Selection.TextSurface)
	mixC(tok.Selection.Surface)
	mixC(tok.Selection.SurfaceHover)
	mixC(tok.Selection.SurfacePressed)
	mixC(tok.Selection.Border)
	mixC(tok.Selection.Text)
	mixC(tok.Selection.Outline)
	mixC(tok.Surface.Canvas)
	mixC(tok.Surface.Base)
	mixC(tok.Surface.Subtle)
	mixC(tok.Surface.Inset)
	mixC(tok.Surface.Raised)
	mixC(tok.Surface.Hover)
	mixC(tok.Surface.Pressed)
	mixC(tok.Surface.Overlay)
	mixC(tok.Surface.OverlayOpaque)
	mixC(tok.Surface.Inverse)
	mixC(tok.Border.Base)
	mixC(tok.Border.Subtle)
	mixC(tok.Border.Hairline)
	mixC(tok.Border.Control)
	mixC(tok.Border.Strong)
	mixC(tok.Border.Floating)
	mixC(tok.Border.Frame)
	mixC(tok.Border.TopHighlight)
	mixC(tok.Action.Primary)
	mixC(tok.Action.PrimaryHover)
	mixC(tok.Action.PrimaryPressed)
	mixC(tok.Action.PrimaryBorder)
	mixC(tok.Action.PrimaryBorderHover)
	mixC(tok.Action.PrimaryBorderPressed)
	mixC(tok.Action.OnPrimary)
	mixC(tok.Action.Secondary)
	mixC(tok.Action.SecondaryHover)
	mixC(tok.Action.SecondaryPressed)
	mixC(tok.Action.SecondaryBorder)
	mixC(tok.Action.SecondaryBorderHover)
	mixC(tok.Action.SecondaryBorderPressed)
	mixC(tok.Action.OnSecondary)
	mixC(tok.Action.GhostHover)
	mixC(tok.Action.GhostPressed)
	mixC(tok.Action.GhostBorderHover)
	mixC(tok.Action.GhostBorderPressed)
	mixC(tok.Action.OnGhost)
	mixC(tok.Action.DangerSurface)
	mixC(tok.Action.DangerSurfaceHover)
	mixC(tok.Action.DangerSurfacePressed)
	mixC(tok.Action.DangerBorder)
	mixC(tok.Action.DangerText)
	mixC(tok.Focus.Ring)
	mixC(tok.Focus.InvalidRing)
	mixF(tok.Focus.Width)
	mixF(tok.Focus.CompactWidth)
	mixSh(tok.Shadow.Subtle)
	mixSh(tok.Shadow.Card)
	mixSh(tok.Shadow.Floating)
	mixSh(tok.Shadow.Modal)
	mixSh(tok.Shadow.LightSubtle)
	mix(uint64(tok.PanelMaterial) + 16)
	traits := tok.appearanceTraits()
	var flags uint64
	if tok.HighContrast {
		flags |= 1 << 0
	}
	if tok.ReduceTransparency {
		flags |= 1 << 1
	}
	if traits.FlatRestingSurfaces {
		flags |= 1 << 2
	}
	if traits.StrongBorders {
		flags |= 1 << 3
	}
	if traits.StrokeElevation {
		flags |= 1 << 4
	}
	if traits.OpaqueFloating {
		flags |= 1 << 5
	}
	if traits.SuppressShadows {
		flags |= 1 << 8
	}
	switch tok.Mode {
	case AppearanceDark:
		flags |= 1 << 6
	case AppearanceBlack:
		flags |= 1 << 7
	}
	mix(flags)
	return h | 1
}

// ValidFor reports whether r was compiled for tok's current visual tokens,
// returning false for zero-value or manually mutated Tokens copies.
func (r *Recipes) ValidFor(tok *Tokens) bool {
	return r != nil && r.stamp != 0 && tok != nil && r.stamp == recipeStamp(tok)
}

func buildRecipes(tok *Tokens) Recipes {
	traits := tok.appearanceTraits()
	disabledState := s.Disabled(
		s.Background(tok.Disabled.Surface),
		s.BorderColor(tok.Disabled.Border),
		s.TextColor(tok.Disabled.Text),
		s.Scale(1),
	)
	quietDisabledState := s.Disabled(
		s.Background(tok.RestingSurface(s.Transparent)),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Disabled.Text),
		s.Scale(1),
	)
	popupPanel := tok.FloatingStyle()
	if tok.HighContrast && !traits.StrokeElevation {
		popupPanel = s.Of(popupPanel, s.BorderColor(tok.Border.Control))
	}
	hotInk := s.TextColor(tok.Text.Primary)
	r := Recipes{
		Panel:         tok.PanelStyle(),
		Inset:         tok.InsetStyle(),
		Control:       tok.ControlStyle(),
		Floating:      tok.FloatingStyle(),
		PopupPanel:    popupPanel,
		SurfaceCanvas: s.Background(tok.Surface.Canvas),
		SurfaceBase:   s.Background(tok.Surface.Base),
		SurfaceSubtle: s.Background(tok.Surface.Subtle),
		Disabled:      tok.DisabledStyle(),
		MenuItem: s.Of(
			s.Background(tok.RestingSurface(s.Transparent)),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Text.Primary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Action.GhostBorderHover)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Action.GhostBorderPressed)),
			s.FocusVisible(s.Background(tok.Surface.Hover), s.BorderColor(tok.Focus.Ring)),
			quietDisabledState,
		),
		InputSurface: s.Of(
			s.Background(tok.Surface.Inset),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(tok.Border.Control),
			s.TextColor(tok.Text.Primary),
			s.PlaceholderColor(tok.Text.Muted),
			s.CaretColor(tok.Text.Primary),
			s.SelectionColor(tok.Selection.TextSurface),
			s.Radius(tok.Radius.Control),
			s.Hover(s.BorderColor(tok.Border.Strong)),
			s.FocusWithin(s.BorderColor(tok.Focus.Ring)),
			s.Invalid(s.BorderColor(tok.Focus.InvalidRing)),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
				s.PlaceholderColor(tok.Disabled.Text),
			),
		),
		TreeRow: s.Of(
			s.Background(tok.RestingSurface(s.Transparent)),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Text.Primary),
			s.Radius(tok.Radius.Control),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Action.GhostBorderHover)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Action.GhostBorderPressed)),
			s.Checked(
				s.Background(tok.Selection.Surface),
				s.BorderColor(tok.SelectionOutline()),
				s.TextColor(tok.Selection.Text),
			),
			s.FocusVisible(s.BorderColor(tok.Focus.Ring)),
			quietDisabledState,
		),
		Caption:       s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary)),
		MicroCaption:  s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary)),
		PrimaryLabel:  s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary)),
		DangerCaption: s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text)),
		MutedBody:     s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted)),
		MutedCaption:  s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted)),
		LabelTip:      buildLabelTipRecipe(tok),
		EditorInk: s.Of(
			s.TextColor(tok.Text.Primary),
			s.PlaceholderColor(tok.Text.Muted),
			s.CaretColor(tok.Text.Primary),
			s.SelectionColor(tok.Selection.TextSurface),
			s.Disabled(
				s.TextColor(tok.Disabled.Text),
				s.PlaceholderColor(tok.Disabled.Text),
			),
		),
		MutedAction:      s.Of(s.TextColor(tok.Text.Muted), s.Hover(hotInk), s.FocusVisible(hotInk)),
		CompactBare:      compactControl(tok, false, false),
		CompactFramed:    compactControl(tok, true, false),
		CompactActive:    compactControl(tok, false, true),
		Dialog:           buildDialogRecipe(tok),
		FloatingOpaque:   buildFloatingOpaqueRecipe(tok),
		QuietInteractive: buildQuietInteractiveRecipe(tok, quietDisabledState),
		row: rowRecipeColors{
			ready:           true,
			flatResting:     traits.FlatRestingSurfaces,
			strongBorders:   traits.StrongBorders,
			strokeElevation: traits.StrokeElevation,
			highContrast:    tok.HighContrast,
			canvas:          tok.Surface.Canvas,
			hover:           tok.Surface.Hover,
			pressed:         tok.Surface.Pressed,
			selSurface:      tok.Selection.Surface,
			selHover:        tok.Selection.SurfaceHover,
			selPressed:      tok.Selection.SurfacePressed,
			selBorder:       tok.Selection.Border,
			selText:         tok.Selection.Text,
			borderSubtle:    tok.Border.Subtle,
			borderBase:      tok.Border.Base,
			focusRing:       tok.Focus.Ring,
			textPrimary:     tok.Text.Primary,
			textSecondary:   tok.Text.Secondary,
			textMuted:       tok.Text.Muted,
			disabledText:    tok.Disabled.Text,
		},
	}
	r.stamp = recipeStamp(tok)
	buildButtons(tok, &r, disabledState)
	return r
}

func buildButtons(tok *Tokens, dst *Recipes, disabledState s.Attr) {
	a := tok.Action
	traits := tok.appearanceTraits()

	neutralHoverBg, neutralPressBg := a.SecondaryHover, a.SecondaryPressed
	quietHoverBg, quietPressBg := a.GhostHover, a.GhostPressed
	if traits.FlatRestingSurfaces {
		neutralHoverBg, neutralPressBg = tok.Surface.Canvas, tok.Surface.Canvas
		quietHoverBg, quietPressBg = tok.Surface.Canvas, tok.Surface.Canvas
	}
	quietHoverEdge, quietPressEdge := s.Transparent, s.Transparent
	if traits.StrongBorders {
		quietHoverEdge, quietPressEdge = a.GhostBorderHover, a.GhostBorderPressed
	}

	quietDisabled := s.Disabled(
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Disabled.Text),
		s.Scale(1),
	)
	iconTransparentDisabled := s.Disabled(
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Disabled.Icon),
		s.Scale(1),
	)
	iconPrimaryDisabled := s.Disabled(
		s.Background(tok.Disabled.Surface),
		s.BorderColor(tok.Disabled.Border),
		s.TextColor(tok.Disabled.Icon),
		s.Scale(1),
	)

	dst.ButtonNeutral = s.Of(
		s.Background(a.Secondary),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Border.Control),
		s.TextColor(a.OnSecondary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(neutralHoverBg), s.BorderColor(a.SecondaryBorderHover)),
		s.Pressed(s.Background(neutralPressBg), s.BorderColor(a.SecondaryBorderPressed)),
		disabledState,
	)
	dst.ButtonPrimary = s.Of(
		s.Background(a.Primary),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(a.PrimaryBorder),
		s.TextColor(a.OnPrimary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(a.PrimaryHover), s.BorderColor(a.PrimaryBorderHover)),
		s.Pressed(s.Background(a.PrimaryPressed), s.BorderColor(a.PrimaryBorderPressed)),
		disabledState,
	)
	dst.ButtonQuiet = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(a.OnGhost),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(quietHoverBg), s.BorderColor(quietHoverEdge)),
		s.Pressed(s.Background(quietPressBg), s.BorderColor(quietPressEdge)),
		quietDisabled,
	)
	dst.ButtonDanger = s.Of(
		s.Background(a.DangerSurface),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(a.DangerBorder),
		s.TextColor(a.DangerText),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(a.DangerSurfaceHover), s.BorderColor(a.DangerBorder)),
		s.Pressed(s.Background(a.DangerSurfacePressed), s.BorderColor(a.DangerBorder)),
		disabledState,
	)
	dst.ButtonSelected = s.Of(
		s.Background(tok.Selection.Surface),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Selection.Border),
		s.TextColor(tok.Selection.Text),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(tok.Selection.SurfaceHover), s.BorderColor(tok.Selection.Border)),
		s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border)),
		disabledState,
	)
	quietSelEdge := tok.SelectionOutline()
	dst.ButtonQuietSelected = s.Of(
		s.Background(tok.Selection.Surface),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(quietSelEdge),
		s.TextColor(tok.Selection.Text),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(tok.Selection.SurfaceHover), s.BorderColor(quietSelEdge)),
		s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(quietSelEdge)),
		quietDisabled,
	)
	dst.ButtonNeutralIconOnly = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(a.OnSecondary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(neutralHoverBg), s.BorderColor(a.SecondaryBorderHover)),
		s.Pressed(s.Background(neutralPressBg), s.BorderColor(a.SecondaryBorderPressed)),
		iconTransparentDisabled,
	)
	dst.ButtonPrimaryIconOnly = s.Of(
		s.Background(a.Primary),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(a.PrimaryBorder),
		s.TextColor(a.OnPrimary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(a.PrimaryHover), s.BorderColor(a.PrimaryBorderHover)),
		s.Pressed(s.Background(a.PrimaryPressed), s.BorderColor(a.PrimaryBorderPressed)),
		iconPrimaryDisabled,
	)
	dst.ButtonQuietIconOnly = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(a.OnGhost),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(quietHoverBg), s.BorderColor(quietHoverEdge)),
		s.Pressed(s.Background(quietPressBg), s.BorderColor(quietPressEdge)),
		iconTransparentDisabled,
	)
	dst.ButtonDangerIconOnly = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(a.DangerText),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(a.DangerSurfaceHover), s.BorderColor(a.DangerBorder)),
		s.Pressed(s.Background(a.DangerSurfacePressed), s.BorderColor(a.DangerBorder)),
		iconTransparentDisabled,
	)
}

func buildLabelTipRecipe(tok *Tokens) s.Attr {
	border := s.Attr{}
	if ContrastRatio(tok.Surface.Inverse, tok.Surface.Canvas) < ContrastNonText {
		border = s.Of(s.BorderWidth(BorderWidthBase), s.BorderColor(tok.Border.Floating))
	}
	return s.Of(
		s.Background(tok.Surface.Inverse),
		s.TextColor(tok.Text.OnInverse),
		tok.Shadow.Card.Attr(),
		border,
		s.MaxWidth(320),
		s.PaddingY(5),
		s.PaddingX(8),
		s.Radius(tok.Radius.Control),
		s.FontSize(tok.Typography.Label),
	)
}

func compactControl(tok *Tokens, framed, active bool) s.Attr {
	traits := tok.appearanceTraits()
	var base, edge s.Attr
	if traits.FlatRestingSurfaces {
		face := s.Background(tok.Surface.Canvas)
		base = s.Of(face, s.Hover(face), s.Pressed(face), s.Focused(face), s.FocusVisible(face))
	}
	if !traits.StrokeElevation {
		return base
	}
	if framed {
		edge = InsideStrokeStyle(BorderWidthBase, tok.Border.Control)
	}
	if active {
		edge = InsideStrokeStyle(BorderWidthBase, tok.Selection.Border)
	} else {
		hot := InsideStrokeStyle(BorderWidthBase, tok.Border.Strong)
		edge = s.Of(edge, s.Hover(hot), s.Focused(hot), s.Pressed(hot))
	}
	focusWidth := tok.Focus.CompactWidth
	if focusWidth <= 0 {
		focusWidth = BorderWidthBase
		if tok.Focus.Width > BorderWidthStrong {
			focusWidth = tok.Focus.Width
		}
	}
	return s.Of(base, edge, s.BorderColor(s.Transparent), s.FocusVisible(InsideStrokeStyle(focusWidth, tok.Focus.Ring)))
}

func buildDialogRecipe(tok *Tokens) s.Attr {
	traits := tok.appearanceTraits()
	edge := tok.Border.Floating
	switch {
	case traits.StrokeElevation:
		edge = tok.Border.Frame
		if edge.A == 0 {
			edge = tok.OLEDFrameBorder(OLEDFrameRest)
		}
	case tok.HighContrast || tok.Mode == AppearanceDark:
		edge = tok.Border.Base
	}
	shadow := tok.Shadow.Modal.Attr()
	if tok.Border.TopHighlight.A > 0 && !traits.SuppressShadows {
		shadow = s.Shadow(
			s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: tok.Border.TopHighlight, Inset: true},
			tok.Shadow.Modal.BoxShadow(),
		)
	}
	return s.Of(
		s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(edge),
		s.Radius(tok.Radius.Panel),
		shadow,
	)
}

func buildFloatingOpaqueRecipe(tok *Tokens) s.Attr {
	bg := tok.Surface.OverlayOpaque
	if bg.A == 0 {
		bg = WithAlpha8(tok.Surface.Overlay, 255)
	}
	if tok.appearanceTraits().StrokeElevation {
		edge := tok.Border.Frame
		if edge.A == 0 {
			edge = tok.OLEDFrameBorder(OLEDFrameRest)
		}
		return s.Of(
			s.Background(bg),
			s.BorderWidth(BorderWidthBase),
			s.BorderColor(edge),
			s.Radius(tok.Radius.Panel),
			s.Shadow(s.BoxShadow{}),
		)
	}
	return s.Of(
		s.Background(bg),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(tok.Border.Floating),
		s.Radius(tok.Radius.Panel),
		tok.FloatingElevationStyle(),
	)
}

func buildQuietInteractiveRecipe(tok *Tokens, quietDisabledState s.Attr) s.Attr {
	traits := tok.appearanceTraits()
	hoverBg, pressBg := tok.Surface.Hover, tok.Surface.Pressed
	if traits.FlatRestingSurfaces {
		hoverBg, pressBg = tok.Surface.Canvas, tok.Surface.Canvas
	}
	hoverEdge, pressEdge := s.Transparent, s.Transparent
	if traits.StrongBorders {
		hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	}
	return s.Of(
		s.Background(tok.RestingSurface(s.Transparent)),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Text.Primary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge)),
		s.Checked(
			s.Background(tok.Selection.Surface),
			s.BorderColor(tok.SelectionOutline()),
			s.TextColor(tok.Selection.Text),
		),
		s.FocusVisible(s.BorderColor(tok.Focus.Ring)),
		quietDisabledState,
	)
}

// CompactControlStyle returns the compact control recipe matching framed and
// active, reusing the precompiled Recipes.CompactBare, CompactFramed, or
// CompactActive bundle whenever tok.Recipes is valid for tok.
func (tok *Tokens) CompactControlStyle(framed, active bool) s.Attr {
	if tok == nil {
		tok = fallbackTokensPtr
	}
	if tok.Recipes.ValidFor(tok) {
		switch {
		case active:
			return tok.Recipes.CompactActive
		case framed:
			return tok.Recipes.CompactFramed
		default:
			return tok.Recipes.CompactBare
		}
	}
	return compactControl(tok, framed, active)
}

// SeparatorInk returns the divider line color for panels and footers,
// promoting Hairline to Base under StrongBorders or highContrast.
func (tok Tokens) SeparatorInk(highContrast bool) s.Color {
	if tok.appearanceTraits().StrongBorders || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Hairline
}

// QuietBorder returns the quiet perimeter border color for decorative chrome,
// promoting Subtle to Base under StrongBorders or highContrast.
func (tok Tokens) QuietBorder(highContrast bool) s.Color {
	if tok.appearanceTraits().StrongBorders || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

// SelectableRow resolves fill, perimeter border, primary ink, and supporting
// muted ink for an interactive list, tree, or command-palette row.
func (r *Recipes) SelectableRow(selected, hovered, pressed, focused, disabled bool) RowSurface {
	var c rowRecipeColors
	if r != nil {
		c = r.row
	}
	if !c.ready {
		c = fallbackTokens.Recipes.row
	}
	restFill := s.Transparent
	if c.flatResting {
		restFill = c.canvas
	}
	if disabled {
		return RowSurface{
			Fill:     restFill,
			Border:   s.Transparent,
			Ink:      c.disabledText,
			MutedInk: c.disabledText,
		}
	}
	if selected {
		fill := c.selSurface
		switch {
		case pressed:
			fill = c.selPressed
		case hovered:
			fill = c.selHover
		}
		edge := s.Transparent
		switch {
		case focused:
			edge = c.focusRing
		case c.strongBorders || c.strokeElevation:
			edge = c.selBorder
		}
		muted := c.textMuted
		if c.flatResting || c.highContrast {
			muted = c.selText
		}
		return RowSurface{
			Fill:     fill,
			Border:   edge,
			Ink:      c.selText,
			MutedInk: muted,
		}
	}
	fill := restFill
	switch {
	case pressed:
		fill = c.pressed
	case hovered:
		if c.flatResting {
			fill = c.canvas
		} else {
			fill = c.hover
		}
	}
	edge := s.Transparent
	switch {
	case focused:
		edge = c.focusRing
	case c.strokeElevation && (hovered || pressed):
		if c.highContrast {
			edge = c.borderBase
		} else {
			edge = c.borderSubtle
		}
	}
	muted := c.textMuted
	if hovered && c.flatResting {
		muted = c.textSecondary
	}
	return RowSurface{
		Fill:     fill,
		Border:   edge,
		Ink:      c.textPrimary,
		MutedInk: muted,
	}
}
