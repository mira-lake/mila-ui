package notificationcenter

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type (
	groupHeaderKey      string
	triggerLateStateKey struct{}
)

// Labels supplies localized interface copy. Empty fields use the current locale.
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
	OnIntent               func(Intent)
	OnAction               func(string)
}

func labels(c *ui.Context, l Labels) Labels {
	for _, field := range []struct {
		value *string
		key   string
	}{
		{&l.Title, "notificationCenterTitle"},
		{&l.All, "notificationCenterAll"},
		{&l.Unread, "notificationCenterUnread"},
		{&l.MarkRead, "notificationCenterMarkRead"},
		{&l.MarkUnread, "notificationCenterMarkUnread"},
		{&l.MarkAll, "notificationCenterMarkAll"},
		{&l.Clear, "notificationCenterClear"},
		{&l.Empty, "notificationCenterEmpty"},
		{&l.CaughtUp, "notificationCenterCaughtUp"},
		{&l.Close, "notificationCenterClose"},
		{&l.Dismiss, "notificationCenterDismiss"},
		{&l.View, "notificationCenterView"},
	} {
		if *field.value == "" {
			*field.value = i18n.Text(c, field.key, nil)
		}
	}
	return l
}

func countLabel(c *ui.Context, label, key string, count int) string {
	if label != "" {
		return strings.ReplaceAll(label, "{count}", fmt.Sprint(count))
	}
	return i18n.Text(c, key, map[string]any{"count": count})
}

// Center builds a bell with unread badge and an anchored, internally scrolling
// panel. Key each instance before calling. Open/UnreadOnly are presentation only;
// opening, expanding and navigating never mark messages read. Native popover
// dismissal handles outside presses and consumes Escape at this overlay.
func Center(c *ui.Context, s *State, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	l := labels(c, o.Labels)
	tok := theme.TokensOf(c)

	var anchor ui.Element
	var available func() bool
	wrap := ui.Row(c).Size(40, 40).Shrink(0).Center()
	lateDisabled := ui.Local(wrap, triggerLateStateKey{}, func() bool { return false })
	mount.Bind(c, wrap, "mount", s, (*State).resetPresentation)
	wrap.Children(func() {
		label := i18n.Text(c, "notificationCenterTrigger", map[string]any{
			"title": l.Title, "count": s.UnreadCount(), "unread": l.Unread,
		})
		style := button.Style{IconOnly: true, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}
		anchor = button.StyleButton(c, ui.ButtonBase(c), style).Label(label).Bind(&s.trigger).Size(40, 40).Radius(tok.Radius.Control)
		available = overlay.WatchAnchor(c, anchor, &s.Open, s.resetPresentation)
		anchor.Expanded(s.Open).Tooltip(label)
		disabledNow := anchor.IsDisabled()
		if disabledNow {
			*lateDisabled = true
		}
		deferLate := *lateDisabled && !disabledNow
		var bellActive bool
		var bellSync func() bool
		anchor.Children(func() {
			bellActive, bellSync = renderBellIcon(c, s, anchor, &tok, disabledNow, deferLate, o.ReduceMotion)
		})
		switch {
		case disabledNow:
			anchor.BorderColor(tok.Disabled.Border)
		case s.Open:
			anchor.Background(tok.Action.Secondary).BorderColor(tok.Action.SecondaryBorderHover)
		case !anchor.Hovered() && !anchor.Pressed():
			anchor.BorderColor(tok.Border.Control)
		}
		tok.ConfigureFocusRing(anchor, false)
		anchor.OnClick(func() {
			if !c.WindowHidden() && anchor.InView() {
				s.Open = !s.Open
			}
		})
		badgeActive, badgeSync := unreadBadge(c, s, &tok, s.UnreadCount(), anchor.InView(), disabledNow, deferLate, o.ReduceMotion)
		if deferLate || bellActive || badgeActive {
			watch := paintutil.WatchDisabledHandle(c, &s.trigger)
			services := c.Services()
			wrap.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				disabled, _ := watch.Sample(c, lateDisabled)
				if disabled {
					changed := false
					if bellSync != nil {
						changed = bellSync() || changed
					}
					if badgeSync != nil {
						changed = badgeSync() || changed
					}
					if changed {
						services.Invalidate()
					}
				}
			})
		}
	})
	if available == nil {
		if s.wasOpen && !anchor.IsDisabled() && !c.WindowHidden() && anchor.InView() {
			s.trigger.Focus(c)
		}
		s.resetPresentation()
		return wrap
	}

	if onIntent := o.OnIntent; onIntent != nil {
		o.OnIntent = func(intent Intent) {
			if available() && len(intent.IDs) > 0 {
				onIntent(intent)
			}
		}
	}
	if onAction := o.OnAction; onAction != nil {
		o.OnAction = func(id string) {
			if available() {
				onAction(id)
			}
		}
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
			MinWidth(0).Padding(0).Gap(0).
			AttachEdgeMargin(12).Margin(6, 0, 0, 0).Label(l.Title).
			AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		tok.ApplyFloating(panel)
		if tok.Mode != theme.AppearanceBlack && (tok.HighContrast || c.Preferences().HighContrast) {
			panel.BorderColor(tok.Border.Strong)
		}

		ui.Column(c).Bind(&s.header).FillWidth().Shrink(0).Padding(14, 16, 12, 16).Gap(10).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, l.Title).FontSize(tok.Typography.Subheading).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
					summary := l.CaughtUp
					if count := s.UnreadCount(); count > 0 {
						summary = countLabel(c, l.Summary, "notificationCenterSummary", count)
					}
					ui.Text(c, summary).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
				})
				button.IconButton(c, l.Close, icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				}).Size(26, 26).Radius(tok.Radius.Control).TextColor(tok.Text.Muted).OnClick(func() {
					s.Open = false
					s.trigger.Focus(c)
				})
			})

			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				filter := ui.Row(c).Shrink(0).Padding(2).Gap(2)
				tok.ApplyInset(filter).Children(func() {
					renderViewFilter(c, s, &tok, false, l.All, o.ReduceMotion)
					renderViewFilter(c, s, &tok, true, l.Unread, o.ReduceMotion)
				})
				ui.Box(c).Grow(1).MinWidth(0)
				c.Key("mark-all")
				markAll := button.Button(c, l.MarkAll, button.Options{
					Icon: icons.CheckCheck(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						Disabled:     markDisabled,
						ReduceMotion: o.ReduceMotion,
					},
				}).Bind(&s.markAll).FontSize(tok.Typography.Caption).Radius(tok.Radius.Control).OnClick(func() {
					o.OnIntent(Intent{IDs: slices.Clone(s.unread), Read: true})
				})
				if !markAll.IsDisabled() {
					markAll.TextColor(tok.Text.Secondary)
				}
			})
		})

		ui.Scroll(c).Bind(&s.viewport).Label(l.Title).Scrollbars(true).KeepScrollbars(true).
			TrackScroll(&s.scroll).FillWidth().MinHeight(0).MaxHeight(max(24, min(432, room-chrome))).Children(func() {
			ui.Column(c).FillWidth().Padding(8, 10).Gap(2).Children(func() {
				n := 0
				lastGroup := ""
				moving := false
				revealVisible := false
				for _, item := range s.items {
					if s.UnreadOnly && item.Read {
						continue
					}
					if item.Group != "" && (n == 0 || item.Group != lastGroup) {
						c.Key(groupHeaderKey(item.ID))
						topPad := float32(10)
						if n == 0 {
							topPad = 4
						}
						ui.Row(c).FillWidth().Padding(topPad, 12, 4, 12).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Text(c, item.Group).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine()
							ui.Box(c).Grow(1).Height(1).Background(tok.Border.Hairline).AccessHidden(true)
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
					moving = renderRow(c, s, r, item, o, l, &tok) || moving
				}
				if !revealVisible {
					s.revealID = ""
					s.revealFinal = false
				}
				s.detailChanging = moving
				if n == 0 {
					renderEmptyState(c, s, &tok, l)
				}
			})
		})

		ui.Row(c).Bind(&s.footer).FillWidth().Shrink(0).Padding(8, 14, 8, 16).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, countLabel(c, l.ReadCount, "notificationCenterReadCount", len(s.readIDs))).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().Grow(1)
			clear := button.Button(c, l.Clear, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     clearDisabled,
					ReduceMotion: o.ReduceMotion,
				},
			}).Bind(&s.clear).FontSize(tok.Typography.Caption).Radius(tok.Radius.Control).OnClick(func() {
				o.OnIntent(Intent{IDs: slices.Clone(s.readIDs), Remove: true})
			})
			if !clear.IsDisabled() {
				clear.TextColor(tok.Text.Muted)
			}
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

func renderViewFilter(c *ui.Context, s *State, tok *theme.Tokens, unread bool, name string, reduced bool) {
	key := "view-all"
	if unread {
		key = "view-unread"
	}
	c.Key(key)
	selected := s.UnreadOnly == unread
	b := button.StyleFace(c, ui.ButtonBase(c), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: reduced,
	}).Height(26).MinWidth(52).Padding(0, 10).Gap(5).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Justify(ui.Center).Label(name).AccessSelected(selected)

	weight := 500
	fg := tok.Text.Muted
	if selected {
		weight = 600
		fg = tok.Selection.Text
		bg := tok.Selection.Surface
		switch {
		case b.Pressed():
			bg = tok.Selection.SurfacePressed
		case b.Hovered():
			bg = tok.Selection.SurfaceHover
		}
		b.Background(bg).BorderColor(tok.Selection.Border)
	} else if !b.Hovered() && !b.Pressed() {
		b.Border(1, ui.Transparent)
	} else {
		fg = tok.Text.Secondary
	}
	tok.ConfigureFocusRing(b, false)
	if !unread {
		b.Bind(&s.filter)
	}
	b.Children(func() {
		ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(weight).TextColor(fg).SingleLine()
		if unread && s.UnreadCount() > 0 {
			tone := tok.Status.Neutral
			if selected {
				tone = tok.Status.Info
			}
			ui.Text(c, badge.FormatBadgeCount(s.UnreadCount(), 0)).
				FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
				Padding(2, 5).Radius(theme.RadiusPill).Background(tone.Surface).TextColor(tone.Text).AccessHidden(true)
		}
	})
	b.OnClick(func() {
		s.UnreadOnly = unread
		s.scroll.Y = 0
		s.revealID = ""
	})
}

func renderEmptyState(c *ui.Context, s *State, tok *theme.Tokens, l Labels) {
	text := l.Empty
	glyph := icons.Inbox()
	tone := tok.Status.Neutral
	if s.UnreadOnly {
		text = l.CaughtUp
		if len(s.items) > 0 {
			glyph = icons.CheckCircle2()
			tone = tok.Status.Success
		}
	}
	ui.Column(c).FillWidth().Padding(32, 20).AlignItems(ui.Center).Gap(10).Children(func() {
		well := ui.Box(c).Size(36, 36).Center().AccessHidden(true)
		theme.TokensOf(c).ApplyToneSurface(well, tone, false).Radius(tok.Radius.Card).Children(func() {
			ui.Icon(c, glyph).Size(18, 18).TextColor(tone.Mark)
		})
		ui.Text(c, text).FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Secondary).TextAlign(ui.Center)
	})
}
