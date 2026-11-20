package button

import (
	"time"

	"github.com/egoist/mygo/ui"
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
)

// Height returns the control height in DIPs.
func (s Size) Height() float32 {
	switch s {
	case Small:
		return 28
	case Large:
		return 44
	default:
		return 36
	}
}

// IconSize returns the associated glyph size in DIPs.
func (s Size) IconSize() float32 {
	switch s {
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
	case Small:
		return t.Space(2), t.Space(1)
	case Large:
		return t.Space(4), t.Space(2)
	default:
		return t.Space(3), t.Space(1.5)
	}
}

// ButtonStyle configures a native button's face and availability.
// Busy preserves the label and geometry, blocks activation and exposes the
// accessibility busy state. Render progress text beside the button if needed.
type ButtonStyle struct {
	Variant  Variant
	Size     Size
	IconOnly bool
	Disabled bool
	Busy     bool
	// ReduceMotion also disables press movement when the application requests it.
	// System reduced motion is always respected.
	ReduceMotion bool
}

// StyleButton styles an existing ui.Button or ui.ButtonBase and returns it.
// Set identity with c.Key before constructing the button. Configure its content,
// then handle OnClick on the returned element (or query Clicked afterward).
// IconOnly requires a meaningful Label and Tooltip supplied by the caller.
// Call once per build; never retain the element across build passes.
func StyleButton(c *ui.Context, b ui.Element, o ButtonStyle) ui.Element {
	t := c.Theme()
	padding, gap := o.Size.spacing(t)
	b.Height(o.Size.Height()).Padding(0, padding).Gap(gap)
	if o.IconOnly {
		b.Width(o.Size.Height()).Padding(0)
	}
	return StyleFace(c, b, o)
}

// StyleFace applies button appearance and disabled/busy feedback to this build's
// element without imposing a fixed height. The caller supplies content, identity
// and actions. Existing native disabled state is preserved. Busy blocks activation
// without starting or completing work.
func StyleFace(c *ui.Context, b ui.Element, o ButtonStyle) ui.Element {
	t := c.Theme()
	// Busy blocks activation but keeps work in progress readable; unavailable
	// actions still use native dimming, including an enclosing disabled group.
	dim := o.Disabled || !o.Busy
	if !dim && b.IsDisabled() {
		// Busy reapplies the local flag below. Let a disabled ancestor
		// supply its own dimming rather than applying opacity twice.
		dim = !b.Disabled(false).IsDisabled()
	}
	if o.Disabled || o.Busy {
		b.Disabled(true)
	}
	b.DimDisabled(dim).Busy(o.Busy).Shrink(0).
		Radius(t.Radius).FontSize(t.FontSize).FontWeight(500)
	bg, fg, edge := t.Surface, t.Text, t.Border
	hover, press := t.SurfaceHover, t.SurfacePressed
	switch o.Variant {
	case Primary:
		bg, fg, edge = t.Accent, t.AccentText, t.Accent
		hover, press = t.AccentHover, t.AccentPressed
	case Quiet:
		bg, edge = ui.Transparent, ui.Transparent
	case Danger:
		bg = t.Danger.Alpha(.09)
		fg, edge = t.Danger, t.Danger.Alpha(.28)
		hover, press = t.Danger.Alpha(.16), t.Danger.Alpha(.24)
	}
	if o.IconOnly && o.Variant != Primary {
		bg, edge = ui.Transparent, ui.Transparent
	}
	hoverEdge, pressEdge := edge, edge
	if theme.ModeOf(t) == theme.AppearanceBlack && (o.Variant == Neutral || o.Variant == Quiet) {
		hover, press = t.Background, t.Background
		hoverEdge, pressEdge = t.TextMuted, t.Focus
	}
	if !b.IsDisabled() {
		if b.Pressed() {
			bg, edge = press, pressEdge
		} else if b.Hovered() {
			bg, edge = hover, hoverEdge
		}
	}
	b.Background(bg).TextColor(fg).Border(1, edge)
	if !o.ReduceMotion && !c.Preferences().ReduceMotion {
		target := float32(1)
		anim := ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: .12}}
		if b.Pressed() && !b.IsDisabled() {
			target = .975
			anim = ui.Animation{Duration: 60 * time.Millisecond}
		}
		scale := b.AnimateTo("mila-press", target, anim)
		b.Scale(scale, scale)
	}
	return b
}

// ActionGroup aligns separate actions, wrapping them onto another row when
// needed. Each button remains an ordinary Tab stop; this is not a roving toolbar.
// Add children through Children and key repeated items before construction.
func ActionGroup(c *ui.Context) ui.Element {
	return ui.Row(c).Wrap().AlignItems(ui.Center).Gap(theme.SpaceInline)
}
