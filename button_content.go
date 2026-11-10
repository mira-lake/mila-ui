package mila

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// ButtonOptions selects content for an ordinary action, independently of its face.
// Icon and EndIcon are decorative, caller-supplied, read-only SVG resources.
type ButtonOptions struct {
	Style         ButtonStyle
	Icon, EndIcon *ui.SVG
	// Progress reserves a leading slot at rest and shows a spinner while Busy.
	// With reduced motion it shows a static indicator instead. It never starts work.
	Progress bool
	// IconAngle is a target rotation in degrees, animated through native MyGo.
	// The caller owns the target. Reduced motion applies it immediately.
	IconAngle float32
}

// Button builds a native action with shared appearance and explicit content.
// Set c.Key before construction. OnClick runs the caller's action; the library
// never changes Busy or claims completion. See docs/buttons.md for each form.
func Button(c *ui.Context, label string, o ButtonOptions) ui.Element {
	b := StyleButton(c, ui.Button(c, ""), o.Style).Label(label)
	buttonContent(c, b, label, o)
	if o.Style.IconOnly {
		b.Tooltip(label)
	}
	return b
}

// IconButton builds a square action with a required meaningful label and tooltip.
// Busy replaces the glyph with progress without changing the target's geometry.
func IconButton(c *ui.Context, label string, icon *ui.SVG, style ButtonStyle) ui.Element {
	style.IconOnly = true
	return Button(c, label, ButtonOptions{Style: style, Icon: icon, Progress: true})
}

// LoadingButton reserves a progress slot in both idle and busy states. It shares
// Button's native action semantics; the host owns Busy and the actual outcome.
func LoadingButton(c *ui.Context, label string, o ButtonOptions) ui.Element {
	o.Progress = true
	return Button(c, label, o)
}

func buttonContent(c *ui.Context, b ui.Element, label string, o ButtonOptions) {
	b.Children(func() {
		if o.Icon != nil || o.Progress || o.Style.IconOnly {
			buttonIcon(c, o)
		}
		if !o.Style.IconOnly {
			ui.Text(c, label).SingleLine()
			if o.EndIcon != nil {
				ui.Icon(c, o.EndIcon).Size(o.Style.Size.IconSize(), o.Style.Size.IconSize()).AccessHidden(true)
			}
		}
	})
}

func buttonIcon(c *ui.Context, o ButtonOptions) {
	size := o.Style.Size.IconSize()
	c.Key("button-icon")
	ui.Box(c).Size(size, size).Shrink(0).Center().AccessHidden(true).Children(func() {
		if o.Style.Busy && o.Progress {
			if o.Style.ReduceMotion || c.Preferences().ReduceMotion {
				ui.Icon(c, icons.LoaderCircle()).Size(size, size).AccessHidden(true)
			} else {
				ui.Spinner(c).Size(size, size).AccessHidden(true)
			}
			return
		}
		if o.Icon != nil {
			glyph := ui.Icon(c, o.Icon).Size(size, size).AccessHidden(true)
			angle := o.IconAngle
			if !o.Style.ReduceMotion && !c.Preferences().ReduceMotion {
				angle = glyph.AnimateTo("button-icon-angle", angle, ui.Animation{Duration: 200 * time.Millisecond})
			}
			glyph.Rotate(angle)
		}
	})
}
