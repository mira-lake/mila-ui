package gallery

import (
	"fmt"
	"slices"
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
	CLIState                           *ui.Signal[uint8]
	GatewayError                       *ui.Signal[bool]
	SelectedNav, LastNav               *ui.Signal[string]
	InboxUnread                        *ui.Signal[int]
	UseTrailing                        *ui.Signal[bool]
	code                               exampleCodeCache
}

type badgeFamily struct {
	Forms, Modules, Previews [6]badgeDemo
}

func newBadgeDemo(_ int) badgeDemo {
	return badgeDemo{
		Disabled: ui.NewSignal(false), Small: ui.NewSignal(false), NoCutout: ui.NewSignal(false), Reduced: ui.NewSignal(false),
		LiveCount: ui.NewSignal(12), DotUnread: ui.NewSignal(true),
		ShowUnread: ui.NewSignal(true), UnreadCount: ui.NewSignal(4), ShowZero: ui.NewSignal(false),
		CLIState: ui.NewSignal(uint8(badge.PresenceOnline)), GatewayError: ui.NewSignal(false),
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

func (d *badgeDemo) iconTile(glyph *ui.SVG, label string, cutout style.Color, count func() int, opts func(sz badge.Size, noCutout bool) badge.Options) {
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{d.Small.Get(), d.NoCutout.Get()} }, func(cfg [2]bool) {
			sz := badge.BadgeMedium
			if cfg[0] {
				sz = badge.BadgeSmall
			}
			o := opts(sz, cfg[1])
			o.Size = sz
			o.NoCutout = cfg[1]
			o.CutoutColor = func() style.Color { return cutout }
			badge.BadgeBox(count, o, func() {
				box := ui.Box().Style(style.Width(36), style.Height(36), style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.SurfaceHover.Alpha(.65)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.75)))
				if label != "" {
					box.Label(label).Tooltip(label)
				}
				box.Children(func() {
					ui.Icon(glyph).Style(style.Width(20), style.Height(20), style.TextColor(style.Palette.Text)).AccessHidden(true)
				})
			}).Disabled(d.Disabled.Get)
		})
	})
}

func badgeActionBtn(text string, ariaLabel string, variant button.Variant, disabled func() bool, icon *ui.SVG, onClick func()) {
	btn := button.Button(text, button.Options{
		Style: button.Style{Variant: variant, Size: button.Small},
		Icon:  func() *ui.SVG { return icon },
	}).Disabled(disabled)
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
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "CornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Inbox(), badgeCopy(locale, "MailSingle"), surfaceCutout, func() int { return 4 }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Tone: func() badge.Tone { return badge.BadgeAccent },
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "MailBatch"), surfaceCutout, d.LiveCount.Get, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Tone: func() badge.Tone { return badge.BadgeBrand },
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "MailOverflow"), surfaceCutout, func() int { return 128 }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Max: 99, Color: func() style.Color { return style.Hex("#c98ee0") },
				}
			})
			if !compact {
				d.iconTile(icons.Bell(), badgeCopy(locale, "BellLargeCap"), surfaceCutout, func() int { return 1240 }, func(badge.Size, bool) badge.Options {
					return badge.Options{
						Max: 999, Tone: func() badge.Tone { return badge.BadgeDanger },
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
				ui.DynamicOn(d.sizeOpt, func(sz badge.Size) {
					badge.Text(badgeCopy(locale, "InlineRelease"), badge.Options{
						Tone: func() badge.Tone { return badge.BadgeAccent }, Size: sz,
					}).Disabled(d.Disabled.Get)
				})

				ui.DynamicOn(d.sizeOpt, func(sz badge.Size) {
					badge.Text("v0.10.0", badge.Options{
						Tone: func() badge.Tone { return badge.BadgeBrand }, Size: sz,
					}).Disabled(d.Disabled.Get)
				})

				ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(4, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.5)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
					ui.Text(badgeCopy(locale, "InlineQueue")).Style(caption)
					galleryWithReduced(d.Reduced, func() {
						badge.Count(d.LiveCount.Get, badge.Options{
							Tone: func() badge.Tone { return badge.BadgeNeutral }, Size: badge.BadgeSmall,
						}).Disabled(d.Disabled.Get)
					})
				})
			})
		}
	})
}

func renderBadgeDot(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "DotCornerHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(22), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			dotHidden := func() bool { return !d.DotUnread.Get() }
			d.iconTile(icons.Bell(), badgeCopy(locale, "DotBell"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Color: func() style.Color { return style.Hex("#c98ee0") },
				}
			})

			d.iconTile(icons.Mail(), badgeCopy(locale, "DotMail"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.BadgeDanger },
				}
			})

			d.iconTile(icons.GitPullRequest(), badgeCopy(locale, "DotPR"), surfaceCutout, nil, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.BadgeAccent },
				}
			})
			if !compact {
				galleryWithReduced(d.Reduced, func() {
					ui.DynamicOn(func() [2]bool { return [2]bool{d.Small.Get(), d.NoCutout.Get()} }, func(cfg [2]bool) {
						sz := badge.BadgeMedium
						if cfg[0] {
							sz = badge.BadgeSmall
						}
						badge.BadgeBox(0, badge.Options{
							Dot: true, Invisible: dotHidden, Tone: func() badge.Tone { return badge.BadgeBrand }, Size: sz,
							CutoutColor: func() style.Color { return surfaceCutout }, NoCutout: cfg[1],
						}, func() {
							badgeActionBtn(badgeCopy(locale, "DotInboxBtn"), "", button.Neutral, d.Disabled.Get, icons.Inbox(), toggleFlag(d.DotUnread))
						}).Disabled(d.Disabled.Get)
					})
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
				button.Button(btnLabel, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).Disabled(d.Disabled.Get).OnClick(toggleFlag(d.DotUnread))
			})

			ui.Text(badgeCopy(locale, "DotInlineHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Row().Style(style.Wrap(true), style.Gap(18), style.Align(style.Center)).Children(func() {
				badge.StatusBadge(badgeCopy(locale, "StatusGateway"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceOnline }}).Disabled(d.Disabled.Get)
				badge.StatusBadge(badgeCopy(locale, "StatusSync"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceBusy }}).Disabled(d.Disabled.Get)
				badge.StatusBadge(badgeCopy(locale, "StatusWebhook"), badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceError }}).Disabled(d.Disabled.Get)
			})
		}
	})
}

func renderBadgeVisibility(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	ui.Column().Style(style.MinWidth(0), style.Gap(16)).Children(func() {
		if !compact {
			ui.Text(badgeCopy(locale, "VisSwitchHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
		}
		ui.Row().Style(style.Wrap(true), style.Gap(20), style.Padding(6, 4), style.Align(style.Center)).Children(func() {
			d.iconTile(icons.Mail(), badgeCopy(locale, "MailSingle"), surfaceCutout, func() int { return max(1, d.UnreadCount.Get()) }, func(badge.Size, bool) badge.Options {
				return badge.Options{
					Invisible: func() bool { return !d.ShowUnread.Get() },
					Color:     func() style.Color { return style.Hex("#c98ee0") },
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
				ui.DynamicOn(d.ShowZero.Get, func(showZero bool) {
					d.iconTile(icons.Inbox(), badgeCopy(locale, "MailBatch"), surfaceCutout, d.UnreadCount.Get, func(badge.Size, bool) badge.Options {
						return badge.Options{
							ShowZero: showZero,
							Tone:     func() badge.Tone { return badge.BadgeAccent },
						}
					})
				})
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					badgeActionBtn("-", badgeCopy(locale, "Decrease"), button.Neutral, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() <= 0 }, nil, func() {
						d.UnreadCount.Set(max(0, d.UnreadCount.Peek()-1))
					})
					badgeActionBtn("+", badgeCopy(locale, "Increase"), button.Neutral, d.Disabled.Get, nil, func() { d.UnreadCount.Set(d.UnreadCount.Peek() + 1) })
					badgeActionBtn(badgeCopy(locale, "VisResetZero"), "", button.Quiet, func() bool { return d.Disabled.Get() || d.UnreadCount.Get() == 0 }, nil, func() { d.UnreadCount.Set(0) })
				})
				checkbox.Checkbox(d.ShowZero, checkbox.Options{
					Label: prop.Str(badgeCopy(locale, "VisShowZero")),
				}).Disabled(d.Disabled.Get)
			})
			ui.Text(badgeCopy(locale, "VisNote")).Style(caption, style.TextColor(muted), style.LineHeight(1.5))
		}
	})
}

func renderBadgeColor(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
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
				it := item
				d.iconTile(it.icon, it.label, surfaceCutout, func() int { return it.count }, func(badge.Size, bool) badge.Options {
					return badge.Options{
						Color: func() style.Color { return style.Hex(it.hex) },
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
					ent := entry
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(5, 10), style.Radius(6), style.Background(style.Palette.SurfaceHover.Alpha(.45)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
						ui.Text(ent.label).Style(caption)
						badge.Count(ent.count, badge.Options{
							Tone: func() badge.Tone { return ent.tone }, Size: badge.BadgeSmall,
						}).Disabled(d.Disabled.Get)
					})
				}
			})
		}
	})
}

func renderBadgePresence(d *badgeDemo, locale string, surfaceCutout style.Color, compact bool) {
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
			ui.Text(badgeCopy(locale, "PresenceNodesHeading")).Style(caption, style.FontWeight(600), style.TextColor(muted))
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12), style.Gap(10), style.Radius(8), style.Background(cardCutout), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
				nodes := []struct {
					name     string
					detail   func() string
					icon     func() *ui.SVG
					presence func() badge.BadgePresence
				}{
					{"claude-code CLI", func() string {
						return badgeCopy(locale, "NodeCLIDesc") + " · " + presenceSubtitle(locale, badge.BadgePresence(d.CLIState.Get()))
					}, icons.Terminal, func() badge.BadgePresence { return badge.BadgePresence(d.CLIState.Get()) }},
					{badgeCopy(locale, "NavItemGateway"), func() string {
						return badgeCopy(locale, "NodeServerDesc") + " · " + presenceSubtitle(locale, gatewayState())
					}, icons.Server, gatewayState},
					{"codex-worker", func() string { return badgeCopy(locale, "NodeWorkerDesc") }, icons.Cpu, func() badge.BadgePresence { return badge.PresenceOffline }},
				}
				for _, node := range nodes {
					nd := node
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
						badge.PresenceAvatar(nd.name, badge.PresenceAvatarOptions{
							Icon:        nd.icon,
							Shape:       badge.AvatarTile,
							Size:        36,
							Presence:    nd.presence,
							CutoutColor: func() style.Color { return cardCutout },
						}).Disabled(d.Disabled.Get)
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(nd.name).Style(paintutil.BodySize(tokens), style.FontWeight(500), style.SingleLine(true))
							ui.Text(nd.detail).Style(caption, style.TextColor(muted), style.SingleLine(true), style.Ellipsis("…"))
						})
					})
				}
			})

			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				badgeActionBtn(badgeCopy(locale, "CycleCLI"), "", button.Neutral, d.Disabled.Get, nil, func() {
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
				badgeActionBtn(badgeCopy(locale, "ToggleGateway"), "", button.Quiet, d.Disabled.Get, nil, toggleFlag(d.GatewayError))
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
							ui.Text(presenceSubtitle(locale, u.presence)).Style(caption, style.TextColor(muted), style.SingleLine(true))
						})
					})
				}
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderBadgeNavigation(d *badgeDemo, locale string, compact bool) {
	tokens := theme.TokensOf()
	caption := paintutil.CaptionSize(tokens)
	muted := style.Palette.TextMuted
	folders := func(label string) {
		galleryWithReduced(d.Reduced, func() {
			sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
				inboxBadge := &badge.Item{
					Count:    d.InboxUnread.Get(),
					Tone:     badge.BadgeAccent,
					NoCutout: d.NoCutout.Get(),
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
		}, style.Width(style.Fill), style.Height(style.Fill))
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
					Badge: &badge.Item{Count: d.InboxUnread.Get(), Tone: badge.BadgeAccent},
					Groups: []menu.MenuGroup{{
						ID: "folders",
						Items: []menu.Entry{
							{
								ID:        "menu-inbox",
								Label:     badgeCopy(locale, "NavItemInbox"),
								Icon:      icons.Inbox(),
								IconBadge: &badge.Item{Count: d.InboxUnread.Get(), Tone: badge.BadgeAccent},
								Shortcut:  &menu.MenuShortcut{Hint: "Ctrl+1", Modifiers: ui.Ctrl, Key: ui.Key1},
							},
							{
								ID:    "menu-starred",
								Label: badgeCopy(locale, "NavItemStarred"),
								Icon:  icons.Bookmark(),
								Badge: &badge.Item{Count: 3, Tone: badge.BadgeBrand},
							},
							{
								ID:    "menu-alerts",
								Label: badgeCopy(locale, "NavItemAlerts"),
								Icon:  icons.TriangleAlert(),
								Badge: &badge.Item{Count: 1, Tone: badge.BadgeDanger},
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
					Badge: &badge.Item{Count: 120, Max: 99, Tone: badge.BadgeDanger},
					Groups: []menu.MenuGroup{{
						ID: "feed",
						Items: []menu.Entry{
							{
								ID:    "act-mentions",
								Label: badgeCopy(locale, "NavItemMentions"),
								Icon:  icons.Bell(),
								Badge: &badge.Item{Count: 120, Max: 99, Tone: badge.BadgeDanger},
							},
							{
								ID:        "act-builds",
								Label:     badgeCopy(locale, "NavItemBuilds"),
								Icon:      icons.Cpu(),
								IconBadge: &badge.Item{Dot: true, Tone: badge.BadgeBrand},
							},
						},
					}},
				},
			}
		}
		galleryWithReduced(d.Reduced, func() {
			menubar.MenuBar(ui.NewSignal(""), menus, menubar.Options{
				Label:        "Mail and nodes bar",
				DisabledFunc: d.Disabled.Get,
				OnAction:     d.LastNav.Set,
			})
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
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		sz := "badge.BadgeMedium"
		if key.small {
			sz = "badge.BadgeSmall"
		}
		switch index {
		case 0:
			return fmt.Sprintf(
				"badge.BadgeBox(state.Unread.Get, badge.Options{\n    Max: 99, Tone: func() badge.Tone { return badge.BadgeBrand },\n    Size: %s, NoCutout: %t,\n}, func() {\n    ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))\n}).Disabled(%t)\nbadge.Text(%q, badge.Options{Tone: func() badge.Tone { return badge.BadgeAccent }})",
				sz, key.noCutout, key.disabled, badgeCopy(language, "InlineRelease"),
			)
		case 1:
			return fmt.Sprintf(
				"badge.BadgeBox(0, badge.Options{\n    Dot: true, Invisible: func() bool { return !state.HasUnread.Get() },\n    Tone: func() badge.Tone { return badge.BadgeDanger }, Size: %s, NoCutout: %t,\n}, func() {\n    ui.Icon(icons.Bell()).Style(style.Width(20), style.Height(20))\n}).Disabled(%t)\nbadge.StatusBadge(%q, badge.Options{Presence: func() badge.BadgePresence { return badge.PresenceOnline }})",
				sz, key.noCutout, key.disabled, badgeCopy(language, "StatusGateway"),
			)
		case 2:
			return fmt.Sprintf(
				"badge.BadgeBox(state.Count.Get, badge.Options{\n    ShowZero: state.ShowZero.Peek(), Invisible: func() bool { return !state.ShowUnread.Get() },\n    Tone: func() badge.Tone { return badge.BadgeAccent }, Size: %s, NoCutout: %t,\n}, func() {\n    ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))\n}).Disabled(%t)\ntoggle.Switch(state.ShowUnread, toggle.SwitchOptions{Label: %q})",
				sz, key.noCutout, key.disabled, badgeCopy(language, "VisShowUnread"),
			)
		case 3:
			return fmt.Sprintf(
				"badge.BadgeBox(8, badge.Options{Color: func() style.Color { return style.Hex(\"#93c5fd\") }, Size: %s, NoCutout: %t}, folderIcon).Disabled(%t)\nbadge.BadgeBox(2, badge.Options{Color: func() style.Color { return style.Hex(\"#68b86c\") }, Size: %s, NoCutout: %t}, calendarIcon).Disabled(%t)\nbadge.BadgeBox(1, badge.Options{Color: func() style.Color { return style.Hex(\"#dc3545\") }, Size: %s, NoCutout: %t}, alertIcon).Disabled(%t)",
				sz, key.noCutout, key.disabled, sz, key.noCutout, key.disabled, sz, key.noCutout, key.disabled,
			)
		case 4:
			return fmt.Sprintf(
				"badge.PresenceAvatar(\"claude-code CLI\", badge.PresenceAvatarOptions{\n    Icon: icons.Terminal, Shape: badge.AvatarTile,\n    Presence: state.CLIPresence.Get,\n}).Disabled(%t)\nbadge.PresenceAvatar(\"Aniseed Alpha\", badge.PresenceAvatarOptions{\n    Shape: badge.AvatarCircle, Presence: func() badge.BadgePresence { return badge.PresenceOnline },\n}).Disabled(%t)",
				key.disabled, key.disabled,
			)
		default:
			field := "IconBadge"
			if key.useTrailing {
				field = "TrailingBadge"
			}
			return fmt.Sprintf(`menubar.MenuBar(state.OpenMenuID, func() []menubar.MenuBarMenu {
    return []menubar.MenuBarMenu{{
        ID: "mail", Label: %q, Icon: icons.Mail(), Groups: mailGroups,
        Badge: &badge.Item{Count: state.Unread.Get(), Tone: badge.BadgeAccent},
    }}
}, menubar.Options{Disabled: %t, OnAction: handleMailAction})
sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
    return []sidebar.SidebarNode{{
        ID: "inbox", Label: "Inbox", Icon: icons.Inbox(),
        %s: &badge.Item{Count: state.Unread.Get(), Tone: badge.BadgeAccent, NoCutout: %t},
    }}, sidebar.Options{SelectedID: state.Folder.Get(), OnSelect: state.Folder.Set, Disabled: %t}
}).Style(style.Width(248), style.Height(156))`,
				badgeCopy(language, "NavMenuMail"), key.disabled, field, key.noCutout, key.disabled)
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
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptDisabled"))})
					if index <= 3 {
						checkbox.Checkbox(d.Small, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptSmall"))})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptNoCutout"))})
					}
					if index != 3 {
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptReduceMotion"))})
					}
					if index == 5 {
						checkbox.Checkbox(d.UseTrailing, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptTrailing"))})
						checkbox.Checkbox(d.NoCutout, checkbox.Options{Label: prop.Str(badgeCopy(locale, "OptNoCutout"))})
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
