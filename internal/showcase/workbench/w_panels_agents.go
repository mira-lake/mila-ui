package workbench

import (
	"time"

	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type activeAgentSpec struct {
	id         string
	zh, en     string
	tone       session.Tone
	sumZH      string
	sumEN      string
	startedAgo time.Duration
}

var activeAgentSpecs = []activeAgentSpec{
	{id: "collab-sub-focus", zh: "焦点回归", en: "Focus check", tone: session.Running, sumZH: "快速抽查 Tab 与 Shift+Tab 顺序。", sumEN: "Spot-checking Tab and Shift+Tab focus flow.", startedAgo: 42 * time.Second},
	{id: "collab-sub-keyboard", zh: "检查键盘与焦点顺序", en: "Check keyboard & focus order", tone: session.Waiting, sumZH: "等待确认抽屉 Escape 焦点回收方案。", sumEN: "Waiting to confirm drawer Escape focus return.", startedAgo: 2 * time.Minute},
	{id: "collab-sub-contrast", zh: "全量三主题对比度与滚动条裁剪边界抽查", en: "Audit three-theme contrast and scrollbar clipping bounds", tone: session.Running, sumZH: "核对浅色、深色与纯黑模式下的文字与微徽章对比度。", sumEN: "Checking text and micro-badge contrast across light, dark, and OLED.", startedAgo: 7 * time.Minute},
	{id: "collab-sub-vet", zh: "vet", tone: session.Idle},
	{id: "collab-sub-wasm", zh: "Wasm 体积检查", en: "Wasm size check", tone: session.Running, startedAgo: 3 * time.Minute},
	{id: "collab-sub-rtl", zh: "RTL 镜像布局与边框方向核验", en: "RTL mirrored layout & border edge check", tone: session.Idle},
	{id: "collab-sub-doc", zh: "文档示例编译", en: "Doc example build", tone: session.Running, startedAgo: 55 * time.Second},
	{id: "collab-sub-leak", zh: "依赖边界与公开导出符号扫描", en: "Dependency boundary & public export scan", tone: session.Idle},
	{id: "collab-sub-a11y", zh: "a11y", tone: session.Running, startedAgo: 90 * time.Second},
	{id: "collab-sub-fmt", zh: "fmt", tone: session.Idle},
	{id: "collab-sub-hover", zh: "悬停动作区显隐与防抖时长抽查", en: "Hover action reveal & debounce spot-check", tone: session.Running, startedAgo: 4 * time.Minute},
	{id: "collab-sub-drag", zh: "分割线拖拽回弹", en: "Splitter drag clamp", tone: session.Idle},
	{id: "collab-sub-tooltip", zh: "截断标题 Tooltip 完整文案核对", en: "Truncated title tooltip fidelity check", tone: session.Idle},
	{id: "collab-sub-scroll", zh: "滚动条自动隐藏与纯黑对比度采样", en: "Scrollbar auto-hide and OLED contrast sample", tone: session.Waiting, startedAgo: 6 * time.Minute},
	{id: "collab-sub-memory", zh: "资源释放检查", en: "Close lifecycle check", tone: session.Running, startedAgo: 3 * time.Minute},
	{id: "collab-sub-focus-trap", zh: "对话框关闭后焦点归位与读屏播报回归", en: "Dialog focus return and screen-reader announcement check", tone: session.Idle},
	{id: "collab-sub-i18n", zh: "中英切换", en: "Locale switch", tone: session.Idle},
	{id: "collab-sub-snapshot", zh: "原生展厅三主题像素基线回归抽样", en: "Native gallery three-theme pixel baseline sample", tone: session.Running, startedAgo: 8 * time.Minute},
}

func (p *c1PanelsState) appendActiveAgents(members []threadpanel.CollabMember, currentID, locale string) []threadpanel.CollabMember {
	now := p.now
	for _, spec := range activeAgentSpecs {
		m := threadpanel.CollabMember{
			ID:           spec.id,
			ParentID:     currentID,
			Title:        collabSeedTitle(locale, spec.zh, spec.en),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         spec.tone,
			CanStop:      true,
		}
		if spec.sumZH != "" {
			m.Summary = wbText(locale, spec.sumZH, spec.sumEN)
		}
		if spec.startedAgo > 0 {
			m.StartedAt = now.Add(-spec.startedAgo)
		}
		members = append(members, m)
	}
	return members
}
