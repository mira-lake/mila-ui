package gallery

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

const kimiK32FlashModelID = "kimi-code/k3.2-flash"

type composerExecutionSettings struct {
	selection, effortChange *ui.Signal[int]
	Provider                string
	Permission              string
	Model                   string
	composerModelSettings
	byModel   map[string]composerModelSettings
	Favorites map[string]bool
}

type composerModelSettings struct {
	Effort string
	Speed  string
	Fast   bool
}

func composerToolbarExecutionProviders(locale string) []modelpicker.Provider {
	gpLabel := "Gemini Pro (Personal)"
	guLabel := "Gemini Ultra (Team)"
	if strings.HasPrefix(locale, "zh") {
		gpLabel = "Gemini Pro（个人）"
		guLabel = "Gemini Ultra（团队）"
	}
	return []modelpicker.Provider{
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

type executionModelsCacheKey struct {
	locale      string
	favBits     [2]uint64
	favOverflow string
}

var (
	composerBaseExecutionModels = sync.OnceValue(buildBaseExecutionModels)

	composerExecutionModelsMu    sync.RWMutex
	composerExecutionModelsCache = map[executionModelsCacheKey][]modelpicker.Model{}
)

func executionModelsKey(locale string, base []modelpicker.Model, favs map[string]bool) executionModelsCacheKey {
	key := executionModelsCacheKey{locale: locale}
	if len(favs) == 0 {
		return key
	}
	var overflow strings.Builder
	for i, m := range base {
		if !favs[m.ID] {
			continue
		}
		if i < 128 {
			key.favBits[i/64] |= 1 << uint(i%64)
		} else {
			if overflow.Len() > 0 {
				overflow.WriteByte('\x00')
			}
			overflow.WriteString(m.ID)
		}
	}
	key.favOverflow = overflow.String()
	return key
}

// composerToolbarExecutionModels returns a memoized read-only model list keyed
// by locale and active favorite flags. Callers that modify returned entries
// must clone the slice first.
func composerToolbarExecutionModels(locale string, favs map[string]bool) []modelpicker.Model {
	base := composerBaseExecutionModels()
	key := executionModelsKey(locale, base, favs)

	composerExecutionModelsMu.RLock()
	if cached, ok := composerExecutionModelsCache[key]; ok {
		composerExecutionModelsMu.RUnlock()
		return cached
	}
	composerExecutionModelsMu.RUnlock()

	models := make([]modelpicker.Model, len(base))
	copy(models, base)
	for i := range models {
		if models[i].ID == kimiK32FlashModelID {
			models[i].Label = composerToolbarCopy(locale, "ModelKimiK32FlashLabel")
			models[i].ShortLabel = composerToolbarCopy(locale, "ModelKimiK32FlashShort")
			models[i].Meta = composerToolbarCopy(locale, "ModelKimiK32FlashMeta")
		}
		if len(favs) > 0 && favs[models[i].ID] {
			models[i].Favorite = true
		}
	}

	composerExecutionModelsMu.Lock()
	if cached, ok := composerExecutionModelsCache[key]; ok {
		composerExecutionModelsMu.Unlock()
		return cached
	}
	if len(composerExecutionModelsCache) >= 64 {
		clear(composerExecutionModelsCache)
	}
	composerExecutionModelsCache[key] = models
	composerExecutionModelsMu.Unlock()
	return models
}

func buildBaseExecutionModels() []modelpicker.Model {
	// Vendor effort levels matching the configured providers' supported stops.
	// Only genuine ultra / ultrathink stops set Ultra: true.
	codexLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
	}
	claudeLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultrathink", Label: "ultrathink", ShortLabel: "ultra", Ultra: true},
	}
	flexLevels := []modelpicker.Level{
		{ID: "none", Label: "none", ShortLabel: "none"},
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
	}
	geminiUltraLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
	}
	stdLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
	}
	kimiLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
	}
	kimiFlashLevels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "max", Label: "max", ShortLabel: "max"},
	}
	gptSpeeds := gptExecutionSpeedModes()

	models := []modelpicker.Model{
		// Codex (OpenAI) — 3-tier speed toggle pills (Fast / Ultrafast)
		{
			ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
			ProviderID: "codex", Provider: "Codex", Meta: "1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "xhigh",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "gpt-6.2-astra", Label: "GPT-6.2 Astra", ShortLabel: "GPT-6.2 Astra",
			ProviderID: "codex", Provider: "Codex", Meta: "400k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "gpt-6.1-terra", Label: "GPT-6.1 Terra", ShortLabel: "GPT-6.1 Terra",
			ProviderID: "codex", Provider: "Codex", Meta: "256k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "medium",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},

		// Claude (Anthropic)
		{
			ID: "claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "claude-sonnet-5-5", Label: "Claude Sonnet 5.5", ShortLabel: "Sonnet 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "claude-fable-5-2", Label: "Claude Fable 5.2", ShortLabel: "Fable 5.2",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "200k", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "medium", SupportsFast: false,
		},
		{
			ID: "claude-haiku-5-5", Label: "Claude Haiku 5.5", ShortLabel: "Haiku 5.5",
			ProviderID: "claudeAgent", Provider: "Claude", Meta: "200k", Icon: brands.Claude(),
			SupportsFast: false,
		},

		// OpenCode (18 realistic multi-vendor models to demonstrate rail scalability)
		{
			ID: "openai/gpt-6.1-terra-flex", Label: "GPT-6.1 Terra Flex", ShortLabel: "Terra Flex",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.OpenAI(),
			SupportedEfforts: flexLevels, DefaultEffort: "medium",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra", Label: "GPT-6.2 Astra", ShortLabel: "GPT-6.2 Astra",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "400k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-fast", Label: "GPT-6.2 Astra Fast", ShortLabel: "Astra Fast",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "400k", Icon: brands.OpenAI(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "fast", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-pro", Label: "GPT-6.2 Astra Pro", ShortLabel: "Astra Pro",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "xhigh",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},
		{
			ID: "openai/gpt-6.2-astra-ultrafast", Label: "GPT-6.2 Astra Ultrafast", ShortLabel: "Astra UltraFast",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "400k", Icon: brands.OpenAI(),
			SupportedEfforts: stdLevels, DefaultEffort: "low",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "ultrafast", SupportsFast: true,
		},
		{
			ID: "opencode-go/deepseek-v4.1-r1", Label: "DeepSeek V4.1 R1", ShortLabel: "DeepSeek R1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.OpenCode(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "opencode-go/deepseek-v4.1-flash", Label: "DeepSeek V4.1 Flash", ShortLabel: "DeepSeek 4.1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.OpenCode(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "opencode-go/glm-5.3", Label: "GLM-5.3", ShortLabel: "GLM-5.3",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.OpenCode(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: false,
		},
		{
			ID: "opencode-go/glm-5.3-flash", Label: "GLM-5.3 Flash", ShortLabel: "GLM-5.3 Flash",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "128k", Icon: brands.OpenCode(),
			SupportsFast: false,
		},
		{
			ID: "anthropic/claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "anthropic/claude-sonnet-5-5", Label: "Claude Sonnet 5.5", ShortLabel: "Sonnet 5.5",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "google/gemini-4-neon", Label: "Gemini 4 Neon", ShortLabel: "Gemini 4 Neon",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "google/gemini-3.8-flash", Label: "Gemini 3.8 Flash", ShortLabel: "Gemini 3.8",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "qwen/qwen3-coder-480b", Label: "Qwen3 Coder 480B", ShortLabel: "Qwen3 480B",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.Qwen(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "qwen/qwen3-coder-flash", Label: "Qwen3 Coder Flash", ShortLabel: "Qwen3 Flash",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "128k", Icon: brands.Qwen(),
			SupportsFast: false,
		},
		{
			ID: "moonshot/kimi-k3.1-pro", Label: "Kimi K3.1 Pro", ShortLabel: "Kimi K3.1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "volcengine/doubao-seed-2.0", Label: "Doubao Seed 2.0", ShortLabel: "Doubao 2.0",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.Volcengine(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: false,
		},

		// Gemini Pro (Personal) [GP]
		{
			ID: "gp/gemini-3.8-flash", Label: "Gemini 3.8 Flash", ShortLabel: "Gemini 3.8",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "1M", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gp/claude-sonnet-4-6", Label: "Claude Sonnet 4.6", ShortLabel: "Sonnet 4.6",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "200k", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "gp/claude-opus-4-6-thinking", Label: "Claude Opus 4.6 Thinking", ShortLabel: "Opus 4.6",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "200k", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "gp/gpt-oss-120b-medium", Label: "GPT-OSS 120B", ShortLabel: "GPT-OSS 120B",
			ProviderID: "gemini-pro", Provider: "Gemini Pro (Personal)", Meta: "128k", Icon: brands.OpenAI(),
			SupportsFast: false,
		},

		// Gemini Ultra (Team) [GU]
		{
			ID: "gu/gemini-4-neon", Label: "Gemini 4 Neon", ShortLabel: "Gemini 4 Neon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-carbon", Label: "Gemini 4 Carbon", ShortLabel: "Gemini 4 Carbon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-argon", Label: "Gemini 4 Argon", ShortLabel: "Gemini 4 Argon",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "medium", SupportsFast: true,
		},
		{
			ID: "gu/gemini-4-hydrogen", Label: "Gemini 4 Hydrogen", ShortLabel: "Gemini 4 Hydrogen",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "low", SupportsFast: true,
		},
		{
			ID: "gu/claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5 (GU)",
			ProviderID: "gemini-ultra", Provider: "Gemini Ultra (GU)", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},

		// Kimi 3.1 Pro
		{
			ID: "kimi-code/k3.1-pro", Label: "Kimi K3.1 Pro", ShortLabel: "Kimi K3.1",
			ProviderID: "kimi31pro", Provider: "Kimi 3.1 Pro", Meta: "1M", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "kimi-code/k3.1-256k", Label: "Kimi K3.1", ShortLabel: "Kimi K3.1",
			ProviderID: "kimi31pro", Provider: "Kimi 3.1 Pro", Meta: "256k", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "medium", SupportsFast: false,
		},
		{
			ID: kimiK32FlashModelID, Label: "Kimi K3.2 Flash", ShortLabel: "Kimi K3.2 Flash",
			ProviderID: "kimi31pro", Provider: "Kimi 3.1 Pro", Meta: "1M", Icon: brands.Kimi(),
			SupportedEfforts: kimiFlashLevels, DefaultEffort: "high", SupportsFast: false,
		},

		// Qwen Coder
		{
			ID: "qwen-direct/qwen3-coder-480b", Label: "Qwen3 Coder 480B", ShortLabel: "Qwen3 480B",
			ProviderID: "qwen-code", Provider: "Qwen Coder", Meta: "256k", Icon: brands.Qwen(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "qwen-direct/qwen3-coder-flash", Label: "Qwen3 Coder Flash", ShortLabel: "Qwen3 Flash",
			ProviderID: "qwen-code", Provider: "Qwen Coder", Meta: "128k", Icon: brands.Qwen(),
			SupportsFast: false,
		},

		// Volcengine Ark
		{
			ID: "ark/doubao-seed-2.0", Label: "Doubao Seed 2.0", ShortLabel: "Doubao 2.0",
			ProviderID: "volcengine", Provider: "Volcengine Ark", Meta: "256k", Icon: brands.Volcengine(),
			SupportedEfforts: stdLevels, DefaultEffort: "medium", SupportsFast: true,
		},

		// Codex Work [CW]
		{
			ID: "cw/gpt-6.2-sol", Label: "GPT-6.2 Sol (Work)", ShortLabel: "Sol (CW)",
			ProviderID: "codex-work", Provider: "Codex Work", Meta: "1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
		},

		// Claude Team [CT]
		{
			ID: "ct/claude-opus-5-5", Label: "Claude Opus 5.5 (Team)", ShortLabel: "Opus (CT)",
			ProviderID: "claude-team", Provider: "Claude Team", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},

		// Gemini Vertex [GV]
		{
			ID: "gv/gemini-4-neon", Label: "Gemini 4 Neon (Vertex)", ShortLabel: "Neon (GV)",
			ProviderID: "gemini-vertex", Provider: "Gemini Vertex", Meta: "2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiUltraLevels, DefaultEffort: "high", SupportsFast: true,
		},
	}
	// The renderer receives the live level context from each picker.
	renderLevel := modelpicker.ReasoningLevelRenderer()
	for i := range models {
		if len(models[i].SupportedSpeeds) > 0 {
			models[i].RenderLevel = renderLevel
		}
	}
	return models
}

func composerToolbarExecutionPermissions(locale string) []modelpicker.Permission {
	return []modelpicker.Permission{
		{
			ID:         "read-only",
			Label:      composerToolbarCopy(locale, "PermReadOnly"),
			ShortLabel: composerToolbarCopy(locale, "PermReadOnlyShort"),
			Icon:       icons.Eye(),
			Tone:       modelpicker.PermissionToneMuted,
		},
		{
			ID:         "ask",
			Label:      composerToolbarCopy(locale, "PermAsk"),
			ShortLabel: composerToolbarCopy(locale, "PermAskShort"),
			Icon:       icons.Shield(),
			Tone:       modelpicker.PermissionToneDefault,
		},
		{
			ID:         "auto-review",
			Label:      composerToolbarCopy(locale, "PermAuto"),
			ShortLabel: composerToolbarCopy(locale, "PermAutoShort"),
			Icon:       icons.ShieldCheck(),
			Tone:       modelpicker.PermissionToneDefault,
		},
		{
			ID:         "full-access",
			Label:      composerToolbarCopy(locale, "PermFull"),
			ShortLabel: composerToolbarCopy(locale, "PermFullShort"),
			Icon:       icons.ShieldAlert(),
			Tone:       modelpicker.PermissionToneWarning,
		},
	}
}

// renderDemoCustomLevelSlot demonstrates replacing the default neutral
// modelpicker.BasicSlider with a custom stepped energy-block control via RenderLevel.
func renderDemoCustomLevelSlot() modelpicker.LevelRenderer {
	return func(read ui.Reader[*modelpicker.LevelContext]) {
		ui.DynamicOn(func() string { return read.Get().Model.ID }, func(model string) {
			ctx := read.Peek()
			if len(ctx.Levels) == 0 {
				ui.Row().Style(style.Width(style.Fill), style.Height(modelpicker.BarTotalHeight), style.Padding(0, 12), style.Gap(8), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.45))).
					Children(func() {
						ui.Icon(icons.Sparkles()).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted), style.NoShrink(true)).AccessHidden(true)
						ui.Text(liveText(composerToolbarCopy, "EffortHidden")).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					})
				return
			}

			activeIndex := ui.NewMemo(func() int {
				cur := read.Get()
				for i, level := range cur.Levels {
					if level.ID == cur.SelectedID {
						return i
					}
				}
				return -1
			})
			// Each step stacks a bottom-aligned bar lane over a fixed label lane, so
			// rising bars share one baseline and every label sits on one line.
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Gap(4), style.Align(style.Start), style.Height(modelpicker.BarTotalHeight)).Children(func() {
					n := len(ctx.Levels)
					for i, lvl := range ctx.Levels {
						item := lvl
						selected := func() bool { return activeIndex.Get() == i }
						barH := float32(12) + float32(i)*float32(18)/float32(max(1, n-1))

						btn := button.StyleButton(ui.Button(""), button.Style{Variant: button.Quiet, Size: button.Small}).Key("custom-step-"+item.ID).
							Style(style.Grow(1), style.MinWidth(0), style.Height(modelpicker.BarTotalHeight), style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Start), style.Gap(modelpicker.BarGap), style.Radius(6), style.Background(style.Transparent)).Disabled(func() bool { return read.Get().Disabled }).AccessSelected(selected).
							Label(item.Label)
						btn.Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover)))
						composerAction(btn, func() {
							cur := read.Peek()
							if cur.Model.ID == model && !cur.Disabled && cur.OnSelect != nil {
								cur.OnSelect(item.ID)
							}
						})
						btn.Children(func() {
							bar := func() style.Color {
								barColor := style.Palette.Border.Alpha(0.6)
								idx := activeIndex.Get()
								if i <= idx {
									isUltra := ctx.Levels[idx].Ultra
									switch {
									case item.Ultra || isUltra:
										barColor = style.RGB(152, 89, 239)
									case read.Get().Fast:
										barColor = style.RGB(2, 133, 255)
									default:
										barColor = style.RGB(14, 143, 255)
									}
								}
								return barColor
							}
							ui.Column().Style(style.Width(style.Fill), style.Height(modelpicker.BarControlHeight), style.Padding(0, 4, 3, 4), style.Justify(style.End)).Children(func() {
								ui.Box().Style(style.Width(style.Fill), style.Height(barH), style.Radius(4), style.Background(bar)).AccessHidden(true)
							})
							lbl := item.ShortLabel
							if lbl == "" {
								lbl = item.Label
							}
							lblColor := func() style.Color {
								if !selected() {
									return style.Palette.TextMuted
								}
								if item.Ultra {
									return style.LightDark(style.RGB(152, 89, 239), style.RGB(189, 164, 255))
								}
								return style.Palette.Text
							}
							ui.Row().Style(style.Height(modelpicker.BarLabelHeight), style.Align(style.Center)).Children(func() {
								ui.Text(lbl).Style(style.FontSize(10), style.FontWeight(func() style.Weight {
									if selected() {
										return 600
									}
									return 400
								}), style.TextColor(lblColor), style.SingleLine(true)).AccessHidden(true)
							})
						})
					}
				})
			})
		})
	}
}

func (d *composerExecutionSettings) reset() {
	first := d.selection == nil
	if first {
		d.selection = ui.NewSignal(0)
		d.effortChange = ui.NewSignal(0)
	}
	*d = composerExecutionSettings{
		selection: d.selection, effortChange: d.effortChange,
		Provider: "codex", Permission: "auto-review", Model: "gpt-6.2-sol",
		composerModelSettings: composerModelSettings{Effort: "xhigh", Speed: "standard"},
		byModel:               make(map[string]composerModelSettings),
		Favorites: map[string]bool{
			"gpt-6.2-sol": true, "claude-opus-5-5": true,
			"gu/gemini-4-neon": true, "gu/gemini-4-carbon": true, "kimi-code/k3.1-pro": true,
		},
	}
	if !first {
		d.selection.Notify()
		d.effortChange.Notify()
	}
}

// The provider rail can be browsing a different group from the active model.
// Save the live settings on departure so host presets are remembered too.
func (d *composerExecutionSettings) switchModel(id string) {
	if d.Model == id {
		return
	}
	d.byModel[d.Model] = d.composerModelSettings
	d.Model = id
	d.composerModelSettings = d.byModel[id]
}

func (d *composerExecutionSettings) selectModel(model modelpicker.Model) {
	d.switchModel(model.ID)
	d.Effort = executionEffort(model, d.Effort)
	if len(model.SupportedSpeeds) == 0 {
		d.Fast = model.SupportsFast && d.Speed == "" && d.Fast
		d.Speed = ""
		return
	}
	if d.selectSpeed(model, d.Speed) || d.selectSpeed(model, model.DefaultSpeed) {
		return
	}
	d.Speed, d.Fast = "", false
	for _, mode := range model.SupportedSpeeds {
		if mode.ID != "" && !mode.Disabled {
			d.Speed, d.Fast = mode.ID, mode.Speed != modelpicker.SpeedStandard
			break
		}
	}
}

func executionEffort(model modelpicker.Model, preferred string) string {
	var fallback string
	for _, level := range model.SupportedEfforts {
		if level.ID == "" {
			continue
		}
		if level.ID == preferred {
			return preferred
		}
		if fallback == "" || level.ID == model.DefaultEffort {
			fallback = level.ID
		}
	}
	return fallback
}

func (d *composerExecutionSettings) selectSpeed(model modelpicker.Model, id string) bool {
	for _, mode := range model.SupportedSpeeds {
		if id != "" && mode.ID == id && !mode.Disabled {
			d.Speed = id
			d.Fast = mode.Speed != modelpicker.SpeedStandard
			return true
		}
	}
	return false
}

func executionChangeFeedback(locale, label, value string) string {
	return galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{"field": label, "value": value})
}

func (d *composerExecutionSettings) options(localeFn func() string, onChange func(string, string, string)) modelpicker.Options {
	model := func(id string) modelpicker.Model {
		for _, m := range composerBaseExecutionModels() {
			if m.ID == id {
				return m
			}
		}
		return modelpicker.Model{}
	}
	changed := func(field, label, value string) {
		if field != "effort" {
			defer d.selection.Notify()
		}
		if field == "model" || field == "effort" {
			defer d.effortChange.Notify()
		}
		if onChange != nil {
			onChange(field, label, value)
		}
	}
	return modelpicker.Options{
		Providers:  func() []modelpicker.Provider { return composerToolbarExecutionProviders(localeFn()) },
		ProviderID: func() string { d.selection.Get(); return d.Provider },
		OnProviderChange: func(id string) {
			d.Provider = id
			changed("provider", composerToolbarCopy(localeFn(), "FieldProvider"), id)
		},
		Models: func() []modelpicker.Model {
			d.selection.Get()
			return composerToolbarExecutionModels(localeFn(), d.Favorites)
		},
		ModelID: func() string { d.selection.Get(); return d.Model },
		OnModelChange: func(id string) {
			m := model(id)
			// Keep Favorites open while the confirmed model is still listed there.
			if m.ProviderID != "" && (d.Provider != modelpicker.ProviderFavorites || !d.Favorites[id]) {
				d.Provider = m.ProviderID
			}
			d.selectModel(m)
			changed("model", composerToolbarCopy(localeFn(), "FieldModel"), id)
		},
		OnToggleFavorite: func(modelID string) {
			d.Favorites[modelID] = !d.Favorites[modelID]
			d.selection.Notify()
		},
		Effort: func() string { d.effortChange.Get(); return d.Effort },
		OnEffortChange: func(id string) {
			d.Effort = id
			changed("effort", composerToolbarCopy(localeFn(), "FieldEffort"), id)
		},
		Speed: func() string { d.selection.Get(); return d.Speed },
		OnSpeedChange: func(id string) {
			if d.selectSpeed(model(d.Model), id) {
				changed("speed", modelSelectorCopy(localeFn(), "FieldSpeed"), id)
			}
		},
		Fast: func() bool { d.selection.Get(); return d.Fast },
		OnFastChange: func(on bool) {
			m := model(d.Model)
			if len(m.SupportedSpeeds) != 0 || !m.SupportsFast {
				return
			}
			d.Fast = on
			locale := localeFn()
			value := composerToolbarCopy(locale, "FastOff")
			if on {
				value = composerToolbarCopy(locale, "FastOn")
			}
			changed("fast", composerToolbarCopy(locale, "FieldFast"), value)
		},
		Permissions:  func() []modelpicker.Permission { return composerToolbarExecutionPermissions(localeFn()) },
		PermissionID: func() string { d.selection.Get(); return d.Permission },
		OnPermissionChange: func(id string) {
			d.Permission = id
			changed("permission", composerToolbarCopy(localeFn(), "FieldPermission"), id)
		},
	}
}

type composerDemoUsageSample struct {
	remaining float64
	known     bool
}

var composerDemoUsageByModel = sync.OnceValue(func() map[string]composerDemoUsageSample {
	// Deterministic sample remaining ratios distributed across catalog provider
	// and brand-family buckets so switching models exercises healthy, warning,
	// danger, full, exhausted, and unknown perimeter states without encoding
	// account-tier routing tables.
	// The first sample stays well apart from the 78% context ring so the
	// quota border and the ring never read as the same number.
	samples := [...]composerDemoUsageSample{
		{58, true},
		{42, true},
		{68, true},
		{84, true},
		{91, true},
		{18, true},
		{8, true},
		{64, true},
		{100, true},
		{53, true},
		{0, true},
		{0, false},
	}
	type bucketKey struct {
		provider string
		icon     *ui.SVG
	}
	buckets := make(map[bucketKey]composerDemoUsageSample)
	models := composerBaseExecutionModels()
	out := make(map[string]composerDemoUsageSample, len(models))
	next := 0
	for _, m := range models {
		key := bucketKey{provider: m.ProviderID, icon: m.Icon}
		sample, ok := buckets[key]
		if !ok {
			sample = samples[next%len(samples)]
			buckets[key] = sample
			next++
		}
		out[m.ID] = sample
	}
	return out
})

// composerDemoModelUsageRemaining returns the demo shortest-window remaining
// quota for modelID, or (0, false) when telemetry is unavailable.
func composerDemoModelUsageRemaining(modelID string) (float64, bool) {
	sample, ok := composerDemoUsageByModel()[modelID]
	if !ok {
		return 0, false
	}
	return sample.remaining, sample.known
}
