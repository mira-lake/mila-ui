package notificationcenter

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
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

type mount struct{ state *State }

// Close dismisses presentation when the trigger unmounts.
func (m *mount) Close() error {
	m.state.resetPresentation()
	return nil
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
	var anchor ui.Element
	wrap := ui.Row(c).Shrink(0).Center().Children(func() {
		angle := float32(0)
		if s.Open {
			angle = -12
		}
		anchor = button.Button(c, fmt.Sprintf("%s, %d %s", l.Title, s.UnreadCount(), l.Unread), button.ButtonOptions{Icon: icons.Bell(), IconAngle: angle, Style: button.ButtonStyle{IconOnly: true, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}}).Bind(&s.trigger).Expanded(s.Open).Size(40, 40).Radius(10).Border(1, c.Theme().Border.Alpha(.7))
		anchor.OnClick(func() { s.Open = !s.Open })
		unreadBadge(c, s.UnreadCount(), o.ReduceMotion)
	})
	ui.Local(wrap, "mount", func() mount { return mount{s} })
	if !s.Open {
		if s.wasOpen && !o.Disabled && !hidden {
			s.trigger.Focus(c)
		}
		s.resetPresentation()
		return wrap
	}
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
	panel := ui.PopoverBase(c, anchor, &s.Open, func(panel ui.Element) {
		panel.Column().Width(min(424, max(1, w-24))).MaxHeight(min(590, max(80, room))).MinWidth(0).Padding(0).Gap(0).Radius(theme.RadiusPanel).AttachEdgeMargin(12).Margin(6, 0, 0, 0).Label(l.Title).AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Border(1, c.Theme().Border.Alpha(.5))
		ui.Column(c).FillWidth().Shrink(0).Padding(18, 20, 14, 20).Gap(4).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, l.Title).FontSize(theme.FontSection).FontWeight(600)
				ui.Text(c, fmt.Sprint(s.UnreadCount())).FontSize(11).TextColor(c.Theme().TextMuted).Padding(2, 6).Radius(5).Background(c.Theme().Surface)
				ui.Box(c).Grow(1)
				button.IconButton(c, l.Close, icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}).Size(24, 24).TextColor(c.Theme().TextMuted).OnClick(func() { s.Open = false; s.trigger.Focus(c) })
			})
			summary := strings.ReplaceAll(l.Summary, "{count}", fmt.Sprint(s.UnreadCount()))
			if s.UnreadCount() == 0 {
				summary = l.CaughtUp
			}
			ui.Text(c, summary).FontSize(12).TextColor(c.Theme().TextMuted)
			ui.Row(c).FillWidth().Gap(4).Margin(12, 0, 0, 0).Children(func() {
				for _, unread := range []bool{false, true} {
					name := l.All
					key := "view-all"
					if unread {
						name = l.Unread
						key = "view-unread"
					}
					c.Key(key)
					b := button.Button(c, name, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}}).FontSize(12).MinWidth(58).BorderWidth(0).AccessSelected(s.UnreadOnly == unread)
					if s.UnreadOnly == unread {
						b.Background(c.Theme().Surface).TextColor(c.Theme().Text)
					} else {
						b.TextColor(c.Theme().TextMuted)
					}
					if !unread {
						b.Bind(&s.filter)
					}
					b.OnClick(func() { s.UnreadOnly = unread; s.scroll.Y = 0; s.revealID = "" })
				}
				ui.Box(c).Grow(1).MinWidth(0)
				c.Key("mark-all")
				button.Button(c, l.MarkAll, button.ButtonOptions{Icon: icons.CheckCheck(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: markDisabled, ReduceMotion: o.ReduceMotion}}).Bind(&s.markAll).FontSize(12).TextColor(c.Theme().TextMuted).OnClick(func() { o.OnIntent(Intent{IDs: slices.Clone(s.unread), Read: true}) })
			})
		})
		ui.Scroll(c).Bind(&s.viewport).Label(l.Title).Scrollbars(true).KeepScrollbars(true).TrackScroll(&s.scroll).FillWidth().MinHeight(0).MaxHeight(max(24, min(414, room-164))).Children(func() {
			ui.Column(c).FillWidth().Padding(8, 10).Gap(2).Children(func() {
				n := 0
				moving := false
				revealVisible := false
				for _, item := range s.items {
					if s.UnreadOnly && item.Read {
						continue
					}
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
					text := l.Empty
					if s.UnreadOnly {
						text = l.CaughtUp
					}
					ui.Text(c, text).Padding(24, 12).TextColor(c.Theme().TextMuted)
				}
			})
		})
		ui.Row(c).FillWidth().Shrink(0).Padding(8, 16, 8, 20).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
			ui.Text(c, strings.ReplaceAll(l.ReadCount, "{count}", fmt.Sprint(len(s.readIDs)))).FontSize(12).TextColor(c.Theme().TextMuted).Grow(1)
			button.Button(c, l.Clear, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: clearDisabled, ReduceMotion: o.ReduceMotion}}).Bind(&s.clear).FontSize(12).TextColor(c.Theme().TextMuted).OnClick(func() { o.OnIntent(Intent{IDs: slices.Clone(s.readIDs), Remove: true}) })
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

func renderRow(c *ui.Context, s *State, r *rowState, item Item, o Options, l Labels) bool {
	moving := false
	root := ui.Column(c).Bind(&r.root).Role(ui.RoleGroup).Label(item.Title).FillWidth().MinWidth(0).Padding(10, 12).Gap(0).Radius(10)
	if r.expanded {
		root.Background(c.Theme().Text.Alpha(.035))
	}
	transition := ui.ElementTransition{Position: true, Duration: 180 * time.Millisecond, Enter: &ui.Motion{Y: 4, Opacity: 0}, Exit: &ui.Motion{Opacity: 0}, ExitDuration: 100 * time.Millisecond}
	if o.ReduceMotion || c.Preferences().ReduceMotion || s.detailChanging {
		// Keep the transition registered while detail layout moves. Removing it
		// would make the previous transition snapshot appear to leave the tree.
		transition.Duration = -1
		transition.ExitDuration = -1
		transition.Enter = nil
		transition.Exit = nil
	}
	root.Transition(transition)
	root.Children(func() {
		showActions := root.Hovered() || r.root.FocusWithin(c)
		if showActions && !r.expanded {
			root.Background(c.Theme().Text.Alpha(.025))
		}
		var b ui.Element
		c.Key("header")
		ui.Row(c).FillWidth().MinWidth(0).Children(func() {
			c.Key("disclosure")
			b = button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).FillWidth().MinWidth(0).MinHeight(36).Padding(0).Gap(12).Label(item.Title).Background(ui.Transparent).BorderWidth(0).Expanded(r.expanded)
			if item.Read {
				b.Description(l.MarkUnread)
			} else {
				b.Description(l.Unread)
			}
			b.OnClick(func() {
				r.expanded = !r.expanded
				s.detailChanging = true
				s.revealID = ""
				s.revealFinal = false
				if r.expanded {
					s.revealID = item.ID
				}
			})
			b.Children(func() {
				glyph := item.Icon
				if glyph == nil {
					glyph = icons.Bell()
				}
				ui.Box(c).Size(28, 28).Shrink(0).Center().Children(func() { ui.Icon(c, glyph).Size(18, 18).TextColor(itemInk(c, item.Tone)) })
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
						weight := 400
						if !item.Read {
							weight = 500
						}
						title := ui.Text(c, item.Title).MinWidth(0).Shrink(1).FontSize(13).FontWeight(weight)
						if !r.expanded {
							title.SingleLine()
						}
						if !item.Read {
							ui.Text(c, "•").FontSize(12).Shrink(0).TextColor(c.Theme().Text).AccessHidden(true)
						}
					})
					ui.Text(c, item.Preview).SingleLine().MinWidth(0).FontSize(12).TextColor(c.Theme().TextMuted)
				})
				// Reserve the toolbar's footprint so hover never moves copy or time.
				ui.Box(c).Size(76, 24).Shrink(0).AccessHidden(true)
				ui.Text(c, item.Time).Width(48).Shrink(0).SingleLine().FontSize(11).TextAlign(ui.End).TextColor(c.Theme().TextMuted)
			})
			// This toolbar is a sibling of the disclosure, never a nested button.
			c.Key("actions")
			toolbar := ui.Row(c).Absolute().Right(60).TopPercent(50).TranslatePercent(0, -50).Gap(2).AlignItems(ui.Center).Disabled(!showActions).DimDisabled(false).AccessHidden(!showActions)
			if !showActions {
				toolbar.Opacity(0)
			}
			toolbar.Children(func() {
				label := l.MarkRead
				if item.Read {
					label = l.MarkUnread
				}
				readLostFocus := rowIcon(c, "read", label, readIcon(item.Read), o.OnIntent == nil, o.ReduceMotion, func() { o.OnIntent(Intent{IDs: []string{item.ID}, Read: !item.Read}) })
				dismissLostFocus := rowIcon(c, "dismiss", l.Dismiss, icons.X(), o.OnIntent == nil, o.ReduceMotion, func() { o.OnIntent(Intent{IDs: []string{item.ID}, Remove: true}) })
				label = item.Action
				if label == "" {
					label = l.View
				}
				viewLostFocus := rowIcon(c, "view", label, icons.ArrowUpRight(), o.OnAction == nil || item.Action == "", o.ReduceMotion, func() { o.OnAction(item.ID) })
				if readLostFocus || dismissLostFocus || viewLostFocus {
					b.Focus()
				}
			})
		})
		target := float32(0)
		if r.expanded {
			target = 1
		}
		var progress float32
		if o.ReduceMotion || c.Preferences().ReduceMotion {
			progress = b.Jump("detail-open", target)
		} else {
			progress = b.AnimateTo("detail-open", target, ui.Animation{Duration: 180 * time.Millisecond})
		}
		moving = progress != target
		if r.expanded || progress > 0 {
			c.Key("details")
			clip := ui.Column(c).FillWidth().MinWidth(0).ClipY().Shrink(0).Disabled(!r.expanded).DimDisabled(false).AccessHidden(!r.expanded)
			var inner ui.Element
			clip.Children(func() {
				inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 0, 0, 40).Gap(10).Children(func() {
					ui.Text(c, item.Detail).FontSize(12).LineHeight(1.6).Selectable()
				})
			})
			if progress < 1 {
				clip.Height(progress * inner.Bounds().H)
			}
			inner.Opacity(max(0, min(1, progress*1.5)))
		}
	})
	if s.revealID == item.ID && r.expanded {
		revealExpanded(c, s, r, moving)
	}
	return moving
}

// rowIcon reports whether an action that owned focus is now disabled.
func rowIcon(c *ui.Context, key, label string, glyph *ui.SVG, disabled, reduced bool, fn func()) bool {
	c.Key(key)
	b := button.IconButton(c, label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: disabled, ReduceMotion: reduced}).Size(24, 24).Padding(0).OnClick(fn)
	focused := b.Focused()
	if !b.Hovered() && !focused {
		b.TextColor(c.Theme().TextMuted)
	}
	return disabled && focused
}

func itemInk(c *ui.Context, tone Tone) ui.Color {
	switch tone {
	case Success:
		return c.Theme().Success
	case Warning:
		return c.Theme().Warning
	case Danger:
		return c.Theme().Danger
	default:
		return c.Theme().TextMuted
	}
}

func readIcon(read bool) *ui.SVG {
	if read {
		return icons.Mail()
	}
	return icons.Check()
}
