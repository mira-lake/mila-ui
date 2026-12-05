package toggle

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SwitchRowOptions adds wrapping caller-owned text to the same native switch.
// The whole row is one input target and one Tab stop. Icon is optional leading
// decoration for scanning a settings list and never becomes another input or
// focus stop. Card adds a shared border and selected surface; Error is associated
// with the switch and implies Invalid.
type SwitchRowOptions struct {
	Switch                    SwitchOptions
	Icon                      *ui.SVG
	Title, Description, Error string
	Card                      bool
}

// SwitchRow places descriptive text at the start and the switch at the end.
// Description/error share the title's visible content edge, including in cards.
func SwitchRow(c *ui.Context, on *bool, o SwitchRowOptions) ui.Element {
	return switchRow(c, on, o, false)
}

func switchRow(c *ui.Context, on *bool, o SwitchRowOptions, retainText bool) ui.Element {
	tok := theme.TokensOf(c)
	o.Switch.Label = o.Title
	o.Switch.Invalid = o.Switch.Invalid || o.Error != ""
	width := switchWidth(c, o.Switch)
	e, unavailable, drag := switchInput(c, tok, on, o.Switch, "", width, false)
	e.FocusRing(false).MinWidth(0).FillWidth().MinHeight(36).Gap(theme.SpaceSection).AlignItems(ui.Start)
	titleInk, detailInk := tok.Text.Primary, tok.Text.Muted
	if unavailable && !retainText {
		titleInk, detailInk = tok.Disabled.Text, tok.Disabled.Text
	}
	if o.Card {
		e.Padding(theme.SpaceControl).Radius(tok.Radius.Control).Border(theme.BorderWidthBase, tok.Border.Control)
		if *on {
			e.Background(tok.Surface.Base)
		}
		if unavailable && !retainText {
			e.Background(tok.Disabled.Surface).BorderColor(tok.Disabled.Border)
		}
	}
	e.Children(func() {
		ui.Row(c).MinWidth(0).Grow(1).Gap(theme.SpaceControl).AlignItems(ui.Start).Children(func() {
			if o.Icon != nil {
				ui.Box(c).Height(36).Center().Shrink(0).Children(func() {
					ui.Icon(c, o.Icon).Size(theme.IconLarge, theme.IconLarge).TextColor(detailInk).AccessHidden(true)
				})
			}
			ui.Column(c).MinWidth(0).Grow(1).Padding(7, 0).Gap(theme.SpaceMicro).Children(func() {
				title := ui.Text(c, o.Title).FontSize(tok.Typography.Body).FontWeight(500).LineHeight(1.5).TextColor(titleInk)
				e.LabelledBy(title)
				if o.Description != "" {
					help := ui.Text(c, o.Description).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(detailInk)
					e.DescribedBy(help)
				}
				if o.Error != "" {
					err := ui.Text(c, o.Error).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(tok.Status.Danger.Text)
					e.ErrorMessage(err)
				}
			})
		})
		ui.Box(c).Height(36).Center().Shrink(0).AccessHidden(true).Children(func() {
			track := switchFace(c, e, tok, *on, unavailable, o.Switch, width, drag)
			if e.FocusVisible() && !e.IsDisabled() {
				tok.ApplyFocusRingRadius(track, switchTrackRadius, o.Switch.Invalid)
			}
		})
	})
	return e
}

// AutoSaveSwitchOptions supplies host callbacks for a PreferenceField[bool].
// OnSave runs only after an explicit toggle/retry; the host performs persistence
// and delivers the detached original request to field.Receive on Window.Update.
// OnCheck reconciles that same unknown request; it must not replay the write.
type AutoSaveSwitchOptions struct {
	Title, Description           string
	Card, Disabled, ReduceMotion bool
	OnSave                       func(status.PreferenceChange)
	OnCheck                      func(status.PreferenceRequest)
}

// AutoSaveSwitch composes SwitchRow with existing preference receipt ownership.
// Retain and initialize field once outside rendering, with its real owner/ID and
// Known state. Saving serializes input; failure retains the attempted value and
// permits retry. Unknown blocks new writes until the host reconciles. An unloaded
// value is shown as unknown, never a fabricated Off switch. Close on disposal.
func AutoSaveSwitch(c *ui.Context, field *status.PreferenceField[bool], o AutoSaveSwitchOptions) ui.Element {
	disabled := o.Disabled || field.ReadOnly || field.Closed() || o.OnSave == nil
	send := func() {
		if !disabled && field.Known && field.State != status.Saving && field.State != status.SaveUnknown {
			// A new request must not display a prior attempt's error or success detail.
			field.Detail = ""
			o.OnSave(field.Begin("save"))
		}
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Role(ui.RoleGroup).Label(o.Title).Children(func() {
		if !field.Known {
			tok := theme.TokensOf(c)
			ui.Text(c, o.Title).FontSize(tok.Typography.Body).FontWeight(500)
			ui.Text(c, i18n.Text(c, "switchNotLoaded", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
			return
		}
		c.Key("switch")
		unknown := field.State == status.SaveUnknown
		row := switchRow(c, &field.Value, SwitchRowOptions{Title: o.Title, Description: o.Description, Card: o.Card, Switch: SwitchOptions{
			Disabled: disabled || unknown, Busy: field.State == status.Saving, Invalid: field.State == status.SaveFailed, ReduceMotion: o.ReduceMotion,
		}}, unknown && !disabled).OnChange(func() {
			if disabled || field.State == status.Saving || field.State == status.SaveUnknown {
				return
			}
			field.Edit(field.Value)
			send()
		})
		if unknown && o.Card {
			row.BorderColor(theme.TokensOf(c).Status.Warning.Mark)
		}
		if detail := field.ReceiptDetail(c); field.State != status.Unchanged || detail != "" {
			row.DescribedBy(status.SaveFeedback(c, field.State, detail))
		}
		if field.State == status.SaveFailed || field.State == status.Unsaved {
			c.Key("retry")
			button.Button(c, i18n.Text(c, "switchRetry", nil), button.Options{Style: button.Style{Size: button.Small, Disabled: disabled, ReduceMotion: o.ReduceMotion}}).
				AlignSelf(ui.Start).OnClick(send)
		}
		if field.State == status.SaveUnknown && o.OnCheck != nil {
			c.Key("check")
			button.Button(c, i18n.Text(c, "switchCheck", nil), button.Options{Style: button.Style{Size: button.Small, Disabled: o.Disabled || field.Closed(), ReduceMotion: o.ReduceMotion}}).
				AlignSelf(ui.Start).
				OnClick(func() { o.OnCheck(field.PendingRequest()) })
		}
	})
}
