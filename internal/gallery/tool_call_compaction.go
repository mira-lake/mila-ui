package gallery

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func (r *compactionReplay) render(c *ui.Context, width float32, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	const speed = 8
	record := m.Compaction
	duration := time.Duration(record.CompletedAtMs-record.StartedAtMs) * time.Millisecond
	now := frame.now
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
			frame.after(c, min(time.Second-elapsed%time.Second, duration-elapsed)/speed)
		}
	}
	running := !r.start.IsZero()
	o := compactionOptions(c, width, record.Before, record.After, elapsed, running, prefs, func() { r.restart = true })
	r.reading.render(c.Key(m.Event), o)
}

// Compaction settles to its header once per run. Reading a completed card
// is a separate disclosure choice.
type compactionDisclosure struct {
	open, running bool
}

func (d *compactionDisclosure) render(c *ui.Context, o card.ToolCallOptions) {
	if d.running && o.Succeeded {
		d.open = false
	}
	d.running = o.Busy
	card.ToolCall(c, &d.open, o)
}

func compactionOptions(c *ui.Context, width float32, before, after int, elapsed time.Duration, running bool, prefs *toolCallIconSettings, onReplay func()) card.ToolCallOptions {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		Style: prefs.selectedCardStyle(), NameWidth: width, Name: text("callHeadCompactName"),
		Icon: icons.Layers(), IconColor: prefs.colorForCategory(c.Theme(), "system"), BusyIconAccent: prefs.busyIconAccentEnabled(), CompactionField: true,
		Summary: compactionShort(before) + " → " + compactionShort(after), Status: text("callDone"), Succeeded: !running,
		Elapsed: toolCallElapsed(elapsed), Busy: running, HideStatusText: true,
	}
	if running {
		o.Summary, o.Status = text("callCompactActive"), text("callBusy")
	}
	o.Detail = func() { renderCompactionReading(c, before, after, running, onReplay) }
	return o
}

func renderCompactionReading(c *ui.Context, before, after int, running bool, onReplay func()) {
	t := c.Theme()
	ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Text(c, compactionTokens(before)).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(t.TextMuted)
			ui.Icon(c, icons.ArrowRight()).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			ui.Row(c).MinWidth(0).AlignItems(ui.Baseline).Gap(5).Children(func() {
				value, ink := compactionTokens(after), t.Focus.Mix(t.Text, .55)
				if running {
					value, ink = "…", t.TextMuted
				}
				ui.Text(c, value).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(ink)
				ui.Text(c, "tokens").FontSize(11).TextColor(t.TextMuted)
			})
		})
		if !running && before > 0 && after < before {
			if pct := int(math.Round(100 * float64(before-after) / float64(before))); pct > 0 {
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Text.Alpha(.06)).Border(1, t.Border.Alpha(.38)).Shrink(0).Children(func() {
					ui.Text(c, fmt.Sprintf("−%d%%", pct)).FontFeatures("tnum").FontSize(11).FontWeight(500).TextColor(t.TextMuted)
				})
			}
		}
		if !running && onReplay != nil {
			ui.Box(c).Grow(1).AccessHidden(true)
			label := galleryText(c.Locale(), "callCompactReplay")
			button.IconButton(c.Key("replay"), label, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).
				Size(26, 26).Tooltip(label).OnClick(onReplay)
		}
	})
	if !running && before > 0 {
		ui.Row(c).FillWidth().Height(5).Radius(2.5).Clip().Background(t.Text.Alpha(.09)).AccessHidden(true).Children(func() {
			ui.Box(c).WidthPercent(min(100, 100*float32(after)/float32(before))).Height(5).Radius(2.5).Background(t.Focus.Mix(t.TextMuted, .22))
		})
	}
}
