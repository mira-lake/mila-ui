package taskmonitor

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Popover returns the compact task trigger. The list prefers the space above
// the trigger. Hidden, disabled and unmounted triggers retire their popup.
// A nil state without StateFunc renders nothing.
func Popover(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	m := newMonitor(state, o)
	mount.BindReader(m.owner, (*State).Close)
	hide := ui.NewMemo(func() bool {
		return m.owner.Get() == nil || m.counts.Get().total == 0 && readers.Resolve(o.HideWhenEmpty, o.HideWhenEmptyFunc)
	})
	desc := func() string { return m.triggerDescription(*m.counts.Get()) }
	trigger := button.Button(m.title.Get, button.Options{
		Style:   button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotionFunc: m.reduced.Get},
		Content: m.badge,
	}).Style(s.Height(24), s.MinHeight(24), s.Padding(0, 6), s.Gap(4), s.FontFeatures("tnum")).Description(desc).HasPopup(ui.PopupDialog).Expanded(func() bool { return m.owner.Get().Open() }).Hidden(hide.Get)
	disabled := paintutil.ObserveHost(trigger).IsDisabledSync
	m.click(trigger, func() bool { return !hide.Peek() && !disabled() }, func() {
		st := m.owner.Peek()
		st.SetOpen(!st.open.Peek())
	})
	win := ui.Current().Size()
	const edge, gap, maxH = 12, 6, 340
	place := ui.Placement{Side: ui.SideTop, Align: s.End, Offset: gap, EdgeMargin: edge}
	ui.DynamicOn(m.owner.Get, func(st *State) {
		if st == nil {
			return
		}
		st.init()
		ui.Watch(func() bool { return st.open.Get() && hide.Get() }, func(closeNow, _ bool) {
			if closeNow {
				st.Close()
			}
		})
		valid := overlay.WatchAnchor(trigger, st.open, nil)
		available := func() bool { return m.owner.Peek() == st && !hide.Peek() && !disabled() && valid() }
		// The same six-DIP gap applies on both sides, including native flips.
		ui.PopoverBase(trigger, st.open, func(panel ui.Element) {
			// The layer engine flips only on overflow. Ask it for the side
			// of a full-height list too, so that short lists prefer the
			// roomier side as the anchor moves, without replacing the popup.
			var budget ui.Element
			ui.AttachTo(trigger, place, func(guide ui.Element) {
				budget = guide.IgnoreInput(true).AccessHidden(true).Style(s.Width(1), s.Height(maxH))
			})
			surface.StylePopover(panel).Label(m.title.Get).Style(s.Gap(0), s.Padding(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
				sz := win.Get()
				var shift s.Attr
				if budget.AttachedPlacement().Side == ui.SideBottom && panel.AttachedPlacement().Side == ui.SideTop {
					shift = s.Translate(0, panel.Size().Get().Height+trigger.Bounds().H+2*gap)
				}
				return s.Of(s.Width(min(368, max(1, sz.Width-2*edge))), s.MaxHeight(maxH), shift)
			}))
			// An icon tooltip can otherwise take Escape before its owning popup.
			panel.OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEscape || k.Mods != 0 || !available() {
					return false
				}
				st.Close()
				trigger.Focus()
				return true
			})
			panel.ObserveInput(func(ev ui.InputEvent) {
				if disabled() && m.owner.Peek() == st {
					st.Close()
				}
			})
			m.popupHeader(st, trigger, desc, available)
			ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(248), s.Shrink(1)).TrackScroll(st.scroll).Scrollbars(true).Children(func() { m.list(true, available) })
			m.footer(true, available)
		}, place)
	})
	return trigger
}

func (m *monitor) popupHeader(st *State, trigger ui.Element, desc func() string, available func() bool) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(10, 14), s.Gap(8), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline }))).Children(func() {
		ui.Text(m.title.Get).Style(theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Body) }), s.FontWeight(s.Semibold), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
		ui.Text(desc).Hidden(func() bool { return m.counts.Get().total == 0 }).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) }))
		add := func(key string, icon *ui.SVG, run func()) {
			b := button.IconButton(func() string { return i18n.TextFor(m.locale(), key, nil) }, icon, m.small()).Style(s.Size(24))
			m.click(b, available, run)
		}
		expand := func() {
			add("taskMonitorExpandAll", icons.PanelRight(), func() {
				if fn := readers.Resolve(m.OnExpandAll, m.OnExpandAllFunc); fn != nil {
					st.Close()
					fn()
				}
			})
		}
		if m.OnExpandAllFunc != nil {
			ui.Show(func() bool { return m.OnExpandAllFunc() != nil }, expand)
		} else if m.OnExpandAll != nil {
			expand()
		}
		add("taskMonitorClose", icons.X(), func() { st.Close(); trigger.Focus() })
	})
}

func (n taskCounts) badge() (TaskStatus, int) {
	switch {
	case n.running > 0:
		return TaskRunning, n.running
	case n.failed > 0:
		return TaskFailed, n.failed
	case n.waiting > 0:
		return TaskWaiting, n.waiting
	case n.total > 0:
		return TaskCompleted, n.total
	default:
		return TaskCanceled, 0
	}
}

func (m *monitor) badge() {
	mount.Keyed(func() TaskStatus { status, _ := m.counts.Get().badge(); return status }, func(status TaskStatus) {
		tone := func(t *theme.Tokens) theme.Tone {
			switch status {
			case TaskRunning:
				return t.Status.Info
			case TaskFailed:
				return t.Status.Danger
			default:
				return t.Status.Warning
			}
		}
		ui.Icon(icons.Activity()).Style(s.Size(12.5), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color {
			switch status {
			case TaskRunning:
				return t.Text.Secondary
			case TaskCompleted:
				return t.Text.Muted
			case TaskCanceled:
				return t.Text.Tertiary
			}
			return tone(t).Mark
		}))).AccessHidden(true)
		if status == TaskCanceled {
			return
		}
		count := func() int { _, n := m.counts.Get().badge(); return n }
		number := func() {
			motion.NumericText(func() string { return fmt.Sprint(count()) }, func() float64 { return float64(count()) }, motion.NumericOptions{Tempo: motion.NumericCompact, ReduceMotionFunc: m.reduced.Get}).Style(s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
				if status == TaskCompleted {
					return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted))
				}
				return s.Of(s.FontSize(t.Typography.Micro), s.FontWeight(s.Semibold), s.LineHeight(1), s.TextColor(tone(t).Text))
			}))
		}
		if status == TaskCompleted {
			number()
			return
		}
		ui.Row().Style(s.MinWidth(16), s.Height(16), s.Padding(0, 4), s.Radius(theme.RadiusPill), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return tone(t).Surface })), s.NoShrink(true)).Children(number)
	})
}
