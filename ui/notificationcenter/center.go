package notificationcenter

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels supplies localized interface copy. Empty fields use English defaults.
type Labels struct {
	Title, All, Unread, MarkRead, MarkUnread, MarkAll, Clear, Empty, CaughtUp, Close string
	// Summary and ReadCount accept a {count} placeholder for accepted facts.
	Summary, ReadCount string
	// Dismiss and View name the compact row actions.
	Dismiss, View string
}

// Options configures presentation and host intent handlers. Nil handlers disable
// their actions. OnAction receives an ID, never an old Item snapshot.
type Options struct {
	Labels                 Labels
	Disabled, ReduceMotion bool
	Appearance             *theme.Appearance
	OnIntent               func(Intent)
	OnAction               func(string)
}

func labels(l Labels) Labels {
	dst := []*string{&l.Title, &l.All, &l.Unread, &l.MarkRead, &l.MarkUnread, &l.MarkAll, &l.Clear, &l.Empty, &l.CaughtUp, &l.Close}
	defaults := []string{"Notifications", "All", "Unread", "Mark read", "Mark unread", "Mark all read", "Clear read", "No notifications", "You're all caught up", "Close notifications"}
	for i, p := range dst {
		if *p == "" {
			*p = defaults[i]
		}
	}
	return l
}

// Center builds a bell with unread badge and an anchored, internally scrolling
// panel. Key each instance before calling. Open/UnreadOnly are presentation only;
// opening, expanding and navigating never mark messages read. Native popover
// dismissal handles outside presses and consumes Escape at this overlay.
func Center(c *ui.Context, s *State, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	l := labels(o.Labels)
	if l.Dismiss == "" {
		l.Dismiss = "Dismiss notification"
	}
	if l.View == "" {
		l.View = "View notification"
	}
	if l.Summary == "" {
		l.Summary = "{count} updates waiting for you"
		if s.UnreadCount() == 1 {
			l.Summary = "One update waiting for you"
		}
	}
	if l.ReadCount == "" {
		l.ReadCount = "{count} read"
	}
	hidden := c.WindowHidden()
	if o.Disabled || hidden {
		s.Open = false
	}

	dark := c.Theme().Dark
	palette := theme.Colors(dark)

	var anchor ui.Element
	wrap := ui.Row(c).Shrink(0).Center().Children(func() {
		angle := float32(0)
		if s.Open {
			angle = -12
		}
		anchor = button.Button(c, fmt.Sprintf("%s, %d %s", l.Title, s.UnreadCount(), l.Unread), button.ButtonOptions{
			Icon:      icons.Bell(),
			IconAngle: angle,
			Style: button.ButtonStyle{
				IconOnly:     true,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
			},
		}).Bind(&s.trigger).Expanded(s.Open).Size(40, 40).Radius(10).Border(1, c.Theme().Border.Alpha(.75))
		if s.Open {
			anchor.Background(c.Theme().SurfaceHover)
		}
		anchor.OnClick(func() { s.Open = !s.Open })
		unreadBadge(c, s.UnreadCount(), o.ReduceMotion)
	})
	mount.Bind(c, wrap, "mount", s, (*State).resetPresentation)
	if !s.Open {
		if s.wasOpen && !o.Disabled && !hidden {
			s.trigger.Focus(c)
		}
		s.resetPresentation()
		return wrap
	}

	s.rowPool = handlepool.For(c)
	markDisabled := len(s.unread) == 0 || o.OnIntent == nil
	clearDisabled := len(s.readIDs) == 0 || o.OnIntent == nil
	batchLostFocus := markDisabled && s.markAll.Focused(c) || clearDisabled && s.clear.Focused(c)
	// The viewport still reports committed focus. Compare it with the rows
	// about to render, even if the host refreshed several times since that frame.
	checkRowFocus := s.viewport.FocusWithin(c)
	keepsRowFocus := false
	w, h := c.Size()
	bounds := anchor.Bounds()
	room := max(bounds.Y, h-bounds.Y-bounds.H) - 24
	chrome := max(float32(150), s.header.Bounds(c).H+s.footer.Bounds(c).H+4)

	panel := ui.PopoverBase(c.Key(overlay.AnchorKey(anchor.ID())), anchor, &s.Open, func(panel ui.Element) {
		panel.Column().Width(min(428, max(1, w-24))).MaxHeight(min(596, max(80, room))).
			MinWidth(0).Padding(0).Gap(0).Radius(theme.RadiusPanel).
			AttachEdgeMargin(12).Margin(6, 0, 0, 0).Label(l.Title).
			AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Border(1, c.Theme().Border.Alpha(.65))

		ui.Column(c).Bind(&s.header).FillWidth().Shrink(0).Padding(14, 16, 12, 16).Gap(10).
			BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.45)).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, l.Title).FontSize(15).FontWeight(600).SingleLine()
					summary := strings.ReplaceAll(l.Summary, "{count}", fmt.Sprint(s.UnreadCount()))
					if s.UnreadCount() == 0 {
						summary = l.CaughtUp
					}
					ui.Text(c, summary).FontSize(12).TextColor(c.Theme().TextMuted).SingleLine()
				})
				button.IconButton(c, l.Close, icons.X(), button.ButtonStyle{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				}).Size(26, 26).Radius(6).TextColor(c.Theme().TextMuted).OnClick(func() {
					s.Open = false
					s.trigger.Focus(c)
				})
			})

			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Shrink(0).Padding(2).Gap(2).Radius(8).
					Background(palette.Inset).Border(1, c.Theme().Border.Alpha(.45)).Children(func() {
					renderViewFilter(c, s, palette, dark, false, l.All, o.ReduceMotion)
					renderViewFilter(c, s, palette, dark, true, l.Unread, o.ReduceMotion)
				})
				ui.Box(c).Grow(1).MinWidth(0)
				c.Key("mark-all")
				button.Button(c, l.MarkAll, button.ButtonOptions{
					Icon: icons.CheckCheck(),
					Style: button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						Disabled:     markDisabled,
						ReduceMotion: o.ReduceMotion,
					},
				}).Bind(&s.markAll).FontSize(12).Radius(7).TextColor(palette.Secondary).OnClick(func() {
					o.OnIntent(Intent{IDs: slices.Clone(s.unread), Read: true})
				})
			})
		})

		ui.Scroll(c).Bind(&s.viewport).Label(l.Title).Scrollbars(true).KeepScrollbars(true).
			TrackScroll(&s.scroll).FillWidth().MinHeight(0).MaxHeight(max(24, min(432, room-chrome))).Children(func() {
			ui.Column(c).FillWidth().Padding(8, 10).Gap(2).Children(func() {
				n := 0
				groupCount := 0
				lastGroup := ""
				moving := false
				revealVisible := false
				for _, item := range s.items {
					if s.UnreadOnly && item.Read {
						continue
					}
					if item.Group != "" && (n == 0 || item.Group != lastGroup) {
						c.Key("group-" + strconv.Itoa(groupCount) + "-" + item.Group)
						groupCount++
						topPad := float32(10)
						if n == 0 {
							topPad = 4
						}
						ui.Row(c).FillWidth().Padding(topPad, 12, 4, 12).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Text(c, item.Group).FontSize(11).FontWeight(600).TextColor(palette.Tertiary).SingleLine()
							ui.Box(c).Grow(1).Height(1).Background(c.Theme().Border.Alpha(.3)).AccessHidden(true)
						})
					}
					lastGroup = item.Group
					n++
					r := s.rows[item.ID]
					if checkRowFocus && !keepsRowFocus {
						keepsRowFocus = r.root.FocusWithin(c)
					}
					revealVisible = revealVisible || s.revealID == item.ID && r.expanded
					c.Key(item.ID)
					moving = renderRow(c, s, r, item, o, l) || moving
				}
				if !revealVisible {
					s.revealID = ""
					s.revealFinal = false
				}
				s.detailChanging = moving
				if n == 0 {
					renderEmptyState(c, s, palette, l)
				}
			})
		})

		ui.Row(c).Bind(&s.footer).FillWidth().Shrink(0).Padding(8, 14, 8, 16).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.45)).Children(func() {
			ui.Text(c, strings.ReplaceAll(l.ReadCount, "{count}", fmt.Sprint(len(s.readIDs)))).
				FontSize(12).TextColor(c.Theme().TextMuted).SingleLine().Grow(1)
			button.Button(c, l.Clear, button.ButtonOptions{
				Style: button.ButtonStyle{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     clearDisabled,
					ReduceMotion: o.ReduceMotion,
				},
			}).Bind(&s.clear).FontSize(12).Radius(7).TextColor(c.Theme().TextMuted).OnClick(func() {
				o.OnIntent(Intent{IDs: slices.Clone(s.readIDs), Remove: true})
			})
		})
	})
	s.wasOpen = s.Open
	if panel.Dismissed() {
		if !panel.PressedOutside() {
			s.trigger.Focus(c)
		}
	} else if batchLostFocus || checkRowFocus && !keepsRowFocus {
		s.filter.Focus(c)
	}
	return wrap
}

func renderViewFilter(c *ui.Context, s *State, palette theme.Palette, dark, unread bool, name string, reduced bool) {
	key := "view-all"
	if unread {
		key = "view-unread"
	}
	c.Key(key)
	selected := s.UnreadOnly == unread
	b := button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: reduced,
	}).Height(26).MinWidth(52).Padding(0, 10).Gap(5).Radius(6).
		AlignItems(ui.Center).Justify(ui.Center).Label(name).AccessSelected(selected)

	weight := 500
	fg := c.Theme().TextMuted
	if selected {
		weight = 600
		fg = c.Theme().Text
		activeBg := c.Theme().Background
		if dark {
			activeBg = c.Theme().SurfaceHover
		}
		b.Background(activeBg).Border(1, c.Theme().Border.Alpha(.6))
	} else if !b.Hovered() && !b.Pressed() {
		b.Border(1, ui.Transparent)
	} else {
		fg = palette.Secondary
	}
	if !unread {
		b.Bind(&s.filter)
	}
	b.Children(func() {
		ui.Text(c, name).FontSize(12).FontWeight(weight).TextColor(fg).SingleLine()
		if unread && s.UnreadCount() > 0 {
			pillBg := c.Theme().Text.Alpha(.08)
			pillFg := palette.Secondary
			if selected {
				pillBg = c.Theme().Accent.Alpha(.15)
				pillFg = c.Theme().Accent
			}
			ui.Text(c, badge.FormatBadgeCount(s.UnreadCount(), 0)).
				FontSize(10).FontWeight(600).LineHeight(1).
				Padding(2, 5).Radius(99).Background(pillBg).TextColor(pillFg).AccessHidden(true)
		}
	})
	b.OnClick(func() {
		s.UnreadOnly = unread
		s.scroll.Y = 0
		s.revealID = ""
	})
}

func renderEmptyState(c *ui.Context, s *State, palette theme.Palette, l Labels) {
	text := l.Empty
	glyph := icons.Inbox()
	ink := c.Theme().TextMuted
	wellBg := c.Theme().Surface
	wellBorder := c.Theme().Border.Alpha(.45)
	if s.UnreadOnly {
		text = l.CaughtUp
		if len(s.items) > 0 {
			glyph = icons.CheckCircle2()
			ink = c.Theme().Success
			wellBg = c.Theme().Success.Alpha(.1)
			wellBorder = c.Theme().Success.Alpha(.22)
		}
	}
	ui.Column(c).FillWidth().Padding(32, 20).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Box(c).Size(36, 36).Radius(10).Center().Background(wellBg).Border(1, wellBorder).AccessHidden(true).Children(func() {
			ui.Icon(c, glyph).Size(18, 18).TextColor(ink)
		})
		ui.Text(c, text).FontSize(13).FontWeight(500).TextColor(palette.Secondary).TextAlign(ui.Center)
	})
}
