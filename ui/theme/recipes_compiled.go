package theme

import (
	"hash/maphash"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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
	// MenuItem shows the active background while focus is within the item.
	// A press overrides that background. Visible focus adds only a border.
	MenuItem s.Attr
	// InputSurface styles an input with hover, focus, invalid and disabled states.
	// For child focus, the outer container must track focus within its subtree
	// and suppress the hover border while focused. The caller controls whether
	// to show the invalid border when disabled, independently of error semantics.
	InputSurface s.Attr
	// TreeRow styles an unselected tree row.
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

	frames *frameRecipes
	stamp  uint64
	row    rowRecipeColors

	// Dialog is the precompiled modal dialog surface bundle (overlay fill,
	// panel corners, appearance-aware border, modal shadow, and dark top rim).
	Dialog s.Attr
	// FloatingOpaque is the precompiled opaque floating card/popover bundle
	// using Surface.OverlayOpaque without backdrop blur.
	FloatingOpaque s.Attr
	// QuietInteractive styles an unselected quiet control.
	QuietInteractive s.Attr
}

var adaptiveColorSeed = maphash.MakeSeed()

// RGBA alone loses palette references, adaptive pairs, and extended colors.
//
//go:noinline
func stampRecipeColor(h uint64, c s.Color) uint64 {
	const prime = 1099511628211
	v := uint64(c.R) | uint64(c.G)<<8 | uint64(c.B)<<16 | uint64(c.A)<<24 | uint64(c.Token())<<32
	if c.IsSet() {
		v |= 1 << 40
	}
	h = (h ^ v) * prime
	if _, _, ok := c.Pair(); ok {
		// LightDark interns immutable pairs. Hash their identity without
		// expanding shared subtrees once per path.
		return (h ^ maphash.Comparable(adaptiveColorSeed, c)) * prime
	}
	if r, g, b, ok := c.Wide(); ok {
		for _, channel := range [...]float32{r, g, b} {
			h = (h ^ uint64(math.Float32bits(channel))) * prime
		}
	}
	return h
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
	for _, v := range [...]float32{
		tok.Typography.Caption, tok.Typography.Micro, tok.Typography.Label, tok.Typography.Body,
		tok.Radius.Control, tok.Radius.Card, tok.Radius.Panel, tok.Focus.Width, tok.Focus.CompactWidth,
	} {
		mix(uint64(math.Float32bits(v)))
	}
	for _, color := range [...]s.Color{
		tok.Text.Primary, tok.Text.Secondary, tok.Text.Tertiary, tok.Text.Muted, tok.Text.OnInverse,
		tok.Status.Danger.Text,
		tok.Disabled.Text, tok.Disabled.Icon, tok.Disabled.Surface, tok.Disabled.Border,
		tok.Selection.TextSurface, tok.Selection.Surface, tok.Selection.SurfaceHover,
		tok.Selection.SurfacePressed, tok.Selection.Border, tok.Selection.Text,
		tok.Selection.Outline,
		tok.Surface.Card, tok.Surface.Canvas, tok.Surface.Base, tok.Surface.Subtle,
		tok.Surface.Inset, tok.Surface.Raised, tok.Surface.Hover, tok.Surface.Pressed,
		tok.Surface.Overlay, tok.Surface.OverlayOpaque, tok.Surface.Inverse,
		tok.Border.Base, tok.Border.Subtle, tok.Border.Hairline, tok.Border.Control,
		tok.Border.Strong, tok.Border.Floating, tok.Border.Frame, tok.Border.FrameHover,
		tok.Border.FrameFocus, tok.Border.TopHighlight,
		tok.Action.Primary, tok.Action.PrimaryHover, tok.Action.PrimaryPressed,
		tok.Action.PrimaryBorder, tok.Action.PrimaryBorderHover, tok.Action.PrimaryBorderPressed,
		tok.Action.OnPrimary, tok.Action.Secondary, tok.Action.SecondaryHover,
		tok.Action.SecondaryPressed, tok.Action.SecondaryBorder, tok.Action.SecondaryBorderHover,
		tok.Action.SecondaryBorderPressed, tok.Action.OnSecondary, tok.Action.GhostHover,
		tok.Action.GhostPressed, tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed,
		tok.Action.OnGhost, tok.Action.DangerSurface, tok.Action.DangerSurfaceHover,
		tok.Action.DangerSurfacePressed, tok.Action.DangerBorder, tok.Action.DangerText,
		tok.Focus.Ring, tok.Focus.InvalidRing,
	} {
		h = stampRecipeColor(h, color)
	}
	for _, sh := range [...]ShadowSpec{
		tok.Shadow.Subtle, tok.Shadow.Card, tok.Shadow.Floating, tok.Shadow.Modal, tok.Shadow.LightSubtle,
	} {
		for _, v := range [...]float32{sh.X, sh.Y, sh.Blur, sh.Spread} {
			mix(uint64(math.Float32bits(v)))
		}
		h = stampRecipeColor(h, sh.Color)
	}
	mix(uint64(tok.PanelMaterial) + 16)
	// Live roles use raw traits, which can differ from derived traits
	// after Mode or HighContrast changes on a copied snapshot.
	effective, raw := tok.appearanceTraits(), tok.Traits
	var flags uint64
	for i, on := range [...]bool{
		tok.HighContrast, tok.ReduceTransparency, tok.Mode == AppearanceDark, tok.Mode == AppearanceBlack,
		effective.FlatRestingSurfaces, effective.StrongBorders, effective.StrokeElevation,
		effective.OpaqueFloating, effective.SuppressShadows, effective.FocusHalo,
		raw.FlatRestingSurfaces, raw.StrongBorders, raw.StrokeElevation,
		raw.OpaqueFloating, raw.SuppressShadows, raw.FocusHalo,
	} {
		if on {
			flags |= 1 << i
		}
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
func buildButtonRecipe(bg, border, ink, hoverBg, hoverBorder, pressBg, pressBorder s.Color, radius float32, states s.Attr) s.Attr {
	return s.Of(
		s.Background(bg),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(border),
		s.TextColor(ink),
		s.Radius(radius),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverBorder)),
		s.Pressed(s.Background(pressBg), s.BorderColor(pressBorder)),
		states,
	)
}

//go:noinline
func buildTextRecipe(size float32, ink s.Color) s.Attr {
	return s.Of(s.FontSize(size), s.TextColor(ink))
}

func buildRecipes(tok *Tokens, hotMuted, selectedMuted s.Color) Recipes {
	traits := tok.appearanceTraits()
	disabledState := buildDisabledButtonRecipe(tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text)
	rest := tok.restingSurface(s.Transparent)
	quietDisabledState := buildDisabledButtonRecipe(rest, s.Transparent, tok.Disabled.Text)
	rowStates := s.Of(s.FocusVisible(s.BorderColor(tok.Focus.Ring)), quietDisabledState)
	quietHoverEdge, quietPressEdge := s.Transparent, s.Transparent
	if tok.HighContrast {
		quietHoverEdge, quietPressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	}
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
	treeRow := buildButtonRecipe(rest, s.Transparent, tok.Text.Primary,
		tok.Surface.Hover, rowHoverEdge, tok.Surface.Pressed, rowPressEdge, tok.Radius.Control, rowStates)
	menuHover := tok.MenuRowSurface(false, true, false)
	menuRow := buildButtonRecipe(rest, s.Transparent, tok.Text.Primary,
		menuHover, rowHoverEdge, tok.MenuRowSurface(false, true, true), rowPressEdge, tok.Radius.Control, rowStates)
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
		MenuItem:      s.Of(menuRow, s.FocusWithin(s.Background(menuHover))),
		InputSurface: s.Of(
			s.Background(tok.FieldSurface()),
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
		TreeRow: treeRow,
		QuietInteractive: buildButtonRecipe(rest, s.Transparent, tok.Text.Primary,
			tok.Surface.Hover, quietHoverEdge, tok.Surface.Pressed, quietPressEdge, tok.Radius.Control, rowStates),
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
		MutedAction:    s.Of(s.TextColor(tok.Text.Muted), s.Hover(hotInk), s.FocusVisible(hotInk)),
		CompactBare:    compactControl(tok, false, false),
		CompactFramed:  compactControl(tok, true, false),
		CompactActive:  compactControl(tok, false, true),
		Dialog:         buildDialogRecipe(tok),
		FloatingOpaque: buildFloatingOpaqueRecipe(tok),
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

	r.frames = buildFrames(tok)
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
	if !uimath.FinitePositive(focusWidth) {
		focusWidth = BorderWidthBase
		if tok.Focus.Width > BorderWidthStrong && uimath.FinitePositive(tok.Focus.Width) {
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
