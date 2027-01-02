package taskmonitor

import (
	"fmt"
	"math"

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
// the trigger. Hidden, disabled, and unmounted triggers retire their popup.
// A nil state renders nothing.
func Popover[V ui.ListValue[Task]](state *State, tasks V, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return mountPopover(state, readers.SplitList[Task](tasks), o)
}

func mountPopover(state *State, split readers.List[Task], o Options) ui.Element {
	m := newMonitor(state, split, o)
	mount.Bind(state, func(st *State) { st.Dismiss() })
	if !o.HideWhenEmpty {
		return m.mountPopoverTrigger(m.counts)
	}
	ui.Watch(func() bool { return state.open.Get() && m.counts.Get().total == 0 }, func(closeNow, _ bool) {
		if closeNow {
			state.Dismiss()
		}
	})
	return mount.StatusEntry(ui.Box(), func() *taskCounts {
		n := m.counts.Get()
		if n.total == 0 {
			return nil
		}
		return n
	}, nil, func(face *ui.Memo[*taskCounts]) { m.mountPopoverTrigger(face) })
}

func (m *monitor) mountPopoverTrigger(face ui.Reader[*taskCounts]) ui.Element {
	st := m.state
	desc := func() string { return m.triggerDescription(*face.Get()) }
	headerDesc := func() string { return m.popupSummary(*m.counts.Get()) }
	trigger := button.Button(m.title.Get, button.Options{
		Style:   button.Style{Variant: button.Quiet, Size: button.Compact},
		Content: func() { m.badge(face) },
	}).Style(s.Height(24), s.MinHeight(24), s.Padding(0, 6), s.Gap(4), s.FontFeatures("tnum")).
		HasPopup(ui.PopupDialog).
		Expanded(st.open.Get)
	if m.ProcessMode {
		trigger.Tooltip(desc)
	} else {
		trigger.Description(desc)
	}
	blocked := trackBlocked(trigger)
	toggle := func() { st.SetOpen(!st.open.Peek()) }
	if m.HideWhenEmpty {
		mount.BindAvailableClick(trigger, func() bool { return m.counts.Get().total == 0 }, func() {
			if !blocked() {
				toggle()
			}
		})
	} else {
		m.bindClick(trigger, true, func() bool { return !blocked() }, toggle)
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	win := c.Size()
	const edge, gap, minAboveH, maxH = 12, 6, 220, 340
	place := ui.Placement{Side: ui.SideTop, Align: s.End, Offset: gap, EdgeMargin: edge}
	valid := overlay.WatchAnchor(trigger, st.open, nil)
	available := func() bool {
		return (!m.HideWhenEmpty || m.counts.Peek().total > 0) && !blocked() && valid()
	}
	closeWithFocus := func() {
		st.Dismiss()
		c.Post(func() {
			if alive && !st.open.Peek() && (!m.HideWhenEmpty || m.counts.Peek().total > 0) &&
				!blocked() && trigger.Valid() &&
				!c.Root().FocusWithin() && !c.FocusInOverlay() && !c.FocusTakesText() {
				trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}
	// The same six-DIP gap applies on both sides, including native flips.
	ui.PopoverBase(trigger, st.open, func(panel ui.Element) {
		budgetH := float32(maxH)
		if m.PreferAboveCompact {
			budgetH = minAboveH
		}
		// The layer engine flips only on overflow. Probe the target height so
		// short lists prefer the same side as a full list as the anchor moves,
		// without replacing the popup.
		var budget, room ui.Element
		ui.AttachTo(trigger, place, func(guide ui.Element) {
			budget = guide.IgnoreInput(true).AccessHidden(true).Style(s.Width(1), s.Height(budgetH))
		})
		if m.PreferAboveCompact {
			// A full-height attached probe clamps to max(above, below) on every
			// vertical anchor move, so its Size and AttachedPlacement reactively
			// track anchor position changes even under whole-pixel translation.
			ui.AttachTo(trigger, place, func(guide ui.Element) {
				room = guide.IgnoreInput(true).AccessHidden(true).Style(s.Width(1), s.Dynamic(func() s.Attr {
					return s.Height(max(1, win.Get().Height))
				}))
			})
		}
		ui.OnCleanup(func() {
			budget = ui.Element{}
			room = ui.Element{}
		})
		// AttachedPlacement skips subscribing when read during layout (inFrame),
		// so mirror side flips through Watches that run in post-frame handlers.
		budgetSide := ui.NewSignal(ui.SideTop)
		panelSide := ui.NewSignal(ui.SideTop)
		ui.Watch(func() ui.Side {
			if !budget.Valid() {
				return ui.SideTop
			}
			return budget.AttachedPlacement().Side
		}, func(side, _ ui.Side) { budgetSide.Set(side) })
		ui.Watch(func() ui.Side {
			if !panel.Valid() {
				return ui.SideTop
			}
			return panel.AttachedPlacement().Side
		}, func(side, _ ui.Side) { panelSide.Set(side) })
		var roomSide *ui.Signal[ui.Side]
		if m.PreferAboveCompact && room.Valid() {
			roomSide = ui.NewSignal(ui.SideTop)
			ui.Watch(func() ui.Side {
				if !room.Valid() {
					return ui.SideTop
				}
				return room.AttachedPlacement().Side
			}, func(side, _ ui.Side) { roomSide.Set(side) })
		}
		surface.StylePopover(panel).Label(m.title.Get).Style(s.Gap(0), s.Padding(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
			sz := win.Get()
			_ = budgetSide.Get()
			_ = panelSide.Get()
			if budget.Valid() {
				_ = budget.Size().Get()
			}
			if m.PreferAboveCompact && room.Valid() {
				_ = room.Size().Get()
				if roomSide != nil {
					_ = roomSide.Get()
				}
			}
			panelMaxH := float32(maxH)
			var shift s.Attr
			if budget.Valid() {
				switch budget.AttachedPlacement().Side {
				case ui.SideTop:
					if m.PreferAboveCompact {
						if ab := trigger.Bounds(); ab.H > 0 {
							if above := float32(math.Floor(float64(ab.Y - gap - edge))); above >= minAboveH {
								panelMaxH = min(float32(maxH), above)
							}
						}
					}
				case ui.SideBottom:
					if panel.AttachedPlacement().Side == ui.SideTop {
						shift = s.Translate(0, panel.Size().Get().Height+trigger.Bounds().H+2*gap)
					}
				}
			}
			return s.Of(s.Width(min(368, max(1, sz.Width-2*edge))), s.MaxHeight(panelMaxH), shift)
		}))
		// An icon tooltip can otherwise take Escape before its owning popup.
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || k.Mods != 0 || !available() {
				return false
			}
			closeWithFocus()
			return true
		})
		mount.ObserveInput(panel, func(ui.InputEvent) {
			if blocked() {
				st.Dismiss()
			}
		})
		m.popupHeader(st, headerDesc, available, closeWithFocus)
		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(248), s.Shrink(1)).TrackScroll(st.scroll).Scrollbars(true).Children(func() { m.list(panel, true, available) })
		m.footer(true, available)
	}, place)
	return trigger
}

func (m *monitor) popupHeader(st *State, desc func() string, available func() bool, onClose func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(10, 14), s.Gap(8), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(m.tokens)).Children(func() {
		ui.Text(m.title.Get).Style(paintutil.BodySize(m.tokens), s.FontWeight(s.Semibold), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
		ui.Text(desc).Hidden(func() bool { return m.counts.Get().total == 0 }).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"), paintutil.MutedCaption(m.tokens))
		add := func(label func() string, icon *ui.SVG, run func()) ui.Element {
			b := button.IconButton(label, icon, m.small()).Style(s.Size(24), s.NoShrink(true))
			m.click(b, available, run)
			return b
		}
		if m.OnExpandAll != nil {
			add(func() string { return i18n.TextFor(m.locale(), "taskMonitorExpandAll", nil) }, icons.PanelRight(), func() {
				st.Dismiss()
				m.OnExpandAll()
			})
		}
		closeButton := add(func() string { return m.closeLabel() }, icons.X(), onClose)
		m.focusFallback.Bind(closeButton)
	})
}

type badgeDisplay uint8

const (
	badgeEmpty badgeDisplay = iota
	badgeRecordsOnly
	badgeRunning
	badgeWaiting
	badgeFailed
	badgeCompleted
)

func (n taskCounts) badge(processMode bool) (badgeDisplay, int) {
	if processMode {
		if n.running > 0 {
			return badgeRunning, n.running
		}
		if n.total > 0 {
			return badgeRecordsOnly, 0
		}
		return badgeEmpty, 0
	}
	switch {
	case n.running > 0:
		return badgeRunning, n.running
	case n.failed > 0:
		return badgeFailed, n.failed
	case n.waiting > 0:
		return badgeWaiting, n.waiting
	case n.total > 0:
		return badgeCompleted, n.total
	default:
		return badgeEmpty, 0
	}
}

func (m *monitor) badge(face ui.Reader[*taskCounts]) {
	mount.KeyedInt(func() int { display, _ := face.Get().badge(m.ProcessMode); return int(display) }, func(raw int) {
		display := badgeDisplay(raw)
		tone := func(t *theme.Tokens) theme.Tone {
			switch display {
			case badgeRunning:
				return t.Status.Info
			case badgeFailed:
				return t.Status.Danger
			default:
				return t.Status.Warning
			}
		}
		ui.Icon(icons.Activity()).Style(s.Size(12.5), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color {
			switch display {
			case badgeRunning:
				return t.Text.Secondary
			case badgeCompleted, badgeRecordsOnly:
				return t.Text.Muted
			case badgeEmpty:
				return t.Text.Tertiary
			}
			return tone(t).Mark
		}))).AccessHidden(true)
		if display == badgeEmpty || display == badgeRecordsOnly {
			return
		}
		count := func() int { _, n := face.Get().badge(m.ProcessMode); return n }
		number := func() {
			motion.NumericText(func() string { return fmt.Sprint(count()) }, func() float64 { return float64(count()) }, motion.NumericOptions{Tempo: motion.NumericCompact}).Style(s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
				if display == badgeCompleted {
					return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted))
				}
				return s.Of(s.FontSize(t.Typography.Micro), s.FontWeight(s.Semibold), s.LineHeight(1), s.TextColor(tone(t).Text))
			}))
		}
		if display == badgeCompleted {
			number()
			return
		}
		ui.Row().Style(s.MinWidth(16), s.Height(16), s.Padding(0, 4), s.Radius(theme.RadiusPill), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return tone(t).Surface })), s.NoShrink(true)).Children(number)
	})
}
