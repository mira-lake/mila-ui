package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
)

func isDynamicSidebarTopic(topic string) bool {
	switch topic {
	case ifaceTopicJump, ifaceTopicWorktreePeek, ifaceTopicReveal, ifaceTopicDragCollapse:
		return true
	default:
		return false
	}
}

func (st *settingsInterfaceState) triggerSidebarDemo(topic string, reduced bool) {
	st.sidebarTopic.Set(topic)
	if topic == ifaceTopicReveal {
		st.sidebarRevealSeq.Update(func(seq uint64) uint64 { return seq + 1 })
	}
	st.sidebarDemo.play(reduced)
}

func (s *State) renderInterfaceSidebarTab(locale string, useSidePane bool, leftBg style.Color, reduced bool) {
	st := &s.settings.iface
	hidden := ui.NewMemo(func() bool {
		s.observeWorkspace()
		return s.nav.prefs.HideWorktrees
	})
	if useSidePane {
		ui.Watch(func() bool { s.observeWorkspace(); return s.settings.stageClosed }, func(closed, _ bool) {
			if closed {
				st.sidebarDemo.stop()
			}
		})
	}
	preview := func(topic string) {
		if isDynamicSidebarTopic(topic) && !(useSidePane && s.settings.stageClosed) {
			st.triggerSidebarDemo(topic, reduced)
		} else {
			st.sidebarDemo.stop()
			st.sidebarTopic.Set(topic)
		}
	}
	row := func(sc *settings.Scope, topic string, sw settingsSwitch) {
		change := sw.change
		sw.change = func(on bool) {
			change(on)
			preview(topic)
			if topic != ifaceTopicJump && topic != ifaceTopicWorktreePeek && topic != ifaceTopicDragCollapse {
				s.nav.notifyPrefsChange()
			}
		}
		el := s.preferenceSwitch(sc, reduced, sw)
		selectTopic := func(active bool) {
			if active && st.sidebarTopic.Peek() != topic {
				preview(topic)
			}
		}
		el.OnHover(selectTopic)
		ui.Watch(el.FocusWithin, func(focused, _ bool) { selectTopic(focused) })
	}
	renderControls := func() {
		settings.Section(settings.SectionOptions{Title: wbText(locale, "Worktree 与层级", "Worktree & Hierarchy"), Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
			row(sc, ifaceTopicWorktrees, settingsSwitch{
				key: "worktrees", title: wbText(locale, "显示 Worktree 层级", "Show Worktree hierarchy"),
				description: wbText(locale, "在项目与会话之间展开 3 层 Worktree 结构；关闭后折叠为扁平 2 层列表。", "Render 3-level Git Worktree rows under projects; turn off for a flat 2-level list."),
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.HideWorktrees },
				change:      func(on bool) { s.nav.prefs.HideWorktrees = !on },
			})
			row(sc, ifaceTopicNodes, settingsSwitch{
				key: "nodes", title: wbText(locale, "显示节点短标", "Show node short labels"),
				description: wbText(locale, "在 Worktree 行前置固定宽度节点名（如 usw1 / L-PC），多节点并行时一眼区分落点。", "Display a fixed-width host short name before each Worktree branch."),
				disabled:    hidden.Get,
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.HideWorktreeNodes },
				change:      func(on bool) { s.nav.prefs.HideWorktreeNodes = !on },
			})
			row(sc, ifaceTopicGuides, settingsSwitch{
				key: "guides", title: wbText(locale, "显示层级引导线", "Show hierarchy guide lines"),
				description: wbText(locale, "在展开的 Worktree 下方绘制细竖线，明确会话归属关系。", "Draw a quiet vertical hairline linking each expanded Worktree to its sessions."),
				disabled:    hidden.Get,
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.HideWorktreeGuides },
				change:      func(on bool) { s.nav.prefs.HideWorktreeGuides = !on },
			})
		}).Key("sec-sidebar-hierarchy")
		settings.Section(settings.SectionOptions{Title: wbText(locale, "行内信息密度", "Row Information Density"), Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
			row(sc, ifaceTopicWorkers, settingsSwitch{
				key: "workers", title: wbText(locale, "后台任务徽标", "Background worker badges"),
				description: wbText(locale, "在会话与 Worktree 行尾显示活跃后台任务数量徽标。", "Show active background worker counts on session and Worktree rows."),
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.HideWorkerBadges },
				change:      func(on bool) { s.nav.prefs.HideWorkerBadges = !on },
			})
			row(sc, ifaceTopicRuntimeTag, settingsSwitch{
				key: "runtime", title: wbText(locale, "运行形态标签", "Runtime kind tags"),
				description: wbText(locale, "悬停会话行时显示 Agent / CLI 运行形态标签，方便区分交互模式。", "Reveal Agent or CLI runtime tags when hovering or focusing session rows."),
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.HideRuntimeTag },
				change:      func(on bool) { s.nav.prefs.HideRuntimeTag = !on },
			})
			row(sc, ifaceTopicHoverCard, settingsSwitch{
				key: "hovercard", title: wbText(locale, "慢速悬浮详情卡", "Slow hover detail cards"),
				description: wbText(locale, "鼠标停留片刻后展示 Worktree 分支同步、未提交改动或会话运行摘要。", "Open rich Worktree and session summary cards after a brief hover pause."),
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.DisableHoverCard },
				change:      func(on bool) { s.nav.prefs.DisableHoverCard = !on },
			})
			row(sc, ifaceTopicReveal, settingsSwitch{
				key: "reveal", title: wbText(locale, "跳转定位闪光", "Reveal sweep highlight"),
				description: wbText(locale, "从命令面板或快捷键跳转会话时，在目标行播放一次柔和定位扫光。", "Play a one-shot highlight sweep when jumping to a session from search or shortcuts."),
				defaultOn:   true,
				read:        func() bool { return !s.nav.prefs.DisableReveal },
				change:      func(on bool) { s.nav.prefs.DisableReveal = !on },
			})
		}).Key("sec-sidebar-density")
		settings.Section(settings.SectionOptions{Title: wbText(locale, "快捷透视与手势", "Spotlight & Gestures"), Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
			row(sc, ifaceTopicJump, settingsSwitch{
				key: "jump", title: wbText(locale, "按住 Alt 快速跳转 (1–9)", "Hold Alt for 1–9 quick jump"),
				description: wbText(locale, "按住 Alt 淡化竞争徽标并在行尾浮现 1–9 键帽，直达前 9 个会话。", "Hold Alt to dim badges and reveal 1–9 keycaps for instant session switching."),
				label:       wbText(locale, "按住 Alt 快速跳转", "Hold Alt quick jump"),
				defaultOn:   true,
				read:        func() bool { return !s.uiPrefs.sidebarJumpDisabled },
				change:      func(on bool) { s.uiPrefs.sidebarJumpDisabled = !on },
			})
			row(sc, ifaceTopicWorktreePeek, settingsSwitch{
				key: "peek", title: wbText(locale, "按住 Alt+Shift 透视 Worktree", "Hold Alt+Shift for Worktree peek"),
				description: wbText(locale, "按住组合键时在 Worktree 行聚合显示终端、任务与状态摘要，同时淡化子会话。", "Hold Alt+Shift to surface folded Worktree activity rollups while dimming sessions."),
				label:       wbText(locale, "按住 Alt+Shift 透视 Worktree", "Hold Alt+Shift Worktree peek"),
				disabled:    hidden.Get,
				defaultOn:   true,
				read:        func() bool { return !s.uiPrefs.sidebarWorktreePeekDisabled },
				change:      func(on bool) { s.uiPrefs.sidebarWorktreePeekDisabled = !on },
			})
			row(sc, ifaceTopicDragCollapse, settingsSwitch{
				key: "drag-collapse", title: wbText(locale, "边缘拖拉折叠侧栏", "Drag divider past min width to collapse"),
				description: wbText(locale, "开启后将侧栏分隔线拖窄超过最小宽度并松手即自动收起；关闭时紧贴最小宽度停止。", "Release a dragged sidebar divider past its minimum width to snap it closed."),
				label:       wbText(locale, "边缘拖拉折叠侧栏", "Drag past min width to collapse"),
				read:        func() bool { return s.dragCollapse },
				change:      func(on bool) { s.dragCollapse = on },
			})
		}).Key("sec-sidebar-gestures")
	}
	// Wide screens host the draggable live preview stage inside the dedicated C
	// pane; SubNavStyleCard owns scrolling so the scrollbar stays flush on the
	// card edge and short viewports hug content cleanly. Narrow viewports fold
	// the preview into a top PinnedStage inside B.
	if useSidePane {
		ui.Column().Key("iface-sidebar-controls-col").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(renderControls)
		return
	}

	ui.Column().Key("iface-sidebar-narrow-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Shrink(1)).Children(func() {
		settings.PinnedStage(st.sidebarPinned, settings.PinnedStageOptions{
			Title:        wbText(locale, "实时演示 · 侧栏与 Worktree", "Live Preview · Sidebar & Worktree"),
			FillHeight:   true,
			ReduceMotion: reduced,
			Scroll:       st.cardScroll,
			HeaderExtra: func() {
				button.Button(wbText(locale, "重播", "Replay"), button.Options{
					Icon: icons.Play(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					},
				}).Key("narrow-replay-btn").OnClick(func() {
					st.triggerSidebarDemo(st.sidebarTopic.Peek(), reduced)
				})
			},
		}, func() {
			s.renderSidebarStageContent(locale, leftBg, reduced, true)
		}, func() {
			ui.Column().Key("iface-sidebar-narrow-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(renderControls)
		}).Key("iface-sidebar-pinned")
	})
}

func sidebarTopicCopy(locale, topic string) (title, caption string) {
	switch topic {
	case ifaceTopicNodes:
		return wbText(locale, "节点短标", "Node short labels"),
			wbText(locale, "Worktree 行左侧的固定窄列标识所在主机（usw1 / L-PC）。", "Fixed-width host column before each branch identifies where the Worktree lives.")
	case ifaceTopicGuides:
		return wbText(locale, "层级引导线", "Hierarchy guides"),
			wbText(locale, "展开 Worktree 时用极细竖线串联下属会话，层级关系更稳。", "Subtle vertical hairlines connect expanded Worktrees to their child sessions.")
	case ifaceTopicWorkers:
		return wbText(locale, "后台任务徽标", "Worker badges"),
			wbText(locale, "行尾紫色计数实时反映该会话正在运行的子 Agent 数量。", "Trailing count badges surface active background workers per session.")
	case ifaceTopicRuntimeTag:
		return wbText(locale, "运行形态标签", "Runtime tags"),
			wbText(locale, "悬停或切换会话时浮现 Agent / CLI 标签；此处直接常驻展示效果。", "Shows Agent vs CLI tags on hover; previewed continuously here so you can compare.")
	case ifaceTopicHoverCard:
		return wbText(locale, "慢速悬浮详情卡", "Hover detail cards"),
			wbText(locale, "停留片刻后在右侧弹出同步状态、未提交改动与目录摘要。", "Reveals ahead/behind sync state, uncommitted changes, and path after a hover pause.")
	case ifaceTopicReveal:
		return wbText(locale, "跳转定位闪光", "Reveal sweep"),
			wbText(locale, "点击「重播」观察目标会话行的一次性柔和定位扫光。", "Click Replay to watch the one-shot highlight sweep across the targeted session row.")
	case ifaceTopicJump:
		return wbText(locale, "按住 Alt 快速跳转", "Hold Alt quick jump"),
			wbText(locale, "演示中按住 Alt：竞争徽标自动退暗，行尾浮现 1–4 数字键帽。", "Simulating held Alt: competing badges dim while 1–4 jump keycaps appear.")
	case ifaceTopicWorktreePeek:
		return wbText(locale, "按住 Alt+Shift 透视", "Hold Alt+Shift peek"),
			wbText(locale, "演示中按住 Alt+Shift：Worktree 行直接汇总终端与任务读数，子会话退暗。", "Simulating Alt+Shift: Worktree rows surface folded rollups while child rows dim.")
	case ifaceTopicDragCollapse:
		return wbText(locale, "边缘拖拉折叠", "Drag-to-collapse edge"),
			wbText(locale, "演示将左侧栏拖窄越过 220 DIP 阈值时，开启折叠与最小宽度限位的差异。", "Demonstrates snapping closed vs clamping at 220 DIP when dragging past the minimum width.")
	default:
		return wbText(locale, "Worktree 层级", "Worktree hierarchy"),
			wbText(locale, "切换左侧开关即可实时对照 3 层 Worktree 与 2 层扁平列表的密度变化。", "Toggle on the left to compare 3-level Git Worktrees vs a flat 2-level list live.")
	}
}
