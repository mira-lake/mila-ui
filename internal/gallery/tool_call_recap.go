package gallery

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

// The native /recap result arrives as a single summary with an optional Next.
type recapResult struct {
	Summary string
	Next    string `json:"next_action"`
}

type recapReplay struct {
	event, session string
	reading        *toolcall.RecapState
	restart        bool
	replayUntil    time.Time
}

func (r *recapReplay) render(nameWidth float32, m inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	r.renderSource(nameWidth, func() inventoryMaterial { return m }, prefs, frame)
}

func (r *recapReplay) renderSource(nameWidth float32, source func() inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	type identity struct{ event, session string }
	mount.KeyedAny(func() any {
		m := source()
		return identity{m.Event, m.Session}
	}, func(raw any) {
		key, _ := raw.(identity)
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
	var curMaterial result
	materialVer := memoVersion(func() bool {
		m := source()
		start, _ := time.Parse(time.RFC3339Nano, m.StartedAt)
		end, _ := time.Parse(time.RFC3339Nano, m.CompletedAt)
		hasSummary := m.recap != nil && strings.TrimSpace(m.recap.Summary) != ""
		var duration time.Duration
		if m.Status == "completed" && hasSummary && !start.IsZero() && end.After(start) {
			duration = end.Sub(start)
		}
		curMaterial = result{m, duration, hasSummary}
		return true
	})
	getMaterial := func() result { materialVer.Get(); return curMaterial }
	peekMaterial := func() result { materialVer.Peek(); return curMaterial }
	if r.reading == nil {
		r.reading = toolcall.NewRecapState()
	}
	state := ui.NewSignal(r.reading)
	live := ui.NewSignal(false)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		duration := peekMaterial().duration
		if duration == 0 {
			r.restart = false
			r.replayUntil = time.Time{}
		}
		if r.restart {
			r.restart = false
			r.reading = toolcall.NewRecapState()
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
	readers.WatchUint64(func() uint64 { return uint64(getMaterial().duration) }, func(duration, _ uint64) {
		if duration == 0 && live.Peek() {
			tick()
		}
	})
	type recapKey struct {
		reader    *toolcall.RecapState
		hasDetail bool
		chrome    toolCallChromeKey
	}
	ui.DynamicOn(func() recapKey {
		data := getMaterial()
		status := data.Status
		if live.Get() {
			status = "running"
		}
		return recapKey{
			reader:    state.Get(),
			hasDetail: status == "completed" && data.hasSummary,
			chrome:    prefs.readChrome("system"),
		}
	}, func(k recapKey) {
		o := toolReceipt(func() toolcall.Options {
			data := getMaterial()
			m := data.inventoryMaterial
			if live.Get() {
				m.Status = "running"
			}
			o := toolcall.Options{
				Name:           prop.Str(galleryText(c.Locale(), "callHeadRecapName")),
				NameWidth:      nameWidth,
				Icon:           icons.BookOpenText(),
				BusyIconAccent: prefs.readBusyAccent,
				Summary:        prop.Str(m.Provider),
				Status:         prop.Str(galleryText(c.Locale(), inventoryStatus(m))),
			}
			applyToolCallOutcome(&o, m.Status)
			if prop.ReadBool(o.Busy) || m.Status == "starting" || m.Status == "submitted" {
				o.Busy, o.HideStatusText = prop.True, prop.True
				o.Summary = prop.Str(galleryText(c.Locale(), "callRecapGenerating"))
				o.Status = prop.Str(galleryText(c.Locale(), "callBusy"))
			} else if m.Status == "completed" && data.hasSummary {
				if data.duration > 0 {
					o.Elapsed = prop.Str(toolCallElapsed(data.duration))
				}
				o.Summary = prop.Str(m.recap.Summary)
				o.ExpandedSummary = prop.Str(m.Provider)
			} else if m.Status == "completed" {
				o.Summary = prop.Str(galleryText(c.Locale(), "callRecapMissing"))
			} else if m.Status == "interrupted" {
				o.Status = prop.Str(galleryText(c.Locale(), "tcInterrupted"))
			} else if m.Status == "unknown" || m.Status == "" {
				o.Status = prop.Str(galleryText(c.Locale(), "tcUnknown"))
				o.StatusIcon = icons.CircleDashed
			}
			return o
		})
		o.Style, o.IconTone, o.IconTint = k.chrome.style, k.chrome.tone, k.chrome.tint
		if k.hasDetail {
			o.Detail = func() {
				data := peekMaterial()
				var onReplay func()
				if data.duration > 0 {
					onReplay = func() { r.restart = true; tick() }
				}
				renderRecapDetail(data.inventoryMaterial, onReplay)
			}
		}
		toolcall.Recap(k.reader, o)
	})
}

func renderRecapDetail(m inventoryMaterial, onReplay func()) {
	c := ui.Current()
	hasNext := strings.TrimSpace(m.recap.Next) != ""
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
