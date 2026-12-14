package gallery

import (
	"encoding/json"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Captures are embedded fixtures. A malformed payload is an authoring error.
func decodeRecord(payload string, dest any) {
	if err := json.Unmarshal([]byte(payload), dest); err != nil {
		panic(err)
	}
}

type capacityRetry struct {
	Attempt, DelaySeconds int
	TurnID, Event         string
	waiting, sent         bool
}

func readCapacityRetry(m inventoryMaterial) *capacityRetry {
	var r capacityRetry
	var receipt struct {
		TurnID, Event string
		Sent          bool
	}
	decodeRecord(m.Input, &r)
	if m.Output != "" {
		decodeRecord(m.Output, &receipt)
	}
	if r.Event == "capacity_wait_started" && r.TurnID != "" {
		if receipt.TurnID == r.TurnID {
			switch receipt.Event {
			case "capacity_retry_finished":
				r.sent = receipt.Sent
				return &r
			case "capacity_retry_failed":
				return &r
			}
		}
		r.waiting = m.Status == "waiting" || m.Status == "pending" || m.Status == "running"
	}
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

func (r capacityRetry) render(session string, cause inventoryMaterial, replay func()) {
	c := ui.Current()
	if session != "" && cause.Session == session && r.TurnID != "" && cause.Event == r.TurnID && cause.eventMessage != "" {
		renderEventMessage(cause, cause.eventMessage)
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(26), s.Wrap(true), s.Align(s.Center), s.Gap(6), s.Padding(0, 4)).Children(func() {
		ui.Text(r.schedule(c.Locale())).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		if r.sent {
			ui.Icon(icons.ArrowRight()).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
			ui.Text(galleryText(c.Locale(), "callRetrySent")).Style(s.FontSize(12), s.FontWeight(500))
		}
		if replay != nil {
			ui.Box().Style(s.Grow(1))
			label := galleryText(c.Locale(), "callRetryReplay")
			button.IconButton(label, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).Style(s.Width(26), s.Height(26)).Tooltip(label).OnClick(replay)
		}
	})
}

// Playback slows the one recorded waiting interval for visual inspection.
// A live wait has no playback deadline and follows its host receipt instead.
type capacityRetryReplay struct {
	requested bool
	until     time.Time
}

func (p *capacityRetryReplay) render(row *sessionRowState, catID string, o card.ToolCallOptions, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	c := ui.Current()
	waiting := ui.NewSignal(false)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		if p.requested {
			p.requested = false
			p.until = now.Add(time.Duration(m.retry.DelaySeconds) * 8 * time.Second)
		}
		waiting.Set(m.retry.sent && now.Before(p.until))
		if waiting.Peek() {
			return p.until.Sub(now)
		}
		return 0
	})
	receipt := readers.MemoFunc(func() card.ToolCallOptions {
		r := *m.retry
		if waiting.Get() {
			r.waiting, r.sent = true, false
		}
		o := o
		o.Summary = prop.Str(r.summary(c.Locale()))
		o.ExpandedSummary = prop.Str(m.Provider)
		o.Attention = prop.False
		o.Busy = prop.Flag(r.waiting)
		o.Succeeded = prop.Flag(r.sent)
		o.RetryField = prop.True
		if r.waiting {
			o.Status = prop.Str(galleryText(c.Locale(), "callRetryActive"))
			o.HideStatusText = prop.True
		}
		return o
	}, nil)
	header := toolReceipt(receipt.Get)
	header.Detail = func() {
		ui.DynamicOn(waiting.Get, func(isWaiting bool) {
			r := *m.retry
			if isWaiting {
				r.waiting, r.sent = true, false
			}
			var replay func()
			if r.sent {
				replay = func() { p.requested = true; tick() }
			}
			r.render(m.Session, inventoryMaterials["callHeadServerError"], replay)
		})
	}
	prefs.mountToolCall(catID, toolOpen(&row.open), header)
}

func secretRequestTimes(m inventoryMaterial) {
	start, startErr := time.Parse(time.RFC3339Nano, m.StartedAt)
	end, endErr := time.Parse(time.RFC3339Nano, m.CompletedAt)
	start, end = start.UTC(), end.UTC()
	full := "2006-01-02 15:04:05 UTC"
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
		stamp := func(value, original string) {
			ui.Text(value).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted)).Tooltip(original)
		}
		if startErr == nil {
			stamp(start.Format(full), m.StartedAt)
		}
		if startErr == nil && endErr == nil {
			ui.Icon(icons.ArrowRight()).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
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
func renderEventMessage(m inventoryMaterial, message string) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(9), s.Padding(0, 4)).Children(func() {
		if m.Tool == "turn/completed" && m.Summary != "" && m.Summary != message {
			ui.Text(m.Summary).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.Text.Alpha(.06)), s.Radius(4), s.Padding(3, 6), s.NoShrink(true))
		}
		ui.Text(message).Style(s.FontSize(14), s.LineHeight(1.45), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0))
	})
}
