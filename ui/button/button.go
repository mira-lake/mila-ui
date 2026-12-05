package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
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
type Size int

const (
	// Medium is the standard 36 DIP control.
	Medium Size = iota
	// Small is the compact 28 DIP control for pointer driven dense interfaces.
	Small
	// Large is the 44 DIP control for touch and spacious surfaces.
	Large
	// Compact is the 24 DIP high-density control for inline chips, popovers, and row tools.
	Compact
	// Mini is the 20 DIP micro control for embedded clear buttons, pill tags, and tight utility bars.
	Mini
)

// Height returns the control height in DIPs.
func (s Size) Height() float32 {
	switch s {
	case Mini:
		return theme.ControlHeightMini
	case Compact:
		return theme.ControlHeightCompact
	case Small:
		return theme.ControlHeightSmall
	case Large:
		return theme.ControlHeightLarge
	default:
		return theme.ControlHeightMedium
	}
}

// IconSize returns the associated glyph size in DIPs.
func (s Size) IconSize() float32 {
	switch s {
	case Mini, Compact:
		return theme.IconMicro
	case Small:
		return theme.IconSmall
	case Large:
		return theme.IconLarge
	default:
		return theme.IconDefault
	}
}

func (s Size) spacing(t *ui.Theme) (padding, gap float32) {
	switch s {
	case Mini:
		return t.Space(1.25), t.Space(0.75)
	case Compact:
		return t.Space(1.5), t.Space(1)
	case Small:
		return t.Space(2), t.Space(1)
	case Large:
		return t.Space(4), t.Space(2)
	default:
		return t.Space(3), t.Space(1.5)
	}
}

func buttonRadius(tok theme.Tokens, o Style) float32 {
	if o.Pill {
		return tok.Radius.Pill
	}
	if o.Size == Compact || o.Size == Mini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

func buttonFontSize(tok theme.Tokens, o Style) float32 {
	if o.Size == Compact || o.Size == Mini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

// Style configures a native button's face and availability.
// Busy preserves the label and geometry, blocks activation and exposes the
// accessibility busy state. Render progress text beside the button if needed.
type Style struct {
	Variant  Variant
	Size     Size
	IconOnly bool
	// Pill rounds the button corners to a full capsule (or circle when IconOnly).
	Pill bool
	// Selected marks a persistent destination or active-filter action.
	// It sets native selected semantics and applies selection styling for
	// Neutral and Quiet variants while leaving Primary and Danger intact.
	Selected bool
	Disabled bool
	Busy     bool
	// ReduceMotion also disables press movement when the application requests it.
	// System reduced motion is always respected.
	ReduceMotion bool
}

// StyleButton styles an existing ui.Button or ui.ButtonBase and returns it.
// ButtonBase supplies behavior only. Button also supplies a native face,
// which StyleFace replaces for OLED neutral and quiet pointer feedback.
// Set identity with c.Key before constructing the button. Configure its content,
// then handle OnClick on the returned element (or query Clicked afterward).
// IconOnly requires a meaningful Label and Tooltip supplied by the caller.
// Busy disables the native target. Use LoadingButton for a moving busy outline.
// Call once per build; never retain the element across build passes.
func StyleButton(c *ui.Context, b ui.Element, o Style) ui.Element {
	sizeButton(c, b, o)
	return StyleFace(c, b, o)
}

func sizeButton(c *ui.Context, b ui.Element, o Style) {
	padding, gap := o.Size.spacing(c.Theme())
	b.Height(o.Size.Height()).Padding(0, padding).Gap(gap)
	if o.IconOnly {
		b.Width(o.Size.Height()).Padding(0)
	}
}

// StyleFace applies button appearance and disabled/busy feedback to this build's
// element without imposing a fixed height. The caller supplies content, identity
// and actions. Existing native disabled state is preserved. Busy disables the
// native target. LoadingButton supplies a busy face with an animated outline.
func StyleFace(c *ui.Context, b ui.Element, o Style) ui.Element {
	unavailable := o.Disabled || b.IsDisabled()
	if o.Disabled || o.Busy {
		b.Disabled(true)
	}
	return styleActionFace(c, b, o, unavailable)
}

func styleMotionButton(c *ui.Context, b ui.Element, o Style) ui.Element {
	sizeButton(c, b, o)
	if o.Disabled {
		b.Disabled(true)
	}
	styleActionFace(c, b, o, b.IsDisabled())
	if o.Busy {
		busyHitTarget(c, b)
	}
	return b
}

func styleActionFace(c *ui.Context, b ui.Element, o Style, unavailable bool) ui.Element {
	tok := theme.TokensOf(c)
	// Busy alone keeps the action readable. Preserve native dimming for
	// callers that disable an otherwise available action after styling.
	b.DimDisabled(!unavailable && !o.Busy).Busy(o.Busy).Shrink(0).
		Radius(buttonRadius(tok, o)).FontSize(buttonFontSize(tok, o)).FontWeight(500)
	if o.Selected {
		b.Selected(true)
	}
	tok.ConfigureFocusRing(b, false)
	enabled := !unavailable && !o.Busy
	applyActionFace(b, tok, o, unavailable, enabled && b.Hovered(), enabled && b.Pressed())
	if !motion.Reduced(c, o.ReduceMotion) {
		target := float32(1)
		anim := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: .12}}
		if enabled && b.Pressed() {
			target = .975
			anim = ui.Animation{Duration: theme.DurationPress}
		}
		scale := b.AnimateTo("mila-press", target, anim)
		b.Scale(scale, scale)
	}
	return b
}

// resolveActionFace computes the semantic background, ink, and border tokens
// for an action button state so StyleFace and hold-retract rendering share a
// single source of truth across variants, OLED Black, and High Contrast.
func resolveActionFace(tok theme.Tokens, o Style, unavailable, hovered, pressed bool) (bg, ink, edge ui.Color) {
	a := tok.Action
	bg, ink, edge = a.Secondary, a.OnSecondary, tok.Border.Control
	hover, press := a.SecondaryHover, a.SecondaryPressed
	hoverEdge, pressEdge := a.SecondaryBorderHover, a.SecondaryBorderPressed
	switch o.Variant {
	case Primary:
		bg, ink, edge = a.Primary, a.OnPrimary, a.Primary
		hover, press = a.PrimaryHover, a.PrimaryPressed
		hoverEdge, pressEdge = hover, press
	case Quiet:
		bg, ink, edge = ui.Transparent, a.OnGhost, ui.Transparent
		hover, press = a.GhostHover, a.GhostPressed
		hoverEdge, pressEdge = ui.Transparent, ui.Transparent
		if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
			hoverEdge, pressEdge = a.GhostBorderHover, a.GhostBorderPressed
		}
	case Danger:
		bg, ink, edge = a.DangerSurface, a.DangerText, a.DangerBorder
		hover, press = a.DangerSurfaceHover, a.DangerSurfacePressed
		hoverEdge, pressEdge = edge, edge
	}
	selectedFace := o.Selected && !unavailable && o.Variant != Primary && o.Variant != Danger
	if selectedFace {
		bg, ink = tok.Selection.Surface, tok.Selection.Text
		hover, press = tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
		if o.Variant == Neutral || tok.Mode == theme.AppearanceBlack || tok.HighContrast {
			edge, hoverEdge, pressEdge = tok.Selection.Border, tok.Selection.Border, tok.Selection.Border
		} else {
			edge, hoverEdge, pressEdge = ui.Transparent, ui.Transparent, ui.Transparent
		}
	} else {
		if tok.Mode == theme.AppearanceBlack && o.Variant != Primary && o.Variant != Danger {
			hover, press = tok.Surface.Canvas, tok.Surface.Canvas
		}
		if o.IconOnly && o.Variant != Primary {
			bg, edge = ui.Transparent, ui.Transparent
		}
	}
	switch {
	case unavailable:
		bg, ink, edge = tok.Disabled.Surface, tok.Disabled.Text, tok.Disabled.Border
		if o.Variant == Quiet || o.IconOnly && o.Variant != Primary {
			bg, edge = ui.Transparent, ui.Transparent
		}
		if o.IconOnly {
			ink = tok.Disabled.Icon
		}
	case pressed:
		bg, edge = press, pressEdge
	case hovered:
		bg, edge = hover, hoverEdge
	}
	if o.Variant == Primary && !unavailable {
		surround := tok.Surface.Inset
		switch tok.Mode {
		case theme.AppearanceDark:
			surround = tok.Surface.Raised
		case theme.AppearanceBlack:
			surround = tok.Surface.Canvas
		}
		overlay := theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas))
		if theme.ContrastRatio(bg, overlay) < theme.ContrastRatio(bg, surround) {
			surround = overlay
		}
		floor := theme.ContrastNonText
		if tok.HighContrast {
			floor = theme.ContrastNormalText
		}
		edge = paintutil.FitInk(bg, surround, floor, tok.Border.Strong)
	}
	return bg, ink, edge
}

// applyActionFace is also used by open menu triggers, which keep the pressed face.
func applyActionFace(b ui.Element, tok theme.Tokens, o Style, unavailable, hovered, pressed bool) {
	bg, ink, edge := resolveActionFace(tok, o, unavailable, hovered, pressed)
	b.Background(bg).TextColor(ink).Border(theme.BorderWidthBase, edge)
	if tok.Mode == theme.AppearanceBlack && (hovered || pressed) && bg == tok.Surface.Canvas {
		// MyGo's styled Button substitutes its hover/press color when the
		// background matches its theme face. A flat gradient owns the fill
		// independently of that substitution and keeps the native border.
		b.Gradient(bg, bg, 0)
	}
}

// ActionGroup aligns separate actions, wrapping them onto another row when
// needed. Each button remains an ordinary Tab stop; this is not a roving toolbar.
// Add children through Children and key repeated items before construction.
func ActionGroup(c *ui.Context) ui.Element {
	return ui.Row(c).Wrap().AlignItems(ui.Center).Gap(theme.SpaceInline)
}
