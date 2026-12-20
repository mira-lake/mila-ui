package workbench

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// Bot is the workbench's local preview section. Its disclosure and additions
// have no effect on the workspace selection or project filters.
func (d *navState) renderSidebarBotSection(locale string, reduced bool) {
	collapsed := ui.NewSignal(d.botsCollapsed)
	botCount := ui.NewSignal(len(d.bots))
	add := func() {
		d.createBot()
		botCount.Set(len(d.bots))
		collapsed.Set(false)
	}
	toggle := func() {
		d.botsCollapsed = !d.botsCollapsed
		collapsed.Set(d.botsCollapsed)
	}
	full := style.Of(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	ui.Column().Key("wb-nav-bots").Style(full).Children(func() {
		ui.Column().Style(full, style.Padding(theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight)).Children(func() {
			botHeader(locale, reduced, collapsed, botCount.Get, toggle, add)
		})
		ui.Show(func() bool { return !collapsed.Get() }, func() {
			const height = 30
			const stride = height + theme.SpaceHairline
			size := ui.Current().Size()
			// Leave room for the project tree and the pinned archive row.
			// Count complete rows so the last action never straddles the edge.
			ui.List(func() []string { return d.bots[:botCount.Get()] }, stringKey, func(name string, _ ui.ListRow) {
				sidebar.ActionRow(name, icons.Bot(), sidebar.ActionRowOptions{Height: height})
			}).RowHeight(stride).FollowEnd().RowStyle(style.Padding(0, theme.SpaceTight, theme.SpaceHairline)).
				Style(full, style.Margin(theme.SpaceTight, 0, theme.SpaceTight-theme.SpaceHairline), style.Height(func() float32 {
					rows := max(1, int(size.Get().Height/(3*stride)))
					return float32(min(botCount.Get(), rows)) * stride
				})).Key("wb-bot-list")
		})
	})
}

func botHeader(locale string, reduced bool, collapsed ui.Reader[bool], count func() int, toggle, add func()) {
	tok := theme.TokensOf()
	hover := ui.NewSignal(false).OwnedWrite()
	row := ui.Box().Key("wb-bot-header").OnHover(hover.Set).Style(
		style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.MinWidth(0), style.Height(30),
		wbStyle(wbRecipeControlRadius))
	layer := style.Of(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Height(30))
	pass := func(float32, float32, ui.Rect) bool { return false }
	quiet := button.Style{Variant: button.Quiet, Size: button.Small}
	row.Children(func() {
		head := button.Button("Bot", button.Options{Style: quiet, Content: func() {}}).
			Key("wb-bot-collapse").Style(layer, style.Padding(0)).Expanded(func() bool { return !collapsed.Get() })
		navClick(head, toggle)
		headHover := ui.NewSignal(false).OwnedWrite()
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
				caption := wbStyle(wbRecipeCaptionSize)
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
				manage := button.IconButton(label, icons.ArrowUpRight(), button.Style{Variant: button.Quiet, Size: button.Compact}).
					Key("wb-bot-manage").Tooltip(label).Style(botButtonInk())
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
				newBot := button.IconButton(label, icons.Plus(), quiet).Key("wb-bot-new").Tooltip(label).Style(botButtonInk())
				navClick(newBot, add)
			})
		})
	})
}

func botButtonInk() style.Attr {
	return theme.Style(func(t *theme.Tokens) style.Attr {
		hot := style.TextColor(t.Text.Primary)
		return style.Of(style.TextColor(t.Text.Faint),
			style.Hover(hot), style.Pressed(hot), style.FocusVisible(hot),
			style.Disabled(style.TextColor(t.Disabled.Icon)))
	})
}

func botChevron(collapsed ui.Reader[bool], reduced bool) ui.Element {
	c := ui.Current()
	still := reducedReader(reduced)
	angle := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal})
	first := true
	ui.Watch(func() uint8 {
		var bits uint8
		if collapsed.Get() {
			bits |= 1
		}
		if still.Get() {
			bits |= 2
		}
		return bits
	}, func(v, _ uint8) {
		var target float32
		if v&1 != 0 {
			target = -90
		}
		if first || v&2 != 0 {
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
