package gallery

import (
	_ "embed"
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

//go:embed recordings/summary-stream.json
var summaryStreamJSON []byte

type summaryDelta struct {
	AtMS int64
	Part int
	Text string
}

var summaryStream = func() (r struct {
	ItemID     string
	DurationMS int64
	Deltas     []summaryDelta
	Summary    []string
}) {
	if err := json.Unmarshal(summaryStreamJSON, &r); err != nil {
		panic(err)
	}
	return
}()

type summaryReplay struct {
	restart bool
	row     sessionRowState
	started time.Time
	applied int
	parts   []string
}

func (r *summaryReplay) appendDelta(delta summaryDelta) {
	for len(r.parts) <= delta.Part {
		r.parts = append(r.parts, "")
	}
	r.parts[delta.Part] += delta.Text
}

func (r *summaryReplay) render(c *ui.Context, width float32, prefs *toolCallIconSettings, frame toolReplayFrame) {
	now := frame.now
	if r.restart {
		// Play from the first visible text, preserving the recorded intervals.
		r.started = now.Add(-time.Duration(summaryStream.Deltas[0].AtMS) * time.Millisecond)
		r.applied, r.parts, r.restart = 0, nil, false
	}
	item := sessionItem{ID: summaryStream.ItemID, Type: "Reasoning", Status: "completed", Summary: summaryStream.Summary}
	duration := time.Duration(summaryStream.DurationMS) * time.Millisecond
	elapsed := duration
	if !r.started.IsZero() {
		elapsed = min(duration, now.Sub(r.started))
		if elapsed < duration {
			next := duration
			for r.applied < len(summaryStream.Deltas) {
				delta := summaryStream.Deltas[r.applied]
				at := time.Duration(delta.AtMS) * time.Millisecond
				if at > elapsed {
					next = at
					break
				}
				r.appendDelta(delta)
				r.applied++
			}
			item.Status, item.Summary = "inProgress", r.parts
			frame.after(c, next-elapsed)
		} else {
			r.started = time.Time{}
		}
	}
	entry := sessionEntry{Item: item}
	o := entry.header(c.Locale())
	o.Style = prefs.selectedCardStyle()
	o.IconColor = entry.iconColor(c.Theme(), prefs)
	o.BusyIconAccent = prefs.busyIconAccentEnabled()
	o.NameWidth, o.Elapsed = width, toolCallElapsed(elapsed)
	o.Detail = func() { item.detail(c, &r.row) }
	if r.row.open && !o.Busy {
		o.Actions = func() {
			toolCallFooter(c, func() {
				button.Button(c.Key("replay"), galleryText(c.Locale(), "callReplaySummary"), button.Options{Icon: icons.RotateCcw(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
					r.restart = true
				})
			})
		}
	}
	card.ToolCall(c.Key(item.ID), &r.row.open, o)
}
