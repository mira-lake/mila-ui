package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// The native /recap result arrives as a single summary with an optional Next.
type recapResult struct {
	Summary string
	Next    string `json:"next_action"`
}

type recapReplay struct {
	event, session string
	reading        card.RecapState
	restart        bool
	replayUntil    time.Time
}

func (r *recapReplay) render(c *ui.Context, nameWidth float32, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	if r.event != m.Event || r.session != m.Session {
		*r = recapReplay{event: m.Event, session: m.Session}
	}
	start, _ := time.Parse(time.RFC3339Nano, m.StartedAt)
	end, _ := time.Parse(time.RFC3339Nano, m.CompletedAt)
	duration := end.Sub(start)
	hasSummary := m.recap != nil && strings.TrimSpace(m.recap.Summary) != ""
	playable := m.Status == "completed" && hasSummary && !start.IsZero() && duration > 0
	now := frame.now
	if r.restart && playable {
		r.reading, r.restart = card.RecapState{}, false
		r.replayUntil = now.Add(duration)
	}
	if playable && now.Before(r.replayUntil) {
		m.Status = "running"
		frame.after(c, r.replayUntil.Sub(now))
	}
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: galleryText(c.Locale(), "callHeadRecapName"), NameWidth: nameWidth, Icon: icons.BookOpenText(), IconColor: prefs.colorForCategory(c.Theme(), "system"), BusyIconAccent: prefs.busyIconAccentEnabled(), Summary: m.Provider,
		Status: galleryText(c.Locale(), inventoryStatus(m))}
	applyToolCallOutcome(c, &o, m.Status)
	if o.Busy || m.Status == "starting" || m.Status == "submitted" {
		o.Busy, o.HideStatusText = true, true
		o.Summary = galleryText(c.Locale(), "callRecapGenerating")
		o.Status = galleryText(c.Locale(), "callBusy")
	} else if m.Status == "completed" && hasSummary {
		var onReplay func()
		if playable {
			o.Elapsed = toolCallElapsed(duration)
			onReplay = func() { r.restart = true }
		}
		setRecapDetail(c, &o, m, onReplay)
	} else if m.Status == "completed" {
		o.Summary = galleryText(c.Locale(), "callRecapMissing")
	} else if m.Status == "interrupted" {
		o.Status = galleryText(c.Locale(), "tcInterrupted")
	} else if m.Status == "unknown" || m.Status == "" {
		o.Status = galleryText(c.Locale(), "tcUnknown")
		o.StatusIcon = icons.CircleDashed()
	}
	card.Recap(c, &r.reading, o)
}

func setRecapDetail(c *ui.Context, o *card.ToolCallOptions, m inventoryMaterial, onReplay func()) {
	o.Summary, o.ExpandedSummary = m.recap.Summary, m.Provider
	hasNext := strings.TrimSpace(m.recap.Next) != ""
	o.Detail = func() {
		ui.Text(c, m.recap.Summary).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.5).Selectable().PreserveSpaces()
		if !hasNext && onReplay == nil {
			return
		}
		t := c.Theme()
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Padding(6, 0, 0).
			BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.34)).Children(func() {
			if hasNext {
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Focus.Alpha(.13)).Border(1, t.Focus.Alpha(.24)).Shrink(0).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "callRecapNext")).FontSize(11).FontWeight(600).TextColor(t.Focus.Mix(t.Text, .32))
				})
				ui.Text(c, m.recap.Next).MinWidth(0).Grow(1).FontSize(13).Selectable().PreserveSpaces()
			} else {
				ui.Box(c).Grow(1)
			}
			if onReplay != nil {
				label := galleryText(c.Locale(), "callRecapReplay")
				button.IconButton(c.Key("replay"), label, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).
					Shrink(0).Size(26, 26).Tooltip(label).OnClick(onReplay)
			}
		})
	}
}
