package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

const composerOrchestrationID = "composer-orchestration"

type composerOrchestrationDemo struct {
	Composer       composer.State
	Context        *meter.ContextCapacityState
	PlacementKey   string // "above" (default placement) or "card" (in-card placement)
	AgentStreaming bool
	Provider       string
	Model          string
	Effort         string
	Speed          string
	Fast           bool
	Favorites      map[string]bool
	Branch         string
	AddSeq         int
	AttachSeq      int
	LastAction     string
	LastDetail     string
	GhostMenuOpen  bool
	Seeded         bool
}

func (d *composerOrchestrationDemo) close() {
	d.Composer.Close()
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
	d.PlacementKey = "above"
	d.AgentStreaming = true
	d.Provider = "codex"
	d.Model = "gpt-6.2-sol"
	d.Effort = "xhigh"
	d.Speed = "standard"
	d.Fast = false
	d.Favorites = map[string]bool{
		"gpt-6.2-sol":     true,
		"claude-opus-5-5": true,
	}
	d.Branch = "feat/ai-composer"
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

func (d *composerOrchestrationDemo) executionOptions(locale string) composer.ExecutionOptions {
	models := composerToolbarExecutionModels(locale, d.Favorites)
	syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)
	return composer.ExecutionOptions{
		Providers:        composerToolbarExecutionProviders(locale),
		ProviderID:       d.Provider,
		OnProviderChange: func(id string) { d.Provider = id },
		Models:           models,
		ModelID:          d.Model,
		OnModelChange: func(id string) {
			d.Model = id
			syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)
		},
		OnToggleFavorite: func(modelID string) {
			if d.Favorites == nil {
				d.Favorites = map[string]bool{}
			}
			d.Favorites[modelID] = !d.Favorites[modelID]
		},
		Effort:         d.Effort,
		OnEffortChange: func(id string) { d.Effort = id },
		Speed:          d.Speed,
		OnSpeedChange: func(id string) {
			d.Speed = id
			d.Fast = id != "standard"
		},
		Fast: d.Fast,
		OnFastChange: func(on bool) {
			d.Fast = on
			if !on {
				d.Speed = "standard"
			} else if d.Speed == "standard" || d.Speed == "" {
				d.Speed = "fast"
			}
		},
	}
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

func renderComposerOrchTopTray(c *ui.Context, d *composerOrchestrationDemo, locale string, compactPreview bool) {
	t := c.Theme()
	c.Key("orch-top-tray")
	tray := ui.Row(c).FillWidth().MinWidth(0).Height(36).Margin(0, 0, 6, 0).
		AlignItems(ui.Center).Gap(8)
	trayW := tray.Bounds().W
	if trayW <= 0 {
		trayW, _ = c.Size()
	}
	hideGhostStrip := compactPreview || (trayW > 0 && trayW < 540)
	hideVerboseMetrics := compactPreview || (trayW > 0 && trayW < 420)
	tray.Children(func() {
		// Left: genuine ui/working.WorkingBar in a constant 36-DIP slot
		ui.Box(c).Grow(1).MinWidth(0).Height(36).Children(func() {
			ref := working.MetricsRef{
				Session: "composer-06",
				Thread:  "orchestration",
				Round:   "1",
				Window:  fmt.Sprintf("composer-06-%p", d),
			}
			exec := working.ExecutionWorking
			status := ""
			terminal := false
			outcome := ""
			if !d.AgentStreaming {
				exec = working.ExecutionStopped
				terminal = true
				outcome = stateCopy(locale, "Stopped")
			}
			metrics := workingStateReadings(locale, "12.4s", "18.6k", "≈ 48", "")
			ids := []string{"elapsed", "total"}
			if hideVerboseMetrics {
				ids = nil
				metrics = nil
			}
			c.Key("working-bar")
			working.WorkingBar(c, working.WorkingBarOptions{
				Visible:         true,
				Status:          status,
				Execution:       exec,
				Activity:        working.WorkingCodex,
				AnimateActivity: true,
				ReduceMotion:    compactPreview,
				MetricsOptions: working.MetricsOptions{
					Slot: ref,
					IDs:  ids,
					Snapshot: working.MetricsSnapshot{
						Ref:      ref,
						Terminal: terminal,
						Outcome:  outcome,
						Metrics:  metrics,
					},
				},
			})
		})

		// Right: quiet ghost utility strip (offloading B2, host-owned outside WorkingBar)
		ghostItems := []struct {
			key   string
			label string
			icon  *ui.SVG
		}{
			{"todo", "Todo 2/3", icons.Check()},
			{"goal", "Goal", icons.Compass()},
			{"side", "/side", icons.MessageSquare()},
			{"recap", "/recap", icons.History()},
		}
		if !hideGhostStrip {
			d.GhostMenuOpen = false
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
				for _, it := range ghostItems {
					it := it
					c.Key("ghost-" + it.key)
					b := ui.ButtonBase(c).Height(24).Padding(0, 6).Radius(6).Shrink(0).
						AlignItems(ui.Center).Gap(4).KeepFocus().Label(it.label)
					fg := t.TextMuted.Alpha(.76)
					if b.Hovered() {
						b.Background(t.SurfaceHover)
						fg = t.Text
					}
					b.Children(func() {
						ui.Icon(c, it.icon).Size(11, 11).TextColor(fg).AccessHidden(true)
						ui.Text(c, it.label).FontSize(11).TextColor(fg).SingleLine()
					})
					b.OnClick(func() {
						d.LastAction = "utility:" + it.key
						d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{
							"label": it.label,
						})
					})
				}
			})
		} else if !compactPreview {
			moreLabel := galleryText(locale, "menuBarMore")
			c.Key("ghost-overflow-btn")
			moreBtn := ui.ButtonBase(c).Size(24, 24).Radius(6).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).KeepFocus().Cursor(ui.CursorPointer).
				HasPopup(ui.PopupMenu).Expanded(d.GhostMenuOpen).
				Label(moreLabel).Tooltip(moreLabel)
			fg := t.TextMuted.Alpha(.76)
			if moreBtn.Hovered() || d.GhostMenuOpen {
				moreBtn.Background(t.SurfaceHover)
				fg = t.Text
			}
			moreBtn.Children(func() {
				ui.Icon(c, icons.Ellipsis()).Size(13, 13).TextColor(fg).AccessHidden(true)
			})
			moreBtn.OnClick(func() {
				d.GhostMenuOpen = !d.GhostMenuOpen
			})
			if d.GhostMenuOpen {
				c.Key("ghost-overflow-popover")
				surface.PopoverWith(c, moreBtn, &d.GhostMenuOpen, surface.PopoverOptions{
					Placement: surface.PopoverBelowEnd,
					Width:     156,
					Padding:   4,
					Gap:       4,
				}, func() {
					ui.Column(c).FillWidth().Gap(2).Children(func() {
						for _, it := range ghostItems {
							it := it
							c.Key("ghost-menu-" + it.key)
							item := ui.ButtonBase(c).FillWidth().Height(28).Padding(0, 8).Radius(6).
								AlignItems(ui.Center).Gap(7).Cursor(ui.CursorPointer).Label(it.label)
							itemFg := t.TextMuted
							if item.Hovered() || item.Focused() {
								item.Background(t.SurfaceHover)
								itemFg = t.Text
							}
							item.Children(func() {
								ui.Icon(c, it.icon).Size(12, 12).TextColor(itemFg).AccessHidden(true)
								ui.Text(c, it.label).FontSize(12).TextColor(t.Text).SingleLine()
							})
							item.OnClick(func() {
								d.GhostMenuOpen = false
								d.LastAction = "utility:" + it.key
								d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{
									"label": it.label,
								})
							})
						}
					})
				})
			}
		}
	})
}

func renderComposerOrchestration(c *ui.Context, d *composerOrchestrationDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)
	t := c.Theme()

	status := composer.StatusIdle
	if d.AgentStreaming {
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
				renderComposerOrchTopTray(c, d, locale, compactPreview)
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
				CompactDraftDock: true,
				Execution:        d.executionOptions(locale),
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
			Workspace: composer.WorkspaceOptions{
				Host:      "node-a · mila-ui (worktree)",
				HostTitle: "node-a",
				HostIcon:  icons.Server(),
				Branch: composer.SelectorOptions{
					Value: d.Branch,
					Choices: []picker.SelectOption{
						{ID: "feat/ai-composer", Label: "feat/ai-composer"},
						{ID: "main", Label: "main"},
					},
					OnChange: func(name string) {
						d.Branch = name
					},
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				text := strings.TrimSpace(ev.Text)
				atts := d.Composer.ConsumeIncludedDraftAttachments()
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
				d.Composer.EnqueueBlock(ev.Text, ev.References, atts)
				d.LastAction = "enqueue"
				d.LastDetail = galleryText(locale, "composerOrchFeedbackEnqueued", map[string]any{
					"turns": fmt.Sprint(d.Composer.OrchestrationTurnCount()),
					"atts":  fmt.Sprint(len(atts)),
				})
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.AgentStreaming = false
				d.LastAction = "stop"
				d.LastDetail = composerOrchCopy(locale, "FeedbackStopped")
			},
		})

		if !compactPreview {
			// Interactive workbench controls row
			c.Key("orch-controls")
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(8).Radius(10).
				Background(t.Surface).Border(1, t.Border.Alpha(.65)).Children(func() {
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
								d.AgentStreaming = true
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
    TopTray:            m.renderWorkingAndGhostUtilityBar,
    Orchestration: composer.OrchestrationOptions{
        Enabled:   true,
        Placement: composer.OrchestrationAboveTopTray,
        OnSteer:   m.dispatchImmediateTurn,
        OnReject:  m.showBarrierToast,
    },
    Toolbar: composer.ToolbarOptions{
        CompactDraftDock: true,
        Execution:        m.executionOptions(),
        Context:          composer.ContextOptions{State: m.Context},
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        atts := m.Composer.ConsumeIncludedDraftAttachments()
        if ev.Mode == composer.SendModeSteer {
            m.steerImmediate(ev.Text, ev.References, atts)
            return
        }
        m.Composer.EnqueueBlock(ev.Text, ev.References, atts)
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
		{ID: "contract", Title: composerOrchCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerOrchCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func composerOrchestrationCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            761,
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
