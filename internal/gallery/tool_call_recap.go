package gallery

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	reading        *card.RecapState
	restart        bool
	replayUntil    time.Time
}

func (r *recapReplay) render(nameWidth float32, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	r.renderSource(nameWidth, func() inventoryMaterial { return m }, prefs, frame)
}

func (r *recapReplay) renderSource(nameWidth float32, source func() inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	type identity struct{ event, session string }
	mount.Keyed(func() identity {
		m := source()
		return identity{m.Event, m.Session}
	}, func(key identity) {
		if r.event != key.event || r.session != key.session {
			*r = recapReplay{event: key.event, session: key.session}
		}
		r.renderReceipt(nameWidth, source, prefs, frame)
	})
}

func (r *recapReplay) renderReceipt(nameWidth float32, source func() inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	c := ui.Current()
	type result struct {
		inventoryMaterial
		duration   time.Duration
		hasSummary bool
	}
	material := readers.MemoFunc(func() result {
		m := source()
		start, _ := time.Parse(time.RFC3339Nano, m.StartedAt)
		end, _ := time.Parse(time.RFC3339Nano, m.CompletedAt)
		hasSummary := m.recap != nil && strings.TrimSpace(m.recap.Summary) != ""
		var duration time.Duration
		if m.Status == "completed" && hasSummary && !start.IsZero() && end.After(start) {
			duration = end.Sub(start)
		}
		return result{m, duration, hasSummary}
	}, nil)
	if r.reading == nil {
		r.reading = card.NewRecapState()
	}
	state := ui.NewSignal(r.reading)
	live := ui.NewSignal(false)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		duration := material.Peek().duration
		if duration == 0 {
			r.restart = false
			r.replayUntil = time.Time{}
		}
		if r.restart {
			r.restart = false
			r.reading = card.NewRecapState()
			state.Set(r.reading)
			r.replayUntil = now.Add(duration)
		}
		running := now.Before(r.replayUntil)
		live.Set(running)
		if running {
			return r.replayUntil.Sub(now)
		}
		return 0
	})
	readers.WatchSnapshot(func() time.Duration { return material.Get().duration }, func(duration, _ time.Duration) {
		if duration == 0 && live.Peek() {
			tick()
		}
	})
	ui.DynamicOn(state.Get, func(reader *card.RecapState) {
		receipt := readers.MemoFunc(func() card.ToolCallOptions {
			data := material.Get()
			m := data.inventoryMaterial
			if live.Get() {
				m.Status = "running"
			}
			o := card.ToolCallOptions{StyleFunc: prefs.readCardStyle, Name: galleryText(c.Locale(), "callHeadRecapName"), NameWidth: nameWidth, Icon: icons.BookOpenText(), IconColorFunc: prefs.iconColor("system"), BusyIconAccentFunc: prefs.readBusyAccent, Summary: m.Provider,
				Status: galleryText(c.Locale(), inventoryStatus(m))}
			applyToolCallOutcome(&o, m.Status)
			if o.Busy || m.Status == "starting" || m.Status == "submitted" {
				o.Busy, o.HideStatusText = true, true
				o.Summary = galleryText(c.Locale(), "callRecapGenerating")
				o.Status = galleryText(c.Locale(), "callBusy")
			} else if m.Status == "completed" && data.hasSummary {
				var onReplay func()
				if data.duration > 0 {
					o.Elapsed = toolCallElapsed(data.duration)
					onReplay = func() { r.restart = true; tick() }
				}
				setRecapDetail(&o, m, onReplay)
			} else if m.Status == "completed" {
				o.Summary = galleryText(c.Locale(), "callRecapMissing")
			} else if m.Status == "interrupted" {
				o.Status = galleryText(c.Locale(), "tcInterrupted")
			} else if m.Status == "unknown" || m.Status == "" {
				o.Status = galleryText(c.Locale(), "tcUnknown")
				o.StatusIcon = icons.CircleDashed()
			}
			return o
		}, nil)
		o := toolReceipt(receipt.Get)
		o.Detail = nil
		o.DetailFunc = func() func() { return receipt.Get().Detail }
		card.Recap(reader, o)
	})
}

func setRecapDetail(o *card.ToolCallOptions, m inventoryMaterial, onReplay func()) {
	o.Summary, o.ExpandedSummary = m.recap.Summary, m.Provider
	hasNext := strings.TrimSpace(m.recap.Next) != ""
	o.Detail = func() {
		c := ui.Current()
		ui.Text(m.recap.Summary).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.LineHeight(1.5)).Selectable().PreserveSpaces()
		if !hasNext && onReplay == nil {
			return
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.BorderColor(s.Palette.Border.Alpha(.34)), s.BorderWidth(1, 0, 0, 0)).Style(s.Padding(6, 0, 0, 0)).
			Children(func() {
				if hasNext {
					ui.Row().Style(s.Padding(1.5, 6), s.Radius(4), s.Background(s.Palette.Focus.Alpha(.13)), s.BorderWidth(1), s.BorderColor(s.Palette.Focus.Alpha(.24)), s.NoShrink(true)).Children(func() {
						ui.Text(galleryText(c.Locale(), "callRecapNext")).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(func() s.Color { t := c.Theme(); return t.Focus.Mix(t.Text, .32) }))
					})
					ui.Text(m.recap.Next).Style(s.MinWidth(0), s.Grow(1), s.FontSize(13)).Selectable().PreserveSpaces()
				} else {
					ui.Box().Style(s.Grow(1))
				}
				if onReplay != nil {
					label := galleryText(c.Locale(), "callRecapReplay")
					button.IconButton(label, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).
						Style(s.NoShrink(true), s.Width(26), s.Height(26)).Tooltip(label).OnClick(onReplay)
				}
			})
	}
}
