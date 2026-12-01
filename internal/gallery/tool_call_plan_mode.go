package gallery

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type recordedPlanMode struct {
	value string
	at    time.Time
}

// Decode the two recorded actions. A status query alone does not establish a switch.
func planModeReceipt(m inventoryMaterial) *recordedPlanMode {
	switch m.Tool {
	case "agent-switched":
		var event struct {
			Agent string
			Time  struct{ Created int64 }
		}
		if err := json.Unmarshal([]byte(m.Output), &event); err != nil {
			panic(err)
		}
		if event.Agent == "plan" {
			r := &recordedPlanMode{value: event.Agent}
			if event.Time.Created != 0 {
				r.at = time.UnixMilli(event.Time.Created)
			}
			return r
		}
	case "agentPlanService/clear":
		var event struct {
			PlanMode  *bool
			Timestamp time.Time
		}
		if err := json.Unmarshal([]byte(m.Output), &event); err != nil {
			panic(err)
		}
		if event.PlanMode != nil && !*event.PlanMode {
			return &recordedPlanMode{value: "plan · off", at: event.Timestamp}
		}
	}
	return nil
}

func (m recordedPlanMode) render(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, m.value).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(12).TextColor(t.Text).Background(t.Text.Alpha(.055)).Radius(4).Padding(1, 5)
		if !m.at.IsZero() {
			ui.Box(c).Grow(1).AccessHidden(true)
			ui.Text(c, m.at.UTC().Format("2006-01-02 15:04 UTC")).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted)
		}
	})
}
