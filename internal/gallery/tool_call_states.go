package gallery

import (
	_ "embed"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
)

// Recorded materials and the reference card use the same outcome styling.
// Each caller supplies the actual status text, such as an exit code.
func applyToolCallOutcome(o *card.ToolCallOptions, outcome string) {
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
		o.StatusColorFunc = func() s.Color { t := ui.Current().Theme(); return t.Success.Mix(t.TextMuted, .18) }
	case "denied":
		o.StatusIcon = icons.ShieldBan()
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

func toolCallPlanMark(completed, total int) func() {
	return func() {
		galleryReduced(true, func() {
			progressring.Ring(total, completed, progressring.Options{Size: 16, Color: func() s.Color { return s.Palette.TextMuted }})
		})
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
	category                                       string
}

var toolCallStateGroups = []struct {
	title string
	rows  []toolCallSpecimen
}{
	{"callStatesExecution", []toolCallSpecimen{
		{"accepted", "callTaskAccepted", "callMeaningSubmitted", "callHeadTaskName", "export/check", "callTaskAccepted", icons.ListTodo, "agent"},
		{"running", "callBusy", "callMeaningRunning", "callCommand", "go test ./export", "callBusy", icons.Terminal, "command"},
		{"completed", "callStateSettled", "callMeaningSettled", "callTraceRead", "export/order.go", "callDone", icons.FileText, "read"},
		{"failed", "callSessionFailure", "callMeaningFailed", "callCommand", "go test ./export", "callError", icons.Terminal, "command"},
		{"canceled", "callHeadDeleteStatus", "callMeaningCanceled", "callCommand", "", "callHeadDeleteStatus", icons.Terminal, "command"},
		{"interrupted", "tcInterrupted", "callMeaningInterrupted", "callCommand", "", "tcInterrupted", icons.Terminal, "command"},
		{"unknown", "callStateUnknown", "callMeaningUnknown", "callHeadMcpName", "export/check", "", icons.Plug, "mcp"},
	}},
	{"callStatesDecisions", []toolCallSpecimen{
		{"waiting", "callStateNeedsInput", "callMeaningWaiting", "callPermissionName", "export/order.go", "callWaiting", icons.Shield, "interaction"},
		{"approved", "callAllowed", "callMeaningApproved", "callPermissionName", "export/order.go", "callAllowed", icons.Shield, "interaction"},
		{"denied", "callDenied", "callMeaningDenied", "callPermissionName", "export/order.go", "callDenied", icons.Shield, "interaction"},
	}},
	{"callStatesProgress", []toolCallSpecimen{
		{"plan", "callStateTodo", "callMeaningTodo", "callPlanName", "", "callPlanRecorded", icons.ListTodo, "plan"},
	}},
}

func toolCallCompactStatus(locale, key string) string {
	switch key {
	case "callWaiting":
		return galleryText(locale, "callWaitingCompact")
	case "callApprovalAllowedOnce":
		return galleryText(locale, "callAllowed")
	case "callAskAsync":
		return galleryText(locale, "callAskAsyncCompact")
	case "callAskWait", "callNeedsAnswer":
		return galleryText(locale, "callAskWaitCompact")
	default:
		return ""
	}
}

func (r toolCallSpecimen) card(nameWidth float32, prefs *toolCallIconSettings) {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		StyleFunc:          prefs.readCardStyle,
		NameWidth:          nameWidth,
		Name:               text(r.tool),
		Icon:               r.icon(),
		IconColorFunc:      prefs.iconColor(r.category),
		BusyIconAccentFunc: prefs.readBusyAccent,
		Summary:            r.summary,
	}
	if r.status != "" {
		o.Status = text(r.status)
		o.CompactStatus = toolCallCompactStatus(c.Locale(), r.status)
	}
	if key, _ := stoppedToolOutcome(r.outcome); key != "" {
		for _, entry := range stoppedCommands {
			if source, _ := stoppedToolOutcome(entry.Item.Status); source == key {
				head := entry.header(c.Locale())
				head.StyleFunc = prefs.readCardStyle
				head.NameWidth = nameWidth
				head.IconColorFunc = prefs.iconColor(entry.categoryID())
				head.BusyIconAccentFunc = prefs.readBusyAccent
				card.ToolCall(nil, head)
				return
			}
		}
	}
	applyToolCallOutcome(&o, r.outcome)
	if r.outcome == "plan" {
		o.Succeeded = true
		steps := exercisePlan(c.Locale(), 2)[:3]
		o.Summary = steps.summary(c.Locale(), nil)
		o.ResultMark = toolCallPlanMark(steps.completed(), len(steps))
	}
	card.ToolCall(nil, o)
}

func toolCallStatesNameWidth() float32 {
	c := ui.Current()
	var width float32
	for _, group := range toolCallStateGroups {
		for _, row := range group.rows {
			w := ui.ShapeRichText([]ui.Span{{Text: galleryText(c.Locale(), row.tool)}}, s.Of(s.Font(ui.Untrack(c.Theme).Font), s.FontSize(13), s.FontWeight(600)), 0).Width
			width = max(width, float32(math.Ceil(float64(w))))
		}
	}
	return width + 2
}

func renderToolCallStates(prefs *toolCallIconSettings) {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	nameWidth := toolCallStatesNameWidth()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(780), s.Gap(16)).Children(func() {
		for _, group := range toolCallStateGroups {
			owner := ui.Column().Key(group.title).Style(s.Width(s.Fill), s.MinWidth(0))
			state := &card.ToolGroupState{}
			count := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": len(group.rows)})
			header := card.ToolCallOptions{Name: text(group.title), Summary: count, Icon: icons.Layers(), HideStatusText: true}
			failures := 0
			for _, r := range group.rows {
				switch r.outcome {
				case "failed":
					failures++
				case "waiting":
					header.Attention = true
				case "running":
					header.Busy = true
				}
			}
			failureText := ""
			switch {
			case failures > 0:
				header.Failed = true
				header.Status = text("callSessionFailure")
				failureText = galleryText(c.Locale(), "callGroupFailures", map[string]any{"count": failures})
			case header.Attention:
				header.Status = text("callWaiting")
			case header.Busy:
				header.Status = text("callBusy")
			default:
				header.Succeeded = true
				header.Status = text("callDone")
			}
			owner.Children(func() {
				card.ToolGroup(state, card.ToolGroupOptions{
					StyleFunc: prefs.readGroupStyle,
					Header:    header, FailureText: failureText,
					Rows: func() {
						for _, row := range group.rows {
							ui.Row().Key(row.outcome).Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.GapX(20), s.GapY(6), s.Padding(3, 0), s.Align(s.Center)).Children(func() {
								ui.Column().Style(s.Basis(308), s.Grow(1), s.MinWidth(0)).Children(func() { row.card(nameWidth, prefs) })
								ui.Column().Style(s.Basis(235), s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(text(row.title)).Style(s.FontSize(13), s.FontWeight(600))
									ui.Text(text(row.meaning)).Style(s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
								})
							})
						}
					},
				})
			})
		}
	})
}
