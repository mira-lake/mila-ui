package gallery

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskcard"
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

var terrainPreviewImage = sync.OnceValue(func() ui.ImageSource {
	raw, err := browserPreviewFiles.ReadFile("preview-assets/light-384.png")
	if err != nil {
		panic(err)
	}
	img, err := ui.DecodeImage(raw)
	if err != nil {
		panic(err)
	}
	return img
})

type inventoryMaterial struct {
	Provider, Session, Event, Tool string
	Summary, Input, Output, Status string
	StartedAt, CompletedAt         string
	Equivalent                     bool
	Plan                           *struct {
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
	case "exec_command", "git worktree add":
		return "sh"
	case "exec_command · Python / Jupyter":
		return "python"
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

func (d *toolCallDemo) renderMaterial(head recordedToolHead, nameWidth float32, classified bool, frame toolReplayFrame) {
	d.renderRecord(head, inventoryMaterials[head.key], nameWidth, classified, frame)
}

func (d *toolCallDemo) renderRecord(head recordedToolHead, m inventoryMaterial, nameWidth float32, classified bool, frame toolReplayFrame) {
	c := ui.Current()
	if classified && head.section == hostDispatch {
		d.renderDispatch(head, nameWidth)
		return
	}
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	key := "inventory/" + head.key
	state := d.replay[key]
	if state == nil {
		state = &sessionRowState{}
		d.replay[key] = state
	}
	prefs := &d.iconSettings
	if head.key == "callHeadPermission" && classified {
		d.commandApproval.render(nameWidth, m, state, prefs)
		return
	}
	if head.key == "callHeadRecap" && classified {
		d.recap.render(nameWidth, m, prefs, frame)
		return
	}
	if m.Compaction != nil && classified {
		d.compaction.render(nameWidth, m, prefs, frame)
		return
	}
	if head.key == "callHeadSecret" && classified {
		group := d.groups["family/"+toolCatalogSections[head.section].title]
		d.secretRequest.render(nameWidth, m, prefs, group)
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
			r.render(nameWidth, source, prefs, frame)
		}
		return
	}
	summaryText := func() string { return m.headerSummary(c.Locale()) }
	catID := head.categoryID()
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: liveGallery(head.nameKey()), Summary: summaryText, Icon: head.icon(), BusyIconAccent: prefs.readBusyAccent}
	if classified {
		switch head.key {
		case "callTraceRead":
			path, src := m.Summary, m.Output
			o.OpenSummaryLabel = func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + path }
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Mode: toolCallFileViewSource})
			}
		case "callHeadEdit":
			path, diffBody := m.Summary, m.Input
			stats := countDiffStats(diffBody)
			src := reconstructSourceFromDiff(diffBody)
			if stats != nil {
				o.DiffStats = func() *card.ToolCallDiffStats { return stats }
			}
			o.OpenSummaryLabel = func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + path }
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Diff: diffBody, Stats: stats, Mode: toolCallFileViewSource})
			}
			o.TrailingAction = func() *card.ToolCallAction {
				return makeFileDiffAction(c.Locale(), path, func() {
					d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: src, Diff: diffBody, Stats: stats, Mode: toolCallFileViewDiff})
				})
			}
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
			if stats != nil {
				o.DiffStats = func() *card.ToolCallDiffStats { return stats }
			}
			o.OpenSummaryLabel = func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + path }
			o.OnOpenSummary = func() {
				d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: body, Diff: diffBody, Stats: stats, Mode: toolCallFileViewSource})
			}
			o.TrailingAction = func() *card.ToolCallAction {
				return makeFileDiffAction(c.Locale(), path, func() {
					d.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: body, Diff: diffBody, Stats: stats, Mode: toolCallFileViewDiff})
				})
			}
		}
	}
	if classified && m.Equivalent {
		o.ExpandedSummary = prop.Str(m.Tool)
	}
	statusKey := inventoryStatus(m)
	o.Status = liveGallery(statusKey)
	o.CompactStatus = func() string { return toolCallCompactStatus(c.Locale(), statusKey) }
	if statusKey == "callAwaitingTool" {
		o.StatusIcon = icons.Circle
	} else {
		applyToolCallOutcome(&o, m.Status)
	}
	if m.Plan != nil {
		o.ResultMark = toolCallPlanMark(m.Plan.steps.completed(), len(m.Plan.steps))
	}
	if classified && m.retry != nil {
		d.retryReplay.render(state, catID, o, m, prefs, frame)
		return
	}
	if classified && (head.key == "callHeadNotify" || head.key == "callHeadServerError") {
		o.ExpandedSummary = prop.Str(m.Provider)
		eventMsg := m.eventMessage
		if eventMsg == "" {
			eventMsg = m.Summary
		}
		o.Detail = func() { renderEventMessage(m, eventMsg) }
		prefs.mountToolCall(catID, toolOpen(&state.open), o)
		return
	}
	o.Detail = func() {
		if classified && m.planMode != nil {
			m.planMode.render()
			return
		}
		if !classified {
			ui.Text(m.Provider+" · "+m.Tool).Style(s.FontSize(12), s.FontWeight(600))
			ref := m.Session + " / " + m.Event
			ui.Text(ref).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…")).Tooltip(ref)
			if m.Equivalent {
				ui.Text(liveGallery("callInventoryEquivalent")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}

			if record := m.Compaction; record != nil {
				ui.Text(compactionTokens(record.Before)+" → "+compactionTokens(record.After)+" tokens").Style(s.FontSize(13), s.FontFeatures("tnum"))
			}
		}
		if classified && m.Plan != nil {
			m.Plan.steps.render()
			return
		}
		if m.Input != "" {
			state.input("in", m.inputLanguage(), m.Input)
		}
		if head.key == "callHeadApproach" {
			state.reasoning(m.Output, sessionRunning(m.Status))
		} else {
			if head.key == "callHeadImageView" {
				ui.Image(terrainPreviewImage).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(240)).Label(m.Summary)
			}
			state.feedback("out", "", m.Output)
		}
		if classified {
			return
		}
		if related := m.Related; related != nil {
			ui.Text(related.Provider+" · "+related.Tool).Style(s.FontSize(12), s.FontWeight(600))
			reference := related.Session + " / " + related.Event
			ui.Text(reference).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…")).Tooltip(reference)
			state.input("related-in", related.inputLanguage(), related.Input)
			state.feedback("related-out", "", related.Output)
		}
		if head.customInteraction() {
			ui.Text(liveGallery("callInventoryAuthoredMark")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			if head.key == "callPlanName" {
				ui.DynamicOn(c.Locale, func(locale string) {
					steps := exercisePlan(locale, 2)
					ui.Text(steps.summary(locale, nil)).Style(s.FontSize(13), s.FontWeight(600))
					steps.render()
				})
			} else {
				ui.Text(liveGallery(head.key+"Target")).Style(s.FontSize(13), s.FontWeight(600))
				ui.Text(liveGallery(head.key + "Detail")).Style(s.FontSize(13))
			}
		}
	}
	if m.recap != nil {
		o.ExpandedSummary = prop.Str(m.Provider)
		ui.DynamicOn(func() toolCallChromeKey { return prefs.readChrome(catID) }, func(k toolCallChromeKey) {
			cur := o
			cur.Style, cur.IconTone, cur.IconTint = k.style, k.tone, k.tint
			card.Recap(&d.indexRecap, cur)
		})
		return
	}
	prefs.mountToolCall(catID, toolOpen(&state.open), o)
}

func toolCatalogNameWidth(family string) float32 {
	c := ui.Current()
	font := ui.Untrack(c.Theme).Font
	var width float32
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, h := range recordedToolHeads {
			if h.family() != family {
				continue
			}
			w := ui.ShapeRichText([]ui.Span{{Text: galleryText(locale, h.nameKey())}}, s.Of(s.Font(font), s.FontSize(13), s.FontWeight(600)), 0).Width
			width = max(width, float32(math.Ceil(float64(w))))
		}
	}
	return width
}

func (d *toolCallDemo) renderInventory() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.MinWidth(0), s.Gap(12)).Children(func() {
		for _, family := range toolCallFamilies {
			count := 0
			for _, h := range recordedToolHeads {
				if h.family() == family.id && !isTopLevelToolCard(h.key) {
					count++
				}
			}
			width := toolCatalogNameWidth(family.id)
			d.renderCatalogGroup("index/"+family.id, family.title, count, func() {
				for section, spec := range toolCatalogSections {
					if spec.family != family.id {
						continue
					}
					ui.Text(liveGallery(spec.title)).Key(spec.title).Role(ui.RoleHeading).
						Style(s.Padding(8, 0, 4, 0), s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
					for _, h := range recordedToolHeads {
						if int(h.section) == section && !isTopLevelToolCard(h.key) {
							d.renderMaterial(h, width, false, toolReplayFrame{})
						}
					}
				}
			})
			if family.id == toolCatalogSections[humanEvents].family {
				d.renderStandaloneQuestions(width, false, toolReplayFrame{})
			}
			if family.id == toolCatalogSections[sessionEvents].family {
				d.renderContextReceipts(width, false, toolReplayFrame{})
			}
		}
	})
}

func (d *toolCallDemo) renderStandaloneQuestions(width float32, interactive bool, frame toolReplayFrame) {
	for _, h := range recordedToolHeads {
		if isStandaloneQuestionCard(h.key) {
			d.renderMaterial(h, width, interactive, frame)
		}
	}
	if interactive {
		d.renderQuestionSeries(width, frame)
	}
}

func (d *toolCallDemo) renderContextReceipts(width float32, interactive bool, frame toolReplayFrame) {
	for _, h := range recordedToolHeads {
		if isContextReceipt(h.key) {
			d.renderMaterial(h, width, interactive, frame)
		}
	}
}
