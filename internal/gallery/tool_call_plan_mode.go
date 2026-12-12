package gallery

import (
	"encoding/json"
	"time"

	s "github.com/egoist/mygo/style"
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

func (m recordedPlanMode) render() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(m.value).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(12), s.TextColor(s.Palette.Text), s.Background(s.Palette.Text.Alpha(.055)), s.Radius(4), s.Padding(1, 5))
		if !m.at.IsZero() {
			ui.Box().Style(s.Grow(1)).AccessHidden(true)
			ui.Text(m.at.UTC().Format("2006-01-02 15:04 UTC")).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
		}
	})
}
