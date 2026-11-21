package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

// HoldButtonOptions configures a deliberate, continuous press. Duration defaults
// to 0.6 seconds. ConfirmedLabel describes confirmation, not a business outcome.
// OnConfirm runs once at the threshold, after confirmed has been set to true.
// Like an inline Clicked handler, it runs during construction; defer collection
// mutations to the consuming host. It must not retain build-scoped elements.
type HoldButtonOptions struct {
	Style          ButtonStyle
	Icon           *ui.SVG
	Duration       time.Duration
	ConfirmedLabel string
	OnConfirm      func()
}

// HoldButton builds a native button which confirms only after one uninterrupted
// primary-pointer, Space or Enter hold. Early release, leaving the button,
// Escape, blur, hiding or disabling cancels; a new press starts from zero.
// Keep confirmed with the original object and window, initially false. Reset it
// after undo/failure or to permit another confirmation. Resetting during a hold
// cannot repeat that hold. Set c.Key before construction and supply a text label.
// Use OnConfirm for the action, never the returned element's OnClick/Clicked.
// The returned element permits layout and focus configuration for this build.
func HoldButton(c *ui.Context, confirmed *bool, label string, o HoldButtonOptions) ui.Element {
	style := o.Style
	style.IconOnly = false
	style.Disabled = style.Disabled || confirmed == nil
	if confirmed != nil && *confirmed {
		style.Disabled = true
	}
	b := StyleButton(c, ui.ButtonBase(c), style).AlignSelf(ui.Start).Role(ui.RoleButton)
	duration := o.Duration
	if duration <= 0 {
		duration = 600 * time.Millisecond
	}
	fired := hold.Input(c, b, b, b.Focused(), duration)
	if fired {
		*confirmed = true
		if o.OnConfirm != nil {
			o.OnConfirm()
		}
	}

	done := confirmed != nil && *confirmed
	shown, icon := label, o.Icon
	if done {
		shown, icon = o.ConfirmedLabel, icons.Check()
		if shown == "" {
			shown = i18n.Text(c, "holdConfirmed", nil)
		}
		b.Disabled(true)
	}
	b.Label(shown).Description(i18n.Text(c, "holdHint", map[string]any{"seconds": duration.Seconds()}))
	RenderContent(c, b, shown, ButtonOptions{Style: style, Icon: icon})
	if start := hold.Start(b); !start.IsZero() {
		holdButtonFill(c, b, start, duration, style)
	}
	return b
}

// Paint schedules redraws, with only one view wake-up at the hold deadline.
func holdButtonFill(c *ui.Context, b ui.Element, start time.Time, duration time.Duration, style ButtonStyle) {
	tok := theme.TokensFor(c.Theme())
	color := tok.Selection.SurfacePressed
	switch style.Variant {
	case Danger:
		color = tok.Action.DangerSurfaceHover
	case Primary:
		color = tok.Action.PrimaryHover
	}
	hold.Fill(b, start, duration, c.Theme().Radius, color)
}
