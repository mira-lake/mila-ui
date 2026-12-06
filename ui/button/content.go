package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Options selects content for an ordinary action, independently of its face.
// Icon and EndIcon are decorative, caller-supplied, read-only SVG resources.
type Options struct {
	Style         Style
	Icon, EndIcon *ui.SVG
	// Progress paints a traveling line on the outline while Busy, without changing content.
	// Reduced motion uses a static outline. It never starts work.
	Progress bool
	// IconAngle is a target rotation in degrees, animated through native MyGo.
	// The caller owns the target. Reduced motion applies it immediately.
	IconAngle float32
	// Content replaces the default icon and label children inside the styled
	// button when non-nil while preserving Label(label), focus ring,
	// hover/press surface, OLED borders, and motion. Callers must still supply
	// a meaningful label for accessibility. Callbacks run synchronously and
	// must not retain Context or elements.
	Content func()
}

// Button builds a native action with shared appearance and explicit content.
// Set c.Key before construction. OnClick runs the caller's action; the library
// never changes Busy or claims completion.
func Button(c *ui.Context, label string, o Options) ui.Element {
	return buildButton(c, label, o, nil)
}

func buildButton(c *ui.Context, label string, o Options, progressRadii *[4]float32) ui.Element {
	b := motionButtonBase(c, o.Progress && o.Style.Busy)
	styleContentButton(c, b, o).Label(label)
	renderContentWithRadii(c, b, label, o, progressRadii)
	if o.Style.IconOnly {
		b.Tooltip(label)
	}
	return b
}

func styleContentButton(c *ui.Context, b ui.Element, o Options) ui.Element {
	if o.Progress && o.Style.Busy {
		return styleMotionButton(c, b, o.Style)
	}
	return StyleButton(c, b, o.Style)
}

// IconButton builds a square action with a required meaningful label and tooltip.
// Busy keeps the glyph and paints progress around the outline.
func IconButton(c *ui.Context, label string, icon *ui.SVG, style Style) ui.Element {
	style.IconOnly = true
	return Button(c, label, Options{Style: style, Icon: icon, Progress: true})
}

// LoadingButton paints progress on the outline without inserting content. It shares
// Button's native action semantics; the host owns Busy and the actual outcome.
func LoadingButton(c *ui.Context, label string, o Options) ui.Element {
	o.Progress = true
	return Button(c, label, o)
}

// RenderContent adds label and decorative icons to this build's button, plus
// outline progress when requested and busy. A disabled target shows a static
// outline. It sets no action or accessible label.
func RenderContent(c *ui.Context, b ui.Element, label string, o Options) {
	renderContentWithRadii(c, b, label, o, nil)
}

func renderContentWithRadii(c *ui.Context, b ui.Element, label string, o Options, progressRadii *[4]float32) {
	if o.Content != nil {
		b.Children(o.Content)
	} else {
		b.Children(func() {
			if o.Icon != nil || o.Style.IconOnly {
				buttonIcon(c, o)
			}
			if !o.Style.IconOnly {
				ui.Text(c, label).SingleLine().MinWidth(0).Shrink(1)
				if o.EndIcon != nil {
					ui.Icon(c, o.EndIcon).Size(o.Style.Size.IconSize(), o.Style.Size.IconSize()).Shrink(0).AccessHidden(true)
				}
			}
		})
	}
	if o.Progress && o.Style.Busy {
		if progressRadii != nil {
			buttonProgressRadii(c, b, o.Style, *progressRadii)
		} else {
			buttonProgress(c, b, o.Style)
		}
	}
}

func buttonIcon(c *ui.Context, o Options) {
	size := o.Style.Size.IconSize()
	c.Key("button-icon")
	ui.Box(c).Size(size, size).Shrink(0).Center().AccessHidden(true).Children(func() {
		if o.Icon != nil {
			glyph := ui.Icon(c, o.Icon).Size(size, size).AccessHidden(true)
			angle := o.IconAngle
			if !motion.Reduced(c, o.Style.ReduceMotion) {
				angle = glyph.AnimateTo("button-icon-angle", angle, ui.Animation{Duration: 200 * time.Millisecond})
			}
			glyph.Rotate(angle)
		}
	})
}
