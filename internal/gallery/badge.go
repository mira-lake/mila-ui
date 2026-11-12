package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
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
	CLIState     mila.BadgePresence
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
	Forms, Previews [6]badgeDemo
}

func newBadgeDemo(index int) badgeDemo {
	_ = index
	return badgeDemo{
		LiveCount:   12,
		DotUnread:   true,
		ShowUnread:  true,
		UnreadCount: 4,
		CLIState:    mila.PresenceOnline,
		SelectedNav: "inbox",
		InboxUnread: 4,
	}
}

func newBadgeFamily() badgeFamily {
	var f badgeFamily
	for i := range f.Forms {
		f.Forms[i] = newBadgeDemo(i)
		f.Previews[i] = newBadgeDemo(i)
	}
	return f
}

func badgeCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "badge"+key, args...)
}

func (d *badgeDemo) sizeOpt() mila.BadgeSize {
	if d.Small {
		return mila.BadgeSmall
	}
	return mila.BadgeMedium
}

func badgeIconTile(c *ui.Context, glyph *ui.SVG, label string, cutout ui.Color, o mila.BadgeOptions) {
	t := c.Theme()
	o.CutoutColor = cutout
	mila.BadgeBox(c, o, func() {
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


func badgeActionBtn(c *ui.Context, text, ariaLabel string, variant mila.Variant, disabled bool, icon *ui.SVG, onClick func()) {
	btn := mila.Button(c, text, mila.ButtonOptions{
		Style: mila.ButtonStyle{Variant: variant, Size: mila.Small, Disabled: disabled},
		Icon:  icon,
	})
	if ariaLabel != "" {
		btn.Label(ariaLabel)
	}
	btn.OnClick(onClick)
}

func presenceSubtitle(locale string, p mila.BadgePresence) string {
	switch p {
	case mila.PresenceOnline:
		return badgeCopy(locale, "PresenceOnline")
	case mila.PresenceBusy:
		return badgeCopy(locale, "PresenceBusy")
	case mila.PresenceError:
		return badgeCopy(locale, "PresenceError")
	default:
		return badgeCopy(locale, "PresenceOffline")
	}
}

func renderBadge(c *ui.Context, index int, d *badgeDemo, compact bool) {
	locale := c.Locale()
	t := c.Theme()
	muted := t.TextMuted
	surfaceCutout := t.Surface
	if compact {
		surfaceCutout = t.Background
	}

	switch index {
	case 0: // Badge-01: Count and Overflow Badge
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			if !compact {
				ui.Text(c, badgeCopy(locale, "CornerHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			}
			ui.Row(c).Wrap().Gap(22).Padding(6, 4).AlignItems(ui.Center).Children(func() {
				c.Key("single")
				badgeIconTile(c, icons.Inbox(), badgeCopy(locale, "MailSingle"), surfaceCutout, mila.BadgeOptions{
					Count: 4, Tone: mila.BadgeAccent, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				c.Key("live")
				badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailBatch"), surfaceCutout, mila.BadgeOptions{
					Count: d.LiveCount, Tone: mila.BadgeBrand, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				c.Key("overflow99")
				badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailOverflow"), surfaceCutout, mila.BadgeOptions{
					Count: 128, Max: 99, Color: ui.Hex("#c98ee0"), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				if !compact {
					c.Key("overflow999")
					badgeIconTile(c, icons.Bell(), badgeCopy(locale, "BellLargeCap"), surfaceCutout, mila.BadgeOptions{
						Count: 1240, Max: 999, Tone: mila.BadgeDanger, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
					})
				}
			})

			if !compact {
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), mila.Neutral, d.Disabled || d.LiveCount <= 0, nil, func() {
						if d.LiveCount > 0 {
							d.LiveCount--
						}
					})
					badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), mila.Neutral, d.Disabled, nil, func() { d.LiveCount++ })
					badgeActionBtn(c, badgeCopy(locale, "JumpOverflow"), "", mila.Quiet, d.Disabled, nil, func() { d.LiveCount = 108 })
					ui.Text(c, badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.LiveCount})).
						FontSize(mila.FontCaption).TextColor(muted)
				})

				ui.Text(c, badgeCopy(locale, "InlineHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
				ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
					c.Key("pill-new")
					mila.Badge(c, mila.BadgeOptions{Text: badgeCopy(locale, "InlineRelease"), Tone: mila.BadgeAccent, Size: d.sizeOpt(), Disabled: d.Disabled})
					c.Key("pill-ver")
					mila.Badge(c, mila.BadgeOptions{Text: "v0.8.3", Tone: mila.BadgeBrand, Size: d.sizeOpt(), Disabled: d.Disabled})
					c.Key("pill-queue")
					ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(4, 10).Radius(6).Background(t.SurfaceHover.Alpha(.5)).Border(1, t.Border).Children(func() {
						ui.Text(c, badgeCopy(locale, "InlineQueue")).FontSize(mila.FontCaption)
						mila.Badge(c, mila.BadgeOptions{Count: d.LiveCount, Tone: mila.BadgeNeutral, Size: mila.BadgeSmall, Disabled: d.Disabled})
					})
				})
			}
		})

	case 1: // Badge-02: Dot Notification Badge
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			if !compact {
				ui.Text(c, badgeCopy(locale, "DotCornerHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			}
			ui.Row(c).Wrap().Gap(22).Padding(6, 4).AlignItems(ui.Center).Children(func() {
				c.Key("bell-dot")
				badgeIconTile(c, icons.Bell(), badgeCopy(locale, "DotBell"), surfaceCutout, mila.BadgeOptions{
					Dot: true, Invisible: !d.DotUnread, Color: ui.Hex("#c98ee0"), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				c.Key("mail-dot")
				badgeIconTile(c, icons.Mail(), badgeCopy(locale, "DotMail"), surfaceCutout, mila.BadgeOptions{
					Dot: true, Invisible: !d.DotUnread, Tone: mila.BadgeDanger, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				c.Key("pr-dot")
				badgeIconTile(c, icons.GitPullRequest(), badgeCopy(locale, "DotPR"), surfaceCutout, mila.BadgeOptions{
					Dot: true, Invisible: !d.DotUnread, Tone: mila.BadgeAccent, Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				if !compact {
					c.Key("btn-dot")
					mila.BadgeBox(c, mila.BadgeOptions{
						Dot: true, Invisible: !d.DotUnread, Tone: mila.BadgeBrand, Size: d.sizeOpt(), CutoutColor: surfaceCutout, NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
					}, func() {
						badgeActionBtn(c, badgeCopy(locale, "DotInboxBtn"), "", mila.Neutral, d.Disabled, icons.Inbox(), func() { d.DotUnread = !d.DotUnread })
					})
				}
			})

			if !compact {
				btnLabel := badgeCopy(locale, "ClearDot")
				if !d.DotUnread {
					btnLabel = badgeCopy(locale, "RestoreDot")
				}
				ui.Row(c).Children(func() {
					badgeActionBtn(c, btnLabel, "", mila.Quiet, d.Disabled, nil, func() { d.DotUnread = !d.DotUnread })
				})

				ui.Text(c, badgeCopy(locale, "DotInlineHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
				ui.Row(c).Wrap().Gap(18).AlignItems(ui.Center).Children(func() {
					mila.StatusBadge(c, badgeCopy(locale, "StatusGateway"), mila.BadgeOptions{Presence: mila.PresenceOnline, Disabled: d.Disabled})
					mila.StatusBadge(c, badgeCopy(locale, "StatusSync"), mila.BadgeOptions{Presence: mila.PresenceBusy, Disabled: d.Disabled})
					mila.StatusBadge(c, badgeCopy(locale, "StatusWebhook"), mila.BadgeOptions{Presence: mila.PresenceError, Disabled: d.Disabled})
				})
			}
		})

	case 2: // Badge-03: Badge Visibility and Zero
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			if !compact {
				ui.Text(c, badgeCopy(locale, "VisSwitchHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			}
			ui.Row(c).Wrap().Gap(20).Padding(6, 4).AlignItems(ui.Center).Children(func() {
				c.Key("vis-mail")
				badgeIconTile(c, icons.Mail(), badgeCopy(locale, "MailSingle"), surfaceCutout, mila.BadgeOptions{
					Count:        max(1, d.UnreadCount),
					Invisible:    !d.ShowUnread,
					Color:        ui.Hex("#c98ee0"),
					Size:         d.sizeOpt(),
					NoCutout:     d.NoCutout,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				c.Key("vis-switch")
				mila.Switch(c, &d.ShowUnread, mila.SwitchOptions{
					Label:        badgeCopy(locale, "VisShowUnread"),
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
			})

			if !compact {
				ui.Text(c, badgeCopy(locale, "VisZeroHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
				ui.Row(c).Wrap().Gap(18).Padding(6, 4).AlignItems(ui.Center).Children(func() {
					c.Key("zero-mail")
					badgeIconTile(c, icons.Inbox(), badgeCopy(locale, "MailBatch"), surfaceCutout, mila.BadgeOptions{
						Count:        d.UnreadCount,
						ShowZero:     d.ShowZero,
						Tone:         mila.BadgeAccent,
						Size:         d.sizeOpt(),
						NoCutout:     d.NoCutout,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
					})
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), mila.Neutral, d.Disabled || d.UnreadCount <= 0, nil, func() {
							if d.UnreadCount > 0 {
								d.UnreadCount--
							}
						})
						badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), mila.Neutral, d.Disabled, nil, func() { d.UnreadCount++ })
						badgeActionBtn(c, badgeCopy(locale, "VisResetZero"), "", mila.Quiet, d.Disabled || d.UnreadCount == 0, nil, func() { d.UnreadCount = 0 })
					})
					mila.Checkbox(c, &d.ShowZero, mila.CheckboxOptions{
						Label:    badgeCopy(locale, "VisShowZero"),
						Disabled: d.Disabled,
					})
				})
				ui.Text(c, badgeCopy(locale, "VisNote")).FontSize(mila.FontCaption).TextColor(muted).LineHeight(1.5)
			}
		})

	case 3: // Badge-04: Colored Badge
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			if !compact {
				ui.Text(c, badgeCopy(locale, "ColorCustomHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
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
					badgeIconTile(c, item.icon, item.label, surfaceCutout, mila.BadgeOptions{
						Count: item.count, Color: ui.Hex(item.hex), Size: d.sizeOpt(), NoCutout: d.NoCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
					})
				}
			})

			if !compact {
				ui.Text(c, badgeCopy(locale, "ColorToneHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
				tones := []struct {
					key   string
					label string
					tone  mila.BadgeTone
					count int
				}{
					{"danger", badgeCopy(locale, "ToneDanger"), mila.BadgeDanger, 3},
					{"brand", badgeCopy(locale, "ToneBrand"), mila.BadgeBrand, 12},
					{"accent", badgeCopy(locale, "ToneAccent"), mila.BadgeAccent, 8},
					{"success", badgeCopy(locale, "ToneSuccess"), mila.BadgeSuccess, 2},
					{"warning", badgeCopy(locale, "ToneWarning"), mila.BadgeWarning, 5},
					{"neutral", badgeCopy(locale, "ToneNeutral"), mila.BadgeNeutral, 24},
				}
				ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
					for _, entry := range tones {
						c.Key(entry.key)
						ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(5, 10).Radius(6).
							Background(t.SurfaceHover.Alpha(.45)).Border(1, t.Border).Children(func() {
							ui.Text(c, entry.label).FontSize(mila.FontCaption)
							mila.Badge(c, mila.BadgeOptions{Count: entry.count, Tone: entry.tone, Size: mila.BadgeSmall, Disabled: d.Disabled})
						})
					}
				})
			}
		})

	case 4: // Badge-05: Online and Service Presence Badge
		gatewayState := mila.PresenceOnline
		if d.GatewayError {
			gatewayState = mila.PresenceError
		}
		if compact {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
					Name: "claude-code CLI", Icon: icons.Terminal(), Shape: mila.AvatarTile,
					Presence: d.CLIState, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
					Name: "Aniseed Alpha", Presence: mila.PresenceOnline, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
				mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
					Name: "Aniseed Beta", Presence: mila.PresenceOffline, CutoutColor: surfaceCutout, Disabled: d.Disabled, ReduceMotion: d.Reduced,
				})
			})
			return
		}

		cardCutout := t.Background
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			ui.Text(c, badgeCopy(locale, "PresenceNodesHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(10).Radius(8).
				Background(cardCutout).Border(1, t.Border).Children(func() {
				nodes := []struct {
					key      string
					name     string
					detail   string
					icon     *ui.SVG
					presence mila.BadgePresence
				}{
					{"cli", "claude-code CLI", badgeCopy(locale, "NodeCLIDesc") + " · " + presenceSubtitle(locale, d.CLIState), icons.Terminal(), d.CLIState},
					{"gateway", "NavItemGateway", badgeCopy(locale, "NodeServerDesc") + " · " + presenceSubtitle(locale, gatewayState), icons.Server(), gatewayState},
					{"worker", "codex-worker", badgeCopy(locale, "NodeWorkerDesc"), icons.Cpu(), mila.PresenceOffline},
				}
				for _, node := range nodes {
					c.Key(node.key)
					ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
						mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
							Name:         node.name,
							Icon:         node.icon,
							Shape:        mila.AvatarTile,
							Size:         36,
							Presence:     node.presence,
							CutoutColor:  cardCutout,
							Disabled:     d.Disabled,
							ReduceMotion: d.Reduced,
						})
						ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
							ui.Text(c, node.name).FontSize(mila.FontBody).FontWeight(500).SingleLine()
							ui.Text(c, node.detail).FontSize(mila.FontCaption).TextColor(muted).SingleLine().Ellipsis("…")
						})
					})
				}
			})

			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				badgeActionBtn(c, badgeCopy(locale, "CycleCLI"), "", mila.Neutral, d.Disabled, nil, func() {
					switch d.CLIState {
					case mila.PresenceOnline:
						d.CLIState = mila.PresenceBusy
					case mila.PresenceBusy:
						d.CLIState = mila.PresenceOffline
					case mila.PresenceOffline:
						d.CLIState = mila.PresenceError
					default:
						d.CLIState = mila.PresenceOnline
					}
				})
				badgeActionBtn(c, badgeCopy(locale, "ToggleGateway"), "", mila.Quiet, d.Disabled, nil, func() { d.GatewayError = !d.GatewayError })
			})

			ui.Text(c, badgeCopy(locale, "PresenceUsersHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			ui.Column(c).FillWidth().MaxWidth(320).MinWidth(0).Padding(10, 12).Gap(12).Radius(8).
				Background(cardCutout).Border(1, t.Border).Children(func() {
				users := []struct {
					key      string
					name     string
					presence mila.BadgePresence
				}{
					{"remy", "Aniseed Alpha", mila.PresenceOnline},
					{"travis", "Aniseed Beta", mila.PresenceOffline},
					{"cindy", "Aniseed Gamma", mila.PresenceOnline},
				}
				for _, user := range users {
					c.Key(user.key)
					ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
						mila.PresenceAvatar(c, mila.PresenceAvatarOptions{
							Name:         user.name,
							Shape:        mila.AvatarCircle,
							Size:         38,
							Presence:     user.presence,
							CutoutColor:  cardCutout,
							Disabled:     d.Disabled,
							ReduceMotion: d.Reduced,
						})
						ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
							ui.Text(c, user.name).FontSize(mila.FontBody).FontWeight(500).SingleLine()
							ui.Text(c, presenceSubtitle(locale, user.presence)).FontSize(mila.FontCaption).TextColor(muted).SingleLine()
						})
					})
				}
			})
		})

	case 5: // Badge-06: Menu and Sidebar Badges
		inboxBadge := &mila.BadgeOptions{
			Count:        d.InboxUnread,
			Tone:         mila.BadgeAccent,
			NoCutout:     d.NoCutout,
			ReduceMotion: d.Reduced,
		}
		sidebarNodes := []mila.SidebarNode{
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
				mila.Sidebar(c, sidebarNodes, mila.SidebarOptions{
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
			ui.Text(c, badgeCopy(locale, "NavMenuBarHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			menus := []mila.MenuBarMenu{
				{
					ID:    "mail",
					Label: badgeCopy(locale, "NavMenuMail"),
					Icon:  icons.Mail(),
					Badge: &mila.BadgeOptions{Count: d.InboxUnread, Tone: mila.BadgeAccent},
					Groups: []mila.MenuGroup{{
						ID: "folders",
						Items: []mila.MenuEntry{
							{
								ID:        "menu-inbox",
								Label:     badgeCopy(locale, "NavItemInbox"),
								Icon:      icons.Inbox(),
								IconBadge: &mila.BadgeOptions{Count: d.InboxUnread, Tone: mila.BadgeAccent},
								Shortcut:  &mila.MenuShortcut{Hint: "Ctrl+1", Modifiers: ui.Ctrl, Key: ui.Key1},
							},
							{
								ID:    "menu-starred",
								Label: badgeCopy(locale, "NavItemStarred"),
								Icon:  icons.Bookmark(),
								Badge: &mila.BadgeOptions{Count: 3, Tone: mila.BadgeBrand},
							},
							{
								ID:    "menu-alerts",
								Label: badgeCopy(locale, "NavItemAlerts"),
								Icon:  icons.TriangleAlert(),
								Badge: &mila.BadgeOptions{Count: 1, Tone: mila.BadgeDanger},
							},
						},
					}},
				},
				{
					ID:        "nodes",
					Label:     badgeCopy(locale, "NavMenuNodes"),
					Icon:      icons.Terminal(),
					IconBadge: &mila.BadgeOptions{Presence: mila.PresenceOnline},
					Groups: []mila.MenuGroup{{
						ID: "endpoints",
						Items: []mila.MenuEntry{
							{
								ID:        "node-cli",
								Label:     badgeCopy(locale, "NavItemCLI"),
								Icon:      icons.Terminal(),
								IconBadge: &mila.BadgeOptions{Presence: mila.PresenceOnline},
							},
							{
								ID:        "node-gateway",
								Label:     badgeCopy(locale, "NavItemGateway"),
								Icon:      icons.Server(),
								IconBadge: &mila.BadgeOptions{Presence: mila.PresenceOnline},
							},
						},
					}},
				},
				{
					ID:    "activity",
					Label: badgeCopy(locale, "NavMenuActivity"),
					Icon:  icons.Bell(),
					Badge: &mila.BadgeOptions{Count: 120, Max: 99, Tone: mila.BadgeDanger},
					Groups: []mila.MenuGroup{{
						ID: "feed",
						Items: []mila.MenuEntry{
							{
								ID:    "act-mentions",
								Label: badgeCopy(locale, "NavItemMentions"),
								Icon:  icons.Bell(),
								Badge: &mila.BadgeOptions{Count: 120, Max: 99, Tone: mila.BadgeDanger},
							},
							{
								ID:        "act-builds",
								Label:     badgeCopy(locale, "NavItemBuilds"),
								Icon:      icons.Cpu(),
								IconBadge: &mila.BadgeOptions{Dot: true, Tone: mila.BadgeBrand},
							},
						},
					}},
				},
			}
			mila.MenuBar(c, &d.OpenMenuID, menus, mila.MenuBarOptions{
				Label:    "Mail and nodes bar",
				Disabled: d.Disabled,
				OnAction: func(id string) {
					d.LastNav = id
				},
			})

			ui.Text(c, badgeCopy(locale, "NavSidebarHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Width(248).Height(156).Radius(8).Background(t.Background).Border(1, t.Border).Clip().Children(func() {
					mila.Sidebar(c, sidebarNodes, mila.SidebarOptions{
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
						badgeActionBtn(c, "-", badgeCopy(locale, "Decrease"), mila.Neutral, d.Disabled || d.InboxUnread <= 0, nil, func() {
							if d.InboxUnread > 0 {
								d.InboxUnread--
							}
						})
						badgeActionBtn(c, "+", badgeCopy(locale, "Increase"), mila.Neutral, d.Disabled, nil, func() { d.InboxUnread++ })
						ui.Text(c, badgeCopy(locale, "LiveCountLabel", map[string]any{"count": d.InboxUnread})).
							FontSize(mila.FontCaption).TextColor(muted)
					})
					note := badgeCopy(locale, "NavNoEvent")
					if d.LastNav != "" {
						note = badgeCopy(locale, "NavLastEvent", map[string]any{"event": d.LastNav})
					}
					ui.Text(c, note).FontSize(mila.FontCaption).TextColor(muted).LineHeight(1.5)
				})
			})
		})
	}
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
		sz := "mila.BadgeMedium"
		if d.Small {
			sz = "mila.BadgeSmall"
		}
		switch index {
		case 0:
			return fmt.Sprintf(
				"mila.BadgeBox(c, mila.BadgeOptions{\n    Count: state.Unread, Max: 99, Tone: mila.BadgeBrand,\n    Size: %s, NoCutout: %t, Disabled: %t,\n}, func() {\n    ui.Icon(c, icons.Mail()).Size(20, 20)\n})\nmila.Badge(c, mila.BadgeOptions{Text: %q, Tone: mila.BadgeAccent})",
				sz, d.NoCutout, d.Disabled, badgeCopy(language, "InlineRelease"),
			)
		case 1:
			return fmt.Sprintf(
				"mila.BadgeBox(c, mila.BadgeOptions{\n    Dot: true, Invisible: !state.HasUnread, Tone: mila.BadgeDanger,\n    Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n}, func() {\n    ui.Icon(c, icons.Bell()).Size(20, 20)\n})\nmila.StatusBadge(c, %q, mila.BadgeOptions{Presence: mila.PresenceOnline})",
				sz, d.NoCutout, d.Disabled, d.Reduced, badgeCopy(language, "StatusGateway"),
			)
		case 2:
			return fmt.Sprintf(
				"mila.BadgeBox(c, mila.BadgeOptions{\n    Count: state.Count, ShowZero: state.ShowZero, Invisible: !state.ShowUnread,\n    Tone: mila.BadgeAccent, Size: %s, NoCutout: %t, Disabled: %t, ReduceMotion: %t,\n}, func() {\n    ui.Icon(c, icons.Mail()).Size(20, 20)\n})\nmila.Switch(c, &state.ShowUnread, mila.SwitchOptions{Label: %q})",
				sz, d.NoCutout, d.Disabled, d.Reduced, badgeCopy(language, "VisShowUnread"),
			)
		case 3:
			return fmt.Sprintf(
				"mila.BadgeBox(c, mila.BadgeOptions{Count: 8, Color: ui.Hex(\"#93c5fd\"), Size: %s, NoCutout: %t, Disabled: %t}, folderIcon)\nmila.BadgeBox(c, mila.BadgeOptions{Count: 2, Color: ui.Hex(\"#68b86c\"), Size: %s, NoCutout: %t, Disabled: %t}, calendarIcon)\nmila.BadgeBox(c, mila.BadgeOptions{Count: 1, Color: ui.Hex(\"#dc3545\"), Size: %s, NoCutout: %t, Disabled: %t}, alertIcon)",
				sz, d.NoCutout, d.Disabled, sz, d.NoCutout, d.Disabled, sz, d.NoCutout, d.Disabled,
			)
		case 4:
			return fmt.Sprintf(
				"mila.PresenceAvatar(c, mila.PresenceAvatarOptions{\n    Name: \"claude-code CLI\", Icon: icons.Terminal(),\n    Shape: mila.AvatarTile, Presence: state.CLIPresence,\n    Disabled: %t, ReduceMotion: %t,\n})\nmila.PresenceAvatar(c, mila.PresenceAvatarOptions{\n    Name: \"Aniseed Alpha\", Shape: mila.AvatarCircle,\n    Presence: mila.PresenceOnline, Disabled: %t,\n})",
				d.Disabled, d.Reduced, d.Disabled,
			)
		default:
			field := "IconBadge"
			if d.UseTrailing {
				field = "TrailingBadge"
			}
			return fmt.Sprintf(
				"mila.MenuBarMenu{\n    ID: \"mail\", Label: %q, Icon: icons.Mail(),\n    Badge: &mila.BadgeOptions{Count: state.Unread, Tone: mila.BadgeAccent},\n}\nmila.SidebarNode{\n    ID: \"inbox\", Label: \"Inbox\", Icon: icons.Inbox(),\n    %s: &mila.BadgeOptions{Count: state.Unread, Tone: mila.BadgeAccent, NoCutout: %t},\n}\n// Disabled: %t",
				badgeCopy(language, "NavMenuMail"), field, d.NoCutout, d.Disabled,
			)
		}
	})
}

func (s *State) badgeSections(index int) []documentSection {
	d := &s.Badges.Forms[index]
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
						ui.Column(c).FillWidth().MaxWidth(580).MinWidth(0).Children(func() {
							renderBadge(c, index, d, false)
						})
					},
					Settings: func() {
						locale := c.Locale()
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: badgeCopy(locale, "OptDisabled")})
							if index <= 3 {
								mila.Checkbox(c, &d.Small, mila.CheckboxOptions{Label: badgeCopy(locale, "OptSmall")})
								mila.Checkbox(c, &d.NoCutout, mila.CheckboxOptions{Label: badgeCopy(locale, "OptNoCutout")})
							}
							if index == 1 || index == 2 || index == 4 {
								mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: badgeCopy(locale, "OptReduceMotion")})
							}
							if index == 5 {
								mila.Checkbox(c, &d.UseTrailing, mila.CheckboxOptions{Label: badgeCopy(locale, "OptTrailing")})
								mila.Checkbox(c, &d.NoCutout, mila.CheckboxOptions{Label: badgeCopy(locale, "OptNoCutout")})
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
				ui.Text(c, badgeCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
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
		Doc:              "docs/badge.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.badgeSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.badgeSections(index) },
	}
}
