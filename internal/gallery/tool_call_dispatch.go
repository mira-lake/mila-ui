package gallery

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

// The overview spans multiple source conversations. Enter a source occurrence
// before resolving its outgoing link. The receiver only sees that occurrence.
func (d *toolCallDemo) renderDispatch(head recordedToolHead, nameWidth float32) {
	c := ui.Current()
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
	row := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	if h.Reveal && h.Location == r.Envelope.ID {
		c.Post(func() {
			if row.Valid() {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
		h.Reveal = false
	}
	row.Children(func() {
		l := r.recordedLabels(c.Locale())
		ui.DynamicOn(d.iconSettings.readCardStyle, func(cardStyle card.ToolCallStyle) {
			options := taskcard.Options{
				Attempt:     r.Envelope,
				Observation: func() taskcard.Observation { return r.Fact },
				Labels:      l,
				ToolName:    prop.Str(galleryText(c.Locale(), head.nameKey())),
				NameWidth:   nameWidth,
				IconColor:   d.iconSettings.iconColor("agent"),
				Style:       cardStyle,
				Actions:     taskcard.Actions{Session: prop.Str(taskCopy(c.Locale(), "OpenTarget") + " · " + r.Envelope.Target), OnIntent: d.openDispatch},
			}
			taskcard.Card(&r.Reading[taskcard.Sent], options)
		})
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
	d.updateRoute()
}

func (r *dispatchRecord) recordedLabels(locale string) taskcard.Labels {
	l := taskLabels(locale)
	if r.ReceiptKey != "" {
		l.Dispatched = prop.Str(galleryText(locale, r.ReceiptKey))
	}
	l.Instruction = prop.Str(galleryText(locale, "callDispatchExcerpt"))
	l.Copy = prop.Str(galleryText(locale, "callCopyExcerpt"))
	return l
}

func (d *toolCallDemo) renderReceivedDispatch(r *dispatchRecord) {
	c := ui.Current()
	l := r.recordedLabels(c.Locale())
	actions := taskcard.Actions{Origin: prop.Str(taskCopy(c.Locale(), "Origin")), Session: prop.Str(taskCopy(c.Locale(), "OpenSource")), OnIntent: func(intent taskcard.Intent) { d.dispatch.adopt(intent); d.updateRoute() }}
	taskcard.Card(&r.Reading[taskcard.Received], taskcard.Options{Side: taskcard.Received, Attempt: r.Envelope, Observation: func() taskcard.Observation { return r.Fact }, Labels: l, Actions: actions,
		Content: func() {
			ui.Text(prop.ReadText(l.Instruction)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Text(r.Envelope.Instruction).Style(s.Width(s.Fill), s.MinWidth(0)).Selectable().PreserveSpaces()
		}})
}
