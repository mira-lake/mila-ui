package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerToolbarID = "composer-toolbar"

type composerToolbarDemo struct {
	Composer composer.State
	Context  *meter.ContextCapacityState
	Files    *dropzone.State

	composerExecutionSettings
	WidthKey                *ui.Signal[string]
	UsageBorderMode         *ui.Signal[string]
	PlanCardTint            *ui.Signal[bool]
	picker                  *composerDraftRequest
	pickerEditor            *ui.TextAreaElement
	compactChanged, receipt *ui.Signal[int]
	cancelCompaction        func()
	closed                  bool
	Compaction              meter.ContextCompaction
	CompactRequest          int
	CompactStartRef         meter.ContextRef
	CompactReqID            string
	CompactDue              time.Time
	compactClock            stageClock
	CompactFrom             string
	CompactTo               string
	CompactReleased         float64
	CompactNext             meter.ContextSnapshot
	LastAction              string
	LastDetail              string
	Seeded                  bool
	contextLocale           string
}

type composerExecutionSettings struct {
	selection, effortChange *ui.Signal[int]
	Provider                string
	Permission              string
	Model                   string
	Effort                  string
	Speed                   string
	Fast                    bool
	Favorites               map[string]bool
}

func (d *composerToolbarDemo) close() {
	d.closed = true
	d.picker = nil
	d.pickerEditor = nil
	if d.cancelCompaction != nil {
		d.cancelCompaction()
		d.cancelCompaction = nil
	}
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
	}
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
	d.Seeded, d.contextLocale = true, locale
	d.compactChanged = ui.NewSignal(0)
	d.receipt = ui.NewSignal(0)
	d.composerExecutionSettings.reset()
	d.WidthKey = ui.NewSignal("regular")
	d.UsageBorderMode = ui.NewSignal("monochrome")
	d.PlanCardTint = ui.NewSignal(false)
	d.Files = dropzone.NewState()
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-toolbar",
			Window:   "win-1",
			Snapshot: "snap-18",
			Request:  "req-18",
			Source:   "observed",
		},
		Percent:              "78.0%",
		Used:                 meter.ContextAmount{Known: true, Amount: 156000, Text: "156k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 28000, Text: "28k"},
		Buffer:               &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: composerToolbarCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: 28000, Text: "28k"}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: composerToolbarCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
			{ID: "summary", Name: composerToolbarCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: 0, Text: "0"}, Color: meter.UsageColor(contextDemoColorSlot("summary")), Readable: false},
			{ID: "history", Name: composerToolbarCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: 94000, Text: "94k"}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
		},
	})
}

func composerToolbarCategoryName(locale, id string) string {
	switch id {
	case "system":
		return composerToolbarCopy(locale, "CatSystem")
	case "files":
		return composerToolbarCopy(locale, "CatFiles")
	case "tools":
		return composerToolbarCopy(locale, "CatTools")
	case "summary":
		return windowCopy(locale, "Summary")
	case "history":
		return composerToolbarCopy(locale, "CatHistory")
	}
	return id
}

func (d *composerToolbarDemo) localizeContext(locale string) {
	if d.contextLocale == locale {
		return
	}
	d.contextLocale = locale
	snapshot := d.Context.Snapshot()
	for i := range snapshot.Categories {
		cat := &snapshot.Categories[i]
		cat.Name = composerToolbarCategoryName(locale, cat.ID)
	}
	if d.Compaction.Phase == meter.ContextCompactionDone &&
		snapshot.Compaction.Phase == meter.ContextCompactionDone && snapshot.Compaction.ID == d.Compaction.ID {
		d.Compaction.Detail = windowCopy(locale, "Retained")
		snapshot.Compaction = d.Compaction
	}
	d.Context.Update(snapshot.Ref, snapshot)
	for i := range d.CompactNext.Categories {
		cat := &d.CompactNext.Categories[i]
		cat.Name = composerToolbarCategoryName(locale, cat.ID)
	}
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

type executionModelsCacheKey struct {
	locale      string
	favBits     [2]uint64
	favOverflow string
}

var (
	composerBaseExecutionModels = sync.OnceValue(buildBaseExecutionModels)

	composerExecutionModelsMu    sync.RWMutex
	composerExecutionModelsCache = map[executionModelsCacheKey][]composer.ExecutionModel{}
)

func executionModelsKey(locale string, base []composer.ExecutionModel, favs map[string]bool) executionModelsCacheKey {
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
func composerToolbarExecutionModels(locale string, favs map[string]bool) []composer.ExecutionModel {
	base := composerBaseExecutionModels()
	key := executionModelsKey(locale, base, favs)

	composerExecutionModelsMu.RLock()
	if cached, ok := composerExecutionModelsCache[key]; ok {
		composerExecutionModelsMu.RUnlock()
		return cached
	}
	composerExecutionModelsMu.RUnlock()

	models := slices.Clone(base)
	if len(favs) > 0 {
		for i := range models {
			if favs[models[i].ID] {
				models[i].Favorite = true
			}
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

func buildBaseExecutionModels() []composer.ExecutionModel {
	// Vendor effort levels matching the configured providers' supported stops.
	// Only genuine ultra / ultrathink stops set Ultra: true.
	codexLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
	}
	claudeLevels := []slider.ReasoningLevel{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultrathink", Label: "ultrathink", ShortLabel: "ultra", Ultra: true},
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
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
	}
	gptSpeeds := gptExecutionSpeedModes()

	models := []composer.ExecutionModel{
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
	renderLevel := composer.ReasoningLevelRenderer()
	for i := range models {
		if len(models[i].SupportedSpeeds) > 0 {
			models[i].RenderLevel = renderLevel
		}
	}
	return models
}

func composerToolbarExecutionPermissions(locale string) []composer.ExecutionPermission {
	return []composer.ExecutionPermission{
		{
			ID:         "read-only",
			Label:      composerToolbarCopy(locale, "PermReadOnly"),
			ShortLabel: composerToolbarCopy(locale, "PermReadOnlyShort"),
			Icon:       icons.Eye(),
			Tone:       composer.PermissionToneMuted,
		},
		{
			ID:         "ask",
			Label:      composerToolbarCopy(locale, "PermAsk"),
			ShortLabel: composerToolbarCopy(locale, "PermAskShort"),
			Icon:       icons.Shield(),
			Tone:       composer.PermissionToneDefault,
		},
		{
			ID:         "auto-review",
			Label:      composerToolbarCopy(locale, "PermAuto"),
			ShortLabel: composerToolbarCopy(locale, "PermAutoShort"),
			Icon:       icons.ShieldCheck(),
			Tone:       composer.PermissionToneDefault,
		},
		{
			ID:         "full-access",
			Label:      composerToolbarCopy(locale, "PermFull"),
			ShortLabel: composerToolbarCopy(locale, "PermFullShort"),
			Icon:       icons.ShieldAlert(),
			Tone:       composer.PermissionToneWarning,
		},
	}
}

// renderDemoCustomLevelSlot demonstrates replacing the default neutral
// BasicReasoningSlider with a custom stepped energy-block control via RenderLevel.
func renderDemoCustomLevelSlot(locale string) composer.ExecutionLevelRenderer {
	return func(read ui.Reader[*composer.ExecutionLevelContext]) {
		ui.DynamicOn(func() string { return read.Get().Model.ID }, func(model string) {
			ctx := read.Peek()
			if len(ctx.Levels) == 0 {
				ui.Row().Style(style.Width(style.Fill), style.Height(slider.ReasoningBarTotalHeight), style.Padding(0, 12), style.Gap(8), theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Card) }), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.45))).
					Children(func() {
						ui.Icon(icons.Sparkles()).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted), style.NoShrink(true)).AccessHidden(true)
						ui.Text(composerToolbarCopy(locale, "EffortHidden")).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					})
				return
			}

			activeIndex := ui.NewMemo(func() int {
				cur := read.Get()
				return slices.IndexFunc(cur.Levels, func(level slider.ReasoningLevel) bool { return level.ID == cur.SelectedID })
			})
			// Each step stacks a bottom-aligned bar lane over a fixed label lane, so
			// rising bars share one baseline and every label sits on one line.
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Gap(4), style.Align(style.Start), style.Height(slider.ReasoningBarTotalHeight)).Children(func() {
					n := len(ctx.Levels)
					for i, lvl := range ctx.Levels {
						item := lvl
						selected := func() bool { return activeIndex.Get() == i }
						barH := float32(12) + float32(i)*float32(18)/float32(max(1, n-1))

						btn := button.StyleButton(ui.Button(""), button.Style{Variant: button.Quiet, Size: button.Small}).Key("custom-step-"+item.ID).
							Style(style.Grow(1), style.MinWidth(0), style.Height(slider.ReasoningBarTotalHeight), style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Start), style.Gap(slider.ReasoningBarGap), style.Radius(6), style.Background(style.Transparent)).Disabled(func() bool { return read.Get().Disabled }).AccessSelected(selected).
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
							ui.Column().Style(style.Width(style.Fill), style.Height(slider.ReasoningBarControlHeight), style.Padding(0, 4, 3, 4), style.Justify(style.End)).Children(func() {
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
							ui.Row().Style(style.Height(slider.ReasoningBarLabelHeight), style.Align(style.Center)).Children(func() {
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
		Effort: "xhigh", Speed: "standard", Favorites: map[string]bool{
			"gpt-6.2-sol": true, "claude-opus-5-5": true,
			"gu/gemini-4-neon": true, "gu/gemini-4-carbon": true, "kimi-code/k3.1-pro": true,
		},
	}
	if !first {
		d.selection.Notify()
		d.effortChange.Notify()
	}
}

func (d *composerExecutionSettings) selectModel(model composer.ExecutionModel) {
	if len(model.SupportedEfforts) == 0 {
		d.Effort = ""
	} else if !slices.ContainsFunc(model.SupportedEfforts, func(level slider.ReasoningLevel) bool { return level.ID == d.Effort }) {
		d.Effort = model.DefaultEffort
		if d.Effort == "" {
			d.Effort = model.SupportedEfforts[0].ID
		}
	}
	if len(model.SupportedSpeeds) == 0 {
		d.Speed = ""
		d.Fast = d.Fast && model.SupportsFast
		return
	}
	if !d.selectSpeed(model, d.Speed) && !d.selectSpeed(model, model.DefaultSpeed) {
		d.selectSpeed(model, model.SupportedSpeeds[0].ID)
	}
}

func (d *composerExecutionSettings) selectSpeed(model composer.ExecutionModel, id string) bool {
	for _, mode := range model.SupportedSpeeds {
		if mode.ID == id {
			d.Speed = id
			d.Fast = mode.Speed != slider.ReasoningSpeedStandard
			return true
		}
	}
	return false
}

func executionChangeFeedback(locale, label, value string) string {
	return galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{"field": label, "value": value})
}

func (d *composerExecutionSettings) options(locale string, onChange func(string, string, string)) composer.ExecutionOptions {
	model := func(id string) composer.ExecutionModel {
		for _, m := range composerBaseExecutionModels() {
			if m.ID == id {
				return m
			}
		}
		return composer.ExecutionModel{}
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
	return composer.ExecutionOptions{
		Providers:  func() []composer.ExecutionProvider { return composerToolbarExecutionProviders(locale) },
		ProviderID: func() string { d.selection.Get(); return d.Provider },
		OnProviderChange: func(id string) {
			d.Provider = id
			changed("provider", composerToolbarCopy(locale, "FieldProvider"), id)
		},
		Models: func() []composer.ExecutionModel {
			d.selection.Get()
			return composerToolbarExecutionModels(locale, d.Favorites)
		},
		ModelID: func() string { d.selection.Get(); return d.Model },
		OnModelChange: func(id string) {
			d.Model = id
			d.selectModel(model(id))
			changed("model", composerToolbarCopy(locale, "FieldModel"), id)
		},
		OnToggleFavorite: func(modelID string) {
			d.Favorites[modelID] = !d.Favorites[modelID]
			d.selection.Notify()
		},
		Effort: func() string { d.effortChange.Get(); return d.Effort },
		OnEffortChange: func(id string) {
			d.Effort = id
			changed("effort", composerToolbarCopy(locale, "FieldEffort"), id)
		},
		Speed: func() string { d.selection.Get(); return d.Speed },
		OnSpeedChange: func(id string) {
			if d.selectSpeed(model(d.Model), id) {
				changed("speed", modelSelectorCopy(locale, "FieldSpeed"), id)
			}
		},
		Fast: func() bool { d.selection.Get(); return d.Fast },
		OnFastChange: func(on bool) {
			m := model(d.Model)
			if len(m.SupportedSpeeds) != 0 || !m.SupportsFast {
				return
			}
			d.Fast = on
			value := composerToolbarCopy(locale, "FastOff")
			if on {
				value = composerToolbarCopy(locale, "FastOn")
			}
			changed("fast", composerToolbarCopy(locale, "FieldFast"), value)
		},
		Permissions:  func() []composer.ExecutionPermission { return composerToolbarExecutionPermissions(locale) },
		PermissionID: func() string { d.selection.Get(); return d.Permission },
		OnPermissionChange: func(id string) {
			d.Permission = id
			changed("permission", composerToolbarCopy(locale, "FieldPermission"), id)
		},
	}
}

func (d *composerToolbarDemo) executionOptions(locale string) composer.ExecutionOptions {
	return d.composerExecutionSettings.options(locale, func(field, label, value string) {
		d.LastAction, d.LastDetail = field, executionChangeFeedback(locale, label, value)
		d.receipt.Notify()
	})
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
	base := galleryText(locale, "composerToolbarFeedbackIdle", map[string]any{
		"model":  d.Model,
		"effort": effort,
		"pinned": pinned,
	})
	if rem, known := composerDemoModelUsageRemaining(d.Model); known {
		return base + " · " + galleryText(locale, "composerToolbarUsageRemaining", map[string]any{
			"percent": fmt.Sprintf("%.0f", rem),
		})
	}
	return base + " · " + composerToolbarCopy(locale, "UsageUnknown")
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

func (d *composerToolbarDemo) pauseCompaction(now time.Time) {
	if d.cancelCompaction != nil {
		d.cancelCompaction()
		d.cancelCompaction = nil
	}
	if d.Compaction.Phase == meter.ContextCompactionRunning {
		d.compactClock.now(now, false)
	}
}

func (d *composerToolbarDemo) bindCompaction(stage ui.Element, done func()) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.localizeContext(locale) })
	visible := stage.InView(ui.InViewOptions{})
	ui.OnCleanup(func() { d.pauseCompaction(c.Now()) })
	ui.Watch(func() bool {
		d.compactChanged.Get()
		return d.Compaction.Phase == meter.ContextCompactionRunning && d.CompactReqID != "" && !d.CompactDue.IsZero() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
	}, func(active, _ bool) {
		if !active || d.closed {
			d.pauseCompaction(c.Now())
			return
		}
		reqID := d.CompactReqID
		now := d.compactClock.now(c.Now(), true)
		d.cancelCompaction = c.After(max(0, d.CompactDue.Sub(now)), func() {
			d.cancelCompaction = nil
			if d.closed || c.WindowHidden().Peek() || !c.WindowActive().Peek() || !visible.Peek() ||
				d.Compaction.Phase != meter.ContextCompactionRunning || d.CompactReqID != reqID {
				return
			}
			d.finishCompaction(c.Locale())
			if done != nil {
				done()
			}
		})
	})
}

func (d *composerToolbarDemo) finishCompaction(locale string) {
	defer d.compactChanged.Notify()
	defer d.receipt.Notify()
	startRef := d.CompactStartRef
	reqID := d.CompactReqID
	next := d.CompactNext
	released := d.CompactReleased
	d.CompactDue = time.Time{}
	d.compactClock = stageClock{}
	d.CompactStartRef = meter.ContextRef{}
	d.CompactReqID = ""
	d.CompactNext = meter.ContextSnapshot{}
	d.CompactReleased = 0

	if d.Context == nil {
		d.Compaction.Phase = meter.ContextCompactionCancelled
		return
	}
	cur := d.Context.Snapshot()
	if cur.Ref != startRef || cur.Compaction.ID != reqID || cur.Compaction.Phase != meter.ContextCompactionRunning {
		d.Compaction = cur.Compaction
		return
	}

	doneOp := d.Compaction
	doneOp.ID = reqID
	doneOp.Phase = meter.ContextCompactionDone
	doneOp.Released = meter.ContextAmount{
		Known:  true,
		Amount: released,
		Text:   formatContextTokens(released),
	}
	doneOp.Detail = windowCopy(locale, "Retained")

	merged := cur
	merged.Percent = next.Percent
	merged.Used = next.Used
	merged.Remaining = next.Remaining
	merged.Categories = next.Categories
	merged.Compaction = doneOp
	if !d.Context.Update(startRef, merged) {
		d.Compaction = d.Context.Snapshot().Compaction
		return
	}
	d.Compaction = doneOp
	d.LastAction = "context-compact"
	d.LastDetail = galleryText(locale, "composerToolbarFeedbackCompact", map[string]any{
		"from": d.CompactFrom,
		"to":   d.CompactTo,
	})
}

func (d *composerToolbarDemo) startCompaction(locale string) {
	c := ui.Current()
	if d.Context == nil || d.Compaction.Phase == meter.ContextCompactionRunning {
		return
	}
	snap := d.Context.Snapshot()
	from := snap.Percent
	if from == "" {
		from = fmt.Sprintf("%.1f%%", snap.Used.Amount/snap.Window.Amount*100)
	}
	var sys, files, tools, summary, hist float64
	for _, cat := range snap.Categories {
		switch cat.ID {
		case "system":
			sys = cat.Value.Amount
		case "files":
			files = cat.Value.Amount
		case "tools":
			tools = cat.Value.Amount
		case "summary":
			summary = cat.Value.Amount
		case "history":
			hist = cat.Value.Amount
		}
	}
	fold := math.Round(max(0, hist-10000) * 0.85)
	if fold < 4000 && hist > 4000 {
		fold = math.Round(hist * 0.5)
	}
	summaryAdd := math.Round(fold * 0.14)
	released := max(0, fold-summaryAdd)
	nextHist := max(0, hist-fold)
	nextSummary := summary + summaryAdd
	nextUsed := sys + files + tools + nextSummary + nextHist
	nextPct := fmt.Sprintf("%.1f%%", nextUsed/snap.Window.Amount*100)
	rem := max(0, snap.Window.Amount-nextUsed-16000)
	next := snap
	next.Percent = nextPct
	next.Used = meter.ContextAmount{Known: true, Amount: nextUsed, Text: formatContextTokens(nextUsed)}
	next.Remaining = meter.ContextAmount{Known: true, Amount: rem, Text: formatContextTokens(rem)}
	next.Categories = []meter.ContextCategory{
		{ID: "system", Name: composerToolbarCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatContextTokens(sys)}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
		{ID: "files", Name: composerToolbarCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatContextTokens(files)}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
		{ID: "tools", Name: composerToolbarCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatContextTokens(tools)}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
		{ID: "summary", Name: composerToolbarCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: nextSummary, Text: formatContextTokens(nextSummary)}, Color: meter.UsageColor(contextDemoColorSlot("summary")), Readable: nextSummary > 0},
		{ID: "history", Name: composerToolbarCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: nextHist, Text: formatContextTokens(nextHist)}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
	}
	d.CompactRequest++
	reqID := fmt.Sprintf("composer-compact-%d", d.CompactRequest)
	op := meter.ContextCompaction{
		ID:                reqID,
		Phase:             meter.ContextCompactionRunning,
		Targets:           []meter.ContextCompactionTarget{{CategoryID: "history", Amount: fold}},
		SummaryCategoryID: "summary",
	}
	cur := snap
	cur.Compaction = op
	if !d.Context.Update(snap.Ref, cur) {
		return
	}
	d.CompactStartRef = snap.Ref
	d.CompactReqID = reqID
	d.Compaction = op
	d.compactClock = stageClock{pausedAt: c.Now()}
	d.CompactDue = c.Now().Add(contextPercentCompactDelay)
	d.CompactFrom = from
	d.CompactTo = nextPct
	d.CompactReleased = released
	d.CompactNext = next
	d.LastAction = "context-compacting"
	d.LastDetail = composerToolbarCopy(locale, "FeedbackCompacting")

	d.compactChanged.Notify()
	d.receipt.Notify()
}

func (s *State) renderComposerToolbar(d *composerToolbarDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed(locale)
	onPlanChange := func(on bool) {
		defer d.receipt.Notify()
		d.LastAction = "plan"
		stateWord := composerCopy(locale, "PlanOff")
		if on {
			stateWord = composerCopy(locale, "PlanOn")
		}
		d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
			"field": composerToolbarCopy(locale, "ActionPlanShort"),
			"value": stateWord,
		})
	}

	usageSample := ui.NewMemo(func() composerDemoUsageSample {
		d.selection.Get()
		rem, known := composerDemoModelUsageRemaining(d.Model)
		return composerDemoUsageSample{remaining: rem, known: known}
	})
	key := "composer-toolbar-live"
	if compactPreview {
		key = "composer-toolbar-preview"
	}
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if !compactPreview {
		stage.Style(style.MaxWidth(func() float32 {
			if d.WidthKey.Get() == "narrow" {
				return 360
			}
			return composerAttachmentsWidth
		}))
	}
	d.bindCompaction(stage, nil)
	stage.Children(func() {
		ui.DynamicOn(d.UsageBorderMode.Get, func(usageMode string) {
			opts := composer.Options{
				SendModeVisibility: composer.SendModeHidden,
				Placeholder:        prop.Str(composerToolbarCopy(locale, "Placeholder")),
				MinLines:           2,
				MaxLines:           6,
				UsageBorder: usageBorderOptionsLive(
					usageMode,
					func() float64 { return usageSample.Get().remaining },
					func() bool { return !usageSample.Get().known },
				),
				PlanTint:    func() theme.Tint { return planTintOptionForEnabled(d.PlanCardTint.Get()) },
				Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: d.Files},
				OnEditor:    d.bindPicker,
				DraftBox:    composer.DraftBoxOptions{OnSlotChange: func(int) { d.picker = nil }},
				Completion: composer.CompletionOptions{
					Items: func() []composer.CompletionItem {
						return append(composerWorkspaceItems(locale), composerPlanCommand(locale))
					},
					Categories: func() []composer.CompletionCategory { return composerCompletionCategories(locale) },
					OnCommand: func(item composer.CompletionItem, _ string) {
						if item.ID == "cmd-plan" {
							d.Composer.PlanMode = !d.Composer.PlanMode
							d.Composer.Refresh()
							onPlanChange(d.Composer.PlanMode)
						}
					},
				},
				Toolbar: composer.ToolbarOptions{
					Actions: func() []composer.ToolbarAction { return composerContextActions(locale, s.Dropzones.pick != nil) },
					OnAction: func(id string) {
						if id == "add-files" {
							s.pickComposerFiles(d)
						}
					},
					OnPinnedChange: func(pinned []string) {
						defer d.receipt.Notify()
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
						State:        d.Context,
						ReserveLabel: prop.Str(windowCopy(locale, "Reserve")),
						Read: func(r meter.ContextRead) {
							defer d.receipt.Notify()
							target := r.Category
							if target == "" {
								target = composerToolbarCopy(locale, "ContextFull")
							}
							d.LastAction = "context-read"
							d.LastDetail = galleryText(locale, "composerToolbarFeedbackContext", map[string]any{
								"target": target,
							})
						},
						OnCompact: func() { d.startCompaction(locale) },
					},
				},
				OnPlanModeChange: onPlanChange,
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.receipt.Notify()
					d.picker = nil
					d.Composer.ClearDraft()
					d.Files.Clear()
					d.LastAction = "submitted"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackSubmitted", map[string]any{
						"files": fmt.Sprint(len(ev.Attachments)),
						"text":  ev.Text,
					})
				},
			}
			if compactPreview {
				opts.MinLines = 1
				opts.MaxLines = 2
				opts.DisableExpand = true
			}
			composer.Composer(&d.Composer, opts).Key(key)
		})
	})
}

func composerToolbarUsageSnippet() string {
	return `composer.Composer(state, composer.Options{
	UsageBorder: composer.UsageBorderOptions{
		Enabled:   true,
		Remaining: func() float64 { return shortestWindowRemaining(model.Get()) },
		Style:     composer.UsageBorderMonochrome,
	},
	Completion:  composer.CompletionOptions{Items: workspaceItems, OnCommand: applyCommand},
	Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
	Toolbar: composer.ToolbarOptions{
		Actions: func() []composer.ToolbarAction {
			return []composer.ToolbarAction{
				{ID: "add-files", Label: "Add images or files", Icon: icons.Paperclip()},
				{ID: "add-folder", Label: "Reference a folder", Completion: composer.TriggerMention, CompletionCategory: "folder"},
				{ID: "mentions", Label: "References", Shortcut: "@", Completion: composer.TriggerMention},
				{ID: "commands", Label: "Commands", Shortcut: "/", Completion: composer.TriggerCommand},
				{ID: "skills", Label: "Skills", Shortcut: "$", Completion: composer.TriggerSkill},
				{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Toggle: true, Pinnable: true, IsPlanMode: true},
			}
		},
		OnAction:       handleAction,
		OnPinnedChange: savePinnedIDs,
		Execution: composer.ExecutionOptions{
			Providers:          providers,
			Models:             models,
			ModelID:            model.Get,
			OnModelChange:      setModel,
			OnToggleFavorite:   toggleFav,
			Effort:             effort.Get,
			OnEffortChange:     setEffort,
			Speed:              speed.Get,
			OnSpeedChange:      setSpeed,
			Permissions:        permissions,
			PermissionID:       perm.Get,
			OnPermissionChange: setPerm,
		},
		Context: composer.ContextOptions{State: ctxState, ReserveLabel: prop.Str("Reserve"), Read: openContext, OnCompact: compactContext},
	},
	OnSubmit: handleSubmit,
})`
}

func (s *State) composerToolbarSections() documentDetail {
	d := &s.Composers.ToolbarForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ToolbarModule
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: composerToolbarCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				s.renderComposerToolbar(d, false)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.End), style.Gap(16)).Children(func() {
					ui.Column().Key("toolbar-width").Style(style.Gap(6)).Children(func() {
						ui.Text(composerCopy(locale, "WidthLabel")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.WidthKey, []segmented.SegmentOption{
							{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
							{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
						}, segmented.Options{
							Label: prop.Str(composerCopy(locale, "WidthLabel")),
							Size:  button.Small,
						})
					})

					ui.Column().Key("toolbar-usage-border").Style(style.Gap(6)).Children(func() {
						ui.Text(composerSettingsCopy(locale, "UsageBorderTitle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.UsageBorderMode, []segmented.SegmentOption{
							{ID: "off", Label: composerSettingsCopy(locale, "UsageBorderOff")},
							{ID: "monochrome", Label: composerSettingsCopy(locale, "UsageBorderMonochrome")},
							{ID: "semantic", Label: composerSettingsCopy(locale, "UsageBorderSemantic")},
						}, segmented.Options{
							Label: prop.Str(composerSettingsCopy(locale, "UsageBorderTitle")),
							Size:  button.Small,
						})
					})

					ui.Row().Key("toolbar-plan-tint").Style(style.Height(button.Small.Height()), style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(composerSettingsCopy(locale, "PlanTintTitle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

						toggle.Switch(d.PlanCardTint, toggle.SwitchOptions{
							Label: prop.Str(composerSettingsCopy(locale, "PlanTintTitle")),
						}).Key("toolbar-plan-tint-switch")
					})
				})
			},
			Feedback: func() {
				c := ui.Current()

				ui.Text(func() string { d.receipt.Get(); return d.feedback(c.Locale()) }).
					Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: composerToolbarUsageSnippet(),
	}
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
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_toolbar.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerToolbarSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.composerToolbarSections(), d.ContentWidth)
		},
	}
}
