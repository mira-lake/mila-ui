package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

// The overview spans multiple source conversations. Enter a source occurrence
// before resolving its outgoing link. The receiver only sees that occurrence.
func (d *toolCallDemo) renderDispatch(c *ui.Context, head recordedToolHead, nameWidth float32) {
	h := &d.dispatch
	if h.Records == nil {
		for _, row := range recordedToolHeads {
			if row.section != hostDispatch {
				continue
			}
			m := inventoryMaterials[row.key]
			phase := taskcard.Dispatched
			var receiptKey string
			if m.Status == "accepted" {
				receiptKey = "callTaskAccepted"
			}
			var receipt struct{ Status string }
			decodeRecord(m.Output, &receipt)
			if receipt.Status == "running" {
				phase = taskcard.Running
			}
			envelope := *m.Dispatch
			if instant, err := time.Parse(time.RFC3339, envelope.DispatchedAt); err == nil {
				envelope.DispatchedAt = instant.UTC().Format("2006-01-02 15:04 UTC")
			}
			h.Records = append(h.Records, dispatchRecord{ReceiptKey: receiptKey, Envelope: envelope, Fact: taskcard.Observation{Phase: phase}, Version: 1})
		}
	}
	m := inventoryMaterials[head.key]
	r := h.record(m.Dispatch.ID)
	row := ui.Column(c).FillWidth().MinWidth(0)
	if h.Reveal && h.Location == r.Envelope.ID {
		row.ScrollIntoView()
		h.Reveal = false
	}
	row.Children(func() {
		l := r.recordedLabels(c.Locale())
		options := taskcard.Options{Attempt: r.Envelope, Observation: r.Fact, Labels: l, ToolName: galleryText(c.Locale(), head.nameKey()), NameWidth: nameWidth, IconColor: d.iconSettings.colorForCategory(c.Theme(), "agent"), Style: d.iconSettings.selectedCardStyle(),
			Actions: taskcard.Actions{Session: taskCopy(c.Locale(), "OpenTarget") + " · " + r.Envelope.Target, OnIntent: d.openDispatch}}
		taskcard.Card(c, &r.Reading[taskcard.Sent], options)
	})
}

func (d *toolCallDemo) openDispatch(i taskcard.Intent) {
	h := &d.dispatch
	r := h.record(i.AttemptID)
	if d.page != "host" || h.side() == taskcard.Received || i.Kind != taskcard.OpenSession || r == nil || r.Envelope.TaskID != i.TaskID {
		return
	}
	h.navigate(r.Envelope.SourceID, r.Envelope.ID)
	h.adopt(i)
}

func (r *dispatchRecord) recordedLabels(locale string) taskcard.Labels {
	l := taskLabels(locale)
	if r.ReceiptKey != "" {
		l.Dispatched = galleryText(locale, r.ReceiptKey)
	}
	l.Instruction = galleryText(locale, "callDispatchExcerpt")
	l.Copy = galleryText(locale, "callCopyExcerpt")
	return l
}

func (d *toolCallDemo) renderReceivedDispatch(c *ui.Context, r *dispatchRecord) {
	l := r.recordedLabels(c.Locale())
	actions := taskcard.Actions{Origin: taskCopy(c.Locale(), "Origin"), Session: taskCopy(c.Locale(), "OpenSource"), OnIntent: d.dispatch.adopt}
	taskcard.Card(c, &r.Reading[taskcard.Received], taskcard.Options{Side: taskcard.Received, Attempt: r.Envelope, Observation: r.Fact, Labels: l, Actions: actions,
		Content: func() {
			ui.Text(c, l.Instruction).FontSize(11).TextColor(c.Theme().TextMuted)
			ui.Text(c, r.Envelope.Instruction).FillWidth().MinWidth(0).Selectable().PreserveSpaces()
		}})
}
