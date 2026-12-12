package quotapool

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reading struct {
	proj      metercore.WindowProjection
	ref       *float64
	text, tip string
}

func projectReading(locale string, pool Pool, w Window, mode DisplayMode) reading {
	proj := metercore.ProjectWindow(metercore.WindowInput{
		ID:         w.ID,
		Label:      w.Label,
		Remaining:  w.Remaining,
		Unknown:    w.Unknown,
		ValueText:  w.ValueText,
		ValueLabel: w.ValueLabel,
		Elapsed:    w.Elapsed,
		Detail:     w.Detail,
		Meta:       w.Meta,
		WarnAt:     w.WarnAt,
		DangerAt:   w.DangerAt,
	}, pool.WarnAt, pool.DangerAt, metercore.DisplayMode(mode))

	var ref *float64
	var elapsedText string
	if proj.HasElapsed {
		marker := proj.ReferenceMarker
		ref = &marker
		elapsedText = i18n.TextFor(locale, "quotaPoolCycleElapsed", map[string]any{"percent": proj.ElapsedRounded})
	}

	var activeTip, otherTip, activeScale string
	if proj.Tier != metercore.HealthUnknown {
		if proj.IsRemaining {
			activeScale = i18n.TextFor(locale, "quotaPoolLeft", nil)
			activeTip = i18n.TextFor(locale, "quotaPoolRemainingTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.TextFor(locale, "quotaPoolUsedTip", map[string]any{"value": proj.UsedPercentText})
		} else {
			activeScale = i18n.TextFor(locale, "quotaPoolUsed", nil)
			activeTip = i18n.TextFor(locale, "quotaPoolUsedTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.TextFor(locale, "quotaPoolRemainingTip", map[string]any{"value": proj.RemainingPercentText})
		}
	}

	// Explicit semantic reading for CapacityBar so screen readers unambiguously
	// match the plotted scale with its complement and cycle elapsed.
	var readingBuf [3]string
	readingParts := readingBuf[:0]
	if proj.Tier == metercore.HealthUnknown {
		readingParts = append(readingParts, i18n.TextFor(locale, "quotaPoolUnknown", nil))
	} else {
		readingParts = append(readingParts, activeScale, otherTip)
	}
	if proj.HasElapsed {
		readingParts = append(readingParts, elapsedText)
	}
	barText := strings.Join(readingParts, " · ")

	var tipBuf [6]string
	tipParts := tipBuf[:0]
	if w.Label != "" {
		tipParts = append(tipParts, w.Label)
	}
	if proj.Tier == metercore.HealthUnknown {
		tipParts = append(tipParts, i18n.TextFor(locale, "quotaPoolUnknown", nil))
	} else {
		tipParts = append(tipParts, activeTip, otherTip)
	}
	if proj.HasElapsed {
		tipParts = append(tipParts, elapsedText)
	}
	if w.Detail != "" {
		tipParts = append(tipParts, w.Detail)
	}
	if w.Meta != "" {
		tipParts = append(tipParts, w.Meta)
	}
	barTip := strings.Join(tipParts, " · ")

	return reading{proj, ref, barText, barTip}
}

func resolvedGroups(locale string, pool Pool) []Group {
	if len(pool.Groups) > 0 {
		return pool.Groups
	}
	wins := []Window{
		{
			ID:        "primary",
			Label:     i18n.TextFor(locale, "quotaPoolPrimaryWindow", nil),
			Remaining: pool.Primary,
			Unknown:   pool.PrimaryUnknown,
			Color:     pool.Color,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		},
	}
	if pool.HasSecondary {
		wins = append(wins, Window{
			ID:        "secondary",
			Label:     i18n.TextFor(locale, "quotaPoolSecondaryWindow", nil),
			Remaining: pool.Secondary,
			Unknown:   pool.SecondaryUnknown,
			Color:     pool.SecondaryColor,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		})
	}
	return []Group{{ID: "default", Windows: wins}}
}

type cardRowKey metercore.OccurrenceKey

// String returns the compact key shown in the automation tree.
func (k cardRowKey) String() string {
	return keyutil.HashKey("quota-card-", strconv.FormatBool(k.Explicit), k.ID, strconv.Itoa(k.Occ))
}

// The For items contain only identity. Reorders move mounted rows, while
// replacement readings under a retained key update the existing meter.
func eachOccurrence[T any](prefix string, read func() []T, id func(T) string, render func(string, func() T, func() bool)) {
	type table struct {
		data  []T
		keys  []metercore.OccurrenceKey
		index map[metercore.OccurrenceKey]int
	}
	rows := ui.NewMemo(func() *table {
		data := read()
		ids := make([]string, len(data))
		for i, v := range data {
			ids[i] = id(v)
		}
		keys, _ := metercore.ResolveOccurrenceKeys(nil, nil, ids)
		index := make(map[metercore.OccurrenceKey]int, len(keys))
		for i, k := range keys {
			index[k] = i
		}
		return &table{data, keys, index}
	})
	ui.For(func() []metercore.OccurrenceKey { return rows.Get().keys }, func(k metercore.OccurrenceKey) cardRowKey { return cardRowKey(k) }, func(k metercore.OccurrenceKey) {
		render(cardOccurrenceKeyString(prefix, k), func() T {
			t := rows.Get()
			if i, ok := t.index[k]; ok {
				return t.data[i]
			}
			var empty T
			return empty
		}, func() bool { return rows.Get().index[k] > 0 })
	})
}

func (card *detail) groups() {
	groups := ui.NewMemoFunc(func() []Group { return resolvedGroups(i18n.ResolveLocaleIn(card.c), card.pool.Get()) }, nil)
	tokens := card.host.tokens
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(13)).Children(func() {
		eachOccurrence("group", groups.Get, func(g Group) string { return g.ID }, func(key string, group func() Group, afterFirst func() bool) {
			ui.Show(afterFirst, func() { divider.Divider(divider.Options{Hairline: true, Decorative: true}) })
			ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(6)).
					Hidden(func() bool { return len(groups.Get()) == 1 && group().Title == "" && group().Subtitle == "" }).Children(func() {
					ui.Text(func() string { return group().Title }).Hidden(func() bool { return group().Title == "" }).Style(
						s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"), s.FontWeight(600),
						s.FontSize(func() float32 { return tokens.Get().Typography.Caption }), s.TextColor(func() s.Color { return tokens.Get().Text.Primary }))
					ui.Text(func() string { return group().Subtitle }).Hidden(func() bool { return group().Subtitle == "" }).Style(
						s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextAlign(s.End),
						s.FontSize(func() float32 { return tokens.Get().Typography.Caption }), s.TextColor(func() s.Color { return tokens.Get().Text.Muted }))
				})
				eachOccurrence("window", func() []Window { return group().Windows }, func(w Window) string { return w.ID }, func(key string, win func() Window, _ func() bool) {
					card.window(key, win)
				})
			})
		})
	})
}

func (card *detail) window(key string, win func() Window) {
	tokens := card.host.tokens
	data := ui.NewMemo(func() reading {
		return projectReading(i18n.ResolveLocaleIn(card.c), card.pool.Get(), win(), card.mode())
	})
	label := func() string { return win().Label }
	note := func() string { return data.Get().proj.InlineNote }
	caption := s.Of(s.SingleLine(true), s.FontSize(func() float32 { return tokens.Get().Typography.Caption }), s.LineHeight(theme.LineHeightCaption))
	muted := s.Of(caption, s.TextColor(func() s.Color { return tokens.Get().Text.Muted }))
	ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(theme.SpaceControl)).Children(func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.Clip), s.Align(s.Baseline), s.Gap(5)).Children(func() {
				ui.Text(label).Style(caption, s.MinWidth(0), s.Shrink(2), s.Ellipsis("…"), s.FontWeight(500))
				ui.Text("·").Style(muted, s.NoShrink(true)).Hidden(func() bool { return note() == "" }).AccessHidden(true)
				ui.Text(note).Style(muted, s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).Hidden(func() bool { return note() == "" })
			})
			ui.Row().Style(s.MinWidth(0), s.NoShrink(true), s.Align(s.Baseline), s.Gap(theme.SpaceInline)).Children(func() {
				ui.Text(func() string { return win().ValueLabel }).Style(muted).Hidden(func() bool { return win().ValueLabel == "" })
				ui.Text(func() string { return data.Get().proj.ValueText }).Style(caption, s.FontWeight(600), s.FontFeatures("tnum"))
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			bar := meter.CapacityBar(meter.CapacityBarOptions{
				LabelFunc: label, TextFunc: func() string { return data.Get().text },
				ValueFunc: func() float64 { return data.Get().proj.BarValue }, Capacity: 100,
				UnknownFunc:   func() bool { return data.Get().proj.Tier == metercore.HealthUnknown },
				ReferenceFunc: func() *float64 { return data.Get().ref },
				ColorFunc: func() s.Color {
					tok := tokens.Get()
					return detailBarTone(tok, data.Get().proj.Tier, win().Color)
				},
				Size: meter.CapacityBarCompact, ReduceMotionFunc: card.still.Get,
			})
			card.tooltip(bar, func() string { return data.Get().tip })
			size := bar.Size()
			const tickWidth = 12
			tick := ui.Box().Key("elapsed-tick").Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(tickWidth),
				s.Left(func() s.Length {
					x, _ := metercore.ElapsedTickLeft(size.Get().Width, data.Get().proj.ReferenceMarker, tickWidth)
					return s.Px(x)
				})).Hidden(func() bool { return data.Get().ref == nil }).AccessHidden(true)
			card.tooltip(tick, func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolCycleElapsedTip", map[string]any{"percent": data.Get().proj.ElapsedRounded})
			})
		})
	})
}
