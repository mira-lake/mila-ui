package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
	"github.com/mira-lake/mila-ui/ui/working"
)

func (s *State) renderInterfaceConversationTab(locale string, reduced bool) {
	st := &s.settings.iface
	policy := ui.NewMemo(func() string {
		s.observeWorkspace()
		return string(s.uiPrefs.defaultCachePolicy)
	})
	setPolicy := func(next threadpanel.CachePolicyMode) {
		s.uiPrefs.defaultCachePolicy = next
		s.workspaceChanged()
	}
	stageStatus := func() string {
		s.observeWorkspace()
		stageStatus := wbText(locale, "完整状态条", "Standard bar")
		if s.uiPrefs.workingMinimal {
			stageStatus = wbText(locale, "极简纯文本", "Minimal bar")
		}
		if s.hideSessionEnvFooter {
			stageStatus += " · " + wbText(locale, "环境条隐藏", "Env bar hidden")
		}

		return stageStatus
	}
	// Shape-adaptive Top Stage: wide horizontal WorkingBar + Composer + EnvFooter
	// span the full reading column instead of being cramped into a narrow right pane.
	ui.Column().Key("iface-conv-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Shrink(1)).Children(func() {
		settings.PinnedStage(st.convPinned, settings.PinnedStageOptions{
			Title:      wbProp(locale, "实时演示 · 顶部宽舞台（WorkingBar + 输入框 + 环境条）", "Live Preview · Wide Top Stage (WorkingBar + Composer + Env Bar)"),
			Status:     stageStatus,
			FillHeight: true,
			Scroll:     st.convScroll,
			HeaderExtra: func() {
				wbWithReduced(reduced, func() {
					threadpanel.CachePolicyControl(&st.convDemoCacheUI, threadpanel.CachePolicyOptions{
						Mode:     func() threadpanel.CachePolicyMode { return threadpanel.CachePolicyMode(policy.Get()) },
						Labels:   sessionCachePolicyLabels(locale),
						OnChange: setPolicy,
					}).Key("conv-demo-cache-ctrl")
				})
				button.Button(wbText(locale, "模拟运行态", "Simulate run"), button.Options{
					Icon: icons.Play,
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Mini,
					},
				}).Key("conv-demo-pulse-btn").OnClick(func() {
					st.convDemo.play(reduced)
				})
			},
		}, func() {
			s.renderSettingsConversationPreview(locale, reduced)
		}, func() {
			settings.Section(settings.SectionOptions{Title: wbProp(locale, "顶部状态条 (WorkingBar)", "Top Status Bar (WorkingBar)"), Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "wb-minimal", title: wbText(locale, "极简纯文本模式", "Minimal status bar"),
					description: wbText(locale, "去除顶肩卡片外框、耗时/速度读数与右侧小控件，仅保留单行状态文本。", "Replace the docked shoulder tray and inline metrics with a single frameless status line."),
					read:        func() bool { return s.uiPrefs.workingMinimal },
					change:      func(on bool) { s.uiPrefs.workingMinimal = on },
				})
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "wb-hide-act", title: wbText(locale, "隐藏左侧活动标记", "Hide leading activity mark"),
					description: wbText(locale, "省略状态条最左侧的动画圆点或星环，呈现纯文字执行状态。", "Omit the leading decorative activity glyph for plain-text execution status."),
					read:        func() bool { return s.uiPrefs.workingHideActivity },
					change:      func(on bool) { s.uiPrefs.workingHideActivity = on },
				})
			}).Key("sec-conv-workingbar")
			settings.Section(settings.SectionOptions{Title: wbProp(locale, "输入框与底部环境条", "Composer & Environment Bar"), Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "env-footer", title: wbText(locale, "显示底部环境状态栏", "Show bottom environment bar"),
					description: wbText(locale, "在输入框下方显示当前节点、项目与 Git 分支信息，避免跨节点操作误判。", "Display active host node, project, and Git branch directly beneath the composer."),
					defaultOn:   true,
					read:        func() bool { return !s.hideSessionEnvFooter },
					change:      func(on bool) { s.hideSessionEnvFooter = !on },
				})
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "plan-tint", title: wbText(locale, "Plan 模式输入框染色", "Tint composer in Plan mode"),
					description: wbText(locale, "进入 Plan 模式时为输入框叠加柔和绿意边框与底色，开启后上方舞台会切入 Plan 态演示。", "Apply a subtle green surface wash and border while Plan mode is active."),
					read:        func() bool { return s.uiPrefs.composerPlanTint },
					change: func(on bool) {
						s.uiPrefs.composerPlanTint = on
						st.convDemoComposer.PlanMode = on
						st.convDemoComposer.Refresh()
					},
				})
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "usage-border", title: wbText(locale, "输入框额度进度外框", "Ambient quota usage border"),
					description: wbText(locale, "沿输入框外框低干扰描绘当前模型供应商的 5 小时剩余额度。", "Trace remaining 5-hour provider quota subtly along the composer card perimeter."),
					defaultOn:   true,
					read:        func() bool { return !s.uiPrefs.composerHideUsageBorder },
					change:      func(on bool) { s.uiPrefs.composerHideUsageBorder = !on },
				})
			}).Key("sec-conv-composer")
			// Section 3: Default Session Automation
			settings.Section(settings.SectionOptions{
				Title:   wbProp(locale, "会话默认自动化", "Default Session Automation"),
				Surface: settings.SurfaceFlat,
			}, func(sc *settings.Scope) {
				policyVal := settingsControl(func() string {
					if policy.Get() == string(threadpanel.CachePolicyOff) {
						return "off"
					}
					return policy.Get()
				})
				sc.Row(settings.RowOptions{
					Title:       wbProp(locale, "新会话默认缓存策略", "Default session cache policy"),
					Description: wbProp(locale, "控制右上角缓存策略控件的初始状态；单个会话仍可随时单独切换。", "Sets the initial cache policy for new sessions; individual sessions can override it anytime."),
					Modified:    func() bool { return policy.Get() != string(threadpanel.CachePolicyOff) },
				}, func() {
					wbWithReduced(reduced, func() {
						segmented.Segmented(policyVal, []segmented.SegmentOption{
							{ID: "off", Label: wbText(locale, "关闭", "Off")},
							{ID: string(threadpanel.CachePolicyAutoCompact), Label: wbText(locale, "自动压缩", "Auto compact")},
							{ID: string(threadpanel.CachePolicyKeepWarm), Label: wbText(locale, "定时保活", "Keep warm")},
						}, segmented.Options{
							Label: wbProp(locale, "新会话默认缓存策略", "Default session cache policy"),
							Size:  button.Compact,
							OnChange: func(id string) {
								switch mode := threadpanel.CachePolicyMode(id); mode {
								case threadpanel.CachePolicyAutoCompact, threadpanel.CachePolicyKeepWarm:
									setPolicy(mode)
								default:
									setPolicy(threadpanel.CachePolicyOff)
								}
							},
						}).Key("seg-default-cache")
					}, style.NoShrink(true))
				}).Key("row-default-cache")
			}).Key("sec-conv-cache")
		}).Key("iface-conv-pinned")
	})
}

func (s *State) renderSettingsConversationPreview(locale string, reduced bool) {
	st := &s.settings.iface
	hideBorder := ui.NewMemo(func() bool {
		s.observeWorkspace()
		return s.uiPrefs.composerHideUsageBorder
	})
	planTint := func() theme.Tint {
		s.observeWorkspace()
		if s.uiPrefs.composerPlanTint {
			return theme.TintPercent(60)
		}
		return theme.Tint{}
	}
	ui.Column().Key("conv-stage-inner").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		wbWithReduced(reduced, func() {
			ui.DynamicOn(hideBorder.Get, func(hide bool) {
				composer.Composer(&st.convDemoComposer, composer.Options{
					Label:              wbProp(locale, "设置页演示输入框", "Settings demo composer"),
					Placeholder:        wbProp(locale, "在此预览输入框、Plan 染色与顶部 WorkingBar…", "Preview composer, Plan tint, and docked WorkingBar…"),
					MinLines:           1,
					MaxLines:           2,
					DisableExpand:      true,
					SendModeVisibility: composer.SendModeHidden,
					PlanTint:           planTint,
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   !hide,
						Remaining: func() float64 { return 74 },
					},
					TopTray: func() { s.renderSettingsWorkingBar(locale, reduced) },
				}).Key("conv-stage-composer")
			})
		}, style.Width(style.Fill), style.MinWidth(0))
		ui.Show(func() bool { s.observeWorkspace(); return !s.hideSessionEnvFooter }, func() {
			wbWithReduced(reduced, func() {
				threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
					Label:       wbProp(locale, "演示底部环境条", "Demo environment bar"),
					Node:        prop.Str("node-west"),
					NodeIcon:    func() *ui.SVG { return nodeHostIcon("node-west") },
					Project:     prop.Str("studio-app · " + wbText(locale, "主 Worktree", "main Worktree")),
					ProjectIcon: icons.FolderGit2,
					Branch:      prop.Str("main"),
					HideLabel:   wbProp(locale, "隐藏底部环境条", "Hide environment bar"),
					OnHide: func() {
						s.hideSessionEnvFooter = true
						s.workspaceChanged()
					},
				}).Key("conv-stage-env-footer")
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	})
}

func (s *State) renderSettingsWorkingBar(locale string, reduced bool) {
	st := &s.settings.iface
	demoRef := working.MetricsRef{Session: "settings-demo", Thread: "main", Round: "2", Window: "settings-conv-stage"}
	snapshot := initialSessionTurn().metricsSnapshot(locale, demoRef, "Agent")
	type barPrefs struct{ minimal, hideActivity bool }
	prefs := ui.NewMemoFunc(func() *barPrefs {
		s.observeWorkspace()
		return &barPrefs{s.uiPrefs.workingMinimal, s.uiPrefs.workingHideActivity}
	}, func(a, b *barPrefs) bool { return *a == *b })
	wbWithReduced(reduced, func() {
		ui.DynamicOn(prefs.Get, func(p *barPrefs) {
			working.WorkingBar(func() working.BarData {
				pulsing := st.convDemo.run.Get() != nil
				execState := working.ExecutionCompleted
				demoSnap := snapshot
				demoSnap.Terminal = !pulsing
				if pulsing {
					execState = working.ExecutionWorking
					demoSnap.Outcome = ""
				}
				return working.BarData{
					Snapshot:        demoSnap,
					Slot:            demoRef,
					Visible:         true,
					Execution:       execState,
					AnimateActivity: pulsing,
				}
			}, working.BarOptions{
				Docked:        true,
				ShoulderInset: true,
				Minimal:       p.minimal,
				HideActivity:  p.hideActivity,
				MetricsOptions: working.MetricsOptions{
					IDs: []string{
						working.MetricIDElapsed,
						working.MetricIDTotal,
						working.MetricIDSpeed,
					},
				},
			}).Key("conv-stage-working-bar")
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}
