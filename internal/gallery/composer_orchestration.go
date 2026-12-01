package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerOrchestrationID = "composer-orchestration"

type composerOrchestrationDemo struct {
	Composer              composer.State
	Context               *meter.ContextCapacityState
	PlacementKey          string // "above" (default above TopTray) or "card" (inside top edge)
	QueuePaused           bool
	suppressQueueFeedback bool
	BatchBlockID          string
	BatchStage            int // 0=silent 5/8, 1=attention 7/8 (1 failed), 2=ready 8/8
	CallbackSeq           int
	composerQueuePreferences
	composerTopTray
	composerExecutionSettings
	AddSeq    int
	AttachSeq int
	Seeded    bool
}

func (d *composerOrchestrationDemo) close() {
	d.Composer.Close()
	d.composerTopTray.close()
	if d.Context != nil {
		d.Context.Close()
	}
}

func composerOrchCopy(language, key string) string {
	return galleryText(language, "composerOrch"+key)
}

func (d *composerOrchestrationDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.resetDemo(locale)
}

func (d *composerOrchestrationDemo) resetDemo(locale string) {
	d.Composer.ClearOrchestration()
	d.Composer.ClearAllDraftSlots()
	d.composerTopTray.reset(locale)
	d.PlacementKey = "above"
	d.QueuePaused = false
	d.BatchStage = 0
	d.CallbackSeq = 0
	d.resetQueueDefaults()
	d.QueueSeeded = true
	d.composerExecutionSettings.reset()
	d.Composer.PlanMode = true
	d.AddSeq = 0
	d.AttachSeq = 0
	d.LastAction = ""
	d.LastDetail = ""

	// Seed a draft and dock attachments so withdrawing a turn exercises auto-stash.
	d.Composer.ReplaceDraft(composerOrchCopy(locale, "SeedDraft"))
	d.Composer.AddDraftAttachment(composer.QueuedAttachment{
		ID:       "seed-att-1",
		Kind:     "image",
		Name:     "layout-ref.png",
		Subtitle: "1440×900 · PNG",
	})
	d.Composer.AddDraftAttachment(composer.QueuedAttachment{
		ID:       "seed-att-2",
		Kind:     "file",
		Name:     "spec.md",
		Subtitle: "4.2 KB · Markdown",
	})
	d.Composer.AddDraftAttachment(composer.QueuedAttachment{
		ID:       "seed-att-3",
		Kind:     "ref",
		Name:     "@ui/composer/",
		Subtitle: "Directory",
	})

	// Seed a front program callback, user turns, a silent work batch card, and a /compact barrier
	// so every block type is visible in the rail and overview popover out of the box.
	d.Composer.EnqueueBlockWithPolicy(
		composerOrchCopy(locale, "SeedCallback"),
		nil, nil,
		composer.TurnSourceAgentCallback,
		composer.QueuePriorityAgentFirst,
		true,
	)
	d.Composer.EnqueueBlock(
		composerOrchCopy(locale, "SeedTurn1"),
		nil,
		[]composer.QueuedAttachment{
			{ID: "q-att-1", Kind: "image", Name: "icon-offset.png", Subtitle: "PNG"},
		},
	)
	b2a := d.Composer.EnqueueBlock(
		composerOrchCopy(locale, "SeedTurn2A"),
		nil,
		[]composer.QueuedAttachment{
			{ID: "q-att-2", Kind: "file", Name: "completion_test.go", Subtitle: "Go"},
		},
	)
	b2b := d.Composer.EnqueueBlock(composerOrchCopy(locale, "SeedTurn2B"), nil, nil)
	d.Composer.MergeBlocks(b2b.ID, b2a.ID)
	batch := d.Composer.EnqueueBatch(
		composerOrchCopy(locale, "SeedBatchLabel"),
		d.batchProgressForStage(locale, 0),
	)
	d.BatchBlockID = batch.ID
	d.Composer.EnqueueBarrier("/compact")
	d.Composer.EnqueueBlock(composerOrchCopy(locale, "SeedTurn3"), nil, nil)

	if d.Context != nil {
		d.Context.Close()
	}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-07",
			Window:   "win-1",
			Snapshot: "snap-07",
			Request:  "req-07",
			Source:   "observed",
		},
		Percent:              "67.0%",
		Used:                 meter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCopy(locale, "CatSystem"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: composerToolbarCopy(locale, "CatFiles"), Value: meter.ContextAmount{Known: true, Amount: 26000, Text: "26k"}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: composerToolbarCopy(locale, "CatTools"), Value: meter.ContextAmount{Known: true, Amount: 14000, Text: "14k"}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
			{ID: "history", Name: composerToolbarCopy(locale, "CatHistory"), Value: meter.ContextAmount{Known: true, Amount: 76000, Text: "76k"}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
		},
	})
}

func (d *composerOrchestrationDemo) batchProgressForStage(locale string, stage int) composer.BatchProgress {
	switch stage % 3 {
	case 1:
		return composer.BatchProgress{
			Completed:  7,
			Total:      8,
			Failed:     1,
			PendingAsk: 1,
			Status:     composer.BatchAttention,
			Summary:    composerOrchCopy(locale, "SeedBatchAttentionSummary"),
			Items: []string{
				composerOrchCopy(locale, "SeedBatchItem1"),
				composerOrchCopy(locale, "SeedBatchItem2"),
				composerOrchCopy(locale, "SeedBatchItemFail"),
			},
		}
	case 2:
		return composer.BatchProgress{
			Completed: 8,
			Total:     8,
			Status:    composer.BatchReady,
			Summary:   composerOrchCopy(locale, "SeedBatchReadySummary"),
			Items: []string{
				composerOrchCopy(locale, "SeedBatchItem1"),
				composerOrchCopy(locale, "SeedBatchItem2"),
				composerOrchCopy(locale, "SeedBatchItemDone"),
			},
		}
	default:
		return composer.BatchProgress{
			Completed: 5,
			Total:     8,
			Status:    composer.BatchSilent,
			Summary:   composerOrchCopy(locale, "SeedBatchSilentSummary"),
			Items: []string{
				composerOrchCopy(locale, "SeedBatchItem1"),
				composerOrchCopy(locale, "SeedBatchItem2"),
				composerOrchCopy(locale, "SeedBatchItemRunning"),
			},
		}
	}
}

func (d *composerOrchestrationDemo) placement() composer.OrchestrationPlacement {
	if d.PlacementKey == "card" {
		return composer.OrchestrationInsideCardTop
	}
	return composer.OrchestrationAboveTopTray
}

func (d *composerOrchestrationDemo) feedback(locale string) string {
	if d.LastDetail != "" {
		return d.LastDetail
	}
	return galleryText(locale, "composerOrchFeedbackIdle", map[string]any{
		"turns":    fmt.Sprint(d.Composer.OrchestrationTurnCount()),
		"messages": fmt.Sprint(d.Composer.OrchestrationMessageCount()),
	})
}

func renderComposerOrchestration(c *ui.Context, d *composerOrchestrationDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)
	d.suppressQueueFeedback = false
	d.Composer.SendMode = d.sendMode()
	d.WorkingSettings.model, d.WorkingSettings.effort = d.Model, d.Effort

	status := composer.StatusIdle
	if _, running := d.workingExecution(); running {
		status = composer.StatusStreaming
	}

	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720)
	stage.Children(func() {
		c.Key("composer-orchestration-live")
		composer.Composer(c, &d.Composer, composer.Options{
			Status:             status,
			SendModeVisibility: composer.SendModeHidden,
			SubmitShortcut:     composer.SubmitEnter,
			Placeholder:        composerOrchCopy(locale, "Placeholder"),
			MinLines:           minLines,
			MaxLines:           maxLines,
			DisableExpand:      compactPreview,
			TopTray: func(c *ui.Context) {
				d.renderTopTray(c, locale, "composer-07", compactPreview)
			},
			Orchestration: composer.OrchestrationOptions{
				Enabled:         d.QueueEnabled,
				Placement:       d.placement(),
				Paused:          d.QueuePaused,
				HasInFlightWork: d.WorkingExecKey == "working",
				HideBatchCards:  !d.ShowBatchCards,
				OnPausedChange: func(paused bool) {
					d.QueuePaused = paused
					if paused {
						d.LastAction = "pause-queue"
						d.LastDetail = composerOrchCopy(locale, "FeedbackQueuePaused")
					} else {
						d.LastAction = "resume-queue"
						d.LastDetail = composerOrchCopy(locale, "FeedbackQueueResumed")
					}
				},
				OnSteer: func(blk composer.TurnBlock) {
					d.suppressQueueFeedback = true
					d.LastAction = "steer-block"
					label := blk.Label
					if blk.Kind == composer.TurnBlockMessage && len(blk.Messages) > 0 {
						label = blk.Messages[0].Text
					}
					d.LastDetail = galleryText(locale, "composerOrchFeedbackSteer", map[string]any{
						"label": label,
					})
				},
				OnChange: func() {
					if d.suppressQueueFeedback {
						d.suppressQueueFeedback = false
						return
					}
					d.LastAction = "queue-change"
					if d.Composer.HasActiveCheckout() {
						d.LastDetail = composerOrchCopy(locale, "FeedbackCheckout")
					} else {
						d.LastDetail = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
							"turns":    fmt.Sprint(d.Composer.OrchestrationTurnCount()),
							"messages": fmt.Sprint(d.Composer.OrchestrationMessageCount()),
						})
					}
				},
				OnReject: func(reason string) {
					d.LastAction = "reject:" + reason
					d.LastDetail = composerOrchCopy(locale, "FeedbackRejectBarrier")
				},
			},
			Toolbar: composer.ToolbarOptions{
				Execution: d.composerExecutionSettings.options(locale, nil),
				Context: composer.ContextOptions{
					State:        d.Context,
					Buffer:       &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
					ReserveLabel: windowCopy(locale, "Reserve"),
				},
				Actions: []composer.ToolbarAction{
					composerPlanAction(locale),
					{
						ID:         "add-barrier",
						Label:      composerOrchCopy(locale, "ActionAddBarrier"),
						ShortLabel: "/compact",
						Icon:       icons.Zap(),
					},
				},
				OnAction: func(id string) {
					switch id {
					case "add-barrier":
						d.Composer.EnqueueBarrier("/compact")
						d.LastAction = "add-barrier"
						d.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
					}
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				text := strings.TrimSpace(ev.Text)
				if ev.Mode == composer.SendModeSteer {
					d.LastAction = "steer-submit"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackSteer", map[string]any{
						"label": text,
					})
					d.Composer.ClearDraft()
					return
				}
				if strings.EqualFold(text, "/compact") {
					d.Composer.EnqueueBarrier("/compact")
					d.LastAction = "enqueue-barrier"
					d.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
					d.Composer.ClearDraft()
					return
				}
				if !d.QueueEnabled {
					d.LastAction = "direct-submit"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackSteer", map[string]any{
						"label": text,
					})
					d.Composer.ClearDraft()
					return
				}
				blk := d.Composer.EnqueueSubmissionWithPolicy(
					ev,
					composer.TurnSourceUser, d.queuePriority(), d.AutoMergeCallbacks,
				)
				d.LastAction = "enqueue"
				d.LastDetail = galleryText(locale, "composerOrchFeedbackEnqueued", map[string]any{
					"turns": fmt.Sprint(d.Composer.OrchestrationTurnCount()),
					"atts":  fmt.Sprint(len(blk.Messages[0].Attachments)),
				})
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.WorkingExecKey = "stopped"
				d.QueuePaused = true
				d.LastAction = "stop"
				d.LastDetail = composerOrchCopy(locale, "FeedbackStoppedPaused")
			},
		})
	})
}

func renderComposerOrchestrationControls(c *ui.Context, d *composerOrchestrationDemo) {
	locale := c.Locale()
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720).Gap(14).Children(func() {
		d.renderExecutionControls(c)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			c.Key("placement-seg")
			segmented.Segmented(c, &d.PlacementKey, []segmented.SegmentOption{
				{ID: "above", Label: composerOrchCopy(locale, "PlacementAbove")},
				{ID: "card", Label: composerOrchCopy(locale, "PlacementCard")},
			}, segmented.Options{
				Label: composerOrchCopy(locale, "PlacementLabel"),
				Size:  button.Small,
			})

			ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				c.Key("sim-dispatch")
				button.Button(c, composerOrchCopy(locale, "BtnDispatch"), button.Options{
					Icon:  icons.Play(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					if d.QueuePaused {
						d.LastAction = "dispatch-paused-lock"
						d.LastDetail = composerOrchCopy(locale, "FeedbackDispatchPausedLock")
						return
					}
					if blk, ok := d.Composer.PopNextBlock(); ok {
						d.startTurn()
						d.LastAction = "dispatched"
						label := blk.Label
						if blk.Kind == composer.TurnBlockMessage && len(blk.Messages) > 0 {
							label = blk.Messages[0].Text
						}
						d.LastDetail = galleryText(locale, "composerOrchFeedbackDispatched", map[string]any{
							"label": label,
						})
					} else if d.Composer.HasActiveCheckout() {
						d.LastAction = "dispatch-paused"
						d.LastDetail = composerOrchCopy(locale, "FeedbackDispatchPaused")
					} else {
						d.LastAction = "dispatch-empty"
						d.LastDetail = composerOrchCopy(locale, "FeedbackQueueEmpty")
					}
				})

				c.Key("sim-add-turn")
				button.Button(c, composerOrchCopy(locale, "BtnAddTurn"), button.Options{
					Icon:  icons.Plus(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.AddSeq++
					d.Composer.EnqueueBlockWithPolicy(
						galleryText(locale, "composerOrchAddedTurnText", map[string]any{
							"n": fmt.Sprint(d.AddSeq),
						}),
						nil, nil,
						composer.TurnSourceUser, d.queuePriority(), d.AutoMergeCallbacks,
					)
					d.LastAction = "add-turn"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
						"turns":    fmt.Sprint(d.Composer.OrchestrationTurnCount()),
						"messages": fmt.Sprint(d.Composer.OrchestrationMessageCount()),
					})
				})

				c.Key("sim-add-callback")
				button.Button(c, composerOrchCopy(locale, "BtnAddCallback"), button.Options{
					Icon:  icons.GitMerge(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.CallbackSeq++
					d.Composer.EnqueueBlockWithPolicy(
						galleryText(locale, "composerOrchAddedCallbackText", map[string]any{
							"n": fmt.Sprint(d.CallbackSeq),
						}),
						nil, nil,
						composer.TurnSourceAgentCallback, d.queuePriority(), d.AutoMergeCallbacks,
					)
					d.LastAction = "add-callback"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
						"turns":    fmt.Sprint(d.Composer.OrchestrationTurnCount()),
						"messages": fmt.Sprint(d.Composer.OrchestrationMessageCount()),
					})
				})

				c.Key("sim-advance-batch")
				button.Button(c, composerOrchCopy(locale, "BtnAdvanceBatch"), button.Options{
					Icon:  icons.Layers(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.BatchStage = (d.BatchStage + 1) % 3
					prog := d.batchProgressForStage(locale, d.BatchStage)
					if _, ok := d.Composer.UpdateBatch(d.BatchBlockID, prog); !ok {
						created := d.Composer.EnqueueBatch(composerOrchCopy(locale, "SeedBatchLabel"), prog)
						d.BatchBlockID = created.ID
					}
					d.LastAction = "advance-batch"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackBatch", map[string]any{
						"completed": prog.Completed,
						"total":     prog.Total,
					})
				})

				c.Key("sim-add-barrier")
				button.Button(c, composerOrchCopy(locale, "BtnAddBarrier"), button.Options{
					Icon:  icons.Zap(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.Composer.EnqueueBarrier("/compact")
					d.LastAction = "add-barrier"
					d.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
				})

				c.Key("sim-add-att")
				button.Button(c, composerOrchCopy(locale, "BtnAddAttach"), button.Options{
					Icon:  icons.Paperclip(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.AttachSeq++
					name := fmt.Sprintf("capture-%d.png", d.AttachSeq)
					d.Composer.AddDraftAttachment(composer.QueuedAttachment{
						Kind:     "image",
						Name:     name,
						Subtitle: "PNG",
					})
					d.LastAction = "add-att"
					d.LastDetail = galleryText(locale, "composerOrchFeedbackAddAtt", map[string]any{
						"name": name,
					})
				})

				c.Key("sim-reset")
				button.Button(c, composerOrchCopy(locale, "BtnReset"), button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.resetDemo(locale)
				})
			})
		})

		ui.Text(c, d.feedback(locale)).Role(ui.RoleStatus).
			FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")

		renderComposerQueueSettingsSection(c, &d.composerQueuePreferences, composer.SubmitEnter)
	})
}

func (d *composerOrchestrationDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer.
// Default placement: single-row ghost orchestration rail above TopTray with master pause/resume and batch cards.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Status:             composer.StatusStreaming,
    SendModeVisibility: composer.SendModeHidden,
    SubmitShortcut:     composer.SubmitEnter,
    MinLines:           3,
    TopTray:            m.renderWorkingAndUtilityBar,
    Orchestration: composer.OrchestrationOptions{
        Enabled:         m.prefs.QueueEnabled,
        Placement:       composer.OrchestrationAboveTopTray,
        Paused:          m.queuePaused,
        HasInFlightWork: m.isRunning(),
        HideBatchCards:  !m.prefs.ShowBatchCards,
        OnPausedChange:  func(p bool) { m.queuePaused = p },
        OnSteer:         m.dispatchImmediateTurn,
        OnReject:        m.showBarrierToast,
    },
    Toolbar: composer.ToolbarOptions{
        Execution:        m.executionOptions(),
        Context:          composer.ContextOptions{State: m.Context},
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        if ev.Mode == composer.SendModeSteer {
            m.steerImmediate(ev)
            return
        }
        m.Composer.EnqueueSubmissionWithPolicy(
            ev,
            composer.TurnSourceUser, m.prefs.Priority, m.prefs.AutoMergeCallbacks,
        )
        m.Composer.ClearDraft()
    },
    OnStop: func() {
        m.stopActiveTurn()
        m.queuePaused = true
    },
})`
}

func (s *State) composerOrchestrationSections() []documentSection {
	d := &s.Composers.OrchestrationForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.OrchestrationModule
	}
	d.seed(s.locale)
	sections := []documentSection{
		{ID: "preview", Title: galleryText(s.locale, "documentSections01"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, composerOrchCopy(c.Locale(), "Description")).
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: composerOrchestrationID,
				Preview: func() {
					renderComposerOrchestration(c, d, false)
				},
			})
		}},
		{ID: "state-controls", Title: composerOrchCopy(s.locale, "ControlsHeading"), Body: func(c *ui.Context, _ float32) {
			if s.Browser.ModuleStageOnly {
				ui.Text(c, composerOrchCopy(c.Locale(), "ControlsHeading")).Role(ui.RoleHeading).
					FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			}
			renderComposerOrchestrationControls(c, d)
		}},
	}
	if s.Browser.ModuleStageOnly {
		return sections
	}
	return append(sections,
		documentSection{ID: "usage", Title: galleryText(s.locale, "documentSections02"), Body: func(c *ui.Context, _ float32) {
			s.documentCode(c, composerOrchestrationID, composerOrchCopy(c.Locale(), "Title"), d.source())
		}},
		documentSection{ID: "contract", Title: composerOrchCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerOrchCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	)
}

func composerOrchestrationCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            764,
		ID:               composerOrchestrationID,
		Name:             composerOrchCopy("zh-Hans", "Title"),
		ShortName:        composerOrchCopy("zh-Hans", "Title"),
		Purpose:          composerOrchCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		sourceFile:       "composer_orchestration.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerOrchestrationSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerOrchestrationSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
