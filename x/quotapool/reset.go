package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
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
func (card *detail) resetClock(groups ui.Reader[*occurrenceTable]) func() resetClock {
	tick := ui.NewSignal(0)
	var curClock resetClock
	var hasClock bool
	clockVer := readers.VersionMemo(func() bool {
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
						if !hasClock || clock != curClock {
							curClock = clock
							hasClock = true
							return true
						}
						return false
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
		if !hasClock || clock != curClock {
			curClock = clock
			hasClock = true
			return true
		}
		return false
	})
	readClock := func() resetClock {
		clockVer.Get()
		return curClock
	}
	// A one-shot wakeup can precede the wall-clock boundary. A new tick
	// means the previous timer was consumed even if the boundary is unchanged.
	type wakeup struct {
		next time.Time
		tick int
	}
	var nextW, prevW wakeup
	hasPrevW := false
	readers.Watch(func() bool {
		nextW = wakeup{next: readClock().next, tick: tick.Get()}
		return hasPrevW && nextW == prevW
	}, func() {
		w := nextW
		prevW = nextW
		hasPrevW = true
		if !w.next.IsZero() {
			ui.OnCleanup(card.c.After(w.next.Sub(card.c.Now()), func() { tick.Set(tick.Peek() + 1) }))
		}
	})
	return readClock
}

func (card *detail) resetColumn(window ui.Element, win func() Window, clock func() resetClock, muted s.Attr) {
	ui.Show(func() bool { return clock().column }, func() {
		var curAt time.Time
		var hasAt bool
		atVer := readers.VersionMemo(func() bool {
			next := win().ResetsAt
			if !hasAt || next != curAt {
				curAt = next
				hasAt = true
				return true
			}
			return false
		})
		readAt := func() time.Time {
			atVer.Get()
			return curAt
		}
		width := s.Of(s.Width(64), s.NoShrink(true))
		ui.DynamicOn(func() bool { return readAt().IsZero() }, func(missing bool) {
			value := func() string { return "—" }
			if !missing {
				value = ui.NewMemo(func() string {
					left := readAt().Sub(clock().now)
					if left <= 0 {
						return "—"
					}
					return timer.FormatCountdown(left, timer.Compact)
				}).Get
			}
			label := ui.NewMemo(func() string {
				if missing {
					return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolResetMissing", nil)
				}
				local := readAt().Local()
				return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolResetAt", map[string]any{
					"month": local.Format("1"), "day": local.Format("2"), "time": local.Format("15:04"),
				})
			})
			btn := button.Button(func() string { return value() + " · " + label.Get() }, button.Options{
				Style:   button.Style{Size: button.Mini, Variant: button.Quiet, NoTabStop: missing},
				Content: func() { ui.Text(value).AccessHidden(true).Style(muted, s.FontFeatures("tnum")) },
			}).Key("quotapool-reset").KeepFocus().Style(width, s.Height(20), s.MinHeight(0), s.Padding(0), s.BorderWidth(0), s.Justify(s.End))
			card.resetHint(window, btn, label, missing)
		})
	})
}

func (card *detail) resetHint(window, btn ui.Element, label ui.Reader[string], missing bool) {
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
	if !missing {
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
	}
	bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() }, func(bool) {
		activated = true
		show()
	})
	ui.OnCleanup(dismiss)
	ui.Show(func() bool { return card.resetSelected.Is(id) }, func() {
		var mode DisplayMode
		readers.Untrack(func() { mode = card.mode() })
		readers.WatchBool(func() bool {
			return !card.visible.Get() || !inView.Get() || card.host.disabled.Get() || card.pool.Get().Disabled || mode != card.mode()
		}, func(close, _ bool) {
			if close {
				dismiss()
			}
		})
		ui.AttachTo(card.root, edgePlacement(false, theme.SpaceInline), func(tip ui.Element) {
			card.placeReadingTip(tip, window)
			tip.Role(ui.RoleTooltip).Label(label.Get).IgnoreInput(true).Style(paintutil.LabelTipStyle(card.host.tokens))
			tip.OverlayShortcut(0, ui.KeyEscape, dismiss)
			ui.Text(label.Get)
		})
	})
}
