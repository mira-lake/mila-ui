package taskmonitor

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveCompactMaxHeight(h float32) float32 {
	if h <= 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		return 212
	}
	return h
}

// Panel renders a framed card or Flat sidebar section. It starts expanded
// with a compact scrolling list. Full height lifts that cap while respecting
// the parent height. A nil state without StateFunc renders nothing.
func Panel(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	m := newMonitor(state, o)
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(0), s.Overflow(s.Clip), theme.Style(func(t *theme.Tokens) s.Attr {
		if o.Flat {
			return s.Of(s.Padding(6, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Border.Subtle))
		}
		return s.Of(t.PanelStyle(), t.Shadow.Subtle.Attr())
	}), s.NoShrink(func() bool { return !m.owner.Get().FullHeight() })).Role(ui.RoleGroup).Hidden(func() bool { return m.owner.Get() == nil })
	disabled := paintutil.ObserveHost(root).IsDisabledSync
	root.Children(func() {
		ui.DynamicOn(m.owner.Get, func(st *State) {
			if st == nil {
				return
			}
			st.init()
			current := func() bool { return m.owner.Peek() == st && !disabled() }
			available := func() bool { return current() && st.expanded.Peek() }
			var trigger ui.Element
			ui.Watch(st.expanded.Get, func(open, prev bool) {
				if !open && prev && current() && root.FocusWithin() {
					trigger.Focus()
				}
			})
			header := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(0), s.Align(s.Center))
			if o.Flat {
				header.Style(s.Padding(0, 4), s.Gap(2))
			}
			header.Children(func() {
				trigger = ui.CollapsibleBase(st.expanded).Trigger.Label(m.title.Get)
				m.click(trigger, current, func() { st.SetExpanded(!st.expanded.Peek()) })
				m.header(trigger, st)
				ui.Show(st.expanded, func() {
					label := func() string {
						if st.FullHeight() {
							return i18n.TextFor(m.locale(), "taskMonitorFullHeightCollapse", nil)
						}
						return i18n.TextFor(m.locale(), "taskMonitorFullHeightExpand", nil)
					}
					b := button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotionFunc: m.reduced.Get}, IconFunc: func() *ui.SVG {
						if st.FullHeight() {
							return icons.Minimize2()
						}
						return icons.Maximize2()
					}}).Style(s.Size(24), s.MarginEnd(theme.SpaceInline))
					if o.Flat {
						b.Style(s.MarginEnd(4))
					}
					m.click(b, available, func() { st.SetFullHeight(!st.fullHeight.Peek()) })
				})
			})
			m.details(st, available)
		})
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || disabled() {
			return false
		}
		st := m.owner.Peek()
		if st == nil || !st.expanded.Peek() {
			return false
		}
		st.SetExpanded(false)
		return true
	})
	return root
}

func (m *monitor) details(st *State, available func() bool) {
	ui.Show(st.expanded, func() {
		clip := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0), s.MinHeight(0), s.Overflow(s.ClipY), s.NoShrink(func() bool { return !st.FullHeight() }))
		pose := s.Of(s.Collapse(true), s.Opacity(0))
		tr := s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut}}), s.Enter(pose), s.Exit(pose))
		clip.Style(s.Dynamic(func() s.Attr {
			if m.reduced.Get() {
				return s.Attr{}
			}
			return tr
		}))
		clip.Children(func() {
			inner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.MinHeight(0), s.NoShrink(func() bool { return !st.FullHeight() }))
			if m.Flat {
				inner.Style(s.Padding(2, theme.SpaceControl, 8))
			} else {
				inner.Style(s.Padding(theme.SpaceControl), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Subtle })))
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) { r.H = 1; p.Fill(r, theme.TokensPtrFor(p.Theme()).Border.Subtle, 0) })
			}
			inner.Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1), s.Dynamic(func() s.Attr {
					if st.FullHeight() {
						return s.Attr{}
					}
					return s.MaxHeight(resolveCompactMaxHeight(readers.Resolve(m.CompactMaxHeight, m.CompactMaxHeightFunc)))
				})).TrackScroll(st.panelScroll).Scrollbars(true).Children(func() { m.list(false, available) })
				m.footer(false, available)
			})
		})
	})
}

func (m *monitor) header(trigger ui.Element, st *State) {
	direction := rightToLeft(trigger)
	trigger.Style(s.Cursor(s.CursorPointer), s.Grow(1), s.MinWidth(0), s.MinHeight(40), s.Padding(8, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Align(s.Center), m.transition(), theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Hover(s.Background(t.Surface.Hover)), s.Pressed(s.Background(t.Action.SecondaryPressed)))
	}))
	tokens := theme.TokensOf()
	readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
		if !trigger.Valid() {
			return
		}
		tok.ConfigureFocusRing(trigger, false)
		if !m.Flat {
			// Keep the ring inside the clipped card as its width changes.
			trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
		}
	})
	if m.Flat {
		trigger.Group().Style(s.MinHeight(32), s.Padding(4, 8), paintutil.ControlRadius(tokens), s.PaddingEnd(func() float32 {
			if st.Expanded() {
				return 6
			}
			return 8
		}))
	}
	arrow := func() {
		rtl := func() bool { return m.Flat && direction.Get() }
		icon := ui.Icon(func() *ui.SVG {
			if rtl() {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}).Style(s.Size(theme.IconSmall), s.NoShrink(true), s.Rotate(func() float32 {
			if !st.Expanded() {
				return 0
			}
			if rtl() {
				return -90
			}
			return 90
		}), theme.Style(func(t *theme.Tokens) s.Attr {
			if m.Flat {
				return s.Of(s.Size(12), s.TextColor(t.Text.Muted), s.GroupHover(s.TextColor(t.Text.Secondary)))
			}
			return s.TextColor(t.Text.Tertiary)
		})).AccessHidden(true)
		icon.Style(s.Dynamic(func() s.Attr {
			if m.reduced.Get() {
				return s.Attr{}
			}
			return ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut}})
		}))
	}
	trigger.Children(func() {
		if m.Flat {
			ui.Box().Style(s.Size(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(arrow)
		} else {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.MarginEnd(theme.SpaceInline)).AccessHidden(true).Children(func() {
				ui.Show(func() bool { return m.counts.Get().running > 0 }, m.spinner, func() {
					ui.Icon(icons.Activity()).Style(s.Size(theme.IconDefault), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Tertiary })))
				})
			})
		}
		ui.Text(m.title.Get).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr {
			if m.Flat {
				return s.Of(s.FontSize(t.Typography.Label), s.FontWeight(s.Semibold))
			}
			return s.Of(s.Grow(1), s.FontSize(t.Typography.Body), s.FontWeight(s.Medium))
		}))
		m.summary()
		if !m.Flat {
			arrow()
		}
	})
}

func (m *monitor) summary() {
	r := ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(45)), s.Align(s.Center), s.Gap(5))
	if m.Flat {
		r.Style(s.MaxWidth(s.Percent(35)), s.NoShrink(true))
	}
	r.Children(func() {
		mount.Keyed(func() TaskStatus { status, _ := m.counts.Get().badge(); return status }, func(status TaskStatus) {
			switch status {
			case TaskRunning:
				if m.Flat {
					m.spinner()
				}
			case TaskFailed:
				statusDot(func(t *theme.Tokens) s.Color { return t.Status.Danger.Mark })
			case TaskWaiting:
				statusDot(func(t *theme.Tokens) s.Color { return t.Status.Warning.Mark })
			}
		})
		ui.Text(func() string {
			n := m.counts.Get()
			if n.running > 0 && n.running < n.total {
				return fmt.Sprintf("%d/%d", n.running, n.total)
			}
			return fmt.Sprint(n.total)
		}).Style(s.FontFeatures("tnum"), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
			n := m.counts.Get()
			ink := t.Text.Muted
			if n.running > 0 {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Primary), s.FontWeight(s.Medium))
			}
			if n.failed > 0 {
				ink = t.Status.Danger.Text
			} else if n.waiting > 0 {
				ink = t.Status.Warning.Text
			}
			return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink))
		}))
	})
}
