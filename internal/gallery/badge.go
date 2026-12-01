package gallery

import (
	"fmt"
	"slices"
	"strings"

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
	Disabled, Small, NoCutout, Reduced bool

	// Badge-01 live count
	LiveCount int

	// Badge-02 dot unread state
	DotUnread bool

	// Badge-03 visibility & zero control
	ShowUnread  bool
	UnreadCount int
	ShowZero    bool

	// Badge-05 CLI & server presence
	CLIState     badge.BadgePresence
	GatewayError bool

	// Badge-06 navigation state
	OpenMenuID  string
	SelectedNav string
	InboxUnread int
	UseTrailing bool
	LastNav     string

	code exampleCodeCache[badgeCodeKey]
}

type badgeFamily struct {
	Forms, Modules, Previews [6]badgeDemo
}

func newBadgeDemo(index int) badgeDemo {
	_ = index
	return badgeDemo{
		LiveCount:   12,
		DotUnread:   true,
		ShowUnread:  true,
		UnreadCount: 4,
		CLIState:    badge.PresenceOnline,
		SelectedNav: "inbox",
		InboxUnread: 4,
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
	if d.Small {
		return badge.BadgeSmall
	}
	return badge.BadgeMedium
}

func badgeIconTile(c *ui.Context, glyph *ui.SVG, label string, cutout ui.Color, o badge.Options) {
	t := c.Theme()
	o.CutoutColor = cutout
	badge.BadgeBox(c, o, func() {
		box := ui.Box(c).Size(36, 36).Radius(8).Center().
			Background(t.SurfaceHover.Alpha(.65)).Border(1, t.Border.Alpha(.75))
		if label != "" {
			box.Label(label).Tooltip(label)
		}
		box.Children(func() {
			ui.Icon(c, glyph).Size(20, 20).TextColor(t.Text).AccessHidden(true)
		})
	})
}

func badgeActionBtn(c *ui.Context, text, ariaLabel string, variant button.Variant, disabled bool, icon *ui.SVG, onClick func()) {
	btn := button.Button(c, text, button.Options{
		Style: button.Style{Variant: variant, Size: button.Small, Disabled: disabled},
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

func renderBadge(c *ui.Context, index int, d *badgeDemo, compact bool) {
	locale := c.Locale()
	t := c.Theme()
	surfaceCutout := t.Surface
	if compact {
		surfaceCutout = t.Background
	}

	switch index {
	case 0:
		renderBadgeCount(c, d, locale, t, surfaceCutout, compact)
	case 1:
		renderBadgeDot(c, d, locale, t, surfaceCutout, compact)
	case 2:
		renderBadgeVisibility(c, d, locale, t, surfaceCutout, compact)
	case 3:
		renderBadgeColor(c, d, locale, t, surfaceCutout, compact)
	case 4:
		renderBadgePresence(c, d, locale, t, surfaceCutout, compact)
	case 5:
		renderBadgeNavigation(c, d, locale, t, compact)
	}
}

func renderBadgeCount(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, surfaceCutout ui.Color, compact bool) {
	muted := t.TextMuted
	ui.Column(c).MinWidth(0).Gap(16).Children(func() {
		if !compact {
			ui.Text(c, badgeCopy(locale, "CornerHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		}
		ui.Row(c).Wrap().Gap(22).Padding(6, 4).AlignItems(ui.Center).Children(func() {
			c.Key("single")
			badgeIconTile(c, icons.Inbox(), badgeCopy(locale, "MailSingle"), surfaceCutout, badge.Options{
				Count: 4, Tone: badge.BadgeAccent, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			c.Key("live")
			badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailBatch"), surfaceCutout, badge.Options{
				Count: d.LiveCount, Tone: badge.BadgeBrand, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			c.Key("overflow99")
			badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailOverflow"), surfaceCutout, badge.Options{
				Count: 128, Max: 99, Color: ui.Hex("#c98ee0"), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			if !compact {
				c.Key("overflow999")
				badgeIconTile(c, icons.Bell(), badgeCopy(locale, "BellLargeCap"), surfaceCutout, badge.Options{
					Count: 1240, Max: 999, Tone: badge.BadgeDanger, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
			}
		})

		if !compact {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), button.Neutral, d.Disabled || d.LiveCount <= 0, nil, func() {
					if d.LiveCount > 0 {
						d.LiveCount--
					}
				})
				badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled, nil, func() { d.LiveCount++ })
				badgeActionBtn(c, badgeCopy(locale, "JumpOverflow"), "", button.Quiet, d.Disabled, nil, func() { d.LiveCount = 108 })
				ui.Text(c, badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.LiveCount})).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted)
			})

			ui.Text(c, badgeCopy(locale, "InlineHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				c.Key("pill-new")
				badge.Badge(c, badge.Options{Text: badgeCopy(locale, "InlineRelease"), Tone: badge.BadgeAccent, Size: d.sizeOpt(), Disabled: d.Disabled})
				c.Key("pill-ver")
				badge.Badge(c, badge.Options{Text: "v0.10.0", Tone: badge.BadgeBrand, Size: d.sizeOpt(), Disabled: d.Disabled})
				c.Key("pill-queue")
				ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(4, 10).Radius(6).Background(t.SurfaceHover.Alpha(.5)).Border(1, t.Border).Children(func() {
					ui.Text(c, badgeCopy(locale, "InlineQueue")).FontSize(theme.TokensOf(c).Typography.Caption)
					badge.Badge(c, badge.Options{Count: d.LiveCount, Tone: badge.BadgeNeutral, Size: badge.BadgeSmall, Disabled: d.Disabled, ReduceMotion: d.Reduced})
				})
			})
		}
	})
}

func renderBadgeDot(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, surfaceCutout ui.Color, compact bool) {
	muted := t.TextMuted
	ui.Column(c).MinWidth(0).Gap(16).Children(func() {
		if !compact {
			ui.Text(c, badgeCopy(locale, "DotCornerHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		}
		ui.Row(c).Wrap().Gap(22).Padding(6, 4).AlignItems(ui.Center).Children(func() {
			c.Key("bell-dot")
			badgeIconTile(c, icons.Bell(), badgeCopy(locale, "DotBell"), surfaceCutout, badge.Options{
				Dot: true, Invisible: !d.DotUnread, Color: ui.Hex("#c98ee0"), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			c.Key("mail-dot")
			badgeIconTile(c, icons.Mail(), badgeCopy(locale, "DotMail"), surfaceCutout, badge.Options{
				Dot: true, Invisible: !d.DotUnread, Tone: badge.BadgeDanger, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			c.Key("pr-dot")
			badgeIconTile(c, icons.GitPullRequest(), badgeCopy(locale, "DotPR"), surfaceCutout, badge.Options{
				Dot: true, Invisible: !d.DotUnread, Tone: badge.BadgeAccent, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			if !compact {
				c.Key("btn-dot")
				badge.BadgeBox(c, badge.Options{
					Dot: true, Invisible: !d.DotUnread, Tone: badge.BadgeBrand, Size: d.sizeOpt(), CutoutColor: surfaceCutout, NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				}, func() {
					badgeActionBtn(c, badgeCopy(locale, "DotInboxBtn"), "", button.Neutral, d.Disabled, icons.Inbox(), func() { d.DotUnread = !d.DotUnread })
				})
			}
		})

		if !compact {
			btnLabel := badgeCopy(locale, "ClearDot")
			if !d.DotUnread {
				btnLabel = badgeCopy(locale, "RestoreDot")
			}
			ui.Row(c).Children(func() {
				badgeActionBtn(c, btnLabel, "", button.Quiet, d.Disabled, nil, func() { d.DotUnread = !d.DotUnread })
			})

			ui.Text(c, badgeCopy(locale, "DotInlineHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			ui.Row(c).Wrap().Gap(18).AlignItems(ui.Center).Children(func() {
				badge.StatusBadge(c, badgeCopy(locale, "StatusGateway"), badge.Options{Presence: badge.PresenceOnline, Disabled: d.Disabled})
				badge.StatusBadge(c, badgeCopy(locale, "StatusSync"), badge.Options{Presence: badge.PresenceBusy, Disabled: d.Disabled})
				badge.StatusBadge(c, badgeCopy(locale, "StatusWebhook"), badge.Options{Presence: badge.PresenceError, Disabled: d.Disabled})
			})
		}
	})
}

func renderBadgeVisibility(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, surfaceCutout ui.Color, compact bool) {
	muted := t.TextMuted
	ui.Column(c).MinWidth(0).Gap(16).Children(func() {
		if !compact {
			ui.Text(c, badgeCopy(locale, "VisSwitchHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		}
		ui.Row(c).Wrap().Gap(20).Padding(6, 4).AlignItems(ui.Center).Children(func() {
			c.Key("vis-mail")
			badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailSingle"), surfaceCutout, badge.Options{
				Count:        max(1, d.UnreadCount),
				Invisible:    !d.ShowUnread,
				Color:        ui.Hex("#c98ee0"),
				Size:         d.sizeOpt(),
				NoCutout:     d.NoCutout,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
			c.Key("vis-switch")
			toggle.Switch(c, &d.ShowUnread, toggle.SwitchOptions{
				Label:        badgeCopy(locale, "VisShowUnread"),
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
		})

		if !compact {
			ui.Text(c, badgeCopy(locale, "VisZeroHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			ui.Row(c).Wrap().Gap(18).Padding(6, 4).AlignItems(ui.Center).Children(func() {
				c.Key("zero-mail")
				badgeIconTile(c, icons.Inbox(), badgeCopy(locale, "MailBatch"), surfaceCutout, badge.Options{
					Count:        d.UnreadCount,
					ShowZero:     d.ShowZero,
					Tone:         badge.BadgeAccent,
					Size:         d.sizeOpt(),
					NoCutout:     d.NoCutout,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), button.Neutral, d.Disabled || d.UnreadCount <= 0, nil, func() {
						if d.UnreadCount > 0 {
							d.UnreadCount--
						}
					})
					badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled, nil, func() { d.UnreadCount++ })
					badgeActionBtn(c, badgeCopy(locale, "VisResetZero"), "", button.Quiet, d.Disabled || d.UnreadCount == 0, nil, func() { d.UnreadCount = 0 })
				})
				checkbox.Checkbox(c, &d.ShowZero, checkbox.Options{
					Label:    badgeCopy(locale, "VisShowZero"),
					Disabled: d.Disabled,
				})
			})
			ui.Text(c, badgeCopy(locale, "VisNote")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).LineHeight(1.5)
		}
	})
}

func renderBadgeColor(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, surfaceCutout ui.Color, compact bool) {
	muted := t.TextMuted
	ui.Column(c).MinWidth(0).Gap(16).Children(func() {
		if !compact {
			ui.Text(c, badgeCopy(locale, "ColorCustomHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		}
		customItems := []struct {
			key   string
			icon  *ui.SVG
			label string
			count int
			hex   string
		}{
			{"folder", icons.Folder(), badgeCopy(locale, "ColorFolder"), 8, "#93c5fd"},
			{"calendar", icons.Calendar(), badgeCopy(locale, "ColorCalendar"), 2, "#68b86c"},
			{"alert", icons.TriangleAlert(), badgeCopy(locale, "ColorAlert"), 1, "#dc3545"},
			{"lilac", icons.Bell(), badgeCopy(locale, "ColorLilac"), 108, "#d8b4fe"},
			{"cobalt", icons.Server(), badgeCopy(locale, "ColorCobalt"), 5, "#2563eb"},
		}
		limit := len(customItems)
		if compact {
			limit = 3
		}
		ui.Row(c).Wrap().Gap(22).Padding(6, 4).AlignItems(ui.Center).Children(func() {
			for _, item := range customItems[:limit] {
				c.Key(item.key)
				badgeIconTile(c, item.icon, item.label, surfaceCutout, badge.Options{
					Count: item.count, Color: ui.Hex(item.hex), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
			}
		})

		if !compact {
			ui.Text(c, badgeCopy(locale, "ColorToneHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			tones := []struct {
				key   string
				label string
				tone  badge.Tone
				count int
			}{
				{"danger", badgeCopy(locale, "ToneDanger"), badge.BadgeDanger, 3},
				{"brand", badgeCopy(locale, "ToneBrand"), badge.BadgeBrand, 12},
				{"accent", badgeCopy(locale, "ToneAccent"), badge.BadgeAccent, 8},
				{"success", badgeCopy(locale, "ToneSuccess"), badge.BadgeSuccess, 2},
				{"warning", badgeCopy(locale, "ToneWarning"), badge.BadgeWarning, 5},
				{"neutral", badgeCopy(locale, "ToneNeutral"), badge.BadgeNeutral, 24},
			}
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				for _, entry := range tones {
					c.Key(entry.key)
					ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(5, 10).Radius(6).
						Background(t.SurfaceHover.Alpha(.45)).Border(1, t.Border).Children(func() {
						ui.Text(c, entry.label).FontSize(theme.TokensOf(c).Typography.Caption)
						badge.Badge(c, badge.Options{Count: entry.count, Tone: entry.tone, Size: badge.BadgeSmall, Disabled: d.Disabled})
					})
				}
			})
		}
	})
}

func renderBadgePresence(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, surfaceCutout ui.Color, compact bool) {
	muted := t.TextMuted
	gatewayState := badge.PresenceOnline
	if d.GatewayError {
		gatewayState = badge.PresenceError
	}
	if compact {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
				Name: "claude-code CLI", Icon: icons.Terminal(), Shape: badge.AvatarTile,
				Presence: d.CLIState, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
				Name: "Aniseed Alpha", Presence: badge.PresenceOnline, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
			badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
				Name: "Aniseed Beta", Presence: badge.PresenceOffline, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
			})
		})
		return
	}

	cardCutout := t.Background
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		ui.Text(c, badgeCopy(locale, "PresenceNodesHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(10).Radius(8).
			Background(cardCutout).Border(1, t.Border).Children(func() {
			nodes := []struct {
				key      string
				name     string
				detail   string
				icon     *ui.SVG
				presence badge.BadgePresence
			}{
				{"cli", "claude-code CLI", badgeCopy(locale, "NodeCLIDesc") + " · " + presenceSubtitle(locale, d.CLIState), icons.Terminal(), d.CLIState},
				{"gateway", badgeCopy(locale, "NavItemGateway"), badgeCopy(locale, "NodeServerDesc") + " · " + presenceSubtitle(locale, gatewayState), icons.Server(), gatewayState},
				{"worker", "codex-worker", badgeCopy(locale, "NodeWorkerDesc"), icons.Cpu(), badge.PresenceOffline},
			}
			for _, node := range nodes {
				c.Key(node.key)
				ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
					badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
						Name:         node.name,
						Icon:         node.icon,
						Shape:        badge.AvatarTile,
						Size:         36,
						Presence:     node.presence,
						CutoutColor:  cardCutout,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, node.name).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
						ui.Text(c, node.detail).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).SingleLine().Ellipsis("…")
					})
				})
			}
		})

		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			badgeActionBtn(c, badgeCopy(locale, "CycleCLI"), "", button.Neutral, d.Disabled, nil, func() {
				switch d.CLIState {
				case badge.PresenceOnline:
					d.CLIState = badge.PresenceBusy
				case badge.PresenceBusy:
					d.CLIState = badge.PresenceOffline
				case badge.PresenceOffline:
					d.CLIState = badge.PresenceError
				default:
					d.CLIState = badge.PresenceOnline
				}
			})
			badgeActionBtn(c, badgeCopy(locale, "ToggleGateway"), "", button.Quiet, d.Disabled, nil, func() { d.GatewayError = !d.GatewayError })
		})

		ui.Text(c, badgeCopy(locale, "PresenceUsersHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		ui.Column(c).FillWidth().MaxWidth(320).MinWidth(0).Padding(10, 12).Gap(12).Radius(8).
			Background(cardCutout).Border(1, t.Border).Children(func() {
			users := []struct {
				key      string
				name     string
				presence badge.BadgePresence
			}{
				{"aniseed-alpha", "Aniseed Alpha", badge.PresenceOnline},
				{"aniseed-beta", "Aniseed Beta", badge.PresenceOffline},
				{"aniseed-gamma", "Aniseed Gamma", badge.PresenceOnline},
			}
			for _, user := range users {
				c.Key(user.key)
				ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
					badge.PresenceAvatar(c, badge.PresenceAvatarOptions{
						Name:         user.name,
						Shape:        badge.AvatarCircle,
						Size:         38,
						Presence:     user.presence,
						CutoutColor:  cardCutout,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, user.name).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
						ui.Text(c, presenceSubtitle(locale, user.presence)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).SingleLine()
					})
				})
			}
		})
	})
}

func renderBadgeNavigation(c *ui.Context, d *badgeDemo, locale string, t *ui.Theme, compact bool) {
	muted := t.TextMuted
	inboxBadge := &badge.Options{
		Count:        d.InboxUnread,
		Tone:         badge.BadgeAccent,
		NoCutout:     d.NoCutout,
		ReduceMotion: d.Reduced,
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
	if d.UseTrailing {
		sidebarNodes[0].TrailingBadge = inboxBadge
	} else {
		sidebarNodes[0].IconBadge = inboxBadge
	}

	if compact {
		ui.Box(c).Width(220).Height(148).Radius(8).Background(t.Background).Border(1, t.Border).Clip().Children(func() {
			sidebar.Sidebar(c, sidebarNodes, sidebar.Options{
				Label:          "Mailbox preview",
				SelectedID:     d.SelectedNav,
				Disabled:       d.Disabled,
				ContentPadding: [4]float32{8, 8, 8, 8},
				OnSelect:       func(id string) { d.SelectedNav = id },
			}).Fill()
		})
		return
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(14).Children(func() {
		ui.Text(c, badgeCopy(locale, "NavMenuBarHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		menus := []menubar.MenuBarMenu{
			{
				ID:    "mail",
				Label: badgeCopy(locale, "NavMenuMail"),
				Icon:  icons.Mail(),
				Badge: &badge.Options{Count: d.InboxUnread, Tone: badge.BadgeAccent, ReduceMotion: d.Reduced},
				Groups: []menu.MenuGroup{{
					ID: "folders",
					Items: []menu.Entry{
						{
							ID:        "menu-inbox",
							Label:     badgeCopy(locale, "NavItemInbox"),
							Icon:      icons.Inbox(),
							IconBadge: &badge.Options{Count: d.InboxUnread, Tone: badge.BadgeAccent, ReduceMotion: d.Reduced},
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
		menubar.MenuBar(c, &d.OpenMenuID, menus, menubar.Options{
			Label:    "Mail and nodes bar",
			Disabled: d.Disabled,
			OnAction: func(id string) {
				d.LastNav = id
			},
		})

		ui.Text(c, badgeCopy(locale, "NavSidebarHeading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Width(248).Height(156).Radius(8).Background(t.Background).Border(1, t.Border).Clip().Children(func() {
				sidebar.Sidebar(c, sidebarNodes, sidebar.Options{
					Label:          "Mail folders",
					SelectedID:     d.SelectedNav,
					Disabled:       d.Disabled,
					ContentPadding: [4]float32{8, 8, 8, 8},
					OnSelect: func(id string) {
						d.SelectedNav = id
						d.LastNav = "sidebar:" + id
					},
				}).Fill()
			})

			ui.Column(c).MinWidth(180).Grow(1).Gap(8).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), button.Neutral, d.Disabled || d.InboxUnread <= 0, nil, func() {
						if d.InboxUnread > 0 {
							d.InboxUnread--
						}
					})
					badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled, nil, func() { d.InboxUnread++ })
					ui.Text(c, badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.InboxUnread})).
						FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted)
				})
				note := badgeCopy(locale, "NavNoEvent")
				if d.LastNav != "" {
					note = badgeCopy(locale, "NavLastEvent", map[string]any{"event": d.LastNav})
				}
				ui.Text(c, note).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).LineHeight(1.5)
			})
		})
	})
}

func badgeCode(index int, d *badgeDemo, language string) string {
	key := badgeCodeKey{
		index:       index,
		language:    language,
		disabled:    d.Disabled,
		small:       d.Small,
		noCutout:    d.NoCutout,
		reduced:     d.Reduced,
		useTrailing: d.UseTrailing,
	}
	return d.code.get(key, func() string {
		sz := "badge.BadgeMedium"
		if d.Small {
			sz = "badge.BadgeSmall"
		}
		switch index {
		case 0:
			return fmt.Sprintf(
				"badge.BadgeBox(c, badge.Options{\n    Count: state.Unread, Max: 99, Tone: badge.BadgeBrand,\n    Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n}, func() {\n    ui.Icon(c, icons.Mail()).Size(20, 20)\n})\nbadge.Badge(c, badge.Options{Text: %q, Tone: badge.BadgeAccent})",
				sz, d.NoCutout, d.Disabled, d.Reduced, badgeCopy(language, "InlineRelease"),
			)
		case 1:
			return fmt.Sprintf(
				"badge.BadgeBox(c, badge.Options{\n    Dot: true, Invisible: !state.HasUnread, Tone: badge.BadgeDanger,\n    Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n}, func() {\n    ui.Icon(c, icons.Bell()).Size(20, 20)\n})\nbadge.StatusBadge(c, %q, badge.Options{Presence: badge.PresenceOnline})",
				sz, d.NoCutout, d.Disabled, d.Reduced, badgeCopy(language, "StatusGateway"),
			)
		case 2:
			return fmt.Sprintf(
				"badge.BadgeBox(c, badge.Options{\n    Count: state.Count, ShowZero: state.ShowZero, Invisible: !state.ShowUnread,\n    Tone: badge.BadgeAccent, Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n}, func() {\n    ui.Icon(c, icons.Mail()).Size(20, 20)\n})\ntoggle.Switch(c, &state.ShowUnread, toggle.SwitchOptions{Label: %q})",
				sz, d.NoCutout, d.Disabled, d.Reduced, badgeCopy(language, "VisShowUnread"),
			)
		case 3:
			return fmt.Sprintf(
				"badge.BadgeBox(c, badge.Options{Count: 8, Color: ui.Hex(\"#93c5fd\"), Size: %s, NoCutout: %t, Disabled: %t}, folderIcon)\nbadge.BadgeBox(c, badge.Options{Count: 2, Color: ui.Hex(\"#68b86c\"), Size: %s, NoCutout: %t, Disabled: %t}, calendarIcon)\nbadge.BadgeBox(c, badge.Options{Count: 1, Color: ui.Hex(\"#dc3545\"), Size: %s, NoCutout: %t, Disabled: %t}, alertIcon)",
				sz, d.NoCutout, d.Disabled, sz, d.NoCutout, d.Disabled, sz, d.NoCutout, d.Disabled,
			)
		case 4:
			return fmt.Sprintf(
				"badge.PresenceAvatar(c, badge.PresenceAvatarOptions{\n    Name: \"claude-code CLI\", Icon: icons.Terminal(),\n    Shape: badge.AvatarTile, Presence: state.CLIPresence,\n    Disabled: %t, ReduceMotion: %t,\n})\nbadge.PresenceAvatar(c, badge.PresenceAvatarOptions{\n    Name: \"Aniseed Alpha\", Shape: badge.AvatarCircle,\n    Presence: badge.PresenceOnline, Disabled: %t,\n})",
				d.Disabled, d.Reduced, d.Disabled,
			)
		default:
			field := "IconBadge"
			if d.UseTrailing {
				field = "TrailingBadge"
			}
			return fmt.Sprintf(
				"menubar.MenuBarMenu{\n    ID: \"mail\", Label: %q, Icon: icons.Mail(),\n    Badge: &badge.Options{Count: state.Unread, Tone: badge.BadgeAccent, ReduceMotion: %t},\n}\nsidebar.SidebarNode{\n    ID: \"inbox\", Label: \"Inbox\", Icon: icons.Inbox(),\n    %s: &badge.Options{Count: state.Unread, Tone: badge.BadgeAccent, NoCutout: %t, ReduceMotion: %t},\n}\n// Disabled: %t",
				badgeCopy(language, "NavMenuMail"), d.Reduced, field, d.NoCutout, d.Reduced, d.Disabled,
			)
		}
	})
}

func (s *State) badgeSections(index int) []documentSection {
	d := &s.Badges.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Badges.Modules[index]
	}
	return []documentSection{
		{
			ID:    "usage",
			Title: badgeCopy(s.locale, "Usage"),
			Body: func(c *ui.Context, width float32) {
				s.documentExample(c, documentExampleOptions{
					ID:    "usage",
					Label: badgeCopy(c.Locale(), "Usage"),
					Code:  badgeCode(index, d, c.Locale()),
					Preview: func() {
						maxWidth := float32(580)
						if index == 3 {
							maxWidth = 620
						}
						col := ui.Column(c).MaxWidth(maxWidth).MinWidth(0)
						if index >= 4 {
							col.FillWidth()
						}
						col.Children(func() {
							renderBadge(c, index, d, false)
						})
					},
					Settings: func() {
						locale := c.Locale()
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: badgeCopy(locale, "OptDisabled")})
							if index <= 3 {
								checkbox.Checkbox(c, &d.Small, checkbox.Options{Label: badgeCopy(locale, "OptSmall")})
								checkbox.Checkbox(c, &d.NoCutout, checkbox.Options{Label: badgeCopy(locale, "OptNoCutout")})
							}
							if index != 3 {
								checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: badgeCopy(locale, "OptReduceMotion")})
							}
							if index == 5 {
								checkbox.Checkbox(c, &d.UseTrailing, checkbox.Options{Label: badgeCopy(locale, "OptTrailing")})
								checkbox.Checkbox(c, &d.NoCutout, checkbox.Options{Label: badgeCopy(locale, "OptNoCutout")})
							}
						})
					},
				})
			},
		},
		{
			ID:    "contract",
			Title: badgeCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, badgeCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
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
		Topic:            "badge",
		sourceFile:       "badge.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.badgeSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.badgeSections(index) },
	}
}
