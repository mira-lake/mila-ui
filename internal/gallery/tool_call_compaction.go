package gallery

import (
	"fmt"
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
	start   time.Time
	restart bool
}

func (r *compactionReplay) render(c *ui.Context, width float32, m inventoryMaterial, row *sessionRowState) {
	const speed = 8
	record := m.Compaction
	duration := time.Duration(record.CompletedAtMs-record.StartedAtMs) * time.Millisecond
	now := c.Now()
	if r.restart {
		r.start, r.restart = now, false
	}
	elapsed := duration
	if !r.start.IsZero() {
		elapsed = min(duration, now.Sub(r.start)*speed)
		if elapsed >= duration {
			r.start = time.Time{}
		} else if !c.WindowHidden() {
			// The clock ticks once per recorded second; the field paints independently.
			c.After(min(time.Second-elapsed%time.Second, duration-elapsed) / speed)
		}
	}
	running := !r.start.IsZero()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	before, after := compactionTokens(record.Before), compactionTokens(record.After)
	o := card.ToolCallOptions{
		NameWidth: width, Name: text("callHeadCompactName"), Icon: icons.Layers(), CompactionField: true,
		Summary: compactionShort(record.Before) + " → " + compactionShort(record.After) + " tokens", Status: text("callDone"), Succeeded: !running,
		Elapsed: toolCallElapsed(elapsed), Busy: running, HideStatusText: true,
	}
	if running {
		o.Summary, o.Status = text("callCompactActive"), text("callBusy")
	}
	o.Detail = func() {
		t := c.Theme()
		ui.Text(c, text("callCompactPurpose")).FillWidth().MinWidth(0).FontSize(13).TextColor(t.Text)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Padding(3, 0).Children(func() {
			compactionReading(c, text("callCompactBefore"), before, t.TextMuted)
			ui.Icon(c, icons.ArrowRight()).Size(15, 15).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			if running {
				compactionReading(c, text("callCompactAfter"), "…", t.TextMuted)
			} else {
				compactionReading(c, text("callCompactAfter"), after, t.Focus.Mix(t.Text, .55))
			}
		})
		if !running && record.Before > 0 {
			ui.Row(c).FillWidth().Height(4).Radius(2).Clip().Background(t.Text.Alpha(.09)).AccessHidden(true).Children(func() {
				ui.Box(c).WidthPercent(min(100, 100*float32(record.After)/float32(record.Before))).Height(4).Radius(2).Background(t.Focus.Mix(t.TextMuted, .30))
			})
		}
	}
	if row.open && !running {
		o.Actions = func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				receipt := text("callCompactDuration") + " · " + fmt.Sprintf("%.3f s", duration.Seconds())
				ui.Text(c, receipt).FontFeatures("tnum").FontSize(11).TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0)
				button.Button(c.Key("replay"), text("callCompactReplay"), button.ButtonOptions{Icon: icons.RotateCcw(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { r.restart = true })
			})
		}
	}
	card.ToolCall(c.Key(m.Event), &row.open, o)
}

func compactionReading(c *ui.Context, label, value string, ink ui.Color) {
	ui.Column(c).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(c.Theme().TextMuted)
		ui.Text(c, value).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(ink)
	})
}
