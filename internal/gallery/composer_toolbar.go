package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerToolbarID = "composer-toolbar"

type composerToolbarDemo struct {
	Composer          composer.State
	StandalonePanel   composer.ExecutionState
	StandaloneTrigger composer.ExecutionState
	Context           *meter.ContextCapacityState

	Provider          string
	Permission        string
	Model             string
	Effort            string
	Fast              bool
	Favorites         map[string]bool
	ShowPermInTrigger bool
	PanelWidthKey     string
	LevelSlotKey      string
	Branch            string
	WidthKey          string
	WebSearch         bool
	BrowserTools      bool
	MCPServers        bool
	QuotaRefreshes    int
	LastAction        string
	LastDetail        string
	Seeded            bool
}

func (d *composerToolbarDemo) close() {
	d.Composer.Close()
	d.StandalonePanel.Close()
	d.StandaloneTrigger.Close()
	if d.Context != nil {
		d.Context.Close()
	}
}

func composerToolbarCopy(language, key string) string {
	return galleryText(language, "composerToolbar"+key)
}

func (d *composerToolbarDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Provider = "codex"
	d.Permission = "auto-review"
	d.Model = "gpt-6.2-sol"
	d.Effort = "xhigh"
	d.Fast = false
	d.Favorites = map[string]bool{
		"gpt-6.2-sol":        true,
		"claude-opus-5-5":    true,
		"gu/gemini-4-neon":   true,
		"gu/gemini-4-carbon": true,
		"kimi-code/k3.1-pro": true,
	}
	d.PanelWidthKey = "wide"
	d.LevelSlotKey = "default"
	d.Branch = "feat/ai-composer"
	d.WidthKey = "regular"
	d.WebSearch = true
	d.Composer.PinnedActions = []string{"web"}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-04",
			Window:   "win-1",
			Snapshot: "snap-18",
			Request:  "req-18",
			Source:   "observed",
		},
		Scope:                "editor · sess-composer-04",
		Basis:                composerToolbarCopy(locale, "ContextBasis"),
		At:                   "19:42 CST",
		Percent:              "64%",
		Used:                 meter.ContextAmount{Known: true, Amount: 128000, Text: "128k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 72000, Text: "72k"},
		SourceLabel:          composerToolbarCopy(locale, "ContextSource"),
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCopy(locale, "CatSystem"), Percent: "9%", Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Readable: true},
			{ID: "files", Name: composerToolbarCopy(locale, "CatFiles"), Percent: "31%", Value: meter.ContextAmount{Known: true, Amount: 62000, Text: "62k"}, Readable: true},
			{ID: "history", Name: composerToolbarCopy(locale, "CatHistory"), Percent: "24%", Value: meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}, Readable: true},
		},
	})
}

func composerToolbarExecutionProviders(locale string) []composer.ExecutionProvider {
	gpLabel := "Gemini Pro (Personal)"
	guLabel := "Gemini Ultra (Team)"
	if strings.HasPrefix(locale, "zh") {
		gpLabel = "Gemini Pro（个人）"
		guLabel = "Gemini Ultra（团队）"
	}
	return []composer.ExecutionProvider{
		{ID: "codex", Label: "Codex", Icon: brands.OpenAI()},
		{ID: "claudeAgent", Label: "Claude", Icon: brands.Claude()},
		{ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode()},
		{ID: "gemini-pro", Label: gpLabel, Badge: "GP", Icon: brands.Gemini()},
		{ID: "gemini-ultra", Label: guLabel, Badge: "GU", Icon: brands.Gemini()},
		{ID: "kimi31pro", Label: "Kimi 3.1 Pro", Icon: brands.Kimi()},
		{ID: "qwen-code", Label: "Qwen Coder", Icon: brands.Qwen()},
		{ID: "volcengine", Label: "Volcengine Ark", Icon: brands.Volcengine()},
		{ID: "codex-work", Label: "Codex Work", Badge: "CW", Icon: brands.OpenAI()},
		{ID: "claude-team", Label: "Claude Team", Badge: "CT", Icon: brands.Claude()},
		{ID: "gemini-vertex", Label: "Gemini Vertex", Badge: "GV", Icon: brands.Gemini()},
	}
}

func composerToolbarExecutionModels(locale string, favs map[string]bool) []composer.ExecutionModel {
	ultraWarn := composerToolbarCopy(locale, "EffortUltraWarn")

	// Authentic vendor effort levels for the available providers.
	// Only genuine ultra / ultrathink stops set Ultra: true.
	codexLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true, Warning: ultraWarn},
	}
	claudeLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultrathink", Label: "ultrathink", ShortLabel: "ultra", Ultra: true, Warning: ultraWarn},
	}
	flexLevels := []slider.ReasoningLevel{
		{ID: "none", Label: "none", ShortLabel: "none"},
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
	}
	geminiUltraLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
	}
	stdLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
	}
	kimiLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true, Warning: ultraWarn},
	}

	models := []composer.ExecutionModel{
		// Codex (OpenAI)
		{
			ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
			ProviderID: "codex", Provider: "Codex", Meta: "1M ctx", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "xhigh", SupportsFast: true,
		},
		{
			ID: "gpt-6.2-astra", Label: "GPT-6.2 Astra", ShortLabel: "GPT-6.2 Astra",
			ProviderID: "codex", Provider: "Codex", Meta: "400k ctx", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gpt-6.1-terra", Label: "GPT-6.1 Terra", ShortLabel: "GPT-6.1 Terra",
			ProviderID: "codex", Provider: "Codex", Meta: "256k ctx", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "medium", SupportsFast: true,
		},

		// Claude (Anthropic)
		{
			ID: "claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "1M ctx", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "claude-sonnet-5-5", Label: "Claude Sonnet 5.5", ShortLabel: "Sonnet 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "1M ctx", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "claude-fable-5-2", Label: "Claude Fable 5.2", ShortLabel: "Fable 5.2",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "200k ctx", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "medium", SupportsFast: false,
		},
		{
			ID: "claude-haiku-5-5", Label: "Claude Haiku 5.5", ShortLabel: "Haiku 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "200k ctx", Icon: brands.Claude(),
			SupportsFast: false,
		},

		// OpenCode (18 realistic multi-vendor models to demonstrate rail scalability)
		{
			ID: "openai/gpt-6.1-terra-flex", Label: "GPT-6.1 Terra Flex", ShortLabel: "Terra Flex",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · 256k", Icon: brands.OpenAI(),
			SupportedEfforts: flexLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · 1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra", Label: "GPT-6.2 Astra", ShortLabel: "GPT-6.2 Astra",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · 400k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-fast", Label: "GPT-6.2 Astra Fast", ShortLabel: "Astra Fast",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · fast", Icon: brands.OpenAI(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-pro", Label: "GPT-6.2 Astra Pro", ShortLabel: "Astra Pro",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · 1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "xhigh", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-ultrafast", Label: "GPT-6.2 Astra Ultrafast", ShortLabel: "Astra UltraFast",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "openai · ultra-low latency", Icon: brands.OpenAI(),
			SupportedEfforts: stdLevels, DefaultEffort: "low", SupportsFast: true,
		},
		{
			ID: "opencode-go/deepseek-v4.1-flash", Label: "DeepSeek V4.1 Flash", ShortLabel: "DeepSeek 4.1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "opencode-go · 256k", Icon: brands.OpenCode(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "opencode-go/deepseek-v4.1-r1", Label: "DeepSeek V4.1 R1", ShortLabel: "DeepSeek R1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "opencode-go · reasoning", Icon: brands.OpenCode(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "opencode-go/glm-5.3", Label: "GLM-5.3", ShortLabel: "GLM-5.3",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "opencode-go · 256k", Icon: brands.OpenCode(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: false,
		},
		{
			ID: "opencode-go/glm-5.3-flash", Label: "GLM-5.3 Flash", ShortLabel: "GLM-5.3 Flash",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "opencode-go · 128k", Icon: brands.OpenCode(),
			SupportsFast: false,
		},
		{
			ID: "anthropic/claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "anthropic · 1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "anthropic/claude-sonnet-5-5", Label: "Claude Sonnet 5.5", ShortLabel: "Sonnet 5.5",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "anthropic · 1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "google/gemini-4-neon", Label: "Gemini 4 Neon", ShortLabel: "Gemini 4 Neon",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "google · 2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "google/gemini-3.8-flash", Label: "Gemini 3.8 Flash", ShortLabel: "Gemini 3.8",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "google · 1M", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "qwen/qwen3-coder-480b", Label: "Qwen3 Coder 480B", ShortLabel: "Qwen3 480B",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "qwen · 256k", Icon: brands.Qwen(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "qwen/qwen3-coder-flash", Label: "Qwen3 Coder Flash", ShortLabel: "Qwen3 Flash",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "qwen · 128k", Icon: brands.Qwen(),
			SupportsFast: false,
		},
		{
			ID: "moonshot/kimi-standard", Label: "Kimi Standard", ShortLabel: "Kimi K3.1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "moonshot · 256k", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "volcengine/doubao-seed-2.0", Label: "Doubao Seed 2.0", ShortLabel: "Doubao 2.0",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "volcengine · 256k", Icon: brands.Volcengine(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: false,
		},

		// Gemini Pro (Personal) [GP]
		{
			ID: "gp/gemini-3.8-flash", Label: "Gemini 3.8 Flash", ShortLabel: "Gemini 3.8",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "1M ctx", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gp/claude-sonnet-4-6", Label: "Claude Sonnet 4.6", ShortLabel: "Sonnet 4.6",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "200k ctx", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "gp/claude-opus-4-6-thinking", Label: "Claude Opus 4.6 Thinking", ShortLabel: "Opus 4.6",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "200k ctx", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "gp/gpt-oss-120b-medium", Label: "GPT-OSS 120B", ShortLabel: "GPT-OSS 120B",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "128k ctx", Icon: brands.OpenAI(),
			SupportsFast: false,
		},

		// Gemini Ultra (Team) [GU]
		{
			ID: "gu/gemini-4-neon", Label: "Gemini 4 Neon", ShortLabel: "Gemini 4 Neon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "2M ctx", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-carbon", Label: "Gemini 4 Carbon", ShortLabel: "Gemini 4 Carbon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "2M ctx", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-argon", Label: "Gemini 4 Argon", ShortLabel: "Gemini 4 Argon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M ctx", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-hydrogen", Label: "Gemini 4 Hydrogen", ShortLabel: "Gemini 4 Hydrogen",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M ctx", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "low", SupportsFast: true,
		},
		{
			ID: "gu/claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5 (GU)",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M ctx", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},

		// Kimi 3.1 Pro
		{
			ID: "kimi-code/k3.1-pro", Label: "Kimi Standard", ShortLabel: "Kimi K3.1",
			ProviderID: "kimi31pro", Provider: "Kimi 3.1 Pro", Meta: "256k ctx", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "high", SupportsFast: false,
		},

		// Qwen Coder
		{
			ID: "qwen-direct/qwen3-coder-480b", Label: "Qwen3 Coder 480B", ShortLabel: "Qwen3 480B",
			ProviderID: "qwen-code", Provider: "Qwen Coder", Meta: "256k ctx", Icon: brands.Qwen(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "qwen-direct/qwen3-coder-flash", Label: "Qwen3 Coder Flash", ShortLabel: "Qwen3 Flash",
			ProviderID: "qwen-code", Provider: "Qwen Coder", Meta: "128k ctx", Icon: brands.Qwen(),
			SupportsFast: false,
		},

		// Volcengine Ark
		{
			ID: "ark/doubao-seed-2.0", Label: "Doubao Seed 2.0", ShortLabel: "Doubao 2.0",
			ProviderID: "volcengine", Provider: "Volcengine Ark", Meta: "256k ctx", Icon: brands.Volcengine(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},

		// Codex Work [CW]
		{
			ID: "cw/gpt-6.2-sol", Label: "GPT-6.2 Sol (Work)", ShortLabel: "Sol (CW)",
			ProviderID: "codex-work", Provider: "Codex Work", Meta: "1M ctx", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high", SupportsFast: true,
		},

		// Claude Team [CT]
		{
			ID: "ct/claude-opus-5-5", Label: "Claude Opus 5.5 (Team)", ShortLabel: "Opus (CT)",
			ProviderID: "claude-team", Provider: "Claude Team", Meta: "1M ctx", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},

		// Gemini Vertex [GV]
		{
			ID: "gv/gemini-4-neon", Label: "Gemini 4 Neon (Vertex)", ShortLabel: "Neon (GV)",
			ProviderID: "gemini-vertex", Provider: "Gemini Vertex", Meta: "2M ctx", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
	}

	favRank := 0
	for i := range models {
		if favs != nil && favs[models[i].ID] {
			models[i].Favorite = true
			favRank++
			if favRank <= 5 {
				models[i].Shortcut = fmt.Sprintf("Ctrl+%d", favRank)
			}
		}
	}
	return models
}

func composerToolbarExecutionPermissions(locale string) []composer.ExecutionPermission {
	return []composer.ExecutionPermission{
		{
			ID:          "read-only",
			Label:       composerToolbarCopy(locale, "PermReadOnly"),
			ShortLabel:  composerToolbarCopy(locale, "PermReadOnlyShort"),
			Description: composerToolbarCopy(locale, "PermReadOnlyDesc"),
			Icon:        icons.Eye(),
			Tone:        composer.PermissionToneMuted,
		},
		{
			ID:          "ask",
			Label:       composerToolbarCopy(locale, "PermAsk"),
			ShortLabel:  composerToolbarCopy(locale, "PermAskShort"),
			Description: composerToolbarCopy(locale, "PermAskDesc"),
			Icon:        icons.Shield(),
			Tone:        composer.PermissionToneDefault,
		},
		{
			ID:          "auto-review",
			Label:       composerToolbarCopy(locale, "PermAuto"),
			ShortLabel:  composerToolbarCopy(locale, "PermAutoShort"),
			Description: composerToolbarCopy(locale, "PermAutoDesc"),
			Icon:        icons.ShieldCheck(),
			Tone:        composer.PermissionToneDefault,
		},
		{
			ID:          "full-access",
			Label:       composerToolbarCopy(locale, "PermFull"),
			ShortLabel:  composerToolbarCopy(locale, "PermFullShort"),
			Description: composerToolbarCopy(locale, "PermFullDesc"),
			Icon:        icons.ShieldAlert(),
			Tone:        composer.PermissionToneWarning,
		},
	}
}

func (d *composerToolbarDemo) syncModelEffort(models []composer.ExecutionModel) {
	for _, m := range models {
		if m.ID != d.Model {
			continue
		}
		if len(m.SupportedEfforts) == 0 {
			return
		}
		for _, lvl := range m.SupportedEfforts {
			if lvl.ID == d.Effort {
				return
			}
		}
		if m.DefaultEffort != "" {
			d.Effort = m.DefaultEffort
		} else {
			d.Effort = m.SupportedEfforts[0].ID
		}
		return
	}
}

// renderDemoCustomLevelSlot demonstrates replacing the built-in 24-DIP capsule
// ReasoningSlider with a custom stepped energy-block control via RenderLevel.
func renderDemoCustomLevelSlot(locale string) composer.ExecutionLevelRenderer {
	return func(c *ui.Context, ctx composer.ExecutionLevelContext) {
		t := c.Theme()
		if len(ctx.Levels) == 0 {
			ui.Row(c).FillWidth().Height(58).Padding(0, 12).Gap(8).Radius(10).
				AlignItems(ui.Center).Justify(ui.Center).
				Background(t.Surface).Border(1, t.Border.Alpha(0.45)).
				Children(func() {
					ui.Icon(c, icons.Sparkles()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
					ui.Text(c, composerToolbarCopy(locale, "EffortHidden")).FontSize(12).TextColor(t.TextMuted).SingleLine()
				})
			return
		}

		activeIdx := -1
		for i, lvl := range ctx.Levels {
			if lvl.ID == ctx.SelectedID {
				activeIdx = i
				break
			}
		}
		isUltra := ctx.HasActiveLevel && ctx.ActiveLevel.Ultra

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.End).Height(38).Children(func() {
				n := len(ctx.Levels)
				for i, lvl := range ctx.Levels {
					item := lvl
					filled := activeIdx >= 0 && i <= activeIdx
					selected := i == activeIdx
					barH := float32(12) + float32(i)*float32(18)/float32(max(1, n-1))

					c.Key("custom-step-" + item.ID)
					btn := ui.ButtonBase(c).
						Grow(1).MinWidth(0).Height(38).
						Column().AlignItems(ui.Center).Justify(ui.End).Gap(4).
						Radius(6).Background(ui.Transparent).Disabled(ctx.Disabled).AccessSelected(selected).
						Label(item.Label)
					if !ctx.Disabled {
						btn.Cursor(ui.CursorPointer)
						if btn.Hovered() {
							btn.Background(t.SurfaceHover)
						}
						btn.OnClick(func() {
							if ctx.OnSelect != nil {
								ctx.OnSelect(item.ID)
							}
						})
					}
					btn.Children(func() {
						barColor := t.Border.Alpha(0.6)
						if filled {
							switch {
							case item.Ultra || isUltra:
								barColor = ui.RGB(152, 89, 239)
							case ctx.Fast:
								barColor = ui.RGB(2, 133, 255)
							default:
								barColor = ui.RGB(14, 143, 255)
							}
						}
						ui.Box(c).FillWidth().Margin(0, 4).Height(barH).Radius(4).Background(barColor).AccessHidden(true)
						lbl := item.ShortLabel
						if lbl == "" {
							lbl = item.Label
						}
						lblColor := t.TextMuted
						weight := 400
						if selected {
							lblColor = t.Text
							weight = 600
							if item.Ultra {
								lblColor = ui.RGB(152, 89, 239)
								if t.Dark {
									lblColor = ui.RGB(189, 164, 255)
								}
							}
						}
						ui.Text(c, lbl).FontSize(10).FontWeight(weight).TextColor(lblColor).SingleLine().AccessHidden(true)
					})
				}
			})
			ui.Text(c, composerToolbarCopy(locale, "CustomSlotHint")).
				FontSize(11).TextColor(t.TextMuted.Alpha(0.85)).SingleLine()
		})
	}
}

func (d *composerToolbarDemo) executionOptions(locale string) composer.ExecutionOptions {
	models := composerToolbarExecutionModels(locale, d.Favorites)
	d.syncModelEffort(models)

	var customRenderer composer.ExecutionLevelRenderer
	if d.LevelSlotKey == "custom" {
		customRenderer = renderDemoCustomLevelSlot(locale)
	}

	return composer.ExecutionOptions{
		Providers:  composerToolbarExecutionProviders(locale),
		ProviderID: d.Provider,
		OnProviderChange: func(id string) {
			d.Provider = id
			d.LastAction = "provider"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldProvider"),
				"value": id,
			})
		},
		Models:  models,
		ModelID: d.Model,
		OnModelChange: func(id string) {
			d.Model = id
			d.syncModelEffort(models)
			d.LastAction = "model"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldModel"),
				"value": id,
			})
		},
		OnToggleFavorite: func(modelID string) {
			if d.Favorites == nil {
				d.Favorites = map[string]bool{}
			}
			d.Favorites[modelID] = !d.Favorites[modelID]
		},
		Effort: d.Effort,
		OnEffortChange: func(id string) {
			d.Effort = id
			d.LastAction = "effort"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldEffort"),
				"value": id,
			})
		},
		RenderLevel: customRenderer,
		Fast:        d.Fast,
		OnFastChange: func(on bool) {
			d.Fast = on
			d.LastAction = "fast"
			val := composerToolbarCopy(locale, "FastOff")
			if on {
				val = composerToolbarCopy(locale, "FastOn")
			}
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldFast"),
				"value": val,
			})
		},
		Permissions:  composerToolbarExecutionPermissions(locale),
		PermissionID: d.Permission,
		OnPermissionChange: func(id string) {
			d.Permission = id
			d.LastAction = "permission"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldPermission"),
				"value": id,
			})
		},
		ShowPermissionInTrigger: d.ShowPermInTrigger,
	}
}

func composerToolbarBranchChoices(locale string) []picker.SelectOption {
	branches := composerToolbarCopy(locale, "GroupBranches")
	worktrees := composerToolbarCopy(locale, "GroupWorktrees")
	return []picker.SelectOption{
		{ID: "main", Label: "main", Group: branches, Meta: "origin"},
		{ID: "feat/ai-composer", Label: "feat/ai-composer", Group: worktrees, Meta: "active"},
		{ID: "wt/router-retry", Label: "wt/router-retry", Group: worktrees, Meta: "+42 -8"},
		{ID: "wt/wasm-cache", Label: "wt/wasm-cache", Group: worktrees, Meta: "clean"},
	}
}

func (d *composerToolbarDemo) actions(locale string) []composer.ToolbarAction {
	attachGroup := composerToolbarCopy(locale, "GroupAttach")
	modesGroup := composerToolbarCopy(locale, "GroupModes")
	return []composer.ToolbarAction{
		{
			ID:          "add-files",
			Label:       composerToolbarCopy(locale, "ActionFiles"),
			Description: composerToolbarCopy(locale, "ActionFilesDesc"),
			Icon:        icons.Paperclip(),
			Group:       attachGroup,
		},
		{
			ID:          "add-folder",
			Label:       composerToolbarCopy(locale, "ActionFolder"),
			Description: composerToolbarCopy(locale, "ActionFolderDesc"),
			Icon:        icons.FolderPlus(),
			Group:       attachGroup,
		},
		{
			ID:          "plan",
			Label:       composerToolbarCopy(locale, "ActionPlan"),
			ShortLabel:  composerToolbarCopy(locale, "ActionPlanShort"),
			Description: composerToolbarCopy(locale, "ActionPlanDesc"),
			Shortcut:    "Shift+Tab",
			Icon:        icons.Compass(),
			Toggle:      true,
			Pinnable:    true,
			IsPlanMode:  true,
			Group:       modesGroup,
		},
		{
			ID:          "web",
			Label:       composerToolbarCopy(locale, "ActionWeb"),
			ShortLabel:  composerToolbarCopy(locale, "ActionWebShort"),
			Description: composerToolbarCopy(locale, "ActionWebDesc"),
			Icon:        icons.Globe(),
			Toggle:      true,
			Active:      d.WebSearch,
			Pinnable:    true,
			Group:       modesGroup,
		},
		{
			ID:          "browser",
			Label:       composerToolbarCopy(locale, "ActionBrowser"),
			ShortLabel:  composerToolbarCopy(locale, "ActionBrowserShort"),
			Description: composerToolbarCopy(locale, "ActionBrowserDesc"),
			Icon:        icons.Monitor(),
			Toggle:      true,
			Active:      d.BrowserTools,
			Pinnable:    true,
			Group:       modesGroup,
		},
		{
			ID:          "mcp",
			Label:       composerToolbarCopy(locale, "ActionMCP"),
			ShortLabel:  composerToolbarCopy(locale, "ActionMCPShort"),
			Description: composerToolbarCopy(locale, "ActionMCPDesc"),
			Icon:        icons.Plug(),
			Toggle:      true,
			Active:      d.MCPServers,
			Pinnable:    true,
			Group:       modesGroup,
		},
	}
}

func (d *composerToolbarDemo) feedback(locale string) string {
	if d.LastAction != "" {
		return d.LastDetail
	}
	pinned := strings.Join(d.Composer.PinnedActions, ", ")
	if pinned == "" {
		pinned = composerToolbarCopy(locale, "None")
	}
	effort := d.Effort
	for _, m := range composerToolbarExecutionModels(locale, d.Favorites) {
		if m.ID == d.Model && len(m.SupportedEfforts) == 0 {
			effort = composerToolbarCopy(locale, "EffortHidden")
			break
		}
	}
	return galleryText(locale, "composerToolbarFeedbackIdle", map[string]any{
		"model":  d.Model,
		"effort": effort,
		"branch": d.Branch,
		"pinned": pinned,
	})
}

func renderComposerToolbar(c *ui.Context, d *composerToolbarDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)

	opts := composer.Options{
		Placeholder: composerToolbarCopy(locale, "Placeholder"),
		MinLines:    2,
		MaxLines:    6,
		Toolbar: composer.ToolbarOptions{
			Actions: d.actions(locale),
			OnAction: func(id string) {
				switch id {
				case "web":
					d.WebSearch = !d.WebSearch
				case "browser":
					d.BrowserTools = !d.BrowserTools
				case "mcp":
					d.MCPServers = !d.MCPServers
				}
				d.LastAction = "action:" + id
				d.LastDetail = galleryText(locale, "composerToolbarFeedbackAction", map[string]any{
					"id": id,
				})
			},
			OnPinnedChange: func(pinned []string) {
				joined := strings.Join(pinned, ", ")
				if joined == "" {
					joined = composerToolbarCopy(locale, "None")
				}
				d.LastAction = "pinned"
				d.LastDetail = galleryText(locale, "composerToolbarFeedbackPinned", map[string]any{
					"pinned": joined,
				})
			},
			Execution: d.executionOptions(locale),
			Context: composer.ContextOptions{
				State: d.Context,
				Read: func(r meter.ContextRead) {
					target := r.Category
					if target == "" {
						target = composerToolbarCopy(locale, "ContextFull")
					}
					d.LastAction = "context-read"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackContext", map[string]any{
						"target": target,
					})
				},
			},
		},
		Workspace: composer.WorkspaceOptions{
			Host:      "west-dev · ssh",
			HostIcon:  icons.Server(),
			HostTitle: composerToolbarCopy(locale, "HostTitle"),
			OnHostClick: func() {
				d.LastAction = "host"
				d.LastDetail = composerToolbarCopy(locale, "FeedbackHost")
			},
			Branch: composer.SelectorOptions{
				Value:      d.Branch,
				Choices:    composerToolbarBranchChoices(locale),
				Searchable: true,
				PopupWidth: 244,
				OnChange: func(id string) {
					d.Branch = id
					d.LastAction = "branch"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
						"field": composerToolbarCopy(locale, "FieldBranch"),
						"value": id,
					})
				},
			},
			Quota: composer.QuotaOptions{
				Label:       composerToolbarCopy(locale, "QuotaSummary"),
				DetailTitle: composerToolbarCopy(locale, "QuotaDetailTitle"),
				DetailMeta:  "Pro Plan · codex-pro",
				Entries: []composer.QuotaEntry{
					{
						Label:     composerToolbarCopy(locale, "Quota5h"),
						Value:     "36%",
						ShowBar:   true,
						UsedRatio: 0.36,
						ResetAt:   composerToolbarCopy(locale, "Quota5hReset"),
					},
					{
						Label:     composerToolbarCopy(locale, "QuotaWeekly"),
						Value:     "78%",
						ShowBar:   true,
						UsedRatio: 0.78,
						Warning:   true,
						ResetAt:   composerToolbarCopy(locale, "QuotaWeeklyReset"),
					},
				},
				Footnote: composerToolbarCopy(locale, "QuotaFootnote"),
				OnRefresh: func() {
					d.QuotaRefreshes++
					d.LastAction = "quota-refresh"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackQuota", map[string]any{
						"count": fmt.Sprintf("%d", d.QuotaRefreshes),
					})
				},
			},
		},
		OnPlanModeChange: func(on bool) {
			d.LastAction = "plan"
			stateWord := composerCopy(locale, "PlanOff")
			if on {
				stateWord = composerCopy(locale, "PlanOn")
			}
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "ActionPlanShort"),
				"value": stateWord,
			})
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			d.Composer.PushHistory(ev.Text)
			d.Composer.ClearDraft()
			d.LastAction = "submitted"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSubmitted", map[string]any{
				"model":  d.Model,
				"branch": d.Branch,
				"text":   ev.Text,
			})
		},
	}

	if compactPreview {
		opts.MinLines = 1
		opts.MaxLines = 2
		opts.DisableExpand = true
		c.Key("composer-toolbar-preview")
		composer.Composer(c, &d.Composer, opts)
		return
	}

	if d.WidthKey == "narrow" {
		opts.MaxWidth = 360
	}
	c.Key("composer-toolbar-live")
	ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
		wrap := ui.Column(c).FillWidth().MaxWidth(760)
		if d.WidthKey == "narrow" {
			wrap.MaxWidth(360)
		}
		wrap.Children(func() {
			composer.Composer(c, &d.Composer, opts)
		})
	})
}

func renderStandaloneExecutionBox(c *ui.Context, d *composerToolbarDemo) {
	locale := c.Locale()
	d.seed(locale)
	execOpts := d.executionOptions(locale)
	panelW := float32(600)
	if d.PanelWidthKey == "narrow" {
		panelW = 340
	}

	ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(16).Children(func() {
		// Synced collapsed capsule bar so users can test the real upward popover too.
		ui.Row(c).Width(panelW).MaxWidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).
			Padding(8, 12).Radius(10).Background(c.Theme().Surface.Alpha(0.6)).Border(1, c.Theme().Border.Alpha(0.5)).
			Children(func() {
				ui.Text(c, composerToolbarCopy(locale, "ExecTriggerLabel")).
					Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine()
				c.Key("standalone-trigger")
				composer.ExecutionPicker(c, &d.StandaloneTrigger, execOpts)
			})

		// Direct expanded standalone ExecutionPanel for immediate inspection & interaction.
		c.Key("standalone-panel")
		composer.ExecutionPanel(c, &d.StandalonePanel, execOpts, panelW)
	})
}

func composerExecutionUsageSnippet() string {
	return `composer.ExecutionPicker(c, &execState, composer.ExecutionOptions{
	Providers:          providers, // vertical icon rail + ★ Favorites
	ProviderID:         providerID,
	OnProviderChange:   setProvider,
	Models:             models,    // 6-stop efforts, Favorite, optional per-model RenderLevel
	ModelID:            modelID,
	OnModelChange:      setModel,
	OnToggleFavorite:   toggleFav,
	Effort:             effortID,
	OnEffortChange:     setEffort,
	RenderLevel:        nil,       // nil = default 24-DIP capsule ReasoningSlider
	Fast:               fastOn,
	OnFastChange:       setFast,
	Permissions:        permissions, // <=3 segmented bar; 4+ auto 2x2 radio grid
	PermissionID:       permID,
	OnPermissionChange: setPerm,
})`
}

func composerToolbarUsageSnippet() string {
	return `composer.Composer(c, state, composer.Options{
	Toolbar: composer.ToolbarOptions{
		Actions: []composer.ToolbarAction{
			{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
			{ID: "web", Label: "Web search", ShortLabel: "Web", Icon: icons.Globe(), Toggle: true, Active: webOn, Pinnable: true},
		},
		OnAction:       handleAction,
		OnPinnedChange: savePinnedIDs,
		Execution: composer.ExecutionOptions{
			Providers:          providers,
			Models:             models,
			ModelID:            model,
			OnModelChange:      setModel,
			OnToggleFavorite:   toggleFav,
			Effort:             effort,
			OnEffortChange:     setEffort,
			Fast:               fast,
			OnFastChange:       setFast,
			Permissions:        permissions,
			PermissionID:       perm,
			OnPermissionChange: setPerm,
		},
		Context: composer.ContextOptions{State: ctxState, Read: openContext},
	},
	Workspace: composer.WorkspaceOptions{
		Host:   "west-dev · ssh",
		Branch: composer.SelectorOptions{Value: branch, Choices: branchChoices, Searchable: true, OnChange: setBranch},
		Quota:  composer.QuotaOptions{Label: "Pro · 64% left", Entries: quotaEntries, OnRefresh: refreshQuota},
	},
	OnSubmit: handleSubmit,
})`
}

func (s *State) composerToolbarSections() []documentSection {
	d := &s.Composers.ToolbarForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ToolbarModule
	}
	sections := make([]documentSection, 0, 3)

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "execution",
			Title: composerToolbarCopy(s.locale, "ExecSectionTitle"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				d.seed(locale)
				ui.Text(c, composerToolbarCopy(locale, "ExecSectionDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				s.documentExample(c, documentExampleOptions{
					ID:    "composer-execution-box",
					Label: composerToolbarCopy(locale, "ExecSectionTitle"),
					Code:  composerExecutionUsageSnippet(),
					Preview: func() {
						renderStandaloneExecutionBox(c, d)
					},
					Settings: func() {
						c.Key("exec-panel-layout")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, composerToolbarCopy(locale, "ExecPanelLayout")).
								FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.PanelWidthKey, []segmented.SegmentOption{
								{ID: "wide", Label: composerToolbarCopy(locale, "ExecLayoutWide")},
								{ID: "narrow", Label: composerToolbarCopy(locale, "ExecLayoutNarrow")},
							}, segmented.SegmentedOptions{
								Label:    composerToolbarCopy(locale, "ExecPanelLayout"),
								Size:     button.Small,
								OnChange: func(string) { c.After(0) },
							})
						})

						c.Key("exec-level-slot-mode")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, composerToolbarCopy(locale, "ExecLevelSlot")).
								FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.LevelSlotKey, []segmented.SegmentOption{
								{ID: "default", Label: composerToolbarCopy(locale, "ExecLevelDefault")},
								{ID: "custom", Label: composerToolbarCopy(locale, "ExecLevelCustom")},
							}, segmented.SegmentedOptions{
								Label:    composerToolbarCopy(locale, "ExecLevelSlot"),
								Size:     button.Small,
								OnChange: func(string) { c.After(0) },
							})
						})

						c.Key("exec-quick-toggles")
						ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
							c.Key("toggle-perm-label")
							button.Button(c, composerToolbarCopy(locale, "ExecShowPerm"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.ShowPermInTrigger = !d.ShowPermInTrigger
							})
							c.Key("preset-ultra-fast")
							button.Button(c, "Ultra + Fast", button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.Provider = "codex"
								d.Model = "gpt-6.2-sol"
								d.Effort = "ultra"
								d.Fast = true
							})
							c.Key("preset-opencode")
							button.Button(c, "OpenCode (18)", button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.Provider = "opencode"
							})
						})
					},
					Feedback: func() {
						ui.Text(c, d.feedback(c.Locale())).
							Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					},
				})
			},
		})
	}

	sections = append(sections, documentSection{
		ID:    "usage",
		Title: composerToolbarCopy(s.locale, "Title"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed(locale)
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = composerToolbarUsageSnippet()
				ui.Text(c, composerToolbarCopy(locale, "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerToolbarID,
				Label: composerToolbarCopy(locale, "Title"),
				Code:  code,
				Preview: func() {
					renderComposerToolbar(c, d, false)
				},
				Settings: func() {
					c.Key("toolbar-width")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerCopy(locale, "WidthLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.WidthKey, []segmented.SegmentOption{
							{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
							{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
						}, segmented.SegmentedOptions{
							Label:    composerCopy(locale, "WidthLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("toolbar-quick-pins")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerToolbarCopy(locale, "QuickLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
							c.Key("pin-plan-demo")
							button.Button(c, composerToolbarCopy(locale, "TogglePinPlan"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.Composer.TogglePinAction("plan")
								d.LastAction = "pinned"
								summary := strings.Join(d.Composer.PinnedActions, ", ")
								if summary == "" {
									summary = composerToolbarCopy(locale, "None")
								}
								d.LastDetail = galleryText(locale, "composerToolbarFeedbackPinned", map[string]any{
									"pinned": summary,
								})
							})
							c.Key("switch-no-effort")
							button.Button(c, composerToolbarCopy(locale, "SwitchNoEffort"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								if d.Model == "claude-haiku-5-5" {
									d.Provider = "codex"
									d.Model = "gpt-6.2-sol"
								} else {
									d.Provider = "claudeAgent"
									d.Model = "claude-haiku-5-5"
								}
								d.LastAction = "model"
								d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
									"field": composerToolbarCopy(locale, "FieldModel"),
									"value": d.Model,
								})
							})
						})
					})
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	sections = append(sections, documentSection{
		ID:    "contract",
		Title: composerToolbarCopy(s.locale, "ContractTitle"),
		Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerToolbarCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		},
	})

	return sections
}

func composerToolbarCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            746,
		ID:               composerToolbarID,
		Name:             composerToolbarCopy("zh-Hans", "Title"),
		ShortName:        composerToolbarCopy("zh-Hans", "Title"),
		Purpose:          composerToolbarCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Doc:              "composer",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerToolbarSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerToolbarSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
