package notificationcenter

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	// Optional reactive sources override their corresponding static inputs.
	StateFunc                      func() *State
	LabelsFunc                     func() Labels
	DisabledFunc, ReduceMotionFunc func() bool
	// Configure runs when the popover panel mounts.
	Configure              func(ui.Element)
	Labels                 Labels
	Disabled, ReduceMotion bool
	OnIntent               func(Intent)
	OnAction               func(string)
}

func labels(locale string, l Labels) Labels {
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
			*field.value = i18n.TextFor(locale, field.key, nil)
		}
	}
	return l
}

func countLabel(locale string, label, key string, count int) string {
	if label != "" {
		return strings.ReplaceAll(label, "{count}", fmt.Sprint(count))
	}
	return i18n.TextFor(locale, key, map[string]any{"count": count})
}

// Center builds a bell with an unread badge and an internally scrolling
// popover. Opening, filtering and expanding leave the accepted facts intact.
// A nil state with no StateFunc renders nothing.
func Center(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	wrap := bellWrap(button.Medium)
	mount := func(st *State) {
		if st == nil {
			return
		}
		st.init()
		ui.OnCleanup(func() { st.Open.Set(false) })
		c := ui.Current()
		words := ui.NewMemoFunc(func() *Labels {
			value := labels(i18n.ResolveLocaleIn(c), readers.Resolve(o.Labels, o.LabelsFunc))
			return &value
		}, func(a, b *Labels) bool { return *a == *b })
		current := func() bool { return o.StateFunc == nil || ui.Untrack(func() bool { return o.StateFunc() == st }) }
		tr := renderBellTrigger(BellButtonOptions{
			CountFunc: func() int { return st.UnreadCount() }, ActiveFunc: st.Open.Get,
			Disabled: o.Disabled, DisabledFunc: o.DisabledFunc, ReduceMotion: o.ReduceMotion, ReduceMotionFunc: o.ReduceMotionFunc,
			LabelFunc: func() string {
				l := words.Get()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationCenterTrigger", map[string]any{"title": l.Title, "count": st.UnreadCount(), "unread": l.Unread})
			},
			OnClick: func() {
				if current() {
					st.Open.Set(!st.Open.Peek())
				}
			},
		}, st.Open)
		visible := tr.anchor.InView(ui.InViewOptions{})
		size := tr.probe.Size()

		live := func() bool {
			if !current() || !st.Open.Peek() {
				return false
			}
			if tr.disabled() || !visible.Peek() {
				st.Open.Set(false)
				return false
			}
			return true
		}
		ui.PopoverBase(tr.anchor, st.Open, func(panel ui.Element) {
			// A panel with committed bounds can safely reject an anchor that
			// never appeared, including a trigger clipped on its first frame.
			laidOut := panel.Size()
			ui.Watch(func() bool {
				return readers.Resolve(o.Disabled, o.DisabledFunc) || c.WindowHidden().Get() || size.Get().Width > 0 || (!visible.Get() && laidOut.Get().Width > 0)
			}, func(retire, _ bool) {
				if retire {
					st.Open.Set(false)
				}
			})
			surface.StylePopover(panel).Style(s.Padding(0), s.Gap(0), s.Overflow(s.Clip),
				s.Width(func() float32 { return min(428, max(0, c.Size().Get().Width-24)) }),
				s.MaxHeight(func() float32 { return min(596, max(0, c.Size().Get().Height-24)) }),
				theme.Style(func(t *theme.Tokens) s.Attr {
					if !t.Traits.StrokeElevation && (t.HighContrast || c.Preferences().HighContrast) {
						return s.BorderColor(t.Border.Strong)
					}
					return s.Attr{}
				})).Label(func() string { return words.Get().Title })
			panel.ObserveInput(func(ui.InputEvent) { live() })
			if o.Configure != nil {
				o.Configure(panel)
			}
			v := inbox{state: st, opts: o, labels: words, anchor: tr.anchor, scroll: ui.NewScrollState(), live: live,
				reduced: motion.Reduced(func() bool { return readers.Resolve(o.ReduceMotion, o.ReduceMotionFunc) }),
				tokens:  theme.TokensOf(), rows: make(map[*rowState]*rowView)}
			v.render()
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6, EdgeMargin: 12})
	}
	wrap.Children(func() {
		if o.StateFunc == nil {
			mount(state)
		} else {
			ui.DynamicOn(o.StateFunc, mount)
		}
	})
	return wrap
}

type inbox struct {
	state                    *State
	opts                     Options
	labels                   ui.Reader[*Labels]
	tokens                   ui.Reader[*theme.Tokens]
	reduced                  ui.Reader[bool]
	live                     func() bool
	anchor, filter, viewport ui.Element
	rows                     map[*rowState]*rowView
	scroll                   *ui.ScrollState
	reveal                   *rowState
	follow                   *ui.FrameLoop
	final                    bool
	moving                   *ui.Signal[int]
}

func (v *inbox) render() {
	c := ui.Current()
	st, l := v.state, v.labels
	v.moving = ui.NewSignal(0).OwnedWrite()
	v.trackReveal()
	title := func() string { return l.Get().Title }
	caption := theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted), s.SingleLine(true))
	})
	chrome := theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Width(s.Fill), s.NoShrink(true), s.BorderColor(t.Border.Hairline))
	})
	ui.Column().Style(chrome, s.Padding(14, 16, 12, 16), s.Gap(10), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontWeight(600), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Subheading), s.TextColor(t.Text.Primary))
				}))
				ui.Text(func() string {
					if n := st.UnreadCount(); n > 0 {
						return countLabel(i18n.ResolveLocaleIn(c), l.Get().Summary, "notificationCenterSummary", n)
					}
					return l.Get().CaughtUp
				}).Style(caption)
			})
			closeBtn := button.IconButton(func() string { return l.Get().Close }, icons.X(), v.quiet()).
				Style(s.Size(26), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Radius(t.Radius.Control), s.TextColor(t.Text.Muted))
				}))
			onActivate(closeBtn, v.live, func() { st.Open.Set(false); v.anchor.Focus() })
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Padding(2), s.Gap(2), theme.Style(func(t *theme.Tokens) s.Attr { return t.InsetStyle() })).Children(func() {
				v.filter = v.viewFilter(false)
				v.viewFilter(true)
			})
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
			v.batch(false)
		})
	})
	v.viewport = ui.ScrollView().Label(title).Scrollbars(true).KeepScrollbars(true).TrackScroll(v.scroll).Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(432), s.Shrink(1))
	v.viewport.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(2)).Children(v.renderRows)
	})
	ui.Row().Style(chrome, s.Padding(8, 14, 8, 16), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Text(func() string {
			return countLabel(i18n.ResolveLocaleIn(c), l.Get().ReadCount, "notificationCenterReadCount", len(st.snapshot.Get().read))
		}).Style(caption, s.Grow(1))
		v.batch(true)
	})
}

func (v *inbox) quiet() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small}
}

func (v *inbox) batch(clear bool) {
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
	if !clear {
		opts.Icon = icons.CheckCheck
	}
	var b ui.Element
	ui.Watch(disabled, func(off, _ bool) {
		if off && b.Valid() && b.Focused() && v.live() {
			v.filter.Focus()
		}
	})
	opts.Style = face
	b = button.Button(func() string {
		if clear {
			return v.labels.Get().Clear
		}
		return v.labels.Get().MarkAll
	}, opts).Disabled(disabled).Style(theme.Style(func(t *theme.Tokens) s.Attr {
		a := s.Of(s.FontSize(t.Typography.Caption), s.Radius(t.Radius.Control))
		if disabled() {
			return a
		}
		if clear {
			return s.Of(a, s.TextColor(t.Text.Muted))
		}
		return s.Of(a, s.TextColor(t.Text.Secondary))
	}))
	onActivate(b, v.live, func() {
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
			return v.labels.Get().Unread
		}
		return v.labels.Get().All
	}
	b := button.Button(name, button.Options{Style: face, Content: func() {
		ui.Text(name).Style(s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
			if selected() {
				return s.Of(s.FontSize(t.Typography.Caption), s.FontWeight(600), s.TextColor(t.Selection.Text))
			}
			return s.Of(s.FontSize(t.Typography.Caption), s.FontWeight(500), s.TextColor(t.Text.Muted))
		}))
		if unread {
			theme.WithReducedMotion(v.reduced, func() {
				badge.Count(func() int { return st.UnreadCount() }, badge.Options{
					Subtle: true,
					Tone: func() badge.Tone {
						if selected() {
							return badge.BadgeAccent
						}
						return badge.BadgeNeutral
					},
					Size:       badge.BadgeSmall,
					Decorative: true,
				})
			}).Style(s.NoShrink(true))
		}
	}}).Style(s.Height(26), s.MinWidth(52), s.Padding(0, 10), s.Gap(5), theme.Style(func(t *theme.Tokens) s.Attr {
		if selected() {
			return s.Of(s.Radius(t.Radius.Control), s.BorderColor(t.Selection.Border))
		}
		return s.Radius(t.Radius.Control)
	})).AccessSelected(selected)
	onActivate(b, v.live, func() {
		v.reveal = nil
		st.UnreadOnly.Set(unread)
		v.scroll.ScrollTo(0, 0)
	})
	return b
}

type rowKey struct{ row *rowState }

// Keep the automation token stable for the row's lifetime, even when
// different centers use the same host ID.
var rowKeySeed = maphash.MakeSeed()

// String returns the compact key shown in the automation tree.
func (k rowKey) String() string {
	return fmt.Sprintf("notification-%016x", maphash.Comparable(rowKeySeed, k.row))
}

func (v *inbox) renderRows() {
	st := v.state
	type projection struct {
		keys     []string
		rows     map[string]*rowState
		headings map[*rowState]string
	}
	visible := ui.NewMemo(func() *projection {
		snap, unread := st.snapshot.Get(), st.UnreadOnly.Get()
		p := &projection{rows: make(map[string]*rowState, len(snap.order)), headings: make(map[*rowState]string)}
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
			key := rowKey{r}.String()
			p.keys = append(p.keys, key)
			p.rows[key] = r
		}
		return p
	})
	// Focus is still committed to the old controls before the keyed diff.
	readers.WatchSnapshot(visible.Get, func(_, _ *projection) {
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
	ui.For[string, string](func() []string { return visible.Get().keys }, func(k string) string { return k }, func(key string) {
		r := visible.Peek().rows[key]
		heading := func() string { return visible.Get().headings[r] }
		ui.Show(func() bool { return heading() != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12, 4, 12), s.PaddingTop(func() float32 {
				if keys := visible.Get().keys; len(keys) > 0 && keys[0] == key {
					return 4
				}
				return 10
			}), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(heading).Style(s.FontWeight(600), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Tertiary))
				}))
				divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Width(0), s.Grow(1))
			})
		})
		v.renderRow(r)
	})
	ui.Show(func() bool { return len(visible.Get().rows) == 0 }, v.empty)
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
				return v.labels.Get().CaughtUp
			}
			return v.labels.Get().Empty
		}).Style(s.FontWeight(500), s.TextAlign(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(t.Typography.Label), s.TextColor(t.Text.Secondary))
		}))
	})
}
