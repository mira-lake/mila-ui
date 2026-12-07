package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const planningSession = "planning"
const navigationSession = "navigation-worker"
const iconsSession = "icons-worker"

type dispatchRecord struct {
	ReceiptKey string
	Envelope   taskcard.Attempt
	Fact       taskcard.Observation
	Version    uint64
	Reading    [2]taskcard.State
}

type dispatchSession struct{ ID, Name string }

// Relationships, status snapshots and navigation belong to the host.
type dispatchHost struct {
	Records                             []dispatchRecord
	Sessions                            []dispatchSession
	Session, Selected, Detail, Location string
	Reveal, Narrow                      bool
	PhaseChoice                         string
	streamOpen                          [2]bool
}

func taskCopy(language, key string) string { return galleryText(language, "tc"+key) }

func newDispatchHost(language string, side taskcard.Side) dispatchHost {
	h := dispatchHost{Sessions: []dispatchSession{{planningSession, taskCopy(language, "Source")}, {navigationSession, taskCopy(language, "Target")}, {iconsSession, taskCopy(language, "IconsTarget")}}, Records: []dispatchRecord{
		{Envelope: taskcard.Attempt{TaskID: "navigation", ID: "navigation-1", Title: taskCopy(language, "Task"), Instruction: taskCopy(language, "Body"), SourceID: planningSession, TargetID: navigationSession, Source: taskCopy(language, "Source"), Target: taskCopy(language, "Target"), Model: "Sol", Effort: "xhigh", DispatchedAt: "14:32"}, Fact: taskcard.Observation{Phase: taskcard.Running}, Version: 1},
		{Envelope: taskcard.Attempt{TaskID: "icons", ID: "icons-1", Title: taskCopy(language, "OldTask"), Instruction: taskCopy(language, "OldBody"), SourceID: planningSession, TargetID: iconsSession, Source: taskCopy(language, "Source"), Target: taskCopy(language, "IconsTarget"), Model: "Sol", Effort: "xhigh", DispatchedAt: "14:33"}, Fact: taskcard.Observation{Phase: taskcard.Dispatched}, Version: 1},
	}}
	session := planningSession
	if side == taskcard.Received {
		session = navigationSession
	}
	h.navigate(session, "")
	return h
}

func (h *dispatchHost) record(id string) *dispatchRecord {
	for i := range h.Records {
		if h.Records[i].Envelope.ID == id {
			return &h.Records[i]
		}
	}
	return nil
}
func inDispatchSession(r *dispatchRecord, id string) bool {
	return r.Envelope.SourceID == id || r.Envelope.TargetID == id
}
func (h *dispatchHost) current() *dispatchRecord {
	r := h.record(h.Selected)
	if r != nil && inDispatchSession(r, h.Session) {
		return r
	}
	return nil
}
func (h *dispatchHost) side() taskcard.Side {
	if r := h.current(); r != nil && h.Session == r.Envelope.TargetID {
		return taskcard.Received
	}
	return taskcard.Sent
}

func (h *dispatchHost) navigate(session, attempt string) {
	h.Session, h.Detail, h.Location, h.Selected = session, "", attempt, attempt
	if h.current() == nil {
		for i := range h.Records {
			if inDispatchSession(&h.Records[i], session) {
				h.Selected = h.Records[i].Envelope.ID
				break
			}
		}
	}
	if r := h.current(); r != nil {
		h.PhaseChoice = strconv.Itoa(int(r.Fact.Phase))
	}
}
func terminalDispatch(phase taskcard.Phase) bool {
	return phase == taskcard.Returned || phase == taskcard.Failed || phase == taskcard.Interrupted || phase == taskcard.Canceled
}
func (h *dispatchHost) apply(taskID, id string, version uint64, fact taskcard.Observation) bool {
	r := h.record(id)
	if r == nil || r.Envelope.TaskID != taskID || version <= r.Version || terminalDispatch(r.Fact.Phase) && fact.Phase != r.Fact.Phase {
		return false
	}
	r.Version, r.Fact = version, fact
	return true
}
func (h *dispatchHost) adopt(intent taskcard.Intent) {
	r := h.record(intent.AttemptID)
	if r == nil || r.Envelope.TaskID != intent.TaskID || !inDispatchSession(r, h.Session) {
		return
	}
	switch intent.Kind {
	case taskcard.OpenSession:
		target := r.Envelope.TargetID
		if h.Session == target {
			target = r.Envelope.SourceID
		}
		h.navigate(target, r.Envelope.ID)
	case taskcard.OpenOrigin:
		h.navigate(r.Envelope.SourceID, r.Envelope.ID)
	case taskcard.OpenDetails:
		h.Detail = r.Envelope.ID
		h.Location = ""
	}
	h.Reveal = true
}

func taskLabels(language string) taskcard.Labels {
	return taskcard.Labels{From: taskCopy(language, "From"), To: taskCopy(language, "To"), Copy: taskCopy(language, "Copy"), Instruction: taskCopy(language, "Instruction"), Unread: taskCopy(language, "Unread"), Waiting: taskCopy(language, "Waiting"), Unknown: taskCopy(language, "Unknown"), Dispatched: taskCopy(language, "Dispatched"), Queued: taskCopy(language, "Queued"), Running: taskCopy(language, "Running"), Returned: taskCopy(language, "Returned"), Failed: taskCopy(language, "Failed"), Interrupted: taskCopy(language, "Interrupted"), Canceled: taskCopy(language, "Canceled")}
}

func renderDispatchHost(c *ui.Context, h *dispatchHost) {
	text := func(key string) string { return taskCopy(c.Locale(), key) }
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	cardWidth := float32(560)
	if h.Narrow {
		cardWidth = 320
	}
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Children(func() {
			for _, session := range h.Sessions {
				c.Key(session.ID)
				style := button.Style{Variant: button.Quiet, Size: button.Small}
				if h.Session == session.ID {
					style.Variant = button.Neutral
				}
				button.Button(c, session.Name, button.Options{Style: style}).Selected(h.Session == session.ID).OnClick(func() { h.navigate(session.ID, "") })
			}
		})
		// Each conversation retains only the task occurrences addressed to it.
		for _, session := range h.Sessions {
			c.Key(session.ID)
			ui.Column(c).FillWidth().MinWidth(0).Gap(12).Hidden(h.Session != session.ID).Children(func() {
				ui.Text(c, session.Name).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				if session.ID == planningSession {
					speechbubble.Bubble(c, speechbubble.Options{Text: text("Message"), Metadata: "14:31", MaxWidth: 520})
					ui.Text(c, text("Reply")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
				}
				streamCall := func(index int, name string, icon *ui.SVG, summary, detail string) {
					card.ToolCall(c.Key(name), &h.streamOpen[index], card.ToolCallOptions{Style: card.ToolCallOutlined, Name: galleryText(c.Locale(), name), Icon: icon, Summary: summary, Status: galleryText(c.Locale(), "callDone"), Succeeded: true, Detail: func() { ui.Text(c, detail).Selectable() }}).MaxWidth(cardWidth)
				}
				if session.ID == planningSession {
					streamCall(0, "callTraceRead", icons.FileText(), "navigation.go", "func Navigate(target string)")
				}
				for i := range h.Records {
					r := &h.Records[i]
					if !inDispatchSession(r, session.ID) {
						continue
					}
					side := taskcard.Sent
					if session.ID == r.Envelope.TargetID {
						side = taskcard.Received
					}
					c.Key(r.Envelope.ID)
					cardRow := ui.Column(c).FillWidth().MinWidth(0)
					if h.Reveal && h.Location == r.Envelope.ID && h.Session == session.ID {
						cardRow.ScrollIntoView()
						h.Reveal = false
					}
					cardRow.Children(func() {
						actions := taskcard.Actions{Session: text("OpenTarget"), Details: text("Details"), OnIntent: h.adopt}
						if side == taskcard.Received {
							actions.Session, actions.Origin = text("OpenSource"), text("Origin")
						}
						c.Key("task-card")
						taskcard.Card(c, &r.Reading[side], taskcard.Options{Attempt: r.Envelope, Observation: r.Fact, Side: side, Style: card.ToolCallOutlined, Actions: actions, Labels: taskLabels(c.Locale()), MaxWidth: cardWidth, ToolName: galleryText(c.Locale(), "callHeadTaskName")})
					})
				}
				if session.ID == planningSession {
					streamCall(1, "callCommand", icons.Terminal(), "go test ./navigation", "ok   navigation")
				}
				if session.ID != planningSession {
					reply := text("ReceivedReply")
					if session.ID == iconsSession {
						reply = text("IconsReply")
					}
					ui.Text(c, reply).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
				}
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
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Padding(12).Radius(theme.TokensOf(c).Radius.Panel).Background(c.Theme().Background).Border(1, c.Theme().Border.Alpha(.4))
	if h.Reveal {
		panel.ScrollIntoView()
		h.Reveal = false
	}
	panel.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, r.Envelope.Title).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
			button.IconButton(c, text("Close"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { h.Detail = "" })
		})
		ui.Text(c, r.Envelope.Source+" → "+r.Envelope.Target).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
		meta := strings.Join([]string{r.Envelope.Model, r.Envelope.Effort, r.Envelope.DispatchedAt}, " · ")
		ui.Text(c, meta).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		c.Key(r.Envelope.ID)
		ui.Scroll(c).FillWidth().MaxHeight(224).Label(text("Instruction")).Children(func() {
			ui.Text(c, r.Envelope.Instruction).FillWidth().MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).PreserveSpaces().Selectable()
		})
		button.CopyButton(c, text("Copy"), r.Envelope.Instruction, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
	})
}

func (h *dispatchHost) controls(c *ui.Context) {
	text := func(key string) string { return taskCopy(c.Locale(), key) }
	tok := theme.TokensFor(c.Theme())
	side := h.side()

	groupTitle := text("GroupSent")
	if side == taskcard.Received {
		groupTitle = text("GroupReceived")
	}

	ui.Column(c.Key("layout-group")).FillWidth().MinWidth(0).Gap(6).Children(func() {
		ui.Text(c, groupTitle).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			if side == taskcard.Sent {
				var tasks []picker.SelectOption
				for i := range h.Records {
					r := &h.Records[i]
					if inDispatchSession(r, h.Session) {
						tasks = append(tasks, picker.SelectOption{ID: r.Envelope.ID, Label: r.Envelope.Title})
					}
				}
				if len(tasks) > 1 {
					c.Key("task-choice")
					picker.Select(c, &h.Selected, tasks, picker.SelectOptions{Label: text("TaskSelection"), OnChange: func() {
						if r := h.current(); r != nil {
							h.PhaseChoice = strconv.Itoa(int(r.Fact.Phase))
						}
					}})
				}
			}
			c.Key("compact")
			checkbox.Checkbox(c, &h.Narrow, checkbox.Options{Label: text("Narrow")})
		})
	})

	r := h.current()
	if r == nil {
		return
	}
	labels := []string{"Unknown", "Dispatched", "Queued", "Running", "Returned", "Failed", "Interrupted", "Canceled"}
	choices := make([]picker.SelectOption, 0, len(labels))
	for phase, key := range labels {
		choices = append(choices, picker.SelectOption{ID: strconv.Itoa(phase), Label: text(key)})
	}
	ui.Column(c.Key("observation-group")).FillWidth().MinWidth(0).Gap(6).Children(func() {
		ui.Text(c, text("GroupObservation")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			c.Key("task-status")
			picker.Select(c, &h.PhaseChoice, choices, picker.SelectOptions{Label: text("Status"), OnChange: func() {
				phase, err := strconv.Atoi(h.PhaseChoice)
				if err == nil {
					r.Fact.Phase = taskcard.Phase(phase)
				}
			}})
			c.Key("attention")
			checkbox.Checkbox(c, &r.Fact.Attention, checkbox.Options{Label: text("Attention")})
			c.Key("unread")
			checkbox.Checkbox(c, &r.Fact.Unread, checkbox.Options{Label: text("Unread")})
		})
	})
}

func taskcardSource(compact bool, side taskcard.Side) string {
	code := `// Keep the original dispatch and each conversation's reading state.
c.Key(attempt.ID)
taskcard.Card(c, &reading, taskcard.Options{
    Attempt: attempt, Observation: snapshot, Side: taskcard.Sent,
    ToolName: "Dispatch task",
    Actions: taskcard.Actions{
        Session: "Open conversation", Details: "Dispatch details",
        OnIntent: adoptIntent,
    },
})`
	if compact {
		code = strings.Replace(code, "    Attempt:", "    MaxWidth: 320,\n    Attempt:", 1)
	}
	if side == taskcard.Received {
		code = strings.Replace(code, "taskcard.Sent", "taskcard.Received", 1)
		code = strings.Replace(code, "    ToolName: \"Dispatch task\",\n", "", 1)
	}
	return code
}
func (s *State) taskcardHost(locale string, index int) *dispatchHost {
	slot := &s.taskCards[index]
	if s.Browser.ModuleStageOnly {
		slot = &s.moduleTaskCards[index]
	}
	if *slot == nil {
		h := newDispatchHost(locale, taskcard.Side(index))
		*slot = &h
	}
	return *slot
}

func (s *State) taskcardSections(index int) documentDetail {
	usageKey := "SentUsage"
	if taskcard.Side(index) == taskcard.Received {
		usageKey = "ReceivedUsage"
	}
	host := s.taskcardHost(s.locale, index)
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    taskCopy(s.locale, usageKey),
			Preview:  func(c *ui.Context, _ float32) { renderDispatchHost(c, host) },
			Settings: func(c *ui.Context) { host.controls(c) },
		}},
		Code: taskcardSource(host.Narrow, host.side()),
	}
}
func taskcardCatalogEntry(index int) CatalogEntry {
	key := []string{"Sent", "Received"}[index]
	return CatalogEntry{Index: 720 + index, ID: []string{"taskcard-sent", "taskcard-received"}[index], Name: taskCopy("zh-Hans", key+"Title"), ShortName: taskCopy("zh-Hans", key+"Title"), Purpose: taskCopy("zh-Hans", "Purpose"), NavigationGroup: "AI 组件", NavigationModule: "派工卡片", Category: "反馈与状态", Topic: "task-card", Guide: "task-card", sourceFile: "taskcard.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.taskcardSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
		s.renderDocumentDetail(c, s.taskcardSections(index), d.ContentWidth)
	}}
}
