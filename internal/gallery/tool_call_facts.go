package gallery

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"
)

// Facts are drawn from the recorded request and receipt. The reference view
// retains the original payloads, including fields the card does not summarize.
type toolCallFact struct {
	label, text, message string
	args                 map[string]any
	inHeader             bool
}

func (f toolCallFact) value(locale string) string {
	if f.message != "" {
		return galleryText(locale, f.message, f.args)
	}
	return f.text
}

func inventoryFacts(key string, m inventoryMaterial) []toolCallFact {
	var request struct {
		Attempt, DelaySeconds int
	}
	var result struct {
		CompletedAt, Title, Message, Summary string
		Sent                                 bool
	}
	// Only read the schema for cards with their own presentation.
	switch key {
	case "callHeadSecret", "callHeadRetry":
		if err := json.Unmarshal([]byte(m.Input), &request); err != nil {
			panic(err)
		}
	case "callHeadCompact", "callHeadMode", "callHeadNotify", "callHeadServerError":
	default:
		return nil
	}
	if err := json.Unmarshal([]byte(m.Output), &result); err != nil {
		panic(err)
	}
	switch key {
	case "callHeadSecret":
		return []toolCallFact{{label: "callDecisionLabel", message: inventoryStatus(m)}, {label: "callTimeLabel", text: result.CompletedAt}}
	case "callHeadCompact":
		return []toolCallFact{{label: "callEventLabel", text: result.Title}}
	case "callHeadMode":
		return []toolCallFact{{label: "callEventLabel", text: m.Summary}}
	case "callHeadNotify":
		return []toolCallFact{{text: result.Summary, inHeader: true}}
	case "callHeadServerError":
		return []toolCallFact{{text: result.Message, inHeader: true}}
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
			ui.Text(c, fact.value(c.Locale())).FontSize(13).MinWidth(0)
		})
	}
}

// Event messages keep the original wording as one selectable, wrapping paragraph.
func renderEventMessage(c *ui.Context, m inventoryMaterial, message string) {
	t := c.Theme()
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(9).Padding(0, 4).Children(func() {
		if m.Tool == "turn/completed" && m.Summary != "" && m.Summary != message {
			ui.Text(c, m.Summary).Font("monospace").FontSize(11).TextColor(t.TextMuted).
				Background(t.Text.Alpha(.06)).Radius(4).Padding(3, 6).Shrink(0)
		}
		ui.Text(c, message).FontSize(14).LineHeight(1.45).TextColor(t.Text).Grow(1).MinWidth(0)
	})
}
