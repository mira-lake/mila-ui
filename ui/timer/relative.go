package timer

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RelativeTimeOptions describes an event observed at an explicit Now.
// A zero Time or Now means unknown. Time's location controls absolute dates;
// convert it with Time.In before calling to choose the viewer's time zone.
type RelativeTimeOptions struct {
	Time, Now time.Time
	Label     string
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
	if language == "" {
		language = "zh-Hans"
	}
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
	if age < 35*24*time.Hour {
		return format("inlineTimePast", map[string]any{"time": text})
	}
	return text
}

// RelativeTime renders a compact event timestamp independent of duration timers.
// It exposes the full date, numeric UTC offset and zone in native semantics and
// a tooltip. Its native button opens the same detail on Enter, Space or pointer;
// Escape dismisses it. The application owns Now and refresh scheduling: this
// function never reads a clock, schedules time refreshes or starts a ticker.
// Detail text is selectable; its copy action writes the displayed full date
// without future/observation annotations and is disabled for an unknown event.
func RelativeTime(c *ui.Context, o RelativeTimeOptions) ui.Element {
	value := FormatRelativeTime(o.Time, o.Now, c.Locale())
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "inlineTimeLabel", nil)
	}
	detail := i18n.Text(c, "inlineTimeUnknown", nil)
	date := ""
	note := ""
	if !o.Time.IsZero() {
		date = o.Time.Format("2006-01-02 15:04:05 -07:00 MST")
		detail = date
		if o.Now.IsZero() {
			note = i18n.Text(c, "inlineTimeUnknownNow", nil)
		} else if o.Time.After(o.Now) {
			note = i18n.Text(c, "inlineTimeFutureDetail", nil)
		}
	}
	description := detail
	if note != "" {
		description += " · " + note
	}
	root := button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet, Size: button.Small}).
		Height(24).Padding(0, 4).MinWidth(0).AlignSelf(ui.Start).Label(label).Value(value).Description(description)
	open := ui.Local(root, "relative-time-detail", func() bool { return false })
	act := overlay.WatchAnchor(c, root, open, nil)
	if !*open {
		root.Tooltip(description)
	}
	tok := theme.TokensFor(c.Theme())
	ink := tok.Text.Muted
	if *open {
		root.Background(tok.Action.GhostHover)
		ink = tok.Action.OnGhost
	}
	root.Children(func() {
		ui.Text(c, value).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(ink).SingleLine().AccessHidden(true)
	})
	toggle := func() {
		if !root.IsDisabled() {
			*open = !*open
		}
	}
	root.Expanded(*open).OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
	if act == nil {
		return root
	}
	dismiss := func() { *open = false }
	root.OnShortcut(0, ui.KeyEscape, dismiss)
	c.Key(open)
	ui.PopoverBase(c, root, open, func(panel ui.Element) {
		// Focused details take Escape before another open overlay can claim it.
		panel.OnShortcut(0, ui.KeyEscape, dismiss)
		w, _ := c.Size()
		border := tok.Border.Floating
		if tok.HighContrast {
			border = tok.Border.Base
		}
		surface.StyleFloating(c, panel, nil).Column().MaxWidth(max(0, min(340, w-24))).MinWidth(0).
			Padding(10, 12).Gap(6).Radius(6).Border(1, border).Margin(4, 0, 0, 0).AttachEdgeMargin(12)
		ui.Text(c, label).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
		ui.Text(c, detail).MinWidth(0).FontSize(theme.FontBody).FontFeatures("tnum").Selectable()
		if note != "" {
			ui.Text(c, note).MinWidth(0).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
		}
		copy := button.Button(c.Key("copy"), i18n.Text(c, "inlineTimeCopy", nil), button.Options{Icon: icons.Copy(), Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: o.Time.IsZero()}}).
			Margin(2, 0, 0, 0).AlignSelf(ui.Start)
		status := clipboard.BindWhen(c, copy, date, func() string { return date }, 2*time.Second, act)
		if key := status.FeedbackKey(); key != "" {
			copy.Description(i18n.Text(c, key, nil))
		}
	})
	return root
}
