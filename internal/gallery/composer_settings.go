package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerSettingsID = "composer-settings"

type composerSettingsDemo struct {
	Composer composer.State
	composerInputPreferences
	LastAction   string
	LastEvent    composer.SubmitEvent
	editorHandle ui.Handle
}

type composerInputPreferences struct {
	MentionOrder            string // "file" or "folder"
	EntityOrder             string // "model" or "session"
	PrioritizeRecent        bool
	FolderDrillDown         bool
	IncludeHidden           bool
	IncludeSiblingWorkspace bool
	DefaultShortcutKey      string
	ShortcutKey             string // "mod-enter" or "enter"
	RecentSeq               int
	RecentRanks             map[string]int
	LastPicked              string
	Seeded                  bool
}

func composerSettingsCopy(language, key string) string {
	return galleryText(language, "composerSettings"+key)
}

func (d *composerInputPreferences) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.resetDefaults()
}

func (d *composerInputPreferences) resetDefaults() {
	d.MentionOrder = "file"
	d.EntityOrder = "model"
	d.PrioritizeRecent = true
	d.FolderDrillDown = true
	d.IncludeHidden = false
	d.IncludeSiblingWorkspace = true
	d.ShortcutKey = d.defaultShortcutKey()
	d.RecentSeq = 0
	d.RecentRanks = nil
	d.LastPicked = ""
}

func (d *composerInputPreferences) isDefault() bool {
	return d.MentionOrder == "file" &&
		d.EntityOrder == "model" &&
		d.PrioritizeRecent &&
		d.FolderDrillDown &&
		!d.IncludeHidden &&
		d.IncludeSiblingWorkspace &&
		d.ShortcutKey == d.defaultShortcutKey() &&
		len(d.RecentRanks) == 0
}

func (d *composerInputPreferences) defaultShortcutKey() string {
	if d.DefaultShortcutKey != "" {
		return d.DefaultShortcutKey
	}
	return "mod-enter"
}

func (d *composerInputPreferences) submitShortcut() composer.SubmitShortcut {
	if d.ShortcutKey == "enter" {
		return composer.SubmitEnter
	}
	return composer.SubmitModEnter
}

func (d *composerInputPreferences) categories(locale string) []composer.CompletionCategory {
	mentionCats := []composer.CompletionCategory{
		{ID: "file", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFiles"), Icon: icons.File()},
		{ID: "folder", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFolders"), Icon: icons.FolderClosed()},
	}
	if d.MentionOrder == "folder" {
		mentionCats[0], mentionCats[1] = mentionCats[1], mentionCats[0]
	}

	entityCats := []composer.CompletionCategory{
		{ID: "model", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatModels"), Icon: icons.Sparkles()},
		{ID: "session", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatSessions"), Icon: icons.MessageSquare()},
	}
	if d.EntityOrder == "session" {
		entityCats[0], entityCats[1] = entityCats[1], entityCats[0]
	}

	out := make([]composer.CompletionCategory, 0, len(mentionCats)+len(entityCats))
	out = append(out, mentionCats...)
	out = append(out, entityCats...)
	return out
}

func (d *composerInputPreferences) items(locale string) []composer.CompletionItem {
	base := composerCompletionItems(locale)
	items := make([]composer.CompletionItem, 0, len(base)+4)
	for _, item := range base {
		if item.Trigger == composer.TriggerMention && !d.IncludeSiblingWorkspace && strings.HasPrefix(item.ShortToken, "../") {
			continue
		}
		if d.PrioritizeRecent && d.RecentRanks != nil {
			if boost, ok := d.RecentRanks[item.ID]; ok {
				item.RecentRank = 1000 + boost
			}
		}
		items = append(items, item)
	}
	if d.IncludeHidden {
		hidden := []composer.CompletionItem{
			composerCompletionFolder(locale, ".github/"),
			composerCompletionFolder(locale, ".github/workflows/"),
			composerCompletionFile(".github/workflows/ci.yml"),
			composerCompletionFile(".gitignore"),
			composerCompletionFile(".env.local"),
		}
		for _, item := range hidden {
			if d.PrioritizeRecent && d.RecentRanks != nil {
				if boost, ok := d.RecentRanks[item.ID]; ok {
					item.RecentRank = 1000 + boost
				}
			}
			items = append(items, item)
		}
	}
	return items
}

func (d *composerInputPreferences) completionOptions(locale string) composer.CompletionOptions {
	return composer.CompletionOptions{
		Items:                  d.items(locale),
		Categories:             d.categories(locale),
		DisableFolderDrillDown: !d.FolderDrillDown,
		OnSelect: func(ref composer.Reference) {
			if ref.ID != "" {
				if d.RecentRanks == nil {
					d.RecentRanks = make(map[string]int)
				}
				d.RecentSeq++
				d.RecentRanks[ref.ID] = d.RecentSeq
				d.LastPicked = ref.Token
			}
		},
	}
}

func (d *composerSettingsDemo) insertTrigger(c *ui.Context, sym string) {
	d.Composer.ReplaceDraft(sym)
	d.editorHandle.Focus(c)
}

func (d *composerInputPreferences) summaryLine(locale string) string {
	mention := composerSettingsCopy(locale, "SummaryMentionFile")
	if d.MentionOrder == "folder" {
		mention = composerSettingsCopy(locale, "SummaryMentionFolder")
	}
	entity := composerSettingsCopy(locale, "SummaryEntityModel")
	if d.EntityOrder == "session" {
		entity = composerSettingsCopy(locale, "SummaryEntitySession")
	}
	drill := composerSettingsCopy(locale, "SummaryDrillOff")
	if d.FolderDrillDown {
		drill = composerSettingsCopy(locale, "SummaryDrillOn")
	}
	return mention + " · " + entity + " · " + drill
}

func renderSettingsSegmentedRow(
	c *ui.Context,
	key string,
	icon *ui.SVG,
	title, description string,
	value *string,
	options []segmented.SegmentOption,
) {
	t := c.Theme()
	c.Key(key)
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(36).Wrap().AlignItems(ui.Start).Gap(12).Children(func() {
		ui.Row(c).MinWidth(200).Grow(1).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
			if icon != nil {
				ui.Box(c).Height(36).Center().Shrink(0).Children(func() {
					ui.Icon(c, icon).Size(theme.IconLarge, theme.IconLarge).TextColor(t.TextMuted).AccessHidden(true)
				})
			}
			ui.Column(c).MinWidth(0).Grow(1).Padding(7, 0).Gap(theme.SpaceMicro).Children(func() {
				ui.Text(c, title).FontSize(theme.FontBody).FontWeight(500).LineHeight(1.5).TextColor(t.Text)
				if description != "" {
					ui.Text(c, description).FontSize(theme.FontCaption).LineHeight(1.6).TextColor(t.TextMuted)
				}
			})
		})
		ui.Box(c).MinHeight(36).Width(244).MaxWidthPercent(100).Center().Shrink(0).Children(func() {
			c.Key(key + "-seg")
			segmented.Segmented(c, value, options, segmented.SegmentedOptions{
				Label: title,
				Size:  button.Small,
				Block: true,
			})
		})
	})
}

func renderSettingsDivider(c *ui.Context) {
	ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.45)).AccessHidden(true)
}

func renderSettingsSectionLabel(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted).Padding(0, 0, 2, 0)
}

func renderComposerPreferenceSheet(c *ui.Context, d *composerInputPreferences, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()

	sheetBg := theme.OverlaySurfaceColor(t).Mix(t.Surface, .14)
	sheetBorder := t.Border.Alpha(.72)
	if t.Dark {
		sheetBg = t.Surface.Mix(t.SurfaceHover, .22)
		sheetBorder = t.Border.Mix(t.Text, .07)
	}

	c.Key("preferences-sheet")
	sheet := ui.Column(c).FillWidth().MinWidth(0).
		Padding(18, 20).Gap(14).Radius(12).
		Background(sheetBg).Border(1, sheetBorder)
	if !t.Dark {
		sheet.Shadow(0, 2, 10, 0, ui.RGBA(0, 0, 0, .04))
	}
	sheet.Children(func() {
		// Header row
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(12).Children(func() {
			ui.Box(c).Size(30, 30).Radius(8).Center().Shrink(0).
				Background(t.SurfaceHover).Border(1, t.Border.Alpha(.55)).AccessHidden(true).Children(func() {
				ui.Icon(c, icons.Sliders()).Size(15, 15).TextColor(t.TextMuted).AccessHidden(true)
			})
			ui.Column(c).MinWidth(0).Grow(1).Gap(2).Children(func() {
				ui.Text(c, composerSettingsCopy(locale, "SheetTitle")).
					FontSize(theme.FontBody).FontWeight(600).LineHeight(1.4).TextColor(t.Text)
				ui.Text(c, composerSettingsCopy(locale, "SheetSubtitle")).
					FontSize(theme.FontCaption).LineHeight(1.45).TextColor(t.TextMuted)
			})
			ui.Box(c).Height(30).Center().Shrink(0).Children(func() {
				c.Key("reset-defaults")
				button.Button(c, composerSettingsCopy(locale, "Reset"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.isDefault()},
				}).FontSize(theme.FontCaption).OnClick(func() {
					d.resetDefaults()
				})
			})
		})

		renderSettingsDivider(c)

		// Group 1: Triggers & group order
		ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
			renderSettingsSectionLabel(c, composerSettingsCopy(locale, "SectionTriggers"))
			renderSettingsSegmentedRow(
				c, "mention-order", icons.FolderClosed(),
				composerSettingsCopy(locale, "MentionOrderTitle"),
				composerSettingsCopy(locale, "MentionOrderDesc"),
				&d.MentionOrder,
				[]segmented.SegmentOption{
					{ID: "file", Label: composerSettingsCopy(locale, "OrderFilesFirst")},
					{ID: "folder", Label: composerSettingsCopy(locale, "OrderFoldersFirst")},
				},
			)
			renderSettingsSegmentedRow(
				c, "entity-order", icons.Sparkles(),
				composerSettingsCopy(locale, "EntityOrderTitle"),
				composerSettingsCopy(locale, "EntityOrderDesc"),
				&d.EntityOrder,
				[]segmented.SegmentOption{
					{ID: "model", Label: composerSettingsCopy(locale, "OrderModelsFirst")},
					{ID: "session", Label: composerSettingsCopy(locale, "OrderSessionsFirst")},
				},
			)
			c.Key("mru-toggle")
			toggle.SwitchRow(c, &d.PrioritizeRecent, toggle.SwitchRowOptions{
				Icon:        icons.History(),
				Title:       composerSettingsCopy(locale, "MRUTitle"),
				Description: composerSettingsCopy(locale, "MRUDesc"),
			})
		})

		renderSettingsDivider(c)

		// Group 2: Directory navigation & scope
		ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
			renderSettingsSectionLabel(c, composerSettingsCopy(locale, "SectionNavigation"))
			c.Key("drill-down-toggle")
			toggle.SwitchRow(c, &d.FolderDrillDown, toggle.SwitchRowOptions{
				Icon:        icons.FolderOpen(),
				Title:       composerSettingsCopy(locale, "DrillDownTitle"),
				Description: composerSettingsCopy(locale, "DrillDownDesc"),
			})
			c.Key("hidden-files-toggle")
			toggle.SwitchRow(c, &d.IncludeHidden, toggle.SwitchRowOptions{
				Icon:        icons.Eye(),
				Title:       composerSettingsCopy(locale, "HiddenFilesTitle"),
				Description: composerSettingsCopy(locale, "HiddenFilesDesc"),
			})
			c.Key("sibling-workspace-toggle")
			toggle.SwitchRow(c, &d.IncludeSiblingWorkspace, toggle.SwitchRowOptions{
				Icon:        icons.GitBranch(),
				Title:       composerSettingsCopy(locale, "SiblingTitle"),
				Description: composerSettingsCopy(locale, "SiblingDesc"),
			})
		})

		if !compactPreview {
			renderSettingsDivider(c)

			// Group 3: Sending & editing
			ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
				renderSettingsSectionLabel(c, composerSettingsCopy(locale, "SectionSending"))
				renderSettingsSegmentedRow(
					c, "submit-shortcut", icons.CornerDownLeft(),
					composerSettingsCopy(locale, "SubmitTitle"),
					composerSettingsCopy(locale, "SubmitDesc"),
					&d.ShortcutKey,
					[]segmented.SegmentOption{
						{ID: "mod-enter", Label: "Ctrl+Enter"},
						{ID: "enter", Label: "Enter"},
					},
				)
			})
		}
	})
}

func renderComposerSettings(c *ui.Context, d *composerSettingsDemo, compactPreview bool) {
	d.seed()
	locale := c.Locale()
	t := c.Theme()
	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(680).Gap(18)
	stage.Children(func() {
		renderComposerPreferenceSheet(c, &d.composerInputPreferences, compactPreview)

		// 2. Live linked Composer preview
		c.Key("live-composer-stage")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, composerSettingsCopy(locale, "LiveStageTitle")).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).SingleLine().Shrink(0)
					ui.Text(c, "·").FontSize(theme.FontCaption).TextColor(t.TextMuted.Alpha(.6)).SingleLine().Shrink(0).AccessHidden(true)
					ui.Text(c, d.summaryLine(locale)).
						FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
				})
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					for _, tr := range []struct {
						key, label, sym string
					}{
						{"try-at", "@", "@"},
						{"try-docs", "@docs/", "@docs/"},
						{"try-hash", "#", "#"},
					} {
						sym := tr.sym
						c.Key(tr.key)
						button.Button(c, tr.label, button.ButtonOptions{
							Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
						}).FontSize(theme.FontCaption).OnClick(func() {
							d.insertTrigger(c, sym)
						})
					}
				})
			})

			minLines, maxLines := 2, 6
			if compactPreview {
				minLines, maxLines = 2, 4
			}
			c.Key("composer-settings-live")
			composer.Composer(c, &d.Composer, composer.Options{
				Placeholder:    composerSettingsCopy(locale, "Placeholder"),
				MinLines:       minLines,
				MaxLines:       maxLines,
				DisableExpand:  compactPreview,
				SubmitShortcut: d.submitShortcut(),
				Completion:     d.completionOptions(locale),
				OnEditor: func(ed ui.Element) {
					ed.Bind(&d.editorHandle)
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					d.LastAction = "submitted"
					d.LastEvent = ev
					d.Composer.PushHistory(ev.Text)
					d.Composer.ClearDraft()
				},
			})

			if !compactPreview {
				status := composerSettingsCopy(locale, "StatusIdle")
				switch {
				case d.LastAction == "submitted":
					status = galleryText(locale, "composerCompletionFeedbackSubmitted", map[string]any{
						"count": fmt.Sprint(len(d.LastEvent.References)),
						"text":  d.LastEvent.Text,
					})
				case d.LastPicked != "":
					status = galleryText(locale, "composerSettingsStatusPicked", map[string]any{
						"token": d.LastPicked,
					})
				}
				ui.Text(c, status).Role(ui.RoleStatus).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			}
		})
	})
}

func (d *composerSettingsDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer.
// Feed user preference state into composer.Options without storing persistence in Composer.
categories := []composer.CompletionCategory{
    {ID: "file", Trigger: composer.TriggerMention, Label: "Files"},
    {ID: "folder", Trigger: composer.TriggerMention, Label: "Folders"},
    {ID: "model", Trigger: composer.TriggerEntity, Label: "Models"},
    {ID: "session", Trigger: composer.TriggerEntity, Label: "Sessions"},
}
if prefs.FoldersFirst {
    categories[0], categories[1] = categories[1], categories[0]
}
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    SubmitShortcut: prefs.SubmitShortcut,
    Completion: composer.CompletionOptions{
        Items:                  m.indexedCandidates(prefs.IncludeHidden, prefs.IncludeSibling, prefs.MRU),
        Categories:             categories,
        DisableFolderDrillDown: !prefs.FolderDrillDown,
        OnSelect:               m.recordMRU,
    },
    OnSubmit: m.sendMessage,
})`
}

func (s *State) composerSettingsSections() []documentSection {
	d := &s.Composers.SettingsForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.SettingsModule
	}
	d.seed()
	return []documentSection{
		{ID: "usage", Title: composerSettingsCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerSettingsCopy(c.Locale(), "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerSettingsID,
				Label: composerSettingsCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposerSettings(c, d, false)
				},
			})
		}},
		{ID: "contract", Title: composerSettingsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerSettingsCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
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
		Doc:              "docs/components/composer.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerSettingsSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerSettingsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
