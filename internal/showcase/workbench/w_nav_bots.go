package workbench

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Bot is the workbench's local preview section. Its disclosure and additions
// have no effect on the workspace selection or project filters.
func (d *navState) renderSidebarBotSection(locale string, reduced bool) {
	collapsed := ui.NewSignal(d.botsCollapsed)
	bots := ui.NewSignalFunc(d.bots, nil)
	add := func() {
		d.createBot()
		bots.Set(d.bots)
		collapsed.Set(false)
	}
	toggle := func() {
		d.botsCollapsed = !d.botsCollapsed
		collapsed.Set(d.botsCollapsed)
	}
	full := style.Of(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	ui.Column().Key("wb-nav-bots").Style(full).Children(func() {
		ui.Column().Style(full, style.Padding(theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight)).Children(func() {
			botHeader(locale, reduced, collapsed, func() int { return len(bots.Get()) }, toggle, add)
		})
		ui.Show(func() bool { return !collapsed.Get() }, func() {
			ui.Column().Key("wb-bot-list").Style(full, style.Padding(theme.SpaceTight), style.Gap(theme.SpaceHairline)).Children(func() {
				ui.For(bots, func(name string) string { return name }, func(name string) {
					sidebar.ActionRow(name, icons.Bot(), sidebar.ActionRowOptions{Height: 30})
				})
			})
		})
	})
}

func botHeader(locale string, reduced bool, collapsed ui.Reader[bool], count func() int, toggle, add func()) {
	tok := theme.TokensOf()
	hover := ui.NewSignal(false)
	row := ui.Box().Key("wb-bot-header").OnHover(hover.Set).Style(
		style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.MinWidth(0), style.Height(30),
		style.Radius(func() float32 { return tok.Get().Radius.Control }))
	layer := style.Of(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Height(30))
	pass := func(float32, float32, ui.Rect) bool { return false }
	quiet := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
	row.Children(func() {
		head := button.Button("Bot", button.Options{Style: quiet, Content: func() {}}).
			Key("wb-bot-collapse").Style(layer, style.Padding(0)).Expanded(func() bool { return !collapsed.Get() })
		navClick(head, toggle)
		headHover := ui.NewSignal(false)
		head.OnHover(headHover.Set)
		row.Style(style.Dynamic(func() style.Attr {
			if !hover.Get() || headHover.Get() {
				return style.Attr{}
			}
			t := tok.Get()
			if t.Traits.StrokeElevation {
				return style.Of(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Action.GhostBorderHover))
			}
			return style.Background(t.Action.GhostHover)
		}))
		hot := func() bool { return hover.Get() || head.FocusVisible() }
		face := ui.Row().Key("wb-bot-content").Style(layer, style.MinWidth(0), style.PaddingStart(theme.SpaceTight), style.PaddingEnd(1),
			style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(theme.SpaceMicro)).HitTest(pass)
		face.Children(func() {
			ui.Row().Style(style.MinWidth(0), style.Shrink(1), style.Align(style.Center), style.Gap(theme.SpaceMicro)).HitTest(pass).Children(func() {
				caption := style.FontSize(func() float32 { return tok.Get().Typography.Caption })
				ui.Text("Bot").Style(caption, style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.TextColor(func() style.Color {
					if hot() {
						return tok.Get().Text.Primary
					}
					return tok.Get().Text.Secondary
				})).IgnoreInput(true).AccessHidden(true)
				ink := style.TextColor(func() style.Color {
					if hot() {
						return tok.Get().Text.Muted
					}
					return tok.Get().Text.Faint
				})
				chevron := botChevron(collapsed, reduced).Style(ink)
				ui.Show(func() bool { return collapsed.Get() && count() > 0 }, func() {
					ui.Text(func() string { return strconv.Itoa(count()) }).Style(caption, ink, style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true)).IgnoreInput(true).AccessHidden(true)
				})
				label := wbText(locale, "管理 Bot", "Manage bots")
				manage := button.IconButton(label, icons.ArrowUpRight(), button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced}).
					Key("wb-bot-manage").Tooltip(label).Style(botButtonInk(tok))
				visible := func() bool { return hot() || manage.Focused() }
				chevron.Style(style.Opacity(func() float32 {
					if collapsed.Get() || visible() {
						return 1
					}
					return 0
				}))
				manage.IgnoreInput(func() bool { return !visible() }).Style(style.Opacity(func() float32 {
					if visible() {
						return 1
					}
					return 0
				}))
				head.OnShortcut(0, ui.KeyTab, func() { manage.Focus() })
				manage.OnShortcut(ui.Shift, ui.KeyTab, func() { head.Focus() })
			})
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(theme.SpaceHairline)).HitTest(pass).Children(func() {
				label := wbText(locale, "新建 Bot", "New bot")
				newBot := button.IconButton(label, icons.Plus(), quiet).Key("wb-bot-new").Tooltip(label).Style(botButtonInk(tok))
				navClick(newBot, add)
			})
		})
	})
}

func botButtonInk(tok ui.Reader[*theme.Tokens]) style.Attr {
	return style.Dynamic(func() style.Attr {
		t := tok.Get()
		hot := style.TextColor(t.Text.Primary)
		return style.Of(style.TextColor(t.Text.Faint),
			style.Hover(hot), style.Pressed(hot), style.FocusVisible(hot),
			style.Disabled(style.TextColor(t.Disabled.Icon)))
	})
}

func botChevron(collapsed ui.Reader[bool], reduced bool) ui.Element {
	c := ui.Current()
	still := motion.Reduced(reduced)
	angle := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal})
	first := true
	ui.Watch(func() [2]bool { return [2]bool{collapsed.Get(), still.Get()} }, func(v, _ [2]bool) {
		var target float32
		if v[0] {
			target = -90
		}
		if first || v[1] {
			angle.Jump(target)
		} else {
			angle.Set(target)
		}
		first = false
	})
	return ui.Icon(icons.ChevronDown()).Key("wb-bot-chev").Style(style.Size(theme.IconMicro), style.NoShrink(true), style.Rotate(func() float32 {
		if c.Direction() == ui.RightToLeft {
			return -angle.Get()
		}
		return angle.Get()
	})).IgnoreInput(true).AccessHidden(true)
}
