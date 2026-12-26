package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
)

const planningSession = "planning"
const navigationSession = "navigation-worker"
const iconsSession = "icons-worker"

type dispatchRecord struct {
	ReceiptKey string
	Envelope   taskcard.Attempt
	Fact       taskcard.Observation
	live       *ui.Signal[*taskcard.Observation]
	Version    uint64
	Reading    [2]taskcard.State
}

type dispatchSession struct{ ID, Name string }

// Relationships, status snapshots and navigation belong to the host.
type dispatchHost struct {
	Records                      []dispatchRecord
	Sessions                     []dispatchSession
	Session, Selected, Location  string
	Reveal                       bool
	presented, selection, Detail *ui.Signal[string]
	detailRequest                *ui.Signal[uint64]
	Narrow                       *ui.Signal[bool]
	streamOpen                   [2]*ui.Signal[bool]
}

// The recorded conversation owns its route directly. Only a standalone card
// demo needs the live session, picker and disclosure controls.
func (h *dispatchHost) init() {
	if h.presented != nil {
		return
	}
	h.presented = ui.NewSignal(h.Session)
	h.selection, h.Detail = ui.NewSignal(h.Selected), ui.NewSignal("")
	h.Narrow = ui.NewSignal(false)
	h.detailRequest = ui.NewSignal(uint64(0))
	for i := range h.streamOpen {
		h.streamOpen[i] = ui.NewSignal(false)
	}
}

func (r *dispatchRecord) observation() func() taskcard.Observation {
	if r.live == nil {
		r.live = ui.NewSignalFunc(new(r.Fact), func(a, b *taskcard.Observation) bool { return *a == *b })
	}
	live := r.live
	return func() taskcard.Observation { return *live.Get() }
}

func (r *dispatchRecord) publish(fact taskcard.Observation) {
	r.Fact = fact
	if r.live != nil {
		r.live.Set(new(fact))
	}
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
	h.init()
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
	session, selected := h.Session, h.Selected
	if h.presented != nil {
		session, selected = h.presented.Get(), h.selection.Get()
	}
	r := h.record(selected)
	if r != nil && inDispatchSession(r, session) {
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
	h.Session, h.Location = session, attempt
	selected := attempt
	if r := h.record(attempt); r == nil || !inDispatchSession(r, session) {
		selected = ""
		for i := range h.Records {
			if inDispatchSession(&h.Records[i], session) {
				selected = h.Records[i].Envelope.ID
				break
			}
		}
	}
	h.Selected = selected
	if h.presented != nil {
		h.Detail.Set("")
		h.selection.Set(selected)
		h.presented.Set(session)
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
	r.Version = version
	r.publish(fact)
	return true
}

func (h *dispatchHost) adopt(intent taskcard.Intent) {
	r := h.record(intent.AttemptID)
	if r == nil || r.Envelope.TaskID != intent.TaskID || !inDispatchSession(r, h.Session) {
		return
	}
	h.Reveal = true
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
		h.init()
		h.Location = ""
		h.Detail.Set(r.Envelope.ID)
		h.detailRequest.Update(func(n uint64) uint64 { return n + 1 })
	default:
		h.Reveal = false
	}
}

func liveTaskLabels() taskcard.Labels {
	return taskcard.Labels{
		From:        liveText(taskCopy, "From"),
		To:          liveText(taskCopy, "To"),
		Copy:        liveText(taskCopy, "Copy"),
		Instruction: liveText(taskCopy, "Instruction"),
		Unread:      liveText(taskCopy, "Unread"),
		Waiting:     liveText(taskCopy, "Waiting"),
		Unknown:     liveText(taskCopy, "Unknown"),
		Dispatched:  liveText(taskCopy, "Dispatched"),
		Queued:      liveText(taskCopy, "Queued"),
		Running:     liveText(taskCopy, "Running"),
		Returned:    liveText(taskCopy, "Returned"),
		Failed:      liveText(taskCopy, "Failed"),
		Interrupted: liveText(taskCopy, "Interrupted"),
		Canceled:    liveText(taskCopy, "Canceled"),
	}
}

func taskLabels(language string) taskcard.Labels {
	return taskcard.Labels{
		From:        prop.Str(taskCopy(language, "From")),
		To:          prop.Str(taskCopy(language, "To")),
		Copy:        prop.Str(taskCopy(language, "Copy")),
		Instruction: prop.Str(taskCopy(language, "Instruction")),
		Unread:      prop.Str(taskCopy(language, "Unread")),
		Waiting:     prop.Str(taskCopy(language, "Waiting")),
		Unknown:     prop.Str(taskCopy(language, "Unknown")),
		Dispatched:  prop.Str(taskCopy(language, "Dispatched")),
		Queued:      prop.Str(taskCopy(language, "Queued")),
		Running:     prop.Str(taskCopy(language, "Running")),
		Returned:    prop.Str(taskCopy(language, "Returned")),
		Failed:      prop.Str(taskCopy(language, "Failed")),
		Interrupted: prop.Str(taskCopy(language, "Interrupted")),
		Canceled:    prop.Str(taskCopy(language, "Canceled")),
	}
}

func (h *dispatchHost) directionFor(sessionID string) (taskcard.Side, []string) {
	var targets, sources []string
	appendUnique := func(dst []string, name string) []string {
		if name == "" {
			return dst
		}
		for _, existing := range dst {
			if existing == name {
				return dst
			}
		}
		return append(dst, name)
	}
	for i := range h.Records {
		env := h.Records[i].Envelope
		if env.SourceID == sessionID {
			targets = appendUnique(targets, env.Target)
		}
		if env.TargetID == sessionID {
			sources = appendUnique(sources, env.Source)
		}
	}
	if len(sources) > 0 && len(targets) == 0 {
		return taskcard.Received, sources
	}
	if len(targets) > 0 && len(sources) == 0 {
		return taskcard.Sent, targets
	}
	if r := h.record(h.Selected); r != nil && sessionID == r.Envelope.TargetID {
		return taskcard.Received, sources
	}
	return taskcard.Sent, targets
}

func renderDispatchHost(h *dispatchHost) {
	tok := theme.TokensOf()
	live := func(key string) func() string { return liveText(taskCopy, key) }
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16))
	cardWidth := func() float32 {
		if h.Narrow.Get() {
			return 320
		}
		return 560
	}
	root.Children(func() {
		ui.Row().Key("dispatch-header").Style(
			style.Width(style.Fill), style.MinWidth(0), style.Wrap(true),
			style.Align(style.Center), style.Gap(theme.SpaceControl),
		).Children(func() {
			ui.Row().Key("dispatch-tabs").Style(style.Wrap(true), style.Gap(theme.SpaceInline)).Children(func() {
				for _, session := range h.Sessions {
					session := session
					active := func() bool { return h.presented.Get() == session.ID }
					ui.DynamicOn(func() button.Variant {
						if active() {
							return button.Neutral
						}
						return button.Quiet
					}, func(v button.Variant) {
						button.Button(session.Name, button.Options{Style: button.Style{Size: button.Small, Variant: v}}).Selected(active).OnClick(func() { h.navigate(session.ID, "") })
					})
				}
			})
			ui.DynamicOn(h.presented.Get, func(id string) {
				side, peers := h.directionFor(id)
				if len(peers) == 0 {
					return
				}
				roleKey, dirKey := "SentUsage", "To"
				arrow := icons.ArrowUpRight()
				if side == taskcard.Received {
					roleKey, dirKey = "ReceivedUsage", "From"
					arrow = icons.ArrowUpLeft()
				}
				mutedInk := theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })
				ui.Row().Key("dispatch-direction").Style(
					style.MinWidth(0), style.Wrap(true),
					style.Align(style.Center), style.Gap(theme.SpaceInline),
				).Children(func() {
					badge.Text(live(roleKey), badge.Options{
						Tone:   func() badge.Tone { return badge.Neutral },
						Subtle: true,
						Size:   badge.Medium,
					}).Key("side-badge")
					ui.Icon(arrow).AccessHidden(true).Style(
						style.Size(theme.IconSmall), style.NoShrink(true), style.TextColor(mutedInk),
					)
					ui.Text(live(dirKey)).Style(paintutil.MutedCaption(tok))
					ui.Text(strings.Join(peers, " · ")).Style(paintutil.SecondaryCaption(tok), style.FontWeight(500))
				})
			})
		})
		// Keep each endpoint's reading state while mounting only the active thread.
		ui.DynamicOn(h.presented.Get, func(id string) {
			for _, session := range h.Sessions {
				if session.ID != id {
					continue
				}
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
					if session.ID == planningSession {
						speechbubble.Bubble(speechbubble.Options{Text: live("Message"), Metadata: prop.Str("14:31"), MaxWidth: 520})
						ui.Text(live("Reply")).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
					}
					streamCall := func(index int, name string, icon *ui.SVG, summary, detail string) {
						card.ToolCall(h.streamOpen[index], card.ToolCallOptions{Style: card.ToolCallOutlined, Name: liveGallery(name), Icon: icon, Summary: prop.Str(summary), Status: liveGallery("callDone"), Succeeded: prop.True, Detail: func() { ui.Text(detail).Selectable() }}).Style(style.MaxWidth(cardWidth))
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

						cardRow := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
						if h.Reveal && h.Location == r.Envelope.ID && h.Session == session.ID {
							cardRow.ScrollIntoView(ui.ScrollIntoViewOptions{})
							h.Reveal = false
						}
						cardRow.Children(func() {
							actions := taskcard.Actions{Session: live("OpenTarget"), Details: live("Details"), OnIntent: func(intent taskcard.Intent) {
								if h.Session == session.ID {
									h.adopt(intent)
								}
							}}
							if side == taskcard.Received {
								actions.Session, actions.Origin = live("OpenSource"), live("Origin")
							}
							ui.DynamicOn(cardWidth, func(mw float32) {
								taskcard.Card(&r.Reading[side], taskcard.Options{
									Attempt:     r.Envelope,
									Observation: r.observation(),
									Side:        side,
									Style:       card.ToolCallOutlined,
									Actions:     actions,
									Labels:      liveTaskLabels(),
									MaxWidth:    mw,
									ToolName:    liveGallery("callHeadTaskName"),
								})
							})
						})
					}
					if session.ID == planningSession {
						streamCall(1, "callCommand", icons.Terminal(), "go test ./navigation", "ok   navigation")
					}
					if session.ID != planningSession {
						replyKey := "ReceivedReply"
						if session.ID == iconsSession {
							replyKey = "IconsReply"
						}
						ui.Text(live(replyKey)).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
					}
				})
			}
		})
		ui.DynamicOn(h.Detail.Get, func(id string) {
			if r := h.record(id); r != nil {
				h.detailView(r)
			}
		})
	})
}

func (h *dispatchHost) detailView(r *dispatchRecord) {
	live := func(key string) func() string { return liveText(taskCopy, key) }

	panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10), style.Padding(12), theme.Style(func(t *theme.Tokens) style.Attr { return style.Radius(t.Radius.Panel) }), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.4)))
	// The same mounted panel can be requested again after scrolling away.
	ui.Watch(h.detailRequest.Get, func(_, _ uint64) {
		if h.Reveal && h.Detail.Peek() == r.Envelope.ID {
			panel.ScrollIntoView(ui.ScrollIntoViewOptions{})
			h.Reveal = false
		}
	})
	panel.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(r.Envelope.Title).Style(style.Grow(1), style.MinWidth(0), paintutil.BodySize(theme.TokensOf()), style.FontWeight(500))
			button.IconButton(live("Close"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(setText(h.Detail, ""))
		})
		ui.Text(r.Envelope.Source+" → "+r.Envelope.Target).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		meta := strings.Join([]string{r.Envelope.Model, r.Envelope.Effort, r.Envelope.DispatchedAt}, " · ")
		ui.Text(meta).Style(chatCaption())
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(224)).Label(live("Instruction")).Children(func() {
			ui.Text(r.Envelope.Instruction).Style(style.Width(style.Fill), style.MinWidth(0), paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6)).PreserveSpaces().Selectable()
		})
		button.CopyButton(live("Copy"), r.Envelope.Instruction, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
	})
}

func (h *dispatchHost) controls() {
	c := ui.Current()
	live := func(key string) func() string { return liveText(taskCopy, key) }
	ui.Column().Key("layout-group").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		ui.Text(func() string {
			if h.side() == taskcard.Received {
				return taskCopy(c.Locale(), "GroupReceived")
			}
			return taskCopy(c.Locale(), "GroupSent")
		}).Style(chatCaption(), style.FontWeight(500))
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(h.presented.Get, func(session string) {
				var tasks []picker.SelectOption
				for i := range h.Records {
					r := &h.Records[i]
					if r.Envelope.SourceID == session {
						tasks = append(tasks, picker.SelectOption{ID: r.Envelope.ID, Label: r.Envelope.Title})
					}
				}
				if len(tasks) > 1 {
					picker.Select(h.selection, tasks, picker.SelectOptions{
						Label:    live("TaskSelection"),
						OnChange: func() { h.Selected = h.selection.Peek() },
					})
				}
			})
			checkbox.Checkbox(h.Narrow, checkbox.Options{Label: live("Narrow")})
		})
	})
	labels := []string{"Unknown", "Dispatched", "Queued", "Running", "Returned", "Failed", "Interrupted", "Canceled"}
	choices := func() []picker.SelectOption {
		locale := c.Locale()
		out := make([]picker.SelectOption, 0, len(labels))
		for phase, key := range labels {
			out = append(out, picker.SelectOption{ID: strconv.Itoa(phase), Label: taskCopy(locale, key)})
		}
		return out
	}
	ui.DynamicOn(h.current, func(r *dispatchRecord) {
		if r == nil {
			return
		}
		phase := ui.NewSignal("")
		attention, unread := ui.NewSignal(false), ui.NewSignal(false)
		obs := r.observation()
		readers.WatchAny(func() any { return obs() }, func(next, _ any) {
			fact := next.(taskcard.Observation)
			phase.Set(strconv.Itoa(int(fact.Phase)))
			attention.Set(fact.Attention)
			unread.Set(fact.Unread)
		})
		// A control edits one field of the latest receipt, even when a new
		// snapshot was delivered before the other controls refreshed.
		publish := func(change func(*taskcard.Observation)) {
			if h.current() != r {
				return
			}
			fact := r.Fact
			change(&fact)
			r.publish(fact)
		}
		ui.Column().Key("observation-group").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(live("GroupObservation")).Style(chatCaption(), style.FontWeight(500))
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				picker.Select(phase, choices, picker.SelectOptions{Label: live("Status"), OnChange: func() {
					if value, err := strconv.Atoi(phase.Peek()); err == nil {
						publish(func(f *taskcard.Observation) { f.Phase = taskcard.Phase(value) })
					}
				}})
				checkbox.Checkbox(attention, checkbox.Options{Label: live("Attention")}).OnChange(func() {
					publish(func(f *taskcard.Observation) { f.Attention = attention.Peek() })
				})
				checkbox.Checkbox(unread, checkbox.Options{Label: live("Unread")}).OnChange(func() {
					publish(func(f *taskcard.Observation) { f.Unread = unread.Peek() })
				})
			})
		})
	})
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
	code := compiledExample("TaskCard-01")
	if taskcard.Side(index) == taskcard.Received {
		code = compiledExample("TaskCard-02")
	}
	host := s.taskcardHost(s.locale, index)
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    taskCopy(s.locale, "Usage"),
			Preview:  func(_ float32) { renderDispatchHost(host) },
			Settings: func() { host.controls() },
		}},
		Code: code,
	}
}

func taskcardCatalogEntry(index int) CatalogEntry {
	key := []string{"Sent", "Received"}[index]
	return CatalogEntry{Index: 720 + index, ID: []string{"taskcard-sent", "taskcard-received"}[index], Name: taskCopy("zh-Hans", key+"Title"), ShortName: taskCopy("zh-Hans", key+"Title"), Purpose: taskCopy("zh-Hans", "Purpose"), NavigationGroup: "AI 组件", NavigationModule: "派工卡片", Category: "反馈与状态", Topic: "task-card", Guide: "task-card", sourceFile: "taskcard.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.taskcardSections(index) }}
}
