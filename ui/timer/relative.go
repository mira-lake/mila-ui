package timer

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// RelativeTimeOptions describes an event observed at an explicit Now.
// A zero Time or Now means unknown. Time's location controls absolute dates;
// convert it with Time.In before calling to choose the viewer's time zone.
// Optional *Func fields override their static counterparts reactively when non-nil.
type RelativeTimeOptions struct {
	Time, Now    time.Time
	TimeFunc     func() time.Time
	NowFunc      func() time.Time
	Label        string
	LabelFunc    func() string
	Disabled     bool
	DisabledFunc func() bool
}

// FormatRelativeTime formats an event using the requested locale and host catalog.
// Simplified Chinese is the library source language. An empty language selects
// Chinese, consistently with RelativeTime's labels.
// Past ages below one minute say now; whole minutes, hours, days and weeks are
// floored at 1m, 1h, 24h and 7d. At 35d it shows a local month/day, with year when
// different from Now in Time's location. Future times use the same thresholds
// with explicit future wording, including below one minute. Zero inputs return —.
func FormatRelativeTime(event, now time.Time, language string) string {
	if event.IsZero() || now.IsZero() {
		return "—"
	}
	language = i18n.NormalizeLocale(language)
	format := func(key string, args map[string]any) string { return i18n.Catalog.Format(language, key, args) }
	future := event.After(now)
	// Sub saturates for extreme dates; subtract in the positive direction rather
	// than negating a possibly minimum duration.
	age := now.Sub(event)
	if future {
		age = event.Sub(now)
	}
	if age < time.Minute {
		if future {
			return format("inlineTimeSoon", nil)
		}
		return format("inlineTimeNow", nil)
	}
	key, n := "", int64(0)
	switch {
	case age < time.Hour:
		key, n = "inlineTimeMinutes", int64(age/time.Minute)
	case age < 24*time.Hour:
		key, n = "inlineTimeHours", int64(age/time.Hour)
	case age < 7*24*time.Hour:
		key, n = "inlineTimeDays", int64(age/(24*time.Hour))
	case age < 35*24*time.Hour:
		key, n = "inlineTimeWeeks", int64(age/(7*24*time.Hour))
	default:
		year, month, day := event.Date()
		key = "inlineTimeDate"
		if year != now.In(event.Location()).Year() {
			key = "inlineTimeYearDate"
		}
		text := format(key, map[string]any{"year": strconv.Itoa(year), "month": strconv.Itoa(int(month)), "day": strconv.Itoa(day)})
		if future {
			return format("inlineTimeFutureDate", map[string]any{"date": text})
		}
		return text
	}
	text := format(key, map[string]any{"n": strconv.FormatInt(n, 10)})
	if future {
		return format("inlineTimeFuture", map[string]any{"time": text})
	}
	return format("inlineTimePast", map[string]any{"time": text})
}

type relativeSnap struct {
	value       string
	label       string
	detail      string
	date        string
	note        string
	description string
	timeZero    bool
}

// RelativeTime renders a compact event timestamp independent of duration timers.
// It exposes the full date, numeric UTC offset and zone in native semantics and
// a tooltip. Its native button opens the same detail on Enter, Space or pointer;
// Escape dismisses it. The application owns Now and refresh scheduling: this
// function never reads a clock, schedules time refreshes or starts a ticker.
// Detail text is selectable; its copy action writes the displayed full date
// without future/observation annotations and is disabled for an unknown event.
func RelativeTime(o RelativeTimeOptions) ui.Element {
	c := ui.Current()
	readTime, _, _ := timeOpt(o.Time, o.TimeFunc)
	readNow, _, _ := timeOpt(o.Now, o.NowFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)

	snapMemo := ui.NewMemo(func() relativeSnap {
		loc := i18n.ResolveLocaleIn(c)
		ev := readTime()
		now := readNow()
		val := FormatRelativeTime(ev, now, loc)
		label := readLabel()
		if label == "" {
			label = i18n.TextFor(loc, "inlineTimeLabel", nil)
		}
		detail := i18n.TextFor(loc, "inlineTimeUnknown", nil)
		date := ""
		note := ""
		if !ev.IsZero() {
			date = ev.Format("2006-01-02 15:04:05 -07:00 MST")
			detail = date
			if now.IsZero() {
				note = i18n.TextFor(loc, "inlineTimeUnknownNow", nil)
			} else if ev.After(now) {
				note = i18n.TextFor(loc, "inlineTimeFutureDetail", nil)
			}
		}
		desc := detail
		if note != "" {
			desc += " · " + note
		}
		return relativeSnap{
			value:       val,
			label:       label,
			detail:      detail,
			date:        date,
			note:        note,
			description: desc,
			timeZero:    ev.IsZero(),
		}
	})

	open := ui.NewSignal(false)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
	})

	btnStyle := button.Style{Variant: button.Quiet, Size: button.Compact}
	if disabledDyn {
		btnStyle.DisabledFunc = readDisabled
	} else if initDisabled {
		btnStyle.Disabled = true
	}

	probe := paintutil.NewHostProbe(true, nil, func(dis bool) {
		if dis && open.Peek() {
			open.Set(false)
		}
	})
	tokens := probe.Tokens()

	root := button.Button(func() string { return snapMemo.Get().label }, button.Options{
		Style: btnStyle,
		Content: func() {
			ui.Text(func() string { return snapMemo.Get().value }).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.FontFeatures("tnum"),
					s.SingleLine(true),
				)
			})).AccessHidden(true)
		},
	})
	overlay.BindAnchorLifecycle(root)
	probe.AttachLeaf(root)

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
		Value(func() string { return snapMemo.Get().value }).
		Description(func() string {
			if !open.Get() {
				return ""
			}
			return snapMemo.Get().description
		}).
		Tooltip(func() string {
			if open.Get() {
				return ""
			}
			return snapMemo.Get().description
		}).
		Expanded(open)

	syncDisabled := readers.Pair[bool]{
		Read:   func() bool { return readDisabled() || probe.Get() },
		Sample: func() bool { return ui.Untrack(readDisabled) || probe.Peek() },
	}
	act := overlay.WatchAnchorWith(root, overlay.WatchAnchorOptions{
		Open:     open,
		Disabled: syncDisabled,
	})

	rootGuard := mount.GuardPress(root, probe, nil, func() bool {
		if probe.Peek() {
			return true
		}
		return ui.Untrack(readDisabled)
	})
	root.OnClick(func() {
		if !alive || !rootGuard.AllowClick() {
			return
		}
		open.Set(!open.Peek())
	})
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeyEscape && open.Peek() {
			open.Set(false)
			return true
		}
		return false
	})

	dateMemo := ui.NewMemo(func() string { return snapMemo.Get().date })
	noteMemo := ui.NewMemo(func() string { return snapMemo.Get().note })
	hasNoteMemo := ui.NewMemo(func() bool { return noteMemo.Get() != "" })
	copyDisabledMemo := ui.NewMemo(func() bool { return snapMemo.Get().timeZero })

	popOpts := surface.PopoverOptions{
		AutoWidth:    true,
		MaxWidth:     340,
		Padding:      10,
		Gap:          6,
		NoScroll:     true,
		DisabledFunc: syncDisabled.Get,
		Configure: func(panel ui.Element) {
			panel.Style(s.Padding(10, 12), s.Margin(4, 0, 0, 0))
			// Focused details take Escape before another open overlay can claim it.
			panel.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods == 0 && ev.Key == ui.KeyEscape {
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

	surface.PopoverWith(root, open, popOpts, func() {
		ui.Text(func() string { return snapMemo.Get().label }).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		}))
		ui.Text(func() string { return snapMemo.Get().detail }).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.MinWidth(0), s.FontSize(tok.Typography.Body), s.FontFeatures("tnum"))
		})).Selectable()
		ui.Show(hasNoteMemo, func() {
			ui.Text(noteMemo.Get).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}))
		})

		copyBtn := button.Button(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "inlineTimeCopy", nil)
		}, button.Options{
			Icon:  icons.Copy(),
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
		}).Style(s.Margin(2, 0, 0, 0), s.AlignSelf(s.Start))

		copyGuard := mount.GuardPress(copyBtn, probe, nil, func() bool {
			if probe.Peek() {
				return true
			}
			return copyDisabledMemo.Peek() || syncDisabled.Peek()
		})

		allowCopy := func() bool {
			if !alive || !copyGuard.AllowClick() {
				return false
			}
			ui.Flush()
			if probe.IsDisabledSync() {
				open.Set(false)
				return false
			}
			if copyDisabledMemo.Peek() || syncDisabled.Peek() || !act() {
				return false
			}
			return true
		}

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

	return root
}
