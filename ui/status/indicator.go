package status

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// IndicatorSize is the circular status marker diameter in device-independent pixels.
const IndicatorSize float32 = 24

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
// Running uses the shared arc-glow spinner. A visible marker entering Done
// gently reveals the check.
// Motion never advances state, dispatches work or claims an authoritative result.
// Use a stable Context key per task/window; retain no returned Element past this
// build. This is a status, not a checkbox, button or numerical progress bar.
func StatusIndicator(c *ui.Context, o StatusIndicatorOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	key, glyph, tone := presentation(tok, o.State)
	stateText := i18n.Text(c, key, nil)
	text, name := stateText, stateText
	if o.Label != "" {
		text = o.Label
		name = i18n.Text(c, "indicatorAccessible", map[string]any{"label": text, "state": stateText})
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	row := ui.Row(c).MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Role(ui.RoleStatus).Label(name)
	row.Children(func() {
		// The 24-DIP marker keeps every phase aligned with ordinary body text.
		c.Key("marker")
		marker := ui.Box(c).Size(IndicatorSize, IndicatorSize).Shrink(0).Radius(IndicatorSize / 2).Center().Background(tone.Surface).AccessHidden(true)
		if o.State == StatusRunning && !reduced {
			marker.Jump("completion", 0)
			marker.Children(func() {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: tone.Mark}).AccessHidden(true)
			})
		} else {
			// A marker outside the last committed viewport shows its next
			// phase immediately, including when retained under a hidden parent.
			skipReveal := reduced || (o.State == StatusDone && !marker.InView())
			Symbol(c, marker, o.State, glyph, "", tone.Mark, theme.IconDefault, skipReveal)
		}
		ui.Text(c, text).FontSize(theme.FontBody).LineHeight(1.6).MinWidth(0).Grow(1).AccessHidden(true)
	})
	return row
}

// Presentation returns the localization key, glyph and theme color for state.
// Unrecognized states use the unknown presentation; no elements are built.
func Presentation(c *ui.Context, state StatusState) (string, *ui.SVG, ui.Color) {
	key, glyph, tone := presentation(theme.TokensFor(c.Theme()), state)
	return key, glyph, tone.Mark
}

func presentation(tok theme.Tokens, state StatusState) (string, *ui.SVG, theme.Tone) {
	switch state {
	case StatusPending:
		return "indicatorPending", icons.Clock(), tok.Status.Neutral
	case StatusRunning:
		tone := tok.Status.Info
		tone.Mark = tok.Action.InlineText
		return "indicatorRunning", icons.LoaderCircle(), tone
	case StatusDone:
		return "indicatorDone", icons.Check(), tok.Status.Success
	case StatusFailed:
		return "indicatorFailed", icons.X(), tok.Status.Danger
	default:
		return "indicatorUnknown", icons.Minus(), tok.Status.Neutral
	}
}

// Symbol builds a decorative status glyph or text inside this build's marker.
// The caller owns marker geometry. Running spins and Done reveals its check
// unless reduced is true or the system requests reduced motion. No animation
// changes the supplied status.
func Symbol(c *ui.Context, marker ui.Element, state StatusState, glyph *ui.SVG, text string, color ui.Color, size float32, reduced bool) {
	reduced = reduced || c.Preferences().ReduceMotion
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
			symbol = ui.Text(c, text).FontSize(theme.FontBody).FontWeight(600).TextColor(color).AccessHidden(true)
		} else {
			symbol = ui.Icon(c, glyph).Size(size, size).TextColor(color).AccessHidden(true)
		}
		if state == StatusDone {
			scale := .85 + .15*reveal
			symbol.Scale(scale, scale).Opacity(.5 + .5*reveal)
		}
	})
}
