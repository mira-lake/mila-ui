package gallery

import (
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

const composerConversationID = "composer-conversation"

const (
	conversationInlineHeight = 540
	// Leave room for two rows of controls and a short message above the draft.
	conversationReadingRoom  = 140
	conversationExpandedEdit = 540
)

type composerConversationMessage struct {
	id          int
	text        string
	attachments []string
}

var conversationExchanges = [...]struct{ request, response string }{
	{"composerOriginalSizeRequest", "composerConversationResponse"},
	{"composerConversationHistory1Request", "composerConversationHistory1Response"},
	{"composerConversationHistory2Request", "composerConversationHistory2Response"},
	{"composerConversationHistory3Request", "composerConversationHistory3Response"},
	{"composerConversationHistory4Request", "composerConversationHistory4Response"},
	{"composerConversationHistory5Request", "composerConversationHistory5Response"},
	{"composerConversationHistory6Request", "composerConversationHistory6Response"},
	{"composerConversationHistory7Request", "composerConversationHistory7Response"},
	{"composerConversationHistory8Request", "composerConversationHistory8Response"},
}

type composerConversationDemo struct {
	toolbar     composerToolbarDemo
	preferences composerInputPreferences
	tray        composerTopTray
	voice       composerVoice

	settingsOpen, readingHistory     *ui.Signal[bool]
	queuePaused                      bool
	suppressQueueFeedback            bool
	stageWidthKey                    string
	settingsScroll, transcriptScroll *ui.ScrollState
	editor                           *ui.TextAreaElement
	draftChrome                      *ui.Signal[float32]
	latestMessageID                  *ui.Signal[int]
	messages                         []composerConversationMessage
}

func (d *composerConversationDemo) hasQueuedWork() bool {
	return len(d.toolbar.Composer.OrchestrationBlocks()) > 0
}

func (d *composerConversationDemo) seed(locale string) {
	if d.toolbar.Seeded {
		return
	}
	if d.stageWidthKey == "" {
		d.stageWidthKey = "regular"
	}
	d.settingsOpen = ui.NewSignal(false)
	d.settingsScroll = ui.NewScrollState()
	d.transcriptScroll = ui.NewScrollState()
	d.readingHistory = ui.NewSignal(false)
	d.draftChrome = ui.NewSignal(float32(0))
	d.latestMessageID = ui.NewSignal(0)
	d.voice.changed = ui.NewSignal(0)
	d.preferences.DefaultShortcutKey = "enter"
	d.preferences.seed()
	d.toolbar.seed(locale)
	d.tray.reset(locale)
}

func (d *composerConversationDemo) close() {
	d.preferences.close()
	d.voice.close()
	d.toolbar.close()
	d.tray.close()
}

func (d *composerConversationDemo) composing() bool {
	return d.editor != nil && d.editor.Valid() && d.editor.Composing()
}

func (d *composerConversationDemo) appendMessage(msg composerConversationMessage) {
	msg.id = d.latestMessageID.Peek() + 1
	d.messages = append(d.messages, msg)
	d.latestMessageID.Set(msg.id)
}

func (d *composerConversationDemo) buildMessage(ev composer.SubmitEvent) composerConversationMessage {
	msg := composerConversationMessage{text: ev.Text}
	for _, file := range ev.Attachments {
		msg.attachments = append(msg.attachments, file.Name)
	}
	for _, paste := range ev.PastedSnippets {
		msg.attachments = append(msg.attachments, paste.Preview)
	}
	for _, att := range ev.DraftAttachments {
		msg.attachments = append(msg.attachments, att.Name)
	}
	return msg
}

func (d *composerConversationDemo) submit(ev composer.SubmitEvent, locale string) {
	defer d.tray.changed.Notify()
	d.toolbar.picker = nil
	d.voice.cancelRecording()
	state := &d.toolbar.Composer
	token, args := splitComposerCommand(ev.Text)
	switch {
	case token == "/compact" && args == "":
		state.ReplaceDraft("")
		d.requestCompaction(locale)
		return
	case d.tray.runUtility(locale, token, args):
		state.ReplaceDraft("")
		return
	}

	_, running := d.tray.workingExecution()
	compacting := d.toolbar.Compaction.Phase == contextmeter.ContextCompactionRunning
	shouldQueue := compacting || (ev.Mode != composer.SendModeSteer && (running || d.hasQueuedWork() || (d.preferences.QueueEnabled.Get() && d.queuePaused)))
	switch {
	case shouldQueue:
		state.EnqueueSubmission(ev)
		d.setQueueReceipt("queue-change", locale)
		if !running && !compacting && (!d.preferences.QueueEnabled.Get() || !d.queuePaused) {
			d.dispatchNext(false, locale)
		}
	default:
		d.appendMessage(d.buildMessage(ev))
		if !running {
			d.tray.startTurn()
		}
		d.tray.LastAction, d.tray.LastDetail = "sent", galleryText(locale, "composerConversationSent")
	}
	state.ClearDraft()
	d.toolbar.Files.Clear()
}

func (d *composerConversationDemo) queueFeedback(locale string) string {
	state := &d.toolbar.Composer
	messages := state.OrchestrationMessageCount()
	if messages == 0 {
		if block, ok := state.NextDispatchableBlock(); ok && block.Kind == composer.TurnBlockBarrier {
			return galleryText(locale, "composerConversationCompactQueued")
		}
		return ""
	}
	if !d.preferences.QueueEnabled.Get() {
		return galleryText(locale, "composerConversationQueuedFallback", map[string]any{"count": messages})
	}
	counts := map[string]any{
		"turns":    state.OrchestrationTurnCount(),
		"messages": messages,
	}
	counts["summary"] = i18n.TextFor(locale, "composerOrchSummary", counts)
	return galleryText(locale, "composerConversationQueue", counts)
}

func (d *composerConversationDemo) setQueueReceipt(action, locale string) {
	var detail string
	switch action {
	case "queue-change":
		detail = d.queueFeedback(locale)
	case "add-barrier":
		detail = galleryText(locale, "composerConversationCompactQueued")
	case "queue-pause":
		if !d.preferences.QueueEnabled.Get() {
			detail = d.queueFeedback(locale)
		} else if d.queuePaused {
			detail = composerOrchCopy(locale, "FeedbackQueuePaused")
		} else {
			detail = composerOrchCopy(locale, "FeedbackQueueResumed")
		}
	case "dispatch-paused":
		detail = composerOrchCopy(locale, "FeedbackDispatchPaused")
	case "reject-merge":
		detail = composerOrchCopy(locale, "FeedbackRejectBarrier")
	default:
		return
	}
	d.tray.LastAction, d.tray.LastDetail = action, detail
}

func (d *composerConversationDemo) requestCompaction(locale string) {
	defer d.tray.changed.Notify()
	d.toolbar.Composer.EnqueueBarrier("/compact")
	d.setQueueReceipt("add-barrier", locale)
	if _, running := d.tray.workingExecution(); !running && d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning {
		d.dispatchNext(false, locale)
	}
}

func (d *composerConversationDemo) dispatchNext(fromComplete bool, locale string) bool {
	defer d.tray.changed.Notify()
	if d.preferences.QueueEnabled.Get() && d.queuePaused {
		return false
	}
	if block, ok := d.toolbar.Composer.PopNextBlock(); ok {
		d.dispatch(block, false, fromComplete, locale)
		return true
	}
	if d.toolbar.Composer.HasActiveCheckout() {
		d.tray.WorkingExecKey = "waiting"
		d.setQueueReceipt("dispatch-paused", locale)
	}
	return false
}

func (d *composerConversationDemo) dispatch(block composer.TurnBlock, steer, fromComplete bool, locale string) {
	defer d.tray.changed.Notify()
	d.tray.LastAction = "dispatch"
	if block.Kind == composer.TurnBlockBarrier {
		d.tray.startTurn()
		d.toolbar.startCompaction(locale)
		d.tray.LastDetail = d.toolbar.LastDetail
		return
	}
	for _, queued := range block.Messages {
		msg := composerConversationMessage{text: queued.Text}
		for _, att := range queued.Attachments {
			msg.attachments = append(msg.attachments, att.Name)
		}
		d.appendMessage(msg)
	}
	if _, running := d.tray.workingExecution(); !running || !steer {
		d.tray.startTurn()
	}
	label := composerTurnBlockLabel(block, 36)
	switch {
	case steer:
		d.tray.LastDetail = galleryText(locale, "composerOrchFeedbackSteer", map[string]any{"label": label})
	case fromComplete:
		d.tray.LastDetail = galleryText(locale, "composerConversationHandoff", map[string]any{
			"round": strconv.Itoa(d.tray.Round),
			"label": label,
		})
	default:
		d.tray.LastDetail = galleryText(locale, "composerConversationDispatched", map[string]any{
			"round": strconv.Itoa(d.tray.Round),
			"label": label,
		})
	}
}

func composerTurnBlockLabel(block composer.TurnBlock, maxRunes int) string {
	raw := strings.TrimSpace(block.Label)
	if block.Kind == composer.TurnBlockMessage && len(block.Messages) > 0 {
		raw = strings.TrimSpace(block.Messages[0].Text)
	}
	raw = strings.Join(strings.Fields(raw), " ")
	if raw == "" {
		return "…"
	}
	if maxRunes <= 0 {
		return raw
	}
	cut := -1
	count := 0
	for i := range raw {
		if count == maxRunes-1 {
			cut = i
		}
		if count == maxRunes {
			if maxRunes == 1 {
				return "…"
			}
			return raw[:cut] + "…"
		}
		count++
	}
	return raw
}

var (
	composerConversationItemsMu    sync.RWMutex
	composerConversationItemsCache = map[string][]composer.CompletionItem{}
)

// composerConversationCompletionItems returns the cached read-only completion
// base list for the conversation composer in locale.
func composerConversationCompletionItems(locale string) []composer.CompletionItem {
	composerConversationItemsMu.RLock()
	if cached, ok := composerConversationItemsCache[locale]; ok {
		composerConversationItemsMu.RUnlock()
		return cached
	}
	composerConversationItemsMu.RUnlock()

	base := composerCompletionItems(locale)
	workspace := composerWorkspaceItems(locale)
	items := make([]composer.CompletionItem, 0, len(workspace)+12)
	for _, item := range base {
		if item.Trigger == composer.TriggerEntity {
			items = append(items, item)
		}
	}
	items = append(items, workspace...)
	items = append(items,
		composerCompletionFolder(locale, "../mila-ui/"),
		composerCompletionFile("../mila-ui/README.md"),
		composerPlanCommand(locale),
		composer.CompletionItem{
			ID: "cmd-goal", Trigger: composer.TriggerCommand, Label: "/goal", ShortToken: "goal",
			ArgHint: composerRailCopy(locale, "CmdGoalArg"), Description: composerRailCopy(locale, "CmdGoalDesc"),
		},
		composer.CompletionItem{
			ID: "cmd-compact", Trigger: composer.TriggerCommand, Label: "/compact", ShortToken: "compact",
			Description: composerCompletionCopy(locale, "CmdCompactDesc"),
		},
	)

	composerConversationItemsMu.Lock()
	if cached, ok := composerConversationItemsCache[locale]; ok {
		composerConversationItemsMu.Unlock()
		return cached
	}
	if len(composerConversationItemsCache) >= 64 {
		clear(composerConversationItemsCache)
	}
	composerConversationItemsCache[locale] = items
	composerConversationItemsMu.Unlock()
	return items
}

type composerConvCfg struct {
	collapseOnSubmit       bool
	escapeStop             composer.EscapeStopMode
	draftSlots             int
	draftPrev, draftNext   shortcut.Chord
	hidePreview            bool
	disableFolderDrillDown bool
	tagTint                theme.Tint
	usageMode              string
	queueEnabled           bool
	hideBatchCards         bool
}

func (d *composerConversationDemo) readCfg() composerConvCfg {
	db := d.preferences.draftBoxOptions()
	return composerConvCfg{
		collapseOnSubmit:       d.preferences.CollapseOnSubmit.Get(),
		escapeStop:             d.preferences.escapeStop(),
		draftSlots:             db.Slots,
		draftPrev:              db.PrevShortcut,
		draftNext:              db.NextShortcut,
		hidePreview:            db.HidePreview,
		disableFolderDrillDown: !d.preferences.FolderDrillDown.Get(),
		tagTint:                d.preferences.tagTint(),
		usageMode:              d.preferences.UsageBorderMode.Get(),
		queueEnabled:           d.preferences.QueueEnabled.Get(),
		hideBatchCards:         !d.preferences.ShowBatchCards.Get(),
	}
}

func (d *composerConversationDemo) options(localeFn func() string, compact bool, cfg composerConvCfg, pickFiles func()) composer.Options {
	toolbar := &d.toolbar
	completion := d.preferences.completionOptions(localeFn, composerConversationCompletionItems, cfg.disableFolderDrillDown)
	completion.OnCommand = func(item composer.CompletionItem, _ string) {
		if item.ID == "cmd-plan" {
			toolbar.Composer.PlanMode = !toolbar.Composer.PlanMode
			toolbar.Composer.Refresh()
		}
	}

	maxLines := 5
	if compact {
		maxLines = 2
	}
	draftBox := composer.DraftBoxOptions{
		Slots:        cfg.draftSlots,
		PrevShortcut: cfg.draftPrev,
		NextShortcut: cfg.draftNext,
		HidePreview:  cfg.hidePreview,
		OnSlotChange: func(int) {
			toolbar.picker = nil
			d.voice.cancelRecording()
		},
	}
	usageSample := ui.NewMemo(func() composerDemoUsageSample {
		toolbar.selection.Get()
		rem, remKnown := composerDemoModelUsageRemaining(toolbar.Model)
		return composerDemoUsageSample{remaining: rem, known: remKnown}
	})
	return composer.Options{
		SendModeVisibility: composer.SendModeHidden,
		Status: func() composer.Status {
			toolbar.compactChanged.Get()
			d.tray.changed.Get()
			if toolbar.Compaction.Phase == contextmeter.ContextCompactionRunning {
				return composer.StatusSubmitting
			}
			if _, running := d.tray.workingExecution(); running {
				return composer.StatusStreaming
			}
			return composer.StatusIdle
		},
		SubmitShortcut:   ui.Untrack(d.preferences.submitShortcut),
		CollapseOnSubmit: cfg.collapseOnSubmit,
		EscapeStop:       cfg.escapeStop,
		DraftBox:         draftBox,
		MinLines:         2, MaxLines: maxLines, DisableExpand: compact,
		Voice: d.voice.options(&toolbar.Composer), Completion: completion,
		Dock: composer.DockOptions{
			ShowReferences:   d.preferences.ShowDockRefs.Get,
			DefaultCollapsed: d.preferences.DockCollapsed.Peek(),
		},
		TagTint: cfg.tagTint,
		UsageBorder: usageBorderOptionsLive(
			cfg.usageMode,
			func() float64 { return usageSample.Get().remaining },
			func() bool { return !usageSample.Get().known },
		),
		PlanTint: d.preferences.planTintOption,
		Attachments: composer.AttachmentOptions{
			Enabled:                  prop.True,
			Files:                    d.toolbar.Files,
			DisableLongPasteCollapse: d.preferences.disableLongPasteCollapse,
			InlineAnchors:            d.preferences.InlineAnchors.Get,
		},
		TopTray: func() { d.tray.renderTopTray("composer-07", compact) },
		Toolbar: composer.ToolbarOptions{
			Actions: func() []composer.ToolbarAction { return composerContextActions(localeFn(), pickFiles != nil) }, Execution: toolbar.executionOptions(localeFn),
			Context: composer.ContextOptions{
				State:        toolbar.Context,
				ReserveLabel: func() string { return windowCopy(localeFn(), "Reserve") },
				OnCompact:    func() { d.requestCompaction(localeFn()) },
			},
			OnAction: func(id string) {
				if id == "add-files" && pickFiles != nil {
					pickFiles()
				}
			},
		},
		Orchestration: composer.OrchestrationOptions{
			Enabled:        cfg.queueEnabled,
			Placement:      composer.OrchestrationAboveTopTray,
			Paused:         func() bool { d.tray.changed.Get(); return d.queuePaused },
			HideBatchCards: cfg.hideBatchCards,
			OnPausedChange: func(paused bool) {
				defer d.tray.changed.Notify()

				d.queuePaused = paused
				locale := localeFn()
				d.setQueueReceipt("queue-pause", locale)
				if paused {
					return
				}
				_, running := d.tray.workingExecution()
				if !running && d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning {
					d.dispatchNext(false, locale)
				}
			},
			OnSteer: func(block composer.TurnBlock) {
				defer d.tray.changed.Notify()

				d.suppressQueueFeedback = true
				d.dispatch(block, true, false, localeFn())
			},
			OnChange: func() {
				defer d.tray.changed.Notify()

				if d.suppressQueueFeedback {
					d.suppressQueueFeedback = false
					return
				}
				d.setQueueReceipt("queue-change", localeFn())
			},
			OnReject: func(string) {
				defer d.tray.changed.Notify()
				d.setQueueReceipt("reject-merge", localeFn())
			},
		},
		OnEditor: func(el *ui.TextAreaElement) {
			toolbar.bindPicker(el)
			d.voice.editorMounted(el)
			d.editor = el
			ui.OnCleanup(func() {
				if d.editor == el {
					d.editor = nil
				}
			})
		},
		OnSubmit: func(ev composer.SubmitEvent) { d.submit(ev, localeFn()) },
		OnStop: func() {
			defer d.tray.changed.Notify()

			d.tray.WorkingExecKey = "stopped"
			if d.hasQueuedWork() {
				d.queuePaused = true
			}
			d.tray.LastAction, d.tray.LastDetail = "stopped", galleryText(localeFn(), "composerConversationStopped")
		},
	}
}

func (d *composerConversationDemo) bindPlayback(stage ui.Element, compact bool) {
	c := ui.Current()
	d.suppressQueueFeedback = false
	d.preferences.bindDraftShortcuts()
	d.preferences.bindSendMode(&d.toolbar.Composer, true)
	d.tray.bindExecution(&d.toolbar.composerExecutionSettings)
	d.voice.schedule(stage, &d.toolbar.Composer)
	d.toolbar.bindCompaction(stage, func() {
		d.tray.WorkingExecKey = "completed"
		d.tray.LastAction, d.tray.LastDetail = "compacted", d.toolbar.LastDetail
		d.dispatchNext(false, c.Locale())
	})
	if !compact {
		d.tray.bindTurnClock(stage)
	}
}

func (d *composerConversationDemo) transcript() ui.Element {
	scroll := d.transcriptScroll
	viewport := ui.ScrollView().Key("conversation-transcript").Style(style.Size(style.Fill)).TrackScroll(scroll).Role(ui.RoleRegion).Label(browserLabel("composerOriginalSizeTopic"))
	// A change of extent on its own does not mean the reader scrolled.
	// Keep the tail local to the transcript, even inside a scrolling page.
	type position struct{ y, end float32 }
	var followed float32
	readers.WatchAny(func() any { return position{scroll.Y(), scroll.MaxY()} }, func(next, prev any) {
		v := next.(position)
		if prev == nil && v == (position{}) {
			return
		}
		if v.y >= v.end {
			followed = v.end
			d.readingHistory.Set(false)
			return
		}
		// A wheel step and a growing draft can arrive in the same frame.
		// Compare against the last requested tail, even before its offset was published.
		if v.y < followed {
			d.readingHistory.Set(true)
		}
		if !d.readingHistory.Peek() {
			followed = v.end
			// The new extent is already laid out. Apply it now, so a wheel
			// event before the next frame can take over the scroll.
			viewport.ScrollTo(0, v.end)
		}
	})
	ui.Watch(d.latestMessageID.Get, func(_, _ int) {
		if !d.readingHistory.Peek() {
			scroll.ScrollTo(0, math.MaxFloat32)
		}
	})

	return viewport
}

func (s *State) renderComposerConversation(d *composerConversationDemo, stage ui.Element, height float32, compact bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.seed(locale) })
	d.stageWidthKey = s.conversationWidthKey()
	d.bindPlayback(stage, compact)
	var pickFiles func()
	if s.Dropzones.pick != nil {
		pickFiles = func() { s.pickComposerFiles(&d.toolbar, c.Locale()) }
	}
	stageHeight := func() float32 {
		if height == conversationInlineHeight {
			return height
		}
		return max(1, c.Size().Get().Height-originalSizeHeaderHeight)
	}
	stage.Children(func() {
		if compact {
			d.renderDraft(stageHeight, true, s.liveConversationWidth, pickFiles)
			return
		}
		var dock ui.Element
		d.transcript().Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinHeight(stageHeight)).Children(func() {
				s.renderConversationControls(d)
				d.renderMessages(s.liveConversationWidth)
				dock = d.renderDraft(stageHeight, false, s.liveConversationWidth, pickFiles)
			})
		})
		// Keep the target laid out so it can receive the first press as
		// soon as scrolling reveals it. The stage owns its hit region.
		label := func() string { return i18n.Text("messageNavLatest", nil) }
		ui.Row().Key("latest-slot").Style(style.Position(style.Absolute), style.Left(0), style.Right(0),
			style.Invisible(inverted(d.readingHistory)),
			style.Bottom(func() float32 { return dock.Size().Get().Height + 8 }),
			style.Justify(style.Center), style.ZIndex(2)).PassThrough(true).Children(func() {
			composerAction(button.IconButton(label, icons.ArrowDown(), button.Style{
				Variant: button.Neutral, Size: button.Small, IconOnly: true,
			}).Key("return-to-latest").Tooltip(label).KeepFocus().Style(style.Radius(theme.RadiusPill),
				theme.Style(func(t *theme.Tokens) style.Attr { return t.Shadow.Floating.Attr() })), func() {
				d.readingHistory.Set(false)
				d.transcriptScroll.ScrollTo(0, math.MaxFloat32)
			})
		})
	})
}

func (s *State) composerConversationOriginalSize() {
	c := ui.Current()
	d := &s.Composers.ConversationForm
	ui.Shortcut(0, ui.KeyEscape, func() {
		_, running := d.tray.workingExecution()
		escapeStopReady := running && d.preferences.escapeStop() != composer.EscapeStopOff &&
			strings.TrimSpace(d.toolbar.Composer.Text) == "" &&
			d.toolbar.Files.Len() == 0 && len(d.toolbar.Composer.PastedSnippets()) == 0
		handlingEscape := d.settingsOpen.Peek() ||
			d.toolbar.Composer.Expanded || escapeStopReady ||
			d.tray.Goal.Open || d.tray.Todo.IsOpen() || d.tray.TasksPopover.Open() || d.toolbar.Context.Open() ||
			d.toolbar.Composer.HasActiveCheckout() || d.voice.VoicePhase != recorder.Idle

		if !handlingEscape && !d.composing() && !c.ShortcutRepeated() {
			s.closeOriginalSize()
		}
	})

	ui.Column().Key("composer-conversation-original-size").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		s.originalSizeHeader("composer-conversation-back")
		s.renderComposerConversation(d, ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)), 0, false)
	})
}

func (s *State) composerConversationSections() documentDetail {
	d := &s.Composers.ConversationForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ConversationModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:              "conversation",
			Title:           galleryText(s.locale, "composerConversationTitle"),
			OriginalSizeKey: "composer-conversation-open",
			Preview: func(_ float32) {
				stage := ui.Column().Key("composer-conversation-inline").Style(style.Width(style.Fill), style.Height(conversationInlineHeight), style.Background(style.Palette.Background), style.Overflow(style.Clip))
				s.renderComposerConversation(d, stage, conversationInlineHeight, false)
			},
		}},
		Code: compiledExample("Composer-07"),
	}
}

func composerConversationCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 770, ID: composerConversationID, Name: galleryText("zh-Hans", "composerConversationTitle"),
		ShortName:       galleryText("zh-Hans", "composerConversationTitle"),
		Purpose:         galleryText("zh-Hans", "catalog_composer_conversation_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "AI 输入框", Category: "AI 输入",
		Topic: "composer", Guide: "composer",
		sourceFile: "composer_conversation.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.composerConversationSections() },
	}
}
