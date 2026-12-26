package gallery

import (
	_ "embed"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Recorded materials and the reference card use the same outcome styling.
// Each caller supplies the actual status text, such as an exit code.
func applyToolCallOutcome(o *card.ToolCallOptions, outcome string) {
	switch outcome {
	case "completed", "succeeded":
		o.Succeeded = prop.True
	case "submitted", "accepted":
		o.StatusIcon = icons.Circle
		o.HideStatusText = prop.Flag(outcome == "submitted")
	case "recorded":
		o.HideStatusText = prop.True
	case "running":
		o.Busy, o.HideStatusText = prop.True, prop.True
	case "waiting", "pending":
		o.Attention = prop.True
	case "approved":
		o.StatusColor = func() s.Color { t := ui.Current().Theme(); return t.Success.Mix(t.TextMuted, .18) }
	case "denied":
		o.StatusIcon = icons.ShieldBan
	case "failed":
		o.Failed = prop.True
	default:
		_, mark := stoppedToolOutcome(outcome)
		if mark != nil {
			o.StatusIcon = mark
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

func (r toolCallSpecimen) card(locale string, nameWidth float32, prefs *toolCallIconSettings) {
	text := func(key string) string { return galleryText(locale, key) }
	o := card.ToolCallOptions{
		NameWidth:      nameWidth,
		Name:           prop.Str(text(r.tool)),
		Icon:           r.icon(),
		BusyIconAccent: prefs.readBusyAccent,
		Summary:        prop.Str(r.summary),
	}
	if r.status != "" {
		o.Status = prop.Str(text(r.status))
		o.CompactStatus = prop.Str(toolCallCompactStatus(locale, r.status))
	}
	if key, _ := stoppedToolOutcome(r.outcome); key != "" {
		for _, entry := range stoppedCommands {
			if source, _ := stoppedToolOutcome(entry.Item.Status); source == key {
				head := entry.header(locale)
				head.NameWidth = nameWidth
				head.BusyIconAccent = prefs.readBusyAccent
				prefs.mountToolCall(entry.categoryID(), nil, head)
				return
			}
		}
	}
	applyToolCallOutcome(&o, r.outcome)
	if r.outcome == "plan" {
		o.Succeeded = prop.True
		steps := exercisePlan(locale, 2)[:3]
		o.Summary = prop.Str(steps.summary(locale, nil))
		o.ResultMark = toolCallPlanMark(steps.completed(), len(steps))
	}
	prefs.mountToolCall(r.category, nil, o)
}

func toolCallStatesNameWidth(locale string) float32 {
	c := ui.Current()
	var width float32
	for _, group := range toolCallStateGroups {
		for _, row := range group.rows {
			w := ui.ShapeRichText([]ui.Span{{Text: galleryText(locale, row.tool)}}, s.Of(s.Font(ui.Untrack(c.Theme).Font), s.FontSize(13), s.FontWeight(600)), 0).Width
			width = max(width, float32(math.Ceil(float64(w))))
		}
	}
	return width + 2
}

func renderToolCallStates(prefs *toolCallIconSettings) {
	c := ui.Current()
	ui.DynamicOn(c.Locale, func(locale string) {
		text := func(key string) string { return galleryText(locale, key) }
		nameWidth := toolCallStatesNameWidth(locale)
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(780), s.Gap(16)).Children(func() {
			for _, group := range toolCallStateGroups {
				owner := ui.Column().Key(group.title).Style(s.Width(s.Fill), s.MinWidth(0))
				state := &card.ToolGroupState{}
				count := galleryText(locale, "callGroupCount", map[string]any{"count": len(group.rows)})
				header := card.ToolCallOptions{Name: prop.Str(text(group.title)), Summary: prop.Str(count), Icon: icons.Layers(), HideStatusText: prop.True}
				failures := 0
				var hasAttention, hasBusy bool
				for _, r := range group.rows {
					switch r.outcome {
					case "failed":
						failures++
					case "waiting":
						hasAttention = true
					case "running":
						hasBusy = true
					}
				}
				header.Attention = prop.Flag(hasAttention)
				header.Busy = prop.Flag(hasBusy)
				failureText := ""
				switch {
				case failures > 0:
					header.Failed = prop.True
					header.Status = prop.Str(text("callSessionFailure"))
					failureText = galleryText(locale, "callGroupFailures", map[string]any{"count": failures})
				case hasAttention:
					header.Status = prop.Str(text("callWaiting"))
				case hasBusy:
					header.Status = prop.Str(text("callBusy"))
				default:
					header.Succeeded = prop.True
					header.Status = prop.Str(text("callDone"))
				}
				owner.Children(func() {
					ui.DynamicOn(prefs.readGroupStyle, func(st card.ToolGroupStyle) {
						card.ToolGroup(state, card.ToolGroupOptions{
							Style: st, Header: header, FailureText: prop.Str(failureText),
							Rows: func() {
								for _, row := range group.rows {
									ui.Row().Key(row.outcome).Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.GapX(20), s.GapY(6), s.Padding(3, 0), s.Align(s.Center)).Children(func() {
										ui.Column().Style(s.Basis(308), s.Grow(1), s.MinWidth(0)).Children(func() { row.card(locale, nameWidth, prefs) })
										ui.Column().Style(s.Basis(235), s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
											ui.Text(text(row.title)).Style(s.FontSize(13), s.FontWeight(600))
											ui.Text(text(row.meaning)).Style(s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
										})
									})
								}
							},
						})
					})
				})
			}
		})
	})
}
