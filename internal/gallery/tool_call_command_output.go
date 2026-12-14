package gallery

import (
	_ "embed"
	"encoding/json"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		end  int
	}
	provisional   string
	CompletedAtMS int64
	DurationMS    int64
	ExitCode      int
	FinalOutput   string
}) {
	if err := json.Unmarshal(commandStreamJSON, &r); err != nil {
		panic(err)
	}
	// The recorded deltas form one stream. Its prefixes need not match
	// the authoritative snapshot received at completion.
	var output strings.Builder
	output.Grow(len(r.FinalOutput))
	if r.InitialOutput != nil {
		output.WriteString(*r.InitialOutput)
	}
	for i, delta := range r.Deltas {
		output.WriteString(delta.Text)
		r.Deltas[i].end = output.Len()
	}
	r.provisional = output.String()
	return
}()

type commandOutputReplay struct {
	row     sessionRowState
	restart bool
	started time.Time
	applied int
	output  string
}

func (r *commandOutputReplay) advance(elapsed time.Duration) time.Duration {
	next := time.Duration(commandStream.CompletedAtMS) * time.Millisecond
	for r.applied < len(commandStream.Deltas) {
		delta := commandStream.Deltas[r.applied]
		if at := time.Duration(delta.AtMS) * time.Millisecond; at > elapsed {
			next = at
			break
		}
		r.applied++
	}
	if r.applied > 0 {
		r.output = commandStream.provisional[:commandStream.Deltas[r.applied-1].end]
	}
	return next
}

func (r *commandOutputReplay) render(width float32, prefs *toolCallIconSettings, frame toolReplayFrame) {
	c := ui.Current()
	text := func(k string) string { return galleryText(c.Locale(), k) }
	output := ui.NewSignal(commandStream.FinalOutput)
	replayed := ui.NewSignal(false)
	elapsedTime := ui.NewSignal(time.Duration(0))
	running := ui.NewSignal(false)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		var delay time.Duration
		if r.restart {
			r.restart, r.started, r.applied, r.output = false, now, 0, ""
			if commandStream.InitialOutput != nil {
				r.output = *commandStream.InitialOutput
			}
		}
		result := commandStream.FinalOutput
		elapsed := time.Duration(commandStream.DurationMS) * time.Millisecond
		hasRun := !r.started.IsZero()
		completedAt := time.Duration(commandStream.CompletedAtMS) * time.Millisecond
		active := hasRun && now.Sub(r.started) < completedAt
		if active {
			elapsed = now.Sub(r.started)
			next := r.advance(elapsed)
			result = r.output
			delay = min(next-elapsed, 100*time.Millisecond-elapsed%(100*time.Millisecond))
		}

		output.Set(result)
		replayed.Set(hasRun)
		elapsedTime.Set(elapsed)
		running.Set(active)
		return delay
	})
	o := toolReceipt(func() card.ToolCallOptions {
		item := sessionItem{ID: commandStream.ItemID, Type: "CommandExecution", Status: "completed", Exit: &commandStream.ExitCode}
		if running.Get() {
			item.Status, item.Exit = "inProgress", nil
		}
		e := sessionEntry{Item: item}
		return e.header(c.Locale())
	})
	o.StyleFunc = prefs.readCardStyle
	o.IconColorFunc = prefs.iconColor("command")
	o.BusyIconAccentFunc = prefs.readBusyAccent
	o.NameWidth = width
	o.ElapsedFunc = func() string { return toolCallElapsed(elapsedTime.Get()) }
	o.SummaryFunc = func() string { return text("callStreamCommand") }
	o.Detail = func() {
		r.row.renderBlock("cmd", commandStream.Command, true, codeblock.Options{Title: prop.Str(text("callInputBlock")), Language: prop.Str("sh"), Compact: true})
		r.row.sourceBlock("out", output.Get, false, codeblock.Options{
			Title: prop.Str(text("callFeedbackBlock")), Compact: true, FollowOutput: replayed.Get,
			Language: func() string { return "" }, // recorded plain text
		})
		ui.Show(inverted(running), func() { toolCallExit(commandStream.ExitCode) })
	}
	o.ActionsFunc = func() func() {
		if !r.row.open.Get() || running.Get() {
			return nil
		}
		return func() {
			toolCallFooter(func() {
				button.Button(galleryText(c.Locale(), "callReplayCommand"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { r.restart = true; tick() })
			})
		}
	}
	card.ToolCall(toolOpen(&r.row.open), o)
}
