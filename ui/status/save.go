package status

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SaveState is a caller-provided receipt state, not a persistence state machine.
type SaveState int

const (
	Unchanged SaveState = iota
	Unsaved
	Saving
	Confirmed
	SaveFailed
	SaveUnknown
)

// SaveFeedback presents a local save receipt. Detail should identify the scope,
// error or reconciliation action, never a secret. A caller must only supply
// Confirmed after its authoritative reply; starting an action proves nothing.
// It does not disable other controls or clear drafts. Use Saving with
// button.Style.Busy on the corresponding action to block duplicate activation.
func SaveFeedback(c *ui.Context, state SaveState, detail string) ui.Element {
	tok := theme.TokensOf(c)
	label, color := i18n.Text(c, "saveUnchanged", nil), tok.Text.Muted
	switch state {
	case Unsaved:
		label = i18n.Text(c, "saveUnsaved", nil)
	case Saving:
		label = i18n.Text(c, "saveSaving", nil)
	case Confirmed:
		label, color = i18n.Text(c, "saveConfirmed", nil), tok.Status.Success.Text
	case SaveFailed:
		label, color = i18n.Text(c, "saveFailed", nil), tok.Status.Danger.Text
	case SaveUnknown:
		label, color = i18n.Text(c, "saveUnknown", nil), tok.Status.Warning.Text
	}
	return ui.Column(c).Gap(theme.SpaceMicro).Role(ui.RoleStatus).Label(label).Busy(state == Saving).Children(func() {
		ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(color)
		if detail != "" {
			ui.Text(c, detail).FontSize(tok.Typography.Caption).LineHeight(1.55).TextColor(tok.Text.Muted)
		}
	})
}
