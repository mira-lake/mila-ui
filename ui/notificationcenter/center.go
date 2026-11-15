package notificationcenter

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels supplies localized interface copy. Empty fields use English defaults.
type Labels struct{ Title, All, Unread, MarkRead, MarkUnread, MarkAll, Clear, Empty, CaughtUp, Close string }

// Options configures presentation and host intent handlers. Nil handlers disable
// their actions. OnAction receives an ID, never an old Item snapshot.
type Options struct {
	Labels                 Labels
	Disabled, ReduceMotion bool
	Appearance             *theme.Appearance
	OnIntent               func(Intent)
	OnAction               func(string)
}

type mount struct{ state *State }

// Close dismisses presentation when the trigger unmounts.
func (m *mount) Close() error { m.state.Open = false; m.state.retired = nil; return nil }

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
	var anchor ui.Element
	wrap := ui.Row(c).Shrink(0).Center().Children(func() {
		angle := float32(0)
		if s.Open {
			angle = -12
		}
		anchor = button.Button(c, fmt.Sprintf("%s, %d %s", l.Title, s.UnreadCount(), l.Unread), button.ButtonOptions{Icon: icons.Bell(), IconAngle: angle, Style: button.ButtonStyle{IconOnly: true, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}}).Bind(&s.trigger).Expanded(s.Open)
		anchor.OnClick(func() { s.Open = !s.Open })
		unreadBadge(c, s.UnreadCount(), o.ReduceMotion)
	})
	ui.Local(wrap, "mount", func() mount { return mount{s} })
	if o.Disabled || c.WindowHidden() {
		s.Open = false
	}
	if !s.Open {
		if s.wasOpen && !o.Disabled {
			s.trigger.Focus(c)
		}
		s.wasOpen = false
		s.retired = nil
		return wrap
	}
	for _, r := range s.retired {
		if r != nil && r.root.FocusWithin(c) {
			s.filter.Focus(c)
		}
	}
	s.retired = nil
	w, h := c.Size()
	bounds := anchor.Bounds()
	room := max(bounds.Y, h-bounds.Y-bounds.H) - 24
	panel := ui.PopoverBase(c, anchor, &s.Open, func(panel ui.Element) {
		surface.StylePopover(c, panel, o.Appearance).Width(min(424, max(1, w-24))).MaxHeight(min(590, max(80, room))).Padding(0).Gap(0).Label(l.Title).AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		ui.Column(c).FillWidth().Shrink(0).Padding(16).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, l.Title).FontSize(theme.FontBody).FontWeight(600).Grow(1)
				ui.Text(c, fmt.Sprintf("%d", s.UnreadCount())).TextColor(c.Theme().TextMuted)
				button.IconButton(c, l.Close, icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(func() { s.Open = false; s.trigger.Focus(c) })
			})
			ui.Row(c).FillWidth().Gap(4).Children(func() {
				for _, unread := range []bool{false, true} {
					name := l.All
					if unread {
						name = l.Unread
					}
					variant := button.Quiet
					if s.UnreadOnly == unread {
						variant = button.Neutral
					}
					c.Key(name)
					b := button.Button(c, name, button.ButtonOptions{Style: button.ButtonStyle{Variant: variant, Size: button.Small}}).AccessSelected(s.UnreadOnly == unread)
					if !unread {
						b.Bind(&s.filter)
					}
					b.OnClick(func() { s.UnreadOnly = unread; s.scroll.Y = 0 })
				}
			})
			ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
				action(c, l.MarkAll, len(s.unread) == 0 || o.OnIntent == nil, func() { o.OnIntent(Intent{IDs: slices.Clone(s.unread), Read: true}) })
				action(c, l.Clear, len(s.readIDs) == 0 || o.OnIntent == nil, func() { o.OnIntent(Intent{IDs: slices.Clone(s.readIDs), Remove: true}) })
			})
		})
		ui.Scroll(c).TrackScroll(&s.scroll).FillWidth().MinHeight(0).MaxHeight(max(24, min(430, room-152))).Children(func() {
			ui.Column(c).FillWidth().Padding(4, 8, 8, 8).Gap(2).Children(func() {
				n := 0
				for _, item := range s.items {
					if s.UnreadOnly && item.Read {
						continue
					}
					n++
					c.Key(item.ID)
					renderRow(c, s, item, o, l)
				}
				if n == 0 {
					text := l.Empty
					if s.UnreadOnly {
						text = l.CaughtUp
					}
					ui.Text(c, text).Padding(24, 12).TextColor(c.Theme().TextMuted)
				}
			})
		})
	})
	s.wasOpen = s.Open
	if panel.Dismissed() {
		s.trigger.Focus(c)
	}
	return wrap
}

func action(c *ui.Context, label string, disabled bool, fn func()) {
	c.Key(label)
	button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: disabled}}).OnClick(fn)
}

func renderRow(c *ui.Context, s *State, item Item, o Options, l Labels) {
	r := s.rows[item.ID]
	root := ui.Column(c).Bind(&r.root).FillWidth().MinWidth(0).Padding(8).Gap(6).Radius(8)
	if r.expanded {
		root.Background(c.Theme().SurfaceHover)
	}
	if !o.ReduceMotion && !c.Preferences().ReduceMotion {
		root.Transition(ui.ElementTransition{Height: true, Position: true, Animation: &ui.Animation{Duration: 160 * time.Millisecond}})
	}
	root.Children(func() {
		c.Key("disclosure")
		b := button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).Bind(&r.trigger).FillWidth().MinWidth(0).Padding(2).Gap(10).Label(item.Title).Expanded(r.expanded)
		if item.Read {
			b.Description(l.MarkUnread)
		} else {
			b.Description(l.Unread)
		}
		b.OnClick(func() { r.expanded = !r.expanded })
		b.Children(func() {
			glyph := item.Icon
			if glyph == nil {
				glyph = icons.Bell()
			}
			ui.Icon(c, glyph).Size(18, 18).Shrink(0).TextColor(c.Theme().TextMuted)
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					weight := 500
					if !item.Read {
						weight = 600
					}
					ui.Text(c, item.Title).SingleLine().MinWidth(0).Grow(1).FontWeight(weight)
					if !item.Read {
						ui.Text(c, "•").TextColor(c.Theme().Accent)
					}
					ui.Text(c, item.Time).SingleLine().Shrink(0).FontSize(11).TextColor(c.Theme().TextMuted)
				})
				ui.Text(c, item.Preview).SingleLine().MinWidth(0).FontSize(12).TextColor(c.Theme().TextMuted)
			})
			glyph = icons.ChevronDown()
			if r.expanded {
				glyph = icons.ChevronUp()
			}
			ui.Icon(c, glyph).Size(14, 14).Shrink(0)
		})
		if r.expanded {
			ui.Text(c, item.Title).FontWeight(600).Selectable()
			ui.Text(c, item.Detail).FontSize(12).LineHeight(1.5).Selectable()
			ui.Row(c).FillWidth().Wrap().Padding(0, 0, 0, 22).Gap(4).Children(func() {
				label := l.MarkRead
				if item.Read {
					label = l.MarkUnread
				}
				action(c, label, o.OnIntent == nil, func() { o.OnIntent(Intent{IDs: []string{item.ID}, Read: !item.Read}) })
				if item.Action != "" {
					action(c, item.Action, o.OnAction == nil, func() { o.OnAction(item.ID) })
				}
			})
		}
	})
}
