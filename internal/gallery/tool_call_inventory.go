package gallery

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type recordedToolHead struct {
	key  string
	icon func() *ui.SVG
}

var recordedToolHeads = [...]recordedToolHead{
	{"callTraceRead", icons.FileText},
	{"callCommand", icons.Terminal},
	{"callHeadEdit", icons.FilePenLine},
	{"callHeadPermission", icons.Shield},
	{"callPlanName", icons.ListTodo},
	{"callHeadAsk", icons.MessageCircle},
	{"callHeadSecret", icons.KeyRound},
	{"callHeadApproach", icons.Sparkles},
	{"callHeadPlanMode", icons.Map},
	{"callHeadTask", icons.ListTodo},
	{"callHeadWorktree", icons.GitBranch},
	{"callHeadSkill", icons.BookOpen},
	{"callHeadList", icons.Folder},
	{"callHeadGlob", icons.FolderSearch},
	{"callHeadLookup", icons.Search},
	{"callHeadDirectory", icons.Users},
	{"callHeadDelegate", icons.Users},
	{"callHeadAgent", icons.Users},
	{"callHeadMessage", icons.Send},
	{"callHeadWebSearch", icons.Globe},
	{"callHeadFetch", icons.Link},
	{"callHeadResources", icons.Database},
	{"callHeadMcp", icons.Plug},
	{"callHeadUnrecognized", icons.Box},
	{"callHeadCompact", icons.Layers},
	{"callHeadProposal", icons.Lightbulb},
	{"callHeadWrite", icons.FilePenLine},
	{"callHeadDelete", icons.Trash2},
	{"callHeadNotebook", icons.BookOpen},
	{"callHeadDesign", icons.PanelsTopLeft},
	{"callHeadImageGen", icons.Image},
	{"callHeadImageView", icons.Image},
	{"callHeadBrowser", icons.Globe},
	{"callHeadWorkflow", icons.Workflow},
	{"callHeadTime", icons.Clock},
	{"callHeadSchedule", icons.Clock},
	{"callHeadMonitor", icons.Activity},
	{"callHeadWait", icons.Clock},
	{"callHeadMode", icons.Repeat},
	{"callHeadArtifact", icons.Package},
	{"callHeadReport", icons.ClipboardList},
	{"callHeadChannel", icons.Bell},
	{"callHeadNotify", icons.Bell},
	{"callHeadServerError", icons.CircleAlert},
	{"callHeadRetry", icons.RotateCw},
}

//go:embed recordings/inventory.json
var inventoryJSON []byte

//go:embed recordings/tool-run-view.png
var toolRunViewPNG []byte

var capturedToolImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(toolRunViewPNG)
	if err != nil {
		panic(err)
	}
	return img
})

type inventoryMaterial struct {
	Origin, Provider, Session, Event, Tool string
	Summary, Input, Output, Status         string
	StartedAt, CompletedAt                 string
	Equivalent                             bool
	Plan                                   *struct {
		PreviousSteps toolPlanSteps
		steps         toolPlanSteps
	}
	Related    *inventoryMaterial
	Execution  *sessionEntry
	Compaction *recordedCompaction
	planMode   *recordedPlanMode
	approval   commandApproval
	question   *recordedQuestion
	facts      []toolCallFact
}

func (m inventoryMaterial) inputLanguage() string {
	switch m.Tool {
	case "exec_command", "exec_command · Python / Jupyter", "git worktree add", "publish-web.py":
		return "sh"
	}
	return ""
}

var inventoryMaterials = func() map[string]inventoryMaterial {
	var materials map[string]inventoryMaterial
	if err := json.Unmarshal(inventoryJSON, &materials); err != nil {
		panic(err)
	}
	for key, m := range materials {
		if key == "callHeadPlanMode" {
			m.planMode = &recordedPlanMode{}
			if err := json.Unmarshal([]byte(m.Output), m.planMode); err != nil {
				panic(err)
			}
		}
		if key == "callHeadPermission" {
			for _, payload := range []string{m.Input, m.Output} {
				if err := json.Unmarshal([]byte(payload), &m.approval); err != nil {
					panic(err)
				}
			}
		}
		if key == "callHeadAsk" {
			for q := &m; q != nil; q = q.Related {
				q.question = &recordedQuestion{}
				for _, payload := range []string{q.Input, q.Output} {
					if err := json.Unmarshal([]byte(payload), q.question); err != nil {
						panic(err)
					}
				}
				q.question.canDecline = q.Tool == "elicitation" && q.question.ResponseCapability == "live"
			}
		}
		if m.Plan != nil {
			if err := json.Unmarshal([]byte(m.Output), &m.Plan.steps); err != nil {
				panic(err)
			}
		}
		m.facts = inventoryFacts(key, m)
		materials[key] = m
	}
	return materials
}()

func (r recordedToolHead) nameKey() string {
	if strings.HasPrefix(r.key, "callHead") {
		return r.key + "Name"
	}
	return r.key
}

func (r recordedToolHead) family() string {
	switch r.key {
	case "callHeadRetry":
		return "host"
	case "callHeadPermission", "callPlanName", "callHeadAsk", "callHeadSecret",
		"callHeadApproach", "callHeadCompact", "callHeadMode", "callHeadPlanMode", "callHeadNotify", "callHeadServerError":
		return "semantic"
	default:
		return "native"
	}
}

// These interaction forms also have product-specific examples to compare
// with the recorded calls, even when the provider has a native source.
func (r recordedToolHead) customInteraction() bool {
	switch r.key {
	case "callHeadPermission", "callHeadSecret", "callHeadAsk", "callPlanName":
		return true
	}
	return false
}

func (h recordedToolHead) inCustomView(m inventoryMaterial) bool {
	return h.customInteraction() || m.Related != nil || m.Equivalent || m.Origin == "capture" || m.Origin == "probe" || m.Origin == "integration"
}

func (m inventoryMaterial) headerSummary(locale string) string {
	for _, fact := range m.facts {
		if fact.inHeader && strings.TrimSpace(fact.text) != "" {
			return fact.text
		}
	}
	if m.planMode != nil {
		return m.Provider
	}
	if m.Plan != nil {
		return m.Plan.steps.summary(locale, m.Plan.PreviousSteps)
	}
	if m.question != nil && m.question.Answer != "" {
		return m.Summary + " · " + m.question.Answer
	}
	if m.approval.Prompt != "" {
		count := 1 + strings.Count(strings.TrimRight(m.approval.Prompt, "\n"), "\n")
		return galleryText(locale, "callApprovalCommands", map[string]any{"count": count})
	}
	if m.Tool == "mila.capacity_retry" && len(m.facts) != 0 {
		parts := make([]string, 0, len(m.facts))
		for _, fact := range m.facts {
			parts = append(parts, fact.value(locale))
		}
		return strings.Join(parts, " · ")
	}
	if m.Origin == "capture" {
		return galleryText(locale, " · ") + " · " + m.Summary
	}
	return m.Summary
}

func inventoryStatus(m inventoryMaterial) string {
	if m.question != nil {
		return m.question.receipt()
	}
	switch m.Status {
	case "completed", "succeeded":
		return "callDone"
	case "failed":
		switch m.Tool {
		case "turn/completed":
			if strings.Contains(m.Output, "Selected model is at capacity.") {
				return "callCapacityReason"
			}
		case "bash":
			if strings.HasPrefix(m.Output, "Model tried to call unavailable tool") {
				return "callUnavailableTool"
			}
		}
		return "callSessionFailure"
	case "approved":
		if m.approval.Decision == "accept" {
			return "callApprovalAllowedOnce"
		}
		return "callAllowed"
	case "denied":
		return "callDenied"
	case "canceled", "cancelled":
		return "callHeadDeleteStatus"
	case "submitted":
		return "callInventorySubmitted"
	case "accepted":
		return "callTaskAccepted"
	case "running":
		return "callBusy"
	case "waiting", "pending":
		switch m.Tool {
		case "request_user_input_async":
			return "callNeedsAnswer"
		case "secret_request":
			return "callNeedsInput"
		}
		return "callWaiting"
	default:
		return "callInventoryRecorded"
	}
}

func (d *toolCallDemo) renderMaterial(c *ui.Context, head recordedToolHead, nameWidth float32) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	m := inventoryMaterials[head.key]
	key := "inventory/" + head.key
	state := d.replay[key]
	if state == nil {
		state = &sessionRowState{}
		d.replay[key] = state
	}
	if head.key == "callHeadPermission" && d.source == "families" {
		d.commandApproval.render(c, nameWidth, m, state)
		return
	}
	if m.Compaction != nil && d.source == "families" {
		d.compaction.render(c, nameWidth, m, state)
		return
	}
	if head.key == "callHeadSecret" && d.source == "families" {
		d.secretRequest.render(c, nameWidth, m)
		return
	}
	if head.key == "callHeadAsk" && d.source == "families" {
		if d.questions == nil {
			d.questions = make(map[string]*questionReplay)
		}
		for source := &m; source != nil; source = source.Related {
			r := d.questions[source.Event]
			if r == nil {
				r = &questionReplay{}
				d.questions[source.Event] = r
			}
			r.render(c, nameWidth, source)
		}
		return
	}
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: text(head.nameKey()), Summary: m.headerSummary(c.Locale()), Icon: head.icon()}
	if (m.Status == "waiting" || m.Status == "pending") && head.key != "callHeadPermission" && head.key != "callHeadAsk" && head.key != "callHeadSecret" {
		m.Status = "submitted"
	}
	o.Status = text(inventoryStatus(m))
	applyToolCallOutcome(c, &o, m.Status)
	if m.Plan != nil {
		o.ResultMark = toolCallPlanMark(c, m.Plan.steps.completed(), len(m.Plan.steps))
	}
	if d.source == "families" && (head.key == "callHeadNotify" || head.key == "callHeadServerError") {
		o.ExpandedSummary = m.Provider
		o.Detail = func() { renderEventMessage(c, m, o.Summary) }
		card.ToolCall(c.Key(head.key), &state.open, o)
		return
	}
	o.Detail = func() {
		classified := d.source == "families"
		if !classified {
			ui.Text(c, m.Provider+" · "+m.Tool).FontSize(12).FontWeight(600)
			ref := m.Session + " / " + m.Event
			ui.Text(c, ref).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Tooltip(ref)
		}
		if m.Equivalent {
			ui.Text(c, text("callInventoryEquivalent")).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		if m.Origin == "integration" {
			ui.Text(c, text("callHostCapture")).FontSize(11).TextColor(c.Theme().TextMuted)
		} else if m.Origin == "probe" {
			ui.Text(c, m.Provider+" · "+text("callInventoryProtocol")).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		if classified && head.family() != "native" && head.key != "callHeadApproach" {
			switch {
			case m.planMode != nil:
				m.planMode.render(c)
			case m.Plan != nil:
				m.Plan.steps.render(c)
			default:
				renderToolCallFacts(c, m)
			}
			return
		}
		if m.Input != "" {
			state.input(c, "in", m.inputLanguage(), m.Input)
		}
		if head.key == "callHeadApproach" {
			state.reasoning(c, m.Output, sessionRunning(m.Status))
		} else {
			if head.key == "callHeadImageView" {
				ui.Image(c, capturedToolImage()).FillWidth().Height(240).Fit(ui.Contain).Label(m.Summary)
			}
			state.feedback(c, "out", "", m.Output)
		}
		if classified {
			return
		}
		if related := m.Related; related != nil {
			source := " · "
			if related.Origin == "probe" {
				source = "callInventoryProtocol"
			} else if related.Origin == "history" {
				source = "callAskRelated"
			}
			ui.Text(c, text(source)+" · "+related.Provider+" · "+related.Tool).FontSize(12).FontWeight(600)
			reference := related.Session + " / " + related.Event
			ui.Text(c, reference).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Tooltip(reference)
			state.input(c, "related-in", related.inputLanguage(), related.Input)
			state.feedback(c, "related-out", "", related.Output)
		}
		if head.customInteraction() {
			ui.Text(c, text("callInventoryAuthoredMark")).FontSize(11).TextColor(c.Theme().TextMuted)
			if head.key == "callPlanName" {
				steps := exercisePlan(c.Locale(), 2)
				ui.Text(c, steps.summary(c.Locale(), nil)).FontSize(13).FontWeight(600)
				steps.render(c)
			} else {
				ui.Text(c, text(head.key+"Target")).FontSize(13).FontWeight(600)
				ui.Text(c, text(head.key+"Detail")).FontSize(13)
			}
		}
	}
	card.ToolCall(c.Key(head.key), &state.open, o)
}

func (d *toolCallDemo) renderInventory(c *ui.Context) {
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	text := func(k string) string { return galleryText(c.Locale(), k) }
	var width float32
	for _, h := range recordedToolHeads {
		w, _ := c.MeasureText(0, ui.Span{Text: text(h.nameKey()), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Padding(16).Gap(5).Children(func() {
		for _, h := range recordedToolHeads {
			if (d.source == "families" && h.family() != d.family) || (d.source == "reference" && d.reference == "authored" && !h.inCustomView(inventoryMaterials[h.key])) {
				continue
			}
			d.renderMaterial(c, h, width)
			if h.key == "callHeadApproach" && d.source == "families" {
				d.summary.render(c, width)
			}
		}
	})
	if d.source != "reference" || d.reference != "authored" {
		return
	}
	ui.Text(c, text("callInventoryExercises")).Padding(16, 16, 0).FontSize(13).FontWeight(600)
	d.renderExercise(c.Key("exercises"))
}
