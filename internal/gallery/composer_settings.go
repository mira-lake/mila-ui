package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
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

func renderSettingsRowIcon(icon *ui.SVG) func() {
	if icon == nil {
		return nil
	}
	return func() {
		ui.Icon(icon).Style(style.Width(theme.IconLarge), style.Height(theme.IconLarge), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
	}
}

func renderShortcutGuidePopover(d *composerInputPreferences, showOrchestration bool) {
	c := ui.Current()
	locale := c.Locale()
	tok := theme.TokensOf()

	btn := composerAction(button.Button(composerSettingsCopy(locale, "ShortcutsButton"), button.Options{
		Icon:  icons.Info,
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	}).Key("shortcuts-info-trigger").Style(composerCaptionSize()).HasPopup(ui.PopupDialog).Expanded(d.ShortcutsPopoverOpen), func() {
		d.ShortcutsPopoverOpen.Set(!d.ShortcutsPopoverOpen.Get())
	})

	surface.Popover(btn, d.ShortcutsPopoverOpen, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
			ui.Text(composerSettingsCopy(locale, "ShortcutsHeading")).
				Style(composerCaptionSize(), style.FontWeight(600), paintutil.PrimaryText(tok))
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
				ui.Dynamic(func() {
					rows := composer.ShortcutGuide(d.submitShortcut(), d.sendMode(), showOrchestration && d.QueueEnabled.Get(), d.escapeStop())
					rows = append(rows, composer.DraftBoxShortcutRows(d.draftBoxOptions())...)
					for i, row := range rows {
						ui.Row().Key(fmt.Sprintf("shortcut-row-%d", i)).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
							ui.Text(row.Action).Style(composerCaptionSize(), paintutil.SecondaryText(tok), style.Grow(1), style.MinWidth(0))
							ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(3)).Children(func() {
								parts := strings.Split(row.Keys, "+")
								for j, part := range parts {
									if j > 0 {
										ui.Text("+").Style(style.FontSize(10), paintutil.TertiaryText(tok)).AccessHidden(true)
									}

									shortcut.Kbd(strings.TrimSpace(part), shortcut.KbdOptions{Size: shortcut.CapSmall}).Key(fmt.Sprintf("cap-%d", j))
								}
							})
						})
					}
				})
			})
		})
	})
}

// Card 1: Shared Input & Submission interaction settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerInputSettingsSection(d *composerInputPreferences, showOrchestration bool) {
	c := ui.Current()
	d.seed()
	locale := c.Locale()
	settings.Section(settings.SectionOptions{
		Title:         prop.Str(composerSettingsCopy(locale, "SectionInputTitle")),
		Description:   prop.Str(composerSettingsCopy(locale, "SectionInputDesc")),
		ModifiedCount: func() int { return d.inputModifiedCount(showOrchestration) },
		ResetLabel:    prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:       d.resetInputDefaults,
		Actions: func() {
			renderShortcutGuidePopover(d, showOrchestration)
		},
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "SendTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "SendDesc")),
			Leading:     renderSettingsRowIcon(icons.CornerDownLeft()),
			Modified:    func() bool { return d.ShortcutKey.Get() != d.defaultShortcutKey() },
			OnReset:     func() { d.ShortcutKey.Set(d.defaultShortcutKey()) },
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.ShortcutKey, []segmented.SegmentOption{
					{ID: "enter", Label: "Enter"},
					{ID: "mod-enter", Label: "Ctrl+Enter"},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "SendTitle")),
					Size:  button.Small,
					Block: true,
				}).Key("submit-shortcut-seg")
			})
		}).Key("submit-shortcut")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "CollapseTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "CollapseDesc")),
			Leading:     renderSettingsRowIcon(icons.Minimize2()),
			Modified:    inverted(d.CollapseOnSubmit),
			OnReset:     setFlag(d.CollapseOnSubmit, true),
		}, func() {
			toggle.Switch(d.CollapseOnSubmit, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "CollapseTitle")),
			}).Key("collapse-on-submit-switch")
		}).Key("collapse-on-submit")

		if showOrchestration {
			s.Row(settings.RowOptions{
				Title:       prop.Str(composerSettingsCopy(locale, "EscapeStopTitle")),
				Description: prop.Str(composerSettingsCopy(locale, "EscapeStopDesc")),
				Leading:     renderSettingsRowIcon(icons.CircleStop()),
				Modified:    textDiffers(d.EscapeStop, "double"),
				OnReset:     setText(d.EscapeStop, "double"),
			}, func() {
				ui.Box().Style(style.Width(256), style.MaxWidth(style.Percent(100))).Children(func() {
					segmented.Segmented(d.EscapeStop, []segmented.SegmentOption{
						{ID: "double", Label: composerSettingsCopy(locale, "EscapeStopDouble")},
						{ID: "single", Label: composerSettingsCopy(locale, "EscapeStopSingle")},
						{ID: "off", Label: composerSettingsCopy(locale, "EscapeStopOff")},
					}, segmented.Options{
						Label: prop.Str(composerSettingsCopy(locale, "EscapeStopTitle")),
						Size:  button.Small,
						Block: true,
					}).Key("escape-stop-seg")
				})
			}).Key("escape-stop-mode")
		}

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "UsageBorderTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "UsageBorderDesc")),
			Leading:     renderSettingsRowIcon(icons.Gauge()),
			Modified:    func() bool { return d.UsageBorderMode.Get() != "" && d.UsageBorderMode.Get() != "monochrome" },
			OnReset:     setText(d.UsageBorderMode, "monochrome"),
		}, func() {
			ui.Box().Style(style.Width(280), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.UsageBorderMode, []segmented.SegmentOption{
					{ID: "off", Label: composerSettingsCopy(locale, "UsageBorderOff")},
					{ID: "monochrome", Label: composerSettingsCopy(locale, "UsageBorderMonochrome")},
					{ID: "semantic", Label: composerSettingsCopy(locale, "UsageBorderSemantic")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "UsageBorderTitle")),
					Size:  button.Small,
					Block: true,
				}).Key("usage-border-seg")
			})
		}).Key("usage-border-mode")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "PlanTintTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "PlanTintDesc")),
			Leading:     renderSettingsRowIcon(icons.Compass()),
			Modified:    d.PlanCardTint.Get,
			OnReset:     setFlag(d.PlanCardTint, false),
		}, func() {
			toggle.Switch(d.PlanCardTint, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "PlanTintTitle")),
			}).Key("plan-card-tint-switch")
		}).Key("plan-card-tint")
	}).Key("composer-input-settings-card")
}

// Card 2: Multi-slot draft box settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerDraftBoxSettingsSection(d *composerInputPreferences) {
	c := ui.Current()
	d.seed()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(composerSettingsCopy(locale, "SectionDraftBoxTitle")),
		Description:   prop.Str(composerSettingsCopy(locale, "SectionDraftBoxDesc")),
		ModifiedCount: func() int { return d.draftBoxModifiedCount() },
		ResetLabel:    prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:       d.resetDraftBoxDefaults,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DraftBoxTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DraftBoxDesc")),
			Leading:     renderSettingsRowIcon(icons.Layers()),
			Modified:    inverted(d.DraftBoxEnabled),
			OnReset:     setFlag(d.DraftBoxEnabled, true),
		}, func() {
			toggle.Switch(d.DraftBoxEnabled, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "DraftBoxTitle")),
			}).Key("draft-box-switch")
		}).Key("draft-box-enabled")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DraftSlotsTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DraftSlotsDesc")),
			Leading:     renderSettingsRowIcon(icons.SquareStack()),
			Modified:    textDiffers(d.DraftBoxSlotsKey, "2"),
			OnReset:     setText(d.DraftBoxSlotsKey, "2"),
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.DraftBoxSlotsKey, []segmented.SegmentOption{
					{ID: "2", Label: "2"},
					{ID: "3", Label: "3"},
					{ID: "4", Label: "4"},
					{ID: "6", Label: "6"},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "DraftSlotsTitle")),
					Size:  button.Small,
					Block: true,
				}).Disabled(inverted(d.DraftBoxEnabled)).Key("draft-box-slots-seg")
			})
		}).Key("draft-box-slots")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DraftPreviewTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DraftPreviewDesc")),
			Leading:     renderSettingsRowIcon(icons.Eye()),
			Modified:    inverted(d.DraftBoxPreview),
			OnReset:     setFlag(d.DraftBoxPreview, true),
		}, func() {
			toggle.Switch(d.DraftBoxPreview, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "DraftPreviewTitle")),
			}).Disabled(inverted(d.DraftBoxEnabled)).Key("draft-box-preview-switch")
		}).Key("draft-box-preview")

		draftBindings := func() []shortcut.Binding {
			return append(d.reservedComposerBindings(locale),
				shortcut.Binding{ID: "draft-prev", Label: composerSettingsCopy(locale, "DraftPrevTitle"), Scope: "composer", Chord: d.DraftPrevChord.Get()},
				shortcut.Binding{ID: "draft-next", Label: composerSettingsCopy(locale, "DraftNextTitle"), Scope: "composer", Chord: d.DraftNextChord.Get()},
			)
		}

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DraftPrevTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DraftPrevDesc")),
			Leading:     renderSettingsRowIcon(icons.Keyboard()),
			Modified:    func() bool { return !d.DraftPrevChord.Get().Equal(composer.DefaultDraftPrevShortcut()) },
			OnReset:     func() { d.DraftPrevChord.Set(composer.DefaultDraftPrevShortcut()); d.DraftPrevRec.Cancel() },
		}, func() {
			shortcut.Recorder(d.DraftPrevChord, &d.DraftPrevRec, shortcut.RecorderOptions{
				BindingID:       prop.Str("draft-prev"),
				Scope:           prop.Str("composer"),
				Label:           prop.Str(composerSettingsCopy(locale, "DraftPrevTitle")),
				Size:            theme.ControlSmall,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        prop.True,
				ResetValue:      composer.DefaultDraftPrevShortcut,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftPrevChord.Set(detail.Previous)
						if d.isReservedComposerChord(d.DraftPrevChord.Get()) {
							d.DraftPrevChord.Set(composer.DefaultDraftPrevShortcut())
						}
					}
				},
			}).Disabled(inverted(d.DraftBoxEnabled)).Key("draft-prev-rec")
		}).Key("draft-prev-shortcut")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DraftNextTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DraftNextDesc")),
			Leading:     renderSettingsRowIcon(icons.Keyboard()),
			Modified:    func() bool { return !d.DraftNextChord.Get().Equal(composer.DefaultDraftNextShortcut()) },
			OnReset:     func() { d.DraftNextChord.Set(composer.DefaultDraftNextShortcut()); d.DraftNextRec.Cancel() },
		}, func() {
			shortcut.Recorder(d.DraftNextChord, &d.DraftNextRec, shortcut.RecorderOptions{
				BindingID:       prop.Str("draft-next"),
				Scope:           prop.Str("composer"),
				Label:           prop.Str(composerSettingsCopy(locale, "DraftNextTitle")),
				Size:            theme.ControlSmall,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        prop.True,
				ResetValue:      composer.DefaultDraftNextShortcut,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftNextChord.Set(detail.Previous)
						if d.isReservedComposerChord(d.DraftNextChord.Get()) {
							d.DraftNextChord.Set(composer.DefaultDraftNextShortcut())
						}
					}
				},
			}).Disabled(inverted(d.DraftBoxEnabled)).Key("draft-next-rec")
		}).Key("draft-next-shortcut")
	}).Key("composer-draftbox-settings-card")
}

// Card 4: Attachments & long paste settings section (aligned with Composer-03).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerAttachmentsSettingsSection(d *composerInputPreferences) {
	c := ui.Current()
	d.seed()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(composerSettingsCopy(locale, "SectionAttachmentsTitle")),
		Description:   prop.Str(composerSettingsCopy(locale, "SectionAttachmentsDesc")),
		ModifiedCount: func() int { return d.attachmentsModifiedCount() },
		ResetLabel:    prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:       d.resetAttachmentsDefaults,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "LongPasteTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "LongPasteDesc")),
			Leading:     renderSettingsRowIcon(icons.FileText()),
			Modified:    textDiffers(d.LongPasteMode, "collapse"),
			OnReset:     setText(d.LongPasteMode, "collapse"),
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.LongPasteMode, []segmented.SegmentOption{
					{ID: "collapse", Label: composerSettingsCopy(locale, "LongPasteCollapse")},
					{ID: "direct", Label: composerSettingsCopy(locale, "LongPasteDirect")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "LongPasteTitle")),
					Size:  button.Small,
					Block: true,
				}).Key("long-paste-seg")
			})
		}).Key("long-paste-mode")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "AnchorsTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "AnchorsDesc")),
			Leading:     renderSettingsRowIcon(icons.Anchor()),
			Modified:    inverted(d.InlineAnchors),
			OnReset:     setFlag(d.InlineAnchors, true),
		}, func() {
			toggle.Switch(d.InlineAnchors, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "AnchorsTitle")),
			}).Key("inline-anchors-switch")
		}).Key("inline-anchors")
	}).Key("composer-attachments-settings-card")
}

// Card 2: Shared Command Palette & Completion rules section.
// Reused in Composer-02 (in-place debugging), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerCompletionSettingsSection(d *composerInputPreferences) {
	c := ui.Current()
	d.seed()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(composerSettingsCopy(locale, "SectionCompletionTitle")),
		Description:   prop.Str(composerSettingsCopy(locale, "SectionCompletionDesc")),
		ModifiedCount: func() int { return d.completionModifiedCount() },
		ResetLabel:    prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:       d.resetCompletionDefaults,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "ShortRefsTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "ShortRefsDesc")),
			Leading:     renderSettingsRowIcon(icons.Tag()),
			Modified:    inverted(d.ShortRefs),
			OnReset:     setFlag(d.ShortRefs, true),
		}, func() {
			toggle.Switch(d.ShortRefs, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "ShortRefsTitle")),
			}).Key("short-refs-switch")
		}).Key("short-refs-toggle")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DockRefsTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DockRefsDesc")),
			Leading:     renderSettingsRowIcon(icons.PanelBottom()),
			Modified:    d.ShowDockRefs.Get,
			OnReset:     setFlag(d.ShowDockRefs, false),
		}, func() {
			toggle.Switch(d.ShowDockRefs, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "DockRefsTitle")),
			}).Key("dock-refs-switch")
		}).Key("dock-refs-toggle")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DockCollapsedTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DockCollapsedDesc")),
			Leading:     renderSettingsRowIcon(icons.Paperclip()),
			Modified:    d.DockCollapsed.Get,
			OnReset:     setFlag(d.DockCollapsed, false),
		}, func() {
			toggle.Switch(d.DockCollapsed, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "DockCollapsedTitle")),
			}).Key("dock-collapsed-switch")
		}).Key("dock-collapsed-toggle")

		s.TintRow(&d.TagTintEdit, d.TagTint, settings.TintRowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "TagTintTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "TagTintDesc")),
			Leading:     renderSettingsRowIcon(icons.Palette()),
		}).Key("tag-tint-slider")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "MentionOrderTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "MentionOrderDesc")),
			Leading:     renderSettingsRowIcon(icons.FolderClosed()),
			Modified:    textDiffers(d.MentionOrder, "file"),
			OnReset:     setText(d.MentionOrder, "file"),
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.MentionOrder, []segmented.SegmentOption{
					{ID: "file", Label: composerSettingsCopy(locale, "OrderFilesFirst")},
					{ID: "folder", Label: composerSettingsCopy(locale, "OrderFoldersFirst")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "MentionOrderTitle")),
					Size:  button.Small,
					Block: true,
				}).Key("mention-order-seg")
			})
		}).Key("mention-order")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "EntityOrderTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "EntityOrderDesc")),
			Leading:     renderSettingsRowIcon(icons.Sparkles()),
			Modified:    textDiffers(d.EntityOrder, "model"),
			OnReset:     setText(d.EntityOrder, "model"),
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.EntityOrder, []segmented.SegmentOption{
					{ID: "model", Label: composerSettingsCopy(locale, "OrderModelsFirst")},
					{ID: "session", Label: composerSettingsCopy(locale, "OrderSessionsFirst")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "EntityOrderTitle")),
					Size:  button.Small,
					Block: true,
				}).Key("entity-order-seg")
			})
		}).Key("entity-order")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "MRUTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "MRUDesc")),
			Leading:     renderSettingsRowIcon(icons.History()),
			Modified:    inverted(d.PrioritizeRecent),
			OnReset:     setFlag(d.PrioritizeRecent, true),
		}, func() {
			toggle.Switch(d.PrioritizeRecent, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "MRUTitle")),
			}).Key("mru-switch")
		}).Key("mru-toggle")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "DrillDownTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "DrillDownDesc")),
			Leading:     renderSettingsRowIcon(icons.FolderOpen()),
			Modified:    inverted(d.FolderDrillDown),
			OnReset:     setFlag(d.FolderDrillDown, true),
		}, func() {
			toggle.Switch(d.FolderDrillDown, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "DrillDownTitle")),
			}).Key("drill-down-switch")
		}).Key("drill-down-toggle")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "HiddenFilesTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "HiddenFilesDesc")),
			Leading:     renderSettingsRowIcon(icons.Eye()),
			Modified:    d.IncludeHidden.Get,
			OnReset:     setFlag(d.IncludeHidden, false),
		}, func() {
			toggle.Switch(d.IncludeHidden, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "HiddenFilesTitle")),
			}).Key("hidden-files-switch")
		}).Key("hidden-files-toggle")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "SiblingTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "SiblingDesc")),
			Leading:     renderSettingsRowIcon(icons.GitBranch()),
			Modified:    inverted(d.IncludeSiblingWorkspace),
			OnReset:     setFlag(d.IncludeSiblingWorkspace, true),
		}, func() {
			toggle.Switch(d.IncludeSiblingWorkspace, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "SiblingTitle")),
			}).Key("sibling-workspace-switch")
		}).Key("sibling-workspace-toggle")
	}).Key("composer-completion-settings-card")
}

// Card 5: Shared WorkingBar & Top Utility Rail settings section wrapper (aligned with Composer-05).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerWorkingSettingsSection(tray *composerTopTray) {
	c := ui.Current()
	locale := c.Locale()
	settings.Section(settings.SectionOptions{
		Title:       prop.Str(composerSettingsCopy(locale, "SectionWorkingTitle")),
		Description: prop.Str(composerSettingsCopy(locale, "SectionWorkingDesc")),
		ModifiedCount: func() int {
			if tray.isWorkingDefault() {
				return 0
			}
			return 1
		},
		ResetLabel: prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:    tray.resetWorkingDefaults,
	}, func(s *settings.Scope) {
		s.Block(settings.BlockOptions{}, func() {
			ui.DynamicOn(func() *composerWorkingSettings { tray.changed.Get(); return tray.WorkingSettings }, func(settings *composerWorkingSettings) { settings.render(tray) })
		}).Key("working-block")
	}).Key("composer-working-settings-card")
}

// Card 6: Shared Orchestration Queue & Work Batch settings section (aligned with Composer-06).
// Reused in Composer-06 (in-place tuning), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerQueueSettingsSection(q *composerQueuePreferences, submitShortcut func() composer.SubmitShortcut) {
	c := ui.Current()
	q.seedQueue()
	locale := c.Locale()
	followUpDesc := func() string {
		guide := composer.ShortcutGuide(submitShortcut(), q.sendMode(), true, composer.EscapeStopDouble)
		overrideKeys := "Ctrl+Enter"
		if len(guide) > 2 {
			overrideKeys = guide[2].Keys
		}
		key := "composerSettingsFollowUpDescQueue"
		if q.FollowUpMode.Get() == "steer" {
			key = "composerSettingsFollowUpDescSteer"
		}
		return galleryText(locale, key, map[string]any{"override": overrideKeys})
	}
	settings.Section(settings.SectionOptions{
		Title:         prop.Str(composerSettingsCopy(locale, "SectionQueueTitle")),
		Description:   prop.Str(composerSettingsCopy(locale, "SectionQueueDesc")),
		ModifiedCount: func() int { return q.queueModifiedCount() },
		ResetLabel:    prop.Str(composerSettingsCopy(locale, "Reset")),
		OnReset:       q.resetQueueDefaults,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "QueueEnabledTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "QueueEnabledDesc")),
			Leading:     renderSettingsRowIcon(icons.ListOrdered()),
			Modified:    inverted(q.QueueEnabled),
			OnReset:     setFlag(q.QueueEnabled, true),
		}, func() {
			toggle.Switch(q.QueueEnabled, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "QueueEnabledTitle")),
			}).Key("queue-enabled-switch")
		}).Key("queue-enabled")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "FollowUpTitle")),
			Description: followUpDesc,
			Leading:     renderSettingsRowIcon(icons.Zap()),
			Modified:    textDiffers(q.FollowUpMode, "queue"),
			OnReset:     setText(q.FollowUpMode, "queue"),
		}, func() {
			ui.Box().Style(style.Width(216), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(q.FollowUpMode, []segmented.SegmentOption{
					{ID: "queue", Label: composerSettingsCopy(locale, "FollowUpQueue")},
					{ID: "steer", Label: composerSettingsCopy(locale, "FollowUpSteer")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "FollowUpTitle")),
					Size:  button.Small,
					Block: true,
				}).Disabled(inverted(q.QueueEnabled)).Key("follow-up-seg")
			})
		}).Key("follow-up-mode")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "QueuePriorityTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "QueuePriorityDesc")),
			Leading:     renderSettingsRowIcon(icons.ListFilter()),
			Modified:    textDiffers(q.QueuePriorityKey, "agent-first"),
			OnReset:     setText(q.QueuePriorityKey, "agent-first"),
		}, func() {
			ui.Box().Style(style.Width(280), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(q.QueuePriorityKey, []segmented.SegmentOption{
					{ID: "agent-first", Label: composerSettingsCopy(locale, "QueuePriorityAgentFirst")},
					{ID: "fifo", Label: composerSettingsCopy(locale, "QueuePriorityFIFO")},
					{ID: "user-first", Label: composerSettingsCopy(locale, "QueuePriorityUserFirst")},
				}, segmented.Options{
					Label: prop.Str(composerSettingsCopy(locale, "QueuePriorityTitle")),
					Size:  button.Small,
					Block: true,
				}).Disabled(inverted(q.QueueEnabled)).Key("queue-priority-seg")
			})
		}).Key("queue-priority")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "QueueAutoMergeTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "QueueAutoMergeDesc")),
			Leading:     renderSettingsRowIcon(icons.GitMerge()),
			Modified:    inverted(q.AutoMergeCallbacks),
			OnReset:     setFlag(q.AutoMergeCallbacks, true),
		}, func() {
			toggle.Switch(q.AutoMergeCallbacks, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "QueueAutoMergeTitle")),
			}).Disabled(inverted(q.QueueEnabled)).Key("queue-auto-merge-switch")
		}).Key("queue-auto-merge")

		s.Row(settings.RowOptions{
			Title:       prop.Str(composerSettingsCopy(locale, "QueueBatchCardsTitle")),
			Description: prop.Str(composerSettingsCopy(locale, "QueueBatchCardsDesc")),
			Leading:     renderSettingsRowIcon(icons.Boxes()),
			Modified:    inverted(q.ShowBatchCards),
			OnReset:     setFlag(q.ShowBatchCards, true),
		}, func() {
			toggle.Switch(q.ShowBatchCards, toggle.SwitchOptions{
				Label: prop.Str(composerSettingsCopy(locale, "QueueBatchCardsTitle")),
			}).Disabled(inverted(q.QueueEnabled)).Key("queue-batch-cards-switch")
		}).Key("queue-batch-cards")
	}).Key("composer-queue-settings-card")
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.composerSettingsSections(), d.ContentWidth)
		},
	}
}
