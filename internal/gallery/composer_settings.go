package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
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
	StageWidthKey  string // "regular" or "expanded"
	StreamingKey   string // "idle" or "streaming"
	UsageRemaining float64
	QueuePaused    bool
	CaptureCount   int
	LastAction     string
	LastEvent      composer.SubmitEvent
	editorHandle   ui.Handle
	DemoSeeded     bool
}

func renderSettingsRowIcon(c *ui.Context, icon *ui.SVG) func() {
	if icon == nil {
		return nil
	}
	return func() {
		ui.Icon(c, icon).Size(theme.IconLarge, theme.IconLarge).TextColor(c.Theme().TextMuted).AccessHidden(true)
	}
}

func renderShortcutGuidePopover(c *ui.Context, d *composerInputPreferences, rows []composer.ShortcutRow) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	c.Key("shortcuts-info-trigger")
	btn := button.Button(c, composerSettingsCopy(locale, "ShortcutsButton"), button.Options{
		Icon:  icons.Info(),
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	}).FontSize(theme.TokensOf(c).Typography.Caption).HasPopup(ui.PopupDialog).Expanded(d.ShortcutsPopoverOpen).OnClick(func() {
		d.ShortcutsPopoverOpen = !d.ShortcutsPopoverOpen
	})

	c.Key("shortcuts-info-popover")
	surface.Popover(c, btn, &d.ShortcutsPopoverOpen, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Text(c, composerSettingsCopy(locale, "ShortcutsHeading")).
				FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				for i, row := range rows {
					c.Key(fmt.Sprintf("shortcut-row-%d", i))
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
						ui.Text(c, row.Action).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3).Children(func() {
							parts := strings.Split(row.Keys, "+")
							for j, part := range parts {
								if j > 0 {
									ui.Text(c, "+").FontSize(10).TextColor(tok.Text.Tertiary).AccessHidden(true)
								}
								c.Key(fmt.Sprintf("cap-%d", j))
								shortcut.Kbd(c, strings.TrimSpace(part), shortcut.KbdOptions{Size: shortcut.CapSmall})
							}
						})
					})
				}
			})
		})
	}).Role(ui.RoleDialog).Label(composerSettingsCopy(locale, "ShortcutsButton"))
}

// Card 1: Shared Input & Submission interaction settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerInputSettingsSection(c *ui.Context, d *composerInputPreferences, showOrchestration bool) {
	d.seed()
	locale := c.Locale()
	guide := composer.ShortcutGuide(c, d.submitShortcut(), d.sendMode(), showOrchestration && d.QueueEnabled, d.escapeStop())
	guide = append(guide, composer.DraftBoxShortcutRows(c, d.draftBoxOptions())...)

	c.Key("composer-input-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionInputTitle"),
		Description:   composerSettingsCopy(locale, "SectionInputDesc"),
		ModifiedCount: d.inputModifiedCount(showOrchestration),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetInputDefaults,
		Actions: func() {
			renderShortcutGuidePopover(c, d, guide)
		},
	}, func(s *settings.Scope) {
		s.Row(c.Key("submit-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "SendTitle"),
			Description: composerSettingsCopy(locale, "SendDesc"),
			Leading:     renderSettingsRowIcon(c, icons.CornerDownLeft()),
			Modified:    d.ShortcutKey != d.defaultShortcutKey(),
			OnReset:     func() { d.ShortcutKey = d.defaultShortcutKey() },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("submit-shortcut-seg")
				segmented.Segmented(c, &d.ShortcutKey, []segmented.SegmentOption{
					{ID: "enter", Label: "Enter"},
					{ID: "mod-enter", Label: "Ctrl+Enter"},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "SendTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("collapse-on-submit"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "CollapseTitle"),
			Description: composerSettingsCopy(locale, "CollapseDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Minimize2()),
			Modified:    !d.CollapseOnSubmit,
			OnReset:     func() { d.CollapseOnSubmit = true },
		}, func() {
			c.Key("collapse-on-submit-switch")
			toggle.Switch(c, &d.CollapseOnSubmit, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "CollapseTitle"),
			})
		})

		if showOrchestration {
			s.Row(c.Key("escape-stop-mode"), settings.RowOptions{
				Title:       composerSettingsCopy(locale, "EscapeStopTitle"),
				Description: composerSettingsCopy(locale, "EscapeStopDesc"),
				Leading:     renderSettingsRowIcon(c, icons.CircleStop()),
				Modified:    d.EscapeStop != "double",
				OnReset:     func() { d.EscapeStop = "double" },
			}, func() {
				ui.Box(c).Width(256).MaxWidthPercent(100).Children(func() {
					c.Key("escape-stop-seg")
					segmented.Segmented(c, &d.EscapeStop, []segmented.SegmentOption{
						{ID: "double", Label: composerSettingsCopy(locale, "EscapeStopDouble")},
						{ID: "single", Label: composerSettingsCopy(locale, "EscapeStopSingle")},
						{ID: "off", Label: composerSettingsCopy(locale, "EscapeStopOff")},
					}, segmented.Options{
						Label: composerSettingsCopy(locale, "EscapeStopTitle"),
						Size:  button.Small,
						Block: true,
					})
				})
			})
		}

		s.Row(c.Key("usage-border-mode"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "UsageBorderTitle"),
			Description: composerSettingsCopy(locale, "UsageBorderDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Gauge()),
			Modified:    d.UsageBorderMode != "" && d.UsageBorderMode != "monochrome",
			OnReset:     func() { d.UsageBorderMode = "monochrome" },
		}, func() {
			ui.Box(c).Width(280).MaxWidthPercent(100).Children(func() {
				c.Key("usage-border-seg")
				segmented.Segmented(c, &d.UsageBorderMode, []segmented.SegmentOption{
					{ID: "off", Label: composerSettingsCopy(locale, "UsageBorderOff")},
					{ID: "monochrome", Label: composerSettingsCopy(locale, "UsageBorderMonochrome")},
					{ID: "semantic", Label: composerSettingsCopy(locale, "UsageBorderSemantic")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "UsageBorderTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("plan-card-tint"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "PlanTintTitle"),
			Description: composerSettingsCopy(locale, "PlanTintDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Compass()),
			Modified:    d.PlanCardTint,
			OnReset:     func() { d.PlanCardTint = false },
		}, func() {
			c.Key("plan-card-tint-switch")
			toggle.Switch(c, &d.PlanCardTint, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "PlanTintTitle"),
			})
		})
	})
}

// Card 2: Multi-slot draft box settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerDraftBoxSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-draftbox-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionDraftBoxTitle"),
		Description:   composerSettingsCopy(locale, "SectionDraftBoxDesc"),
		ModifiedCount: d.draftBoxModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetDraftBoxDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("draft-box-enabled"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftBoxTitle"),
			Description: composerSettingsCopy(locale, "DraftBoxDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Layers()),
			Modified:    !d.DraftBoxEnabled,
			OnReset:     func() { d.DraftBoxEnabled = true },
		}, func() {
			c.Key("draft-box-switch")
			toggle.Switch(c, &d.DraftBoxEnabled, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DraftBoxTitle"),
			})
		})

		s.Row(c.Key("draft-box-slots"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftSlotsTitle"),
			Description: composerSettingsCopy(locale, "DraftSlotsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.SquareStack()),
			Modified:    d.DraftBoxSlotsKey != "2",
			OnReset:     func() { d.DraftBoxSlotsKey = "2" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("draft-box-slots-seg")
				segmented.Segmented(c, &d.DraftBoxSlotsKey, []segmented.SegmentOption{
					{ID: "2", Label: "2"},
					{ID: "3", Label: "3"},
					{ID: "4", Label: "4"},
					{ID: "6", Label: "6"},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "DraftSlotsTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !d.DraftBoxEnabled,
				})
			})
		})

		s.Row(c.Key("draft-box-preview"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftPreviewTitle"),
			Description: composerSettingsCopy(locale, "DraftPreviewDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Eye()),
			Modified:    !d.DraftBoxPreview,
			OnReset:     func() { d.DraftBoxPreview = true },
		}, func() {
			c.Key("draft-box-preview-switch")
			toggle.Switch(c, &d.DraftBoxPreview, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "DraftPreviewTitle"),
				Disabled: !d.DraftBoxEnabled,
			})
		})

		d.reconcileDraftShortcuts()
		draftBindings := append(d.reservedComposerBindings(locale),
			shortcut.Binding{ID: "draft-prev", Label: composerSettingsCopy(locale, "DraftPrevTitle"), Scope: "composer", Chord: d.DraftPrevChord},
			shortcut.Binding{ID: "draft-next", Label: composerSettingsCopy(locale, "DraftNextTitle"), Scope: "composer", Chord: d.DraftNextChord},
		)

		s.Row(c.Key("draft-prev-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftPrevTitle"),
			Description: composerSettingsCopy(locale, "DraftPrevDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    !d.DraftPrevChord.Equal(composer.DefaultDraftPrevShortcut()),
			OnReset:     func() { d.DraftPrevChord = composer.DefaultDraftPrevShortcut(); d.DraftPrevRec.Cancel() },
		}, func() {
			c.Key("draft-prev-rec")
			shortcut.Recorder(c, &d.DraftPrevChord, &d.DraftPrevRec, shortcut.RecorderOptions{
				BindingID:       "draft-prev",
				Scope:           "composer",
				Label:           composerSettingsCopy(locale, "DraftPrevTitle"),
				Size:            button.Small,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        true,
				ResetValue:      composer.DefaultDraftPrevShortcut(),
				Disabled:        !d.DraftBoxEnabled,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftPrevChord = detail.Previous
						if d.isReservedComposerChord(d.DraftPrevChord) {
							d.DraftPrevChord = composer.DefaultDraftPrevShortcut()
						}
					}
				},
			})
		})

		s.Row(c.Key("draft-next-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftNextTitle"),
			Description: composerSettingsCopy(locale, "DraftNextDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    !d.DraftNextChord.Equal(composer.DefaultDraftNextShortcut()),
			OnReset:     func() { d.DraftNextChord = composer.DefaultDraftNextShortcut(); d.DraftNextRec.Cancel() },
		}, func() {
			c.Key("draft-next-rec")
			shortcut.Recorder(c, &d.DraftNextChord, &d.DraftNextRec, shortcut.RecorderOptions{
				BindingID:       "draft-next",
				Scope:           "composer",
				Label:           composerSettingsCopy(locale, "DraftNextTitle"),
				Size:            button.Small,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        true,
				ResetValue:      composer.DefaultDraftNextShortcut(),
				Disabled:        !d.DraftBoxEnabled,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftNextChord = detail.Previous
						if d.isReservedComposerChord(d.DraftNextChord) {
							d.DraftNextChord = composer.DefaultDraftNextShortcut()
						}
					}
				},
			})
		})
	})
}

// Card 4: Attachments & long paste settings section (aligned with Composer-03).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerAttachmentsSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-attachments-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionAttachmentsTitle"),
		Description:   composerSettingsCopy(locale, "SectionAttachmentsDesc"),
		ModifiedCount: d.attachmentsModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetAttachmentsDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("long-paste-mode"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "LongPasteTitle"),
			Description: composerSettingsCopy(locale, "LongPasteDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FileText()),
			Modified:    d.LongPasteMode != "collapse",
			OnReset:     func() { d.LongPasteMode = "collapse" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("long-paste-seg")
				segmented.Segmented(c, &d.LongPasteMode, []segmented.SegmentOption{
					{ID: "collapse", Label: composerSettingsCopy(locale, "LongPasteCollapse")},
					{ID: "direct", Label: composerSettingsCopy(locale, "LongPasteDirect")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "LongPasteTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("inline-anchors"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "AnchorsTitle"),
			Description: composerSettingsCopy(locale, "AnchorsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Anchor()),
			Modified:    !d.InlineAnchors,
			OnReset:     func() { d.InlineAnchors = true },
		}, func() {
			c.Key("inline-anchors-switch")
			toggle.Switch(c, &d.InlineAnchors, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "AnchorsTitle"),
			})
		})
	})
}

// Card 2: Shared Command Palette & Completion rules section.
// Reused in Composer-02 (in-place debugging), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerCompletionSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-completion-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionCompletionTitle"),
		Description:   composerSettingsCopy(locale, "SectionCompletionDesc"),
		ModifiedCount: d.completionModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetCompletionDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("short-refs-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "ShortRefsTitle"),
			Description: composerSettingsCopy(locale, "ShortRefsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Tag()),
			Modified:    !d.ShortRefs,
			OnReset:     func() { d.ShortRefs = true },
		}, func() {
			c.Key("short-refs-switch")
			toggle.Switch(c, &d.ShortRefs, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "ShortRefsTitle"),
			})
		})

		s.Row(c.Key("dock-refs-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DockRefsTitle"),
			Description: composerSettingsCopy(locale, "DockRefsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.PanelBottom()),
			Modified:    d.ShowDockRefs,
			OnReset:     func() { d.ShowDockRefs = false },
		}, func() {
			c.Key("dock-refs-switch")
			toggle.Switch(c, &d.ShowDockRefs, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DockRefsTitle"),
			})
		})

		s.Row(c.Key("dock-collapsed-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DockCollapsedTitle"),
			Description: composerSettingsCopy(locale, "DockCollapsedDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Paperclip()),
			Modified:    d.DockCollapsed,
			OnReset:     func() { d.DockCollapsed = false },
		}, func() {
			c.Key("dock-collapsed-switch")
			toggle.Switch(c, &d.DockCollapsed, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DockCollapsedTitle"),
			})
		})

		s.TintRow(c.Key("tag-tint-slider"), &d.TagTintEdit, &d.TagTint, settings.TintRowOptions{
			Title:       composerSettingsCopy(locale, "TagTintTitle"),
			Description: composerSettingsCopy(locale, "TagTintDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Palette()),
		})

		s.Row(c.Key("mention-order"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "MentionOrderTitle"),
			Description: composerSettingsCopy(locale, "MentionOrderDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FolderClosed()),
			Modified:    d.MentionOrder != "file",
			OnReset:     func() { d.MentionOrder = "file" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("mention-order-seg")
				segmented.Segmented(c, &d.MentionOrder, []segmented.SegmentOption{
					{ID: "file", Label: composerSettingsCopy(locale, "OrderFilesFirst")},
					{ID: "folder", Label: composerSettingsCopy(locale, "OrderFoldersFirst")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "MentionOrderTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("entity-order"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "EntityOrderTitle"),
			Description: composerSettingsCopy(locale, "EntityOrderDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Sparkles()),
			Modified:    d.EntityOrder != "model",
			OnReset:     func() { d.EntityOrder = "model" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("entity-order-seg")
				segmented.Segmented(c, &d.EntityOrder, []segmented.SegmentOption{
					{ID: "model", Label: composerSettingsCopy(locale, "OrderModelsFirst")},
					{ID: "session", Label: composerSettingsCopy(locale, "OrderSessionsFirst")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "EntityOrderTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("mru-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "MRUTitle"),
			Description: composerSettingsCopy(locale, "MRUDesc"),
			Leading:     renderSettingsRowIcon(c, icons.History()),
			Modified:    !d.PrioritizeRecent,
			OnReset:     func() { d.PrioritizeRecent = true },
		}, func() {
			c.Key("mru-switch")
			toggle.Switch(c, &d.PrioritizeRecent, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "MRUTitle"),
			})
		})

		s.Row(c.Key("drill-down-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DrillDownTitle"),
			Description: composerSettingsCopy(locale, "DrillDownDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FolderOpen()),
			Modified:    !d.FolderDrillDown,
			OnReset:     func() { d.FolderDrillDown = true },
		}, func() {
			c.Key("drill-down-switch")
			toggle.Switch(c, &d.FolderDrillDown, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DrillDownTitle"),
			})
		})

		s.Row(c.Key("hidden-files-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "HiddenFilesTitle"),
			Description: composerSettingsCopy(locale, "HiddenFilesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Eye()),
			Modified:    d.IncludeHidden,
			OnReset:     func() { d.IncludeHidden = false },
		}, func() {
			c.Key("hidden-files-switch")
			toggle.Switch(c, &d.IncludeHidden, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "HiddenFilesTitle"),
			})
		})

		s.Row(c.Key("sibling-workspace-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "SiblingTitle"),
			Description: composerSettingsCopy(locale, "SiblingDesc"),
			Leading:     renderSettingsRowIcon(c, icons.GitBranch()),
			Modified:    !d.IncludeSiblingWorkspace,
			OnReset:     func() { d.IncludeSiblingWorkspace = true },
		}, func() {
			c.Key("sibling-workspace-switch")
			toggle.Switch(c, &d.IncludeSiblingWorkspace, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "SiblingTitle"),
			})
		})
	})
}

// Card 5: Shared WorkingBar & Top Utility Rail settings section wrapper (aligned with Composer-05).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerWorkingSettingsSection(c *ui.Context, tray *composerTopTray) {
	locale := c.Locale()
	modCount := 0
	if !tray.isWorkingDefault() {
		modCount = 1
	}
	c.Key("composer-working-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionWorkingTitle"),
		Description:   composerSettingsCopy(locale, "SectionWorkingDesc"),
		ModifiedCount: modCount,
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       tray.resetWorkingDefaults,
	}, func(s *settings.Scope) {
		s.Block(c.Key("working-block"), settings.BlockOptions{}, func() {
			tray.WorkingSettings.render(c, tray)
		})
	})
}

// Card 6: Shared Orchestration Queue & Work Batch settings section (aligned with Composer-06).
// Reused in Composer-06 (in-place tuning), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerQueueSettingsSection(c *ui.Context, q *composerQueuePreferences, submitShortcut composer.SubmitShortcut) {
	q.seedQueue()
	locale := c.Locale()
	guide := composer.ShortcutGuide(c, submitShortcut, q.sendMode(), true, composer.EscapeStopDouble)
	overrideKeys := "Ctrl+Enter"
	if len(guide) > 2 {
		overrideKeys = guide[2].Keys
	}
	followUpDesc := galleryText(locale, "composerSettingsFollowUpDescQueue", map[string]any{"override": overrideKeys})
	if q.FollowUpMode == "steer" {
		followUpDesc = galleryText(locale, "composerSettingsFollowUpDescSteer", map[string]any{"override": overrideKeys})
	}

	c.Key("composer-queue-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionQueueTitle"),
		Description:   composerSettingsCopy(locale, "SectionQueueDesc"),
		ModifiedCount: q.queueModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       q.resetQueueDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("queue-enabled"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueEnabledTitle"),
			Description: composerSettingsCopy(locale, "QueueEnabledDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListOrdered()),
			Modified:    !q.QueueEnabled,
			OnReset:     func() { q.QueueEnabled = true },
		}, func() {
			c.Key("queue-enabled-switch")
			toggle.Switch(c, &q.QueueEnabled, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "QueueEnabledTitle"),
			})
		})

		s.Row(c.Key("follow-up-mode"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "FollowUpTitle"),
			Description: followUpDesc,
			Leading:     renderSettingsRowIcon(c, icons.Zap()),
			Modified:    q.FollowUpMode != "queue",
			OnReset:     func() { q.FollowUpMode = "queue" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("follow-up-seg")
				segmented.Segmented(c, &q.FollowUpMode, []segmented.SegmentOption{
					{ID: "queue", Label: composerSettingsCopy(locale, "FollowUpQueue")},
					{ID: "steer", Label: composerSettingsCopy(locale, "FollowUpSteer")},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "FollowUpTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !q.QueueEnabled,
				})
			})
		})

		s.Row(c.Key("queue-priority"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueuePriorityTitle"),
			Description: composerSettingsCopy(locale, "QueuePriorityDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListFilter()),
			Modified:    q.QueuePriorityKey != "agent-first",
			OnReset:     func() { q.QueuePriorityKey = "agent-first" },
		}, func() {
			ui.Box(c).Width(280).MaxWidthPercent(100).Children(func() {
				c.Key("queue-priority-seg")
				segmented.Segmented(c, &q.QueuePriorityKey, []segmented.SegmentOption{
					{ID: "agent-first", Label: composerSettingsCopy(locale, "QueuePriorityAgentFirst")},
					{ID: "fifo", Label: composerSettingsCopy(locale, "QueuePriorityFIFO")},
					{ID: "user-first", Label: composerSettingsCopy(locale, "QueuePriorityUserFirst")},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "QueuePriorityTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !q.QueueEnabled,
				})
			})
		})

		s.Row(c.Key("queue-auto-merge"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueAutoMergeTitle"),
			Description: composerSettingsCopy(locale, "QueueAutoMergeDesc"),
			Leading:     renderSettingsRowIcon(c, icons.GitMerge()),
			Modified:    !q.AutoMergeCallbacks,
			OnReset:     func() { q.AutoMergeCallbacks = true },
		}, func() {
			c.Key("queue-auto-merge-switch")
			toggle.Switch(c, &q.AutoMergeCallbacks, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "QueueAutoMergeTitle"),
				Disabled: !q.QueueEnabled,
			})
		})

		s.Row(c.Key("queue-batch-cards"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueBatchCardsTitle"),
			Description: composerSettingsCopy(locale, "QueueBatchCardsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Boxes()),
			Modified:    !q.ShowBatchCards,
			OnReset:     func() { q.ShowBatchCards = true },
		}, func() {
			c.Key("queue-batch-cards-switch")
			toggle.Switch(c, &q.ShowBatchCards, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "QueueBatchCardsTitle"),
				Disabled: !q.QueueEnabled,
			})
		})
	})
}

// --- Composer-08: AI Composer Settings Overview ---

func (d *composerSettingsDemo) seedDemo(locale string) {
	if d.DemoSeeded {
		return
	}
	d.DemoSeeded = true
	d.DefaultShortcutKey = "enter"
	d.composerInputPreferences.seed()
	d.StageWidthKey = "regular"
	d.StreamingKey = "idle"
	d.UsageRemaining = 78
	if d.Files == nil {
		d.Files = dropzone.NewState()
	}
	d.tray.reset(locale)
	d.tray.WorkingExecKey = "idle"
}

func (d *composerSettingsDemo) close() {
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
		d.Files = nil
	}
	d.Viewer.Close()
	d.tray.close()
}

func renderComposerSettings(c *ui.Context, d *composerSettingsDemo, compactPreview bool) {
	locale := c.Locale()
	d.seedDemo(locale)
	if compactPreview {
		// Compact catalog card preview highlights the Input & submission settings card.
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(680).Gap(10).Children(func() {
			renderComposerInputSettingsSection(c, &d.composerInputPreferences, true)
		})
		return
	}

	t := c.Theme()
	d.Composer.SendMode = d.sendMode()
	status := composer.StatusIdle
	if d.StreamingKey == "streaming" {
		status = composer.StatusStreaming
		d.tray.WorkingExecKey = "working"
	} else {
		d.tray.WorkingExecKey = "idle"
	}

	if d.StageWidthKey == "" {
		d.StageWidthKey = "regular"
	}
	stageMaxWidth := composerStageMaxWidth(d.StageWidthKey)

	c.Key("composer-settings-page")
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(24).Children(func() {
		c.Key("settings-page-header-wrap")
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Children(func() {
			c.Key("settings-page-header")
			settings.PageHeader(c, settings.PageHeaderOptions{
				Title:       composerSettingsCopy(locale, "Title"),
				Context:     d.overviewSummaryLine(locale),
				Description: composerSettingsCopy(locale, "Description"),
				Divider:     true,
				Actions: func() {
					c.Key("reset-all-settings")
					button.Button(c, composerSettingsCopy(locale, "ResetAll"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: d.isDefault() && d.tray.isWorkingDefault() && d.UsageRemaining == 78 && !d.Composer.PlanMode},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						d.resetDefaults()
						d.UsageRemaining = 78
						d.Composer.PlanMode = false
						d.tray.resetWorkingDefaults()
						d.tray.reset(locale)
					})
				},
			})
		})

		// Live sandbox synced with all six settings cards below; stage width
		// switches between Regular (680 DIP) and Expanded (960 DIP).
		c.Key("live-composer-stage")
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(stageMaxWidth).Gap(10).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, composerSettingsCopy(locale, "LiveStageTitle")).
					FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.Text).SingleLine()
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
					c.Key("preview-width-seg")
					segmented.Segmented(c, &d.StageWidthKey, composerWidthOptions(locale), segmented.Options{
						Label: composerSettingsCopy(locale, "PreviewWidthLabel"),
						Size:  button.Small,
					})
					c.Key("preview-stream-seg")
					segmented.Segmented(c, &d.StreamingKey, []segmented.SegmentOption{
						{ID: "idle", Label: composerSettingsCopy(locale, "PreviewIdle")},
						{ID: "streaming", Label: composerSettingsCopy(locale, "PreviewStreaming")},
					}, segmented.Options{
						Label: composerSettingsCopy(locale, "LiveStageTitle"),
						Size:  button.Small,
						OnChange: func(string) {
							d.LastAction = ""
						},
					})
					c.Key("preview-insert-image")
					button.Button(c, composerAttachmentsCopy(locale, "InsertImage"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						d.CaptureCount++
						name := fmt.Sprintf("capture-%02d.png", d.CaptureCount)
						if item, ok := d.Files.AddPNGBytes(name, composerAttachmentsChartPNG()); ok && d.InlineAnchors {
							d.Composer.QueueAttachmentAnchor(item.ID, "image", item.Name)
						}
					})
					c.Key("preview-insert-log")
					button.Button(c, composerAttachmentsCopy(locale, "InsertLog"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						sn := d.Composer.AddPastedSnippet(composerAttachmentsExtraLog)
						if d.InlineAnchors {
							d.Composer.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
						}
					})
					c.Key("preview-plan-toggle")
					button.Button(c, composerSettingsCopy(locale, "PreviewPlan"), button.Options{
						Icon: icons.Compass(),
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							Selected: d.Composer.PlanMode,
						},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						d.Composer.PlanMode = !d.Composer.PlanMode
					})
				})
			})

			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, composerSettingsCopy(locale, "UsageSimLabel")).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine().Shrink(0)
				ui.Box(c).Grow(1).MinWidth(120).MaxWidth(240).Children(func() {
					c.Key("preview-usage-remaining-slider")
					slider.Slider(c, &d.UsageRemaining, 0, 100, slider.Options{
						Label:    composerSettingsCopy(locale, "UsageSimLabel"),
						Step:     1,
						Disabled: d.UsageBorderMode == "off",
					})
				})
				ui.Text(c, fmt.Sprintf("%.0f%%", d.UsageRemaining)).
					Width(36).TextAlign(ui.End).FontSize(theme.TokensOf(c).Typography.Caption).
					FontFeatures("tnum").TextColor(t.TextMuted).SingleLine().Shrink(0)
			})

			var topTray func(*ui.Context)
			if d.StreamingKey == "streaming" {
				topTray = func(c *ui.Context) {
					d.tray.renderTopTray(c, locale, "composer-08-settings", false)
				}
			}

			c.Key("composer-settings-live")
			composer.Composer(c, &d.Composer, composer.Options{
				MaxWidth:           stageMaxWidth,
				Placeholder:        composerSettingsCopy(locale, "Placeholder"),
				Status:             status,
				SendModeVisibility: composer.SendModeHidden,
				SubmitShortcut:     d.submitShortcut(),
				CollapseOnSubmit:   d.CollapseOnSubmit,
				EscapeStop:         d.escapeStop(),
				DraftBox:           d.draftBoxOptions(),
				MinLines:           2,
				MaxLines:           6,
				Completion:         d.completionOptions(locale, composerCompletionItems(locale)),
				Dock:               d.dockOptions(),
				TagTint:            d.tagTint(),
				UsageBorder:        d.usageBorderOptions(d.UsageRemaining, true),
				PlanTint:           d.planTintOption(),
				Attachments: composer.AttachmentOptions{
					Enabled:                  true,
					Files:                    d.Files,
					ImageViewer:              &d.Viewer,
					DisableLongPasteCollapse: d.disableLongPasteCollapse(),
					InlineAnchors:            d.InlineAnchors,
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled:        d.QueueEnabled,
					Placement:      composer.OrchestrationAboveTopTray,
					Paused:         d.QueuePaused,
					HideBatchCards: !d.ShowBatchCards,
					OnPausedChange: func(paused bool) {
						d.QueuePaused = paused
						if paused {
							d.LastAction = "paused"
						} else {
							d.LastAction = "resumed"
						}
					},
					OnChange: func() {
						d.LastAction = "queued"
					},
				},
				TopTray: topTray,
				OnEditor: func(ed ui.Element) {
					ed.Bind(&d.editorHandle)
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					d.LastEvent = ev
					if d.QueueEnabled && d.StreamingKey == "streaming" && ev.Mode != composer.SendModeSteer {
						d.Composer.EnqueueSubmission(ev)
						d.LastAction = "queued"
					} else {
						d.LastAction = "submitted"
					}
					d.Composer.ClearDraft()
					d.Files.Clear()
				},
				OnStop: func() {
					d.StreamingKey = "idle"
					d.QueuePaused = d.Composer.OrchestrationTurnCount() > 0 || d.Composer.OrchestrationBatchCount() > 0
					d.LastAction = "stopped"
				},
			})

			statusLine := composerSettingsCopy(locale, "StatusIdle")
			if d.StreamingKey == "streaming" {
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
			ui.Text(c, statusLine).Role(ui.RoleStatus).
				FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
		})

		c.Key("composer-settings-cards")
		settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
			// Card 1: Input & submission (Composer-01)
			renderComposerInputSettingsSection(c, &d.composerInputPreferences, true)

			// Card 2: Multi-slot draft box (Composer-01)
			renderComposerDraftBoxSettingsSection(c, &d.composerInputPreferences)

			// Card 3: Command palette & completion (Composer-02)
			renderComposerCompletionSettingsSection(c, &d.composerInputPreferences)

			// Card 4: Attachments & long paste (Composer-03)
			renderComposerAttachmentsSettingsSection(c, &d.composerInputPreferences)

			// Card 5: WorkingBar & top utility rail (Composer-05)
			renderComposerWorkingSettingsSection(c, &d.tray)

			// Card 6: Orchestration queue & work batch cards (Composer-06)
			renderComposerQueueSettingsSection(c, &d.composerQueuePreferences, d.submitShortcut())
		})
	})
}

func (d *composerSettingsDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer, ui/settings.
// Bind host settings state directly to composer.Options; Composer owns zero persistence.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Status:           m.status(),
    SubmitShortcut:   m.prefs.SubmitShortcut,
    CollapseOnSubmit: m.prefs.CollapseOnSubmit,
    EscapeStop:       m.prefs.EscapeStop,
    DraftBox: composer.DraftBoxOptions{
        Disabled:     !m.prefs.DraftBoxEnabled,
        Slots:        m.prefs.DraftSlots,
        PrevShortcut: m.prefs.DraftPrevChord,
        NextShortcut: m.prefs.DraftNextChord,
        HidePreview:  !m.prefs.DraftPreview,
    },
    Orchestration: composer.OrchestrationOptions{
        Enabled:        m.prefs.QueueEnabled,
        Paused:         m.queuePaused,
        HideBatchCards: !m.prefs.ShowBatchCards,
        OnPausedChange: m.setQueuePaused,
    },
    Attachments: composer.AttachmentOptions{
        Enabled:                  true,
        Files:                    m.Files,
        ImageViewer:              &m.Viewer,
        DisableLongPasteCollapse: m.prefs.DisableLongPasteCollapse,
        InlineAnchors:            m.prefs.InlineAnchors,
    },
    Dock: composer.DockOptions{
        ShowReferences:   m.prefs.ShowDockRefs,
        DefaultCollapsed: m.prefs.DockCollapsed,
    },
    TagTint:         m.prefs.TagTint, // zero value follows appearance DefaultTint (40%)
    UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: m.remainingQuota},
    PlanTint:    m.prefs.PlanTint, // zero value keeps the card neutral; theme.TintPercent(100) tints Plan mode
    Completion:      m.prefs.CompletionOptions(m.Candidates),
    OnSubmit:   m.sendMessage,
    OnStop:     m.stopTurn,
})`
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
			Preview: func(c *ui.Context, _ float32) {
				renderComposerSettings(c, d, false)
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
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.composerSettingsSections(), d.ContentWidth)
		},
	}
}
