package notificationcenter

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels supplies localized interface copy. Nil or empty fields use the current locale.
type Labels struct {
	// Title sets the inbox popover heading and accessible dialog name.
	Title prop.Text
	// All labels the segmented tab displaying all notifications.
	All prop.Text
	// Unread labels the segmented tab displaying unread notifications only.
	Unread prop.Text
	// MarkRead labels the row action that requests marking an unread notification as read.
	MarkRead prop.Text
	// MarkUnread labels the row action that requests marking a read notification as unread.
	MarkUnread prop.Text
	// MarkAll labels the header action that requests marking all unread notifications as read.
	MarkAll prop.Text
	// Clear labels the footer action that requests removing all read notifications.
	Clear prop.Text
	// Empty sets the status message shown when the inbox contains no notifications.
	Empty prop.Text
	// CaughtUp sets the status message shown when the Unread view has no unread notifications.
	CaughtUp prop.Text
	// Close labels the popover close action.
	Close prop.Text
	// Summary formats the unread count subtitle beneath the inbox panel title and accepts a {count} placeholder.
	Summary prop.Text
	// ReadCount formats the footer read-count readout and accepts a {count} placeholder for read count.
	ReadCount prop.Text
	// Dismiss names the compact row action that emits a Remove intent for that item.
	Dismiss prop.Text
	// View names the fallback compact row action that invokes Options.OnAction for that item.
	View prop.Text
}

type resolvedLabels struct {
	title, all, unread, markRead, markUnread, markAll, clear, empty, caughtUp, close string
	summary, readCount                                                               string
	dismiss, view                                                                    string
}

// Options configures presentation and host intent handlers. Nil handlers disable
// their actions. OnAction receives an ID, never an old Item snapshot.
type Options struct {
	// Configure runs when the popover panel mounts.
	Configure func(ui.Element)
	// Labels optionally overrides localized interface copy; nil or empty fields use the window locale.
	Labels Labels
	// OnIntent receives atomic read/remove requests emitted by row and batch controls; nil disables those actions.
	OnIntent func(Intent)
	// OnAction receives Item.ID when the user activates a row's View action; nil disables View actions.
	OnAction func(string)
}

func resolveLabels(locale string, l Labels) resolvedLabels {
	pick := func(src prop.Text, key string) string {
		if v := prop.ReadText(src); v != "" {
			return v
		}
		return i18n.TextFor(locale, key, nil)
	}
	return resolvedLabels{
		title:      pick(l.Title, "notificationCenterTitle"),
		all:        pick(l.All, "notificationCenterAll"),
		unread:     pick(l.Unread, "notificationCenterUnread"),
		markRead:   pick(l.MarkRead, "notificationCenterMarkRead"),
		markUnread: pick(l.MarkUnread, "notificationCenterMarkUnread"),
		markAll:    pick(l.MarkAll, "notificationCenterMarkAll"),
		clear:      pick(l.Clear, "notificationCenterClear"),
		empty:      pick(l.Empty, "notificationCenterEmpty"),
		caughtUp:   pick(l.CaughtUp, "notificationCenterCaughtUp"),
		close:      pick(l.Close, "notificationCenterClose"),
		summary:    prop.ReadText(l.Summary),
		readCount:  prop.ReadText(l.ReadCount),
		dismiss:    pick(l.Dismiss, "notificationCenterDismiss"),
		view:       pick(l.View, "notificationCenterView"),
	}
}

func countLabel(locale string, label, key string, count int) string {
	if label != "" {
		return strings.ReplaceAll(label, "{count}", fmt.Sprint(count))
	}
	return i18n.TextFor(locale, key, map[string]any{"count": count})
}

// Center builds a bell with an unread badge and an internally scrolling
// popover. Opening, filtering and expanding leave the accepted facts intact.
// A nil state renders nothing.
func Center(state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.init()
	mount.Bind(state, func(st *State) { st.Open.Set(false) })
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	words := ui.NewMemoFunc(func() *resolvedLabels {
		value := resolveLabels(i18n.ResolveLocaleIn(c), o.Labels)
		return &value
	}, func(a, b *resolvedLabels) bool { return *a == *b })
	tr := renderBellTrigger(func() int { return state.UnreadCount() }, BellButtonOptions{
		Active: state.Open.Get,
		Label: func() string {
			l := words.Get()
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationCenterTrigger", map[string]any{"title": l.title, "count": state.UnreadCount(), "unread": l.unread})
		},
		OnClick: func() {
			state.Open.Set(!state.Open.Peek())
		},
	}, state.Open)
	visible := tr.anchor.InView(ui.InViewOptions{})
	size := tr.probe.Size()

	live := func() bool {
		if !state.Open.Peek() {
			return false
		}
		if tr.disabled() || tr.anchor.Shown().Empty() {
			state.Open.Set(false)
			return false
		}
		return true
	}
	restoreAnchor := func() {
		anchor := tr.anchor
		c.Post(func() {
			if !alive || state.Open.Peek() || !anchor.Valid() || tr.disabled() || anchor.Shown().Empty() {
				return
			}
			root := c.Root()
			if !(root.Valid() && ui.Untrack(root.FocusWithin)) && !c.FocusInOverlay() && !c.FocusTakesText() {
				anchor.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}
	var escape mount.EscapePress
	escape.Trigger(tr.anchor, state.Open.Peek)
	ui.PopoverBase(tr.anchor, state.Open, func(panel ui.Element) {
		escape.Panel(panel)
		// A panel with committed bounds can safely reject an anchor that
		// never appeared, including a trigger clipped on its first frame.
		laidOut := panel.Size()
		readers.WatchBool(func() bool {
			return c.WindowHidden().Get() || size.Get().Width > 0 || (!visible.Get() && laidOut.Get().Width > 0)
		}, func(retire, _ bool) {
			if retire {
				state.Open.Set(false)
			}
		})
		surface.StylePopover(panel).Style(s.Padding(0), s.Gap(0), s.Overflow(s.Clip),
			s.Width(func() float32 { return min(428, max(0, c.Size().Get().Width-24)) }),
			s.MaxHeight(func() float32 { return min(596, max(0, c.Size().Get().Height-24)) }),
			theme.Style(themerecipe.FloatingPanelBorderOverride)).Label(func() string { return words.Get().title })
		mount.ObserveInput(panel, func(ui.InputEvent) { live() })
		if o.Configure != nil {
			o.Configure(panel)
		}
		v := inbox{
			state:         state,
			opts:          o,
			labels:        words,
			anchor:        tr.anchor,
			scroll:        ui.NewScrollState(),
			live:          live,
			restoreAnchor: restoreAnchor,
			reduced:       tr.reduced,
			tokens:        theme.TokensOf(),
			rows:          make(map[*rowState]*rowView),
		}
		v.render(laidOut)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6, EdgeMargin: 12})
	return tr.anchor
}

type rowActionKey struct {
	rowKey string
	remove bool
}

type inbox struct {
	state                    *State
	opts                     Options
	labels                   ui.Reader[*resolvedLabels]
	tokens                   ui.Reader[*theme.Tokens]
	reduced                  ui.Reader[bool]
	live                     func() bool
	restoreAnchor            func()
	anchor, filter, viewport ui.Element
	rows                     map[*rowState]*rowView
	clicks                   mount.RowClicks[rowActionKey]
	scroll                   *ui.ScrollState
	reveal                   *rowState
	follow                   *ui.FrameLoop
	final                    bool
	moving                   *ui.Signal[int]
}

func (v *inbox) render(panelSize ui.Reader[ui.Size]) {
	c := ui.Current()
	st, l := v.state, v.labels
	v.moving = ui.NewSignal(0).OwnedWrite()
	v.trackReveal()
	filterInit := false
	readers.WatchBool(st.UnreadOnly.Get, func(_, _ bool) {
		if !filterInit {
			filterInit = true
			return
		}
		v.reveal = nil
		v.viewport.ScrollTo(0, 0)
	})
	// A centered anchor can leave much less room than the window height.
	short := ui.NewMemo(func() bool {
		h := c.Size().Get().Height
		if h < 300 {
			return true
		}
		if panelSize.Get().Height >= 240 {
			return false
		}
		a := v.anchor.Bounds()
		return max(a.Y, h-a.Y-a.H)-18 < 240
	}).Get
	compact := s.Dynamic(func() s.Attr {
		if short() {
			return s.Of(s.PaddingY(2), s.Gap(2))
		}
		return s.Attr{}
	})
	title := func() string { return l.Get().title }
	caption := s.Of(paintutil.MutedCaption(v.tokens), s.SingleLine(true))
	chrome := s.Of(s.Width(s.Fill), s.NoShrink(true), paintutil.BorderHairline(v.tokens))
	ui.Column().Style(chrome, s.Padding(14, 16, 12, 16), s.Gap(10), compact, s.BorderWidth(0, 0, 1, 0), s.Dynamic(func() s.Attr {
		if short() {
			return s.Of(s.Direction(s.Horizontal), s.PaddingX(8), s.Align(s.Center))
		}
		return s.Attr{}
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start), s.Dynamic(func() s.Attr {
			if short() {
				return s.Width(26)
			}
			return s.Attr{}
		})).Children(func() {
			ui.Column().Hidden(short).Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontWeight(600), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Subheading), s.TextColor(t.Text.Primary))
				}))
				ui.Text(func() string {
					if n := st.UnreadCount(); n > 0 {
						return countLabel(i18n.ResolveLocaleIn(c), l.Get().summary, "notificationCenterSummary", n)
					}
					return l.Get().caughtUp
				}).Style(caption)
			})
			closeBtn := button.IconButton(func() string { return l.Get().close }, icons.X(), v.quiet()).
				Style(s.Size(26), paintutil.ControlRadius(v.tokens), paintutil.MutedText(v.tokens))
			bindActivate(closeBtn, false, nil, v.live, func() {
				st.Open.Set(false)
				v.restoreAnchor()
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(1), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.MinWidth(126), s.Shrink(1), s.Padding(2), s.Gap(2), paintutil.Inset(v.tokens)).Children(func() {
				v.filter = v.viewFilter(false)
				v.viewFilter(true)
			})
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
			v.batch(false, short)
		})
	})
	v.viewport = ui.ScrollView().Label(title).Scrollbars(true).KeepScrollbars(true).TrackScroll(v.scroll).Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(432), s.Shrink(1))
	v.viewport.Children(v.renderRows)
	ui.Row().Style(chrome, s.Padding(8, 14, 8, 16), compact, s.Align(s.Center), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Text(func() string {
			return countLabel(i18n.ResolveLocaleIn(c), l.Get().readCount, "notificationCenterReadCount", len(st.snapshot.Get().read))
		}).Style(caption, s.MinWidth(0), s.Shrink(1), s.Grow(1))
		v.batch(true, short)
	})
	ui.OnCleanup(func() {
		v.anchor = ui.Element{}
		v.filter = ui.Element{}
		v.viewport = ui.Element{}
	})
}

func (v *inbox) quiet() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small}
}

func (v *inbox) batch(clear bool, short func() bool) {
	st := v.state
	ids := func() []string {
		if clear {
			return st.snapshot.Get().read
		}
		return st.snapshot.Get().unread
	}
	disabled := func() bool { return len(ids()) == 0 || v.opts.OnIntent == nil }
	face := v.quiet()
	opts := button.Options{}
	c := ui.Current()
	iconOnly := func() bool { return c.Size().Get().Width < 370 || short() }
	if !clear {
		opts.Content = func() {
			ui.Icon(icons.CheckCheck()).Style(s.Size(theme.IconSmall), s.NoShrink(true)).AccessHidden(true)
			ui.Text(func() string { return v.labels.Get().markAll }).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1)).Hidden(iconOnly)
		}
	}
	var b ui.Element
	ui.OnCleanup(func() { b = ui.Element{} })
	readers.WatchBool(disabled, func(off, _ bool) {
		if off && b.Valid() && b.Focused() && v.live() {
			v.filter.Focus()
		}
	})
	opts.Style = face
	b = button.Button(func() string {
		if clear {
			return v.labels.Get().clear
		}
		return v.labels.Get().markAll
	}, opts).Disabled(disabled).Style(s.NoShrink(true), s.MaxWidth(154), theme.Style(func(t *theme.Tokens) s.Attr {
		a := s.Of(s.FontSize(t.Typography.Caption), s.Radius(t.Radius.Control))
		if disabled() {
			return a
		}
		if clear {
			return s.Of(a, s.TextColor(t.Text.Muted))
		}
		return s.Of(a, s.TextColor(t.Text.Secondary))
	}))
	if !clear {
		b.Tooltip(func() string {
			if iconOnly() {
				return v.labels.Get().markAll
			}
			return ""
		})
	}
	bindActivate(b, false, nil, v.live, func() {
		if !disabled() {
			v.opts.OnIntent(Intent{IDs: slices.Clone(ids()), Read: !clear, Remove: clear})
		}
	})
}

func (v *inbox) viewFilter(unread bool) ui.Element {
	st := v.state
	selected := func() bool { return st.UnreadOnly.Get() == unread }
	face := v.quiet()
	face.Selected = selected
	name := func() string {
		if unread {
			return v.labels.Get().unread
		}
		return v.labels.Get().all
	}
	b := button.Button(name, button.Options{Style: face, Content: func() {
		ui.Text(name).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
			if selected() {
				return s.Of(s.FontSize(t.Typography.Caption), s.FontWeight(600), s.TextColor(t.Selection.Text))
			}
			return s.Of(s.FontSize(t.Typography.Caption), s.FontWeight(500), s.TextColor(t.Text.Muted))
		}))
		if unread {
			badge.Count(func() int { return st.UnreadCount() }, badge.Options{
				Subtle: true,
				Tone: func() badge.Tone {
					if selected() {
						return badge.Accent
					}
					return badge.Neutral
				},
				Size:       badge.Small,
				Decorative: true,
			}).Style(s.NoShrink(true))
		}
	}}).Style(s.Height(26), s.Shrink(1), s.MinWidth(52), s.Padding(0, 10), s.Gap(5), theme.Style(func(t *theme.Tokens) s.Attr {
		if selected() {
			return s.Of(s.Radius(t.Radius.Control), s.BorderColor(t.Selection.Border))
		}
		return s.Radius(t.Radius.Control)
	})).AccessSelected(selected)
	bindActivate(b, false, nil, v.live, func() {
		v.reveal = nil
		st.UnreadOnly.Set(unread)
		v.viewport.ScrollTo(0, 0)
	})
	return b
}

type projection struct {
	keys     []string
	rows     map[string]*rowState
	headings map[*rowState]string
}

func (v *inbox) renderRows() {
	st := v.state
	var cached *projection
	var structure uint64
	var filtered bool
	visible := ui.NewMemo(func() *projection {
		snap, unread := st.snapshot.Get(), st.UnreadOnly.Get()
		if cached != nil && structure == snap.structure && filtered == unread {
			return cached
		}
		p := &projection{keys: make([]string, 0, len(snap.order)), rows: make(map[string]*rowState, len(snap.order)), headings: make(map[*rowState]string)}
		group := ""
		for _, r := range snap.order {
			it := snap.rows[r.id].item
			if unread && it.Read {
				continue
			}
			if group != it.Group {
				group = it.Group
				p.headings[r] = group
			}
			key := r.key
			p.keys = append(p.keys, key)
			p.rows[key] = r
		}
		cached, structure, filtered = p, snap.structure, unread
		return p
	})
	// Focus is still committed to the old controls before the keyed diff.
	readers.WatchChange(func() any { return visible.Get() }, func() {
		for r, row := range v.rows {
			it, ok := st.visible(r)
			if !ok && v.reveal == r {
				v.reveal = nil
			}
			if !row.root.FocusWithin() {
				continue
			}
			if !ok {
				v.filter.Focus()
			} else if it.Action == "" && row.view.Focused() {
				row.disclosure.Focus()
			}
		}
	})
	// Retire the list as a whole when it empties. Row exits only belong
	// inside the list, never over the replacement empty state.
	content := s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(2))
	ui.Show(func() bool { return len(visible.Get().rows) > 0 }, func() {
		ui.Column().Style(content).Children(func() { v.renderList(visible) })
	}, func() {
		ui.Column().Style(content).Children(v.empty)
	})
}

func (v *inbox) renderList(visible ui.Reader[*projection]) {
	// InView is reported after layout. Tab can reach a neighbor sooner,
	// including when the focused row is taller than the entire viewport.
	before, after := ui.NewSignal(""), ui.NewSignal("")
	mount.ForStrings(func() []string { return visible.Get().keys }, func(key string) {
		r := visible.Peek().rows[key]
		heading := func() string { return visible.Get().headings[r] }
		ui.Show(func() bool { return heading() != "" }, func() {
			ui.Row().Style(v.rowMotion(s.Attr{}), s.Width(s.Fill), s.Padding(10, 12, 4, 12), s.PaddingTop(func() float32 {
				if keys := visible.Get().keys; len(keys) > 0 && keys[0] == key {
					return 4
				}
				return 10
			}), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(heading).Style(s.FontWeight(600), s.SingleLine(true), paintutil.Caption(v.tokens))
				divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Width(0), s.Grow(1))
			})
		})
		render := func(enter bool) {
			v.renderRow(r, enter)
			root := v.rows[r].root
			readers.WatchChange(func() any {
				if root.FocusWithin() {
					return visible.Get()
				}
				return nil
			}, func() {
				if !root.FocusWithin() {
					return
				}
				keys := visible.Peek().keys
				i := slices.Index(keys, key)
				if i > 0 {
					before.Set(keys[i-1])
				}
				if i >= 0 && i+1 < len(keys) {
					after.Set(keys[i+1])
				}
			})
		}
		// Fill the first viewport immediately and keep reverse Tab entry
		// through the last row. Recheck those edges when filters change.
		edge := func(keys []string) bool {
			return len(keys) <= 10 || key == keys[len(keys)-1] || slices.Contains(keys[:9], key)
		}
		if edge(visible.Peek().keys) || r.expanded.Peek() {
			render(true)
			return
		}
		slot := ui.Column().Style(s.Width(s.Fill), s.MinHeight(60))
		near := slot.InView(ui.InViewOptions{Margin: s.Pad(160, 0)})
		slot.Children(func() {
			mounted := false
			ui.Show(func() bool {
				mounted = mounted || near.Get() || edge(visible.Get().keys) || before.Get() == key || after.Get() == key
				return mounted
			}, func() { render(false) })
		})
	})
}

func (v *inbox) empty() {
	done := func() bool { return v.state.UnreadOnly.Get() && len(v.state.snapshot.Get().order) > 0 }
	tone := func(t *theme.Tokens) theme.Tone {
		if done() {
			return t.Status.Success
		}
		return t.Status.Neutral
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(32, 20), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Size(36), s.Align(s.Center), s.Justify(s.Center),
			theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(t.ToneSurfaceStyle(tone(t), false), s.Radius(t.Radius.Card))
			})).AccessHidden(true).Children(func() {
			ui.Icon(func() *ui.SVG {
				if done() {
					return icons.CheckCircle2()
				}
				return icons.Inbox()
			}).Style(s.Size(18), s.TextColor(func() s.Color { return tone(v.tokens.Get()).Mark }))
		})
		ui.Text(func() string {
			if v.state.UnreadOnly.Get() {
				return v.labels.Get().caughtUp
			}
			return v.labels.Get().empty
		}).Style(s.FontWeight(500), s.TextAlign(s.Center), paintutil.SecondaryLabel(v.tokens))
	})
}
