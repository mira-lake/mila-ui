package status

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// IndicatorSize is the circular status marker diameter in device-independent pixels.
const IndicatorSize float32 = 24

// State is a caller-supplied fact, not a selection or an execution command.
// Zero and unrecognized values display an unknown state, never completion.
type State uint8

const (
	StatusUnknown State = iota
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
	State        State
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
	tok := theme.TokensOf(c)
	tone := o.State.tone(tok)
	stateText := o.State.Text(c)
	text, name := stateText, stateText
	if o.Label != "" {
		text = o.Label
		name = i18n.Text(c, "indicatorAccessible", map[string]any{"label": text, "state": stateText})
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	row := ui.Row(c).MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Role(ui.RoleStatus).Label(name)
	row.Children(func() {
		// The 24-DIP marker keeps every phase aligned with ordinary body text.
		c.Key("marker")
		marker := ui.Box(c).Size(IndicatorSize, IndicatorSize).Shrink(0).Radius(theme.RadiusPill).Center().Background(tone.Surface).AccessHidden(true)
		Symbol(c, marker, o.State, o.State.Glyph(), "", tone.Mark, theme.IconDefault, reduced)
		ui.Text(c, text).FontSize(tok.Typography.Body).LineHeight(1.6).MinWidth(0).Grow(1).AccessHidden(true)
	})
	return row
}

var states = [...]struct {
	key   string
	glyph func() *ui.SVG
}{
	StatusUnknown: {"indicatorUnknown", icons.Minus},
	StatusPending: {"indicatorPending", icons.Clock},
	StatusRunning: {"indicatorRunning", icons.LoaderCircle},
	StatusDone:    {"indicatorDone", icons.Check},
	StatusFailed:  {"indicatorFailed", icons.X},
}

func (s State) normalized() State {
	if int(s) >= len(states) {
		return StatusUnknown
	}
	return s
}

// Text returns the state name in the current window's locale.
func (s State) Text(c *ui.Context) string {
	return i18n.Text(c, states[s.normalized()].key, nil)
}

// Glyph returns the shared read-only status icon.
func (s State) Glyph() *ui.SVG { return states[s.normalized()].glyph() }

// Color returns the state's marker color in the current theme.
func (s State) Color(c *ui.Context) ui.Color {
	return s.tone(theme.TokensOf(c)).Mark
}

func (s State) tone(tok theme.Tokens) theme.Tone {
	switch s.normalized() {
	case StatusRunning:
		tone := tok.Status.Info
		tone.Mark = tok.Action.InlineText
		return tone
	case StatusDone:
		return tok.Status.Success
	case StatusFailed:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}

func skipRevealMotion(c *ui.Context, marker ui.Element, reduced bool) bool {
	return motion.Reduced(c, reduced) || c.WindowHidden() || !c.WindowActive() || marker.IsDisabled() || !marker.InView()
}

// Symbol builds a decorative status glyph or text inside this build's marker.
// The caller owns marker geometry. Running spins and Done reveals its check
// unless reduced is true or the system requests reduced motion. No animation
// changes the supplied status.
func Symbol(c *ui.Context, marker ui.Element, state State, glyph *ui.SVG, text string, color ui.Color, size float32, reduced bool) {
	reduced = motion.Reduced(c, reduced)
	target := float32(0)
	if state == StatusDone {
		target = 1
	}
	reveal := target
	lateDisabled := ui.Local(marker, "completion-disabled", func() bool { return false })
	if state != StatusDone {
		*lateDisabled = false
	}
	if state != StatusDone || *lateDisabled || skipRevealMotion(c, marker, reduced) {
		marker.Jump("completion", target)
	} else {
		reveal = marker.AnimateTo("completion", target, ui.Animation{Duration: 160 * time.Millisecond})
	}
	marker.Children(func() {
		if state == StatusRunning && !reduced {
			ink := theme.WithAlpha8(color, 255)
			orbit := spinner.Spinner(c, spinner.Options{Color: ink}).Size(size, size).AccessHidden(true)
			if color.A == 0 {
				orbit.Invisible()
			} else if color.A != 255 {
				orbit.Opacity(float32(color.A) / 255)
			}
			return
		}
		var symbol ui.Element
		if text != "" {
			symbol = ui.Text(c, text).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(color).AccessHidden(true)
		} else {
			symbol = ui.Icon(c, glyph).Size(size, size).TextColor(color).AccessHidden(true)
		}
		if state == StatusDone {
			scale := .85 + .15*reveal
			symbol.Scale(scale, scale).Opacity(.5 + .5*reveal)
		}
		if reveal != target || *lateDisabled {
			watch := paintutil.BindDisabledWatch(c, symbol)
			symbol.DrawOver(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, lateDisabled) })
		}
	})
}
