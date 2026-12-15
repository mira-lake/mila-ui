package workbench

import (
	"fmt"
	"math"
	"path"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
)

type sessionExecutionState struct {
	provider   string
	permission string
	model      string
	effort     string
	speed      string
	fast       bool
	favorites  map[string]bool
	seeded     bool
}

func (e *sessionExecutionState) ensureSeeded() {
	if e.seeded {
		return
	}
	e.seeded = true
	e.provider = "codex"
	e.permission = "auto-review"
	e.model = "gpt-6.2-sol"
	e.effort = "xhigh"
	e.speed = "standard"
	e.favorites = map[string]bool{
		"gpt-6.2-sol":        true,
		"claude-opus-5-5":    true,
		"gemini-4-neon":      true,
		"kimi-code/k3.1-pro": true,
	}
}

func (e *sessionExecutionState) selectModel(model composer.ExecutionModel) {
	if len(model.SupportedEfforts) == 0 {
		e.effort = ""
	} else {
		hasEffort := false
		for _, l := range model.SupportedEfforts {
			if l.ID == e.effort {
				hasEffort = true
				break
			}
		}
		if !hasEffort {
			e.effort = model.DefaultEffort
			if e.effort == "" {
				e.effort = model.SupportedEfforts[0].ID
			}
		}
	}
	if len(model.SupportedSpeeds) == 0 {
		e.speed = ""
		e.fast = e.fast && model.SupportsFast
		return
	}
	if !e.selectSpeed(model, e.speed) && !e.selectSpeed(model, model.DefaultSpeed) {
		e.selectSpeed(model, model.SupportedSpeeds[0].ID)
	}
}

func (e *sessionExecutionState) selectSpeed(model composer.ExecutionModel, id string) bool {
	for _, mode := range model.SupportedSpeeds {
		if mode.ID == id {
			e.speed = id
			e.fast = mode.Speed != slider.ReasoningSpeedStandard
			return true
		}
	}
	return false
}

func (e *sessionExecutionState) activeModel() composer.ExecutionModel {
	e.ensureSeeded()
	for _, m := range baseSessionExecutionModels() {
		if m.ID == e.model {
			return m
		}
	}
	return composer.ExecutionModel{}
}

func (e *sessionExecutionState) activeModelShortLabel() string {
	m := e.activeModel()
	if m.ShortLabel != "" {
		return m.ShortLabel
	}
	if m.Label != "" {
		return m.Label
	}
	return e.model
}

func (e *sessionExecutionState) activeModelIcon() *ui.SVG {
	return e.activeModel().Icon
}

func (e *sessionExecutionState) options(locale string, current func() bool, revision *ui.Signal[uint64]) composer.ExecutionOptions {
	e.ensureSeeded()
	models := ui.NewMemo(func() *[]composer.ExecutionModel {
		revision.Get()
		return new(sessionExecutionModels(e.favorites))
	})
	findModel := func(id string) composer.ExecutionModel {
		for _, m := range baseSessionExecutionModels() {
			if m.ID == id {
				return m
			}
		}
		return composer.ExecutionModel{}
	}
	bump := func() {
		revision.Set(revision.Peek() + 1)
	}
	perms := sessionExecutionPermissions(locale)

	return composer.ExecutionOptions{
		Providers:  sessionExecutionProviders,
		ProviderID: func() string { revision.Get(); return e.provider },
		OnProviderChange: func(id string) {
			if current() {
				e.provider = id
				bump()
			}
		},
		Models:  func() []composer.ExecutionModel { return *models.Get() },
		ModelID: func() string { revision.Get(); return e.model },
		OnModelChange: func(id string) {
			if !current() {
				return
			}
			m := findModel(id)
			e.model = id
			if m.ProviderID != "" {
				e.provider = m.ProviderID
			}
			e.selectModel(m)
			bump()
		},
		OnToggleFavorite: func(modelID string) {
			if !current() {
				return
			}
			if e.favorites == nil {
				e.favorites = make(map[string]bool)
			}
			e.favorites[modelID] = !e.favorites[modelID]
			bump()
		},
		Effort: func() string { revision.Get(); return e.effort },
		OnEffortChange: func(id string) {
			if current() {
				e.effort = id
				bump()
			}
		},
		Speed: func() string { revision.Get(); return e.speed },
		OnSpeedChange: func(id string) {
			if current() {
				e.selectSpeed(findModel(e.model), id)
				bump()
			}
		},
		Fast: func() bool { revision.Get(); return e.fast },
		OnFastChange: func(on bool) {
			if !current() {
				return
			}
			m := findModel(e.model)
			if len(m.SupportedSpeeds) != 0 || !m.SupportsFast {
				return
			}
			e.fast = on
			bump()
		},
		Permissions:  func() []composer.ExecutionPermission { return perms },
		PermissionID: func() string { revision.Get(); return e.permission },
		OnPermissionChange: func(id string) {
			if current() {
				e.permission = id
				bump()
			}
		},
	}
}

var (
	baseSessionExecutionProviders = sync.OnceValue(buildSessionExecutionProviders)
	baseSessionExecutionModels    = sync.OnceValue(buildSessionExecutionModels)
)

func sessionExecutionProviders() []composer.ExecutionProvider {
	return baseSessionExecutionProviders()
}

func buildSessionExecutionProviders() []composer.ExecutionProvider {
	return []composer.ExecutionProvider{
		{ID: "codex", Label: "Codex", Icon: brands.OpenAI()},
		{ID: "claude", Label: "Claude", Icon: brands.Claude()},
		{ID: "gemini", Label: "Gemini", Icon: brands.Gemini()},
		{ID: "kimi", Label: "Kimi", Icon: brands.Kimi()},
		{ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode()},
	}
}

func sessionExecutionModels(favs map[string]bool) []composer.ExecutionModel {
	models := append([]composer.ExecutionModel(nil), baseSessionExecutionModels()...)
	for i := range models {
		models[i].Favorite = favs[models[i].ID]
	}
	return models
}

func buildSessionExecutionModels() []composer.ExecutionModel {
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
	geminiLevels := []slider.ReasoningLevel{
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
	gptSpeeds := []composer.ExecutionSpeedMode{
		{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
		{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: slider.ReasoningSpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Icon: composer.UltrafastIcon(), Speed: slider.ReasoningSpeedUltrafast},
	}

	models := []composer.ExecutionModel{
		{
			ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", ShortLabel: "GPT-6.2 Sol",
			ProviderID: "codex", Provider: "Codex", Meta: "1M", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "xhigh",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
			RenderLevel: composer.ReasoningLevelRenderer(),
		},
		{
			ID: "gpt-6.2-astra", Label: "GPT-6.2 Astra", ShortLabel: "GPT-6.2 Astra",
			ProviderID: "codex", Provider: "Codex", Meta: "400k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "high",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
			RenderLevel: composer.ReasoningLevelRenderer(),
		},
		{
			ID: "gpt-6.1-terra", Label: "GPT-6.1 Terra", ShortLabel: "GPT-6.1 Terra",
			ProviderID: "codex", Provider: "Codex", Meta: "256k", Icon: brands.OpenAI(),
			SupportedEfforts: codexLevels, DefaultEffort: "medium",
			SupportedSpeeds: gptSpeeds, DefaultSpeed: "standard", SupportsFast: true,
			RenderLevel: composer.ReasoningLevelRenderer(),
		},
		{
			ID: "claude-opus-5-5", Label: "Claude Opus 5.5", ShortLabel: "Opus 5.5",
			ProviderID: "claude", Provider: "Claude", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "claude-sonnet-5-5", Label: "Claude Sonnet 5.5", ShortLabel: "Sonnet 5.5",
			ProviderID: "claude", Provider: "Claude", Meta: "1M", Icon: brands.Claude(),
			SupportedEfforts: claudeLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "claude-haiku-5-5", Label: "Claude Haiku 5.5", ShortLabel: "Haiku 5.5",
			ProviderID: "claude", Provider: "Claude", Meta: "200k", Icon: brands.Claude(),
			SupportsFast: false,
		},
		{
			ID: "gemini-4-neon", Label: "Gemini 4 Neon", ShortLabel: "Gemini 4 Neon",
			ProviderID: "gemini", Provider: "Gemini", Meta: "2M", Icon: brands.Gemini(),
			SupportedEfforts: geminiLevels, DefaultEffort: "high", SupportsFast: true,
		},
		{
			ID: "gemini-4-hydrogen", Label: "Gemini 4 Hydrogen", ShortLabel: "Gemini 4 Hydrogen",
			ProviderID: "gemini", Provider: "Gemini", Meta: "1M", Icon: brands.Gemini(),
			SupportedEfforts: stdLevels, DefaultEffort: "low", SupportsFast: true,
		},
		{
			ID: "kimi-code/k3.1-pro", Label: "Kimi K3.1 Pro", ShortLabel: "Kimi K3.1",
			ProviderID: "kimi", Provider: "Kimi", Meta: "1M", Icon: brands.Kimi(),
			SupportedEfforts: kimiLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "opencode-go/deepseek-v4.1-r1", Label: "DeepSeek V4.1 R1", ShortLabel: "DeepSeek R1",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "1M", Icon: brands.OpenCode(),
			SupportedEfforts: geminiLevels, DefaultEffort: "high", SupportsFast: false,
		},
		{
			ID: "qwen/qwen3-coder-480b", Label: "Qwen3 Coder 480B", ShortLabel: "Qwen3 480B",
			ProviderID: "opencode", Provider: "OpenCode", Meta: "256k", Icon: brands.Qwen(),
			SupportedEfforts: stdLevels, DefaultEffort: "high", SupportsFast: false,
		},
	}
	return models
}

func sessionExecutionPermissions(locale string) []composer.ExecutionPermission {
	return []composer.ExecutionPermission{
		{
			ID:         "read-only",
			Label:      wbText(locale, "只读审查", "Read-only"),
			ShortLabel: wbText(locale, "只读", "Read"),
			Icon:       icons.Eye(),
			Tone:       composer.PermissionToneMuted,
		},
		{
			ID:         "ask",
			Label:      wbText(locale, "执行前询问", "Ask before edits"),
			ShortLabel: wbText(locale, "询问", "Ask"),
			Icon:       icons.Shield(),
			Tone:       composer.PermissionToneDefault,
		},
		{
			ID:         "auto-review",
			Label:      wbText(locale, "自动审阅写入", "Auto-review"),
			ShortLabel: wbText(locale, "自动审阅", "Auto"),
			Icon:       icons.ShieldCheck(),
			Tone:       composer.PermissionToneDefault,
		},
		{
			ID:         "full-access",
			Label:      wbText(locale, "Workspace 完整访问权限", "Full workspace access"),
			ShortLabel: wbText(locale, "完全权限", "Full"),
			Icon:       icons.ShieldAlert(),
			Tone:       composer.PermissionToneWarning,
		},
	}
}

func sessionToolbarActions(locale string) []composer.ToolbarAction {
	attachGroup := wbText(locale, "上下文", "Context")
	modeGroup := wbText(locale, "模式与能力", "Modes & tools")
	return []composer.ToolbarAction{
		{
			ID:                 "add-folder",
			Label:              wbText(locale, "引用目录", "Add folder"),
			Icon:               icons.FolderPlus(),
			Group:              attachGroup,
			Completion:         composer.TriggerMention,
			CompletionCategory: "folder",
		},
		{
			ID:         "mentions",
			Label:      wbText(locale, "引用文件或目录", "Mention file or folder"),
			Icon:       icons.AtSign(),
			Shortcut:   "@",
			Group:      attachGroup,
			Completion: composer.TriggerMention,
		},
		{
			ID:         "commands",
			Label:      wbText(locale, "斜杠命令", "Slash commands"),
			Icon:       icons.Terminal(),
			Shortcut:   "/",
			Group:      modeGroup,
			Completion: composer.TriggerCommand,
		},
		{
			ID:         "skills",
			Label:      wbText(locale, "调用 Skill", "Use skill"),
			Icon:       icons.Sparkles(),
			Shortcut:   "$",
			Group:      modeGroup,
			Completion: composer.TriggerSkill,
		},
		{
			ID:         "plan",
			Label:      wbText(locale, "计划模式", "Plan mode"),
			ShortLabel: wbText(locale, "计划", "Plan"),
			Icon:       icons.Compass(),
			Shortcut:   "Shift+Tab",
			Group:      modeGroup,
			Toggle:     true,
			Pinnable:   true,
			IsPlanMode: true,
		},
	}
}

func sessionCompletionCategories(locale string) []composer.CompletionCategory {
	return []composer.CompletionCategory{
		{ID: "model", Label: wbText(locale, "模型", "Models"), Icon: icons.Sparkles()},
		{ID: "session", Label: wbText(locale, "会话", "Sessions"), Icon: icons.MessageSquare()},
	}
}

func sessionCompletionItems(locale string, filePaths []string) []composer.CompletionItem {
	items := make([]composer.CompletionItem, 0, len(filePaths)+16)
	dirs := make(map[string]bool)
	for _, fp := range filePaths {
		if fp == "" {
			continue
		}
		dir := path.Dir(fp)
		if dir != "." && dir != "/" && !dirs[dir] {
			dirs[dir] = true
			items = append(items, composer.CompletionItem{
				ID:         "dir-" + dir,
				Trigger:    composer.TriggerMention,
				Category:   "folder",
				Label:      dir + "/",
				ShortToken: dir + "/",
				Subtitle:   wbText(locale, "目录", "Folder"),
				Meta:       map[string]string{"path": dir + "/"},
			})
		}
		base := path.Base(fp)
		subtitle := ""
		if dir != "." && dir != "/" {
			subtitle = dir
		}
		items = append(items, composer.CompletionItem{
			ID:         "file-" + fp,
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      base,
			ShortToken: fp,
			Subtitle:   subtitle,
			Keywords:   []string{fp, base},
			Meta:       map[string]string{"path": fp},
		})
	}

	items = append(items,
		composer.CompletionItem{
			ID:             "entity-gpt-sol",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gpt-6.2-sol",
			ShortToken:     "gpt-6.2-sol",
			Subtitle:       "codex",
			Badge:          "1M",
			Keywords:       []string{"codex", "openai", "gpt"},
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "xhigh",
			Pinned:         true,
		},
		composer.CompletionItem{
			ID:             "entity-claude-opus",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "claude-opus-5-5",
			ShortToken:     "claude-opus-5-5",
			Subtitle:       "claude",
			Badge:          "1M",
			Keywords:       []string{"anthropic", "claude", "opus"},
			Variants:       []string{"medium", "high", "max"},
			DefaultVariant: "high",
		},
		composer.CompletionItem{
			ID:             "entity-gemini-neon",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gemini-4-neon",
			ShortToken:     "gemini-4-neon",
			Subtitle:       "gemini",
			Badge:          "2M",
			Keywords:       []string{"google", "gemini", "neon"},
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "high",
		},
		composer.CompletionItem{
			ID:         "skill-mila-ui",
			Trigger:    composer.TriggerSkill,
			Category:   "skill",
			Label:      "mila-ui",
			ShortToken: "mila-ui",
			Subtitle:   wbText(locale, "组件库与设计契约", "UI components and design contracts"),
			Meta:       map[string]string{"path": ".agents/skills/mila-ui/SKILL.md"},
		},
		composer.CompletionItem{
			ID:              "cmd-plan",
			Trigger:         composer.TriggerCommand,
			Label:           "/plan",
			ShortToken:      "plan",
			Description:     wbText(locale, "切换计划模式，先对齐方案再执行", "Toggle plan mode before making edits"),
			ExecuteOnSelect: true,
		},
		composer.CompletionItem{
			ID:              "cmd-compact",
			Trigger:         composer.TriggerCommand,
			Label:           "/compact",
			ShortToken:      "compact",
			Description:     wbText(locale, "压缩早期对话上下文，释放可用窗口", "Compact earlier history to reclaim context"),
			ExecuteOnSelect: true,
		},
		composer.CompletionItem{
			ID:          "cmd-goal",
			Trigger:     composer.TriggerCommand,
			Label:       "/goal",
			ShortToken:  "goal",
			ArgHint:     wbText(locale, "<目标>", "<objective>"),
			Description: wbText(locale, "设定本会话的持久验收目标", "Set a persistent acceptance objective"),
		},
		composer.CompletionItem{
			ID:          "cmd-review",
			Trigger:     composer.TriggerCommand,
			Label:       "/review",
			ShortToken:  "review",
			Description: wbText(locale, "审查当前变更集的正确性与边界风险", "Review active workspace changes"),
		},
	)
	return items
}

func sessionContextCategoryName(locale, id string) string {
	switch id {
	case "system":
		return wbText(locale, "系统提示", "System")
	case "files":
		return wbText(locale, "Workspace 文件", "Files")
	case "tools":
		return wbText(locale, "工具定义", "Tools")
	case "summary":
		return wbText(locale, "压缩摘要", "Summary")
	case "history":
		return wbText(locale, "对话历史", "History")
	default:
		return id
	}
}

func sessionContextCategoryColor(id string) s.Color {
	switch id {
	case "system":
		return meter.UsageColor(nil, 1)
	case "files":
		return meter.UsageColor(nil, 3)
	case "tools":
		return meter.UsageColor(nil, 4)
	case "summary":
		return meter.UsageColor(nil, 5)
	default:
		return meter.UsageColor(nil, 2)
	}
}

func formatSessionTokens(amount float64) string {
	if amount >= 1000 {
		return fmt.Sprintf("%.0fk", math.Round(amount/1000))
	}
	return fmt.Sprintf("%.0f", math.Round(amount))
}

func newSessionContextState(locale, model string, modelIcon *ui.SVG) *meter.ContextCapacityState {
	st := meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "workbench",
			Session:  "session-view",
			Window:   "b1",
			Snapshot: "snap-1",
			Request:  "req-1",
			Source:   "observed",
		},
		Percent:              "52.0%",
		Used:                 meter.ContextAmount{Known: true, Amount: 104000, Text: "104k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 80000, Text: "80k"},
		Model:                model,
		ModelIcon:            modelIcon,
		Threshold:            0.8,
		Buffer:               &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: sessionContextCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: sessionContextCategoryColor("system"), Readable: true},
			{ID: "files", Name: sessionContextCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: 28000, Text: "28k"}, Color: sessionContextCategoryColor("files"), Readable: true},
			{ID: "tools", Name: sessionContextCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}, Color: sessionContextCategoryColor("tools"), Readable: true},
			{ID: "summary", Name: sessionContextCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: 0, Text: "0"}, Color: sessionContextCategoryColor("summary"), Readable: false},
			{ID: "history", Name: sessionContextCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: 42000, Text: "42k"}, Color: sessionContextCategoryColor("history"), Readable: true},
		},
	})
	st.SetWindowExpanded(false)
	st.SetCategoriesExpanded(true)
	return st
}

func compactSessionContext(snap meter.ContextSnapshot, locale string) (meter.ContextSnapshot, float64) {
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
	fold := math.Round(max(0, hist-8000) * 0.8)
	if fold < 2000 && hist > 2000 {
		fold = math.Round(hist * 0.5)
	}
	summaryAdd := math.Round(fold * 0.16)
	released := max(0, fold-summaryAdd)
	nextHist := max(0, hist-fold)
	nextSummary := summary + summaryAdd
	nextUsed := sys + files + tools + nextSummary + nextHist
	nextPct := fmt.Sprintf("%.1f%%", nextUsed/snap.Window.Amount*100)
	rem := max(0, snap.Window.Amount-nextUsed-16000)

	next := snap
	next.Percent = nextPct
	next.Used = meter.ContextAmount{Known: true, Amount: nextUsed, Text: formatSessionTokens(nextUsed)}
	next.Remaining = meter.ContextAmount{Known: true, Amount: rem, Text: formatSessionTokens(rem)}
	next.Categories = []meter.ContextCategory{
		{ID: "system", Name: sessionContextCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatSessionTokens(sys)}, Color: sessionContextCategoryColor("system"), Readable: true},
		{ID: "files", Name: sessionContextCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatSessionTokens(files)}, Color: sessionContextCategoryColor("files"), Readable: true},
		{ID: "tools", Name: sessionContextCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatSessionTokens(tools)}, Color: sessionContextCategoryColor("tools"), Readable: true},
		{ID: "summary", Name: sessionContextCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: nextSummary, Text: formatSessionTokens(nextSummary)}, Color: sessionContextCategoryColor("summary"), Readable: nextSummary > 0},
		{ID: "history", Name: sessionContextCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: nextHist, Text: formatSessionTokens(nextHist)}, Color: sessionContextCategoryColor("history"), Readable: true},
	}
	return next, released
}

func splitSessionCommand(text string) (string, string) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "/") {
		return "", ""
	}
	parts := strings.SplitN(trimmed, " ", 2)
	if len(parts) == 1 {
		return strings.ToLower(parts[0]), ""
	}
	return strings.ToLower(parts[0]), strings.TrimSpace(parts[1])
}
