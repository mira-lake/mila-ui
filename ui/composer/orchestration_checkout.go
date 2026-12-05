package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) checkoutTurnPosition() int {
	if s == nil || s.orchestration.Checkout == nil {
		return 0
	}
	pos := 0
	for _, b := range s.orchestration.Blocks {
		if b.Kind == composercore.TurnBlockMessage && b.Source == composercore.TurnSourceUser {
			pos++
			if b.ID == s.orchestration.Checkout.BlockID {
				return pos
			}
		}
	}
	return 0
}

// renderCheckoutBanner renders the ultra-slim in-place checkout banner inside
// the top of the composer card whenever a queued block is checked out for
// editing, showing auto-stash status plus shortcut-aware Save and Esc Cancel triggers.
func renderCheckoutBanner(c *ui.Context, state *State, o Options, tok theme.Tokens, narrow bool) {
	if !state.HasActiveCheckout() {
		return
	}
	turnPos := state.checkoutTurnPosition()
	titleCol := tok.Selection.Text
	title := i18n.Text(c, "composerOrchEditingBanner", map[string]any{"index": turnPos})
	stashedHint := i18n.Text(c, "composerOrchStashedHint", nil)
	cancelText := i18n.Text(c, "composerOrchCancelBtn", nil)
	if narrow {
		cancelText = i18n.Text(c, "composerOrchCancelShortBtn", nil)
	}
	saveText := checkoutCommitLabel(c, o.SubmitShortcut, narrow)
	saveFullTip := checkoutCommitLabel(c, o.SubmitShortcut, false)

	c.Key(composerControlKey{state, "orch-checkout-banner"})
	banner := ui.Row(c).FillWidth().MinWidth(0).Height(26).Padding(0, 8).Radius(tok.Radius.Control).Gap(6).
		Background(tok.Selection.Surface).Border(1, tok.Selection.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if narrow && state.HasStashedDraft() {
		banner.Tooltip(title + " · " + stashedHint)
	}
	banner.Children(func() {
		ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icons.Pencil()).Size(12, 12).TextColor(titleCol).Shrink(0).AccessHidden(true)
			ui.Text(c, title).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(titleCol).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			if state.HasStashedDraft() && !narrow {
				ui.Row(c).Height(18).Padding(0, 6).Radius(theme.RadiusPill).Background(tok.Surface.Base).
					Border(1, tok.Selection.Border).AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, stashedHint).
						FontSize(tok.Typography.Micro).FontWeight(500).LineHeight(1).TextColor(tok.Text.Muted).SingleLine()
				})
			}
		})

		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
			c.Key("checkout-cancel-btn")
			cancelBtn := button.Button(c, cancelText, button.Options{
				Style: button.Style{
					Size:         button.Mini,
					Variant:      button.Quiet,
					Disabled:     o.Disabled || o.ReadOnly,
					ReduceMotion: o.ReduceMotion,
				},
			}).Label(i18n.Text(c, "composerOrchCancelBtn", nil)).KeepFocus()
			if narrow {
				cancelBtn.Tooltip(i18n.Text(c, "composerOrchCancelBtn", nil))
			}
			cancelBtn.OnClick(func() {
				if state.CancelCheckout() && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})

			c.Key("checkout-commit-btn")
			saveBtn := button.Button(c, saveText, button.Options{
				Style: button.Style{
					Size:    button.Mini,
					Variant: button.Primary,
					Disabled: o.Disabled || o.ReadOnly || composerAttachmentsPreparing(o,
						state.activeFiles),
					ReduceMotion: o.ReduceMotion,
				},
			}).Label(saveFullTip).KeepFocus()
			if narrow {
				saveBtn.Tooltip(saveFullTip)
			}
			saveBtn.OnClick(func() {
				if state.CommitCheckout() && o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			})
		})
	})
}
