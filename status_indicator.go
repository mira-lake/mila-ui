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
	key, glyph, color := statusPresentation(c, o.State)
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
		statusSymbol(c, marker, o.State, glyph, "", color, IconDefault, reduced)
		ui.Text(c, text).FontSize(FontBody).LineHeight(1.6).MinWidth(0).Grow(1).AccessHidden(true)
	})
	return row
}

// statusPresentation is shared with step sequences; it reports supplied facts.
func statusPresentation(c *ui.Context, state StatusState) (string, *ui.SVG, ui.Color) {
	t := c.Theme()
	key, glyph, color := "indicatorUnknown", icons.Minus(), t.TextMuted
	switch state {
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
	return key, glyph, color
}

// statusSymbol only fills this build's marker. Geometry belongs to its caller.
func statusSymbol(c *ui.Context, marker ui.Element, state StatusState, glyph *ui.SVG, text string, color ui.Color, size float32, reduced bool) {
	target := float32(0)
	if state == StatusDone {
		target = 1
	}
	reveal := target
	if reduced || state != StatusDone {
		marker.Jump("completion", target)
	} else {
		reveal = marker.AnimateTo("completion", target, ui.Animation{Duration: 160 * time.Millisecond})
	}
	marker.Children(func() {
		if state == StatusRunning && !reduced {
			ui.Spinner(c).Size(size, size).TextColor(color).AccessHidden(true)
			return
		}
		var symbol ui.Element
		if text != "" {
			symbol = ui.Text(c, text).FontSize(FontBody).FontWeight(600).TextColor(color).AccessHidden(true)
		} else {
			symbol = ui.Icon(c, glyph).Size(size, size).TextColor(color).AccessHidden(true)
		}
		if state == StatusDone {
			scale := .85 + .15*reveal
			symbol.Scale(scale, scale).Opacity(.5 + .5*reveal)
		}
	})
}
