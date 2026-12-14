package gallery

import (
	_ "embed"
	"encoding/json"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"time"

	"github.com/egoist/mygo/style"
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

func (r *summaryReplay) playback(frame toolReplayFrame) (ui.Reader[sessionItem], ui.Reader[time.Duration], func()) {
	elapsedTime := ui.NewSignal(time.Duration(0))
	current := ui.NewSignal(&sessionItem{})
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		var delay time.Duration
		before, restart := r.applied, r.restart
		if restart {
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
				delay = min(next-elapsed, 100*time.Millisecond-elapsed%(100*time.Millisecond))
			} else {
				r.started = time.Time{}
			}
		}
		elapsedTime.Set(elapsed)
		// Elapsed ticks between parts must leave the Markdown source alone.
		if restart || before != r.applied || current.Peek().Status != item.Status {
			current.Set(&item)
		}
		return delay
	})
	return readers.Func[sessionItem](func() sessionItem { return *current.Get() }), elapsedTime, tick
}

func (r *summaryReplay) render(width float32, prefs *toolCallIconSettings, frame toolReplayFrame) {
	c := ui.Current()
	current, elapsedTime, tick := r.playback(frame)
	o := toolReceipt(func() card.ToolCallOptions {
		e := sessionEntry{Item: current.Get()}
		return e.header(c.Locale())
	})
	o.BusyIconAccent = prefs.readBusyAccent
	o.NameWidth = width
	o.Elapsed = func() string { return toolCallElapsed(elapsedTime.Get()) }
	busy := ui.NewMemo(o.Busy)
	o.Detail = func() {
		r.row.liveDetail(current.Get, nil)
		ui.Show(inverted(busy), func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.44))).AccessHidden(true)
			toolCallFooter(func() {
				button.Button(galleryText(c.Locale(), "callReplaySummary"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { r.restart = true; tick() })
			})
		})
	}
	prefs.mountToolCall("think", toolOpen(&r.row.open), o)
}
