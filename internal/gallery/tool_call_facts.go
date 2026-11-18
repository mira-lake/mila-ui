package gallery

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Facts are drawn from the recorded request and receipt. The reference view
// retains the original payloads, including fields the card does not summarize.
type toolCallFact struct {
	label, text, message string
	args                 map[string]any
	taskStatus           string
}

func (f toolCallFact) value(locale string) string {
	if f.message != "" {
		return galleryText(locale, f.message, f.args)
	}
	return f.text
}

func inventoryFacts(key string, m inventoryMaterial) []toolCallFact {
	var request struct {
		Prompt, Question      string
		Attempt, DelaySeconds int
	}
	var result struct {
		Answer, CompletedAt, Title, Message, Summary string
		Sent                                         bool
	}
	// Only read the schema for cards with their own presentation.
	switch key {
	case "callPlanName":
		var steps []struct{ Text, Status string }
		if err := json.Unmarshal([]byte(m.Output), &steps); err != nil {
			panic(err)
		}
		var facts []toolCallFact
		for _, step := range steps {
			facts = append(facts, toolCallFact{text: step.Text, taskStatus: step.Status})
		}
		return facts
	case "callHeadPermission", "callHeadAsk", "callHeadSecret", "callHeadRetry":
		if err := json.Unmarshal([]byte(m.Input), &request); err != nil {
			panic(err)
		}
	case "callHeadCompact", "callHeadMode", "callHeadPlanMode", "callHeadNotify", "callHeadServerError":
	default:
		return nil
	}
	if err := json.Unmarshal([]byte(m.Output), &result); err != nil {
		panic(err)
	}
	switch key {
	case "callHeadPermission":
		return []toolCallFact{{label: "callRequestLabel", text: request.Prompt}, {label: "callDecisionLabel", message: inventoryStatus(m)}}
	case "callHeadAsk":
		return []toolCallFact{{label: "callQuestionLabel", text: request.Question}, {label: "callAnswerLabel", text: result.Answer}}
	case "callHeadSecret":
		return []toolCallFact{{label: "callDecisionLabel", message: inventoryStatus(m)}, {label: "callTimeLabel", text: result.CompletedAt}}
	case "callHeadCompact":
		return []toolCallFact{{label: "callEventLabel", text: result.Title}}
	case "callHeadPlanMode", "callHeadMode":
		return []toolCallFact{{label: "callEventLabel", text: m.Summary}}
	case "callHeadNotify":
		return []toolCallFact{{label: "callReceiptLabel", text: result.Summary}}
	case "callHeadServerError":
		return []toolCallFact{{label: "callReasonLabel", text: result.Message}}
	case "callHeadRetry":
		facts := []toolCallFact{{label: "callRetryWaitLabel", message: "callRetryWait", args: map[string]any{"attempt": request.Attempt, "seconds": request.DelaySeconds}}}
		if result.Sent {
			facts = append(facts, toolCallFact{label: "callReceiptLabel", message: "callRetrySent"})
		}
		return facts
	}
	return nil
}

func renderToolCallFacts(c *ui.Context, m inventoryMaterial) {
	for _, fact := range m.facts {
		ui.Column(c).FillWidth().MinWidth(0).Gap(3).Children(func() {
			if fact.label != "" {
				ui.Text(c, galleryText(c.Locale(), fact.label)).FontSize(11).TextColor(c.Theme().TextMuted)
			}
			ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				if fact.taskStatus != "" {
					glyph := icons.Circle()
					if fact.taskStatus == "completed" {
						glyph = icons.CircleCheck()
					}
					ui.Icon(c, glyph).Size(13, 13).Shrink(0).TextColor(c.Theme().TextMuted).Label(fact.taskStatus)
				}
				ui.Text(c, fact.value(c.Locale())).FontSize(13).MinWidth(0)
			})
		})
	}
}
