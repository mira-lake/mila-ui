package gallery

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	composerSettingsID    = "composer-settings"
	composerExpandedWidth = theme.ReadingWidthWide
)

func composerStageMaxWidth(widthKey string) float32 {
	if widthKey == "expanded" {
		return composerExpandedWidth
	}
	return theme.ReadingWidthRegular
}

func composerWidthOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "regular", Label: composerSettingsCopy(locale, "PreviewWidthRegular")},
		{ID: "expanded", Label: composerSettingsCopy(locale, "PreviewWidthExpanded")},
	}
}

type composerSettingsDemo struct {
	Composer composer.State
	Files    *dropzone.State
	Viewer   imageviewer.State
	composerInputPreferences
	tray           composerTopTray
	StageWidthKey  *ui.Signal[string] // "regular" or "expanded"
	StreamingKey   *ui.Signal[string] // "idle" or "streaming"
	UsageRemaining *ui.Signal[float64]
	QueuePaused    *ui.Signal[bool]
	CaptureCount   int
	LastAction     string
	LastEvent      composer.SubmitEvent
	editorHandle   ui.Element
	DemoSeeded     bool
	receipt        *ui.Signal[int]
}

// --- Composer-08: AI Composer Settings Overview ---

func (d *composerSettingsDemo) seedDemo(locale string) {
	if d.DemoSeeded {
		return
	}
	d.DemoSeeded = true
	d.QueuePaused = ui.NewSignal(false)
	d.receipt = ui.NewSignal(0)
	d.DefaultShortcutKey = "enter"
	d.composerInputPreferences.seed()
	d.StageWidthKey = ui.NewSignal("regular")
	d.StreamingKey = ui.NewSignal("idle")
	d.UsageRemaining = ui.NewSignal(78.0)
	if d.Files == nil {
		d.Files = dropzone.NewState()
	}
	d.tray.reset(locale)
	d.tray.WorkingExecKey = "idle"
}

func (d *composerSettingsDemo) close() {
	d.composerInputPreferences.close()
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
		d.Files = nil
	}
	d.Viewer.Close()
	d.tray.close()
}

func renderComposerSettings(d *composerSettingsDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seedDemo(locale)
	if compactPreview {
		// Compact catalog card preview highlights the Input & submission settings card.
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(680), style.Gap(10)).Children(func() {
			renderComposerInputSettingsSection(&d.composerInputPreferences, true)
		})
		return
	}

	d.bindDraftShortcuts()
	d.bindSendMode(&d.Composer, false)
	stageMaxWidth := func() float32 { return composerStageMaxWidth(d.StageWidthKey.Get()) }
	plan := ui.NewSignal(d.Composer.PlanMode)
	ui.Watch(d.StreamingKey.Get, func(key, _ string) {
		if key == "streaming" {
			d.tray.WorkingExecKey = "working"
		} else {
			d.tray.WorkingExecKey = "idle"
		}
		d.tray.changed.Notify()
	})
	ui.Column().Key("composer-settings-page").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(24)).Children(func() {
		ui.Column().Key("settings-page-header-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Title:       prop.Str(composerSettingsCopy(locale, "Title")),
				Context:     func() string { return d.overviewSummaryLine(locale) },
				Description: prop.Str(composerSettingsCopy(locale, "Description")),
				Divider:     true,
				Actions: func() {
					composerAction(button.Button(composerSettingsCopy(locale, "ResetAll"), button.Options{
						Icon:  icons.RotateCcw,
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Disabled(func() bool {
						return d.isDefault() && d.tray.isWorkingDefault() && d.UsageRemaining.Get() == 78 && !plan.Get()
					}).Key("reset-all-settings").Style(composerCaptionSize()), func() {
						d.resetDefaults()
						d.UsageRemaining.Set(78)
						d.Composer.PlanMode = false
						plan.Set(false)
						d.Composer.Refresh()
						d.tray.resetWorkingDefaults()
						d.tray.reset(locale)
						if d.StreamingKey.Peek() == "idle" {
							d.tray.WorkingExecKey = "idle"
						}
						d.tray.changed.Notify()
					})
				},
			}).Key("settings-page-header")
		})

		// Live sandbox synced with all six settings cards below; stage width
		// switches between Regular (680 DIP) and Expanded (960 DIP).

		ui.Column().Key("live-composer-stage").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(stageMaxWidth), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(composerSettingsCopy(locale, "LiveStageTitle")).
					Style(composerCaptionSize(), style.FontWeight(600), style.TextColor(style.Palette.Text), style.SingleLine(true))
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
					segmented.Segmented(d.StageWidthKey, composerWidthOptions(locale), segmented.Options{
						Label: prop.Str(composerSettingsCopy(locale, "PreviewWidthLabel")),
						Size:  button.Small,
					}).Key("preview-width-seg")

					segmented.Segmented(d.StreamingKey, []segmented.SegmentOption{
						{ID: "idle", Label: composerSettingsCopy(locale, "PreviewIdle")},
						{ID: "streaming", Label: composerSettingsCopy(locale, "PreviewStreaming")},
					}, segmented.Options{
						Label: prop.Str(composerSettingsCopy(locale, "LiveStageTitle")),
						Size:  button.Small,
						OnChange: func(string) {
							defer d.receipt.Notify()
							d.LastAction = ""
						},
					}).Key("preview-stream-seg")

					composerAction(button.Button(composerAttachmentsCopy(locale, "InsertImage"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).Key("preview-insert-image").Style(composerCaptionSize()), func() {
						d.CaptureCount++
						name := fmt.Sprintf("capture-%02d.png", d.CaptureCount)
						if item, ok := d.Files.AddPNGBytes(name, composerAttachmentsChartPNG()); ok && d.InlineAnchors.Get() {
							d.Composer.QueueAttachmentAnchor(item.ID, "image", item.Name)
						}
					})

					composerAction(button.Button(composerAttachmentsCopy(locale, "InsertLog"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).Key("preview-insert-log").Style(composerCaptionSize()), func() {
						sn := d.Composer.AddPastedSnippet(composerAttachmentsExtraLog)
						if d.InlineAnchors.Get() {
							d.Composer.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
						}
					})

					composerAction(button.Button(composerSettingsCopy(locale, "PreviewPlan"), button.Options{
						Icon: icons.Compass,
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							Selected: plan.Get,
						},
					}).Key("preview-plan-toggle").Style(composerCaptionSize()), func() {
						d.Composer.PlanMode = !d.Composer.PlanMode
						plan.Set(d.Composer.PlanMode)
						d.Composer.Refresh()
					})
				})
			})

			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
				ui.Text(composerSettingsCopy(locale, "UsageSimLabel")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true))
				ui.Box().Style(style.Grow(1), style.MinWidth(120), style.MaxWidth(240)).Children(func() {
					slider.Slider(d.UsageRemaining, 0, 100, slider.Options{
						Label: prop.Str(composerSettingsCopy(locale, "UsageSimLabel")),
						Step:  1,
					}).Disabled(textEquals(d.UsageBorderMode, "off")).Key("preview-usage-remaining-slider")
				})

				ui.Textf("%.0f%%", d.UsageRemaining).
					Style(style.Width(36), style.TextAlign(style.End), composerCaptionSize(), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true))
			})

			ui.Watch(d.DockCollapsed.Get, func(collapsed, _ bool) {
				d.Composer.SetDockCollapsed(collapsed)
			})
			type settingsCfg struct {
				streaming              bool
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
			ui.DynamicOn(func() settingsCfg {
				db := d.draftBoxOptions()
				return settingsCfg{
					streaming:              d.StreamingKey.Get() == "streaming",
					submitShortcut:         d.submitShortcut(),
					collapseOnSubmit:       d.CollapseOnSubmit.Get(),
					escapeStop:             d.escapeStop(),
					draftSlots:             db.Slots,
					draftPrev:              db.PrevShortcut,
					draftNext:              db.NextShortcut,
					hidePreview:            db.HidePreview,
					disableFolderDrillDown: !d.FolderDrillDown.Get(),
					tagTint:                d.tagTint(),
					usageMode:              d.UsageBorderMode.Get(),
					queueEnabled:           d.QueueEnabled.Get(),
					hideBatchCards:         !d.ShowBatchCards.Get(),
				}
			}, func(cfg settingsCfg) {
				var topTray func()
				if cfg.streaming {
					topTray = func() {
						d.tray.renderTopTray(locale, "composer-08-settings", false)
					}
				}
				comp := d.completionOptions(locale, composerCompletionItems(locale), cfg.disableFolderDrillDown)

				composer.Composer(&d.Composer, composer.Options{
					OnPlanModeChange: plan.Set,
					Placeholder:      prop.Str(composerSettingsCopy(locale, "Placeholder")),
					Status: func() composer.Status {
						if d.StreamingKey.Get() == "streaming" {
							return composer.StatusStreaming
						}
						return composer.StatusIdle
					},
					SendModeVisibility: composer.SendModeHidden,
					SubmitShortcut:     cfg.submitShortcut,
					CollapseOnSubmit:   cfg.collapseOnSubmit,
					EscapeStop:         cfg.escapeStop,
					DraftBox: composer.DraftBoxOptions{
						Slots:        cfg.draftSlots,
						PrevShortcut: cfg.draftPrev,
						NextShortcut: cfg.draftNext,
						HidePreview:  cfg.hidePreview,
					},
					MinLines:   2,
					MaxLines:   6,
					Completion: comp,
					Dock: composer.DockOptions{
						ShowReferences:   d.ShowDockRefs.Get,
						DefaultCollapsed: d.DockCollapsed.Peek(),
					},
					TagTint:     cfg.tagTint,
					UsageBorder: usageBorderOptionsLive(cfg.usageMode, d.UsageRemaining.Get, prop.False),
					PlanTint:    d.planTintOption,
					Attachments: composer.AttachmentOptions{
						Enabled:                  prop.True,
						Files:                    d.Files,
						ImageViewer:              &d.Viewer,
						DisableLongPasteCollapse: d.disableLongPasteCollapse,
						InlineAnchors:            d.InlineAnchors.Get,
					},
					Orchestration: composer.OrchestrationOptions{
						Enabled:        cfg.queueEnabled,
						Placement:      composer.OrchestrationAboveTopTray,
						Paused:         d.QueuePaused.Get,
						HideBatchCards: cfg.hideBatchCards,
						OnPausedChange: func(paused bool) {
							defer d.receipt.Notify()
							d.QueuePaused.Set(paused)
							if paused {
								d.LastAction = "paused"
							} else {
								d.LastAction = "resumed"
							}
						},
						OnChange: func() {
							defer d.receipt.Notify()
							d.LastAction = "queued"
						},
					},
					TopTray: topTray,
					OnEditor: func(ed *ui.TextAreaElement) {
						ed.Element.Ref(&d.editorHandle)
					},
					OnSubmit: func(ev composer.SubmitEvent) {
						defer d.receipt.Notify()
						d.LastEvent = ev
						if d.QueueEnabled.Get() && d.StreamingKey.Get() == "streaming" && ev.Mode != composer.SendModeSteer {
							d.Composer.EnqueueSubmission(ev)
							d.LastAction = "queued"
						} else {
							d.LastAction = "submitted"
						}
						d.Composer.ClearDraft()
						d.Files.Clear()
					},
					OnStop: func() {
						defer d.receipt.Notify()
						d.StreamingKey.Set("idle")
						d.QueuePaused.Set(d.Composer.OrchestrationTurnCount() > 0 || d.Composer.OrchestrationBatchCount() > 0)
						d.LastAction = "stopped"
					},
				}).Key("composer-settings-live").Style(style.MaxWidth(stageMaxWidth))
			})

			ui.Text(func() string {
				d.receipt.Get()
				d.recent.Get()
				statusLine := composerSettingsCopy(locale, "StatusIdle")
				if d.StreamingKey.Get() == "streaming" {
					statusLine = composerSettingsCopy(locale, "StatusStreaming")
				}
				switch {
				case d.LastAction == "stopped":
					statusLine = galleryText(locale, "composerConversationStopped")
				case d.LastAction == "paused":
					statusLine = composerOrchCopy(locale, "FeedbackQueuePaused")
				case d.LastAction == "resumed":
					statusLine = composerOrchCopy(locale, "FeedbackQueueResumed")
				case d.LastAction == "queued":
					if d.Composer.OrchestrationTurnCount() == 0 && d.Composer.OrchestrationBatchCount() == 0 {
						statusLine = composerOrchCopy(locale, "FeedbackQueueEmpty")
					} else {
						statusLine = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
							"turns":    strconv.Itoa(d.Composer.OrchestrationTurnCount()),
							"messages": strconv.Itoa(d.Composer.OrchestrationMessageCount()),
						})
					}
				case d.LastAction == "submitted":
					statusLine = galleryText(locale, "composerCompletionFeedbackSubmitted", map[string]any{
						"count": fmt.Sprint(len(d.LastEvent.References)),
						"text":  d.LastEvent.Text,
					})
				case d.LastPicked != "":
					statusLine = galleryText(locale, "composerSettingsStatusPicked", map[string]any{
						"token": d.LastPicked,
					})
				}

				return statusLine
			}).Role(ui.RoleStatus).
				Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
		})

		settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
			// Card 1: Input & submission (Composer-01)
			renderComposerInputSettingsSection(&d.composerInputPreferences, true)

			// Card 2: Multi-slot draft box (Composer-01)
			renderComposerDraftBoxSettingsSection(&d.composerInputPreferences)

			// Card 3: Command palette & completion (Composer-02)
			renderComposerCompletionSettingsSection(&d.composerInputPreferences)

			// Card 4: Attachments & long paste (Composer-03)
			renderComposerAttachmentsSettingsSection(&d.composerInputPreferences)

			// Card 5: WorkingBar & top utility rail (Composer-05)
			renderComposerWorkingSettingsSection(&d.tray)

			// Card 6: Orchestration queue & work batch cards (Composer-06)
			renderComposerQueueSettingsSection(&d.composerQueuePreferences, d.submitShortcut)
		}).Key("composer-settings-cards")
	})
}

func (d *composerSettingsDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer, ui/settings.
// Bind host settings state directly to composer.Options; Composer owns zero persistence.
composer.Composer(&m.Composer, composer.Options{
    Status:           m.status,
    SubmitShortcut:   prefs.SubmitShortcut,
    CollapseOnSubmit: prefs.CollapseOnSubmit,
    EscapeStop:       prefs.EscapeStop,
    DraftBox: composer.DraftBoxOptions{
        Slots:        prefs.DraftSlots,
        PrevShortcut: prefs.DraftPrevChord,
        NextShortcut: prefs.DraftNextChord,
        HidePreview:  !prefs.DraftPreview,
    },
    Orchestration: composer.OrchestrationOptions{
        Enabled:        prefs.QueueEnabled,
        Paused:         m.queuePaused.Get,
        HideBatchCards: !prefs.ShowBatchCards,
        OnPausedChange: m.setQueuePaused,
    },
    Attachments: composer.AttachmentOptions{
        Enabled:                  prop.True,
        Files:                    m.Files,
        ImageViewer:              &m.Viewer,
        DisableLongPasteCollapse: prop.Flag(prefs.DisableLongPasteCollapse),
        InlineAnchors:            prop.Flag(prefs.InlineAnchors),
    },
    Dock: composer.DockOptions{
        ShowReferences:   prop.Flag(prefs.ShowDockRefs),
        DefaultCollapsed: prefs.DockCollapsed,
    },
    TagTint:     prefs.TagTint, // zero value follows appearance DefaultTint (40%)
    UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: m.remainingQuota},
    PlanTint:    prefs.PlanTint, // zero value keeps the card neutral; theme.TintPercent(100) tints Plan mode
    Completion:  prefs.CompletionOptions(m.Candidates),
    OnSubmit:    m.sendMessage,
    OnStop:      m.stopTurn,
}).Key("chat-composer")`
}

func (s *State) composerSettingsSections() documentDetail {
	d := &s.Composers.SettingsForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.SettingsModule
	}
	d.seedDemo(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: composerSettingsCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				renderComposerSettings(d, false)
			},
		}},
		Code: d.source(),
	}
}

func composerSettingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            749,
		ID:               composerSettingsID,
		Name:             composerSettingsCopy("zh-Hans", "Title"),
		ShortName:        composerSettingsCopy("zh-Hans", "Title"),
		Purpose:          composerSettingsCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_settings.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerSettingsSections() },
	}
}
