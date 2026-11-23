package gallery

import (
	_ "embed"
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
)

//go:embed recordings/command-output-stream.json
var commandStreamJSON []byte

var commandStream = func() (r struct {
	ItemID        string
	Command       string
	InitialOutput *string
	Deltas        []struct {
		AtMS int64
		Text string
	}
	CompletedAtMS int64
	DurationMS    int64
	ExitCode      int
	FinalOutput   string
}) {
	if err := json.Unmarshal(commandStreamJSON, &r); err != nil {
		panic(err)
	}
	return
}()

type commandOutputReplay struct {
	row     sessionRowState
	restart bool
	started time.Time
	applied int
	output  string
}

func (r *commandOutputReplay) render(c *ui.Context, width float32, prefs *toolCallIconSettings, frame toolReplayFrame) {
	now := frame.now
	if r.restart {
		r.restart, r.started, r.applied, r.output = false, now, 0, ""
		if commandStream.InitialOutput != nil {
			r.output = *commandStream.InitialOutput
		}
	}
	item := sessionItem{ID: commandStream.ItemID, Type: "CommandExecution", Status: "completed", Exit: &commandStream.ExitCode}
	result := commandStream.FinalOutput
	elapsed := time.Duration(commandStream.DurationMS) * time.Millisecond
	replayed := !r.started.IsZero()
	completedAt := time.Duration(commandStream.CompletedAtMS) * time.Millisecond
	if replayed && now.Sub(r.started) < completedAt {
		item.Status, item.Exit = "inProgress", nil
		elapsed = now.Sub(r.started)
		next := completedAt
		for r.applied < len(commandStream.Deltas) {
			delta := commandStream.Deltas[r.applied]
			if at := time.Duration(delta.AtMS) * time.Millisecond; at > elapsed {
				next = at
				break
			}
			r.output += delta.Text
			r.applied++
		}
		result = r.output
		frame.after(c, min(next-elapsed, 100*time.Millisecond-elapsed%(100*time.Millisecond)))
	}

	// Completion replaces the provisional stream. The first line appears
	// only in the provider's final snapshot.
	text := func(k string) string { return galleryText(c.Locale(), k) }
	entry := sessionEntry{Item: item}
	o := entry.header(c.Locale())
	o.Style = prefs.selectedCardStyle()
	o.IconColor = entry.iconColor(c.Theme(), prefs)
	o.BusyIconAccent = prefs.busyIconAccentEnabled()
	o.NameWidth, o.Summary, o.Elapsed = width, text("callStreamCommand"), toolCallElapsed(elapsed)
	o.Detail = func() {
		r.row.renderBlock(c, "cmd", commandStream.Command, true, codeblock.Options{
			Title: text("callInputBlock"), Language: "sh", Compact: true,
		})
		r.row.renderBlock(c, "out", result, false, codeblock.Options{
			Title: text("callFeedbackBlock"), Compact: true, FollowOutput: replayed,
		})
		if item.Exit != nil {
			toolCallExit(c, *item.Exit)
		}
	}
	if r.row.open && !o.Busy {
		o.Actions = func() {
			toolCallFooter(c, func() {
				button.Button(c.Key("replay"), text("callReplayCommand"), button.Options{
					Icon: icons.RotateCcw(), Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { r.restart = true })
			})
		}
	}
	card.ToolCall(c.Key(item.ID), &r.row.open, o)
}
