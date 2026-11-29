package status

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Kbd draws a static key hint. It registers no command; derive its text from
// the same binding used by OnShortcut. Supply caller-localized unassigned text.
func Kbd(c *ui.Context, hint string) ui.Element {
	tok := theme.TokensFor(c.Theme())
	return ui.Text(c, hint).Font("monospace").FontSize(theme.FontCaption).
		Padding(3, 6).Radius(theme.RadiusControl).Border(theme.BorderWidthBase, tok.Border.Base).
		Background(tok.Surface.Inset)
}

// ValueOptions contains caller-formatted values and provenance. Known keeps
// an actual zero distinct from missing data. Detail should include exact value,
// unit, precision, time zone, sample time and source as appropriate. Quality is
// caller-localized (for example observed, estimated or stale). MinWidth reserves
// a value slot; long content still wraps and remains selectable.
type ValueOptions struct {
	Label, Value, Missing, Detail, Quality string
	Known                                  bool
	MinWidth                               float32
}

// StableValue presents a value without clocks, measurement or entrance motion.
// Use stable keys and the same slot width for ordinary updates.
func StableValue(c *ui.Context, o ValueOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	return ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
		ui.Text(c, o.Label).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
		value := o.Missing
		if o.Known {
			value = o.Value
		}
		ui.Text(c, value).MinWidth(o.MinWidth).FontSize(theme.FontSection).FontWeight(600).FontFeatures("tnum").Selectable()
		if o.Quality != "" {
			ui.Text(c, o.Quality).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
		}
		if o.Detail != "" {
			ui.Text(c, o.Detail).FontSize(theme.FontCaption).LineHeight(1.55).Selectable()
		}
	})
}

// CompositionPart is an explicitly supplied nonnegative amount and its legend.
// Text must identify the amount/unit; Color alone must not identify a part.
type CompositionPart struct {
	Text   string
	Amount float64
	Color  ui.Color
}

// CompositionBar draws parts against an explicit positive total, including
// unused space. Invalid, unknown or over-total input renders only fallback and
// legends, never a fabricated ratio. It is a composition, not task progress.
func CompositionBar(c *ui.Context, total float64, parts []CompositionPart, fallback string) ui.Element {
	return ui.Column(c).Gap(theme.SpaceInline).Children(func() {
		CompositionTrack(c, total, parts, fallback)
		for _, p := range parts {
			ui.Row(c).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(8, 8).Background(p.Color).Shrink(0)
				ui.Text(c, p.Text).MinWidth(0).FontFeatures("tnum").Selectable()
			})
		}
	})
}

// CompositionTrack draws only the capacity track, using the same validation and
// geometry as CompositionBar. Caller supplies adjacent values and text legends.
// Invalid values render fallback; parts are never normalized to fit the total.
func CompositionTrack(c *ui.Context, total float64, parts []CompositionPart, fallback string) ui.Element {
	valid := total > 0 && !math.IsInf(total, 0)
	sum := float64(0)
	for _, p := range parts {
		valid = valid && p.Amount >= 0 && !math.IsInf(p.Amount, 0)
		sum += p.Amount
	}
	valid = valid && sum <= total
	if !valid {
		return ui.Text(c, fallback).Role(ui.RoleStatus)
	}
	track := theme.TokensFor(c.Theme()).Border.Subtle
	return ui.Row(c).FillWidth().Height(8).Radius(min(theme.CapacityTrackRadius, 8.0/2)).Clip().Background(track).Children(func() {
		for _, p := range parts {
			if p.Amount > 0 {
				ui.Box(c).WidthPercent(float32(p.Amount / total * 100)).Height(8).Background(p.Color)
			}
		}
	})
}

// LocalFeedbackOptions supplies a local message and optional recovery intent.
// This is not a receipt state: use SaveFeedback or CollectionNotice for those.
// Only a nonnil Action enables a button, and invoking it confirms no result.
type LocalFeedbackOptions struct {
	Message, Detail, ActionLabel string
	Action                       func()
}

// LocalFeedback adds inline feedback without owning or replacing adjacent UI.
// Caller owns visibility and terminal state; hiding it cannot change a receipt.
func LocalFeedback(c *ui.Context, o LocalFeedbackOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	return ui.Column(c).Gap(theme.SpaceInline).Role(ui.RoleStatus).Children(func() {
		ui.Text(c, o.Message)
		if o.Detail != "" {
			ui.Text(c, o.Detail).FontSize(theme.FontCaption).LineHeight(1.55).TextColor(tok.Text.Muted)
		}
		if o.ActionLabel != "" {
			c.Key("recovery")
			button.StyleButton(c, ui.Button(c, o.ActionLabel), button.Style{}).Disabled(o.Action == nil).OnClick(o.Action)
		}
	})
}
