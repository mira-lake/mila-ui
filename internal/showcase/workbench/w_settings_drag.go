package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderDragCollapseMicroDemo(text func(zh, en string) string, collapse ui.Reader[bool], demo *settingsDemo) {
	direction := ui.Current().Direction
	rtl := ui.NewMemo(func() bool { return direction() == ui.RightToLeft })
	width := settingsDragWidth(collapse, demo)
	collapsed := func() bool {
		run := demo.run.Get()
		return collapse.Get() && (run == nil || run.released.Get())
	}
	phase := func() string {
		run := demo.run.Get()
		switch {
		case run == nil && collapse.Get():
			return text("越过 220 DIP 松手 → 自动收起侧栏", "Released past 220 DIP -> Snaps closed")
		case run == nil:
			return text("抵达 220 DIP → 停靠最小宽度不折叠", "Hits 220 DIP -> Clamps at minimum width")
		case !run.released.Get():
			return text("正在向左拖窄分隔线…", "Dragging divider leftward…")
		case collapse.Get():
			return text("松手 → 自动收起侧栏", "Released -> Collapsed automatically")
		default:
			return text("已限位在 220 DIP", "Clamped at 220 DIP minimum")
		}
	}
	// The miniature canvas keeps its layout. Slide the separator and the
	// conversation label at paint time, mirroring offsets in RTL.
	offset := func(scale float32) style.Attr {
		return ui.LivePose(func() style.Transform {
			x := width.Get() * scale
			if rtl.Get() {
				x = -x
			}
			return style.Transform{X: x}
		})
	}
	ui.Column().Key("drag-demo-frame").Style(style.Width(style.Fill), style.Height(196), style.Padding(12), style.Gap(10),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Canvas), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		})).Children(func() {
		ui.Row().Key("drag-demo-canvas").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip),
			theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Radius(tok.Radius.Small), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
			})).Children(func() {
			ui.Box().Key("drag-mini-rail").Style(style.Width(22), style.Height(style.Fill), style.NoShrink(true),
				theme.Style(func(tok *theme.Tokens) style.Attr {
					edge := style.BorderWidth(0, 1, 0, 0)
					if rtl.Get() {
						edge = style.BorderWidth(0, 0, 0, 1)
					}
					return style.Of(style.Background(tok.Surface.Subtle), edge, style.BorderColor(tok.Border.Hairline))
				}))
			ui.Box().Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.Overflow(style.Clip)).Children(func() {
				ui.Show(func() bool { return !collapsed() }, func() {
					ui.Column().Key("drag-mini-sidebar").Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(0),
						style.Width(settingsDragStart), style.Height(style.Fill), style.Padding(28, 8, 8, 8), style.Gap(6),
						style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Base })),
						ui.LivePose(func() style.Transform {
							anchor := float32(0)
							if rtl.Get() {
								anchor = 1
							}
							return style.Transform{ScaleX: width.Get() / settingsDragStart, OriginX: style.Frac(anchor)}
						})).Children(func() {
						for _, w := range []float32{100, 74, 88} {
							ui.Box().Style(style.Width(style.Percent(w)), style.Height(6), theme.Style(func(tok *theme.Tokens) style.Attr {
								color := tok.Border.Hairline
								if w == 100 {
									color = tok.Border.Subtle
								}
								return style.Of(style.Radius(tok.Radius.Small), style.Background(color))
							}))
						}
					})
					ui.Text(text("侧栏", "Sidebar")).Style(style.Position(style.Absolute), style.InsetStart(8), style.Top(8), theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Micro), style.FontWeight(600), style.TextColor(tok.Text.Secondary))
					}))
				})
				ui.Box().Key("drag-mini-sep").Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(0), style.Width(3), style.Height(style.Fill),
					offset(1), style.Background(theme.Color(func(tok *theme.Tokens) style.Color {
						if demo.run.Get() != nil {
							return tok.Action.Primary
						}
						return tok.Border.Strong
					})))
				ui.Column().Key("drag-mini-canvas").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(4), offset(0.5)).Children(func() {
					ui.Text(text("主对话画布", "Conversation")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Tertiary))
					}))
					ui.Show(collapsed, func() {
						tag.Tag(text("侧栏已折叠", "Sidebar collapsed"), tag.Options{Size: tag.TagMicro, Tone: func() tag.Tone { return tag.TagBrand }, Pill: true}).Key("drag-collapsed-pill")
					})
				})
			})
		})
		ui.Row().Key("drag-demo-status").Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
			ui.Text(phase).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary), style.SingleLine(true))
			}))
			ui.Show(collapse.Get, func() {
				tag.Tag(text("允许折叠", "Collapse ON"), tag.Options{Size: tag.TagMicro, Tone: func() tag.Tone { return tag.TagBrand }}).Key("drag-mode-tag")
			}, func() {
				tag.Tag(text("最小宽度限位", "Clamp at min"), tag.Options{Size: tag.TagMicro}).Key("drag-mode-tag")
			})
		})
	})
}
