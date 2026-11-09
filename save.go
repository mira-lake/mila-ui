package mila

import "github.com/egoist/mygo/ui"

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
// ButtonStyle.Busy on the corresponding action to block duplicate activation.
func SaveFeedback(c *ui.Context, state SaveState, detail string) ui.Element {
	label, color := "未修改", c.Theme().TextMuted
	switch state {
	case Unsaved:
		label = "有未保存修改"
	case Saving:
		label = "保存中 · 等待回执"
	case Confirmed:
		label, color = "已确认", c.Theme().Success
	case SaveFailed:
		label, color = "保存失败 · 修改仍保留", c.Theme().Danger
	case SaveUnknown:
		label, color = "结果未知 · 请核对后再操作", c.Theme().Warning
	}
	return ui.Column(c).Gap(SpaceMicro).Role(ui.RoleStatus).Label(label).Busy(state == Saving).Children(func() {
		ui.Text(c, label).FontSize(FontCaption).TextColor(color)
		if detail != "" {
			ui.Text(c, detail).FontSize(FontCaption).LineHeight(1.55).TextColor(c.Theme().TextMuted)
		}
	})
}
