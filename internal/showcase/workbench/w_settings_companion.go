package workbench

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type companionCardMeta struct {
	id    string
	title string
	desc  string
	icon  *ui.SVG
}

func companionCardEntries(locale string) []companionCardMeta {
	return []companionCardMeta{
		{id: b2CardEnvID, title: wbText(locale, "执行环境", "Environment"), desc: wbText(locale, "节点、目录与当前 Git 分支信息。", "Host node, working directory, and active Git branch."), icon: icons.Monitor()},
		{id: b2CardContextID, title: wbText(locale, "上下文占用", "Context Capacity"), desc: wbText(locale, "分类展示系统提示、历史对话与工具上下文占用。", "Category breakdown of system, history, and tool tokens."), icon: icons.Sparkles()},
		{id: b2CardCollabID, title: wbText(locale, "协作与子 Agent", "Collaboration"), desc: wbText(locale, "实时追踪当前会话派出的后台任务与订阅状态。", "Live tracker for child sessions and subagent delivery."), icon: icons.Layers()},
		{id: b2CardPlanID, title: wbText(locale, "执行计划", "Execution Plan"), desc: wbText(locale, "在右侧常驻展示步骤进度清单。", "Keep step-by-step plan progress docked alongside the thread."), icon: icons.Check()},
	}
}

func (s *State) renderCompanionStageContent(locale string) {
	cards := companionCardEntries(locale)
	disabled := ui.NewMemo(func() bool { s.observeWorkspace(); return s.b2Prefs.GlobalDisabled })
	count := ui.NewMemo(func() int {
		s.observeWorkspace()
		visible := 0
		for _, item := range cards {
			if s.b2Prefs.IsVisible(item.id) {
				visible++
			}
		}
		return visible
	})
	ui.Column().Key("b2-stage-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
			ui.Text(wbText(locale, "辅助面板状态", "Companion Stack")).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.TextColor(tok.Text.Secondary))
				}))
			ui.Show(disabled, func() {
				tag.Tag(wbText(locale, "浮层胶囊模式", "Popover only"), tag.Options{Size: tag.TagMicro}).Key("b2-mode-pill")
			}, func() {
				tag.Tag(wbText(locale, "宽屏常驻停靠", "Docked on wide"), tag.Options{Size: tag.TagMicro, Tone: func() tag.Tone { return tag.TagBrand }}).Key("b2-mode-pill")
			})
		})
		ui.Column().Key("b2-stage-mock").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Padding(12), style.Gap(8), style.Radius(tok.Radius.Control), style.Background(tok.Surface.Subtle), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		})).Children(func() {
			ui.Show(disabled, func() {
				ui.Text(wbText(locale, "宽屏与窄屏统一收进右上角胶囊入口，对话区获得完整居中阅读宽度。", "Stays tucked into the top-right capsule so the transcript keeps full centered measure.")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Tertiary), style.LineHeight(1.48))
					}))
			})
			ui.Show(func() bool { return count.Get() == 0 }, func() {
				ui.Text(wbText(locale, "当前已隐藏全部 4 张卡片。", "All 4 companion cards are currently hidden.")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
					}))
			})
			for _, item := range cards {
				ui.Show(func() bool { s.observeWorkspace(); return s.b2Prefs.IsVisible(item.id) }, func() {
					ui.Row().Key("b2-preview-item-" + item.id).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Width(style.Fill), style.Padding(8, 10), style.Gap(8), style.Align(style.Center), style.Radius(tok.Radius.Small), style.Background(tok.Surface.Base), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
					})).Children(func() {
						ui.Icon(item.icon).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.Width(14), style.Height(14), style.TextColor(tok.Text.Secondary), style.NoShrink(true))
						}))
						ui.Text(item.title).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.TextColor(tok.Text.Primary), style.Grow(1))
						}))
						ui.Text(wbText(locale, "显示", "Shown")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted))
						}))
					})
				})
			}
			ui.Textf(wbText(locale, "已启用 %d / %d 张卡片", "%d / %d cards visible"), count, len(cards)).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted), style.FontFeatures("tnum"))
				}))
		})
	})
}

func (s *State) renderInterfaceCompanionTab(locale string, useSidePane, reduced bool) {
	cards := companionCardEntries(locale)
	renderControls := func() {
		settings.Section(settings.SectionOptions{
			Title:   wbProp(locale, "停靠与展示模式", "Docking Behavior"),
			Surface: settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			s.preferenceSwitch(sc, reduced, settingsSwitch{
				key:         "b2-global-off",
				title:       wbText(locale, "全局关闭右侧常驻停靠", "Disable docked companion globally"),
				description: wbText(locale, "开启后即使宽屏也不再常驻展开辅助卡片，仅保留右上角轻量图标入口按需浮层查看。", "Keep companion cards folded into the top-right capsule even on wide viewports."),
				read:        func() bool { return s.b2Prefs.GlobalDisabled },
				change:      func(on bool) { s.b2Prefs.GlobalDisabled = on },
			})
		}).Key("sec-b2-mode")
		settings.Section(settings.SectionOptions{
			Title:       wbProp(locale, "默认显示卡片", "Visible Companion Cards"),
			Description: wbProp(locale, "与会话右上角齿轮菜单双向实时同步。", "Synced live with the companion gear popover inside every session."),
			Surface:     settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			for _, item := range cards {
				s.preferenceSwitch(sc, reduced, settingsSwitch{
					key: "b2-card-" + item.id, title: item.title, description: item.desc,
					defaultOn: item.id != b2CardPlanID,
					leading: func() {
						ui.Icon(item.icon).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.Size(15), style.TextColor(tok.Text.Secondary))
						}))
					},
					read:   func() bool { return s.b2Prefs.IsVisible(item.id) },
					change: func(on bool) { s.b2Prefs.SetVisible(item.id, on) },
				})
			}
		}).Key("sec-b2-cards")
	}
	if useSidePane {
		ui.Column().Key("iface-b2-col").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(renderControls)
		return
	}

	ui.Column().Key("iface-b2-narrow-col").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		card := ui.Column().Key("b2-stage-card").Style(style.Width(style.Fill), style.Gap(10), style.Padding(14, 16, 16, 16))
		card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		card.Children(func() {
			s.renderCompanionStageContent(locale)
		})
		renderControls()
	})
}

func (s *State) renderInterfaceStubTab(locale, title, summary string, planned []string) {
	settings.Section(settings.SectionOptions{
		Title:       prop.Str(title),
		Description: prop.Str(summary),
		Surface:     settings.SurfaceFlat,
	}, func(sc *settings.Scope) {
		sc.Block(settings.BlockOptions{}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
				ui.Text(wbText(locale, "计划纳入本页的真实配置项：", "Planned controls for this sub-page:")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.TextColor(tok.Text.Secondary))
					}))
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
					for i, item := range planned {
						tag.Tag(item, tag.Options{Size: tag.TagMedium}).Key(fmt.Sprintf("stub-chip-%d", i))
					}
				})
			})
		}).Key("iface-stub-block")
	}).Key("iface-stub-sec")
}
