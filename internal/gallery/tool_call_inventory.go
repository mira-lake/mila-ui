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
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

// Sections organize the catalog only. Recorded turns retain source order.
type toolCatalogSection int

const (
	fileTools toolCatalogSection = iota
	runtimeTools
	agentTools
	webTools
	deliveryTools
	humanEvents
	sessionEvents
	serviceEvents
	hostDispatch
	hostEvents
)

var toolCatalogSections = [...]struct{ family, title string }{
	fileTools:     {"native", "callSectionFiles"},
	runtimeTools:  {"native", "callSectionRuntime"},
	agentTools:    {"native", "callSectionAgents"},
	webTools:      {"native", "callSectionWeb"},
	deliveryTools: {"native", "callSectionDelivery"},
	humanEvents:   {"semantic", "callSectionDecisions"},
	sessionEvents: {"semantic", "callSectionSession"},
	serviceEvents: {"semantic", "callSectionEvents"},
	hostDispatch:  {"host", "callSectionDispatch"},
	hostEvents:    {"host", "callSectionHost"},
}

type recordedToolHead struct {
	section toolCatalogSection
	key     string
	icon    func() *ui.SVG
}

var recordedToolHeads = [...]recordedToolHead{
	{fileTools, "callTraceRead", icons.FileText},
	{runtimeTools, "callCommand", icons.Terminal},
	{fileTools, "callHeadEdit", icons.FilePenLine},
	{humanEvents, "callHeadPermission", icons.Shield},
	{sessionEvents, "callPlanName", icons.ListTodo},
	{humanEvents, "callHeadAsk", icons.MessageCircle},
	{humanEvents, "callHeadSecret", icons.KeyRound},
	{sessionEvents, "callHeadApproach", icons.Sparkles},
	{sessionEvents, "callHeadPlanMode", icons.Map},
	{sessionEvents, "callHeadMode", icons.Map},
	{hostDispatch, "callHeadTask", icons.Send},
	{fileTools, "callHeadWorktree", icons.GitBranch},
	{runtimeTools, "callHeadSkill", icons.BookOpen},
	{fileTools, "callHeadList", icons.Folder},
	{fileTools, "callHeadGlob", icons.FolderSearch},
	{fileTools, "callHeadLookup", icons.Search},
	{agentTools, "callHeadDirectory", icons.Users},
	{hostDispatch, "callHeadDelegate", icons.Send},
	{agentTools, "callHeadAgent", icons.Users},
	{agentTools, "callHeadMessage", icons.Send},
	{webTools, "callHeadWebSearch", icons.Globe},
	{webTools, "callHeadFetch", icons.Link},
	{runtimeTools, "callHeadResources", icons.Database},
	{runtimeTools, "callHeadMcp", icons.Plug},
	{runtimeTools, "callHeadUnrecognized", icons.Box},
	{sessionEvents, "callHeadCompact", icons.Layers},
	{sessionEvents, "callHeadRecap", icons.BookOpenText},
	{deliveryTools, "callHeadProposal", icons.Lightbulb},
	{fileTools, "callHeadWrite", icons.FilePenLine},
	{fileTools, "callHeadDelete", icons.Trash2},
	{fileTools, "callHeadNotebook", icons.BookOpen},
	{webTools, "callHeadDesign", icons.PanelsTopLeft},
	{webTools, "callHeadImageGen", icons.Image},
	{webTools, "callHeadImageView", icons.Image},
	{webTools, "callHeadBrowser", icons.Globe},
	{runtimeTools, "callHeadWorkflow", icons.Workflow},
	{runtimeTools, "callHeadTime", icons.Clock},
	{agentTools, "callHeadSchedule", icons.Clock},
	{agentTools, "callHeadMonitor", icons.Activity},
	{agentTools, "callHeadWait", icons.Clock},
	{deliveryTools, "callHeadArtifact", icons.Package},
	{deliveryTools, "callHeadReport", icons.ClipboardList},
	{deliveryTools, "callHeadChannel", icons.Bell},
	{serviceEvents, "callHeadNotify", icons.Bell},
	{serviceEvents, "callHeadServerError", icons.CircleAlert},
	{hostEvents, "callHeadRetry", icons.RotateCw},
}

func (h recordedToolHead) categoryID() string {
	switch h.key {
	case "callTraceRead", "callHeadList", "callHeadSkill", "callHeadImageView":
		return "read"
	case "callHeadGlob", "callHeadLookup":
		return "search"
	case "callHeadEdit", "callHeadWrite", "callHeadDelete", "callHeadWorktree", "callHeadNotebook":
		return "edit"
	case "callCommand", "callHeadWorkflow":
		return "command"
	case "callHeadWebSearch", "callHeadFetch", "callHeadBrowser", "callHeadDesign":
		return "web"
	case "callHeadResources", "callHeadMcp":
		return "mcp"
	case "callHeadTask", "callHeadDelegate", "callHeadAgent", "callHeadDirectory", "callHeadMessage", "callHeadMonitor", "callHeadWait":
		return "agent"
	case "callHeadApproach":
		return "think"
	case "callPlanName", "callHeadPlanMode", "callHeadProposal":
		return "plan"
	case "callHeadImageGen", "callHeadArtifact", "callHeadReport":
		return "media"
	case "callHeadPermission", "callHeadAsk", "callHeadSecret":
		return "interaction"
	case "callHeadCompact", "callHeadRecap", "callHeadRetry", "callHeadMode", "callHeadTime", "callHeadSchedule", "callHeadChannel", "callHeadNotify", "callHeadServerError":
		return "system"
	default:
		return "other"
	}
}

func isContextReceipt(key string) bool {
	return key == "callHeadCompact" || key == "callHeadRecap"
}

func isStandaloneQuestionCard(key string) bool {
	return key == "callHeadAsk"
}

func isTopLevelToolCard(key string) bool {
	return isContextReceipt(key) || isStandaloneQuestionCard(key)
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
	Dispatch     *taskcard.Attempt
	Related      *inventoryMaterial
	Execution    *sessionEntry
	Compaction   *recordedCompaction
	planMode     *recordedPlanMode
	approval     commandApproval
	question     *recordedQuestion
	eventMessage string
	retry        *capacityRetry
	recap        *recapResult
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
		m.planMode = planModeReceipt(m)
		if key == "callHeadPermission" {
			for _, payload := range []string{m.Input, m.Output} {
				decodeRecord(payload, &m.approval)
			}
		}
		if key == "callHeadAsk" {
			for q := &m; q != nil; q = q.Related {
				q.question = &recordedQuestion{}
				for _, payload := range []string{q.Input, q.Output} {
					decodeRecord(payload, q.question)
				}
				q.question.canDecline = q.Tool == "elicitation" && q.question.ResponseCapability == "live"
			}
		}
		if m.Plan != nil {
			decodeRecord(m.Output, &m.Plan.steps)
		}
		switch key {
		case "callHeadSecret":
			var request, receipt struct{ StartedAt, CompletedAt string }
			decodeRecord(m.Input, &request)
			decodeRecord(m.Output, &receipt)
			m.StartedAt, m.CompletedAt = request.StartedAt, receipt.CompletedAt
		case "callHeadRecap":
			if m.Output != "" {
				m.recap = &recapResult{}
				decodeRecord(m.Output, m.recap)
			}
		case "callHeadRetry":
			m.retry = readCapacityRetry(m)
		case "callHeadNotify", "callHeadServerError":
			var receipt struct{ Summary, Message string }
			decodeRecord(m.Output, &receipt)
			if key == "callHeadNotify" {
				m.eventMessage = receipt.Summary
			} else {
				m.eventMessage = receipt.Message
			}
		}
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
	return toolCatalogSections[r.section].family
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

func (m inventoryMaterial) headerSummary(locale string) string {
	if m.Compaction != nil {
		return compactionShort(m.Compaction.Before) + " → " + compactionShort(m.Compaction.After)
	}
	if m.recap != nil && m.recap.Summary != "" {
		return m.recap.Summary
	}
	if m.eventMessage != "" {
		return m.eventMessage
	}
	if m.Tool == "secret_request" {
		return m.Provider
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
	if m.retry != nil {
		return m.retry.summary(locale)
	}
	return m.Summary
}

func inventoryStatus(m inventoryMaterial) string {
	if m.question != nil {
		return m.question.receipt()
	}
	if k, _ := stoppedToolOutcome(m.Status); k != "" {
		return k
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
	case "submitted":
		return "callInventorySubmitted"
	case "accepted":
		return "callTaskAccepted"
	case "running":
		return "callBusy"
	case "waiting", "pending":
		switch m.Tool {
		case "approval_request":
			return "callWaiting"
		case "elicitation", "request_user_input", "request_user_input_async":
			return "callNeedsAnswer"
		case "secret_request":
			return "callNeedsInput"
		}
		return "callAwaitingTool"
	default:
		return "callInventoryRecorded"
	}
}

func (d *toolCallDemo) renderMaterial(c *ui.Context, head recordedToolHead, nameWidth float32, classified bool, frame toolReplayFrame) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	if classified && head.section == hostDispatch {
		d.renderDispatch(c.Key(head.key), head, nameWidth)
		return
	}
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	m := inventoryMaterials[head.key]
	key := "inventory/" + head.key
	state := d.replay[key]
	if state == nil {
		state = &sessionRowState{}
		d.replay[key] = state
	}
	prefs := &d.iconSettings
	if head.key == "callHeadPermission" && classified {
		d.commandApproval.render(c, nameWidth, m, state, prefs)
		return
	}
	if head.key == "callHeadRecap" && classified {
		d.recap.render(c.Key(head.key), nameWidth, m, prefs, frame)
		return
	}
	if m.Compaction != nil && classified {
		d.compaction.render(c, nameWidth, m, prefs, frame)
		return
	}
	if head.key == "callHeadSecret" && classified {
		d.secretRequest.render(c, nameWidth, m, prefs)
		return
	}
	if head.key == "callHeadAsk" && classified {
		if d.questions == nil {
			d.questions = make(map[string]*questionReplay)
		}
		for source := &m; source != nil; source = source.Related {
			r := d.questions[source.Event]
			if r == nil {
				r = &questionReplay{}
				d.questions[source.Event] = r
			}
			r.render(c, nameWidth, source, prefs, frame)
		}
		return
	}
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), NameWidth: nameWidth, Name: text(head.nameKey()), Summary: m.headerSummary(c.Locale()), Icon: head.icon(), IconColor: prefs.colorForCategory(c.Theme(), head.categoryID()), BusyIconAccent: prefs.busyIconAccentEnabled()}
	if classified {
		switch head.key {
		case "callTraceRead":
			path, src := m.Summary, m.Output
			o.OpenSummaryLabel = text("callOpenFile") + " · " + path
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Mode: toolCallFileViewSource})
			}
		case "callHeadEdit":
			path, diffBody := m.Summary, m.Input
			stats := countDiffStats(diffBody)
			src := reconstructSourceFromDiff(diffBody)
			o.DiffStats = stats
			o.OpenSummaryLabel = text("callOpenFile") + " · " + path
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Diff: diffBody, Stats: stats, Mode: toolCallFileViewSource})
			}
			o.TrailingAction = makeFileDiffAction(c.Locale(), path, func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Diff: diffBody, Stats: stats, Mode: toolCallFileViewDiff})
			})
		case "callHeadWrite":
			path := m.Summary
			_, body, _ := strings.Cut(m.Input, "\n")
			if body == "" {
				body = m.Input
			}
			var stats *card.ToolCallDiffStats
			if n := countTextLines(body); n > 0 {
				stats = &card.ToolCallDiffStats{Added: n}
			}
			diffBody := "+++ " + path + "\n+" + strings.ReplaceAll(strings.TrimSuffix(body, "\n"), "\n", "\n+")
			o.DiffStats = stats
			o.OpenSummaryLabel = text("callOpenFile") + " · " + path
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: body, Diff: diffBody, Stats: stats, Mode: toolCallFileViewSource})
			}
			o.TrailingAction = makeFileDiffAction(c.Locale(), path, func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: body, Diff: diffBody, Stats: stats, Mode: toolCallFileViewDiff})
			})
		}
	}
	if classified && m.Equivalent {
		o.ExpandedSummary = m.Tool
	}
	statusKey := inventoryStatus(m)
	o.Status = text(statusKey)
	if statusKey == "callAwaitingTool" {
		o.StatusIcon = icons.Circle()
	} else {
		applyToolCallOutcome(c, &o, m.Status)
	}
	if m.Plan != nil {
		o.ResultMark = toolCallPlanMark(c, m.Plan.steps.completed(), len(m.Plan.steps))
	}
	if classified && m.retry != nil {
		d.retryReplay.render(c.Key(head.key), state, o, m, frame)
		return
	}
	if classified && (head.key == "callHeadNotify" || head.key == "callHeadServerError") {
		o.ExpandedSummary = m.Provider
		o.Detail = func() { renderEventMessage(c, m, o.Summary) }
		card.ToolCall(c.Key(head.key), &state.open, o)
		return
	}
	o.Detail = func() {
		if classified && m.planMode != nil {
			m.planMode.render(c)
			return
		}
		if !classified {
			ui.Text(c, m.Provider+" · "+m.Tool).FontSize(12).FontWeight(600)
			ref := m.Session + " / " + m.Event
			ui.Text(c, ref).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Tooltip(ref)
			if m.Equivalent {
				ui.Text(c, text("callInventoryEquivalent")).FontSize(11).TextColor(c.Theme().TextMuted)
			}
			switch m.Origin {
			case "capture":
				ui.Text(c, text(" · ")).FontSize(11).TextColor(c.Theme().TextMuted)
			case "integration":
				ui.Text(c, text("callHostCapture")).FontSize(11).TextColor(c.Theme().TextMuted)
			case "probe":
				ui.Text(c, m.Provider+" · "+text("callInventoryProtocol")).FontSize(11).TextColor(c.Theme().TextMuted)
			}
			if record := m.Compaction; record != nil {
				ui.Text(c, compactionTokens(record.Before)+" → "+compactionTokens(record.After)+" tokens").FontSize(13).FontFeatures("tnum")
			}
		}
		if classified && m.Plan != nil {
			m.Plan.steps.render(c)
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
	if m.recap != nil {
		o.ExpandedSummary = m.Provider
		card.Recap(c.Key(head.key), &d.indexRecap, o)
		return
	}
	card.ToolCall(c.Key(head.key), &state.open, o)
}

func toolCatalogNameWidth(c *ui.Context, family string) float32 {
	var width float32
	for _, h := range recordedToolHeads {
		if h.family() != family {
			continue
		}
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), h.nameKey()), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	return width
}

func (d *toolCallDemo) renderInventory(c *ui.Context) {
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(12).Children(func() {
		for _, family := range toolCallFamilies {
			count := 0
			for _, h := range recordedToolHeads {
				if h.family() == family.id && !isTopLevelToolCard(h.key) {
					count++
				}
			}
			width := toolCatalogNameWidth(c, family.id)
			d.renderCatalogGroup(c, "index/"+family.id, family.title, count, func() {
				for section, spec := range toolCatalogSections {
					if spec.family != family.id {
						continue
					}
					ui.Text(c.Key(spec.title), galleryText(c.Locale(), spec.title)).Role(ui.RoleHeading).
						Padding(8, 0, 4).FontSize(12).FontWeight(600).TextColor(c.Theme().TextMuted)
					for _, h := range recordedToolHeads {
						if int(h.section) == section && !isTopLevelToolCard(h.key) {
							d.renderMaterial(c, h, width, false, toolReplayFrame{})
						}
					}
				}
			})
			if family.id == toolCatalogSections[humanEvents].family {
				d.renderStandaloneQuestions(c, width, false, toolReplayFrame{})
			}
			if family.id == toolCatalogSections[sessionEvents].family {
				d.renderContextReceipts(c, width, false, toolReplayFrame{})
			}
		}
	})
}

func (d *toolCallDemo) renderStandaloneQuestions(c *ui.Context, width float32, interactive bool, frame toolReplayFrame) {
	for _, h := range recordedToolHeads {
		if isStandaloneQuestionCard(h.key) {
			d.renderMaterial(c, h, width, interactive, frame)
		}
	}
	if interactive {
		d.renderQuestionSeries(c, width, frame)
	}
}

func (d *toolCallDemo) renderContextReceipts(c *ui.Context, width float32, interactive bool, frame toolReplayFrame) {
	for _, h := range recordedToolHeads {
		if isContextReceipt(h.key) {
			d.renderMaterial(c, h, width, interactive, frame)
		}
	}
}
