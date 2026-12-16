package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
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

// Style configures a native button's face and busy availability.
// Busy preserves the label and geometry, blocks activation, and exposes the
// accessibility busy state without dimming an otherwise enabled button.
// Disable buttons using native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Style struct {
	// Variant selects the button's visual emphasis (default Neutral).
	Variant Variant
	// Size selects the button's fixed height, icon size, and spacing (default Medium).
	Size Size
	// IconOnly formats the button as a square icon action and keeps the label for accessibility and tooltip.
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

func faceStyle(o Style) buttonface.Style {
	return buttonface.Style{
		Variant:   buttonface.Variant(o.Variant),
		Size:      o.Size,
		IconOnly:  o.IconOnly,
		Pill:      o.Pill,
		Selected:  o.Selected,
		Busy:      o.Busy,
		NoTabStop: o.NoTabStop,
	}
}

// StyleButton styles an existing ui.Button or ui.ButtonBase and returns it
// without touching its native Disabled binding. IconOnly requires a meaningful
// Label and Tooltip supplied by the caller. Set Style.NoTabStop when b is
// intentionally removed from Tab order so Busy transitions preserve it.
func StyleButton(b ui.Element, o Style) ui.Element {
	return buttonface.StyleButton(b, faceStyle(o), buttonface.StyleOpts{ApplySize: true, TabStop: prop.True})
}

// StyleFace applies button appearance and busy feedback to b without imposing a
// fixed height or modifying native Disabled. Set Style.NoTabStop when b is
// intentionally removed from Tab order so Busy transitions preserve it.
func StyleFace(b ui.Element, o Style) ui.Element {
	return buttonface.StyleButton(b, faceStyle(o), buttonface.StyleOpts{TabStop: prop.True})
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
