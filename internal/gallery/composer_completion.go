package gallery

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerCompletionID = "composer-completion"

type composerCompletionDemo struct {
	Composer composer.State
	composerInputPreferences
	LoadingKey    *ui.Signal[string]
	receipt       *ui.Signal[int]
	submittedRows *ui.Signal[[]string]
	LastAction    string
	LastCommand   string
	LastEvent     composer.SubmitEvent
	editorHandle  ui.Element
	DemoSeeded    bool
}

func composerCompletionCopy(language, key string) string {
	return galleryText(language, "composerCompletion"+key)
}

func (d *composerCompletionDemo) seed() {
	if d.DemoSeeded {
		return
	}
	d.DemoSeeded = true
	d.LoadingKey = ui.NewSignal("ready")
	d.receipt = ui.NewSignal(0)
	d.submittedRows = ui.NewSignalFunc([]string(nil), stringsEqual)
	d.composerInputPreferences.seed()
}

func composerCompletionCategories(locale string) []composer.CompletionCategory {
	return []composer.CompletionCategory{
		{ID: "model", Label: composerCompletionCopy(locale, "CatModels"), Icon: icons.Sparkles()},
		{ID: "session", Label: composerCompletionCopy(locale, "CatSessions"), Icon: icons.MessageSquare()},
	}
}

var (
	composerCompletionItemsMu    sync.RWMutex
	composerCompletionItemsCache = map[string][]composer.CompletionItem{}
)

// composerCompletionItems returns the cached read-only base completion items
// for locale. Callers must not mutate the returned slice in place.
func composerCompletionItems(locale string) []composer.CompletionItem {
	composerCompletionItemsMu.RLock()
	if cached, ok := composerCompletionItemsCache[locale]; ok {
		composerCompletionItemsMu.RUnlock()
		return cached
	}
	composerCompletionItemsMu.RUnlock()

	built := buildComposerCompletionItems(locale)
	composerCompletionItemsMu.Lock()
	if cached, ok := composerCompletionItemsCache[locale]; ok {
		composerCompletionItemsMu.Unlock()
		return cached
	}
	if len(composerCompletionItemsCache) >= 64 {
		clear(composerCompletionItemsCache)
	}
	composerCompletionItemsCache[locale] = built
	composerCompletionItemsMu.Unlock()
	return built
}

func buildComposerCompletionItems(locale string) []composer.CompletionItem {
	return []composer.CompletionItem{
		{
			ID:             "model-gpt-54",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gpt-5.4",
			ShortToken:     "gpt-5.4",
			Subtitle:       "codex-pro",
			Badge:          "84%",
			Keywords:       []string{"codex", "openai", "gpt"},
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "high",
			RecentRank:     40,
			Meta: map[string]string{
				"provider": "codex",
				"account":  "codex-pro",
				"model":    "gpt-5.4",
				"quota":    "84%",
			},
		},
		{
			ID:             "model-gpt-54-mini",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gpt-5.4-mini",
			ShortToken:     "gpt-5.4-mini",
			Subtitle:       "codex-pro",
			Badge:          "84%",
			Keywords:       []string{"codex", "openai", "mini"},
			Variants:       []string{"low", "medium", "high"},
			DefaultVariant: "medium",
			RecentRank:     30,
			Meta: map[string]string{
				"provider": "codex",
				"account":  "codex-pro",
				"model":    "gpt-5.4-mini",
				"quota":    "84%",
			},
		},
		{
			ID:             "model-claude-opus",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "claude-opus-4.6",
			ShortToken:     "claude-opus-4.6",
			Subtitle:       "claude-max",
			Badge:          "62%",
			Keywords:       []string{"anthropic", "claude", "opus"},
			Variants:       []string{"medium", "high"},
			DefaultVariant: "high",
			Pinned:         true,
			RecentRank:     35,
			Meta: map[string]string{
				"provider": "anthropic",
				"account":  "claude-max",
				"model":    "claude-opus-4.6",
				"quota":    "62%",
			},
		},
		{
			ID:             "model-gemini-pro",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gemini-3.5-pro",
			ShortToken:     "gemini-3.5-pro",
			Subtitle:       "vertex-prod",
			Badge:          "91%",
			Keywords:       []string{"google", "vertex", "gemini"},
			Variants:       []string{"low", "high"},
			DefaultVariant: "high",
			RecentRank:     25,
			Meta: map[string]string{
				"provider": "google",
				"account":  "vertex-prod",
				"model":    "gemini-3.5-pro",
				"quota":    "91%",
			},
		},
		{
			ID:         "sess-composer-queue",
			Trigger:    composer.TriggerEntity,
			Category:   "session",
			Label:      composerCompletionCopy(locale, "SessionQueue"),
			ShortToken: composerCompletionCopy(locale, "SessionQueue"),
			Subtitle:   "mila-ui · 3m",
			Keywords:   []string{"composer", "queue", "mila-ui"},
			RecentRank: 30,
			Meta: map[string]string{
				"session_id": "sess-composer-queue",
				"project":    "mila-ui",
			},
		},
		{
			ID:         "sess-router-retry",
			Trigger:    composer.TriggerEntity,
			Category:   "session",
			Label:      composerCompletionCopy(locale, "SessionRouter"),
			ShortToken: composerCompletionCopy(locale, "SessionRouter"),
			Subtitle:   "router · 2h",
			Keywords:   []string{"router", "retry"},
			RecentRank: 20,
			Meta: map[string]string{
				"session_id": "sess-router-retry",
				"project":    "router",
			},
		},
		{
			ID:         "sess-pool-leak",
			Trigger:    composer.TriggerEntity,
			Category:   "session",
			Label:      composerCompletionCopy(locale, "SessionPool"),
			ShortToken: composerCompletionCopy(locale, "SessionPool"),
			Subtitle:   "runtime · 1d",
			Keywords:   []string{"pool", "leak", "runtime"},
			RecentRank: 10,
			Meta: map[string]string{
				"session_id": "sess-pool-leak",
				"project":    "runtime",
			},
		},
		composerCompletionFolder(locale, "tests/"),
		composerCompletionFolder(locale, "ui/"),
		composerCompletionFolder(locale, "scripts/"),
		composerCompletionFolder(locale, "web/"),
		composerCompletionFolder(locale, "crates/"),
		composerCompletionFolder(locale, "config/"),
		composerCompletionFolder(locale, "internal/"),
		composerCompletionFolder(locale, "tests/composer/"),
		composerCompletionFolder(locale, "tests/breadcrumb/"),
		composerCompletionFolder(locale, "tests/searchresults/"),
		composerCompletionFolder(locale, "tests/toolbar/"),
		composerCompletionFile("tests/toolbar/toolbar_test.go"),
		composerCompletionFile("tests/composer/attachments_test.go"),
		composerCompletionFile("tests/composer/completion_test.go"),
		composerCompletionFile("tests/breadcrumb/breadcrumb_test.go"),
		composerCompletionFile("tests/searchresults/searchresults_test.go"),
		composerCompletionFolder(locale, "ui/composer/"),
		composerCompletionFile("ui/composer/composer.go"),
		composerCompletionFile("ui/composer/completion.go"),
		composerCompletionFile("scripts/publish-web.py"),
		composerCompletionFolder(locale, "web/src/"),
		composerCompletionFile("web/src/App.tsx"),
		composerCompletionFolder(locale, "crates/core/"),
		composerCompletionFolder(locale, "crates/core/src/"),
		composerCompletionFile("crates/core/src/lib.rs"),
		composerCompletionFile("config/models.yaml"),
		composerCompletionFolder(locale, "internal/gallery/"),
		composerCompletionFile("internal/gallery/composer_completion.go"),
		composerCompletionFile("README.md"),
		composerCompletionFile("package.json"),
		composerCompletionFile("Dockerfile"),
		composerCompletionFolder(locale, "../mila-ui/"),
		composerCompletionFolder(locale, "../mila-ui/tests/"),
		composerCompletionFolder(locale, "../mila-ui/tests/composer/"),
		composerCompletionFile("../mila-ui/tests/composer/completion_test.go"),
		{
			ID:          "skill-go-engineering",
			Trigger:     composer.TriggerSkill,
			Category:    "skill",
			Label:       "go-engineering",
			ShortToken:  "go-engineering",
			Badge:       "Skill",
			Description: composerCompletionCopy(locale, "SkillGoDesc"),
			RecentRank:  30,
		},
		{
			ID:          "skill-interface-design",
			Trigger:     composer.TriggerSkill,
			Category:    "skill",
			Label:       "interface-design",
			ShortToken:  "interface-design",
			Badge:       "Skill",
			Description: composerCompletionCopy(locale, "SkillDesignDesc"),
			RecentRank:  25,
		},
		{
			ID:          "skill-visual-review",
			Trigger:     composer.TriggerSkill,
			Category:    "skill",
			Label:       "visual-review",
			ShortToken:  "visual-review",
			Badge:       "Skill",
			Description: composerCompletionCopy(locale, "SkillVisualDesc"),
			RecentRank:  20,
		},
		{
			ID:          "skill-simplify",
			Trigger:     composer.TriggerSkill,
			Category:    "skill",
			Label:       "simplify",
			ShortToken:  "simplify",
			Badge:       "Skill",
			Description: composerCompletionCopy(locale, "SkillSimplifyDesc"),
			RecentRank:  15,
		},
		{
			ID:          "cmd-compact",
			Trigger:     composer.TriggerCommand,
			Category:    "command",
			Label:       "/compact",
			ShortToken:  "compact",
			ArgHint:     composerCompletionCopy(locale, "CmdCompactHint"),
			Description: composerCompletionCopy(locale, "CmdCompactDesc"),
			RecentRank:  40,
		},
		{
			ID:              "cmd-plan",
			Trigger:         composer.TriggerCommand,
			Category:        "command",
			Label:           "/plan",
			ShortToken:      "plan",
			Description:     composerCompletionCopy(locale, "CmdPlanDesc"),
			ExecuteOnSelect: true,
			RecentRank:      30,
		},
		{
			ID:             "cmd-mention",
			Trigger:        composer.TriggerCommand,
			Category:       "command",
			Label:          "/mention",
			ShortToken:     "mention",
			Description:    composerCompletionCopy(locale, "CmdMentionDesc"),
			ReplaceTrigger: '@',
			RecentRank:     20,
		},
		{
			ID:              "cmd-clear",
			Trigger:         composer.TriggerCommand,
			Category:        "command",
			Label:           "/clear",
			ShortToken:      "clear",
			Description:     composerCompletionCopy(locale, "CmdClearDesc"),
			ExecuteOnSelect: true,
			RecentRank:      10,
		},
	}
}

func composerCompletionFile(name string) composer.CompletionItem {
	dir, base := path.Split(name)
	return composer.CompletionItem{
		ID: "file:" + name, Trigger: composer.TriggerMention, Category: "file",
		Label: base, ShortToken: name, Subtitle: dir,
	}
}

func composerCompletionFolder(locale, name string) composer.CompletionItem {
	return composer.CompletionItem{
		ID: "folder:" + name, Trigger: composer.TriggerMention, Category: "folder",
		Label: name, ShortToken: name, Subtitle: composerCompletionCopy(locale, "Folder"),
	}
}

func renderComposerCompletion(d *composerCompletionDemo, compactPreview bool) {
	c := ui.Current()
	d.seed()
	locale := c.Locale()

	minLines, maxLines := 2, 7
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	loading := func() bool {
		return !compactPreview && d.LoadingKey.Get() == "loading"
	}
	baseItems := composerCompletionItems(locale)

	type compCfg struct {
		disableFolderDrillDown bool
		tagTint                theme.Tint
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(680)).Children(func() {
		ui.Watch(d.DockCollapsed.Get, func(collapsed, _ bool) {
			d.Composer.SetDockCollapsed(collapsed)
		})
		ui.DynamicOn(func() compCfg {
			return compCfg{
				disableFolderDrillDown: !d.FolderDrillDown.Get(),
				tagTint:                d.tagTint(),
			}
		}, func(cfg compCfg) {
			completionOpts := d.completionOptions(locale, baseItems, cfg.disableFolderDrillDown)
			completionOpts.Loading = loading
			completionOpts.Items = func() []composer.CompletionItem {
				if loading() {
					return nil
				}
				return d.items(locale, baseItems)
			}
			completionOpts.OnCommand = func(item composer.CompletionItem, args string) {
				defer d.receipt.Notify()
				d.LastAction = "command"
				d.submittedRows.Set(nil)
				d.LastCommand = item.Label
				switch item.ID {
				case "cmd-plan":
					d.Composer.PlanMode = !d.Composer.PlanMode
					d.Composer.Refresh()
				case "cmd-clear":
					d.Composer.ClearDraft()
				}
				_ = args
			}
			composer.Composer(&d.Composer, composer.Options{
				Placeholder:   prop.Str(composerCompletionCopy(locale, "Placeholder")),
				MinLines:      minLines,
				MaxLines:      maxLines,
				DisableExpand: compactPreview,
				Completion:    completionOpts,
				Dock: composer.DockOptions{
					ShowReferences:   d.ShowDockRefs.Get,
					DefaultCollapsed: d.DockCollapsed.Peek(),
				},
				TagTint:  cfg.tagTint,
				DraftBox: composer.DraftBoxOptions{OnSlotChange: func(int) { d.receipt.Notify() }},
				OnEditor: func(ed *ui.TextAreaElement) {
					ed.Element.Ref(&d.editorHandle)
					// Dock removal, undo and token rewrites update the native buffer
					// without a typing callback. Read the reconciled draft after that change.
					text := d.Composer.Text
					lines := ed.TrackLines()
					readers.WatchChange(func() any { return lines.Get() }, func() {
						if ed.Valid() && text != d.Composer.Text {
							text = d.Composer.Text
							d.receipt.Notify()
						}
					})
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.receipt.Notify()
					d.LastAction = "submitted"
					d.LastEvent = ev
					d.submittedRows.Set(formatStructuredRefLines(ev.References))
					d.Composer.ClearDraft()
				},
			}).Key("composer-completion")
		})
	})
}

func formatStructuredRefLines(refs []composer.Reference) []string {
	lines := make([]string, len(refs))
	for i, ref := range refs {
		lines[i] = formatStructuredRefLine(ref)
	}
	return lines
}

func formatStructuredRefLine(ref composer.Reference) string {
	fields := make([]string, 0, 3+len(ref.Meta))
	if len(ref.Meta) > 0 {
		keys := make([]string, 0, len(ref.Meta))
		for k := range ref.Meta {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fields = append(fields, fmt.Sprintf("%s: %s", k, ref.Meta[k]))
		}
	} else {
		fields = append(fields, "id: "+ref.ID)
	}
	if ref.Variant != "" {
		fields = append(fields, "variant: "+ref.Variant)
	}
	if ref.FullToken != "" && ref.FullToken != ref.Token {
		return fmt.Sprintf("%s (%s) -> {%s}", ref.Token, ref.FullToken, strings.Join(fields, ", "))
	}
	return fmt.Sprintf("%s -> {%s}", ref.Token, strings.Join(fields, ", "))
}

func (d *composerCompletionDemo) insertTrigger(sym string) {
	d.Composer.ReplaceDraft(sym)
	d.editorHandle.Focus()
	d.receipt.Notify()
}

func (d *composerCompletionDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer.
// Retain composer.State on the host window model per conversation.
// Feed command-palette rules (category order, MRU, drill-down, scope) into CompletionOptions.
composer.Composer(&m.Composer, composer.Options{
    Completion: composer.CompletionOptions{
        Items:                  m.indexedCandidates,
        Categories:             m.orderedCategories,
        DisableFolderDrillDown: !prefs.FolderDrillDown,
        DisableShortRefs:       func() bool { return !m.shortRefs.Get() },
        OnSelect:               m.recordMRU,
        OnCommand: func(item composer.CompletionItem, args string) {
            m.runSlashCommand(item.ID, args)
        },
    },
    Dock: composer.DockOptions{
        ShowReferences:   prop.Flag(prefs.ShowDockRefs),
        DefaultCollapsed: prefs.DockCollapsed,
    },
    TagTint: theme.TintPercent(prefs.TagTintPct),
    OnSubmit: func(ev composer.SubmitEvent) {
        m.sendWithRefs(ev.Text, ev.References)
        m.Composer.ClearDraft()
    },
}).Key("chat-composer")`
}

func (s *State) composerCompletionSections() documentDetail {
	d := &s.Composers.CompletionForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.CompletionModule
	}
	d.seed()
	stages := []documentStage{{
		ID:    "usage",
		Title: composerCompletionCopy(s.locale, "Title"),
		Preview: func(_ float32) {
			renderComposerCompletion(d, false)
		},
		Settings: func() {
			c := ui.Current()
			locale := c.Locale()

			ui.Column().Key("quick-triggers").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(composerCompletionCopy(locale, "QuickLabel")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
					triggers := []struct {
						key, labelKey, sym string
					}{
						{"entity", "QuickEntity", "#"},
						{"mention", "QuickMention", "@"},
						{"browse-tests", "QuickBrowseTests", "@tests/"},
						{"skill", "QuickSkill", "$"},
						{"command", "QuickCommand", "/"},
					}
					for _, tr := range triggers {
						sym := tr.sym

						composerAction(button.Button(composerCompletionCopy(locale, tr.labelKey), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key(tr.key), func() {
							d.insertTrigger(sym)
						})
					}
				})
			})

			ui.Column().Key("loading-mode").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(composerCompletionCopy(locale, "LoadingLabel")).
					Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				segmented.Segmented(d.LoadingKey, []segmented.SegmentOption{
					{ID: "ready", Label: composerCompletionCopy(locale, "LoadingReady")},
					{ID: "loading", Label: composerCompletionCopy(locale, "LoadingActive")},
				}, segmented.Options{
					Label: prop.Str(composerCompletionCopy(locale, "LoadingLabel")),
					Size:  button.Small,
				})
			})
		},
		Feedback: func() {
			c := ui.Current()
			locale := c.Locale()

			status := func() string {
				d.receipt.Get()
				d.recent.Get()
				statusText := composerCompletionCopy(locale, "FeedbackIdle")
				switch {
				case d.LastAction == "submitted":
					statusText = galleryText(locale, "composerCompletionFeedbackSubmitted", map[string]any{
						"count": fmt.Sprint(len(d.LastEvent.References)),
						"text":  d.LastEvent.Text,
					})
				case d.LastAction == "command":
					statusText = galleryText(locale, "composerCompletionFeedbackCommand", map[string]any{
						"command": d.LastCommand,
					})
				case d.LastPicked != "":
					statusText = galleryText(locale, "composerSettingsStatusPicked", map[string]any{
						"token": d.LastPicked,
					})
				}

				return statusText
			}
			ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text(status).Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				// Text edits may leave the references unchanged. Keep their selectable rows mounted.
				renderRefs := func(label string, color style.Color, lines func() []string) {
					ui.Show(func() bool { return len(lines()) > 0 }, func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
							ui.Text(composerCompletionCopy(locale, label)).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							ui.Dynamic(func() {
								for _, line := range lines() {
									ui.Text(line).Style(style.FontSize(11), style.TextColor(color)).Selectable()
								}
							})
						})
					})
				}
				var curActive []string
				var hasActive bool
				activeVer := memoVersion(func() bool {
					d.receipt.Get()
					d.recent.Get()
					next := formatStructuredRefLines(d.Composer.References())
					if !hasActive || !stringsEqual(curActive, next) {
						curActive, hasActive = next, true
						return true
					}
					return false
				})
				renderRefs("ActiveRefsLabel", style.Palette.Text, func() []string { activeVer.Get(); return curActive })
				renderRefs("LastPayloadLabel", style.Palette.TextMuted, d.submittedRows.Get)
			})
		},
	}}
	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "completion-settings",
			Title:       composerSettingsCopy(s.locale, "SectionCompletionTitle"),
			DirectStage: true,
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(680)).Children(func() {
					renderComposerCompletionSettingsSection(&d.composerInputPreferences)
				})
			},
		})
	}
	return documentDetail{
		Stages: stages,
		Code:   d.source(),
	}
}

func composerCompletionCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            744,
		ID:               composerCompletionID,
		Name:             composerCompletionCopy("zh-Hans", "Title"),
		ShortName:        composerCompletionCopy("zh-Hans", "Title"),
		Purpose:          composerCompletionCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_completion.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerCompletionSections() },
	}
}
