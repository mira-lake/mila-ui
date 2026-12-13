package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects an action's visual emphasis, without changing its behavior.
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

// Size selects a fixed height, icon size and proportional content spacing.
type Size = theme.ControlSize

const (
	// Medium is the standard 36 DIP control.
	Medium Size = theme.ControlMedium
	// Small is the compact 28 DIP control for pointer driven dense interfaces.
	Small Size = theme.ControlSmall
	// Large is the 44 DIP control for touch and spacious surfaces.
	Large Size = theme.ControlLarge
	// Compact is the 24 DIP high-density control for inline chips, popovers, and row tools.
	Compact Size = theme.ControlCompact
	// Mini is the 20 DIP micro control for embedded clear buttons, pill tags, and tight utility bars.
	Mini Size = theme.ControlMini
)

var buttonPressTransition = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: 0.12}},
	Pose:      true,
}

func sizeSpacing(sz Size, tok *theme.Tokens) (padding, gap float32) {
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

func buttonRadius(tok *theme.Tokens, o Style) float32 {
	if o.Pill {
		return tok.Radius.Pill
	}
	if o.Size == Compact || o.Size == Mini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

func buttonFontSize(tok *theme.Tokens, o Style) float32 {
	if o.Size == Compact || o.Size == Mini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

// Style configures a native button's face and busy availability.
// Busy preserves the label and geometry, blocks activation, and exposes the
// accessibility busy state without dimming an otherwise enabled button.
// Disable buttons using native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Style struct {
	Variant  Variant
	Size     Size
	IconOnly bool
	// Pill rounds the button corners to a full capsule (or circle when IconOnly).
	Pill bool
	// Selected marks a persistent destination or active-filter action.
	// When non-nil, it sets native checked semantics and applies selection
	// styling for Neutral and Quiet variants while leaving Primary and Danger
	// intact. A nil Selected leaves native Toggle or Radio checked state intact.
	Selected prop.Bool
	// Busy reflects host-owned in-flight work without altering label, width, or
	// selection tint, and without writing native Element.Disabled.
	Busy prop.Bool
	// NoTabStop keeps the button out of Tab traversal (tabindex=-1), including
	// after a Busy cycle completes.
	NoTabStop bool
}

type styleInternalOpts struct {
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	variantRead     func() Variant
	locked          prop.Bool
	tabStop         prop.Bool
	applySize       bool
	noPressScale    bool
	skipBusyControl bool
	skipFocusRing   bool
	extraBusyKeys   []ui.Key
	forcePressed    ui.Reader[bool]
	overrideFace    func(tok *theme.Tokens, v Variant, selected, busy, reduced bool) (s.Attr, bool)
	radiusAttr      func(tok *theme.Tokens) s.Attr
	borderWidthAttr func(tok *theme.Tokens) s.Attr
}

// StyleButton styles an existing ui.Button or ui.ButtonBase and returns it
// without touching its native Disabled binding. IconOnly requires a meaningful
// Label and Tooltip supplied by the caller. Set Style.NoTabStop when b is
// intentionally removed from Tab order so Busy transitions preserve it.
func StyleButton(b ui.Element, o Style) ui.Element {
	return styleButtonInternal(b, o, styleInternalOpts{applySize: true, tabStop: prop.True})
}

// StyleFace applies button appearance and busy feedback to b without imposing a
// fixed height or modifying native Disabled. Set Style.NoTabStop when b is
// intentionally removed from Tab order so Busy transitions preserve it.
func StyleFace(b ui.Element, o Style) ui.Element {
	return styleButtonInternal(b, o, styleInternalOpts{tabStop: prop.True})
}

func styleButtonInternal(b ui.Element, o Style, cfg styleInternalOpts) ui.Element {
	if !b.Valid() {
		return b
	}
	b.DimDisabled(false)

	tabStop := cfg.tabStop
	if o.NoTabStop {
		tabStop = prop.False
		b.TabStop(false)
	}
	if !cfg.skipBusyControl {
		bindLockout(b, cfg.locked, o.Busy, tabStop, cfg.extraBusyKeys...)
	}

	if o.Selected != nil {
		b.Checked(o.Selected)
	}

	tokens := cfg.tokens
	if readers.IsNil(tokens) {
		tokens = paintutil.ObserveTheme(b)
	}
	reduced := cfg.reduced
	if readers.IsNil(reduced) {
		reduced = motion.Reduced(false)
	}

	if !cfg.skipFocusRing {
		paintutil.BindFocusRing(b, tokens, nil)
	}

	if cfg.applySize && o.IconOnly {
		h := o.Size.Height()
		b.Style(s.Width(h), s.Height(h), s.Padding(0), s.Gap(0))
	}
	b.Style(s.FontWeight(s.Medium))

	forcePressed := cfg.forcePressed
	hasForcePressed := !isNilReader(forcePressed)

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		variant := o.Variant
		if cfg.variantRead != nil {
			variant = cfg.variantRead()
		}
		selected := prop.ReadBool(o.Selected)
		busy := prop.ReadBool(o.Busy)
		red := reduced.Get()
		forcedPress := hasForcePressed && forcePressed.Get() && !busy

		var sizeAttr s.Attr
		if cfg.applySize && !o.IconOnly {
			pad, gap := sizeSpacing(o.Size, tok)
			sizeAttr = s.Of(s.Height(o.Size.Height()), s.Padding(0, pad), s.Gap(gap))
		}

		radiusAttr := s.Radius(buttonRadius(tok, o))
		if cfg.radiusAttr != nil {
			radiusAttr = cfg.radiusAttr(tok)
		}

		var faceAttr s.Attr
		if cfg.overrideFace != nil {
			if ov, ok := cfg.overrideFace(tok, variant, selected, busy, red); ok {
				faceAttr = ov
			}
		}
		if faceAttr == (s.Attr{}) {
			faceAttr = buildButtonFaceAttr(tok, o, variant, selected, busy, red, cfg.noPressScale, forcedPress)
		}

		var borderWAttr s.Attr
		if cfg.borderWidthAttr != nil {
			borderWAttr = cfg.borderWidthAttr(tok)
		}

		return s.Of(
			sizeAttr,
			s.FontSize(buttonFontSize(tok, o)),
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

func buildButtonFaceAttr(tok *theme.Tokens, o Style, variant Variant, selected, busy, reduced, noPressScale, forcePressed bool) s.Attr {
	if recipe := buttonRecipe(tok, variant, selected, o.IconOnly); recipe != (s.Attr{}) {
		if busy {
			return s.Of(recipe, s.Hover(), s.Pressed())
		}
		if forcePressed {
			pressBg, restInk, pressEdge := resolveActionFace(tok, variant, o.IconOnly, selected, false, false, true)
			base := s.Of(
				recipe,
				s.Background(pressBg),
				s.BorderColor(pressEdge),
				s.TextColor(restInk),
				s.Hover(),
				s.Pressed(),
			)
			if !reduced && !noPressScale {
				return s.Of(base, s.Pressed(s.Scale(0.975)), ui.Animate(buttonPressTransition))
			}
			return base
		}
		if !reduced && !noPressScale {
			return s.Of(recipe, s.Pressed(s.Scale(0.975)), ui.Animate(buttonPressTransition))
		}
		return recipe
	}

	restBg, restInk, restEdge := resolveActionFace(tok, variant, o.IconOnly, selected, false, false, forcePressed)
	hoverBg, _, hoverEdge := resolveActionFace(tok, variant, o.IconOnly, selected, false, true, forcePressed)
	pressBg, _, pressEdge := resolveActionFace(tok, variant, o.IconOnly, selected, false, false, true)
	disBg, disInk, disEdge := resolveActionFace(tok, variant, o.IconOnly, selected, true, false, false)

	disabledState := s.Disabled(
		s.Background(disBg),
		s.BorderColor(disEdge),
		s.TextColor(disInk),
		s.Scale(1),
	)

	if busy {
		return s.Of(
			s.Background(restBg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(restEdge),
			s.TextColor(restInk),
			s.Hover(s.Background(restBg), s.BorderColor(restEdge)),
			s.Pressed(s.Background(restBg), s.BorderColor(restEdge), s.Scale(1)),
			disabledState,
		)
	}

	pressAttr := s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge))
	var animAttr s.Attr
	if !reduced && !noPressScale {
		pressAttr = s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge), s.Scale(0.975))
		animAttr = ui.Animate(buttonPressTransition)
	}

	return s.Of(
		s.Background(restBg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(restEdge),
		s.TextColor(restInk),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverEdge)),
		pressAttr,
		animAttr,
		disabledState,
	)
}

func disabledFaceAttr(tok *theme.Tokens, variant Variant, iconOnly bool) s.Attr {
	bg, ink, edge := resolveActionFace(tok, variant, iconOnly, false, true, false, false)
	return s.Of(
		s.Background(bg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(edge),
		s.TextColor(ink),
		s.Scale(1),
	)
}

func disabledFaceOverride(iconOnly bool) func(tok *theme.Tokens, v Variant, selected, busy, reduced bool) (s.Attr, bool) {
	return func(tok *theme.Tokens, v Variant, _, _, _ bool) (s.Attr, bool) {
		return disabledFaceAttr(tok, v, iconOnly), true
	}
}

// resolveActionFace computes the semantic background, ink, and border tokens
// for an action button state across variants, OLED Black, and High Contrast.
func resolveActionFace(tok *theme.Tokens, variant Variant, iconOnly, selected, unavailable, hovered, pressed bool) (bg, ink, edge s.Color) {
	a := tok.Action
	bg, ink, edge = a.Secondary, a.OnSecondary, tok.Border.Control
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
	return bg, ink, edge
}

// ActionGroup aligns separate actions, wrapping them onto another row when
// needed. Each button remains an ordinary Tab stop; this is not a roving toolbar.
func ActionGroup() ui.Element {
	return ui.Row().Style(
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	)
}
