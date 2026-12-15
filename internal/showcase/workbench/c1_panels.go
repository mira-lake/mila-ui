package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (p *c1PanelsState) overviewData(locale string) threadpanel.OverviewData {
	commits := p.commits(locale)
	return threadpanel.OverviewData{
		ParentOptions: []threadpanel.OverviewSelectOption{
			{ID: "none", Label: wbText(locale, "无", "None")},
			{ID: "review", Label: wbText(locale, "完善变更审阅工作流", "Improve the change review workflow")},
		},
		Project:      "atlas-workspace",
		Environment:  "Worktree",
		Machine:      "node-west",
		Directory:    "/workspace/atlas/worktrees/review-markers",
		RootPath:     "/workspace/atlas",
		Branch:       "feature/review-markers",
		BaseOptions:  []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision: "a71c9e2",
		Ahead:        p.gitAhead,
		Behind:       p.gitBehind,
		Collaborators: []threadpanel.OverviewCollaborator{
			{
				ID:           "revision",
				Title:        wbText(locale, "审查已读状态的版本归属", "Review revision ownership of read markers"),
				ProviderIcon: brands.OpenAI(),
				Tone:         status.SessionRunning,
				Duration:     "1m 12s",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeAgent,
				Worktree:     "feat/review-markers",
				Summary:      wbText(locale, "核对 Revision 绑定与文件重载后的已读状态归属。", "Checking revision binding and read-marker ownership across reloads."),
				UpdatedText:  wbText(locale, "开始 · 1m", "Started · 1m"),
				DefaultOpen:  true,
			},
			{
				ID:            "visual",
				ParentID:      "revision",
				Title:         wbText(locale, "检查审阅标记的视觉状态", "Check review marker states"),
				ProviderIcon:  brands.Gemini(),
				Tone:          status.SessionIdle,
				Completed:     true,
				TotalDuration: "46s",
				Relation:      threadpanel.CollabRelationSubagent,
				Subscription:  threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode:  threadpanel.CollabDeliveryImmediate,
				Summary:       wbText(locale, "三主题审阅标记前景与边框对比度核对完成。", "Verified review marker contrast across all three themes."),
				UpdatedText:   wbText(locale, "完成 · 4m", "Finished · 4m"),
			},
			{
				ID:           "keyboard",
				ParentID:     "revision",
				Title:        wbText(locale, "检查键盘与焦点顺序", "Check keyboard controls and focus order"),
				ProviderIcon: brands.Claude(),
				Tone:         status.SessionRunning,
				Duration:     "54s",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeCLI,
				Summary:      wbText(locale, "核查树节点折叠、方向键与焦点归位链路。", "Verifying tree disclosure, arrow keys, and focus return."),
				UpdatedText:  wbText(locale, "开始 · 1m", "Started · 1m"),
			},
			{
				ID:           "regression",
				ParentID:     "keyboard",
				Title:        wbText(locale, "验证焦点与键盘快捷键", "Validate focus and keyboard shortcuts"),
				ProviderIcon: brands.OpenAI(),
				Tone:         status.SessionRunning,
				Duration:     "22s",
				Relation:     threadpanel.CollabRelationSubagent,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryImmediate,
				Summary:      wbText(locale, "执行键盘快捷键矩阵回归测试。", "Running keyboard shortcut regression matrix."),
				UpdatedText:  wbText(locale, "开始 · 刚刚", "Started · now"),
			},
			{
				ID:           "architecture",
				Title:        wbText(locale, "审查状态保存边界", "Review state ownership"),
				ProviderIcon: brands.Claude(),
				Tone:         status.SessionWaiting,
				Duration:     "38s",
				Relation:     threadpanel.CollabRelationSubagent,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryImmediate,
				Summary:      wbText(locale, "等待确认持久化字段与回放边界。", "Waiting to confirm persisted fields and replay boundaries."),
				UpdatedText:  wbText(locale, "开始 · 刚刚", "Started · now"),
			},
			{
				ID:            "terminology",
				Title:         wbText(locale, "统一审阅标记术语", "Align review terminology"),
				ProviderIcon:  brands.Kimi(),
				Tone:          status.SessionIdle,
				Completed:     true,
				TotalDuration: "31s",
				Relation:      threadpanel.CollabRelationChildSession,
				Subscription:  threadpanel.CollabSubscriptionUnwatched,
				Origin:        threadpanel.CollabOriginFork,
				Runtime:       status.RuntimeAgent,
				Summary:       wbText(locale, "双语词表核对与术语对齐已完成。", "Bilingual glossary and terminology alignment finished."),
				UpdatedText:   wbText(locale, "完成 · 9m", "Finished · 9m"),
			},
		},
		Commits: commits,
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "internal/review/view.go", Added: 88, Deleted: 20},
			{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
			{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6},
			{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10},
			{Path: "internal/review/tests/review_test.go", Added: 65, Deleted: 0},
			{Path: "internal/review/legacy.go", Added: 0, Deleted: 18},
			{Path: "docs/review.md", Added: 58, Deleted: 12},
		},
		Now: p.now,
	}
}

type collabBrand uint8

const (
	brandNone collabBrand = iota
	brandClaude
	brandKimi
	brandOpenAI
	brandQwen
	brandGemini
)

func (b collabBrand) icon() *ui.SVG {
	switch b {
	case brandClaude:
		return brands.Claude()
	case brandKimi:
		return brands.Kimi()
	case brandOpenAI:
		return brands.OpenAI()
	case brandQwen:
		return brands.Qwen()
	case brandGemini:
		return brands.Gemini()
	default:
		return nil
	}
}

func collabSeedTitle(locale, zh, en string) string {
	if en == "" {
		return zh
	}
	return wbText(locale, zh, en)
}

type siblingSessionSpec struct {
	id         string
	zh, en     string
	brand      collabBrand
	subscribed bool
	origin     threadpanel.CollabOrigin
	runtime    status.SessionRuntimeKind
	tone       status.SessionTone
	sumZH      string
	sumEN      string
	startedAgo time.Duration
	updatedAgo time.Duration
}

var siblingSessionSpecs = []siblingSessionSpec{
	{id: "collab-sib-fork", zh: "Token 对齐", en: "Token sync", brand: brandClaude, subscribed: true, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionRunning, sumZH: "同级 Fork 会话且已订阅，保持单行平铺显示。", sumEN: "Subscribed peer fork session kept flat in Context.", startedAgo: 6 * time.Minute},
	{id: "collab-sib-cli", zh: "全仓构建缓存清理与增量回归终端会话", en: "Workspace cache prune and incremental regression terminal", brand: brandKimi, runtime: status.RuntimeCLI, tone: status.SessionHibernated, sumZH: "同级 CLI 终端会话，当前未订阅。", sumEN: "Unwatched peer CLI session.", updatedAgo: 32 * time.Minute},
	{id: "collab-sib-ci", zh: "CI", brand: brandOpenAI, subscribed: true, runtime: status.RuntimeCLI, tone: status.SessionRunning, startedAgo: 2 * time.Minute},
	{id: "collab-sib-layout", zh: "三栏拖拽边界与窄屏阈值验证", en: "Three-pane drag bounds & narrow threshold check", brand: brandQwen, origin: threadpanel.CollabOriginCrossModelFork, runtime: status.RuntimeAgent, tone: status.SessionIdle, updatedAgo: 14 * time.Minute},
	{id: "collab-sib-theme", zh: "浅色边框微调", en: "Light border polish", brand: brandGemini, subscribed: true, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionWaiting, startedAgo: 11 * time.Minute},
	{id: "collab-sib-a11y", zh: "a11y", brand: brandOpenAI, runtime: status.RuntimeCLI, tone: status.SessionIdle},
	{id: "collab-sib-kbd", zh: "快捷键冲突排查与焦点环顺序回归", en: "Shortcut conflict check and focus-ring regression", brand: brandClaude, subscribed: true, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionRunning, startedAgo: 4 * time.Minute},
	{id: "collab-sib-wasm", zh: "Wasm 产物压缩", en: "Wasm bundle trim", brand: brandKimi, origin: threadpanel.CollabOriginCrossModelFork, runtime: status.RuntimeCLI, tone: status.SessionIdle},
	{id: "collab-sib-perf", zh: "fps", brand: brandQwen, subscribed: true, runtime: status.RuntimeCLI, tone: status.SessionRunning, startedAgo: 14 * time.Minute},
	{id: "collab-sib-diff", zh: "变更面板默认折叠与索引拖拽体验校对", en: "Changes panel collapsed default and index drag polish", brand: brandGemini, runtime: status.RuntimeAgent, tone: status.SessionIdle},
	{id: "collab-sib-tree", zh: "目录树搜索", en: "Tree search", brand: brandOpenAI, subscribed: true, runtime: status.RuntimeAgent, tone: status.SessionIdle},
	{id: "collab-sib-locale", zh: "双语词条缺漏与长文本截断复查", en: "Bilingual locale coverage and truncation pass", brand: brandQwen, origin: threadpanel.CollabOriginCrossModelFork, runtime: status.RuntimeAgent, tone: status.SessionHibernated},
	{id: "collab-sib-scroll", zh: "滚动惯性", en: "Scroll inertia", brand: brandClaude, subscribed: true, runtime: status.RuntimeCLI, tone: status.SessionRunning, startedAgo: 9 * time.Minute},
	{id: "collab-sib-menu", zh: "右键路径复制子菜单键盘导航校验", en: "Context menu copy-path keyboard navigation audit", brand: brandKimi, runtime: status.RuntimeAgent, tone: status.SessionIdle},
	{id: "collab-sib-docs", zh: "docs", brand: brandGemini, runtime: status.RuntimeAgent, tone: status.SessionIdle},
}

func (p *c1PanelsState) appendSiblingSessions(members []threadpanel.CollabMember, locale string) []threadpanel.CollabMember {
	now := p.now
	for _, spec := range siblingSessionSpecs {
		m := threadpanel.CollabMember{
			ID:           spec.id,
			ParentID:     "collab-parent",
			Title:        collabSeedTitle(locale, spec.zh, spec.en),
			ProviderIcon: spec.brand.icon(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: threadpanel.CollabSubscriptionUnwatched,
			Origin:       spec.origin,
			Runtime:      spec.runtime,
			Tone:         spec.tone,
		}
		if spec.subscribed {
			m.Subscription = threadpanel.CollabSubscriptionSubscribed
			m.DeliveryMode = threadpanel.CollabDeliveryQueued
		}
		if spec.sumZH != "" {
			m.Summary = wbText(locale, spec.sumZH, spec.sumEN)
		}
		if spec.startedAgo > 0 {
			m.StartedAt = now.Add(-spec.startedAgo)
		}
		if spec.updatedAgo > 0 {
			m.UpdatedAt = now.Add(-spec.updatedAgo)
		}
		members = append(members, m)
	}
	return members
}

type childSessionSpec struct {
	id          string
	parent      string
	zh, en      string
	brand       collabBrand
	relation    threadpanel.CollabRelation
	sub         threadpanel.CollabSubscription
	delivery    threadpanel.CollabDeliveryMode
	origin      threadpanel.CollabOrigin
	runtime     status.SessionRuntimeKind
	tone        status.SessionTone
	worktree    string
	sumZH       string
	sumEN       string
	startedAgo  time.Duration
	updatedAgo  time.Duration
	queuePaused bool
	noStop      bool
	defaultOpen bool
}

var childSessionSpecs = []childSessionSpec{
	{id: "collab-wt-files", zh: "files-and-tabs", brand: brandOpenAI, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeCLI, tone: status.SessionAgents, worktree: "feat/files-and-tabs", sumZH: "已订阅的子 Worktree，负责文件面板与标签栏实现。", sumEN: "Subscribed child worktree implementing the files panel and tabs.", startedAgo: 12 * time.Minute, defaultOpen: true},
	{id: "collab-sub-revision", parent: "collab-wt-files", zh: "审查已读状态的版本归属", en: "Review revision ownership", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionRunning, sumZH: "核对 Revision 绑定与缓冲重载边界。", sumEN: "Checking revision binding and buffer reload edges.", startedAgo: 4 * time.Minute},
	{id: "collab-l3-lint", parent: "collab-wt-files", zh: "lint", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle, sumZH: "静态检查与格式校验已完成。", sumEN: "Static lint and formatting pass idle.", updatedAgo: 3 * time.Minute},
	{id: "collab-l3-tokens", parent: "collab-wt-files", zh: "等待审批后更新三主题语义 Token 映射与边框对比度", en: "Await approval to update semantic token mapping and border contrast", brand: brandClaude, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeAgent, tone: status.SessionWaiting, sumZH: "等待确认浅色与纯黑分割线 Token 调整。", sumEN: "Waiting to confirm hairline divider token update.", startedAgo: 3 * time.Minute},
	{id: "collab-l3-queue", parent: "collab-wt-files", zh: "标签拖拽队列", en: "Tab drag queue", brand: brandGemini, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeCLI, tone: status.SessionRunning, queuePaused: true, sumZH: "后续排队任务已暂停，当前步骤仍在执行。", sumEN: "Queued follow-ups paused while active step finishes.", startedAgo: 9 * time.Minute},
	{id: "collab-l3-error", parent: "collab-wt-files", zh: "diff 锚点失败", en: "Diff anchor error", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionError, sumZH: "重命名文件后未能定位旧批注行号。", sumEN: "Could not resolve prior note line after rename.", updatedAgo: 2 * time.Minute},
	{id: "collab-l3-copy", parent: "collab-wt-files", zh: "路径复制", en: "Copy path", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-l3-keys", parent: "collab-wt-files", zh: "文件标签快捷键 Ctrl+W / Ctrl+Alt+C 冲突矩阵回归", en: "File tab shortcut conflict matrix regression", brand: brandOpenAI, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeExec, tone: status.SessionRunning, sumZH: "非交互式无头回归测试，逐项校验快捷键冲突矩阵。", sumEN: "Headless non-interactive suite validating shortcut conflict matrix.", startedAgo: 5 * time.Minute},
	{id: "collab-l3-empty", parent: "collab-wt-files", zh: "空态聚焦", en: "Empty focus", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-wt-tokens", zh: "design-token-audit", brand: brandGemini, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeAgent, tone: status.SessionIdle, worktree: "chore/token-audit", sumZH: "默认折叠的已订阅子 Worktree，展开后包含 4 项子任务。", sumEN: "Collapsed subscribed child worktree with 4 nested items."},
	{id: "collab-tok-oled", parent: "collab-wt-tokens", zh: "OLED 复核", en: "OLED audit", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionRunning, startedAgo: 5 * time.Minute},
	{id: "collab-tok-contrast", parent: "collab-wt-tokens", zh: "浅深纯黑三主题微徽章前景对比度采样", en: "Sample micro-badge contrast across light, dark, and OLED", brand: brandQwen, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeAgent, tone: status.SessionWaiting, startedAgo: time.Minute},
	{id: "collab-tok-ratchet", parent: "collab-wt-tokens", zh: "ratchet", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-tok-seam", parent: "collab-wt-tokens", zh: "细线对齐检查", en: "Seam alignment check", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-wt-scroll", zh: "scroll-perf", brand: brandClaude, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeCLI, tone: status.SessionRunning, worktree: "perf/scroll-virtual", startedAgo: 15 * time.Minute, defaultOpen: true},
	{id: "collab-scr-fps", parent: "collab-wt-scroll", zh: "60fps", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionRunning, startedAgo: 6 * time.Minute},
	{id: "collab-scr-mem", parent: "collab-wt-scroll", zh: "长对话万行虚拟化滚轮惯性与内存驻留基线采集", en: "10k-line virtual scroll wheel inertia and RSS baseline", brand: brandKimi, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeAgent, tone: status.SessionRunning, startedAgo: 10 * time.Minute},
	{id: "collab-scr-clip", parent: "collab-wt-scroll", zh: "裁切边界", en: "Clip bounds", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-fork-terms", zh: "统一审阅标记术语", en: "Align review terminology", brand: brandClaude, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionUnwatched, delivery: threadpanel.CollabDeliveryQueued, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionIdle, sumZH: "同模型 Fork 且当前未订阅，不展开下级。", sumEN: "Same-model fork currently unwatched; descendants stay hidden.", updatedAgo: 11 * time.Minute},
	{id: "collab-fork-leaf", parent: "collab-fork-terms", zh: "未订阅子节点", en: "Unwatched child", relation: threadpanel.CollabRelationSubagent, tone: status.SessionError, noStop: true},
	{id: "collab-cross-bench", zh: "跨模型长会话滚动与虚拟化内存回归复核", en: "Cross-model long-session scroll and virtualization relay", brand: brandKimi, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionUnwatched, delivery: threadpanel.CollabDeliveryQueued, origin: threadpanel.CollabOriginCrossModelFork, runtime: status.RuntimeCLI, tone: status.SessionRunning, sumZH: "跨模型上下文接续且当前未订阅，保持单行显示。", sumEN: "Cross-model context relay currently unwatched.", startedAgo: 8 * time.Minute},
	{id: "collab-wt-i18n", zh: "词条同步", en: "Locale sync", brand: brandQwen, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionUnwatched, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeExec, tone: status.SessionIdle, sumZH: "非交互式词条一致性同步脚本。", sumEN: "Headless locale parity sync job.", updatedAgo: 7 * time.Minute},
	{id: "collab-wt-a11y", zh: "读屏角色与焦点环语义全量核对", en: "Full screen-reader role and focus-ring audit", brand: brandOpenAI, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionWaiting, startedAgo: 13 * time.Minute},
	{id: "collab-wt-diff", zh: "diff-gutter", brand: brandClaude, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeCLI, tone: status.SessionRunning, worktree: "feat/diff-gutter", startedAgo: 16 * time.Minute, defaultOpen: true},
	{id: "collab-dif-line", parent: "collab-wt-diff", zh: "行号对齐", en: "Line gutter", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionRunning, startedAgo: 5 * time.Minute},
	{id: "collab-dif-fold", parent: "collab-wt-diff", zh: "大文件未修改上下文块默认折叠阈值测试", en: "Large diff unchanged hunk collapse threshold test", brand: brandKimi, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeExec, tone: status.SessionIdle},
	{id: "collab-dif-note", parent: "collab-wt-diff", zh: "行内批注", en: "Inline notes", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionWaiting, startedAgo: 2 * time.Minute},
	{id: "collab-dif-split", parent: "collab-wt-diff", zh: "双栏并排模式横向同步滚动校验", en: "Split-view horizontal scroll sync check", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-dif-copy", parent: "collab-wt-diff", zh: "copy", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-wt-hotkey", zh: "hotkey-matrix", brand: brandGemini, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, runtime: status.RuntimeAgent, tone: status.SessionIdle, worktree: "chore/hotkey-matrix"},
	{id: "collab-hk-mac", parent: "collab-wt-hotkey", zh: "macOS", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-hk-win", parent: "collab-wt-hotkey", zh: "Windows 快捷键映射", en: "Windows shortcut map", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionRunning, startedAgo: 4 * time.Minute},
	{id: "collab-hk-esc", parent: "collab-wt-hotkey", zh: "浮层 Escape 逐层退出顺序核验", en: "Layered Escape dismissal order check", relation: threadpanel.CollabRelationSubagent, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryImmediate, tone: status.SessionIdle},
	{id: "collab-wt-search", zh: "全局搜索高亮", en: "Global search highlight", brand: brandQwen, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionUnwatched, delivery: threadpanel.CollabDeliveryQueued, origin: threadpanel.CollabOriginFork, runtime: status.RuntimeAgent, tone: status.SessionRunning, startedAgo: 11 * time.Minute},
	{id: "collab-wt-hover", zh: "YAML 头部属性浮卡定位与视口边缘自动翻转回归", en: "YAML frontmatter hover card flip and edge clamping", brand: brandOpenAI, relation: threadpanel.CollabRelationChildSession, sub: threadpanel.CollabSubscriptionSubscribed, delivery: threadpanel.CollabDeliveryQueued, origin: threadpanel.CollabOriginCrossModelFork, runtime: status.RuntimeCLI, tone: status.SessionIdle},
}

func (p *c1PanelsState) appendChildSessions(members []threadpanel.CollabMember, currentID, locale string) []threadpanel.CollabMember {
	now := p.now
	for _, spec := range childSessionSpecs {
		parent := spec.parent
		if parent == "" {
			parent = currentID
		}
		m := threadpanel.CollabMember{
			ID:           spec.id,
			ParentID:     parent,
			Title:        collabSeedTitle(locale, spec.zh, spec.en),
			ProviderIcon: spec.brand.icon(),
			Relation:     spec.relation,
			Subscription: spec.sub,
			DeliveryMode: spec.delivery,
			Origin:       spec.origin,
			Runtime:      spec.runtime,
			Tone:         spec.tone,
			Worktree:     spec.worktree,
			QueuePaused:  spec.queuePaused,
			CanStop:      !spec.noStop,
			DefaultOpen:  spec.defaultOpen,
		}
		if spec.sumZH != "" {
			m.Summary = wbText(locale, spec.sumZH, spec.sumEN)
		}
		if spec.startedAgo > 0 {
			m.StartedAt = now.Add(-spec.startedAgo)
		}
		if spec.updatedAgo > 0 {
			m.UpdatedAt = now.Add(-spec.updatedAgo)
		}
		members = append(members, m)
	}
	return members
}

type finishedMemberSpec struct {
	id          string
	zh, en      string
	brand       collabBrand
	relation    threadpanel.CollabRelation
	runtime     status.SessionRuntimeKind
	sumZH       string
	sumEN       string
	finishedAgo time.Duration
	duration    time.Duration
}

var finishedMemberSpecs = []finishedMemberSpec{
	{id: "collab-done-visual", zh: "检查审阅标记的视觉状态", en: "Check review marker visual states", relation: threadpanel.CollabRelationSubagent, sumZH: "浅色、深色与纯黑三主题的标记对比度全部通过。", sumEN: "Marker contrast verified across Light, Dark, and OLED.", finishedAgo: 14 * time.Minute, duration: time.Minute + 20*time.Second},
	{id: "collab-done-state", zh: "审查状态保存边界", en: "Review state ownership", brand: brandQwen, relation: threadpanel.CollabRelationChildSession, runtime: status.RuntimeExec, sumZH: "无头静态边界扫描完成，零越界状态引用。", sumEN: "Headless boundary scan finished with zero state leaks.", finishedAgo: 25 * time.Minute, duration: 2 * time.Minute},
	{id: "collab-done-i18n", zh: "i18n 校验", en: "i18n check", relation: threadpanel.CollabRelationSubagent, sumZH: "中英文词条键与占位符完全对齐。", sumEN: "All bilingual locale keys and placeholders match.", finishedAgo: 38 * time.Minute, duration: 45 * time.Second},
	{id: "collab-done-split", zh: "分割线拖拽最小宽度钳制验证", en: "Splitter min-width clamp check", brand: brandOpenAI, relation: threadpanel.CollabRelationChildSession, runtime: status.RuntimeAgent, finishedAgo: 52 * time.Minute, duration: 3 * time.Minute},
	{id: "collab-done-fmt", zh: "gofmt", relation: threadpanel.CollabRelationSubagent, finishedAgo: 64 * time.Minute, duration: 12 * time.Second},
	{id: "collab-done-tree", zh: "窄窗目录树整面切换验证", en: "Narrow tree full-pane swap check", brand: brandClaude, relation: threadpanel.CollabRelationChildSession, runtime: status.RuntimeAgent, finishedAgo: 78 * time.Minute, duration: 4 * time.Minute},
	{id: "collab-done-tabs", zh: "多标签溢出下拉菜单检查", en: "Multi-tab overflow dropdown check", relation: threadpanel.CollabRelationSubagent, finishedAgo: 92 * time.Minute, duration: time.Minute + 15*time.Second},
	{id: "collab-done-docs", zh: "文档与 Skill 指南同步", en: "Docs & Skill guide sync", brand: brandGemini, relation: threadpanel.CollabRelationChildSession, runtime: status.RuntimeAgent, finishedAgo: 115 * time.Minute, duration: 3 * time.Minute},
}

func (p *c1PanelsState) appendFinishedMembers(members []threadpanel.CollabMember, currentID, locale string) []threadpanel.CollabMember {
	now := p.now
	for _, spec := range finishedMemberSpecs {
		finished := now.Add(-spec.finishedAgo)
		m := threadpanel.CollabMember{
			ID:           spec.id,
			ParentID:     currentID,
			Title:        collabSeedTitle(locale, spec.zh, spec.en),
			ProviderIcon: spec.brand.icon(),
			Relation:     spec.relation,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Runtime:      spec.runtime,
			Tone:         status.SessionIdle,
			StartedAt:    finished.Add(-spec.duration),
			FinishedAt:   finished,
			Duration:     spec.duration,
			Completed:    true,
			UpdatedAt:    finished,
		}
		if spec.relation == threadpanel.CollabRelationChildSession {
			m.Subscription = threadpanel.CollabSubscriptionSubscribed
			m.DeliveryMode = threadpanel.CollabDeliveryQueued
		}
		if spec.sumZH != "" {
			m.Summary = wbText(locale, spec.sumZH, spec.sumEN)
		}
		members = append(members, m)
	}
	return members
}
