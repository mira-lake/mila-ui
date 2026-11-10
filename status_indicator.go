package mila

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

const statusIndicatorSize float32 = 24

// StatusState is a caller-supplied fact, not a selection or an execution command.
// Zero and unrecognized values display an unknown state, never completion.
type StatusState uint8

const (
	StatusUnknown StatusState = iota
	StatusPending
	StatusRunning
	StatusDone
	StatusFailed
)

// StatusIndicatorOptions supplies one noninteractive task or operation status.
// Label is optional caller-localized task text; without it the state name shows.
// ReduceMotion additionally disables motion for this instance. System reduced
// motion is always respected. The host owns the state and any real operation.
type StatusIndicatorOptions struct {
	State        StatusState
	Label        string
	ReduceMotion bool
}

// StatusIndicator presents a fixed-size circular marker with wrapping text.
// Running uses the native spinner; entering Done gently reveals the check.
// Motion never advances state, dispatches work or claims an authoritative result.
// Use a stable Context key per task/window; retain no returned Element past this
// build. This is a status, not a checkbox, button or numerical progress bar.
func StatusIndicator(c *ui.Context, o StatusIndicatorOptions) ui.Element {
	t := c.Theme()
	key, glyph, color := "indicatorUnknown", icons.Minus(), t.TextMuted
	switch o.State {
	case StatusPending:
		key, glyph = "indicatorPending", icons.Clock()
	case StatusRunning:
		key, glyph, color = "indicatorRunning", icons.LoaderCircle(), t.Accent
		if t.Dark {
			color = t.Focus
		}
	case StatusDone:
		key, glyph, color = "indicatorDone", icons.Check(), t.Success
	case StatusFailed:
		key, glyph, color = "indicatorFailed", icons.X(), t.Danger
	}
	stateText := componentText(c, key, nil)
	text, name := stateText, stateText
	if o.Label != "" {
		text = o.Label
		name = componentText(c, "indicatorAccessible", map[string]any{"label": text, "state": stateText})
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	row := ui.Row(c).MinWidth(0).AlignItems(ui.Start).Gap(SpaceControl).Role(ui.RoleStatus).Label(name)
	row.Children(func() {
		// The 24-DIP marker keeps every phase aligned with ordinary body text.
		c.Key("marker")
		marker := ui.Box(c).Size(statusIndicatorSize, statusIndicatorSize).Shrink(0).Radius(statusIndicatorSize / 2).Center().Background(color.Alpha(.14)).AccessHidden(true)
		target := float32(0)
		if o.State == StatusDone {
			target = 1
		}
		reveal := target
		if reduced || o.State != StatusDone {
			marker.Jump("completion", target)
		} else {
			reveal = marker.AnimateTo("completion", target, ui.Animation{Duration: 160 * time.Millisecond})
		}
		marker.Children(func() {
			if o.State == StatusRunning && !reduced {
				ui.Spinner(c).Size(IconDefault, IconDefault).TextColor(color).AccessHidden(true)
				return
			}
			icon := ui.Icon(c, glyph).Size(IconDefault, IconDefault).TextColor(color).AccessHidden(true)
			if o.State == StatusDone {
				scale := .85 + .15*reveal
				icon.Scale(scale, scale).Opacity(.5 + .5*reveal)
			}
		})
		ui.Text(c, text).FontSize(FontBody).LineHeight(1.6).MinWidth(0).Grow(1).AccessHidden(true)
	})
	return row
}
