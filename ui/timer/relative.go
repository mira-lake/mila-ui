package timer

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// RelativeTimeOptions configures a relative event timestamp readout.
// Disable the trigger by chaining .Disabled(...) on the returned element or an
// ancestor container.
type RelativeTimeOptions struct {
	// Label overrides the accessible name of the relative time trigger button.
	Label prop.Text
}

const (
	relUnknownEvent uint64 = iota
	relUnknownNow
	relNow
	relSoon
	relMinutes
	relHours
	relDays
	relWeeks
	relDate
	relYearDate
)

const relFutureBit uint64 = 1 << 4

func relativeStateKey(event, now time.Time) uint64 {
	if event.IsZero() {
		return relUnknownEvent
	}
	if now.IsZero() {
		return relUnknownNow
	}
	future := event.After(now)
	var futureFlag uint64
	// Sub saturates for extreme dates; subtract in the positive direction rather
	// than negating a possibly minimum duration.
	age := now.Sub(event)
	if future {
		futureFlag = relFutureBit
		age = event.Sub(now)
	}
	switch {
	case age < time.Minute:
		if future {
			return relSoon | futureFlag
		}
		return relNow
	case age < time.Hour:
		return relMinutes | futureFlag | (uint64(age/time.Minute) << 5)
	case age < 24*time.Hour:
		return relHours | futureFlag | (uint64(age/time.Hour) << 5)
	case age < 7*24*time.Hour:
		return relDays | futureFlag | (uint64(age/(24*time.Hour)) << 5)
	case age < 35*24*time.Hour:
		return relWeeks | futureFlag | (uint64(age/(7*24*time.Hour)) << 5)
	default:
		year, month, day := event.Date()
		packed := (uint64(month) << 5) | (uint64(day) << 9) | (uint64(int64(year)) << 14)
		if year != now.In(event.Location()).Year() {
			return relYearDate | futureFlag | packed
		}
		return relDate | futureFlag | packed
	}
}

func formatRelativeState(key uint64, language string) string {
	kind := key & 0xF
	if kind == relUnknownEvent || kind == relUnknownNow {
		return "—"
	}
	language = i18n.NormalizeLocale(language)
	format := func(k string, args map[string]any) string { return i18n.Catalog.Format(language, k, args) }
	future := key&relFutureBit != 0
	switch kind {
	case relNow:
		return format("inlineTimeNow", nil)
	case relSoon:
		return format("inlineTimeSoon", nil)
	case relDate, relYearDate:
		month := int((key >> 5) & 0xF)
		day := int((key >> 9) & 0x1F)
		year := int(int64(key) >> 14)
		k := "inlineTimeDate"
		if kind == relYearDate {
			k = "inlineTimeYearDate"
		}
		text := format(k, map[string]any{
			"year":  strconv.Itoa(year),
			"month": strconv.Itoa(month),
			"day":   strconv.Itoa(day),
		})
		if future {
			return format("inlineTimeFutureDate", map[string]any{"date": text})
		}
		return text
	}
	var k string
	switch kind {
	case relMinutes:
		k = "inlineTimeMinutes"
	case relHours:
		k = "inlineTimeHours"
	case relDays:
		k = "inlineTimeDays"
	case relWeeks:
		k = "inlineTimeWeeks"
	default:
		return "—"
	}
	n := int64((key >> 5) & 0x3F)
	text := format(k, map[string]any{"n": strconv.FormatInt(n, 10)})
	if future {
		return format("inlineTimeFuture", map[string]any{"time": text})
	}
	return format("inlineTimePast", map[string]any{"time": text})
}

// FormatRelativeTime formats an event using the requested locale and host catalog.
// Simplified Chinese is the library source language. An empty language selects
// Chinese, consistently with RelativeTime's labels.
// Past ages below one minute say now; whole minutes, hours, days and weeks are
// floored at 1m, 1h, 24h and 7d. At 35d it shows a local month/day, with year when
// different from Now in Time's location. Future times use the same thresholds
// with explicit future wording, including below one minute. Zero inputs return —.
func FormatRelativeTime(event, now time.Time, language string) string {
	return formatRelativeState(relativeStateKey(event, now), language)
}

func formatFullDate(ev time.Time) string {
	if ev.IsZero() {
		return ""
	}
	_, offset := ev.Zone()
	if offset%60 != 0 {
		return ev.Format("2006-01-02 15:04:05 -07:00:00 MST")
	}
	return ev.Format("2006-01-02 15:04:05 -07:00 MST")
}

func readTime(fn func() time.Time) time.Time {
	if fn == nil {
		return time.Time{}
	}
	return fn()
}

// RelativeTime renders a compact event timestamp independent of duration timers.
// Nil event or now getters yield zero time.Time values (rendered as unknown).
// Event's location controls absolute dates; convert it with Time.In before
// calling to choose the viewer's time zone. It exposes the full date, numeric
// UTC offset and zone in native semantics and a tooltip. Its native button
// opens the same detail on Enter, Space or pointer; Escape dismisses it. The
// application owns now and refresh scheduling: this function never reads a
// clock, schedules time refreshes or starts a ticker. Detail text is selectable;
// its copy action writes the displayed full date without future/observation
// annotations and is disabled for an unknown event. If the displayed event date
// changes while the copy button is held by pointer or keyboard, releasing that
// press cancels copying.
func RelativeTime(event, now func() time.Time, o RelativeTimeOptions) ui.Element {
	c := ui.Current()

	relKeyMemo := ui.NewMemo(func() uint64 {
		ev := readTime(event)
		if ev.IsZero() {
			return relUnknownEvent
		}
		return relativeStateKey(ev, readTime(now))
	})
	valueMemo := ui.NewMemo(func() string {
		key := relKeyMemo.Get()
		kind := key & 0xF
		if kind == relUnknownEvent || kind == relUnknownNow {
			return "—"
		}
		return formatRelativeState(key, i18n.ResolveLocaleIn(c))
	})
	labelMemo := ui.NewMemo(func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inlineTimeLabel", nil)
	})
	dateMemo := ui.NewMemo(func() string {
		return formatFullDate(readTime(event))
	})
	detailMemo := ui.NewMemo(func() string {
		if d := dateMemo.Get(); d != "" {
			return d
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inlineTimeUnknown", nil)
	})
	noteKindMemo := ui.NewMemo(func() int {
		key := relKeyMemo.Get()
		kind := key & 0xF
		if kind == relUnknownEvent {
			return 0
		}
		if kind == relUnknownNow {
			return 1
		}
		if key&relFutureBit != 0 {
			return 2
		}
		return 0
	})
	noteMemo := ui.NewMemo(func() string {
		switch noteKindMemo.Get() {
		case 1:
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "inlineTimeUnknownNow", nil)
		case 2:
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "inlineTimeFutureDetail", nil)
		default:
			return ""
		}
	})
	descMemo := ui.NewMemo(func() string {
		d := detailMemo.Get()
		if n := noteMemo.Get(); n != "" {
			return d + " · " + n
		}
		return d
	})
	hasNoteMemo := ui.NewMemo(func() bool { return noteKindMemo.Get() != 0 })
	copyDisabledMemo := ui.NewMemo(func() bool { return dateMemo.Get() == "" })

	open := ui.NewSignal(false)
	alive := true

	btnStyle := button.Style{Variant: button.Quiet, Size: button.Compact}

	var valText ui.Element
	root := button.Button(labelMemo.Get, button.Options{
		Style: btnStyle,
		Content: func() {
			valText = ui.Text(valueMemo.Get).Style(
				s.FontFeatures("tnum"),
				s.SingleLine(true),
			).AccessHidden(true)
		},
	})
	tokens := paintutil.ObserveTheme(root)
	if valText.Valid() {
		valText.Style(paintutil.CaptionSize(tokens))
	}
	effDis := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)
	overlay.BindAnchorLifecycle(root)

	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
		disSentinel = ui.Element{}
		root = ui.Element{}
		valText = ui.Element{}
	})

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		isOpen := open.Get()
		base := s.Of(
			s.Padding(0, 4),
			s.MinWidth(0),
			s.AlignSelf(s.Start),
			s.Radius(tok.Radius.Control),
		)
		if isOpen {
			return s.Of(
				base,
				s.Background(tok.Action.GhostHover),
				s.TextColor(tok.Action.OnGhost),
				s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Text)),
			)
		}
		return s.Of(
			base,
			s.TextColor(tok.Text.Muted),
			s.Disabled(s.TextColor(tok.Disabled.Text)),
		)
	})).
		Value(valueMemo.Get).
		Description(func() string {
			if !open.Get() {
				return ""
			}
			return descMemo.Get()
		}).
		Tooltip(func() string {
			if open.Get() {
				return ""
			}
			return descMemo.Get()
		}).
		Expanded(open)

	act := overlay.WatchAnchorWith(root, overlay.WatchAnchorOptions{
		Open:     open,
		Disabled: effDis,
	})

	mount.BindRootGuardedClick(root, func() bool {
		return alive
	}, func() {
		open.Set(!open.Peek())
	})
	var escape mount.EscapePress
	root.OnKey(func(ev ui.KeyEvent) bool {
		if mount.RepeatActivation(ev) {
			return true
		}
		if escape.Handle(ev) {
			return true
		}
		if ev.Mods == 0 && ev.Key == ui.KeyEscape && open.Peek() {
			escape.Take()
			open.Set(false)
			return true
		}
		return false
	})

	popOpts := surface.PopoverOptions{
		AutoWidth: true,
		MaxWidth:  340,
		Padding:   10,
		Gap:       6,
		Configure: func(panel ui.Element) {
			panel.Style(s.Margin(4, 0, 0, 0))
			// Focused details take Escape before another open overlay can claim it.
			panel.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods == 0 && ev.Key == ui.KeyEscape {
					escape.Take()
					open.Set(false)
					if root.Valid() {
						root.Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				}
				return false
			})
		},
	}

	paintutil.InertOwner().Disabled(effDis.Get).Children(func() {
		surface.PopoverWith(root, open, popOpts, func() {
			ui.Text(labelMemo.Get).Style(paintutil.Caption(tokens))
			ui.Text(detailMemo.Get).Style(
				s.MinWidth(0),
				paintutil.BodySize(tokens),
				s.FontFeatures("tnum"),
			).Selectable()
			ui.Show(hasNoteMemo, func() {
				ui.Text(noteMemo.Get).Style(
					s.MinWidth(0),
					paintutil.MutedCaption(tokens),
				)
			})

			copyBtn := buttonface.LiveButton(i18n.Live(c, "inlineTimeCopy"), buttonface.ContentOptions{
				Icon:  icons.Copy,
				Style: buttonface.Style{Variant: buttonface.Neutral, Size: buttonface.Small},
			}, buttonface.StyleOpts{InsetFocusRing: true}).Style(s.Margin(2, 0, 0, 0), s.AlignSelf(s.Start))

			var (
				copyTargetGen     uint64
				prevTargetDate    string
				prevTargetInstant time.Time
				nextTargetDate    string
				nextTargetInstant time.Time
			)
			sameCopyTarget := func(dA string, tA time.Time, dB string, tB time.Time) bool {
				return dA == dB && tA.IsZero() == tB.IsZero() && tA.Equal(tB)
			}
			readers.Watch(func() bool {
				nextTargetDate = dateMemo.Get()
				nextTargetInstant = readTime(event).Round(0)
				return sameCopyTarget(nextTargetDate, nextTargetInstant, prevTargetDate, prevTargetInstant)
			}, func() {
				prevTargetDate, prevTargetInstant = nextTargetDate, nextTargetInstant
				copyTargetGen++
			})
			copyTargetBlocked := mount.GuardTargetRelease(copyBtn, func() func() bool {
				startGen := copyTargetGen
				startDate := ui.Untrack(dateMemo.Get)
				var startInstant time.Time
				readers.Untrack(func() { startInstant = readTime(event).Round(0) })
				return func() bool {
					curDate := ui.Untrack(dateMemo.Get)
					var curInstant time.Time
					readers.Untrack(func() { curInstant = readTime(event).Round(0) })
					return copyTargetGen == startGen && sameCopyTarget(curDate, curInstant, startDate, startInstant)
				}
			})

			allowCopy := func() bool {
				blocked := copyTargetBlocked()
				if !alive || blocked {
					return false
				}
				ui.Flush()
				if paintutil.DisabledNow(root, disSentinel) {
					open.Set(false)
					return false
				}
				if copyDisabledMemo.Peek() || effDis.Peek() || !act() {
					return false
				}
				return true
			}

			ui.Watch(copyDisabledMemo.Get, func(disabled, _ bool) {
				if disabled && copyBtn.Focused() && act() && !mount.DisabledSync(root, disSentinel) {
					root.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
			copyBtn.Disabled(copyDisabledMemo)
			status := clipboard.Bind[string](copyBtn, func() string {
				return dateMemo.Peek()
			}, clipboard.Options[string]{
				Source:   dateMemo,
				Duration: 2 * time.Second,
				Disabled: copyDisabledMemo,
				Allow:    allowCopy,
			})
			copyBtn.Description(func() string {
				if key := status.Get().FeedbackKey(); key != "" {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				return ""
			})
		})
	})

	return root
}
