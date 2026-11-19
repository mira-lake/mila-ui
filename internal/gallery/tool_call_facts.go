package gallery

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Captures are embedded fixtures. A malformed payload is an authoring error.
func decodeRecord(payload string, dest any) {
	if err := json.Unmarshal([]byte(payload), dest); err != nil {
		panic(err)
	}
}

type capacityRetry struct {
	Attempt, DelaySeconds int
	TurnID                string
	sent                  bool
}

func readCapacityRetry(m inventoryMaterial) *capacityRetry {
	var r capacityRetry
	var receipt struct {
		TurnID string
		Sent   bool
	}
	decodeRecord(m.Input, &r)
	decodeRecord(m.Output, &receipt)
	r.sent = receipt.Sent && receipt.TurnID != "" && receipt.TurnID == r.TurnID
	return &r
}

func (r capacityRetry) schedule(locale string) string {
	return galleryText(locale, "callRetryWait", map[string]any{"attempt": r.Attempt, "seconds": r.DelaySeconds})
}

func (r capacityRetry) summary(locale string) string {
	if r.sent {
		return r.schedule(locale) + " · " + galleryText(locale, "callRetrySent")
	}
	return r.schedule(locale)
}

func (r capacityRetry) render(c *ui.Context, session string, cause inventoryMaterial) {
	if session != "" && cause.Session == session && r.TurnID != "" && cause.Event == r.TurnID && cause.eventMessage != "" {
		renderEventMessage(c, cause, cause.eventMessage)
	}
	ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Padding(0, 4).Children(func() {
		ui.Text(c, r.schedule(c.Locale())).FontSize(12).TextColor(c.Theme().TextMuted)
		if r.sent {
			ui.Icon(c, icons.ArrowRight()).Size(12, 12).TextColor(c.Theme().TextMuted).AccessHidden(true)
			ui.Text(c, galleryText(c.Locale(), "callRetrySent")).FontSize(12).FontWeight(500)
		}
	})
}

func secretRequestTimes(c *ui.Context, m inventoryMaterial) {
	start, startErr := time.Parse(time.RFC3339Nano, m.StartedAt)
	end, endErr := time.Parse(time.RFC3339Nano, m.CompletedAt)
	start, end = start.UTC(), end.UTC()
	full := "2006-01-02 15:04:05 UTC"
	ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
		stamp := func(value, original string) {
			ui.Text(c, value).FontSize(12).FontFeatures("tnum").TextColor(c.Theme().TextMuted).Tooltip(original)
		}
		if startErr == nil {
			stamp(start.Format(full), m.StartedAt)
		}
		if startErr == nil && endErr == nil {
			ui.Icon(c, icons.ArrowRight()).Size(12, 12).TextColor(c.Theme().TextMuted).AccessHidden(true)
			if start.Year() == end.Year() && start.YearDay() == end.YearDay() {
				full = "15:04:05 UTC"
			}
		}
		if endErr == nil {
			stamp(end.Format(full), m.CompletedAt)
		}
	})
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
