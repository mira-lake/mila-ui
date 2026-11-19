package toggle

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SwitchOptions styles a native immediate-setting switch. Label is its caller-
// localized accessible name and tooltip. Text and icons are decoration, never
// the value. Fully transparent OnColor and OffColor select the theme accent
// and tinted border, respectively.
// Custom track colors draw opaque.
// Icons normally sit in the thumb; TrackIcon puts them beside it in the track.
// Busy blocks input and shows progress in the thumb without asserting success.
type SwitchOptions struct {
	Label                                 string
	OnColor, OffColor                     ui.Color
	OnIcon, OffIcon                       *ui.SVG
	OnText, OffText                       string
	TrackIcon                             bool
	Disabled, Invalid, Busy, ReduceMotion bool
}

// Switch edits caller-owned state through native click/Space, focus and switch
// accessibility. Key before construction. Observe OnChange; do not toggle again.
// An immediate value change is an intent, not a receipt of persistence.
func Switch(c *ui.Context, on *bool, o SwitchOptions) ui.Element {
	e := switchInput(c, on, o).Tooltip(o.Label).Width(switchWidth(c, o)).MinHeight(36).AlignSelf(ui.Start).Center()
	e.Children(func() { switchFace(c, e, *on, o) })
	return e
}

func switchInput(c *ui.Context, on *bool, o SwitchOptions) ui.Element {
	return ui.SwitchBase(c, on).Label(o.Label).Disabled(o.Disabled || o.Busy).
		DimDisabled(o.Disabled || !o.Busy).Invalid(o.Invalid).Busy(o.Busy).Radius(12).Shrink(0)
}

func switchFace(c *ui.Context, owner ui.Element, on bool, o SwitchOptions) {
	t := c.Theme()
	active, inactive := o.OnColor, o.OffColor
	if active.A == 0 {
		active = t.Accent
	}
	if inactive.A == 0 {
		inactive = t.Border.Mix(t.Text, .2)
	}
	active.A, inactive.A = 255, 255
	target := float32(0)
	if on {
		target = 1
	}
	pos := target
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	if reduced {
		owner.Jump("switch-thumb", target)
	} else {
		pos = owner.AnimateTo("switch-thumb", target, ui.Animation{Duration: 140 * time.Millisecond})
	}
	text, glyph := o.OffText, o.OffIcon
	if on {
		text, glyph = o.OnText, o.OnIcon
	}
	width := switchWidth(c, o)
	trackColor := inactive.Mix(active, pos)
	_, ink := checkbox.StateColors(c, trackColor)
	track := ui.Box(c).Size(width, 24).Shrink(0).Radius(12).Background(trackColor).AccessHidden(true)
	if o.Invalid {
		// Validation decorates the track without changing its positioning box.
		track.Draw(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, t.Danger, 12, 1) })
	}
	track.Children(func() {
		if text != "" || o.TrackIcon && glyph != nil {
			start := float32(26)
			if on {
				start = 6
			}
			ui.Row(c).Absolute().Start(start).Top(0).Height(24).Gap(4).AlignItems(ui.Center).Children(func() {
				if o.TrackIcon && glyph != nil {
					ui.Icon(c, glyph).Size(14, 14).TextColor(ink).AccessHidden(true)
				}
				if text != "" {
					ui.Text(c, text).FontSize(theme.FontCaption).TextColor(ink).SingleLine().AccessHidden(true)
				}
			})
		}
		ui.Box(c).Absolute().Start(2+pos*(width-24)).Top(2).Size(20, 20).Radius(10).
			Background(ui.RGB(255, 255, 255)).Center().Children(func() {
			if o.Busy {
				// Even a pale custom track color needs contrast on the white thumb.
				spinnerInk := active.Mix(ui.RGB(0, 0, 0), .55)
				if reduced {
					ui.Icon(c, icons.LoaderCircle()).Size(14, 14).TextColor(spinnerInk).AccessHidden(true)
				} else {
					ui.Spinner(c).Size(14, 14).TextColor(spinnerInk).AccessHidden(true)
				}
			} else if !o.TrackIcon && glyph != nil {
				ui.Icon(c, glyph).Size(14, 14).TextColor(trackColor).AccessHidden(true)
			}
		})
	})
}

func switchWidth(c *ui.Context, o SwitchOptions) float32 {
	t := c.Theme()
	textWidth := float32(0)
	for _, label := range []string{o.OnText, o.OffText} {
		w, _ := c.MeasureText(0, ui.Span{Text: label, Font: t.Font, Size: theme.FontCaption})
		textWidth = max(textWidth, w)
	}
	contentWidth := textWidth
	if o.TrackIcon && (o.OnIcon != nil || o.OffIcon != nil) {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
