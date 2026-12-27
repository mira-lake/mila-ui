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
	ready                   bool
	flatResting             bool
	strokeElevation         bool
	highContrast            bool
	canvas                  s.Color
	hover                   s.Color
	pressed                 s.Color
	selSurface              s.Color
	selHover                s.Color
	selPressed              s.Color
	selBorder               s.Color
	selText                 s.Color
	borderBase              s.Color
	focusRing               s.Color
	textPrimary             s.Color
	textSecondary           s.Color
	textMuted               s.Color
	hotMuted, selectedMuted s.Color
	disabledText            s.Color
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

	frames *oledFrames
	stamp  uint64
	row    rowRecipeColors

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

//go:noinline
func buildDisabledButtonRecipe(bg, border, ink s.Color) s.Attr {
	return s.Disabled(
		s.Background(bg),
		s.BorderColor(border),
		s.TextColor(ink),
		s.Scale(1),
	)
}

//go:noinline
func buildButtonRecipe(bg, border, ink, hoverBg, hoverBorder, pressBg, pressBorder s.Color, radius float32, disabled s.Attr) s.Attr {
	return s.Of(
		s.Background(bg),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(border),
		s.TextColor(ink),
		s.Radius(radius),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverBorder)),
		s.Pressed(s.Background(pressBg), s.BorderColor(pressBorder)),
		disabled,
	)
}

//go:noinline
func buildTextRecipe(size float32, ink s.Color) s.Attr {
	return s.Of(s.FontSize(size), s.TextColor(ink))
}

//go:noinline
func buildInteractiveRowRecipe(tok *Tokens, hoverBg, hoverEdge, pressBg, pressEdge s.Color, checked, focusVisible, disabled s.Attr) s.Attr {
	return s.Of(
		s.Background(tok.RestingSurface(s.Transparent)),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(tok.Text.Primary),
		s.Radius(tok.Radius.Control),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge)),
		checked,
		focusVisible,
		disabled,
	)
}

func buildRecipes(tok *Tokens, hotMuted, selectedMuted s.Color) Recipes {
	traits := tok.appearanceTraits()
	disabledState := buildDisabledButtonRecipe(tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text)
	quietDisabledState := buildDisabledButtonRecipe(tok.RestingSurface(s.Transparent), s.Transparent, tok.Disabled.Text)
	checkedEdge := s.Transparent
	if tok.HighContrast {
		checkedEdge = tok.SelectionOutline()
	}
	checkedRowState := s.Checked(
		s.Background(tok.Selection.Surface),
		s.BorderColor(checkedEdge),
		s.TextColor(tok.Selection.Text),
	)
	focusBorderState := s.FocusVisible(s.BorderColor(tok.Focus.Ring))
	floating := tok.FloatingStyle()
	popupPanel := floating
	if tok.HighContrast && !traits.StrokeElevation {
		popupPanel = s.Of(popupPanel, s.BorderColor(tok.Border.Control))
	}
	hotInk := s.TextColor(tok.Text.Primary)
	rowHoverEdge, rowPressEdge := tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	if tok.Mode == AppearanceBlack && !tok.HighContrast {
		rowHoverEdge, rowPressEdge = s.Transparent, s.Transparent
	}
	r := Recipes{
		Panel:         tok.PanelStyle(),
		Inset:         tok.InsetStyle(),
		Control:       tok.ControlStyle(),
		Floating:      floating,
		PopupPanel:    popupPanel,
		SurfaceCanvas: s.Background(tok.Surface.Canvas),
		SurfaceBase:   s.Background(tok.Surface.Base),
		SurfaceSubtle: s.Background(tok.Surface.Subtle),
		Disabled:      tok.DisabledStyle(),
		MenuItem: buildInteractiveRowRecipe(
			tok,
			tok.Surface.Hover, rowHoverEdge,
			tok.Surface.Pressed, rowPressEdge,
			s.Attr{},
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
			s.Focused(s.BorderColor(tok.Focus.Ring)),
			s.Invalid(s.BorderColor(tok.Focus.InvalidRing)),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
				s.PlaceholderColor(tok.Disabled.Text),
			),
		),
		TreeRow: buildInteractiveRowRecipe(
			tok,
			tok.Surface.Hover, rowHoverEdge,
			tok.Surface.Pressed, rowPressEdge,
			checkedRowState,
			focusBorderState,
			quietDisabledState,
		),
		Caption:       buildTextRecipe(tok.Typography.Caption, tok.Text.Tertiary),
		MicroCaption:  buildTextRecipe(tok.Typography.Micro, tok.Text.Tertiary),
		PrimaryLabel:  buildTextRecipe(tok.Typography.Label, tok.Text.Primary),
		DangerCaption: buildTextRecipe(tok.Typography.Caption, tok.Status.Danger.Text),
		MutedBody:     buildTextRecipe(tok.Typography.Body, tok.Text.Muted),
		MutedCaption:  buildTextRecipe(tok.Typography.Caption, tok.Text.Muted),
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
		QuietInteractive: buildQuietInteractiveRecipe(tok, checkedRowState, focusBorderState, quietDisabledState),
		row: rowRecipeColors{
			ready:           true,
			flatResting:     traits.FlatRestingSurfaces,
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
			borderBase:      tok.Border.Base,
			focusRing:       tok.Focus.Ring,
			textPrimary:     tok.Text.Primary,
			textSecondary:   tok.Text.Secondary,
			textMuted:       tok.Text.Muted,
			hotMuted:        hotMuted,
			selectedMuted:   selectedMuted,
			disabledText:    tok.Disabled.Text,
		},
	}

	if traits.StrokeElevation {
		r.frames = buildFrames(tok)
	}
	r.stamp = recipeStamp(tok)
	buildButtons(tok, &r, disabledState)
	return r
}

func buildButtons(tok *Tokens, dst *Recipes, disabledState s.Attr) {
	a := tok.Action
	radius := tok.Radius.Control

	neutralHoverBg, neutralPressBg := a.SecondaryHover, a.SecondaryPressed
	quietHoverBg, quietPressBg := a.GhostHover, a.GhostPressed
	quietHoverEdge, quietPressEdge := s.Transparent, s.Transparent
	if tok.HighContrast {
		quietHoverEdge, quietPressEdge = a.GhostBorderHover, a.GhostBorderPressed
	}

	quietDisabled := buildDisabledButtonRecipe(s.Transparent, s.Transparent, tok.Disabled.Text)
	iconTransparentDisabled := buildDisabledButtonRecipe(s.Transparent, s.Transparent, tok.Disabled.Icon)
	iconPrimaryDisabled := buildDisabledButtonRecipe(tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon)

	dst.ButtonNeutral = buildButtonRecipe(
		a.Secondary, tok.Border.Control, a.OnSecondary,
		neutralHoverBg, a.SecondaryBorderHover,
		neutralPressBg, a.SecondaryBorderPressed,
		radius, disabledState,
	)
	dst.ButtonPrimary = buildButtonRecipe(
		a.Primary, a.PrimaryBorder, a.OnPrimary,
		a.PrimaryHover, a.PrimaryBorderHover,
		a.PrimaryPressed, a.PrimaryBorderPressed,
		radius, disabledState,
	)
	dst.ButtonQuiet = buildButtonRecipe(
		s.Transparent, s.Transparent, a.OnGhost,
		quietHoverBg, quietHoverEdge,
		quietPressBg, quietPressEdge,
		radius, quietDisabled,
	)
	dst.ButtonDanger = buildButtonRecipe(
		a.DangerSurface, a.DangerBorder, a.DangerText,
		a.DangerSurfaceHover, a.DangerBorder,
		a.DangerSurfacePressed, a.DangerBorder,
		radius, disabledState,
	)
	dst.ButtonSelected = buildButtonRecipe(
		tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text,
		tok.Selection.SurfaceHover, tok.Selection.Border,
		tok.Selection.SurfacePressed, tok.Selection.Border,
		radius, disabledState,
	)
	quietSelEdge := s.Transparent
	if tok.HighContrast {
		quietSelEdge = tok.SelectionOutline()
	}
	dst.ButtonQuietSelected = buildButtonRecipe(
		tok.Selection.Surface, quietSelEdge, tok.Selection.Text,
		tok.Selection.SurfaceHover, quietSelEdge,
		tok.Selection.SurfacePressed, quietSelEdge,
		radius, quietDisabled,
	)
	dst.ButtonNeutralIconOnly = buildButtonRecipe(
		s.Transparent, s.Transparent, a.OnSecondary,
		neutralHoverBg, a.SecondaryBorderHover,
		neutralPressBg, a.SecondaryBorderPressed,
		radius, iconTransparentDisabled,
	)
	dst.ButtonPrimaryIconOnly = buildButtonRecipe(
		a.Primary, a.PrimaryBorder, a.OnPrimary,
		a.PrimaryHover, a.PrimaryBorderHover,
		a.PrimaryPressed, a.PrimaryBorderPressed,
		radius, iconPrimaryDisabled,
	)
	dst.ButtonQuietIconOnly = buildButtonRecipe(
		s.Transparent, s.Transparent, a.OnGhost,
		quietHoverBg, quietHoverEdge,
		quietPressBg, quietPressEdge,
		radius, iconTransparentDisabled,
	)
	dst.ButtonDangerIconOnly = buildButtonRecipe(
		s.Transparent, s.Transparent, a.DangerText,
		a.DangerSurfaceHover, a.DangerBorder,
		a.DangerSurfacePressed, a.DangerBorder,
		radius, iconTransparentDisabled,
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
		edge = tok.Border.Floating
		if edge.A == 0 {
			edge = tok.OLEDFrameBorder(tok.oledFloatingFrameState())
		}
	case tok.HighContrast || tok.Mode == AppearanceDark:
		edge = tok.Border.Base
	}
	shadow := tok.Shadow.Modal.Attr()
	if traits.SuppressShadows {
		shadow = s.Shadow(s.BoxShadow{})
	} else if tok.Border.TopHighlight.A > 0 {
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
		edge := tok.Border.Floating
		if edge.A == 0 {
			edge = tok.OLEDFrameBorder(tok.oledFloatingFrameState())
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

func buildQuietInteractiveRecipe(tok *Tokens, checkedRowState, focusBorderState, quietDisabledState s.Attr) s.Attr {
	hoverBg, pressBg := tok.Surface.Hover, tok.Surface.Pressed
	hoverEdge, pressEdge := s.Transparent, s.Transparent
	if tok.HighContrast {
		hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	}
	return buildInteractiveRowRecipe(
		tok,
		hoverBg, hoverEdge,
		pressBg, pressEdge,
		checkedRowState,
		focusBorderState,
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
		case c.highContrast:
			edge = c.selBorder
		}
		muted := c.selectedMuted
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
		fill = c.hover
	}
	edge := s.Transparent
	switch {
	case focused:
		edge = c.focusRing
	case c.strokeElevation && c.highContrast && (hovered || pressed):
		edge = c.borderBase
	}
	muted := c.textMuted
	if hovered || pressed {
		muted = c.hotMuted
	}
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
