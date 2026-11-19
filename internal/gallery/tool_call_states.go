package gallery

import (
	_ "embed"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
)

type toolIconKind = card.ToolIconTone

const (
	toolIconNeutral = card.ToolIconNeutral
	toolIconInspect = card.ToolIconInspect
	toolIconMutate  = card.ToolIconMutate
	toolIconExecute = card.ToolIconExecute
	toolIconThink   = card.ToolIconThink
)

func toolCallIconColor(t *ui.Theme, kind toolIconKind) ui.Color {
	return card.ToolIconTint(t, kind, float32(defaultToolIconIntensity/100))
}

// Recorded materials and the reference card use the same outcome styling.
// Each caller supplies the actual status text, such as an exit code.
func applyToolCallOutcome(c *ui.Context, o *card.ToolCallOptions, outcome string) {
	switch outcome {
	case "completed", "succeeded":
		o.Succeeded = true
	case "submitted", "accepted":
		o.StatusIcon = icons.Circle()
		o.HideStatusText = outcome == "submitted"
	case "recorded":
		o.HideStatusText = true
	case "running":
		o.Busy, o.HideStatusText = true, true
	case "waiting", "pending":
		o.Attention = true
	case "approved":
		o.StatusColor = c.Theme().Success.Mix(c.Theme().TextMuted, .18)
	case "denied":
		o.StatusIcon = icons.CircleSlash()
	case "failed":
		o.Failed = true
	default:
		_, mark := stoppedToolOutcome(outcome)
		if mark != nil {
			o.StatusIcon = mark()
		}
	}
}

func stoppedToolOutcome(status string) (string, func() *ui.SVG) {
	switch status {
	case "canceled", "cancelled":
		return "callHeadDeleteStatus", icons.CircleSlash
	case "interrupted":
		return "tcInterrupted", icons.CirclePause
	}
	return "", nil
}

func toolCallPlanMark(c *ui.Context, completed, total int) func() {
	return func() {
		progressring.Ring(c, progressring.Options{Total: total, Completed: completed, Size: 16, Color: c.Theme().TextMuted, ReduceMotion: true})
	}
}

// Header-only projections retain the original terminal status, timestamps
// and one portable command excerpt from each recorded request.
//
//go:embed recordings/stopped-commands.json
var stoppedCommandsJSON []byte

var stoppedCommands = readSession(stoppedCommandsJSON)

type toolCallSpecimen struct {
	outcome, title, meaning, tool, summary, status string
	icon                                           func() *ui.SVG
	kind                                           toolIconKind
}

var toolCallStateGroups = []struct {
	title string
	rows  []toolCallSpecimen
}{
	{"callStatesExecution", []toolCallSpecimen{
		{"accepted", "callTaskAccepted", "callMeaningSubmitted", "callHeadTaskName", "export/check", "callTaskAccepted", icons.ListTodo, toolIconThink},
		{"running", "callBusy", "callMeaningRunning", "callCommand", "go test ./export", "callBusy", icons.Terminal, toolIconExecute},
		{"completed", "callStateSettled", "callMeaningSettled", "callTraceRead", "export/order.go", "callDone", icons.FileText, toolIconInspect},
		{"failed", "callSessionFailure", "callMeaningFailed", "callCommand", "go test ./export", "callError", icons.Terminal, toolIconExecute},
		{"canceled", "callHeadDeleteStatus", "callMeaningCanceled", "callCommand", "", "callHeadDeleteStatus", icons.Terminal, toolIconExecute},
		{"interrupted", "tcInterrupted", "callMeaningInterrupted", "callCommand", "", "tcInterrupted", icons.Terminal, toolIconExecute},
		{"unknown", "callStateUnknown", "callMeaningUnknown", "callHeadMcpName", "export/check", "", icons.Plug, toolIconExecute},
	}},
	{"callStatesDecisions", []toolCallSpecimen{
		{"waiting", "callStateNeedsInput", "callMeaningWaiting", "callPermissionName", "export/order.go", "callWaiting", icons.Shield, toolIconNeutral},
		{"approved", "callAllowed", "callMeaningApproved", "callPermissionName", "export/order.go", "callAllowed", icons.Shield, toolIconNeutral},
		{"denied", "callDenied", "callMeaningDenied", "callPermissionName", "export/order.go", "callDenied", icons.Shield, toolIconNeutral},
	}},
	{"callStatesProgress", []toolCallSpecimen{
		{"plan", "callStateTodo", "callMeaningTodo", "callPlanName", "", "callPlanRecorded", icons.ListTodo, toolIconThink},
	}},
}

func (r toolCallSpecimen) card(c *ui.Context, nameWidth float32) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: text(r.tool), Icon: r.icon(), IconColor: toolCallIconColor(c.Theme(), r.kind), Summary: r.summary}
	if r.status != "" {
		o.Status = text(r.status)
	}
	if key, _ := stoppedToolOutcome(r.outcome); key != "" {
		for _, entry := range stoppedCommands {
			if source, _ := stoppedToolOutcome(entry.Item.Status); source == key {
				head := entry.header(c.Locale())
				head.NameWidth = nameWidth
				head.IconColor = entry.iconColor(c.Theme())
				card.ToolCall(c, nil, head)
				return
			}
		}
	}
	applyToolCallOutcome(c, &o, r.outcome)
	if r.outcome == "plan" {
		o.Succeeded = true
		steps := exercisePlan(c.Locale(), 2)[:3]
		o.Summary = steps.summary(c.Locale(), nil)
		o.ResultMark = toolCallPlanMark(c, steps.completed(), len(steps))
	}
	card.ToolCall(c, nil, o)
}

func toolCallStatesNameWidth(c *ui.Context) float32 {
	var width float32
	for _, group := range toolCallStateGroups {
		for _, row := range group.rows {
			w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), row.tool), Font: c.Theme().Font, Size: 13, Weight: 600})
			width = max(width, float32(math.Ceil(float64(w))))
		}
	}
	return width + 2
}

func renderToolCallStates(c *ui.Context) {
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	nameWidth := toolCallStatesNameWidth(c)
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(26).Children(func() {
		for _, group := range toolCallStateGroups {
			ui.Column(c.Key(group.title)).FillWidth().MinWidth(0).Gap(10).Children(func() {
				ui.Row(c).FillWidth().Padding(0, 0, 6).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45)).Children(func() {
					ui.Text(c, text(group.title)).FontSize(13).FontWeight(600).TextColor(t.Text.Mix(t.TextMuted, .15))
				})
				for _, row := range group.rows {
					ui.Row(c.Key(row.outcome)).FillWidth().MinWidth(0).Wrap().GapX(20).GapY(6).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Basis(308).Grow(1).MinWidth(0).Children(func() { row.card(c, nameWidth) })
						ui.Column(c).Basis(235).Grow(1).MinWidth(0).Gap(2).Children(func() {
							ui.Text(c, text(row.title)).FontSize(13).FontWeight(600)
							ui.Text(c, text(row.meaning)).FontSize(12).LineHeight(1.5).TextColor(t.TextMuted)
						})
					})
				}
			})
		}
	})
}
