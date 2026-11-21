package gallery

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerConversationID = "composer-conversation"

type composerConversationMessage struct {
	text        string
	attachments []string
}

type composerConversationDemo struct {
	toolbar     composerToolbarDemo
	preferences composerInputPreferences
	tray        composerTopTray
	voice       composerVoice

	prefsOpen, traySettingsOpen, composing bool
	prefsScroll, traySettingsScroll        ui.ScrollState
	transcriptScroll                       ui.ScrollState
	seenMessages                           int
	messages                               []composerConversationMessage
}

func (d *composerConversationDemo) seed(locale string) {
	if d.toolbar.Seeded {
		return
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

func (d *composerConversationDemo) submit(c *ui.Context, ev composer.SubmitEvent) {
	locale := c.Locale()
	state := &d.toolbar.Composer
	token, args := splitComposerCommand(ev.Text)
	switch {
	case token == "/compact" && args == "":
		state.ReplaceDraft("")
		d.requestCompaction(c)
		return
	case d.tray.runUtility(locale, token, args):
		state.ReplaceDraft("")
		return
	}

	state.PushHistory(ev.Text)
	_, running := d.tray.workingExecution()
	compacting := d.toolbar.Compaction.Phase == meter.ContextCompactionRunning
	switch {
	case compacting || (ev.Mode != composer.SendModeSteer && (running || state.OrchestrationTurnCount() > 0)):
		state.EnqueueSubmission(ev)
		d.tray.LastDetail = d.queueFeedback(locale)
		if !running && !compacting {
			d.dispatchNext(c)
		}
	default:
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
		d.messages = append(d.messages, msg)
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

func (d *composerConversationDemo) requestCompaction(c *ui.Context) {
	d.toolbar.Composer.EnqueueBarrier("/compact")
	d.tray.LastDetail = composerOrchCopy(c.Locale(), "FeedbackAddBarrier")
	if _, running := d.tray.workingExecution(); !running && d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
		d.dispatchNext(c)
	}
}

func (d *composerConversationDemo) dispatchNext(c *ui.Context) {
	if block, ok := d.toolbar.Composer.PopNextBlock(); ok {
		d.dispatch(c, block, false)
	} else if d.toolbar.Composer.HasActiveCheckout() {
		d.tray.WorkingExecKey = "waiting"
		d.tray.LastDetail = composerOrchCopy(c.Locale(), "FeedbackDispatchPaused")
	}
}

func (d *composerConversationDemo) dispatch(c *ui.Context, block composer.TurnBlock, steer bool) {
	if block.Kind == composer.TurnBlockBarrier {
		d.tray.startTurn()
		d.toolbar.startCompaction(c, c.Locale())
		d.tray.LastDetail = d.toolbar.LastDetail
		return
	}
	for _, queued := range block.Messages {
		msg := composerConversationMessage{text: queued.Text}
		for _, att := range queued.Attachments {
			msg.attachments = append(msg.attachments, att.Name)
		}
		d.messages = append(d.messages, msg)
	}
	if _, running := d.tray.workingExecution(); !running || !steer {
		d.tray.startTurn()
	}
	d.tray.LastDetail = galleryText(c.Locale(), "composerConversationSent")
}

func (d *composerConversationDemo) advance(c *ui.Context) {
	if d.toolbar.Compaction.Phase == meter.ContextCompactionRunning {
		d.toolbar.advanceCompaction(c, c.Locale())
		if d.toolbar.Compaction.Phase == meter.ContextCompactionDone {
			d.tray.WorkingExecKey = "completed"
			d.tray.LastDetail = d.toolbar.LastDetail
			d.dispatchNext(c)
		}
	}
	d.voice.advance(c, &d.toolbar.Composer)
}

func (s *State) composerConversationOptions(c *ui.Context, d *composerConversationDemo, compact bool) composer.Options {
	locale := c.Locale()
	toolbar := &d.toolbar
	var status composer.Status
	if _, running := d.tray.workingExecution(); running {
		status = composer.StatusStreaming
	}
	if toolbar.Compaction.Phase == meter.ContextCompactionRunning {
		status = composer.StatusSubmitting
	}
	items := slices.DeleteFunc(composerCompletionItems(locale), func(item composer.CompletionItem) bool {
		return item.Trigger != composer.TriggerEntity
	})
	items = append(items, composerWorkspaceItems(locale)...)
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
	completion := d.preferences.completionOptions(locale, items)
	completion.OnCommand = func(item composer.CompletionItem, _ string) {
		if item.ID == "cmd-plan" {
			toolbar.Composer.PlanMode = !toolbar.Composer.PlanMode
		}
	}

	maxLines := 5
	if compact {
		maxLines = 2
	}
	return composer.Options{
		SendModeVisibility: composer.SendModeHidden,
		Status:             status, SubmitShortcut: d.preferences.submitShortcut(),
		MinLines: 2, MaxLines: maxLines, DisableExpand: compact,
		ReduceMotion: compact, Voice: d.voice.options(c), Completion: completion,
		Attachments: composer.AttachmentOptions{Enabled: true, Files: d.toolbar.Files},
		TopTray:     func(c *ui.Context) { d.tray.renderTopTray(c, locale, "composer-08", compact) },
		Toolbar: composer.ToolbarOptions{
			Actions: composerContextActions(locale, s.Dropzones.pick != nil), Execution: toolbar.executionOptions(locale),
			Context: composer.ContextOptions{
				State: toolbar.Context, Compaction: toolbar.Compaction, ReduceMotion: compact,
				Buffer:       &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
				ReserveLabel: windowCopy(locale, "Reserve"),
				OnCompact:    func() { d.requestCompaction(c) },
			},
			OnAction: func(id string) {
				if id == "add-files" {
					s.pickComposerFiles(c, toolbar)
				}
			},
		},
		Orchestration: composer.OrchestrationOptions{
			Enabled:   true,
			Placement: composer.OrchestrationAboveTopTray,
			OnSteer:   func(block composer.TurnBlock) { d.dispatch(c, block, true) },
			OnChange:  func() { d.tray.LastDetail = d.queueFeedback(locale) },
			OnReject:  func(string) { d.tray.LastDetail = composerOrchCopy(locale, "FeedbackRejectBarrier") },
		},
		OnEditor: func(el ui.Element) { d.composing = el.Composing() },
		OnSubmit: func(ev composer.SubmitEvent) { d.submit(c, ev) },
		OnStop: func() {
			d.tray.WorkingExecKey = "stopped"
			d.tray.LastDetail = galleryText(locale, "composerConversationStopped")
		},
	}
}

func (s *State) renderComposerConversation(c *ui.Context, d *composerConversationDemo, stage ui.Element, compact bool) {
	locale := c.Locale()
	d.seed(locale)
	d.tray.WorkingSettings.model = d.toolbar.Model
	d.tray.WorkingSettings.effort = d.toolbar.Effort
	d.advance(c)
	d.composing = false
	stage.Children(func() {
		if !compact {
			d.renderConversationControls(c)
			d.renderConversationMessages(c)
		}
		c.Key("conversation-draft")
		ui.Column(c).FillWidth().Shrink(0).MinWidth(0).Padding(0, theme.SpaceControl, theme.SpaceControl).
			AlignItems(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(composerAttachmentsWidth).MinWidth(0).Gap(6).Children(func() {
				c.Key("composer-conversation-editor")
				composer.Composer(c, &d.toolbar.Composer, s.composerConversationOptions(c, d, compact))
				if !compact && d.tray.LastDetail != "" {
					ui.Text(c, d.tray.LastDetail).Role(ui.RoleStatus).FontSize(theme.FontCaption).
						TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…")
				}
			})
		})
	})
	d.voice.schedule(c, stage)
}

func (d *composerConversationDemo) renderConversationControls(c *ui.Context) {
	locale := c.Locale()
	_, running := d.tray.workingExecution()
	compacting := d.toolbar.Compaction.Phase == meter.ContextCompactionRunning
	c.Key("conversation-controls")
	ui.Row(c).FillWidth().Shrink(0).Padding(6, theme.SpaceControl).Justify(ui.Center).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).MaxWidth(composerAttachmentsWidth).Gap(6).Wrap().Justify(ui.End).Children(func() {
			c.Key("preferences")
			button.Button(c, composerSettingsCopy(locale, "Title"), button.ButtonOptions{
				Icon: icons.Sliders(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() { d.prefsOpen = true })
			c.Key("working-bar-settings")
			button.Button(c, composerRailCopy(locale, "WorkingHeading"), button.ButtonOptions{
				Icon: icons.Settings(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() { d.traySettingsOpen = true })
			if running && !compacting {
				c.Key("complete-turn")
				button.Button(c, galleryText(locale, "composerConversationComplete"), button.ButtonOptions{
					Icon: icons.Check(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.tray.WorkingExecKey = "completed"
					d.tray.LastDetail = galleryText(locale, "composerConversationCompleted")
					d.dispatchNext(c)
				})
			} else if !compacting && d.toolbar.Composer.OrchestrationTurnCount() != 0 {
				c.Key("run-next")
				button.Button(c, galleryText(locale, "composerConversationRunNext"), button.ButtonOptions{
					Icon: icons.Play(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.dispatchNext(c) })
			}
		})
	})
	c.Key("conversation-preferences")
	surface.Dialog(c, &d.prefsOpen, surface.DialogOptions{
		Title: composerSettingsCopy(locale, "Title"), Width: 580,
	}, func() {
		renderComposerPreferenceSheet(c, &d.preferences, false)
	}, nil, &d.prefsScroll)
	c.Key("working-bar-preferences")
	surface.Dialog(c, &d.traySettingsOpen, surface.DialogOptions{
		Title: composerRailCopy(locale, "WorkingHeading"), Width: 560,
	}, func() {
		d.tray.WorkingSettings.render(c, &d.tray)
	}, nil, &d.traySettingsScroll)
}

func (d *composerConversationDemo) renderConversationMessages(c *ui.Context) {
	locale := c.Locale()
	c.Key("conversation-transcript")
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(theme.SpaceSection, theme.SpaceControl).
		TrackScroll(&d.transcriptScroll).Role(ui.RoleLog).AlignItems(ui.Center).Label(galleryText(locale, "composerOriginalSizeTopic")).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(composerAttachmentsWidth).MinWidth(0).Gap(16).Children(func() {
			ui.Text(c, galleryText(locale, "composerOriginalSizeTopic")).Role(ui.RoleHeading).
				FontSize(theme.FontSection).FontWeight(600)
			c.Key("request")
			speechbubble.Bubble(c, speechbubble.Options{Text: galleryText(locale, "composerOriginalSizeRequest")})
			c.Key("response")
			speechbubble.Bubble(c, speechbubble.Options{
				Text: galleryText(locale, "composerConversationResponse"), Alignment: speechbubble.Start, Unframed: true,
			})
			for i, msg := range d.messages {
				c.Key(fmt.Sprintf("message-%d", i))
				opts := speechbubble.Options{Text: msg.text, AttachmentCount: len(msg.attachments)}
				if len(msg.attachments) != 0 {
					opts.Attachments = func() {
						ui.Column(c).FillWidth().Gap(3).Children(func() {
							for _, name := range msg.attachments {
								ui.Text(c, name).TextColor(c.Theme().TextMuted).FontSize(theme.FontCaption)
							}
						})
					}
				}
				row := speechbubble.Bubble(c, opts)
				if i == len(d.messages)-1 && d.seenMessages < len(d.messages) {
					row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollEnd})
				}
			}
		})
	})
	d.seenMessages = len(d.messages)
}

func (s *State) composerConversationOriginalSize(c *ui.Context) {
	d := &s.Composers.ConversationForm
	handlingEscape := d.prefsOpen || d.traySettingsOpen ||
		d.tray.Goal.Open || d.tray.Todo.Open || d.tray.TasksPopover.Open || d.toolbar.Context.Open() ||
		d.toolbar.Composer.HasActiveCheckout() || d.voice.VoicePhase != recorder.Idle
	w, h := c.Size()
	c.Key("composer-conversation-original-size")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "composer-conversation-back", w, h)
		s.renderComposerConversation(c, d, ui.Column(c).FillWidth().Grow(1).MinHeight(0), false)
	})
	if !handlingEscape && !d.composing && c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
}

func (s *State) composerConversationSections() []documentSection {
	d := &s.Composers.ConversationForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ConversationModule
	}
	return []documentSection{{ID: "conversation", Title: galleryText(s.locale, "composerConversationTitle"), Body: func(c *ui.Context, _ float32) {
		code := ""
		if !s.Browser.ModuleStageOnly {
			code = composerConversationSource
		}
		if s.ComponentsOnly && s.Mode == "" {
			s.originalSizeAction(c, "composer-conversation-open")
		}
		s.documentExample(c, documentExampleOptions{
			ID: composerConversationID, Label: galleryText(c.Locale(), "composerConversationTitle"),
			Code: code,
			Preview: func() {
				c.Key("composer-conversation-inline")
				stage := ui.Column(c).FillWidth().Height(540).Background(c.Theme().Background)
				s.renderComposerConversation(c, d, stage, false)
			},
		})
	}}}
}

const composerConversationSource = `c.Key("conversation-composer")
composer.Composer(c, &m.Draft, composer.Options{
    SendModeVisibility: composer.SendModeHidden,
    Status: m.status(),
    SubmitShortcut: m.inputPreferences.SubmitShortcut,
    Completion: m.completionOptions(),
    Attachments: composer.AttachmentOptions{Enabled: true},
    Toolbar: m.toolbarOptions(),
    TopTray: m.renderWorkingAndUtilities,
    Orchestration: composer.OrchestrationOptions{
        Enabled: true,
        Placement: composer.OrchestrationAboveTopTray,
        OnSteer: m.steerPending,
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
		Doc: "docs/components/composer.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.composerConversationSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			s.composerConversationSections()[0].Body(c, size.ContentWidth)
		},
	}
}
