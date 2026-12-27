package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

var badgeIDs = []string{
	"badge-basic",
	"badge-dot",
	"badge-visibility",
	"badge-color",
	"badge-presence",
	"badge-navigation",
}

func badgeIndex(id string) int { return stringIndex(badgeIDs, id) }

type badgeDemo struct {
	Disabled, Small, NoCutout, Reduced *ui.Signal[bool]
	LiveCount                          *ui.Signal[int]
	DotUnread                          *ui.Signal[bool]
	ShowUnread, ShowZero               *ui.Signal[bool]
	UnreadCount                        *ui.Signal[int]
	CLIState                           *ui.Signal[uint8]
	GatewayError                       *ui.Signal[bool]
	SelectedNav, LastNav               *ui.Signal[string]
	InboxUnread                        *ui.Signal[int]
	UseTrailing                        *ui.Signal[bool]
}

type badgeFamily struct {
	initialized              bool
	Forms, Modules, Previews [6]badgeDemo
}

func newBadgeDemo(_ int) badgeDemo {
	return badgeDemo{
		Disabled: ui.NewSignal(false), Small: ui.NewSignal(false), NoCutout: ui.NewSignal(false), Reduced: ui.NewSignal(false),
		LiveCount: ui.NewSignal(12), DotUnread: ui.NewSignal(true),
		ShowUnread: ui.NewSignal(true), UnreadCount: ui.NewSignal(4), ShowZero: ui.NewSignal(false),
		CLIState: ui.NewSignal(uint8(badge.PresenceOnline)), GatewayError: ui.NewSignal(false),
		SelectedNav: ui.NewSignal("inbox"), InboxUnread: ui.NewSignal(4), UseTrailing: ui.NewSignal(true), LastNav: ui.NewSignal(""),
	}
}

func (f *badgeFamily) ensure() *badgeFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i] = newBadgeDemo(i)
		f.Modules[i] = newBadgeDemo(i)
		f.Previews[i] = newBadgeDemo(i)
	}
	f.initialized = true
	return f
}

func badgeCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "badge"+key, args...)
}

func badgeLive(key string, args ...map[string]any) func() string {
	c := ui.Current()
	return func() string { return badgeCopy(c.Locale(), key, args...) }
}

func (d *badgeDemo) sizeOpt() badge.Size {
	if d.Small.Get() {
		return badge.Small
	}
	return badge.Medium
}

func (d *badgeDemo) iconTile(glyph *ui.SVG, label func() string, cutout style.Color, count func() int, opts func(sz badge.Size, noCutout bool) badge.Options) {
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{d.Small.Get(), d.NoCutout.Get()} }, func(cfg [2]bool) {
			sz := badge.Medium
			if cfg[0] {
				sz = badge.Small
			}
			o := opts(sz, cfg[1])
			o.Size = sz
			o.NoCutout = cfg[1]
			o.CutoutColor = func() style.Color { return cutout }
			badge.Box(count, o, func() {
				box := ui.Box().Style(style.Width(36), style.Height(36), style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.SurfaceHover.Alpha(.65)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.75)))
				if label != nil {
					box.Label(label).Tooltip(label)
				}
				box.Children(func() {
					ui.Icon(glyph).Style(style.Width(20), style.Height(20), style.TextColor(style.Palette.Text)).AccessHidden(true)
				})
			}).Disabled(d.Disabled.Get)
		})
	})
}

func badgeActionBtn[S ui.StringValue](text S, ariaLabel func() string, variant button.Variant, disabled func() bool, icon *ui.SVG, onClick func()) {
	btn := button.Button(text, button.Options{
		Style: button.Style{Variant: variant, Size: button.Small},
		Icon:  func() *ui.SVG { return icon },
	}).Disabled(disabled)
	if ariaLabel != nil {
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
	surfaceCutout := style.Palette.Surface
	if compact {
		surfaceCutout = style.Palette.Background
	}

	switch index {
	case 0:
		renderBadgeCount(d, surfaceCutout, compact)
	case 1:
		renderBadgeDot(d, surfaceCutout, compact)
	case 2:
		renderBadgeVisibility(d, surfaceCutout, compact)
	case 3:
		renderBadgeColor(d, surfaceCutout, compact)
	case 4:
		renderBadgePresence(d, surfaceCutout, compact)
	case 5:
		renderBadgeNavigation(d, compact)
	}
}

func renderBadgeCount(d *badgeDemo, surfaceCutout style.Color, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeLive("CornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Inbox(), badgeLive("MailSingle"), surfaceCutout, func() int { return 4 }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Tone: func() badge.Tone { return badge.Accent },
				}
			})

			d.iconTile(icons.Mail(), badgeLive("MailBatch"), surfaceCutout, d.LiveCount.Get, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Tone: func() badge.Tone { return badge.Brand },
				}
			})

			d.iconTile(icons.Mail(), badgeLive("MailOverflow"), surfaceCutout, func() int { return 128 }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Max: 99, Color: func() style.Color { return style.Hex("#c98ee0") },
				}
			})
			if !compact {
				d.iconTile(icons.Bell(), badgeLive("BellLargeCap"), surfaceCutout, func() int { return 1240 }, func(badge.Size, bool) badge.Options {
					return badge.Options{
						Max: 999, Tone: func() badge.Tone { return badge.Danger },
					}
				})
			}
		})

		if !compact {
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				badgeActionBtn("-", badgeLive("Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.LiveCount.Get() <= 0 }, nil, func() {
					d.LiveCount.Set(max(0, d.LiveCount.Peek()-1))
				})
				badgeActionBtn("+", badgeLive("Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.LiveCount.Set(d.LiveCount.Peek() + 1) })
				badgeActionBtn(badgeLive("JumpOverflow"), nil, button.Quiet, d.Disabled.Get, nil, func() { d.LiveCount.Set(108) })
				ui.Text(func() string {
					return badgeCopy(c.Locale(), "LiveCountLabel", map[string]any{"count": d.LiveCount.Get()})
				}).
					Style(caption, style.TextColor(muted))
			})

			ui.Text(badgeLive("InlineHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.DynamicOn(d.sizeOpt, func(sz badge.Size) {
					badge.Text(badgeLive("InlineRelease"), badge.Options{
						Tone: func() badge.Tone { return badge.Accent }, Size: sz,
					}).Disabled(d.Disabled.Get)
				})

				ui.DynamicOn(d.sizeOpt, func(sz badge.Size) {
					badge.Text("v0.10.0", badge.Options{
						Tone: func() badge.Tone { return badge.Brand }, Size: sz,
					}).Disabled(d.Disabled.Get)
				})

				ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(4, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.5)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
					ui.Text(badgeLive("InlineQueue")).Style(caption)
					galleryWithReduced(d.Reduced, func() {
						badge.Count(d.LiveCount.Get, badge.Options{
							Tone: func() badge.Tone { return badge.Neutral }, Size: badge.Small,
						}).Disabled(d.Disabled.Get)
					})
				})
			})
		}
	})
}

func renderBadgeDot(d *badgeDemo, surfaceCutout style.Color, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeLive("DotCornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			dotHidden := func() bool { return !d.DotUnread.Get() }
			d.iconTile(icons.Bell(), badgeLive("DotBell"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Color: func() style.Color { return style.Hex("#c98ee0") },
				}
			})

			d.iconTile(icons.Mail(), badgeLive("DotMail"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.Danger },
				}
			})

			d.iconTile(icons.GitPullRequest(), badgeLive("DotPR"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.Accent },
				}
			})
			if !compact {
				galleryWithReduced(d.Reduced, func() {
					ui.DynamicOn(func() [2]bool { return [2]bool{d.Small.Get(), d.NoCutout.Get()} }, func(cfg [2]bool) {
						sz := badge.Medium
						if cfg[0] {
							sz = badge.Small
						}
						badge.Box(0, badge.Options{
							Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.Brand }, Size: sz,
							CutoutColor: func() style.Color { return surfaceCutout }, NoCutout: cfg[1],
						}, func() {
							badgeActionBtn(badgeLive("DotInboxBtn"), nil, button.Neutral, d.Disabled.Get, icons.Inbox(), toggleFlag(d.DotUnread))
						}).Disabled(d.Disabled.Get)
					})
				})
			}
		})

		if !compact {
			btnLabel := func() string {
				if d.DotUnread.Get() {
					return badgeCopy(c.Locale(), "ClearDot")
				}
				return badgeCopy(c.Locale(), "RestoreDot")
			}
			ui.Row().Children(func() {
				button.Button(btnLabel, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).Disabled(d.Disabled.Get).OnClick(toggleFlag(d.DotUnread))
			})

			ui.Text(badgeLive("DotInlineHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(18), style.Align(style.Center)).Children(func() {
				badge.StatusBadge(badgeLive("StatusGateway"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceOnline }}).Disabled(d.Disabled.Get)
				badge.StatusBadge(badgeLive("StatusSync"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceBusy }}).Disabled(d.Disabled.Get)
				badge.StatusBadge(badgeLive("StatusWebhook"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceError }}).Disabled(d.Disabled.Get)
			})
		}
	})
}

func renderBadgeVisibility(d *badgeDemo, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeLive("VisSwitchHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(20), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Mail(), badgeLive("MailSingle"), surfaceCutout, func() int { return max(1, d.UnreadCount.Get()) }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Invisible: func() bool { return !d.ShowUnread.Get() },
					Color:     func() style.Color { return style.Hex("#c98ee0") },
				}
			})

			galleryWithReduced(d.Reduced, func() {
				toggle.Switch(d.ShowUnread, toggle.SwitchOptions{
					Label: badgeLive("VisShowUnread"),
				}).Disabled(d.Disabled.Get)
			})
		})

		if !compact {
			ui.Text(badgeLive("VisZeroHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(18), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
				ui.DynamicOn(d.ShowZero.Get, func(showZero bool) {
					d.iconTile(icons.Inbox(), badgeLive("MailBatch"), surfaceCutout, d.UnreadCount.Get, func(badge.Size, bool) badge.Options {
						return badge.Options{
							ShowZero: showZero,
							Tone:     func() badge.Tone { return badge.Accent },
						}
					})
				})
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					badgeActionBtn("-", badgeLive("Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() <= 0 }, nil, func() {
						d.UnreadCount.Set(max(0, d.UnreadCount.Peek()-1))
					})
					badgeActionBtn("+", badgeLive("Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.UnreadCount.Set(d.UnreadCount.Peek() + 1) })
					badgeActionBtn(badgeLive("VisResetZero"), nil, button.Quiet, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() == 0 }, nil, func() { d.UnreadCount.Set(0) })
				})
				checkbox.Checkbox(d.ShowZero, checkbox.Options{
					Label: badgeLive("VisShowZero"),
				}).Disabled(d.Disabled.Get)
			})
			ui.Text(badgeLive("VisNote")).Style(caption, style.TextColor(muted), style.LineHeight(1.5))
		}
	})
}

func renderBadgeColor(d *badgeDemo, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeLive("ColorCustomHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		customItems := []struct {
			icon  *ui.SVG
			label func() string
			count int
			hex   string
		}{
			{icons.Folder(), badgeLive("ColorFolder"), 8, "#93c5fd"},
			{icons.Calendar(), badgeLive("ColorCalendar"), 2, "#68b86c"},
			{icons.TriangleAlert(), badgeLive("ColorAlert"), 1, "#dc3545"},
			{icons.Bell(), badgeLive("ColorLilac"), 108, "#d8b4fe"},
			{icons.Server(), badgeLive("ColorCobalt"), 5, "#2563eb"},
		}
		limit := len(customItems)
		if compact {
			limit = 3
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			for _, item := range customItems[:limit] {
				it := item
				d.iconTile(it.icon, it.label, surfaceCutout, func() int { return it.count }, func(badge.Size, bool) badge.Options {
					return badge.Options{
						Color: func() style.Color { return style.Hex(it.hex) },
					}
				})
			}
		})

		if !compact {
			ui.Text(badgeLive("ColorToneHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			tones := []struct {
				label func() string
				tone  badge.Tone
				count int
			}{
				{badgeLive("ToneDanger"), badge.Danger, 3},
				{badgeLive("ToneBrand"), badge.Brand, 12},
				{badgeLive("ToneAccent"), badge.Accent, 8},
				{badgeLive("ToneSuccess"), badge.Success, 2},
				{badgeLive("ToneWarning"), badge.Warning, 5},
				{badgeLive("ToneNeutral"), badge.Neutral, 24},
			}
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, entry := range tones {
					ent := entry
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(5, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.45)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
						ui.Text(ent.label).Style(caption)
						badge.Count(ent.count, badge.Options{
							Tone: func() badge.Tone { return ent.tone }, Size: badge.Small,
						}).Disabled(d.Disabled.Get)
					})
				}
			})
		}
	})
}

func renderBadgePresence(d *badgeDemo, surfaceCutout style.Color, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	gatewayState := func() badge.BadgePresence {
		if d.GatewayError.Get() {
			return badge.PresenceError
		}
		return badge.PresenceOnline
	}
	if compact {
		galleryWithReduced(d.Reduced, func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				badge.PresenceAvatar("claude-code CLI", badge.PresenceAvatarOptions{
					Icon: icons.Terminal, Shape: badge.AvatarTile,
					TileTint:    func() style.Color { return tokens.Get().Accent.Teal.Mark },
					Presence:    func() badge.BadgePresence { return badge.BadgePresence(d.CLIState.Get()) },
					CutoutColor: func() style.Color { return surfaceCutout },
				}).Disabled(d.Disabled.Get)
				badge.PresenceAvatar("Aniseed Alpha", badge.PresenceAvatarOptions{
					Presence:    func() badge.BadgePresence { return badge.PresenceOnline },
					CutoutColor: func() style.Color { return surfaceCutout },
				}).Disabled(d.Disabled.Get)
				badge.PresenceAvatar("Aniseed Beta", badge.PresenceAvatarOptions{
					Presence:    func() badge.BadgePresence { return badge.PresenceOffline },
					CutoutColor: func() style.Color { return surfaceCutout },
				}).Disabled(d.Disabled.Get)
			})
		})
		return
	}

	cardCutout := style.Palette.Background
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
			ui.Text(badgeLive("PresenceNodesHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12), style.Gap(10), style.Radius(8), style.Background(cardCutout), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
				nodes := []struct {
					name     string
					liveName func() string
					detail   func() string
					icon     func() *ui.SVG
					presence func() badge.BadgePresence
				}{
					{"claude-code CLI", nil, func() string {
						locale := c.Locale()
						return badgeCopy(locale, "NodeCLIDesc") + " · " + presenceSubtitle(locale, badge.BadgePresence(d.CLIState.Get()))
					}, icons.Terminal, func() badge.BadgePresence { return badge.BadgePresence(d.CLIState.Get()) }},
					{"", badgeLive("NavItemGateway"), func() string {
						locale := c.Locale()
						return badgeCopy(locale, "NodeServerDesc") + " · " + presenceSubtitle(locale, gatewayState())
					}, icons.Server, gatewayState},
					{"codex-worker", nil, badgeLive("NodeWorkerDesc"), icons.Cpu, func() badge.BadgePresence { return badge.PresenceOffline }},
				}
				for _, node := range nodes {
					nd := node
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
						opts := badge.PresenceAvatarOptions{
							Icon:        nd.icon,
							Shape:       badge.AvatarTile,
							TileTint:    func() style.Color { return tokens.Get().Accent.Teal.Mark },
							Size:        36,
							Presence:    nd.presence,
							CutoutColor: func() style.Color { return cardCutout },
						}
						if nd.liveName != nil {
							badge.PresenceAvatar(nd.liveName, opts).Disabled(d.Disabled.Get)
						} else {
							badge.PresenceAvatar(nd.name, opts).Disabled(d.Disabled.Get)
						}
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							if nd.liveName != nil {
								ui.Text(nd.liveName).Style(paintutil.BodySize(tokens), style.FontWeight(500), style.SingleLine(true))
							} else {
								ui.Text(nd.name).Style(paintutil.BodySize(tokens), style.FontWeight(500), style.SingleLine(true))
							}
							ui.Text(nd.detail).Style(caption, style.TextColor(muted), style.SingleLine(true), style.Ellipsis("…"))
						})
					})
				}
			})

			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				badgeActionBtn(badgeLive("CycleCLI"), nil, button.Neutral, d.Disabled.Get, nil, func() {
					switch badge.BadgePresence(d.CLIState.Peek()) {
					case badge.PresenceOnline:
						d.CLIState.Set(uint8(badge.PresenceBusy))
					case badge.PresenceBusy:
						d.CLIState.Set(uint8(badge.PresenceOffline))
					case badge.PresenceOffline:
						d.CLIState.Set(uint8(badge.PresenceError))
					default:
						d.CLIState.Set(uint8(badge.PresenceOnline))
					}
				})
				badgeActionBtn(badgeLive("ToggleGateway"), nil, button.Quiet, d.Disabled.Get, nil, toggleFlag(d.GatewayError))
			})

			ui.Text(badgeLive("PresenceUsersHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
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
					u := user
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
						badge.PresenceAvatar(u.name, badge.PresenceAvatarOptions{
							Shape:       badge.AvatarCircle,
							Size:        38,
							Presence:    func() badge.BadgePresence { return u.presence },
							CutoutColor: func() style.Color { return cardCutout },
						}).Disabled(d.Disabled.Get)
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(u.name).Style(paintutil.BodySize(tokens), style.FontWeight(500), style.SingleLine(true))
							ui.Text(func() string { return presenceSubtitle(c.Locale(), u.presence) }).Style(caption, style.TextColor(muted), style.SingleLine(true))
						})
					})
				}
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderBadgeNavigation(d *badgeDemo, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	folders := func(label string) {
		galleryWithReduced(d.Reduced, func() {
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				locale := c.Locale()
				inboxBadge := &badge.Item{
					Count:    d.InboxUnread.Get(),
					Tone:     badge.Accent,
					NoCutout: d.NoCutout.Get(),
				}
				sidebarNodes := []sidebar.SidebarNode{
					{
						ID:    "inbox",
						Label: badgeCopy(locale, "NavItemInbox"),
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
				return sidebarNodes
			}, sidebar.Options{
				Label: prop.Str(label), SelectedID: d.SelectedNav.Get,
				ContentPadding: [4]float32{8, 8, 8, 8},
				OnSelect: func(id string) {
					d.SelectedNav.Set(id)
					if !compact {
						d.LastNav.Set("sidebar:" + id)
					}
				},
			}).Disabled(d.Disabled.Get).Style(style.Width(style.Fill), style.Height(style.Fill))
		}, style.Width(style.Fill), style.Height(style.Fill))
	}
	if compact {
		ui.Box().Style(style.Width(220), style.Height(148), style.Radius(8), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
			folders("Mailbox preview")
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14)).Children(func() {
		ui.Text(badgeLive("NavMenuBarHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		menus := func() []menubar.MenuBarMenu {
			locale := c.Locale()
			return []menubar.MenuBarMenu{
				{
					ID:    "mail",
					Label: badgeCopy(locale, "NavMenuMail"),
					Icon:  icons.Mail(),
					Badge: &badge.Item{Count: d.InboxUnread.Get(), Tone: badge.Accent},
					Groups: []menu.MenuGroup{{
						ID: "folders",
						Items: []menu.Entry{
							{
								ID:        "menu-inbox",
								Label:     badgeCopy(locale, "NavItemInbox"),
								Icon:      icons.Inbox(),
								IconBadge: &badge.Item{Count: d.InboxUnread.Get(), Tone: badge.Accent},
								Shortcut:  &menu.MenuShortcut{Hint: "Ctrl+1", Modifiers: ui.Ctrl, Key: ui.Key1},
							},
							{
								ID:    "menu-starred",
								Label: badgeCopy(locale, "NavItemStarred"),
								Icon:  icons.Bookmark(),
								Badge: &badge.Item{Count: 3, Tone: badge.Brand},
							},
							{
								ID:    "menu-alerts",
								Label: badgeCopy(locale, "NavItemAlerts"),
								Icon:  icons.TriangleAlert(),
								Badge: &badge.Item{Count: 1, Tone: badge.Danger},
							},
						},
					}},
				},
				{
					ID:        "nodes",
					Label:     badgeCopy(locale, "NavMenuNodes"),
					Icon:      icons.Terminal(),
					IconBadge: &badge.Item{Presence: badge.PresenceOnline},
					Groups: []menu.MenuGroup{{
						ID: "endpoints",
						Items: []menu.Entry{
							{
								ID:        "node-cli",
								Label:     badgeCopy(locale, "NavItemCLI"),
								Icon:      icons.Terminal(),
								IconBadge: &badge.Item{Presence: badge.PresenceOnline},
							},
							{
								ID:        "node-gateway",
								Label:     badgeCopy(locale, "NavItemGateway"),
								Icon:      icons.Server(),
								IconBadge: &badge.Item{Presence: badge.PresenceOnline},
							},
						},
					}},
				},
				{
					ID:    "activity",
					Label: badgeCopy(locale, "NavMenuActivity"),
					Icon:  icons.Bell(),
					Badge: &badge.Item{Count: 120, Max: 99, Tone: badge.Danger},
					Groups: []menu.MenuGroup{{
						ID: "feed",
						Items: []menu.Entry{
							{
								ID:    "act-mentions",
								Label: badgeCopy(locale, "NavItemMentions"),
								Icon:  icons.Bell(),
								Badge: &badge.Item{Count: 120, Max: 99, Tone: badge.Danger},
							},
							{
								ID:        "act-builds",
								Label:     badgeCopy(locale, "NavItemBuilds"),
								Icon:      icons.Cpu(),
								IconBadge: &badge.Item{Dot: true, Tone: badge.Brand},
							},
						},
					}},
				},
			}
		}
		galleryWithReduced(d.Reduced, func() {
			menubar.MenuBar(ui.NewSignal(""), menus, menubar.Options{
				Label:    prop.Str("Mail and nodes bar"),
				OnAction: d.LastNav.Set,
			}).Disabled(d.Disabled.Get)
		})

		ui.Text(badgeLive("NavSidebarHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Start)).Children(func() {
			ui.Box().Style(style.Width(248), style.Height(156), style.Radius(8), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
				folders("Mail folders")
			})

			ui.Column().Style(style.MinWidth(180), style.Grow(1), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					badgeActionBtn("-", badgeLive("Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.InboxUnread.Get() <= 0 }, nil, func() {
						d.InboxUnread.Set(max(0, d.InboxUnread.Peek()-1))
					})
					badgeActionBtn("+", badgeLive("Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.InboxUnread.Set(d.InboxUnread.Peek() + 1) })
					ui.Text(func() string {
						return badgeCopy(c.Locale(), "LiveCountLabel", map[string]any{"count": d.InboxUnread.Get()})
					}).
						Style(caption, style.TextColor(muted))
				})
				ui.Text(func() string {
					locale := c.Locale()
					if event := d.LastNav.Get(); event != "" {
						return badgeCopy(locale, "NavLastEvent", map[string]any{"event": badgeNavDestination(locale, event)})
					}
					return badgeCopy(locale, "NavNoEvent")
				}).Style(caption, style.TextColor(muted), style.LineHeight(1.5))
			})
		})
	})
}

func badgeNavDestination(locale, event string) string {
	switch event {
	case "sidebar:inbox":
		return badgeCopy(locale, "NavSidebarPrefix") + " · " + badgeCopy(locale, "NavItemInbox")
	case "sidebar:sent":
		return badgeCopy(locale, "NavSidebarPrefix") + " · " + badgeCopy(locale, "NavSent")
	case "sidebar:drafts":
		return badgeCopy(locale, "NavSidebarPrefix") + " · " + badgeCopy(locale, "NavDrafts")
	case "menu-inbox":
		return badgeCopy(locale, "NavMenuMail") + " · " + badgeCopy(locale, "NavItemInbox")
	case "menu-starred":
		return badgeCopy(locale, "NavMenuMail") + " · " + badgeCopy(locale, "NavItemStarred")
	case "menu-alerts":
		return badgeCopy(locale, "NavMenuMail") + " · " + badgeCopy(locale, "NavItemAlerts")
	case "node-cli":
		return badgeCopy(locale, "NavMenuNodes") + " · " + badgeCopy(locale, "NavItemCLI")
	case "node-gateway":
		return badgeCopy(locale, "NavMenuNodes") + " · " + badgeCopy(locale, "NavItemGateway")
	case "act-mentions":
		return badgeCopy(locale, "NavMenuActivity") + " · " + badgeCopy(locale, "NavItemMentions")
	case "act-builds":
		return badgeCopy(locale, "NavMenuActivity") + " · " + badgeCopy(locale, "NavItemBuilds")
	default:
		return event
	}
}

func (s *State) badgeSections(index int) documentDetail {
	s.Badges.ensure()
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
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: badgeLive("OptDisabled")})
					if index <= 3 {
						checkbox.Checkbox(d.Small, checkbox.Options{Label: badgeLive("OptSmall")})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: badgeLive("OptNoCutout")})
					}
					if index != 3 {
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: badgeLive("OptReduceMotion")})
					}
					if index == 5 {
						checkbox.Checkbox(d.UseTrailing, checkbox.Options{Label: badgeLive("OptTrailing")})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: badgeLive("OptNoCutout")})
					}
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Badge-%02d", index+1)),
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
		sections:    func(s *State) documentDetail { return s.badgeSections(index) },
	}
}
