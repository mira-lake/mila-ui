package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	planOpen    bool
	collabOpen  bool
	contextOpen bool
	contextCats bool
	envOpen     bool
}

func (s *b2SessionState) ensureInitialized() {
	if s.initialized {
		return
	}
	s.initialized = true
	// Static/telemetry cards and Execution plan default folded; Collaboration defaults open.
	s.envOpen = false
	s.contextOpen = false
	s.contextCats = true
	s.collabOpen = true
	s.planOpen = false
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
		machine = "usw1"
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
		Panel:            wbText(locale, "辅助面板", "Companion panel"),
		CollapseTooltip:  wbText(locale, "收起辅助面板（右键配置）", "Collapse companion panel (right-click to configure)"),
		ExpandTooltip:    wbText(locale, "展开辅助面板（右键配置）", "Expand companion panel (right-click to configure)"),
		PeekTooltip:      wbText(locale, "浮层查看辅助面板（右键配置）", "Peek companion panel overlay (right-click to configure)"),
		SettingsTitle:    wbText(locale, "辅助面板配置", "Companion panel settings"),
		CardsHeading:     wbText(locale, "辅助面板卡片", "Companion cards"),
		DragHint:         wbText(locale, "拖拽排序", "Drag to reorder"),
		OrderListLabel:   wbText(locale, "辅助面板卡片顺序", "Companion card order"),
		GlobalDisable:    wbText(locale, "全局关闭辅助面板", "Disable docked panel globally"),
		AllHiddenMessage: wbText(locale, "已隐藏全部卡片，右键右上角图标可重新勾选。", "All cards hidden. Right-click the top-right button to enable."),
	}
}

func sessionB2CompanionCards(state *sessionViewState, data b2Data, locale string, reduced bool) []threadpanel.CompanionCard {
	return []threadpanel.CompanionCard{
		{
			ID:    b2CardEnvID,
			Title: wbText(locale, "执行环境", "Environment"),
			Icon:  icons.Monitor(),
			Render: func(c *ui.Context) {
				c.Key("b2-card-env")
				threadpanel.EnvironmentCard(c, &state.b2.envOpen, threadpanel.EnvironmentCardOptions{
					Environment: data.Environment,
					Node:        data.Machine,
					Branch:      data.Branch,
					Model:       state.exec.activeModelShortLabel(),
					Directory:   data.Directory,
					Labels: threadpanel.EnvironmentCardLabels{
						Title:       wbText(locale, "执行环境", "Environment"),
						Environment: wbText(locale, "环境", "Env"),
						Node:        wbText(locale, "节点", "Node"),
						Branch:      wbText(locale, "分支", "Branch"),
						Model:       wbText(locale, "模型", "Model"),
						Directory:   wbText(locale, "目录", "Dir"),
					},
				})
			},
		},
		{
			ID:    b2CardContextID,
			Title: wbText(locale, "上下文与会话统计", "Context & stats"),
			Icon:  icons.CircleDot(),
			Render: func(c *ui.Context) {
				renderB2ContextCard(c, state, locale, reduced)
			},
		},
		{
			ID:    b2CardCollabID,
			Title: wbText(locale, "协作", "Collaboration"),
			Icon:  icons.Users(),
			Render: func(c *ui.Context) {
				activeCount := len(data.ActiveWorkers)
				allSettled := ""
				if data.TotalWorkers > 0 {
					allSettled = wbText(locale,
						fmt.Sprintf("已全部静默（累计 %d 个关联子任务）", data.TotalWorkers),
						fmt.Sprintf("All settled (%d total related workers)", data.TotalWorkers))
				}
				c.Key("b2-card-collab")
				threadpanel.CompanionCollabCard(c, &state.b2.collabOpen, threadpanel.CompanionCollabCardOptions{
					Workers:      data.ActiveWorkers,
					TotalWorkers: data.TotalWorkers,
					OnOpenPanel:  data.OnOpenCollab,
					ReduceMotion: reduced,
					Labels: threadpanel.CompanionCollabCardLabels{
						Title:       wbText(locale, "协作", "Collaboration"),
						OpenPanel:   wbText(locale, "在右侧打开协作面板", "Open collaboration panel"),
						ActiveCount: wbText(locale, fmt.Sprintf("%d 活跃", activeCount), fmt.Sprintf("%d active", activeCount)),
						Empty:       wbText(locale, "暂无运行中子任务", "No active workers"),
						AllSettled:  allSettled,
					},
				})
			},
		},
		{
			ID:            b2CardPlanID,
			Title:         wbText(locale, "执行计划", "Execution plan"),
			Icon:          icons.ListTodo(),
			DefaultHidden: true,
			Render: func(c *ui.Context) {
				renderB2PlanCard(c, state, data, locale, reduced)
			},
		},
	}
}

func renderB2PlanCard(c *ui.Context, state *sessionViewState, data b2Data, locale string, reduced bool) {
	tok := theme.TokensOf(c)
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	done, active := 0, 0
	for _, item := range data.PlanItems {
		switch item.Status {
		case checklist.TodoCompleted:
			done++
		case checklist.TodoInProgress:
			active++
		}
	}
	total := len(data.PlanItems)
	c.Key("b2-card-plan")
	card.ExpandableCard(c, &state.b2.planOpen, card.ExpandableCardOptions{
		Title: wbText(locale, "执行计划", "Execution plan"),
		Leading: func() {
			progressring.Ring(c, progressring.Options{
				Total:      total,
				Completed:  done,
				InProgress: active,
				Size:       progressring.Medium,
				Center:     fmt.Sprint(done),
			})
		},
		Summary: func() {
			ui.Text(c, fmt.Sprintf("%d / %d", done, total)).
				FontSize(captionSize).FontFeatures("tnum").SingleLine()
		},
	}, func() {
		if total == 0 {
			ui.Text(c, wbText(locale, "当前会话暂无执行计划", "No active plan")).
				FontSize(captionSize).TextColor(mutedInk)
			return
		}
		c.Key("b2-plan-list")
		checklist.TodoList(c, checklist.TodoOptions{
			Title:        wbText(locale, "执行计划", "Execution plan"),
			Items:        data.PlanItems,
			ReduceMotion: reduced,
		})
	})
}

func renderB2ContextCard(c *ui.Context, state *sessionViewState, locale string, reduced bool) {
	if state.context == nil {
		return
	}
	snap := state.context.Snapshot()
	reserve := meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
	activeModel := state.exec.activeModelShortLabel()
	c.Key("b2-card-context")
	meter.ContextWindow(c, snap, meter.ContextWindowOptions{
		Usage: meter.ContextUsageOptions{
			Expanded: &state.b2.contextOpen,
			Buffer:   &reserve,
		},
		CategoriesExpanded: &state.b2.contextCats,
		Model:              activeModel,
		ModelIcon:          state.exec.activeModelIcon(),
		ReserveLabel:       wbText(locale, "预留输出", "Reserve"),
		Threshold:          0.8,
		Compaction:         state.compaction,
		ReduceMotion:       reduced,
		OnCompact: func() {
			state.startCompaction(c, locale)
		},
	})
}
