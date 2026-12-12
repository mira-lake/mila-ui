package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var badgeIDs = []string{
	"badge-basic",
	"badge-dot",
	"badge-visibility",
	"badge-color",
	"badge-presence",
	"badge-navigation",
}

func badgeIndex(id string) int { return slices.Index(badgeIDs, id) }

type badgeCodeKey struct {
	index                                           int
	language                                        string
	disabled, small, noCutout, reduced, useTrailing bool
}

type badgeDemo struct {
	Disabled, Small, NoCutout, Reduced *ui.Signal[bool]
	LiveCount                          *ui.Signal[int]
	DotUnread                          *ui.Signal[bool]
	ShowUnread, ShowZero               *ui.Signal[bool]
	UnreadCount                        *ui.Signal[int]
	CLIState                           *ui.Signal[badge.BadgePresence]
	GatewayError                       *ui.Signal[bool]
	SelectedNav, LastNav               *ui.Signal[string]
	InboxUnread                        *ui.Signal[int]
	UseTrailing                        *ui.Signal[bool]
	code                               exampleCodeCache[badgeCodeKey]
}

type badgeFamily struct {
	Forms, Modules, Previews [6]badgeDemo
}

func newBadgeDemo(_ int) badgeDemo {
	return badgeDemo{
		Disabled: ui.NewSignal(false), Small: ui.NewSignal(false), NoCutout: ui.NewSignal(false), Reduced: ui.NewSignal(false),
		LiveCount: ui.NewSignal(12), DotUnread: ui.NewSignal(true),
		ShowUnread: ui.NewSignal(true), UnreadCount: ui.NewSignal(4), ShowZero: ui.NewSignal(false),
		CLIState: ui.NewSignal(badge.PresenceOnline), GatewayError: ui.NewSignal(false),
		SelectedNav: ui.NewSignal("inbox"), InboxUnread: ui.NewSignal(4), UseTrailing: ui.NewSignal(false), LastNav: ui.NewSignal(""),
	}
}

func newBadgeFamily() badgeFamily {
	var f badgeFamily
	for i := range f.Forms {
		f.Forms[i] = newBadgeDemo(i)
		f.Modules[i] = newBadgeDemo(i)
		f.Previews[i] = newBadgeDemo(i)
	}
	return f
}

func badgeCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "badge"+key, args...)
}

func (d *badgeDemo) sizeOpt() badge.Size {
	if d.Small.Get() {
		return badge.BadgeSmall
	}
	return badge.BadgeMedium
}

func (d *badgeDemo) iconTile(glyph *ui.SVG, label string, cutout style.Color, read func() badge.Options) {
	badge.BadgeBox(func() badge.Options {
		o := read()
		o.Size = d.sizeOpt()
		o.Disabled = d.Disabled.Get()
		o.ReduceMotion = d.Reduced.Get()
		o.NoCutout = d.NoCutout.Get()
		o.CutoutColor = cutout
		return o
	}, func() {
		box := ui.Box().Style(style.Width(36), style.Height(36), style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.SurfaceHover.Alpha(.65)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.75)))
		if label != "" {
			box.Label(label).Tooltip(label)
		}
		box.Children(func() {
			ui.Icon(glyph).Style(style.Width(20), style.Height(20), style.TextColor(style.Palette.Text)).AccessHidden(true)
		})
	})
}

func badgeActionBtn[L ui.StringValue](text L, ariaLabel string, variant button.Variant, disabled func() bool, icon *ui.SVG, onClick func()) {
	btn := button.Button(text, button.Options{
		Style: button.Style{Variant: variant, Size: button.Small, DisabledFunc: disabled},
		Icon:  icon,
	})
	if ariaLabel != "" {
		btn.Label(ariaLabel)
	}
	btn.OnClick(onClick)
}

func presenceSubtitle(locale string, p badge.BadgePresence) string {
	switch p {
	case badge.PresenceOnline:
		return badgeCopy(locale, "PresenceOnline")
	case badge.PresenceBusy:
		return badgeCopy(locale, "PresenceBusy")
	case badge.PresenceError:
		return badgeCopy(locale, "PresenceError")
	default:
		return badgeCopy(locale, "PresenceOffline")
	}
}

func renderBadge(index int, d *badgeDemo, compact bool) {
	c := ui.Current()
	locale := c.Locale()

	surfaceCutout := style.Palette.Surface
	if compact {
		surfaceCutout = style.Palette.Background
	}

	switch index {
	case 0:
		renderBadgeCount(d, locale, surfaceCutout, compact)
	case 1:
		renderBadgeDot(d, locale, surfaceCutout, compact)
	case 2:
		renderBadgeVisibility(d, locale, surfaceCutout, compact)
	case 3:
		renderBadgeColor(d, locale, surfaceCutout, compact)
	case 4:
		renderBadgePresence(d, locale, surfaceCutout, compact)
	case 5:
		renderBadgeNavigation(d, locale, compact)
	}
}

func renderBadgeCount(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "CornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Inbox(), badgeCopy(locale, "MailSingle"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Count: 4, Tone: badge.BadgeAccent,
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "MailBatch"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Count: d.LiveCount.Get(), Tone: badge.BadgeBrand,
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "MailOverflow"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Count: 128, Max: 99, Color: style.Hex("#c98ee0"),
				}
			})
			if !compact {
				d.iconTile(icons.Bell(), badgeCopy(locale, "BellLargeCap"), surfaceCutout, func() badge.Options {
					return badge.Options{
						Count: 1240, Max: 999, Tone: badge.BadgeDanger,
					}
				})
			}
		})

		if !compact {
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				badgeActionBtn("-", badgeCopy(locale, "Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.LiveCount.Get() <= 0 }, nil, func() {
					d.LiveCount.Set(max(0, d.LiveCount.Peek()-1))
				})
				badgeActionBtn("+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.LiveCount.Set(d.LiveCount.Peek() + 1) })
				badgeActionBtn(badgeCopy(locale, "JumpOverflow"), "", button.Quiet, d.Disabled.Get, nil, func() { d.LiveCount.Set(108) })
				ui.Text(func() string { return badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.LiveCount.Get()}) }).
					Style(caption, style.TextColor(muted))
			})

			ui.Text(badgeCopy(locale, "InlineHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				badge.Badge(func() badge.Options {
					return badge.Options{Text: badgeCopy(locale, "InlineRelease"), Tone: badge.BadgeAccent, Size: d.sizeOpt(), Disabled: d.Disabled.Get()}
				})

				badge.Badge(func() badge.Options {
					return badge.Options{Text: "v0.10.0", Tone: badge.BadgeBrand, Size: d.sizeOpt(), Disabled: d.Disabled.Get()}
				})

				ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(4, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.5)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
					ui.Text(badgeCopy(locale, "InlineQueue")).Style(caption)
					badge.Badge(func() badge.Options {
						return badge.Options{Count: d.LiveCount.Get(), Tone: badge.BadgeNeutral, Size: badge.BadgeSmall, Disabled: d.Disabled.Get(), ReduceMotion: d.Reduced.Get()}
					})
				})
			})
		}
	})
}

func renderBadgeDot(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "DotCornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Bell(), badgeCopy(locale, "DotBell"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Dot: true, Invisible: !d.DotUnread.Get(), Color: style.Hex("#c98ee0"),
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "DotMail"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Dot: true, Invisible: !d.DotUnread.Get(), Tone: badge.BadgeDanger,
				}
			})

			d.iconTile(icons.GitPullRequest(), badgeCopy(locale, "DotPR"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Dot: true, Invisible: !d.DotUnread.Get(), Tone: badge.BadgeAccent,
				}
			})
			if !compact {
				badge.BadgeBox(func() badge.Options {
					return badge.Options{
						Dot: true, Invisible: !d.DotUnread.Get(), Tone: badge.BadgeBrand, Size: d.sizeOpt(), CutoutColor: surfaceCutout, NoCutout: d.NoCutout.Get(), Disabled: d.Disabled.Get(), ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					badgeActionBtn(badgeCopy(locale, "DotInboxBtn"), "", button.Neutral, d.Disabled.Get, icons.Inbox(), func() { d.DotUnread.Set(!d.DotUnread.Peek()) })
				})
			}
		})

		if !compact {
			btnLabel := func() string {
				if d.DotUnread.Get() {
					return badgeCopy(locale, "ClearDot")
				}
				return badgeCopy(locale, "RestoreDot")
			}
			ui.Row().Children(func() {
				badgeActionBtn(btnLabel, "", button.Quiet, d.Disabled.Get, nil, func() { d.DotUnread.Set(!d.DotUnread.Peek()) })
			})

			ui.Text(badgeCopy(locale, "DotInlineHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(18), style.Align(style.Center)).Children(func() {
				badge.StatusBadge(badgeCopy(locale, "StatusGateway"), func() badge.Options { return badge.Options{Presence: badge.PresenceOnline, Disabled: d.Disabled.Get()} })
				badge.StatusBadge(badgeCopy(locale, "StatusSync"), func() badge.Options { return badge.Options{Presence: badge.PresenceBusy, Disabled: d.Disabled.Get()} })
				badge.StatusBadge(badgeCopy(locale, "StatusWebhook"), func() badge.Options { return badge.Options{Presence: badge.PresenceError, Disabled: d.Disabled.Get()} })
			})
		}
	})
}

func renderBadgeVisibility(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "VisSwitchHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(20), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Mail(), badgeCopy(locale, "MailSingle"), surfaceCutout, func() badge.Options {
				return badge.Options{
					Count:     max(1, d.UnreadCount.Get()),
					Invisible: !d.ShowUnread.Get(),
					Color:     style.Hex("#c98ee0"),
				}
			})

			toggle.Switch(d.ShowUnread, toggle.SwitchOptions{
				Label:            badgeCopy(locale, "VisShowUnread"),
				DisabledFunc:     d.Disabled.Get,
				ReduceMotionFunc: d.Reduced.Get,
			})
		})

		if !compact {
			ui.Text(badgeCopy(locale, "VisZeroHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(18), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
				d.iconTile(icons.Inbox(), badgeCopy(locale, "MailBatch"), surfaceCutout, func() badge.Options {
					return badge.Options{
						Count:    d.UnreadCount.Get(),
						ShowZero: d.ShowZero.Get(),
						Tone:     badge.BadgeAccent,
					}
				})
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					badgeActionBtn("-", badgeCopy(locale, "Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() <= 0 }, nil, func() {
						d.UnreadCount.Set(max(0, d.UnreadCount.Peek()-1))
					})
					badgeActionBtn("+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.UnreadCount.Set(d.UnreadCount.Peek() + 1) })
					badgeActionBtn(badgeCopy(locale, "VisResetZero"), "", button.Quiet, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() == 0 }, nil, func() { d.UnreadCount.Set(0) })
				})
				checkbox.Checkbox(d.ShowZero, checkbox.Options{
					Label:        badgeCopy(locale, "VisShowZero"),
					DisabledFunc: d.Disabled.Get,
				})
			})
			ui.Text(badgeCopy(locale, "VisNote")).Style(caption, style.TextColor(muted), style.LineHeight(1.5))
		}
	})
}

func renderBadgeColor(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "ColorCustomHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		customItems := []struct {
			icon  *ui.SVG
			label string
			count int
			hex   string
		}{
			{icons.Folder(), badgeCopy(locale, "ColorFolder"), 8, "#93c5fd"},
			{icons.Calendar(), badgeCopy(locale, "ColorCalendar"), 2, "#68b86c"},
			{icons.TriangleAlert(), badgeCopy(locale, "ColorAlert"), 1, "#dc3545"},
			{icons.Bell(), badgeCopy(locale, "ColorLilac"), 108, "#d8b4fe"},
			{icons.Server(), badgeCopy(locale, "ColorCobalt"), 5, "#2563eb"},
		}
		limit := len(customItems)
		if compact {
			limit = 3
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			for _, item := range customItems[:limit] {
				d.iconTile(item.icon, item.label, surfaceCutout, func() badge.Options {
					return badge.Options{
						Count: item.count, Color: style.Hex(item.hex),
					}
				})
			}
		})

		if !compact {
			ui.Text(badgeCopy(locale, "ColorToneHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			tones := []struct {
				label string
				tone  badge.Tone
				count int
			}{
				{badgeCopy(locale, "ToneDanger"), badge.BadgeDanger, 3},
				{badgeCopy(locale, "ToneBrand"), badge.BadgeBrand, 12},
				{badgeCopy(locale, "ToneAccent"), badge.BadgeAccent, 8},
				{badgeCopy(locale, "ToneSuccess"), badge.BadgeSuccess, 2},
				{badgeCopy(locale, "ToneWarning"), badge.BadgeWarning, 5},
				{badgeCopy(locale, "ToneNeutral"), badge.BadgeNeutral, 24},
			}
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, entry := range tones {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(5, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.45)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
						ui.Text(entry.label).Style(caption)
						badge.Badge(func() badge.Options {
							return badge.Options{Count: entry.count, Tone: entry.tone, Size: badge.BadgeSmall, Disabled: d.Disabled.Get()}
						})
					})
				}
			})
		}
	})
}

func renderBadgePresence(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	gatewayState := func() badge.BadgePresence {
		if d.GatewayError.Get() {
			return badge.PresenceError
		}
		return badge.PresenceOnline
	}
	if compact {
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
				return badge.PresenceAvatarOptions{
					Name: "claude-code CLI", Icon: icons.Terminal(), Shape: badge.AvatarTile,
					Presence: d.CLIState.Get(), CutoutColor: surfaceCutout, Disabled: d.Disabled.Get(), ReduceMotion: d.Reduced.Get(),
				}
			})
			badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
				return badge.PresenceAvatarOptions{
					Name: "Aniseed Alpha", Presence: badge.PresenceOnline, CutoutColor: surfaceCutout, Disabled: d.Disabled.Get(), ReduceMotion: d.Reduced.Get(),
				}
			})
			badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
				return badge.PresenceAvatarOptions{
					Name: "Aniseed Beta", Presence: badge.PresenceOffline, CutoutColor: surfaceCutout, Disabled: d.Disabled.Get(), ReduceMotion: d.Reduced.Get(),
				}
			})
		})
		return
	}

	cardCutout := style.Palette.Background
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		ui.Text(badgeCopy(locale, "PresenceNodesHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12), style.Gap(10), style.Radius(8), style.Background(cardCutout), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
			nodes := []struct {
				name     string
				detail   func() string
				icon     *ui.SVG
				presence func() badge.BadgePresence
			}{
				{"claude-code CLI", func() string {
					return badgeCopy(locale, "NodeCLIDesc") + " · " + presenceSubtitle(locale, d.CLIState.Get())
				}, icons.Terminal(), d.CLIState.Get},
				{badgeCopy(locale, "NavItemGateway"), func() string {
					return badgeCopy(locale, "NodeServerDesc") + " · " + presenceSubtitle(locale, gatewayState())
				}, icons.Server(), gatewayState},
				{"codex-worker", func() string { return badgeCopy(locale, "NodeWorkerDesc") }, icons.Cpu(), func() badge.BadgePresence { return badge.PresenceOffline }},
			}
			for _, node := range nodes {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
					badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
						return badge.PresenceAvatarOptions{
							Name:         node.name,
							Icon:         node.icon,
							Shape:        badge.AvatarTile,
							Size:         36,
							Presence:     node.presence(),
							CutoutColor:  cardCutout,
							Disabled:     d.Disabled.Get(),
							ReduceMotion: d.Reduced.Get(),
						}
					})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
						ui.Text(node.name).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.FontWeight(500), style.SingleLine(true))
						ui.Text(node.detail).Style(caption, style.TextColor(muted), style.SingleLine(true), style.Ellipsis("…"))
					})
				})
			}
		})

		ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			badgeActionBtn(badgeCopy(locale, "CycleCLI"), "", button.Neutral, d.Disabled.Get, nil, func() {
				switch d.CLIState.Peek() {
				case badge.PresenceOnline:
					d.CLIState.Set(badge.PresenceBusy)
				case badge.PresenceBusy:
					d.CLIState.Set(badge.PresenceOffline)
				case badge.PresenceOffline:
					d.CLIState.Set(badge.PresenceError)
				default:
					d.CLIState.Set(badge.PresenceOnline)
				}
			})
			badgeActionBtn(badgeCopy(locale, "ToggleGateway"), "", button.Quiet, d.Disabled.Get, nil, func() { d.GatewayError.Set(!d.GatewayError.Peek()) })
		})

		ui.Text(badgeCopy(locale, "PresenceUsersHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12), style.Gap(12), style.Radius(8), style.Background(cardCutout), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
			users := []struct {
				name     string
				presence badge.BadgePresence
			}{
				{"Aniseed Alpha", badge.PresenceOnline},
				{"Aniseed Beta", badge.PresenceOffline},
				{"Aniseed Gamma", badge.PresenceOnline},
			}
			for _, user := range users {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
					badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
						return badge.PresenceAvatarOptions{
							Name:         user.name,
							Shape:        badge.AvatarCircle,
							Size:         38,
							Presence:     user.presence,
							CutoutColor:  cardCutout,
							Disabled:     d.Disabled.Get(),
							ReduceMotion: d.Reduced.Get(),
						}
					})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
						ui.Text(user.name).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.FontWeight(500), style.SingleLine(true))
						ui.Text(presenceSubtitle(locale, user.presence)).Style(caption, style.TextColor(muted), style.SingleLine(true))
					})
				})
			}
		})
	})
}

func renderBadgeNavigation(d *badgeDemo, locale string, compact bool) {
	tokens := theme.TokensOf()
	caption := style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
	muted := style.Palette.TextMuted
	folders := func(label string) {
		sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
			inboxBadge := &badge.Options{
				Count:        d.InboxUnread.Get(),
				Tone:         badge.BadgeAccent,
				NoCutout:     d.NoCutout.Get(),
				ReduceMotion: d.Reduced.Get(),
			}
			sidebarNodes := []sidebar.SidebarNode{
				{
					ID:    "inbox",
					Label: "Inbox",
					Icon:  icons.Inbox(),
				},
				{
					ID:    "sent",
					Label: badgeCopy(locale, "NavSent"),
					Icon:  icons.Send(),
				},
				{
					ID:    "drafts",
					Label: badgeCopy(locale, "NavDrafts"),
					Icon:  icons.MailOpen(),
				},
			}
			if d.UseTrailing.Get() {
				sidebarNodes[0].TrailingBadge = inboxBadge
			} else {
				sidebarNodes[0].IconBadge = inboxBadge
			}

			return sidebarNodes, sidebar.Options{
				Label: label, SelectedID: d.SelectedNav.Get(), Disabled: d.Disabled.Get(),
				ContentPadding: [4]float32{8, 8, 8, 8},
				OnSelect: func(id string) {
					d.SelectedNav.Set(id)
					if !compact {
						d.LastNav.Set("sidebar:" + id)
					}
				},
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	if compact {
		ui.Box().Style(style.Width(220), style.Height(148), style.Radius(8), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
			folders("Mailbox preview")
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14)).Children(func() {
		ui.Text(badgeCopy(locale, "NavMenuBarHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		menus := func() []menubar.MenuBarMenu {
			return []menubar.MenuBarMenu{
				{
					ID:    "mail",
					Label: badgeCopy(locale, "NavMenuMail"),
					Icon:  icons.Mail(),
					Badge: &badge.Options{Count: d.InboxUnread.Get(), Tone: badge.BadgeAccent, ReduceMotion: d.Reduced.Get()},
					Groups: []menu.MenuGroup{{
						ID: "folders",
						Items: []menu.Entry{
							{
								ID:        "menu-inbox",
								Label:     badgeCopy(locale, "NavItemInbox"),
								Icon:      icons.Inbox(),
								IconBadge: &badge.Options{Count: d.InboxUnread.Get(), Tone: badge.BadgeAccent, ReduceMotion: d.Reduced.Get()},
								Shortcut:  &menu.MenuShortcut{Hint: "Ctrl+1", Modifiers: ui.Ctrl, Key: ui.Key1},
							},
							{
								ID:    "menu-starred",
								Label: badgeCopy(locale, "NavItemStarred"),
								Icon:  icons.Bookmark(),
								Badge: &badge.Options{Count: 3, Tone: badge.BadgeBrand},
							},
							{
								ID:    "menu-alerts",
								Label: badgeCopy(locale, "NavItemAlerts"),
								Icon:  icons.TriangleAlert(),
								Badge: &badge.Options{Count: 1, Tone: badge.BadgeDanger},
							},
						},
					}},
				},
				{
					ID:        "nodes",
					Label:     badgeCopy(locale, "NavMenuNodes"),
					Icon:      icons.Terminal(),
					IconBadge: &badge.Options{Presence: badge.PresenceOnline},
					Groups: []menu.MenuGroup{{
						ID: "endpoints",
						Items: []menu.Entry{
							{
								ID:        "node-cli",
								Label:     badgeCopy(locale, "NavItemCLI"),
								Icon:      icons.Terminal(),
								IconBadge: &badge.Options{Presence: badge.PresenceOnline},
							},
							{
								ID:        "node-gateway",
								Label:     badgeCopy(locale, "NavItemGateway"),
								Icon:      icons.Server(),
								IconBadge: &badge.Options{Presence: badge.PresenceOnline},
							},
						},
					}},
				},
				{
					ID:    "activity",
					Label: badgeCopy(locale, "NavMenuActivity"),
					Icon:  icons.Bell(),
					Badge: &badge.Options{Count: 120, Max: 99, Tone: badge.BadgeDanger},
					Groups: []menu.MenuGroup{{
						ID: "feed",
						Items: []menu.Entry{
							{
								ID:    "act-mentions",
								Label: badgeCopy(locale, "NavItemMentions"),
								Icon:  icons.Bell(),
								Badge: &badge.Options{Count: 120, Max: 99, Tone: badge.BadgeDanger},
							},
							{
								ID:        "act-builds",
								Label:     badgeCopy(locale, "NavItemBuilds"),
								Icon:      icons.Cpu(),
								IconBadge: &badge.Options{Dot: true, Tone: badge.BadgeBrand},
							},
						},
					}},
				},
			}
		}
		menubar.MenuBar(ui.NewSignal(""), menus, menubar.Options{
			Label:        "Mail and nodes bar",
			DisabledFunc: d.Disabled.Get,
			OnAction:     d.LastNav.Set,
		})

		ui.Text(badgeCopy(locale, "NavSidebarHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Start)).Children(func() {
			ui.Box().Style(style.Width(248), style.Height(156), style.Radius(8), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
				folders("Mail folders")
			})

			ui.Column().Style(style.MinWidth(180), style.Grow(1), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					badgeActionBtn("-", badgeCopy(locale, "Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.InboxUnread.Get() <= 0 }, nil, func() {
						d.InboxUnread.Set(max(0, d.InboxUnread.Peek()-1))
					})
					badgeActionBtn("+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.InboxUnread.Set(d.InboxUnread.Peek() + 1) })
					ui.Text(func() string {
						return badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.InboxUnread.Get()})
					}).
						Style(caption, style.TextColor(muted))
				})
				ui.Text(func() string {
					if event := d.LastNav.Get(); event != "" {
						return badgeCopy(locale, "NavLastEvent", map[string]any{"event": event})
					}
					return badgeCopy(locale, "NavNoEvent")
				}).Style(caption, style.TextColor(muted), style.LineHeight(1.5))
			})
		})
	})
}

func badgeCode(index int, d *badgeDemo, language string) string {
	key := badgeCodeKey{
		index:       index,
		language:    language,
		disabled:    d.Disabled.Get(),
		small:       d.Small.Get(),
		noCutout:    d.NoCutout.Get(),
		reduced:     d.Reduced.Get(),
		useTrailing: d.UseTrailing.Get(),
	}
	return d.code.get(key, func() string {
		sz := "badge.BadgeMedium"
		if key.small {
			sz = "badge.BadgeSmall"
		}
		switch index {
		case 0:
			return fmt.Sprintf(
				"badge.BadgeBox(func() badge.Options { return badge.Options{\n    Count: state.Unread.Get(), Max: 99, Tone: badge.BadgeBrand,\n    Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n} }, func() {\n    ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))\n})\nbadge.Badge(badge.Options{Text: %q, Tone: badge.BadgeAccent})",
				sz, key.noCutout, key.disabled, key.reduced, badgeCopy(language, "InlineRelease"),
			)
		case 1:
			return fmt.Sprintf(
				"badge.BadgeBox(func() badge.Options { return badge.Options{\n    Dot: true, Invisible: !state.HasUnread.Get(), Tone: badge.BadgeDanger,\n    Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n} }, func() {\n    ui.Icon(icons.Bell()).Style(style.Width(20), style.Height(20))\n})\nbadge.StatusBadge(%q, badge.Options{Presence: badge.PresenceOnline})",
				sz, key.noCutout, key.disabled, key.reduced, badgeCopy(language, "StatusGateway"),
			)
		case 2:
			return fmt.Sprintf(
				"badge.BadgeBox(func() badge.Options { return badge.Options{\n    Count: state.Count.Get(), ShowZero: state.ShowZero.Get(), Invisible: !state.ShowUnread.Get(),\n    Tone: badge.BadgeAccent, Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n} }, func() {\n    ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))\n})\ntoggle.Switch(state.ShowUnread, toggle.SwitchOptions{Label: %q})",
				sz, key.noCutout, key.disabled, key.reduced, badgeCopy(language, "VisShowUnread"),
			)
		case 3:
			return fmt.Sprintf(
				"badge.BadgeBox(badge.Options{Count: 8, Color: style.Hex(\"#93c5fd\"), Size: %s, NoCutout: %t, Disabled: %t}, folderIcon)\nbadge.BadgeBox(badge.Options{Count: 2, Color: style.Hex(\"#68b86c\"), Size: %s, NoCutout: %t, Disabled: %t}, calendarIcon)\nbadge.BadgeBox(badge.Options{Count: 1, Color: style.Hex(\"#dc3545\"), Size: %s, NoCutout: %t, Disabled: %t}, alertIcon)",
				sz, key.noCutout, key.disabled, sz, key.noCutout, key.disabled, sz, key.noCutout, key.disabled,
			)
		case 4:
			return fmt.Sprintf(
				"badge.PresenceAvatar(func() badge.PresenceAvatarOptions { return badge.PresenceAvatarOptions{\n    Name: \"claude-code CLI\", Icon: icons.Terminal(),\n    Shape: badge.AvatarTile, Presence: state.CLIPresence.Get(),\n    Disabled: %t, ReduceMotion: %t,\n} })\nbadge.PresenceAvatar(func() badge.PresenceAvatarOptions { return badge.PresenceAvatarOptions{\n    Name: \"Aniseed Alpha\", Shape: badge.AvatarCircle,\n    Presence: badge.PresenceOnline, Disabled: %t,\n} })",
				key.disabled, key.reduced, key.disabled,
			)
		default:
			field := "IconBadge"
			if key.useTrailing {
				field = "TrailingBadge"
			}
			return fmt.Sprintf(`menubar.MenuBar(state.OpenMenuID, func() []menubar.MenuBarMenu {
    return []menubar.MenuBarMenu{{
        ID: "mail", Label: %q, Icon: icons.Mail(), Groups: mailGroups,
        Badge: &badge.Options{Count: state.Unread.Get(), Tone: badge.BadgeAccent, ReduceMotion: %t},
    }}
}, menubar.Options{Disabled: %t, OnAction: handleMailAction})
sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
    return []sidebar.SidebarNode{{
        ID: "inbox", Label: "Inbox", Icon: icons.Inbox(),
        %s: &badge.Options{Count: state.Unread.Get(), Tone: badge.BadgeAccent, NoCutout: %t, ReduceMotion: %t},
    }}, sidebar.Options{SelectedID: state.Folder.Get(), OnSelect: state.Folder.Set, Disabled: %t}
}).Style(style.Width(248), style.Height(156))`,
				badgeCopy(language, "NavMenuMail"), key.reduced, key.disabled, field, key.noCutout, key.reduced, key.disabled)
		}
	})
}

func (s *State) badgeSections(index int) documentDetail {
	d := &s.Badges.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Badges.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: badgeCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				maxWidth := float32(580)
				if index == 3 {
					maxWidth = 620
				}
				col := ui.Column().Style(style.MaxWidth(maxWidth), style.MinWidth(0))
				if index >= 4 {
					col.Style(style.Width(style.Fill))
				}
				col.Children(func() {
					renderBadge(index, d, false)
				})
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: badgeCopy(locale, "OptDisabled")})
					if index <= 3 {
						checkbox.Checkbox(d.Small, checkbox.Options{Label: badgeCopy(locale, "OptSmall")})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: badgeCopy(locale, "OptNoCutout")})
					}
					if index != 3 {
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: badgeCopy(locale, "OptReduceMotion")})
					}
					if index == 5 {
						checkbox.Checkbox(d.UseTrailing, checkbox.Options{Label: badgeCopy(locale, "OptTrailing")})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: badgeCopy(locale, "OptNoCutout")})
					}
				})
			},
		}},
		BuildCode: func() string { return badgeCode(index, d, s.locale) },
	}
}

func badgeCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            193 + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "徽标",
		Category:         "数据展示",
		Topic:            "badge", Guide: "badge",
		sourceFile:  "badge.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.badgeSections(index), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.badgeSections(index) },
	}
}
