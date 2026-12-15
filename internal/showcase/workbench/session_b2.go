package workbench

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	b2CardEnvID     = "env"
	b2CardContextID = "context"
	b2CardCollabID  = "collab"
	b2CardPlanID    = "plan"
)

// b2SessionState holds per-session disclosure state for the four B2 cards.
// Overlay, config popover, scroll, and anchor state live inside
// threadpanel.SessionCanvasState.Companion.
type b2SessionState struct {
	initialized bool
	planOpen    *ui.Signal[bool]
	collabOpen  *ui.Signal[bool]
	envOpen     *ui.Signal[bool]
}

func (s *b2SessionState) ensureInitialized() {
	if s.initialized {
		return
	}
	s.initialized = true
	// Static/telemetry cards and Execution plan default folded; Collaboration defaults open.
	s.envOpen = ui.NewSignal(false)
	s.collabOpen = ui.NewSignal(true)
	s.planOpen = ui.NewSignal(false)
}

// b2ContextMeta carries resolved session/worktree identity from B1 into B2.
type b2ContextMeta struct {
	projectLabel     string
	branch           string
	node             string
	directory        string
	hasWorktree      bool
	hasActiveWorkers bool
}

// b2Data supplies host-owned facts rendered inside the four B2 cards.
type b2Data struct {
	PlanItems     []checklist.TodoItem
	ActiveWorkers []threadpanel.WorkerItem
	TotalWorkers  int
	Environment   string
	Machine       string
	Directory     string
	Branch        string
	OnOpenCollab  func()
}

func defaultSessionB2Data(locale string, meta b2ContextMeta, onOpenCollab func()) b2Data {
	env := wbText(locale, "本地", "Local")
	if meta.hasWorktree {
		env = "Worktree"
	}
	machine := meta.node
	if machine == "" && meta.hasWorktree {
		machine = "node-west"
	}
	dir := meta.directory
	if dir == "" && meta.projectLabel != "" {
		dir = "~/workspaces/" + meta.projectLabel
	}
	var activeWorkers []threadpanel.WorkerItem
	if meta.hasActiveWorkers {
		layoutWorktree := ""
		if meta.hasWorktree {
			layoutWorktree = meta.branch
		}
		activeWorkers = []threadpanel.WorkerItem{
			{
				ID:           "w-layout",
				Title:        wbText(locale, "布局宽窄断点巡检", "Layout breakpoint check"),
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryQueued,
				Runtime:      status.RuntimeAgent,
				Worktree:     layoutWorktree,
				Tone:         status.SessionRunning,
				Duration:     "1m 12s",
				Summary:      wbText(locale, "核查宽窄断点切换与伴随浮卡边界。", "Verifying wide/narrow breakpoints and floating card bounds."),
				UpdatedText:  wbText(locale, "开始 · 1m", "Started · 1m"),
			},
			{
				ID:           "w-tests",
				Title:        wbText(locale, "单轨单测与架构门禁", "Quick tests & architecture gates"),
				ProviderIcon: brands.Claude(),
				Relation:     threadpanel.CollabRelationSubagent,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				DeliveryMode: threadpanel.CollabDeliveryImmediate,
				Tone:         status.SessionWaiting,
				Duration:     "38s",
				Summary:      wbText(locale, "等待确认接口约束门禁更新。", "Waiting to confirm contract gate update."),
				UpdatedText:  wbText(locale, "开始 · 刚刚", "Started · now"),
			},
		}
	}
	return b2Data{
		PlanItems: []checklist.TodoItem{
			{ID: "shell", Title: wbText(locale, "对齐多栏顶底栏高度", "Align top and bottom chrome"), Status: checklist.TodoCompleted},
			{ID: "composer", Title: wbText(locale, "接入完整对话输入框", "Wire full-featured composer"), Status: checklist.TodoCompleted},
			{ID: "b2", Title: wbText(locale, "装配双态辅助面板卡片", "Assemble dual-mode companion cards"), ActiveTitle: wbText(locale, "正在装配双态辅助面板卡片", "Assembling dual-mode companion cards"), Status: checklist.TodoInProgress},
			{ID: "verify", Title: wbText(locale, "核对亮/暗/纯黑三外观样式", "Verify Light, Dark & OLED visuals"), Status: checklist.TodoPending},
		},
		ActiveWorkers: activeWorkers,
		TotalWorkers:  6,
		Environment:   env,
		Machine:       machine,
		Directory:     dir,
		Branch:        meta.branch,
		OnOpenCollab:  onOpenCollab,
	}
}

func sessionB2CompanionLabels(locale string) threadpanel.CompanionLabels {
	return threadpanel.CompanionLabels{
		Panel:            wbProp(locale, "辅助面板", "Companion panel"),
		CollapseTooltip:  wbProp(locale, "收起辅助面板", "Collapse companion panel"),
		ExpandTooltip:    wbProp(locale, "展开辅助面板", "Expand companion panel"),
		PeekTooltip:      wbProp(locale, "浮层查看辅助面板", "Open companion panel overlay"),
		SettingsTitle:    wbProp(locale, "辅助面板配置", "Companion panel settings"),
		CardsHeading:     wbProp(locale, "辅助面板卡片", "Companion cards"),
		DragHint:         wbProp(locale, "拖拽排序", "Drag to reorder"),
		OrderListLabel:   wbProp(locale, "辅助面板卡片顺序", "Companion card order"),
		GlobalDisable:    wbProp(locale, "全局关闭辅助面板", "Disable docked panel globally"),
		AllHiddenMessage: wbProp(locale, "已隐藏全部卡片，点击右上角设置图标可重新勾选。", "All cards hidden. Click the top-right settings button to enable."),
	}
}

func sessionCachePolicyLabels(locale string) threadpanel.CachePolicyLabels {
	return threadpanel.CachePolicyLabels{
		Control:           wbProp(locale, "缓存策略", "Cache policy"),
		EnableAutoCompact: wbProp(locale, "开启自动压缩", "Enable auto compact"),
		EnableKeepWarm:    wbProp(locale, "开启定时保活", "Enable keep warm"),
		ToggleOffTooltip:  wbProp(locale, "关闭缓存策略", "Disable cache policy"),
		MenuTooltip:       wbProp(locale, "选择缓存策略", "Choose cache policy"),
		AutoCompact:       wbProp(locale, "自动压缩", "Auto compact"),
		KeepWarm:          wbProp(locale, "定时保活", "Keep warm"),
	}
}

func sessionB2CompanionCards(state *sessionViewState, data b2Data, locale string, reduced bool) []threadpanel.CompanionCard {
	return []threadpanel.CompanionCard{
		{
			ID:    b2CardEnvID,
			Title: wbText(locale, "执行环境", "Environment"),
			Icon:  icons.Monitor(),
			Render: func() {
				threadpanel.EnvironmentCard(state.b2.envOpen, threadpanel.EnvironmentCardOptions{
					Environment: prop.Str(data.Environment),
					Node:        prop.Str(data.Machine),
					Branch:      prop.Str(data.Branch),
					Model:       state.modelLabel,
					Directory:   prop.Str(data.Directory),
					Labels: threadpanel.EnvironmentCardLabels{
						Title:       wbProp(locale, "执行环境", "Environment"),
						Environment: wbProp(locale, "环境", "Env"),
						Node:        wbProp(locale, "节点", "Node"),
						Branch:      wbProp(locale, "分支", "Branch"),
						Model:       wbProp(locale, "模型", "Model"),
						Directory:   wbProp(locale, "目录", "Dir"),
					},
				}).Key("b2-card-env")
			},
		},
		{
			ID:    b2CardContextID,
			Title: wbText(locale, "上下文与会话统计", "Context & stats"),
			Icon:  icons.CircleDot(),
			Render: func() {
				renderB2ContextCard(state, locale, reduced)
			},
		},
		{
			ID:    b2CardCollabID,
			Title: wbText(locale, "协作", "Collaboration"),
			Icon:  icons.Users(),
			Render: func() {
				activeCount := len(data.ActiveWorkers)
				allSettled := ""
				if data.TotalWorkers > 0 {
					allSettled = wbText(locale,
						fmt.Sprintf("已全部静默（累计 %d 个关联子任务）", data.TotalWorkers),
						fmt.Sprintf("All settled (%d total related workers)", data.TotalWorkers))
				}
				wbWithReduced(reduced, func() {
					threadpanel.CompanionCollabCard(state.b2.collabOpen, data.ActiveWorkers, threadpanel.CompanionCollabCardOptions{
						TotalWorkers: func() int { return data.TotalWorkers },
						OnOpenPanel:  data.OnOpenCollab,
						Labels: threadpanel.CompanionCollabCardLabels{
							Title:       wbProp(locale, "协作", "Collaboration"),
							OpenPanel:   wbProp(locale, "在右侧打开协作面板", "Open collaboration panel"),
							ActiveCount: wbProp(locale, fmt.Sprintf("%d 活跃", activeCount), fmt.Sprintf("%d active", activeCount)),
							Empty:       wbProp(locale, "暂无运行中子任务", "No active workers"),
							AllSettled:  prop.Str(allSettled),
						},
					}).Key("b2-card-collab")
				}, style.Width(style.Fill), style.MinWidth(0))
			},
		},
		{
			ID:            b2CardPlanID,
			Title:         wbText(locale, "执行计划", "Execution plan"),
			Icon:          icons.ListTodo(),
			DefaultHidden: true,
			Render: func() {
				renderB2PlanCard(state, data, locale, reduced)
			},
		},
	}
}

func renderB2PlanCard(state *sessionViewState, data b2Data, locale string, reduced bool) {
	wbWithReduced(reduced, func() {
		threadpanel.CompanionPlanCard(state.b2.planOpen, data.PlanItems, threadpanel.CompanionPlanCardOptions{
			Labels: threadpanel.CompanionPlanCardLabels{
				Title: wbProp(locale, "执行计划", "Execution plan"),
				Empty: wbProp(locale, "当前会话暂无执行计划", "No active plan"),
			},
		}).Key("b2-card-plan")
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderB2ContextCard(state *sessionViewState, locale string, reduced bool) {
	if state.context == nil {
		return
	}
	ui.Watch(state.executionRevision.Get, func(_, _ uint64) {
		snap := ui.Untrack(func() meter.ContextSnapshot { return state.context.Snapshot() })
		model := state.exec.activeModelShortLabel()
		icon := state.exec.activeModelIcon()
		if snap.Model != model || snap.ModelIcon != icon {
			snap.Model = model
			snap.ModelIcon = icon
			state.context.Update(snap.Ref, snap)
		}
	})
	wbWithReduced(reduced, func() {
		meter.ContextWindow(state.context, meter.ContextWindowOptions{
			ReserveLabel: wbProp(locale, "预留输出", "Reserve"),
			OnCompact: func() {
				state.startCompaction(locale)
			},
		}).Key("b2-card-context")
	}, style.Width(style.Fill), style.MinWidth(0))
}
