package gallery

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// These are the last reported context usage before the compact request and the
// updated usage in its completion turn, not cumulative billing totals.
type recordedCompaction struct {
	Before, After              int
	StartedAtMs, CompletedAtMs int64
}

func compactionTokens(count int) string {
	s := strconv.Itoa(count)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// Keep both readings visible together in the narrow header. The disclosure
// retains the exact two counts.
func compactionShort(count int) string {
	if count >= 1000 {
		return fmt.Sprintf("%.0fk", float64(count)/1000)
	}
	return strconv.Itoa(count)
}

type compactionReplay struct {
	reading compactionDisclosure
	start   time.Time
	restart bool
}

func (r *compactionReplay) render(width float32, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	const speed = 8
	record := m.Compaction
	duration := time.Duration(record.CompletedAtMs-record.StartedAtMs) * time.Millisecond
	elapsedTime := ui.NewSignal(duration)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		var delay time.Duration
		if r.restart {
			r.start, r.restart = now, false
		}
		elapsed := duration
		if !r.start.IsZero() {
			elapsed = min(duration, now.Sub(r.start)*speed)
			if elapsed >= duration {
				r.start = time.Time{}
			} else {
				// The clock ticks once per recorded second; the field paints independently.
				delay = (min(time.Second-elapsed%time.Second, duration-elapsed) / speed)
			}
		}
		elapsedTime.Set(elapsed)
		return delay
	})
	running := ui.NewMemo(func() bool { return elapsedTime.Get() < duration })
	r.reading.render(prefs, running.Get, func(busy bool) card.ToolCallOptions {
		return compactionOptions(width, record.Before, record.After, duration, busy, prefs, func() { r.restart = true; tick() })
	}, elapsedTime.Get)
}

type compactionDisclosure struct {
	open    *ui.Signal[bool]
	running bool
}

func (d *compactionDisclosure) render(prefs *toolCallIconSettings, busy func() bool, options func(bool) card.ToolCallOptions, elapsed func() time.Duration) {
	open := toolOpen(&d.open)
	ui.Watch(busy, func(on, _ bool) {
		if d.running && !on {
			open.Set(false)
		}
		d.running = on
	})
	o := toolReceipt(func() card.ToolCallOptions { return options(busy()) })
	o.Detail = func() {
		ui.DynamicOn(busy, func(running bool) {
			if body := options(running).Detail; body != nil {
				body()
			}
		})
	}
	o.Elapsed = func() string { return toolCallElapsed(elapsed()) }
	prefs.mountToolCall("system", open, o)
}

func compactionOptions(width float32, before, after int, elapsed time.Duration, running bool, prefs *toolCallIconSettings, onReplay func()) card.ToolCallOptions {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		NameWidth: width, Name: prop.Str(text("callHeadCompactName")),
		Icon: icons.Layers(), BusyIconAccent: prefs.readBusyAccent, CompactionField: prop.True,
		Summary: prop.Str(compactionShort(before) + " → " + compactionShort(after)), Status: prop.Str(text("callDone")), Succeeded: prop.Flag(!running),
		Elapsed: prop.Str(toolCallElapsed(elapsed)), Busy: prop.Flag(running), HideStatusText: prop.True,
	}
	if running {
		o.Summary, o.Status = prop.Str(text("callCompactActive")), prop.Str(text("callBusy"))
	}
	o.Detail = func() { renderCompactionReading(before, after, running, onReplay) }
	return o
}

func renderCompactionReading(before, after int, running bool, onReplay func()) {
	c := ui.Current()

	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(7)).Children(func() {
			ui.Text(compactionTokens(before)).Style(style.FontFeatures("tnum"), style.FontSize(19), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			ui.Icon(icons.ArrowRight()).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
			ui.Row().Style(style.MinWidth(0), style.Align(style.Baseline), style.Gap(5)).Children(func() {
				value := compactionTokens(after)
				ink := func() style.Color {
					if running {
						return style.Palette.TextMuted
					}
					t := c.Theme()
					return t.Focus.Mix(t.Text, .55)
				}
				if running {
					value = "…"
				}
				ui.Text(value).Style(style.FontFeatures("tnum"), style.FontSize(19), style.FontWeight(600), style.TextColor(ink))
				ui.Text("tokens").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			})
		})
		if !running && before > 0 && after < before {
			if pct := int(math.Round(100 * float64(before-after) / float64(before))); pct > 0 {
				ui.Row().Style(style.Padding(1.5, 6), style.Radius(4), style.Background(style.Palette.Text.Alpha(.06)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.38)), style.NoShrink(true)).Children(func() {
					ui.Textf("−%d%%", pct).Style(style.FontFeatures("tnum"), style.FontSize(11), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
				})
			}
		}
		if !running && onReplay != nil {
			ui.Box().Style(style.Grow(1)).AccessHidden(true)
			label := galleryText(c.Locale(), "callCompactReplay")
			button.IconButton(label, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).
				Style(style.Width(26), style.Height(26)).Tooltip(label).OnClick(onReplay)
		}
	})
	if !running && before > 0 {
		ui.Row().Style(style.Width(style.Fill), style.Height(5), style.Radius(2.5), style.Overflow(style.Clip), style.Background(style.Palette.Text.Alpha(.09))).AccessHidden(true).Children(func() {
			ui.Box().Style(style.Width(style.Percent(min(100, 100*float32(after)/float32(before)))), style.Height(5), style.Radius(2.5), style.Background(func() style.Color { t := c.Theme(); return t.Focus.Mix(t.TextMuted, .22) }))
		})
	}
}
