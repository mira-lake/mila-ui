package gallery

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func conversationColumnWidths(widthKey string) (readingMax, composerMax, userBubbleMax, padX float32) {
	switch widthKey {
	case "expanded", "wide":
		return theme.ReadingWidthWide, theme.ReadingWidthWide, theme.UserBubbleWideMaxWidth, theme.SpaceControl
	case "full":
		return 0, theme.ReadingWidthWide, theme.UserBubbleWideMaxWidth, theme.ReadingSafePaddingX
	default:
		return theme.ReadingWidthRegular, theme.ReadingWidthRegular, theme.UserBubbleRegularMaxWidth, theme.SpaceControl
	}
}

func conversationWidthOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "regular", Label: composerSettingsCopy(locale, "PreviewWidthRegular")},
		{ID: "expanded", Label: composerSettingsCopy(locale, "PreviewWidthExpanded")},
		{ID: "full", Label: galleryText(locale, "appearanceReadingWidthFull")},
	}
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

func (d *composerConversationDemo) submit(locale string, ev composer.SubmitEvent) {
	defer d.tray.changed.Notify()
	d.toolbar.picker = nil
	d.voice.cancelRecording()
	c := ui.Current()
	if locale == "" {
		locale = c.Locale()
	}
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
	compacting := d.toolbar.Compaction.Phase == meter.ContextCompactionRunning
	shouldQueue := compacting || (ev.Mode != composer.SendModeSteer && (running || d.hasQueuedWork() || (d.preferences.QueueEnabled.Get() && d.queuePaused)))
	switch {
	case shouldQueue:
		state.EnqueueSubmission(ev)
		if d.preferences.QueueEnabled.Get() {
			d.tray.LastDetail = d.queueFeedback(locale)
		} else {
			d.tray.LastDetail = galleryText(locale, "composerConversationQueuedFallback", map[string]any{
				"count": state.OrchestrationTurnCount(),
			})
		}
		if !running && !compacting && (!d.preferences.QueueEnabled.Get() || !d.queuePaused) {
			d.dispatchNext(locale, false)
		}
	default:
		d.appendMessage(d.buildMessage(ev))
		if !running {
			d.tray.startTurn()
		}
		d.tray.LastDetail = galleryText(locale, "composerConversationSent")
	}
	state.ClearDraft()
	d.toolbar.Files.Clear()
}

func (d *composerConversationDemo) queueFeedback(locale string) string {
	state := &d.toolbar.Composer
	return galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
		"turns":    strconv.Itoa(state.OrchestrationTurnCount()),
		"messages": strconv.Itoa(state.OrchestrationMessageCount()),
	})
}

func (d *composerConversationDemo) requestCompaction(locale string) {
	defer d.tray.changed.Notify()
	c := ui.Current()
	if locale == "" {
		locale = c.Locale()
	}
	d.toolbar.Composer.EnqueueBarrier("/compact")
	d.tray.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
	if _, running := d.tray.workingExecution(); !running && d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
		d.dispatchNext(locale, false)
	}
}

func (d *composerConversationDemo) dispatchNext(locale string, fromComplete bool) bool {
	defer d.tray.changed.Notify()
	c := ui.Current()
	if locale == "" {
		locale = c.Locale()
	}
	if d.preferences.QueueEnabled.Get() && d.queuePaused {
		return false
	}
	if block, ok := d.toolbar.Composer.PopNextBlock(); ok {
		d.dispatch(locale, block, false, fromComplete)
		return true
	}
	if d.toolbar.Composer.HasActiveCheckout() {
		d.tray.WorkingExecKey = "waiting"
		d.tray.LastDetail = composerOrchCopy(locale, "FeedbackDispatchPaused")
	}
	return false
}

func (d *composerConversationDemo) dispatch(locale string, block composer.TurnBlock, steer, fromComplete bool) {
	defer d.tray.changed.Notify()
	c := ui.Current()
	if locale == "" {
		locale = c.Locale()
	}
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
	submitShortcut         composer.SubmitShortcut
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
		submitShortcut:         d.preferences.submitShortcut(),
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

func (d *composerConversationDemo) options(locale string, compact bool, cfg composerConvCfg, pickFiles func()) composer.Options {
	toolbar := &d.toolbar
	completion := d.preferences.completionOptions(locale, composerConversationCompletionItems(locale), cfg.disableFolderDrillDown)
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
			if toolbar.Compaction.Phase == meter.ContextCompactionRunning {
				return composer.StatusSubmitting
			}
			if _, running := d.tray.workingExecution(); running {
				return composer.StatusStreaming
			}
			return composer.StatusIdle
		},
		SubmitShortcut:   cfg.submitShortcut,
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
		TopTray: func() { d.tray.renderTopTray(locale, "composer-07", compact) },
		Toolbar: composer.ToolbarOptions{
			Actions: func() []composer.ToolbarAction { return composerContextActions(locale, pickFiles != nil) }, Execution: toolbar.executionOptions(locale),
			Context: composer.ContextOptions{
				State:        toolbar.Context,
				ReserveLabel: prop.Str(windowCopy(locale, "Reserve")),
				OnCompact:    func() { d.requestCompaction(locale) },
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
				if paused {
					d.tray.LastDetail = composerOrchCopy(locale, "FeedbackQueuePaused")
					return
				}
				d.tray.LastDetail = composerOrchCopy(locale, "FeedbackQueueResumed")
				_, running := d.tray.workingExecution()
				if !running && d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
					d.dispatchNext(locale, false)
				}
			},
			OnSteer: func(block composer.TurnBlock) {
				defer d.tray.changed.Notify()

				d.suppressQueueFeedback = true
				d.dispatch(locale, block, true, false)
			},
			OnChange: func() {
				defer d.tray.changed.Notify()

				if d.suppressQueueFeedback {
					d.suppressQueueFeedback = false
					return
				}
				d.tray.LastDetail = d.queueFeedback(locale)
			},
			OnReject: func(string) {
				defer d.tray.changed.Notify()
				d.tray.LastDetail = composerOrchCopy(locale, "FeedbackRejectBarrier")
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
		OnSubmit: func(ev composer.SubmitEvent) { d.submit(locale, ev) },
		OnStop: func() {
			defer d.tray.changed.Notify()

			d.tray.WorkingExecKey = "stopped"
			if d.hasQueuedWork() {
				d.queuePaused = true
			}
			d.tray.LastDetail = galleryText(locale, "composerConversationStopped")
		},
	}
}

func (d *composerConversationDemo) bindPlayback(stage ui.Element, compact bool) {
	locale := ui.Current().Locale()
	d.suppressQueueFeedback = false
	d.preferences.bindDraftShortcuts()
	d.preferences.bindSendMode(&d.toolbar.Composer, true)
	d.tray.bindExecution(&d.toolbar.composerExecutionSettings)
	d.voice.schedule(stage, &d.toolbar.Composer)
	d.toolbar.bindCompaction(stage, func() {
		d.tray.WorkingExecKey = "completed"
		d.tray.LastDetail = d.toolbar.LastDetail
		d.dispatchNext(locale, false)
	})
	if !compact {
		d.tray.bindTurnClock(stage)
	}
}

func (d *composerConversationDemo) transcript() ui.Element {
	locale := ui.Current().Locale()
	scroll := d.transcriptScroll
	viewport := ui.ScrollView().Key("conversation-transcript").Style(style.Size(style.Fill)).TrackScroll(scroll).Role(ui.RoleRegion).Label(galleryText(locale, "composerOriginalSizeTopic"))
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
	locale := c.Locale()
	d.seed(locale)
	d.stageWidthKey = s.conversationWidthKey()
	d.bindPlayback(stage, compact)
	var pickFiles func()
	if s.Dropzones.pick != nil {
		pickFiles = func() { s.pickComposerFiles(&d.toolbar) }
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
		label := i18n.Text("messageNavLatest", nil)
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

func (s *State) liveConversationWidth() string {
	key := string(s.liveSettings().ReadingWidth)
	if key == "wide" {
		return "expanded"
	}
	return key
}

func conversationReadingStyle(widthKey func() string) style.Attr {
	return style.Dynamic(func() style.Attr {
		maxWidth, _, _, _ := conversationColumnWidths(widthKey())
		if maxWidth > 0 {
			return style.MaxWidth(maxWidth)
		}
		return style.MaxWidth(style.Percent(100))
	})
}

func (d *composerConversationDemo) renderDraft(height func() float32, compact bool, widthKey func() string, pickFiles func()) ui.Element {
	locale := ui.Current().Locale()
	window := ui.Current().Size()
	width := ui.NewMemo(func() float32 {
		_, w, _, padding := conversationColumnWidths(widthKey())
		return min(w, max(1, window.Get().Width-2*padding))
	}).Get
	detail := ui.NewMemo(func() string { d.tray.changed.Get(); return d.tray.LastDetail })
	hasDetail := ui.NewMemo(textDiffers(detail, ""))
	budget := func() float32 { return max(1, height()-conversationReadingRoom) }
	const dockTopPad float32 = 6
	editor := func() {
		// Retain the measured tray and toolbar space when the same draft
		// moves between the document and the original-size stage.
		maxHeight := ui.NewMemo(func() float32 {
			chrome := dockTopPad + theme.SpaceControl
			if hasDetail.Get() {
				chrome += 6 + 18
			}
			return max(1, budget()-chrome)
		})
		expandedHeight := ui.NewMemo(func() float32 {
			return min(conversationExpandedEdit, max(1, maxHeight.Get()-d.draftChrome.Get()))
		})
		galleryReduced(compact, func() {
			ui.Watch(d.preferences.DockCollapsed.Get, func(collapsed, _ bool) {
				d.toolbar.Composer.SetDockCollapsed(collapsed)
			})
			ui.DynamicOn(d.readCfg, func(cfg composerConvCfg) {
				var resize func(bool)
				o := d.options(locale, compact, cfg, pickFiles)
				if !compact {
					o.MaxHeight = maxHeight.Get
					o.ExpandedHeight = expandedHeight.Get
					if ui.Untrack(maxHeight.Get) < 200 {
						o.MinLines, o.MaxLines = 1, 2
					}
					mount := o.OnEditor
					o.OnEditor = func(el *ui.TextAreaElement) {
						mount(el)
						resize = conversationDraftResize(el)
						ui.Watch(func() bool { return maxHeight.Get() < 200 }, func(short, _ bool) {
							if !el.Valid() {
								return
							}
							if short {
								el.Lines(1, 2)
							} else {
								el.Lines(2, 5)
							}
						})
					}
					o.OnExpandedChange = func(open bool) {
						if resize != nil {
							resize(open)
						}
					}
				}
				root := composer.Composer(&d.toolbar.Composer, o).Key("composer-conversation-editor").Style(style.MaxWidth(width))
				if !compact {
					rootSize := root.Size()
					readers.WatchFloat32(func() float32 { return rootSize.Get().Height }, func(height, _ float32) {
						if height > 0 && !d.toolbar.Composer.Expanded && d.editor != nil && d.editor.Valid() {
							d.draftChrome.Set(max(0, height-d.editor.LayoutBounds().H))
						}
					})
					// The native editor handles its own wheel first. Consume any remaining
					// scroll at the draft boundary so it cannot move the transcript.
					root.OnScroll(func(ev ui.ScrollEvent) bool {
						if ev.Mods != 0 || d.editor == nil || !d.editor.Valid() {
							return false
						}
						wx, wy := root.LocalToWindow(ev.X, ev.Y)
						x, y, ok := d.editor.WindowToLocal(wx, wy)
						bounds := d.editor.LayoutBounds()
						return ok && x >= 0 && x < bounds.W && y >= 0 && y < bounds.H
					})
				}
			})
		}, style.Width(style.Fill), style.MinWidth(0))
	}
	draft := ui.Column().Key("conversation-draft").Style(style.Width(style.Fill), style.NoShrink(true), style.MinWidth(0))
	if compact {
		draft.Style(style.Align(style.Center), style.Padding(0, theme.SpaceControl, theme.SpaceControl)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(width), style.MinWidth(0), style.MinHeight(0), style.Gap(6)).Children(editor)
		})
		return draft
	}
	// Retain the largest occupied space while reading history, so collapse
	// cannot clamp the reader back to a shorter tail.
	draft.Style(style.Position(style.Sticky), style.Bottom(0), style.ZIndex(1), style.Justify(style.End), style.MaxHeight(budget), style.MinHeight(func() float32 {
		if d.readingHistory.Get() {
			return min(budget(), draft.Size().Get().Height)
		}
		return 0
	})).PassThrough(true)
	var dock ui.Element
	draft.Children(func() {
		dock = ui.Column().Key("conversation-dock").Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Palette.Background), style.Align(style.Center), style.Dynamic(func() style.Attr {
			_, _, _, x := conversationColumnWidths(widthKey())
			return style.Padding(dockTopPad, x, theme.SpaceControl)
		})).Children(func() {
			ui.Column().Key("conversation-dock-inner").Style(style.Width(style.Fill), style.MaxWidth(width), style.MinWidth(0), style.MinHeight(0), style.Gap(6)).Children(func() {
				editor()
				ui.Show(hasDetail, func() {
					ui.Text(detail).Key("conversation-status").Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
				})
			})
		})
	})
	return dock
}

func trackConversationSelection(el *ui.TextAreaElement) {
	lines := el.TrackLines()
	// TextSelection gives ordered bounds. Only reveal a range when we
	// observed the anchor and every step was a contiguous arrow extension.
	// Leave pointer and discontiguous visual selections to the native editor.
	anchor, caret := -1, -1
	matches := func(lo, hi int) bool { return lo == min(anchor, caret) && hi == max(anchor, caret) }
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			if ev.Mods != ui.Shift || ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
				anchor, caret = -1, -1
				return
			}
			lo, hi := el.TextSelection()
			if lo == hi {
				anchor, caret = lo, lo
			} else if !matches(lo, hi) {
				anchor, caret = -1, -1
				return
			}
			if ev.Key == ui.KeyLeft {
				caret--
			} else {
				caret++
			}
		case ui.InputPointerDown, ui.InputText, ui.InputCompose, ui.InputCommand:
			anchor, caret = -1, -1
		}
	})
	elSize := el.Size()
	readers.WatchFloat32(func() float32 { return elSize.Get().Height }, func(height, prev float32) {
		if height <= 0 || height >= prev || !el.Valid() || !el.Focused() || el.Composing() {
			return
		}
		if lo, hi := el.TextSelection(); lo != hi && matches(lo, hi) && lines.Peek().Height() > height {
			el.SetTextSelection(anchor, caret)
		}
	})
}

// Keep the draft above its measured compact height during collapse. Only
// the space between the two layouts can move on a short stage.
func conversationDraftResize(el *ui.TextAreaElement) func(bool) {
	c := ui.Current()
	reduced := motion.Reduced()
	visible := el.InView(ui.InViewOptions{})
	trackConversationSelection(el)
	floor := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseInOut})
	el.Style(style.MinHeight(func() float32 {
		if floor.Settled() {
			return 0
		}
		return floor.Get()
	}))
	var compact float32
	animate := ui.NewMemo(func() bool {
		return !reduced.Get() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
	})
	var pending func()
	stopStart := func() {
		if pending != nil {
			pending()
			pending = nil
		}
	}
	ui.OnCleanup(stopStart)
	ui.Watch(animate.Get, func(on, _ bool) {
		if !on {
			stopStart()
			floor.Stop()
		}
	})
	return func(open bool) {
		if !el.Valid() {
			return
		}
		stopStart()
		if open {
			if floor.Settled() {
				compact = el.LayoutBounds().H
			} else {
				floor.Stop()
			}
		} else if compact > 0 && animate.Peek() {
			// Capture the last presented height, then start on the next turn.
			// Reversing an expansion must show that same height on release.
			height := el.LayoutBounds().H
			pending = c.After(0, func() {
				pending = nil
				if el.Valid() && animate.Peek() {
					floor.Jump(height)
					floor.Set(compact)
				}
			})
		}
	}
}

func (d *composerConversationDemo) renderTurnAction(locale string) {
	ui.DynamicOn(func() string {
		d.tray.changed.Get()
		d.toolbar.compactChanged.Get()
		if d.toolbar.Compaction.Phase == meter.ContextCompactionRunning {
			return ""
		}
		if _, running := d.tray.workingExecution(); running {
			return "complete"
		}
		if d.hasQueuedWork() {
			return "next"
		}
		return ""
	}, func(action string) {
		if action == "complete" {
			composerAction(button.Button(galleryText(locale, "composerConversationComplete"), button.Options{
				Icon: icons.Check, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("complete-turn"), func() {
				defer d.tray.changed.Notify()
				d.tray.WorkingExecKey = "completed"
				if !d.dispatchNext(locale, true) && !d.toolbar.Composer.HasActiveCheckout() {
					d.tray.LastDetail = galleryText(locale, "composerConversationCompleted")
				}
			})
		} else if action == "next" {
			composerAction(button.Button(galleryText(locale, "composerConversationRunNext"), button.Options{
				Icon: icons.Play, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("run-next"), func() { d.dispatchNext(locale, false) })
		}
	})
}

func (s *State) renderConversationControls(d *composerConversationDemo) {
	c := ui.Current()
	locale := c.Locale()
	widthKey := ui.NewSignal(d.stageWidthKey)
	if s.window != nil {
		ui.Watch(s.liveConversationWidth, func(v, _ string) { widthKey.Set(v) })
	}
	ui.Row().Key("conversation-controls").Style(style.Width(style.Fill), style.NoShrink(true), style.Dynamic(func() style.Attr {
		_, _, _, x := conversationColumnWidths(s.liveConversationWidth())
		return style.Padding(6, x)
	}), style.Justify(style.Center), style.Position(style.Sticky), style.Top(0), style.ZIndex(2), style.Background(style.Palette.Background)).Children(func() {
		controlsRow := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Wrap(true), style.Justify(style.End))
		controlsRow.Style(conversationReadingStyle(s.liveConversationWidth))
		controlsRow.Children(func() {
			segmented.Segmented(widthKey, conversationWidthOptions(locale), segmented.Options{
				Label:    prop.Str(composerSettingsCopy(locale, "PreviewWidthLabel")),
				Size:     button.Small,
				OnChange: func(id string) { s.setReadingWidth(id) },
			}).Key("conversation-stage-width")

			composerAction(button.Button(galleryText(locale, "composerConversationSettingsButton"), button.Options{
				Icon: icons.Sliders, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("composer-settings-open"), setFlag(d.settingsOpen, true))
			d.renderTurnAction(locale)
		})
	})
	surface.Dialog(d.settingsOpen, surface.DialogOptions{
		Title: prop.Str(galleryText(locale, "composerConversationSettingsTitle")), Width: 680,
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(22)).Children(func() {
			renderComposerInputSettingsSection(&d.preferences, true)
			renderComposerDraftBoxSettingsSection(&d.preferences)
			renderComposerCompletionSettingsSection(&d.preferences)
			renderComposerAttachmentsSettingsSection(&d.preferences)
			renderComposerWorkingSettingsSection(&d.tray)
			renderComposerQueueSettingsSection(&d.preferences.composerQueuePreferences, d.preferences.submitShortcut)
		})
	}, nil, d.settingsScroll)
}

func (d *composerConversationDemo) renderMessages(widthKey func() string) {
	c := ui.Current()
	locale := c.Locale()
	userBubbleMax := func() float32 { _, _, w, _ := conversationColumnWidths(widthKey()); return w }
	// The transcript needs a stable selection target from the first layout
	// while the bubble measures whether the message needs disclosure.
	bubble := func(text string, o speechbubble.Options) ui.Element {
		if text != "" {
			o.Text = prop.Str(text)
			o.Content = func() {
				ui.Text(text).PreserveSpaces().Style(style.MinWidth(0)).Selectable()
			}
		}
		return speechbubble.Bubble(o)
	}
	ui.Column().Key("conversation-messages").Style(style.Width(style.Fill), style.Grow(1), style.Dynamic(func() style.Attr {
		_, _, _, x := conversationColumnWidths(widthKey())
		return style.Padding(theme.SpaceSection, x, theme.SpaceControl, x)
	}), style.Align(style.Center)).Role(ui.RoleLog).Children(func() {
		col := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16))
		col.Style(conversationReadingStyle(widthKey))
		col.Children(func() {
			ui.Text(galleryText(locale, "composerOriginalSizeTopic")).Role(ui.RoleHeading).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Section) }), style.FontWeight(600))
			for _, exchange := range conversationExchanges {
				exchange := exchange
				ui.DynamicOn(userBubbleMax, func(maxW float32) {
					bubble(galleryText(locale, exchange.request), speechbubble.Options{
						MaxWidth: maxW,
					}).Key(exchange.request)
				})

				bubble(galleryText(locale, exchange.response), speechbubble.Options{
					Alignment: speechbubble.Start,
					Unframed:  true,
					FullWidth: true,
				}).Key(exchange.response)
			}
			renderUserBubble := func(key string, msg composerConversationMessage, queued bool) {
				ui.DynamicOn(userBubbleMax, func(maxW float32) {
					opts := speechbubble.Options{
						AttachmentCount: len(msg.attachments),
						Queued:          prop.Flag(queued),
						MaxWidth:        maxW,
					}
					if len(msg.attachments) != 0 {
						opts.Attachments = func() {
							ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
								for _, name := range msg.attachments {
									ui.Text(name).Style(style.TextColor(style.Palette.TextMuted), composerCaptionSize())
								}
							})
						}
					}
					bubble(msg.text, opts).Key(key)
				})
			}
			ui.For(func() []int { return rowIndices(d.latestMessageID.Get()) }, intKey, func(i int) {
				msg := d.messages[i]
				renderUserBubble(fmt.Sprintf("conv-msg-%d", msg.id), msg, false)
			})
			ui.Show(inverted(d.preferences.QueueEnabled), func() {
				type pending struct {
					keys     []string
					messages map[string]*composerConversationMessage
				}
				// Reordering keeps disclosure and selection. An edit under the
				// same ID must replace the bubble's captured text and attachments.
				var previous map[string]*composerConversationMessage
				queue := ui.NewMemo(func() *pending {
					d.tray.changed.Get()
					view := &pending{messages: make(map[string]*composerConversationMessage)}
					for _, blk := range d.toolbar.Composer.OrchestrationBlocks() {
						if blk.Kind != composer.TurnBlockMessage {
							continue
						}
						for _, queued := range blk.Messages {
							key := "queued-" + blk.ID + "-" + queued.ID
							msg := &composerConversationMessage{text: queued.Text}
							for _, att := range queued.Attachments {
								msg.attachments = append(msg.attachments, att.Name)
							}
							if old := previous[key]; old != nil && old.text == msg.text && stringsEqual(old.attachments, msg.attachments) {
								msg = old
							}
							view.keys = append(view.keys, key)
							view.messages[key] = msg
						}
					}
					previous = view.messages
					return view
				})
				ui.For(func() []string { return queue.Get().keys }, stringKey, func(key string) {
					mount.KeyedAny(func() any { return queue.Get().messages[key] }, func(raw any) {
						if msg, _ := raw.(*composerConversationMessage); msg != nil {
							renderUserBubble(key, *msg, true)
						}
					})
				})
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
		Code: composerConversationSource,
	}
}

const composerConversationSource = `composer.Composer(&m.Draft, composer.Options{
    SendModeVisibility: composer.SendModeHidden,
    Status:             m.status,
    SubmitShortcut:     input.SubmitShortcut,
    CollapseOnSubmit:   input.CollapseOnSubmit,
    EscapeStop:         input.EscapeStop,
    UsageBorder:        composer.UsageBorderOptions{Enabled: true, Remaining: m.activeModelRemaining},
    PlanTint:           input.PlanTint,
    Completion:         m.completionOptions(),
    Attachments: composer.AttachmentOptions{
        Enabled:                  prop.True,
        Files:                    m.Files,
        DisableLongPasteCollapse: prop.Flag(input.DisableLongPasteCollapse),
        InlineAnchors:            prop.Flag(input.InlineAnchors),
    },
    Toolbar: m.toolbarOptions(),
    TopTray: m.renderWorkingAndUtilities,
    Orchestration: composer.OrchestrationOptions{
        Enabled:   true,
        Placement: composer.OrchestrationAboveTopTray,
        OnSteer:   m.steerPending,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        if m.shouldEnqueue(ev) {
            m.Draft.EnqueueSubmission(ev)
        } else {
            m.send(ev)
        }
        m.Draft.ClearDraft()
    },
    OnStop: m.stopCurrentTurn,
})`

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
