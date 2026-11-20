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
	Composer     composer.State
	Context      *meter.ContextCapacityState
	PlacementKey string // "above" (default placement) or "card" (in-card placement)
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
	d.Composer.ClearDraftAttachments()
	d.Composer.ClearDraft()
	railItems := d.RailItems
	d.composerTopTray.reset(locale)
	if d.WorkingSettings == nil {
		d.WorkingSettings = newComposerWorkingSettings()
	} else {
		d.RailItems = railItems
	}
	d.PlacementKey = "above"
	d.composerExecutionSettings.reset()
	d.Composer.PlanMode = true
	d.AddSeq = 0
	d.AttachSeq = 0
	d.LastAction = ""
	d.LastDetail = ""

	// Pre-populate realistic draft text & compact dock attachments so clicking
	// Withdraw (↩) immediately showcases In-Place Checkout + Auto-Stash.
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

	// Seed 4-block orchestration rail: Turn #1, Merged Turn #2 (+2), /compact barrier, Turn #3.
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
	d.Composer.EnqueueBarrier("/compact")
	d.Composer.EnqueueBlock(composerOrchCopy(locale, "SeedTurn3"), nil, nil)

	if d.Context != nil {
		d.Context.Close()
	}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-06",
			Window:   "win-1",
			Snapshot: "snap-06",
			Request:  "req-06",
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
	d.WorkingSettings.model, d.WorkingSettings.effort = d.Model, d.Effort
	t := c.Theme()

	status := composer.StatusIdle
	if _, running := d.workingExecution(); running {
		status = composer.StatusStreaming
	}

	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720).Gap(14)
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
				d.renderTopTray(c, locale, "composer-06", compactPreview)
			},
			Orchestration: composer.OrchestrationOptions{
				Enabled:   true,
				Placement: d.placement(),
				OnSteer: func(blk composer.TurnBlock) {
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
					{
						ID:         "plan",
						Label:      composerOrchCopy(locale, "ActionPlan"),
						ShortLabel: "Plan",
						Icon:       icons.Compass(),
						Toggle:     true,
						Active:     d.Composer.PlanMode,
					},
					{
						ID:         "add-barrier",
						Label:      composerOrchCopy(locale, "ActionAddBarrier"),
						ShortLabel: "/compact",
						Icon:       icons.Zap(),
					},
				},
				OnAction: func(id string) {
					switch id {
					case "plan":
						d.Composer.PlanMode = !d.Composer.PlanMode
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
				d.Composer.EnqueueSubmission(ev)
				d.LastAction = "enqueue"
				d.LastDetail = galleryText(locale, "composerOrchFeedbackEnqueued", map[string]any{
					"turns": fmt.Sprint(d.Composer.OrchestrationTurnCount()),
					"atts":  fmt.Sprint(len(ev.DraftAttachments)),
				})
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.WorkingExecKey = "stopped"
				d.LastAction = "stop"
				d.LastDetail = composerOrchCopy(locale, "FeedbackStopped")
			},
		})

		if !compactPreview {
			// Interactive workbench controls row
			c.Key("orch-controls")
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(8).Radius(10).
				Background(t.Surface).Border(1, t.Border.Alpha(.65)).Children(func() {
				ui.Text(c, composerOrchCopy(locale, "ControlsHeading")).Role(ui.RoleHeading).
					FontSize(theme.FontBody).FontWeight(600)
				c.Key("working-phase")
				segmented.Segmented(c, &d.WorkingExecKey, []segmented.SegmentOption{
					{ID: "working", Label: workCopy(locale, "Running")},
					{ID: "thinking", Label: workCopy(locale, "Thinking")},
					{ID: "waiting", Label: workCopy(locale, "Waiting")},
					{ID: "completed", Label: workCopy(locale, "Completed")},
					{ID: "stopped", Label: workCopy(locale, "Stopped")},
					{ID: "failed", Label: workCopy(locale, "Failed")},
				}, segmented.SegmentedOptions{Label: workCopy(locale, "ExecutionSettings"), Size: button.Small})

				ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					c.Key("placement-seg")
					segmented.Segmented(c, &d.PlacementKey, []segmented.SegmentOption{
						{ID: "above", Label: composerOrchCopy(locale, "PlacementAbove")},
						{ID: "card", Label: composerOrchCopy(locale, "PlacementCard")},
					}, segmented.SegmentedOptions{
						Label: composerOrchCopy(locale, "PlacementLabel"),
						Size:  button.Small,
					})

					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
						c.Key("sim-dispatch")
						button.Button(c, composerOrchCopy(locale, "BtnDispatch"), button.ButtonOptions{
							Icon:  icons.Play(),
							Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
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
						button.Button(c, composerOrchCopy(locale, "BtnAddTurn"), button.ButtonOptions{
							Icon:  icons.Plus(),
							Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
							d.AddSeq++
							d.Composer.EnqueueBlock(
								galleryText(locale, "composerOrchAddedTurnText", map[string]any{
									"n": fmt.Sprint(d.AddSeq),
								}),
								nil, nil,
							)
							d.LastAction = "add-turn"
							d.LastDetail = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
								"turns":    fmt.Sprint(d.Composer.OrchestrationTurnCount()),
								"messages": fmt.Sprint(d.Composer.OrchestrationMessageCount()),
							})
						})

						c.Key("sim-add-barrier")
						button.Button(c, composerOrchCopy(locale, "BtnAddBarrier"), button.ButtonOptions{
							Icon:  icons.Zap(),
							Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
							d.Composer.EnqueueBarrier("/compact")
							d.LastAction = "add-barrier"
							d.LastDetail = composerOrchCopy(locale, "FeedbackAddBarrier")
						})

						c.Key("sim-add-att")
						button.Button(c, composerOrchCopy(locale, "BtnAddAttach"), button.ButtonOptions{
							Icon:  icons.Paperclip(),
							Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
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
						button.Button(c, composerOrchCopy(locale, "BtnReset"), button.ButtonOptions{
							Icon:  icons.RotateCcw(),
							Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
						}).OnClick(func() {
							d.resetDemo(locale)
						})
					})
				})

				ui.Text(c, d.feedback(locale)).Role(ui.RoleStatus).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			})
		}
	})
}

func (d *composerOrchestrationDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer.
// default placement: single-row ghost orchestration rail above TopTray + 4+5 merged toolbar dock.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Status:             composer.StatusStreaming,
    SendModeVisibility: composer.SendModeHidden,
    SubmitShortcut:     composer.SubmitEnter,
    MinLines:           3,
    TopTray:            m.renderWorkingAndUtilityBar,
    Orchestration: composer.OrchestrationOptions{
        Enabled:   true,
        Placement: composer.OrchestrationAboveTopTray,
        OnSteer:   m.dispatchImmediateTurn,
        OnReject:  m.showBarrierToast,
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
        m.Composer.EnqueueSubmission(ev)
        m.Composer.ClearDraft()
    },
})`
}

func (s *State) composerOrchestrationSections() []documentSection {
	d := &s.Composers.OrchestrationForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.OrchestrationModule
	}
	d.seed(s.locale)
	return []documentSection{
		{ID: "usage", Title: composerOrchCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerOrchCopy(c.Locale(), "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerOrchestrationID,
				Label: composerOrchCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposerOrchestration(c, d, false)
				},
			})
		}},
		{ID: "working-settings", Title: composerRailCopy(s.locale, "WorkingHeading"), Body: func(c *ui.Context, _ float32) {
			if s.Browser.ModuleStageOnly {
				ui.Text(c, composerRailCopy(c.Locale(), "WorkingHeading")).Role(ui.RoleHeading).
					FontSize(theme.FontSection).FontWeight(600)
			}
			d.WorkingSettings.render(c, &d.composerTopTray)
		}},
		{ID: "contract", Title: composerOrchCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerOrchCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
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
		Doc:              "composer",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerOrchestrationSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerOrchestrationSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
