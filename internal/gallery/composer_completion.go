package gallery

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerCompletionID = "composer-completion"

type composerCompletionDemo struct {
	Composer composer.State
	composerInputPreferences
	LoadingKey   string
	LastAction   string
	LastCommand  string
	LastEvent    composer.SubmitEvent
	editorHandle ui.Handle
	DemoSeeded   bool
}

func composerCompletionCopy(language, key string) string {
	return galleryText(language, "composerCompletion"+key)
}

func (d *composerCompletionDemo) seed() {
	if d.DemoSeeded {
		return
	}
	d.DemoSeeded = true
	d.LoadingKey = "ready"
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
			Label:      "AI 输入框与队列设计",
			ShortToken: "AI 输入框与队列设计",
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
			Label:      "修复路由器重试逻辑",
			ShortToken: "修复路由器重试逻辑",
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
			Label:      "排查连接池泄漏",
			ShortToken: "排查连接池泄漏",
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

func renderComposerCompletion(c *ui.Context, d *composerCompletionDemo, compactPreview bool) {
	d.seed()
	locale := c.Locale()

	minLines, maxLines := 2, 7
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	loading := !compactPreview && d.LoadingKey == "loading"
	var items []composer.CompletionItem
	if !loading {
		items = composerCompletionItems(locale)
	}

	completionOpts := d.completionOptions(locale, items)
	completionOpts.Loading = loading
	completionOpts.OnCommand = func(item composer.CompletionItem, args string) {
		d.LastAction = "command"
		d.LastCommand = item.Label
		switch item.ID {
		case "cmd-plan":
			d.Composer.PlanMode = !d.Composer.PlanMode
		case "cmd-clear":
			d.Composer.ClearDraft()
		}
		_ = args
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(680)
	stage.Children(func() {
		c.Key("composer-completion")
		composer.Composer(c, &d.Composer, composer.Options{
			Placeholder:   composerCompletionCopy(locale, "Placeholder"),
			MinLines:      minLines,
			MaxLines:      maxLines,
			DisableExpand: compactPreview,
			Completion:    completionOpts,
			Dock:          d.dockOptions(),
			TagTint:       d.tagTint(),
			OnEditor: func(ed ui.Element) {
				ed.Bind(&d.editorHandle)
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				d.LastAction = "submitted"
				d.LastEvent = ev
				d.Composer.ClearDraft()
			},
		})
	})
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

func (d *composerCompletionDemo) insertTrigger(c *ui.Context, sym string) {
	d.Composer.ReplaceDraft(sym)
	d.editorHandle.Focus(c)
}

func (d *composerCompletionDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer.
// Retain composer.State on the host window model per conversation.
// Feed command-palette rules (category order, MRU, drill-down, scope) into CompletionOptions.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Completion: composer.CompletionOptions{
        Items:                  m.indexedCandidates(prefs),
        Categories:             m.orderedCategories(prefs),
        DisableFolderDrillDown: !prefs.FolderDrillDown,
        DisableShortRefs:       !prefs.ShortRefs,
        OnSelect:               m.recordMRU,
        OnCommand: func(item composer.CompletionItem, args string) {
            m.runSlashCommand(item.ID, args)
        },
    },
    Dock: composer.DockOptions{
        ShowReferences:   prefs.ShowDockRefs,
        DefaultCollapsed: prefs.DockCollapsed,
    },
    TagTint: theme.TintPercent(prefs.TagTintPct),
    OnSubmit: func(ev composer.SubmitEvent) {
        m.sendWithRefs(ev.Text, ev.References)
        m.Composer.ClearDraft()
    },
})`
}

func (s *State) composerCompletionSections() []documentSection {
	d := &s.Composers.CompletionForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.CompletionModule
	}
	d.seed()
	sections := []documentSection{
		{ID: "usage", Title: composerCompletionCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerCompletionCopy(c.Locale(), "Description")).
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerCompletionID,
				Label: composerCompletionCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposerCompletion(c, d, false)
				},
				Settings: func() {
					locale := c.Locale()
					c.Key("quick-triggers")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerCompletionCopy(locale, "QuickLabel")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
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
								c.Key(tr.key)
								button.Button(c, composerCompletionCopy(locale, tr.labelKey), button.Options{
									Style: button.Style{Size: button.Small},
								}).OnClick(func() {
									d.insertTrigger(c, sym)
								})
							}
						})
					})

					c.Key("loading-mode")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerCompletionCopy(locale, "LoadingLabel")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.LoadingKey, []segmented.SegmentOption{
							{ID: "ready", Label: composerCompletionCopy(locale, "LoadingReady")},
							{ID: "loading", Label: composerCompletionCopy(locale, "LoadingActive")},
						}, segmented.Options{
							Label:    composerCompletionCopy(locale, "LoadingLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})
				},
				Feedback: func() {
					locale := c.Locale()
					t := c.Theme()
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

					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, statusText).Role(ui.RoleStatus).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)

						activeRefs := d.Composer.References()
						if len(activeRefs) > 0 {
							ui.Column(c).FillWidth().Gap(2).Children(func() {
								ui.Text(c, composerCompletionCopy(locale, "ActiveRefsLabel")).
									FontSize(11).FontWeight(600).TextColor(t.TextMuted)
								for _, ref := range activeRefs {
									ui.Text(c, formatStructuredRefLine(ref)).
										FontSize(11).TextColor(t.Text).Selectable()
								}
							})
						}

						if d.LastAction == "submitted" && len(d.LastEvent.References) > 0 {
							ui.Column(c).FillWidth().Gap(2).Children(func() {
								ui.Text(c, composerCompletionCopy(locale, "LastPayloadLabel")).
									FontSize(11).FontWeight(600).TextColor(t.TextMuted)
								for _, ref := range d.LastEvent.References {
									ui.Text(c, formatStructuredRefLine(ref)).
										FontSize(11).TextColor(t.TextMuted).Selectable()
								}
							})
						}
					})
				},
			})
		}},
		{ID: "completion-settings", Title: composerSettingsCopy(s.locale, "SectionCompletionTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Column(c).FillWidth().MinWidth(0).MaxWidth(680).Children(func() {
				renderComposerCompletionSettingsSection(c, &d.composerInputPreferences)
			})
		}},
	}
	if s.Browser.ModuleStageOnly {
		return sections
	}
	return append(sections, documentSection{
		ID:    "contract",
		Title: composerCompletionCopy(s.locale, "ContractTitle"),
		Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerCompletionCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		},
	})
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
		sourceFile:       "composer_completion.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerCompletionSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerCompletionSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
