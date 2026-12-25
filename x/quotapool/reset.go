package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/timer"
)

type resetClock struct {
	column    bool
	now, next time.Time
}

// Compact rounds up to minutes, then drops minutes for durations of a
// day or more. The next change from 1d is therefore at 23h 59m.
func nextResetChange(at time.Time, left time.Duration) time.Time {
	minutes := (left-1)/time.Minute + 1
	if minutes >= 24*60 {
		minutes -= minutes % 60
	}
	return at.Add(-(minutes - 1) * time.Minute)
}

// All groups share a single wakeup. Unrelated pool updates leave the
// watch's deadline unchanged and keep the existing timer.
func (card *detail) resetClock(groups ui.Reader[*occurrenceTable]) ui.Reader[resetClock] {
	tick := ui.NewSignal(0)
	clock := readers.MemoFunc(func() resetClock {
		var clock resetClock
		for _, group := range groups.Get().groups {
			for _, w := range group.Windows {
				if w.ResetsAt.IsZero() {
					continue
				}
				if !clock.column {
					clock.column = true
					tick.Get()
					clock.now = card.c.Now()
					if !card.visible.Get() {
						return clock
					}
				}
				if left := w.ResetsAt.Sub(clock.now); left > 0 {
					next := nextResetChange(w.ResetsAt, left)
					if clock.next.IsZero() || next.Before(clock.next) {
						clock.next = next
					}
				}
			}
		}
		return clock
	}, func(a, b resetClock) bool { return a == b })
	// A one-shot wakeup can precede the wall-clock boundary. A new tick
	// means the previous timer was consumed even if the boundary is unchanged.
	type wakeup struct {
		next time.Time
		tick int
	}
	readers.WatchFunc(func() wakeup {
		return wakeup{next: clock.Get().next, tick: tick.Get()}
	}, func(w, _ wakeup) {
		if !w.next.IsZero() {
			ui.OnCleanup(card.c.After(w.next.Sub(card.c.Now()), func() { tick.Set(tick.Peek() + 1) }))
		}
	}, func(a, b wakeup) bool {
		return a.tick == b.tick && a.next.Equal(b.next)
	})
	return clock
}

func (card *detail) resetColumn(win func() Window, clock ui.Reader[resetClock], muted s.Attr) {
	ui.Show(func() bool { return clock.Get().column }, func() {
		at := ui.NewMemo(func() time.Time { return win().ResetsAt })
		width := s.Of(s.Width(64), s.NoShrink(true))
		ui.Show(func() bool { return at.Get().IsZero() }, func() {
			ui.Text("—").Style(width, muted, s.TextAlign(s.End))
		}, func() {
			value := ui.NewMemo(func() string {
				left := at.Get().Sub(clock.Get().now)
				if left <= 0 {
					return "—"
				}
				return timer.FormatCountdown(left, timer.Compact)
			})
			label := ui.NewMemo(func() string {
				local := at.Get().Local()
				return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolResetAt", map[string]any{
					"month": local.Format("1"), "day": local.Format("2"), "time": local.Format("15:04"),
				})
			})
			btn := button.Button(func() string { return value.Get() + " · " + label.Get() }, button.Options{
				Style:   button.Style{Size: button.Mini, Variant: button.Quiet},
				Content: func() { ui.Text(value).AccessHidden(true).Style(muted, s.FontFeatures("tnum")) },
			}).Key("quotapool-reset").KeepFocus().Style(width, s.Height(20), s.MinHeight(0), s.Padding(0), s.BorderWidth(0), s.Justify(s.End))
			card.resetHint(btn, label)
		})
	})
}

func (card *detail) resetHint(btn ui.Element, label ui.Reader[string]) {
	id := btn.ID()
	inView := btn.InView(ui.InViewOptions{})
	// A tap ends with a pointer leave. Keep an activated hint until dismissal.
	activated := false
	dismiss := func() {
		activated = false
		if card.resetTip.Peek() == id {
			card.resetTip.Set(0)
		}
	}
	show := func() {
		if card.visible.Peek() && inView.Peek() && card.available() {
			card.resetTip.Set(id)
		}
	}
	btn.OnHover(func(over bool) {
		if over {
			activated = false
			show()
		} else if !activated && !ui.Untrack(btn.FocusVisible) {
			dismiss()
		}
	}).OnPressOutside(dismiss)
	// Tab can focus an offscreen button before the scroll view reveals it.
	readers.WatchBool(func() bool {
		return btn.FocusVisible() && inView.Get() && card.visible.Get()
	}, func(focused, _ bool) {
		if focused {
			show()
		} else {
			dismiss()
		}
	})
	bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() }, func(bool) {
		activated = true
		show()
	})
	ui.OnCleanup(dismiss)
	ui.Show(func() bool { return card.resetTip.Get() == id }, func() {
		mode := ui.Untrack(func() DisplayMode { return card.mode() })
		readers.WatchBool(func() bool {
			return !card.visible.Get() || !inView.Get() || card.host.disabled.Get() || card.pool.Get().Disabled || mode != card.mode()
		}, func(close, _ bool) {
			if close {
				dismiss()
			}
		})
		ui.AttachTo(btn, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).Label(label.Get).IgnoreInput(true).Style(paintutil.LabelTipStyle(card.host.tokens))
			tip.OverlayShortcut(0, ui.KeyEscape, dismiss)
			ui.Text(label.Get)
		})
	})
}
