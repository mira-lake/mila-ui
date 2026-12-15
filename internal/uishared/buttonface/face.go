package buttonface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects an action's visual emphasis without changing its behavior.
type Variant int

const (
	// Neutral is a normal bordered action.
	Neutral Variant = iota
	// Primary identifies the main action in an area.
	Primary
	// Quiet is a low-emphasis action. Hover and press reveal its boundary.
	Quiet
	// Danger is a destructive action, identified by text as well as color.
	Danger
)

// Size selects a fixed height, icon size, and proportional content spacing.
type Size = theme.ControlSize

const (
	// Medium is the standard 36 DIP control.
	Medium Size = theme.ControlMedium
	// Small is the compact 28 DIP control for pointer-driven dense interfaces.
	Small Size = theme.ControlSmall
	// Large is the 44 DIP control for touch and spacious surfaces.
	Large Size = theme.ControlLarge
	// Compact is the 24 DIP high-density control for inline chips, popovers, and row tools.
	Compact Size = theme.ControlCompact
	// Mini is the 20 DIP micro control for embedded clear buttons, pill tags, and tight utility bars.
	Mini Size = theme.ControlMini
)

// Style configures a native button's face and busy availability.
type Style struct {
	Variant   Variant
	Size      Size
	IconOnly  bool
	Pill      bool
	Selected  prop.Bool
	Busy      prop.Bool
	NoTabStop bool
}

// StyleOpts configures internal button styling hooks shared across button controls.
type StyleOpts struct {
	Tokens          ui.Reader[*theme.Tokens]
	Reduced         ui.Reader[bool]
	VariantRead     func() Variant
	Locked          prop.Bool
	TabStop         prop.Bool
	ApplySize       bool
	NoPressScale    bool
	SkipBusyControl bool
	SkipFocusRing   bool
	ExtraBusyKeys   []ui.Key
	ForcePressed    ui.Reader[bool]
	OverrideFace    func(tok *theme.Tokens, v Variant, selected, busy, reduced bool) (s.Attr, bool)
	RadiusAttr      func(tok *theme.Tokens) s.Attr
	BorderWidthAttr func(tok *theme.Tokens) s.Attr
}

// ActionFace holds the resolved semantic background, ink, and border colors
// for an action button face state.
type ActionFace struct {
	Background s.Color
	Ink        s.Color
	Border     s.Color
}

var pressTransition = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: 0.12}},
	Pose:      true,
}

// PressTransition returns the shared spring pose transition for button presses.
func PressTransition() *ui.Transition {
	return pressTransition
}

// SizeSpacing returns the horizontal padding and internal content gap for sz.
func SizeSpacing(sz Size, tok *theme.Tokens) (padding, gap float32) {
	switch sz {
	case Mini:
		return paintutil.NativeSpace(tok, 1.25), paintutil.NativeSpace(tok, 0.75)
	case Compact:
		return paintutil.NativeSpace(tok, 1.5), paintutil.NativeSpace(tok, 1)
	case Small:
		return paintutil.NativeSpace(tok, 2), paintutil.NativeSpace(tok, 1)
	case Large:
		return paintutil.NativeSpace(tok, 4), paintutil.NativeSpace(tok, 2)
	default:
		return paintutil.NativeSpace(tok, 3), paintutil.NativeSpace(tok, 1.5)
	}
}

// Radius returns the corner radius for a button with style o under tok.
func Radius(tok *theme.Tokens, o Style) float32 {
	if o.Pill {
		return tok.Radius.Pill
	}
	if o.Size == Compact || o.Size == Mini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

// FontSize returns the label font size for a button with style o under tok.
func FontSize(tok *theme.Tokens, o Style) float32 {
	if o.Size == Compact || o.Size == Mini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

// MixResolved resolves a and b against theme t before mixing by factor f.
func MixResolved(t *ui.Theme, a, b s.Color, f float32) s.Color {
	return paintutil.Color(t, a).Mix(paintutil.Color(t, b), f)
}

// StyleButton applies shared button appearance, sizing, focus ring, and busy
// lockout styling onto b without touching its native Disabled binding.
func StyleButton(b ui.Element, o Style, cfg StyleOpts) ui.Element {
	if !b.Valid() {
		return b
	}
	b.DimDisabled(false)

	tabStop := cfg.TabStop
	if o.NoTabStop {
		tabStop = prop.False
		b.TabStop(false)
	}
	if !cfg.SkipBusyControl {
		mount.BindLockout(b, cfg.Locked, o.Busy, tabStop, cfg.ExtraBusyKeys...)
	}

	if o.Selected != nil {
		b.Checked(o.Selected)
	}

	tokens := cfg.Tokens
	if readers.IsNil(tokens) {
		tokens = paintutil.ObserveTheme(b)
	}
	reduced := cfg.Reduced
	if readers.IsNil(reduced) {
		reduced = motion.Reduced()
	}

	if !cfg.SkipFocusRing {
		paintutil.BindFocusRing(b, tokens, nil)
	}

	if cfg.ApplySize && o.IconOnly {
		h := o.Size.Height()
		b.Style(s.Width(h), s.Height(h), s.Padding(0), s.Gap(0))
	}
	b.Style(s.FontWeight(s.Medium))

	forcePressed := cfg.ForcePressed
	hasForcePressed := !IsNilBoolReader(forcePressed)

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		variant := o.Variant
		if cfg.VariantRead != nil {
			variant = cfg.VariantRead()
		}
		selected := prop.ReadBool(o.Selected)
		busy := prop.ReadBool(o.Busy)
		red := reduced.Get()
		forcedPress := hasForcePressed && forcePressed.Get() && !busy

		var sizeAttr s.Attr
		if cfg.ApplySize && !o.IconOnly {
			pad, gap := SizeSpacing(o.Size, tok)
			sizeAttr = s.Of(s.Height(o.Size.Height()), s.Padding(0, pad), s.Gap(gap))
		}

		radiusAttr := s.Radius(Radius(tok, o))
		if cfg.RadiusAttr != nil {
			radiusAttr = cfg.RadiusAttr(tok)
		}

		var faceAttr s.Attr
		if cfg.OverrideFace != nil {
			if ov, ok := cfg.OverrideFace(tok, variant, selected, busy, red); ok {
				faceAttr = ov
			}
		}
		if faceAttr == (s.Attr{}) {
			faceAttr = BuildFaceAttr(tok, o, variant, selected, busy, red, cfg.NoPressScale, forcedPress)
		}

		var borderWAttr s.Attr
		if cfg.BorderWidthAttr != nil {
			borderWAttr = cfg.BorderWidthAttr(tok)
		}

		return s.Of(
			sizeAttr,
			s.FontSize(FontSize(tok, o)),
			faceAttr,
			radiusAttr,
			borderWAttr,
		)
	}))

	return b
}

func buttonRecipe(tok *theme.Tokens, variant Variant, selected, iconOnly bool) s.Attr {
	if tok == nil || !tok.Recipes.ValidFor(tok) {
		return s.Attr{}
	}
	if selected && variant != Primary && variant != Danger {
		base := tok.Recipes.ButtonSelected
		if variant == Quiet {
			base = tok.Recipes.ButtonQuietSelected
		}
		if iconOnly {
			return s.Of(base, s.Disabled(
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Disabled.Icon),
				s.Scale(1),
			))
		}
		return base
	}
	if iconOnly {
		switch variant {
		case Primary:
			return tok.Recipes.ButtonPrimaryIconOnly
		case Quiet:
			return tok.Recipes.ButtonQuietIconOnly
		case Danger:
			return tok.Recipes.ButtonDangerIconOnly
		default:
			return tok.Recipes.ButtonNeutralIconOnly
		}
	}
	switch variant {
	case Primary:
		return tok.Recipes.ButtonPrimary
	case Quiet:
		return tok.Recipes.ButtonQuiet
	case Danger:
		return tok.Recipes.ButtonDanger
	default:
		return tok.Recipes.ButtonNeutral
	}
}

// BuildFaceAttr builds the complete resting, hover, pressed, and disabled
// surface attributes for an action button under tok.
func BuildFaceAttr(tok *theme.Tokens, o Style, variant Variant, selected, busy, reduced, noPressScale, forcePressed bool) s.Attr {
	if recipe := buttonRecipe(tok, variant, selected, o.IconOnly); recipe != (s.Attr{}) {
		if busy {
			return s.Of(recipe, s.Hover(), s.Pressed())
		}
		if forcePressed {
			press := ResolveActionFace(tok, variant, o.IconOnly, selected, false, false, true)
			base := s.Of(
				recipe,
				s.Background(press.Background),
				s.BorderColor(press.Border),
				s.TextColor(press.Ink),
				s.Hover(),
				s.Pressed(),
			)
			if !reduced && !noPressScale {
				return s.Of(base, s.Pressed(s.Scale(0.975)), ui.Animate(pressTransition))
			}
			return base
		}
		if !reduced && !noPressScale {
			return s.Of(recipe, s.Pressed(s.Scale(0.975)), ui.Animate(pressTransition))
		}
		return recipe
	}

	rest := ResolveActionFace(tok, variant, o.IconOnly, selected, false, false, forcePressed)
	hover := ResolveActionFace(tok, variant, o.IconOnly, selected, false, true, forcePressed)
	press := ResolveActionFace(tok, variant, o.IconOnly, selected, false, false, true)
	dis := ResolveActionFace(tok, variant, o.IconOnly, selected, true, false, false)

	disabledState := s.Disabled(
		s.Background(dis.Background),
		s.BorderColor(dis.Border),
		s.TextColor(dis.Ink),
		s.Scale(1),
	)

	if busy {
		return s.Of(
			s.Background(rest.Background),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(rest.Border),
			s.TextColor(rest.Ink),
			s.Hover(s.Background(rest.Background), s.BorderColor(rest.Border)),
			s.Pressed(s.Background(rest.Background), s.BorderColor(rest.Border), s.Scale(1)),
			disabledState,
		)
	}

	pressAttr := s.Pressed(s.Background(press.Background), s.BorderColor(press.Border))
	var animAttr s.Attr
	if !reduced && !noPressScale {
		pressAttr = s.Pressed(s.Background(press.Background), s.BorderColor(press.Border), s.Scale(0.975))
		animAttr = ui.Animate(pressTransition)
	}

	return s.Of(
		s.Background(rest.Background),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(rest.Border),
		s.TextColor(rest.Ink),
		s.Hover(s.Background(hover.Background), s.BorderColor(hover.Border)),
		pressAttr,
		animAttr,
		disabledState,
	)
}

// DisabledFaceAttr builds the static disabled surface attributes for a button face.
func DisabledFaceAttr(tok *theme.Tokens, variant Variant, iconOnly bool) s.Attr {
	dis := ResolveActionFace(tok, variant, iconOnly, false, true, false, false)
	return s.Of(
		s.Background(dis.Background),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(dis.Border),
		s.TextColor(dis.Ink),
		s.Scale(1),
	)
}

// DisabledFaceOverride returns a StyleOpts.OverrideFace callback that always
// renders the disabled face for the button's variant.
func DisabledFaceOverride(iconOnly bool) func(tok *theme.Tokens, v Variant, selected, busy, reduced bool) (s.Attr, bool) {
	return func(tok *theme.Tokens, v Variant, _, _, _ bool) (s.Attr, bool) {
		return DisabledFaceAttr(tok, v, iconOnly), true
	}
}

// ResolveActionFace computes the semantic background, ink, and border tokens
// for an action button state across variants, OLED Black, and High Contrast.
func ResolveActionFace(tok *theme.Tokens, variant Variant, iconOnly, selected, unavailable, hovered, pressed bool) ActionFace {
	a := tok.Action
	bg, ink, edge := a.Secondary, a.OnSecondary, tok.Border.Control
	hover, press := a.SecondaryHover, a.SecondaryPressed
	hoverEdge, pressEdge := a.SecondaryBorderHover, a.SecondaryBorderPressed
	switch variant {
	case Primary:
		bg, ink, edge = a.Primary, a.OnPrimary, a.PrimaryBorder
		hover, press = a.PrimaryHover, a.PrimaryPressed
		hoverEdge, pressEdge = a.PrimaryBorderHover, a.PrimaryBorderPressed
	case Quiet:
		bg, ink, edge = s.Transparent, a.OnGhost, s.Transparent
		hover, press = a.GhostHover, a.GhostPressed
		hoverEdge, pressEdge = s.Transparent, s.Transparent
		if tok.Traits.StrongBorders {
			hoverEdge, pressEdge = a.GhostBorderHover, a.GhostBorderPressed
		}
	case Danger:
		bg, ink, edge = a.DangerSurface, a.DangerText, a.DangerBorder
		hover, press = a.DangerSurfaceHover, a.DangerSurfacePressed
		hoverEdge, pressEdge = edge, edge
	}
	selectedFace := selected && !unavailable && variant != Primary && variant != Danger
	if selectedFace {
		bg, ink = tok.Selection.Surface, tok.Selection.Text
		hover, press = tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
		if variant == Neutral || tok.Traits.StrongBorders {
			edge, hoverEdge, pressEdge = tok.Selection.Border, tok.Selection.Border, tok.Selection.Border
		} else {
			edge, hoverEdge, pressEdge = s.Transparent, s.Transparent, s.Transparent
		}
	} else {
		if tok.Traits.FlatRestingSurfaces && variant != Primary && variant != Danger {
			hover, press = tok.Surface.Canvas, tok.Surface.Canvas
		}
		if iconOnly && variant != Primary {
			bg, edge = s.Transparent, s.Transparent
		}
	}
	switch {
	case unavailable:
		bg, ink, edge = tok.Disabled.Surface, tok.Disabled.Text, tok.Disabled.Border
		if variant == Quiet || iconOnly && variant != Primary {
			bg, edge = s.Transparent, s.Transparent
		}
		if iconOnly {
			ink = tok.Disabled.Icon
		}
	case pressed:
		bg, edge = press, pressEdge
	case hovered:
		bg, edge = hover, hoverEdge
	}
	return ActionFace{Background: bg, Ink: ink, Border: edge}
}
