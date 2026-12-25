package taskmonitor

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Panel renders a framed card or Flat sidebar section. It starts expanded
// with a compact scrolling list. Full height lifts that cap while respecting
// the parent height. A nil state renders nothing.
func Panel[V ui.ListValue[Task]](state *State, tasks V, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return mountPanel(state, readers.SplitList[Task](tasks), o)
}

func mountPanel(state *State, split readers.List[Task], o Options) ui.Element {
	m := newMonitor(state, split, o)
	m.visibleFailures = ui.NewSignal(0)
	st := m.state
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(0), s.Overflow(s.Clip), theme.Style(func(t *theme.Tokens) s.Attr {
		if o.Flat {
			return s.Of(s.Padding(6, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Border.Subtle))
		}
		return s.Of(t.PanelStyle(), t.Shadow.Subtle.Attr())
	}), s.NoShrink(func() bool { return !st.FullHeight() })).Role(ui.RoleGroup)
	disabledNow, disReader := attachDisabledProbe(root)
	current := func() bool { return !disabledNow() }
	available := func() bool { return current() && st.expanded.Peek() }
	var trigger ui.Element
	ui.OnCleanup(func() { trigger = ui.Element{} })
	root.Children(func() {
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
				b := button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: func() *ui.SVG {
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
	mount.RestoreDisclosureFocus(st.expanded, root, trigger, disReader)
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || disabledNow() || !st.expanded.Peek() {
			return false
		}
		st.SetExpanded(false)
		return true
	})
	return root
}

func (m *monitor) details(st *State, available func() bool) {
	compactMaxH := uimath.FinitePositiveOr(m.CompactMaxHeight, float32(212))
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
				inner.Style(s.Padding(theme.SpaceControl), paintutil.SurfaceSubtle(m.tokens))
				innerTokens := paintutil.ObserveTheme(inner)
				paintutil.Bind(func() uint64 { return paintutil.TokenStamp(innerTokens.Get()) }, inner)
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					r.H = 1
					tok := paintutil.PainterTokens(p.Theme(), innerTokens.Peek())
					p.Fill(r, paintutil.PainterColor(p, tok, tok.Border.Subtle), 0)
				})
			}
			inner.Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1), s.Dynamic(func() s.Attr {
					if st.FullHeight() {
						return s.Attr{}
					}
					return s.MaxHeight(compactMaxH)
				})).TrackScroll(st.panelScroll).Scrollbars(true).Children(func() { m.list(false, available) })
				m.footer(false, available)
			})
		})
	})
}

func (m *monitor) header(trigger ui.Element, st *State) {
	direction := rightToLeft(trigger)
	trigger.Description(func() string {
		counts := *m.counts.Get()
		// A waiting summary and a hidden failure can both be actionable.
		if !m.ProcessMode && counts.waiting > 0 {
			counts.failed = 0
		}
		desc := m.triggerDescription(counts)
		if n := m.hiddenFailures(); n > 0 && (m.ProcessMode || counts.running > 0 || counts.waiting > 0) {
			desc += " · " + i18n.TextFor(m.locale(), "taskMonitorFailedCount", map[string]any{"failed": n})
		}
		return desc
	})
	trigger.Style(s.Cursor(s.CursorPointer), s.Grow(1), s.MinWidth(0), s.MinHeight(40), s.Padding(8, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Center), m.transition(), theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Hover(s.Background(t.Surface.Hover)), s.Pressed(s.Background(t.Action.SecondaryPressed)))
	}))
	readers.WatchUint64(func() uint64 { return paintutil.TokenStamp(m.tokens.Get()) }, func(_, _ uint64) {
		if !trigger.Valid() {
			return
		}
		tok := m.tokens.Peek()
		tok.ConfigureFocusRing(trigger, false)
		if !m.Flat {
			// Keep the ring inside the clipped card as its width changes.
			trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
		}
	})
	if m.Flat {
		trigger.Group().Style(s.MinHeight(32), s.Padding(4, 8), paintutil.ControlRadius(m.tokens), s.PaddingEnd(func() float32 {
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
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).AccessHidden(true).Children(func() {
				ui.Show(func() bool { return m.counts.Get().running > 0 }, func() { m.spinner() }, func() {
					ui.Icon(icons.Activity()).Style(s.Size(theme.IconDefault), paintutil.TertiaryText(m.tokens))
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

func (m *monitor) hiddenFailures() int {
	n := m.counts.Get().failed
	if n == 0 || !m.state.Expanded() {
		return n
	}
	// Even a full-height panel can scroll in a short container.
	return max(0, n-m.visibleFailures.Get())
}

func (m *monitor) summary() {
	r := ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(50)), s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	r.Children(func() {
		if m.Flat {
			ui.Show(func() bool { return m.counts.Get().running > 0 }, func() { m.spinner() })
		}
		ui.Show(func() bool {
			n := m.counts.Get()
			return !m.ProcessMode && n.running == 0 && n.waiting > 0
		}, func() { statusDot(func(t *theme.Tokens) s.Color { return t.Status.Warning.Mark }) })
		ui.Text(func() string {
			n := m.counts.Get()
			if m.ProcessMode {
				switch {
				case m.state.Expanded() && m.state.FullHeight():
					return fmt.Sprint(n.total)
				case n.running > 0:
					return i18n.TextFor(m.locale(), "taskMonitorProcessShortRunning", map[string]any{"running": n.running})
				case n.unknown > 0:
					return i18n.TextFor(m.locale(), "taskMonitorProcessShortUnknown", map[string]any{"unknown": n.unknown})
				default:
					return fmt.Sprint(n.total)
				}
			}
			switch {
			case m.state.Expanded() && m.state.FullHeight():
				return fmt.Sprint(n.total)
			case n.running > 0:
				return i18n.TextFor(m.locale(), "taskMonitorRunningCount", map[string]any{"running": n.running})
			case n.waiting > 0:
				return i18n.TextFor(m.locale(), "taskMonitorWaitingCount", map[string]any{"waiting": n.waiting})
			case n.unknown > 0:
				return i18n.TextFor(m.locale(), "taskMonitorUnknownCount", map[string]any{"unknown": n.unknown})
			default:
				return fmt.Sprint(n.total)
			}
		}).Style(s.MinWidth(0), s.FontFeatures("tnum"), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
			n := m.counts.Get()
			ink := t.Text.Muted
			if n.running > 0 {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Primary), s.FontWeight(s.Medium))
			}
			if !m.ProcessMode && n.waiting > 0 {
				ink = t.Status.Warning.Text
			} else if n.unknown > 0 {
				ink = t.Text.Secondary
			}
			return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink))
		}))
		ui.Show(func() bool { return m.hiddenFailures() > 0 }, func() {
			m.mark(TaskFailed)
			ui.Text(func() string { return fmt.Sprint(m.hiddenFailures()) }).Style(
				s.NoShrink(true), s.FontFeatures("tnum"), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text))
				}))
		})
	})
}
