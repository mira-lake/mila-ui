package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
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

	settingsOpen, composing bool
	queuePaused             bool
	suppressQueueFeedback   bool
	stageWidthKey           string // "regular" or "expanded"
	settingsScroll          ui.ScrollState
	transcriptScroll        ui.ScrollState
	transcriptOffset        float32
	readingHistory          bool
	draftScroll             ui.ScrollState
	nextMsgID               int
	messages                []composerConversationMessage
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

func (d *composerConversationDemo) stageMaxWidth() float32 {
	_, composerMax, _, _ := conversationColumnWidths(d.stageWidthKey)
	return composerMax
}

func (d *composerConversationDemo) seed(locale string) {
	if d.toolbar.Seeded {
		return
	}
	if d.stageWidthKey == "" {
		d.stageWidthKey = "regular"
	}
	d.preferences.DefaultShortcutKey = "enter"
	d.preferences.seed()
	d.toolbar.seed(locale)
	d.tray.reset(locale)
}

func (d *composerConversationDemo) close() {
	d.toolbar.close()
	d.tray.close()
}

func (d *composerConversationDemo) buildMessage(ev composer.SubmitEvent) composerConversationMessage {
	d.nextMsgID++
	msg := composerConversationMessage{id: d.nextMsgID, text: ev.Text}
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

func (d *composerConversationDemo) submit(c *ui.Context, locale string, ev composer.SubmitEvent) {
	if locale == "" {
		locale = c.Locale()
	}
	state := &d.toolbar.Composer
	token, args := splitComposerCommand(ev.Text)
	switch {
	case token == "/compact" && args == "":
		state.ReplaceDraft("")
		d.requestCompaction(c, locale)
		return
	case d.tray.runUtility(locale, token, args):
		state.ReplaceDraft("")
		return
	}

	_, running := d.tray.workingExecution()
	compacting := d.toolbar.Compaction.Phase == meter.ContextCompactionRunning
	shouldQueue := compacting || (ev.Mode != composer.SendModeSteer && (running || d.hasQueuedWork() || (d.preferences.QueueEnabled && d.queuePaused)))
	switch {
	case shouldQueue:
		state.EnqueueSubmission(ev)
		if d.preferences.QueueEnabled {
			d.tray.LastDetail = d.queueFeedback(locale)
		} else {
			d.tray.LastDetail = galleryText(locale, "composerConversationQueuedFallback", map[string]any{
				"count": state.OrchestrationTurnCount(),
			})
		}
		if !running && !compacting && (!d.preferences.QueueEnabled || !d.queuePaused) {
			d.dispatchNext(c, locale, false)
		}
	default:
		d.messages = append(d.messages, d.buildMessage(ev))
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

func (d *composerConversationDemo) requestCompaction(c *ui.Context, locale string) {
	if locale == "" {
		locale = c.Locale()
	}
	d.toolbar.Composer.EnqueueBarrier("/compact")
	d.tray.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
	if _, running := d.tray.workingExecution(); !running && d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
		d.dispatchNext(c, locale, false)
	}
}

func (d *composerConversationDemo) dispatchNext(c *ui.Context, locale string, fromComplete bool) bool {
	if locale == "" {
		locale = c.Locale()
	}
	if d.preferences.QueueEnabled && d.queuePaused {
		return false
	}
	if block, ok := d.toolbar.Composer.PopNextBlock(); ok {
		d.dispatch(c, locale, block, false, fromComplete)
		return true
	}
	if d.toolbar.Composer.HasActiveCheckout() {
		d.tray.WorkingExecKey = "waiting"
		d.tray.LastDetail = composerOrchCopy(locale, "FeedbackDispatchPaused")
	}
	return false
}

func (d *composerConversationDemo) dispatch(c *ui.Context, locale string, block composer.TurnBlock, steer, fromComplete bool) {
	if locale == "" {
		locale = c.Locale()
	}
	if block.Kind == composer.TurnBlockBarrier {
		d.tray.startTurn()
		d.toolbar.startCompaction(c, locale)
		d.tray.LastDetail = d.toolbar.LastDetail
		return
	}
	for _, queued := range block.Messages {
		d.nextMsgID++
		msg := composerConversationMessage{id: d.nextMsgID, text: queued.Text}
		for _, att := range queued.Attachments {
			msg.attachments = append(msg.attachments, att.Name)
		}
		d.messages = append(d.messages, msg)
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

func (d *composerConversationDemo) advance(c *ui.Context, active bool) {
	if d.toolbar.Compaction.Phase == meter.ContextCompactionRunning {
		locale := c.Locale()
		d.toolbar.advanceCompaction(c, locale, active)
		if active && !c.WindowHidden() && d.toolbar.Compaction.Phase == meter.ContextCompactionDone {
			d.tray.WorkingExecKey = "completed"
			d.tray.LastDetail = d.toolbar.LastDetail
			d.dispatchNext(c, locale, false)
		}
	}
	d.voice.advance(c, &d.toolbar.Composer)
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

func (s *State) composerConversationOptions(c *ui.Context, d *composerConversationDemo, compact bool) composer.Options {
	locale := c.Locale()
	toolbar := &d.toolbar
	if d.preferences.QueueEnabled {
		toolbar.Composer.SendMode = d.preferences.sendMode()
	} else {
		toolbar.Composer.SendMode = composer.SendModeQueue
	}
	var status composer.Status
	_, running := d.tray.workingExecution()
	if running {
		status = composer.StatusStreaming
	}
	compacting := toolbar.Compaction.Phase == meter.ContextCompactionRunning
	if compacting {
		status = composer.StatusSubmitting
	}
	completion := d.preferences.completionOptions(locale, composerConversationCompletionItems(locale))
	completion.OnCommand = func(item composer.CompletionItem, _ string) {
		if item.ID == "cmd-plan" {
			toolbar.Composer.PlanMode = !toolbar.Composer.PlanMode
		}
	}

	maxLines := 5
	if compact {
		maxLines = 2
	}
	rem, remKnown := composerDemoModelUsageRemaining(toolbar.Model)
	return composer.Options{
		SendModeVisibility: composer.SendModeHidden,
		Status:             status,
		SubmitShortcut:     d.preferences.submitShortcut(),
		CollapseOnSubmit:   d.preferences.CollapseOnSubmit,
		EscapeStop:         d.preferences.escapeStop(),
		DraftBox:           d.preferences.draftBoxOptions(),
		MinLines:           2, MaxLines: maxLines, DisableExpand: compact,
		ReduceMotion: compact, Voice: d.voice.options(c), Completion: completion,
		Dock:        d.preferences.dockOptions(),
		TagTint:     d.preferences.tagTint(),
		UsageBorder: d.preferences.usageBorderOptions(rem, remKnown),
		PlanTint:    d.preferences.planTintOption(),
		Attachments: composer.AttachmentOptions{
			Enabled:                  true,
			Files:                    d.toolbar.Files,
			DisableLongPasteCollapse: d.preferences.disableLongPasteCollapse(),
			InlineAnchors:            d.preferences.InlineAnchors,
		},
		TopTray: func(c *ui.Context) { d.tray.renderTopTray(c, locale, "composer-07", compact) },
		Toolbar: composer.ToolbarOptions{
			Actions: composerContextActions(locale, s.Dropzones.pick != nil), Execution: toolbar.executionOptions(locale),
			Context: composer.ContextOptions{
				State: toolbar.Context, Compaction: toolbar.Compaction, ReduceMotion: compact,
				Buffer:       &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
				ReserveLabel: windowCopy(locale, "Reserve"),
				OnCompact:    func() { d.requestCompaction(c, locale) },
			},
			OnAction: func(id string) {
				if id == "add-files" {
					s.pickComposerFiles(c, toolbar)
				}
			},
		},
		Orchestration: composer.OrchestrationOptions{
			Enabled:        d.preferences.QueueEnabled,
			Placement:      composer.OrchestrationAboveTopTray,
			Paused:         d.queuePaused,
			HideBatchCards: !d.preferences.ShowBatchCards,
			OnPausedChange: func(paused bool) {
				d.queuePaused = paused
				if paused {
					d.tray.LastDetail = composerOrchCopy(locale, "FeedbackQueuePaused")
					return
				}
				d.tray.LastDetail = composerOrchCopy(locale, "FeedbackQueueResumed")
				_, running := d.tray.workingExecution()
				if !running && d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
					d.dispatchNext(c, locale, false)
				}
			},
			OnSteer: func(block composer.TurnBlock) {
				d.suppressQueueFeedback = true
				d.dispatch(c, locale, block, true, false)
			},
			OnChange: func() {
				if d.suppressQueueFeedback {
					d.suppressQueueFeedback = false
					return
				}
				d.tray.LastDetail = d.queueFeedback(locale)
			},
			OnReject: func(string) { d.tray.LastDetail = composerOrchCopy(locale, "FeedbackRejectBarrier") },
		},
		OnEditor: func(el ui.Element) {
			d.composing = el.Composing()
			d.draftScroll = d.toolbar.Composer.EditorScroll()
			if !compact {
				el.HandleInput(func(ev ui.InputEvent) bool {
					scroll := d.toolbar.Composer.EditorScroll()
					d.draftScroll = scroll
					// Keep wheel input in the draft at the native editor's
					// scroll limits. Inside them MyGo scrolls the editor.
					return ev.Kind == ui.InputScroll && ev.Mods == 0 &&
						((ev.DY < 0 && scroll.Y <= 0) ||
							(ev.DY > 0 && scroll.Y >= scroll.MaxY))
				})
			}
		},
		OnSubmit: func(ev composer.SubmitEvent) { d.submit(c, locale, ev) },
		OnStop: func() {
			d.tray.WorkingExecKey = "stopped"
			if d.hasQueuedWork() {
				d.queuePaused = true
			}
			d.tray.LastDetail = galleryText(locale, "composerConversationStopped")
		},
	}
}

func (s *State) renderComposerConversation(c *ui.Context, d *composerConversationDemo, stage ui.Element, height float32, compact bool) {
	locale := c.Locale()
	d.seed(locale)
	d.tray.WorkingSettings.model = d.toolbar.Model
	d.tray.WorkingSettings.effort = d.toolbar.Effort
	active := s.stageActive(c)
	if compact {
		active = s.previewStageActive(c)
	}
	d.suppressQueueFeedback = false
	d.advance(c, active)
	d.composing = false
	stage.Children(func() {
		if compact {
			s.renderConversationDraft(c, d, 0, true)
			return
		}
		c.Key("conversation-transcript")
		viewport := ui.Scroll(c).Fill().TrackScroll(&d.transcriptScroll).Role(ui.RoleRegion).
			Label(galleryText(locale, "composerOriginalSizeTopic"))
		y := d.transcriptScroll.Y
		// Changes to content height alone cannot break tail following. An
		// offset change away from the end means the reader has moved.
		if y >= d.transcriptScroll.MaxY {
			d.readingHistory = false
		} else if y != d.transcriptOffset {
			d.readingHistory = true
		}
		d.transcriptOffset = y
		viewport.Children(func() {
			// The sticky draft's own height supplies the scroll extent at the
			// tail. The viewport and existing message coordinates stay put.
			ui.Column(c).FillWidth().MinHeight(height).Children(func() {
				s.renderConversationControls(c, d)
				s.renderConversationMessages(c, d)
				s.renderConversationDraft(c, d, height, false)
				if !d.readingHistory {
					// The end marker is in flow, below the sticky card. Nearest
					// carries the reading tail along only when it would go out
					// of view. Keep the inline preview from revealing itself
					// in the outer Gallery document when that page is scrolled.
					_, windowHeight := c.Size()
					r := stage.LayoutBounds()
					if s.Browser.OriginalSizeOpen || (r.H > 0 && r.Y+r.H <= windowHeight) {
						c.Key("conversation-tail")
						ui.Box(c).Height(0).ScrollIntoView()
					}
				}
			})
		})
	})
	d.voice.schedule(c, stage)
}

func (s *State) renderConversationDraft(c *ui.Context, d *composerConversationDemo, height float32, compact bool) {
	c.Key("conversation-draft")
	widthKey := s.conversationWidthKey()
	d.stageWidthKey = widthKey
	_, width, _, padX := conversationColumnWidths(widthKey)
	if compact {
		ui.Column(c).FillWidth().Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl, theme.SpaceControl).AlignItems(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(width).MinWidth(0).MinHeight(0).Gap(6).Children(func() {
				opts := s.composerConversationOptions(c, d, true)
				opts.MaxWidth = width
				c.Key("composer-conversation-editor")
				composer.Composer(c, &d.toolbar.Composer, opts)
			})
		})
		return
	}

	budget := max(1, height-conversationReadingRoom)
	draft := ui.Column(c).FillWidth().Shrink(0).MinWidth(0).
		Sticky().Bottom(0).ZIndex(1).PassThrough().MaxHeight(budget)
	if d.readingHistory {
		// Keep the existing tail extent while browsing history. This
		// prevents a collapse near the tail from clamping the reading
		// offset, with the smaller card still docked at the bottom.
		draft.MinHeight(min(budget, draft.LayoutBounds().H)).Justify(ui.End)
	}
	const dockTopPad float32 = 6
	hasDetail := d.tray.LastDetail != ""
	chrome := dockTopPad + theme.SpaceControl
	if hasDetail {
		chrome += 6 + 18
	}
	composerBudget := max(1, budget-chrome)

	draft.Children(func() {
		c.Key("conversation-dock")
		dock := ui.Column(c).FillWidth().Shrink(0).MinWidth(0).
			Background(c.Theme().Background).
			Padding(dockTopPad, padX, theme.SpaceControl).AlignItems(ui.Center)
		dock.Children(func() {
			if d.readingHistory {
				c.Key("latest-slot")
				label := i18n.Text(c, "messageNavLatest", nil)
				ui.Row(c).Absolute().Left(0).Right(0).Top(-button.Small.Height() - 8).
					Justify(ui.Center).PassThrough().ZIndex(2).Children(func() {
					c.Key("return-to-latest")
					tok := theme.TokensFor(c.Theme())
					btn := button.IconButton(c, label, icons.ArrowDown(), button.Style{
						Variant: button.Neutral, Size: button.Small, IconOnly: true,
					}).Tooltip(label).KeepFocus().Radius(theme.RadiusPill).OnClick(func() {
						d.transcriptScroll.Y = d.transcriptScroll.MaxY
					})
					tok.Shadow.Floating.Apply(btn)
				})
			}
			c.Key("conversation-dock-inner")
			ui.Column(c).FillWidth().MaxWidth(width).MinWidth(0).MinHeight(0).Gap(6).Children(func() {
				opts := s.composerConversationOptions(c, d, false)
				opts.MaxWidth = width
				opts.ExpandedHeight = conversationExpandedEdit
				opts.MaxHeight = composerBudget
				if composerBudget < 200 {
					// On very short stages, leave room to expand past the
					// compact draft's two lines.
					opts.MinLines, opts.MaxLines = 1, 2
				}
				c.Key("composer-conversation-editor")
				composer.Composer(c, &d.toolbar.Composer, opts)
				if hasDetail {
					c.Key("conversation-status")
					ui.Text(c, d.tray.LastDetail).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).
						TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…")
				}
			})
		})
	})
}

func (s *State) renderConversationControls(c *ui.Context, d *composerConversationDemo) {
	locale := c.Locale()
	widthKey := s.conversationWidthKey()
	d.stageWidthKey = widthKey
	readingMax, _, _, padX := conversationColumnWidths(widthKey)
	_, running := d.tray.workingExecution()
	compacting := d.toolbar.Compaction.Phase == meter.ContextCompactionRunning
	c.Key("conversation-controls")
	ui.Row(c).FillWidth().Shrink(0).Padding(6, padX).Justify(ui.Center).
		Sticky().Top(0).ZIndex(2).Background(c.Theme().Background).Children(func() {
		controlsRow := ui.Row(c).FillWidth().MinWidth(0).Gap(6).Wrap().Justify(ui.End)
		if readingMax > 0 {
			controlsRow.MaxWidth(readingMax)
		}
		controlsRow.Children(func() {
			c.Key("conversation-stage-width")
			segmented.Segmented(c, &widthKey, conversationWidthOptions(locale), segmented.Options{
				Label: composerSettingsCopy(locale, "PreviewWidthLabel"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.setReadingWidth(id)
				},
			})
			c.Key("composer-settings-open")
			button.Button(c, galleryText(locale, "composerConversationSettingsButton"), button.Options{
				Icon: icons.Sliders(), Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() { d.settingsOpen = true })
			if running && !compacting {
				c.Key("complete-turn")
				button.Button(c, galleryText(locale, "composerConversationComplete"), button.Options{
					Icon: icons.Check(), Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.tray.WorkingExecKey = "completed"
					if !d.dispatchNext(c, locale, true) && !d.toolbar.Composer.HasActiveCheckout() {
						d.tray.LastDetail = galleryText(locale, "composerConversationCompleted")
					}
				})
			} else if !compacting && d.hasQueuedWork() {
				c.Key("run-next")
				button.Button(c, galleryText(locale, "composerConversationRunNext"), button.Options{
					Icon: icons.Play(), Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.dispatchNext(c, locale, false) })
			}
		})
	})
	c.Key("conversation-unified-settings")
	surface.Dialog(c, &d.settingsOpen, surface.DialogOptions{
		Title: galleryText(locale, "composerConversationSettingsTitle"), Width: 680,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(22).Children(func() {
			renderComposerInputSettingsSection(c, &d.preferences, true)
			renderComposerDraftBoxSettingsSection(c, &d.preferences)
			renderComposerCompletionSettingsSection(c, &d.preferences)
			renderComposerAttachmentsSettingsSection(c, &d.preferences)
			renderComposerWorkingSettingsSection(c, &d.tray)
			renderComposerQueueSettingsSection(c, &d.preferences.composerQueuePreferences, d.preferences.submitShortcut())
		})
	}, nil, &d.settingsScroll)
}

func (s *State) renderConversationMessages(c *ui.Context, d *composerConversationDemo) {
	locale := c.Locale()
	widthKey := s.conversationWidthKey()
	d.stageWidthKey = widthKey
	readingMax, _, userBubbleMax, padX := conversationColumnWidths(widthKey)
	c.Key("conversation-messages")
	ui.Column(c).FillWidth().Grow(1).
		Padding(theme.SpaceSection, padX, theme.SpaceControl, padX).
		Role(ui.RoleLog).AlignItems(ui.Center).Children(func() {
		col := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
		if readingMax > 0 {
			col.MaxWidth(readingMax)
		}
		col.Children(func() {
			ui.Text(c, galleryText(locale, "composerOriginalSizeTopic")).Role(ui.RoleHeading).
				FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			for _, exchange := range conversationExchanges {
				c.Key(exchange.request)
				speechbubble.Bubble(c, speechbubble.Options{
					Text:     galleryText(locale, exchange.request),
					MaxWidth: userBubbleMax,
				})
				c.Key(exchange.response)
				speechbubble.Bubble(c, speechbubble.Options{
					Text:      galleryText(locale, exchange.response),
					Alignment: speechbubble.Start,
					Unframed:  true,
					FullWidth: true,
				})
			}
			renderUserBubble := func(idx int, msg composerConversationMessage, queued bool) {
				if msg.id > 0 {
					c.Key(fmt.Sprintf("conv-msg-%d", msg.id))
				} else if queued {
					c.Key(fmt.Sprintf("queued-%d", idx))
				} else {
					c.Key(fmt.Sprintf("message-%d", idx))
				}
				opts := speechbubble.Options{
					Text:            msg.text,
					AttachmentCount: len(msg.attachments),
					Queued:          queued,
					MaxWidth:        userBubbleMax,
				}
				if len(msg.attachments) != 0 {
					opts.Attachments = func() {
						ui.Column(c).FillWidth().Gap(3).Children(func() {
							for _, name := range msg.attachments {
								ui.Text(c, name).TextColor(c.Theme().TextMuted).FontSize(theme.TokensOf(c).Typography.Caption)
							}
						})
					}
				}
				speechbubble.Bubble(c, opts)
			}
			for i, msg := range d.messages {
				renderUserBubble(i, msg, false)
			}
			if !d.preferences.QueueEnabled {
				for _, blk := range d.toolbar.Composer.OrchestrationBlocks() {
					if blk.Kind != composer.TurnBlockMessage {
						continue
					}
					for _, queued := range blk.Messages {
						c.Key("queued-" + blk.ID + "-" + queued.ID)
						opts := speechbubble.Options{
							Text:            queued.Text,
							AttachmentCount: len(queued.Attachments),
							Queued:          true,
							MaxWidth:        userBubbleMax,
						}
						if len(queued.Attachments) != 0 {
							atts := queued.Attachments
							opts.Attachments = func() {
								ui.Column(c).FillWidth().Gap(3).Children(func() {
									for _, att := range atts {
										ui.Text(c, att.Name).TextColor(c.Theme().TextMuted).FontSize(theme.TokensOf(c).Typography.Caption)
									}
								})
							}
						}
						speechbubble.Bubble(c, opts)
					}
				}
			}
		})
	})
}

func (s *State) composerConversationOriginalSize(c *ui.Context) {
	d := &s.Composers.ConversationForm
	_, running := d.tray.workingExecution()
	escapeStopReady := running && d.preferences.escapeStop() != composer.EscapeStopOff &&
		strings.TrimSpace(d.toolbar.Composer.Text) == "" &&
		d.toolbar.Files.Len() == 0 && len(d.toolbar.Composer.PastedSnippets()) == 0
	handlingEscape := d.settingsOpen ||
		d.toolbar.Composer.Expanded || escapeStopReady ||
		d.tray.Goal.Open || d.tray.Todo.Open || d.tray.TasksPopover.Open || d.toolbar.Context.Open() ||
		d.toolbar.Composer.HasActiveCheckout() || d.voice.VoicePhase != recorder.Idle
	w, h := c.Size()
	c.Key("composer-conversation-original-size")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "composer-conversation-back", w, h)
		s.renderComposerConversation(c, d, ui.Column(c).FillWidth().Grow(1).MinHeight(0).Clip(), h-originalSizeHeaderHeight, false)
	})
	if !handlingEscape && !d.composing && c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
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
			Preview: func(c *ui.Context, _ float32) {
				c.Key("composer-conversation-inline")
				stage := ui.Column(c).FillWidth().Height(conversationInlineHeight).Background(c.Theme().Background).Clip()
				s.renderComposerConversation(c, d, stage, conversationInlineHeight, false)
			},
		}},
		Code: composerConversationSource,
	}
}

const composerConversationSource = `c.Key("conversation-composer")
composer.Composer(c, &m.Draft, composer.Options{
    SendModeVisibility: composer.SendModeHidden,
    Status:             m.status(),
    SubmitShortcut:     m.inputPreferences.SubmitShortcut,
    CollapseOnSubmit:   m.inputPreferences.CollapseOnSubmit,
    EscapeStop:         m.inputPreferences.EscapeStop,
    UsageBorder:        composer.UsageBorderOptions{Enabled: true, Remaining: m.activeModelRemaining()},
    PlanTint:           m.inputPreferences.PlanTint,
    Completion:         m.completionOptions(),
    Attachments: composer.AttachmentOptions{
        Enabled:                  true,
        Files:                    m.Files,
        DisableLongPasteCollapse: m.inputPreferences.DisableLongPasteCollapse,
        InlineAnchors:            m.inputPreferences.InlineAnchors,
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
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.composerConversationSections(), size.ContentWidth)
		},
	}
}
