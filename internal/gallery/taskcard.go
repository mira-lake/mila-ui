package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The host, not the card, owns envelopes, revision filtering and destinations.
type dispatchRecord struct {
	Envelope taskcard.Attempt
	Fact     taskcard.Observation
	Version  uint64
	Reading  [2]taskcard.State
}

type dispatchHost struct {
	Records  []dispatchRecord
	Side     taskcard.Side
	Detail   string
	Location string
	Reveal   bool
	Narrow   bool
	Language string
}

func taskCopy(language, key string) string { return galleryText(language, "tc"+key) }

func newDispatchHost(language string, side taskcard.Side) dispatchHost {
	instruction := taskCopy(language, "Body")
	return dispatchHost{Side: side, Language: language, Records: []dispatchRecord{
		{Envelope: taskcard.Attempt{TaskID: "navigation", ID: "navigation-1", Title: taskCopy(language, "Task"), Instruction: instruction, Source: taskCopy(language, "Source"), Target: taskCopy(language, "Target"), Model: "Sol", Effort: "xhigh", DispatchedAt: "14:32"}, Fact: taskcard.Observation{Phase: taskcard.Dispatched, Detail: taskCopy(language, "Receipt"), ObservedAt: "14:32"}, Version: 1},
		{Envelope: taskcard.Attempt{TaskID: "icons", ID: "icons-1", Title: taskCopy(language, "OldTask"), Instruction: taskCopy(language, "OldBody"), Source: taskCopy(language, "Source"), Target: taskCopy(language, "Target"), DispatchedAt: "14:20"}, Fact: taskcard.Observation{Phase: taskcard.Interrupted, Detail: taskCopy(language, "Stopped"), Result: taskCopy(language, "Partial")}, Version: 2},
	}}
}

func (h *dispatchHost) record(id string) *dispatchRecord {
	for i := range h.Records {
		if h.Records[i].Envelope.ID == id {
			return &h.Records[i]
		}
	}
	return nil
}

// Event transport must check both attempt and monotone revision before adoption.
func (h *dispatchHost) apply(taskID, id string, version uint64, fact taskcard.Observation) bool {
	r := h.record(id)
	if r == nil || r.Envelope.TaskID != taskID || version <= r.Version || terminalDispatch(r.Fact.Phase) && fact.Phase != r.Fact.Phase {
		return false
	}
	r.Version, r.Fact = version, fact
	return true
}

func terminalDispatch(phase taskcard.Phase) bool {
	return phase == taskcard.Returned || phase == taskcard.Failed || phase == taskcard.Interrupted || phase == taskcard.Canceled
}

func (h *dispatchHost) adopt(intent taskcard.Intent) {
	r := h.record(intent.AttemptID)
	if r == nil || r.Envelope.TaskID != intent.TaskID {
		return
	}
	h.Reveal = true
	switch intent.Kind {
	case taskcard.OpenSession:
		h.Side = 1 - h.Side
		h.Location = r.Envelope.ID
	case taskcard.OpenOrigin:
		h.Side = taskcard.Sent
		h.Location = r.Envelope.ID
	case taskcard.OpenDetails, taskcard.ResolveAttention:
		h.Detail = r.Envelope.ID
		h.Location = ""
	case taskcard.Retry:
		// A linked new envelope never repurposes the old result or reading state.
		id := fmt.Sprintf("%s-%d", r.Envelope.TaskID, len(h.Records)+1)
		envelope := r.Envelope
		envelope.ID, envelope.PreviousID = id, r.Envelope.ID
		envelope.DispatchedAt = "14:38"
		h.Records = append(h.Records, dispatchRecord{Envelope: envelope, Version: 1, Fact: taskcard.Observation{Phase: taskcard.Dispatched, Detail: taskCopy(h.Language, "Receipt")}})
		h.Location = id
	}
}

func taskLabels(language string) taskcard.Labels {
	return taskcard.Labels{From: taskCopy(language, "From"), To: taskCopy(language, "To"), Copy: taskCopy(language, "Copy"), Instruction: taskCopy(language, "Instruction"), Result: taskCopy(language, "Result"), Unread: taskCopy(language, "Unread"), Waiting: taskCopy(language, "Waiting"), Unknown: taskCopy(language, "Unknown"), Dispatched: taskCopy(language, "Dispatched"), Queued: taskCopy(language, "Queued"), Running: taskCopy(language, "Running"), Returned: taskCopy(language, "Returned"), Failed: taskCopy(language, "Failed"), Interrupted: taskCopy(language, "Interrupted"), Canceled: taskCopy(language, "Canceled")}
}

func renderDispatchHost(c *ui.Context, h *dispatchHost) {
	text := func(key string) string { return taskCopy(c.Locale(), key) }
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	cardWidth := float32(0)
	if h.Narrow {
		cardWidth = 320
	}
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			for side := taskcard.Sent; side <= taskcard.Received; side++ {
				c.Key(side)
				label := text("Source")
				if side == taskcard.Received {
					label = text("Target")
				}
				style := button.ButtonStyle{Variant: button.Quiet, Size: button.Small}
				if h.Side == side {
					style.Variant = button.Neutral
				}
				button.Button(c, label, button.ButtonOptions{Style: style}).Selected(h.Side == side).OnClick(func() { h.Side = side; h.Location = "" })
			}
		})
		// Both keyed endpoints remain mounted when hidden, retaining native selection.
		for side := taskcard.Sent; side <= taskcard.Received; side++ {
			c.Key(side)
			ui.Column(c).FillWidth().MinWidth(0).Gap(12).Hidden(h.Side != side).Children(func() {
				sessionName := text("Source")
				if side == taskcard.Received {
					sessionName = text("Target")
				}
				ui.Text(c, text("Conversation")+" · "+sessionName).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				if side == taskcard.Sent {
					speechbubble.Bubble(c, speechbubble.Options{Text: text("Message"), Metadata: "14:31", MaxWidth: 520})
					ui.Text(c, text("Reply")).FontSize(theme.FontBody).LineHeight(1.6)
				}
				for i := range h.Records {
					r := &h.Records[i]
					c.Key(r.Envelope.ID)
					cardRow := ui.Column(c).FillWidth().MinWidth(0).Gap(4)
					if h.Reveal && h.Location == r.Envelope.ID && h.Side == side {
						cardRow.ScrollIntoView()
						h.Reveal = false
					}
					cardRow.Children(func() {

						actions := taskcard.Actions{Session: text("OpenTarget"), Details: text("Details"), OnIntent: h.adopt}
						if side == taskcard.Received {
							actions.Session, actions.Origin = text("OpenSource"), text("Origin")
						}
						if r.Fact.Attention != "" {
							actions.Resolve = text("Resolve")
						}
						if r.Fact.Phase == taskcard.Failed || r.Fact.Phase == taskcard.Interrupted || r.Fact.Phase == taskcard.Canceled {
							actions.Retry = text("Retry")
						}
						c.Key("task-card")
						taskcard.Card(c, &r.Reading[side], taskcard.Options{Attempt: r.Envelope, Observation: r.Fact, Side: side, Actions: actions, Labels: taskLabels(c.Locale()), MaxWidth: cardWidth})
					})
				}
				after := text("AfterMessage")
				if side == taskcard.Received {
					after = text("ReceivedReply")
				}
				ui.Text(c, after).FontSize(theme.FontBody).LineHeight(1.6)
			})
		}
		if r := h.record(h.Detail); r != nil {
			h.detailView(c, r)
		}
	})
}

func (h *dispatchHost) detailView(c *ui.Context, r *dispatchRecord) {
	text := func(key string) string { return taskCopy(c.Locale(), key) }
	c.Key("details")
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Padding(12).Radius(theme.RadiusPanel).Background(c.Theme().Background).Border(1, c.Theme().Border.Alpha(.4))
	if h.Reveal {
		panel.ScrollIntoView()
		h.Reveal = false
	}
	panel.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, text("DetailTitle")).Grow(1).MinWidth(0).FontWeight(500)
			button.IconButton(c, text("Close"), icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(func() { h.Detail = "" })
		})
		ui.Text(c, r.Envelope.Title).FontSize(theme.FontBody).FontWeight(500)
		ui.Text(c, r.Envelope.Source+" → "+r.Envelope.Target).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		c.Key(r.Envelope.ID)
		ui.Scroll(c).FillWidth().MaxHeight(180).Children(func() {
			ui.Text(c, r.Envelope.Instruction).FillWidth().MinWidth(0).FontSize(theme.FontBody).LineHeight(1.6).PreserveSpaces().Selectable()
		})
		if r.Fact.Attention != "" {
			ui.Text(c, r.Fact.Attention).FontSize(theme.FontBody)
			button.Button(c, text("Confirm"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
				fact := r.Fact
				fact.Attention = ""
				fact.Detail = text("Resumed")
				h.apply(r.Envelope.TaskID, r.Envelope.ID, r.Version+1, fact)
			})
		}
		if r.Fact.Result != "" {
			ui.Text(c, text("Result")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			ui.Text(c, r.Fact.Result).FillWidth().FontSize(theme.FontBody).Selectable()
			if r.Fact.Unread {
				button.Button(c, text("MarkRead"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { r.Fact.Unread = false })
			}
		}
	})
}

func (h *dispatchHost) controls(c *ui.Context) {
	text := func(key string) string { return taskCopy(c.Locale(), key) }
	button.Button(c, text("Reset"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { *h = newDispatchHost(c.Locale(), h.Side) })
	checkbox.Checkbox(c, &h.Narrow, checkbox.CheckboxOptions{Label: text("Narrow")})
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(4).Children(func() {
		active := &h.Records[len(h.Records)-1]
		if len(h.Records) == 2 {
			active = &h.Records[0]
		}
		steps := []struct {
			key   string
			phase taskcard.Phase
		}{{"Receive", taskcard.Queued}, {"Start", taskcard.Running}, {"Return", taskcard.Returned}, {"Fail", taskcard.Failed}, {"Cancel", taskcard.Canceled}, {"Unconfirm", taskcard.Unknown}}
		for _, step := range steps {
			c.Key(step.key)
			button.Button(c, text(step.key), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, Disabled: terminalDispatch(active.Fact.Phase) || active.Fact.Phase == step.phase}}).OnClick(func() {
				r := &h.Records[len(h.Records)-1]
				if len(h.Records) == 2 {
					r = &h.Records[0]
				}
				fact := r.Fact
				fact.Phase = step.phase
				fact.ObservedAt = "14:36"
				switch step.phase {
				case taskcard.Queued:
					fact.Detail = text("ReceivedReceipt")
				case taskcard.Running:
					fact.Detail = text("Step")
				case taskcard.Returned:
					fact.Detail = text("ReturnFact")
					fact.Result = text("Outcome")
					fact.Unread = true
					fact.Attention = ""
				case taskcard.Failed:
					fact.Detail = text("FailureReason")
				case taskcard.Canceled:
					fact.Detail = text("CancelReason")
				case taskcard.Unknown:
					fact.Detail = text("LastKnown") + " · " + r.Fact.Detail
					fact.ObservedAt = r.Fact.ObservedAt
				}
				h.apply(r.Envelope.TaskID, r.Envelope.ID, r.Version+1, fact)
			})
		}
		button.Button(c, text("Ask"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small, Disabled: terminalDispatch(h.Records[0].Fact.Phase)}}).OnClick(func() {
			r := &h.Records[0]
			fact := r.Fact
			fact.Attention = text("Question")
			h.apply(r.Envelope.TaskID, r.Envelope.ID, r.Version+1, fact)
		})
	})
}

func taskcardSource(compact bool) string {
	code := `// Host retains the same immutable envelope at both endpoints.
// Keep separate reading state for each attempt occurrence and window.
c.Key(attempt.ID)
taskcard.Card(c, &reading, taskcard.Options{
    Attempt: attempt, Observation: fact, Side: taskcard.Sent,
    Actions: taskcard.Actions{
        Session: "Open conversation", Details: "View details",
        OnIntent: adoptIntent,
    },
})`
	if compact {
		code = strings.Replace(code, "    Attempt:", "    MaxWidth: 320,\n    Attempt:", 1)
	}
	return code
}

func (s *State) taskcardSections(index int) []documentSection {
	return []documentSection{{ID: "usage", Title: taskCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
		c.Key(fmt.Sprintf("taskcard-host-%d", index))
		root := ui.Column(c).FillWidth().MinWidth(0)
		host := ui.Local(root, "dispatch-host", func() dispatchHost { return newDispatchHost(c.Locale(), taskcard.Side(index)) })
		root.Children(func() {
			s.documentExample(c, documentExampleOptions{ID: fmt.Sprintf("taskcard-%d", index), Label: taskCopy(c.Locale(), "Usage"), Code: strings.ReplaceAll(taskcardSource(host.Narrow), "taskcard.Sent", []string{"taskcard.Sent", "taskcard.Received"}[index]), Preview: func() { renderDispatchHost(c, host) }, Settings: func() { host.controls(c) }})
		})
	}}, {ID: "contract", Title: taskCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
		ui.Text(c, taskCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.6)
	}}}
}

func taskcardCatalogEntry(index int) CatalogEntry {
	key := []string{"Sent", "Received"}[index]
	return CatalogEntry{Index: 720 + index, ID: []string{"taskcard-sent", "taskcard-received"}[index], Name: taskCopy("zh-Hans", key+"Title"), ShortName: taskCopy("zh-Hans", key+"Title"), Purpose: taskCopy("zh-Hans", "Purpose"), NavigationGroup: "AI 组件", NavigationModule: "派工卡片", Category: "反馈与状态", Doc: "docs/components/task-card.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.taskcardSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.taskcardSections(index) {
			c.Key(section.ID)
			section.Body(c, d.ContentWidth)
		}
	}}
}
