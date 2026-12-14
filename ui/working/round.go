package working

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricsRoundDetailButton(open *ui.Signal[bool], src metricsSource) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	label := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "metricsDetails", nil) }
	alert := ui.NewMemo(func() int { return int(snapshotAlertTone(src.snapshot().Metrics)) })
	var b ui.Element
	ui.Box().Style(s.Size(compactDetailButtonSize), s.NoShrink(true)).Children(func() {
		b = button.IconButton(label, icons.ChartNoAxesColumn(), button.Style{Size: button.Small, Variant: button.Quiet}).
			Style(s.Size(compactDetailButtonSize), s.MinHeight(compactDetailButtonSize), detailInk(open, alert))
		ui.Box().
			Style(s.Position(s.Absolute), s.Top(3), s.Bottom(0), s.InsetStart(0), s.InsetEnd(3), s.ZIndex(1)).
			IgnoreInput(true).
			PassThrough(true).
			Children(func() {
				badge.BadgeBox(-1, badge.Options{
					Dot: true,
					Invisible: func() bool {
						_, hasAlert := metricTonePalette(tokens.Get(), MetricTone(alert.Get()))
						return !hasAlert
					},
					NoCutout: true,
					Anchor:   badge.BadgeTopEnd,
					Size:     badge.BadgeSmall,
					Color: func() s.Color {
						palette, _ := metricTonePalette(tokens.Get(), MetricTone(alert.Get()))
						return palette.Mark
					},
					Decorative: true,
				}, func() {
					ui.Box().Style(s.Size(s.Fill)).IgnoreInput(true).PassThrough(true)
				}).Style(s.Size(s.Fill)).IgnoreInput(true).PassThrough(true)
			})
	})
	return b
}

func roundReadings(c *ui.Context, t theme.TypographyTokens, snap MetricsSnapshot, ids []string, budget float32) []reading {
	if budget <= 0 {
		return nil
	}
	if ids == nil {
		ids = []string{MetricIDModel, MetricIDThinking, MetricIDElapsed, MetricIDTotal, MetricIDSpeed, MetricIDHit}
	}
	items := selectedMetrics(snap.Metrics, ids)
	normalJoin := 2*roundReadingSepGap + measureText(c, "·", t.Caption, 400)
	widths := make([]float32, len(items))
	keep := make([]bool, len(items))
	for i, m := range items {
		widths[i] = metricWidth(c, t, m, true)
	}
	outcomeW := float32(0)
	if snap.Outcome != "" {
		outcomeW = measureText(c, snap.Outcome, t.Caption, 500) + 1
	}

	// Pass 1 (O(k)): reserve fitting danger then warning pills. Pills never
	// carry "·" separators beside them, so each addition costs widths[i] +
	// roundReadingSepGap (after the first).
	var used float32
	keptCount := 0
	for _, priority := range []MetricTone{MetricToneDanger, MetricToneWarning} {
		for i, m := range items {
			if m.effectiveTone() != priority {
				continue
			}
			add := widths[i]
			if keptCount > 0 {
				add += roundReadingSepGap
			}
			if used+add <= budget {
				keep[i] = true
				used += add
				keptCount++
			}
		}
	}

	// Pass 2: include Outcome if it fits before any reserved pills.
	keepOutcome := false
	if outcomeW > 0 {
		add := outcomeW
		if keptCount > 0 {
			add += roundReadingSepGap
		}
		if used+add <= budget {
			keepOutcome = true
			used += add
			keptCount++
		}
	}

	// Pass 3 (O(k)): fill remaining items in caller order. Precompute the
	// index of the next already-kept pill for each position so adding a
	// non-pill item updates width in O(1).
	hasKeptAfter := make([]bool, len(items))
	seen := false
	for i := len(items) - 1; i >= 0; i-- {
		hasKeptAfter[i] = seen
		if keep[i] {
			seen = true
		}
	}
	prevKeptNormal := keepOutcome
	hasKeptBefore := keepOutcome
	for i, m := range items {
		if keep[i] {
			prevKeptNormal = false // Pass 1 only kept pills.
			hasKeptBefore = true
			continue
		}
		isPill := m.effectiveTone() != MetricToneDefault
		add := widths[i]
		switch {
		case hasKeptBefore:
			if prevKeptNormal && !isPill {
				add += normalJoin
			} else {
				add += roundReadingSepGap
			}
		case hasKeptAfter[i]:
			add += roundReadingSepGap
		}
		if used+add <= budget {
			keep[i] = true
			used += add
			prevKeptNormal = !isPill
			hasKeptBefore = true
		}
	}

	var result []reading
	if keepOutcome {
		result = append(result, reading{metric: Metric{Value: snap.Outcome}, outcome: true})
	}
	prevNormal := keepOutcome
	for i, m := range items {
		if !keep[i] {
			continue
		}
		normal := m.effectiveTone() == MetricToneDefault
		result = append(result, reading{metric: m, index: i, separator: prevNormal && normal})
		prevNormal = normal
	}
	return result
}

// Reserve the actions' resting width. During hover or focus, an expanding
// caption floats over the readings and stops short of the Details button.
func roundActions(actions func()) *ui.Signal[float32] {
	if actions == nil {
		return nil
	}
	c := ui.Current()
	rest := ui.NewSignal(float32(0))
	var cancelSettle func()
	stopSettle := func() {
		if cancelSettle != nil {
			cancelSettle()
			cancelSettle = nil
		}
	}
	ui.OnCleanup(stopSettle)
	ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.InsetEnd(compactDetailButtonSize+theme.SpaceInline), s.Overflow(s.ClipX), s.ZIndex(2), s.Align(s.Center)).Children(func() {
		over := ui.NewSignal(false).OwnedWrite()
		row := ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceHairline)).OnHover(over.Set).Children(actions)
		size := row.Size()
		row.Style(theme.Style(func(t *theme.Tokens) s.Attr {
			if w := rest.Get(); w > 0 && size.Get().Width > w+1 {
				return s.Of(s.Background(t.Surface.Canvas), s.Radius(t.Radius.Control))
			}
			return s.Attr{}
		}))
		var settle time.Time
		readers.WatchUint64(func() uint64 {
			bits := uint64(math.Float32bits(size.Get().Width)) << 1
			if over.Get() || row.FocusWithin() {
				bits |= 1
			}
			return bits
		}, func(nowBits, prevBits uint64) {
			nowInteracting := nowBits&1 != 0
			prevInteracting := prevBits&1 != 0
			if prevInteracting && !nowInteracting {
				settle = c.Now().Add(theme.DurationNormal)
			}
			w := math.Float32frombits(uint32(nowBits >> 1))
			switch {
			case w == 0 || rest.Peek() == 0 || w <= rest.Peek():
				stopSettle()
				rest.Set(w)
			case nowInteracting:
				return
			case c.Now().Before(settle):
				stopSettle()
				cancelSettle = c.After(settle.Sub(c.Now()), func() {
					cancelSettle = nil
					rest.Set(w)
				})
			default:
				stopSettle()
				rest.Set(w)
			}
		})
	})
	return rest
}

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Readings stay on one line, with flagged readings prioritized when
// space is limited. An observation for another round dismisses open details.
// Nil snapshot or slot functions default to their zero values.
func RoundMetrics(snapshot func() MetricsSnapshot, slot func() MetricsRef, o MetricsOptions) ui.Element {
	o.IDs = slices.Clone(o.IDs)
	o.DetailIDs = slices.Clone(o.DetailIDs)
	if snapshot == nil {
		snapshot = func() MetricsSnapshot { return MetricsSnapshot{} }
	}
	if slot == nil {
		slot = func() MetricsRef { return MetricsRef{} }
	}
	type roundObs struct {
		snapshot MetricsSnapshot
		slot     MetricsRef
	}
	obs := ui.NewMemo(func() *roundObs {
		return &roundObs{snapshot: snapshot(), slot: slot()}
	})
	src := metricsSource{
		snapshot:     func() MetricsSnapshot { return obs.Get().snapshot },
		peekSnapshot: func() MetricsSnapshot { return obs.Peek().snapshot },
		slot:         func() MetricsRef { return obs.Get().slot },
		peekSlot:     func() MetricsRef { return obs.Peek().slot },
		o:            o,
	}
	slotState := ui.NewMemoFunc(func() *roundSlot {
		d := obs.Get()
		return &roundSlot{ref: d.snapshot.Ref, show: d.snapshot.Terminal && d.snapshot.Ref == d.slot}
	}, func(a, b *roundSlot) bool { return *a == *b })
	root := ui.Box().Style(s.Height(36), s.Width(s.Fill), s.MinWidth(0), s.BorderWidth(1, 0, 0, 0)).
		Hidden(func() bool { return !slotState.Get().show })
	tokens := paintutil.ObserveTheme(root)
	return root.Children(func() {
		root.Style(s.BorderColor(func() s.Color { return tokens.Get().Border.Hairline }))
		mount.KeyedAny(func() any { return *slotState.Get() }, func(raw any) {
			if !raw.(roundSlot).show {
				return
			}
			c := ui.Current()
			theme.WithTokens(tokens, func() {
				open := ui.NewSignal(false)
				rest := roundActions(o.Actions)
				width := root.Size()

				if rest != nil {
					ui.Show(func() bool { return rest.Get() > 0 }, func() {
						ui.Box().Style(s.Width(rest), s.Height(1), s.NoShrink(true)).AccessHidden(true)
					})
				}
				ui.Row().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Height(30), s.Gap(roundReadingSepGap), s.Align(s.Center), s.Justify(s.End), s.Overflow(s.Clip)).Children(func() {
					items := observeReadings(func() []reading {
						budget := width.Get().Width - compactDetailButtonSize - theme.SpaceInline
						if rest != nil {
							if w := rest.Get(); w > 0 {
								budget -= w + theme.SpaceInline
							}
						}
						_ = c.Locale()
						return roundReadings(c, tokens.Get().Typography, src.snapshot(), o.IDs, budget)
					})
					renderReadings(items, true, func() bool { return false })
				})
				anchor := metricsRoundDetailButton(open, src)
				metricDetails(anchor, open, src, "round")
			}).Style(s.Background(s.Transparent), s.Direction(s.Horizontal), s.Size(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center))
		})
	})
}
