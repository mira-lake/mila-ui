package working

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
				badge.Box(-1, badge.Options{
					Dot: true,
					Invisible: func() bool {
						_, hasAlert := metricTonePalette(tokens.Get(), MetricTone(alert.Get()))
						return !hasAlert
					},
					NoCutout: true,
					Anchor:   badge.TopEnd,
					Size:     badge.Small,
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

type roundMeasurements struct {
	items                []Metric
	widths               []float32
	normalJoin, outcomeW float32
	outcome              string
}

func measureRound(c *ui.Context, t theme.TypographyTokens, snap MetricsSnapshot, ids []string) *roundMeasurements {
	if ids == nil {
		ids = []string{MetricIDModel, MetricIDThinking, MetricIDElapsed, MetricIDTotal, MetricIDSpeed, MetricIDHit}
	}
	items := selectedMetrics(snap.Metrics, ids)
	normalJoin := 2*roundReadingSepGap + measureText(c, "·", t.Caption, 400)
	widths := make([]float32, len(items))
	for i, m := range items {
		widths[i] = metricWidth(c, t, m, true, false)
	}
	outcomeW := float32(0)
	if snap.Outcome != "" {
		outcomeW = measureText(c, snap.Outcome, t.Caption, 500) + 1
	}

	return &roundMeasurements{items: items, widths: widths, normalJoin: normalJoin, outcomeW: outcomeW, outcome: snap.Outcome}
}

func (r *roundMeasurements) fit(budget float32) ([]reading, float32) {
	items, widths := r.items, r.widths
	keep := make([]bool, len(items))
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
	if r.outcomeW > 0 {
		add := r.outcomeW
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
				add += r.normalJoin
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
		result = append(result, reading{metric: Metric{Value: r.outcome}, outcome: true})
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
	return result, used
}

const (
	roundBaseHeight  float32 = 36
	roundPushHeight  float32 = 28
	roundReadingTop  float32 = 3
	roundReadingPush float32 = 31
)

// Measure the live width for fitting readings. Infer expansion from width
// only when no mounted action can report its state.
func roundActions(actions func(), expanded *ui.Signal[bool], room func() float32) *ui.Signal[float32] {
	if actions == nil {
		return nil
	}
	c := ui.Current()
	var rest float32
	live := ui.NewSignal(float32(0))
	var cancelSettle func()
	stopSettle := func() {
		if cancelSettle != nil {
			cancelSettle()
			cancelSettle = nil
		}
	}
	ui.OnCleanup(stopSettle)
	// Extend the clip past the leading focus ring without shifting the
	// actions or widening their budget toward the details button.
	clip := ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Height(roundBaseHeight-1),
		s.InsetStart(-theme.SpaceInline), s.PaddingStart(theme.SpaceInline),
		s.InsetEnd(compactDetailButtonSize+theme.SpaceInline), s.Overflow(s.ClipX), s.ZIndex(2), s.Align(s.Center))
	clip.Children(func() {
		over := ui.NewSignal(false).OwnedWrite()
		row := ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceHairline)).OnHover(over.Set)
		size := row.Size()
		scope := buttonface.WithExpansionScope(buttonface.ExpansionRow{
			Container: clip, Floating: true, Width: room, Gap: theme.SpaceHairline, Hovered: over.Get,
			ContentWidth: func() float32 { return size.Get().Width },
		}, func() { row.Children(actions) })
		var settle time.Time
		var now, last struct {
			width                           float32
			interacting, registered, active bool
		}
		readers.Watch(func() bool {
			now.width = size.Get().Width
			now.interacting = over.Get() || row.FocusWithin()
			now.registered, now.active = scope.State()
			return now == last
		}, func() {
			prev := last
			last = now
			w := now.width
			live.Set(w)
			if now.registered || prev.registered {
				stopSettle()
				settle = time.Time{}
				if !now.active && !now.interacting {
					rest = w
				}
				expanded.Set(now.active)
				return
			}
			if prev.interacting && !now.interacting {
				settle = c.Now().Add(theme.DurationNormal)
			}
			switch {
			case w == 0 || rest == 0 || w <= rest:
				stopSettle()
				settle = time.Time{}
				rest = w
			case now.interacting:
				stopSettle()
				settle = time.Time{}
			case expanded.Peek():
				stopSettle()
			case c.Now().Before(settle):
				stopSettle()
				cancelSettle = c.After(settle.Sub(c.Now()), func() {
					cancelSettle = nil
					if !expanded.Peek() {
						rest = live.Peek()
					}
				})
			default:
				stopSettle()
				rest = w
			}
			expanded.Set(rest > 0 && w > rest+1)
		})
	})
	return live
}

// Keep the resting selection as the reference throughout an expansion.
// Measuring the already reduced or displaced set would make the row oscillate.
func roundDisplacement(measured ui.Reader[*roundMeasurements], room func() float32, live *ui.Signal[float32], expanded ui.Reader[bool]) ui.Reader[float32] {
	if live == nil {
		return ui.NewSignal(float32(0))
	}
	rest := ui.NewSignal(float32(0))
	readers.WatchFloat32(func() float32 {
		if expanded.Get() {
			return rest.Peek()
		}
		return live.Get()
	}, func(w, _ float32) { rest.Set(w) })
	required := ui.NewMemo(func() float32 {
		_, used := measured.Get().fit(room() - rest.Get() - theme.SpaceInline)
		return used
	})
	return motion.TrackedAnimated(0, ui.Animation{Duration: theme.DurationNormal}, func() float32 {
		if expanded.Get() && required.Get() > max(0, room()-live.Get()-theme.SpaceInline) {
			return 1
		}
		return 0
	})
}

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Readings stay on one line at rest, with flagged readings prioritized
// when space is limited. Transient action labels and copy receipts float over
// the readings. Only actions that grow in layout, such as selected buttons,
// can push readings to a second line. An observation for another round
// dismisses open details. Nil snapshot or slot functions default to zero values.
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
		peekSlot:     func() MetricsRef { return obs.Peek().slot },
		o:            o,
	}
	slotState := ui.NewMemoFunc(func() *roundSlot {
		d := obs.Get()
		return &roundSlot{ref: d.snapshot.Ref, show: d.snapshot.Terminal && d.snapshot.Ref == d.slot}
	}, func(a, b *roundSlot) bool { return *a == *b })
	root := ui.Box().Style(s.MinHeight(roundBaseHeight), s.Width(s.Fill), s.MinWidth(0), s.BorderWidth(1, 0, 0, 0)).
		Hidden(func() bool { return !slotState.Get().show })
	tokens := paintutil.ObserveTheme(root)
	return root.Children(func() {
		root.Style(s.BorderColor(func() s.Color { return tokens.Get().Border.Hairline }))
		mount.KeyedAny(func() any { return *slotState.Get() }, func(raw any) {
			if !raw.(roundSlot).show {
				return
			}
			c := ui.Current()
			expanded := ui.NewSignal(false)
			var pushAnim ui.Reader[float32]
			theme.WithTokens(tokens, func() {
				open := ui.NewSignal(false)
				width := root.Size()
				room := ui.NewMemo(func() float32 {
					return width.Get().Width - compactDetailButtonSize - theme.SpaceInline
				})
				live := roundActions(o.Actions, expanded, room.Get)
				measured := readers.Memo(func() *roundMeasurements {
					_ = c.Locale()
					return measureRound(c, tokens.Get().Typography, src.snapshot(), o.IDs)
				})
				pushAnim = roundDisplacement(measured, room.Get, live, expanded)
				separated := ui.NewMemo(func() bool {
					return pushAnim.Get() >= 1
				})

				ui.Row().Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.InsetStart(0),
					s.InsetEnd(0),
					s.Height(roundBaseHeight-1),
					s.Align(s.Center),
				).Children(func() {
					ui.Spacer()
					anchor := metricsRoundDetailButton(open, src)
					metricDetails(anchor, open, src, "round")
				})

				ui.Row().Style(
					s.Position(s.Absolute),
					s.Top(func() float32 { return roundReadingTop + roundReadingPush*pushAnim.Get() }),
					s.InsetStart(func() float32 {
						if separated.Get() || live == nil {
							return 0
						}
						if w := live.Get(); w > 0 {
							return w + theme.SpaceInline
						}
						return 0
					}),
					s.InsetEnd(compactDetailButtonSize+theme.SpaceInline),
					s.Height(30),
					s.Gap(roundReadingSepGap),
					s.Align(s.Center),
					s.Justify(s.End),
					s.Overflow(s.Clip),
				).Children(func() {
					items := observeReadings(func() []reading {
						budget := room.Get()
						if !separated.Get() && live != nil {
							if w := live.Get(); w > 0 {
								budget -= w + theme.SpaceInline
							}
						}
						if budget <= 0 {
							return nil
						}
						items, _ := measured.Get().fit(budget)
						return items
					})
					renderReadings(items, true, func() bool { return false })
				})
			}).Style(
				s.Background(s.Transparent),
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Height(func() float32 { return roundBaseHeight - 1 + roundPushHeight*pushAnim.Get() }),
			)
		})
	})
}
