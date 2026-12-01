package working

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricsRoundDetailButton(c *ui.Context, open *bool, alertTone MetricTone, reduceMotion bool) ui.Element {
	label := i18n.Text(c, "metricsDetails", nil)
	tok := theme.TokensOf(c)
	palette, hasAlert := metricTonePalette(tok, alertTone)
	c.Key("metrics-detail")
	b := button.StyleButton(c, ui.Button(c, ""), button.Style{
		Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: reduceMotion,
	}).Size(compactDetailButtonSize, compactDetailButtonSize).MinHeight(compactDetailButtonSize).
		Shrink(0).Padding(0).Label(label).Tooltip(label)
	fg := tok.Text.Muted
	if hasAlert {
		fg = palette.Mark
		if b.Hovered() || b.Pressed() || *open {
			fg = palette.Text
		}
	} else if b.Hovered() || b.Pressed() || *open {
		fg = tok.Text.Primary
	}
	b.Children(func() {
		ui.Icon(c, icons.ChartNoAxesColumn()).Size(theme.IconSmall, theme.IconSmall).TextColor(fg).AccessHidden(true)
	})
	if hasAlert {
		dotColor := palette.Mark
		rtl := c.Direction() == ui.RightToLeft
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			const dotSize float32 = 5
			x := r.X + r.W - dotSize - 2
			if rtl {
				x = r.X + 2
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 2, W: dotSize, H: dotSize}, dotColor, dotSize/2)
		})
	}
	return b.OnClick(func() { *open = !*open })
}

func measureRoundText(c *ui.Context, text string, size float32, weight int) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: weight, Features: "tnum"})
	return float32(math.Ceil(float64(w)))
}

func measureRoundMetricWidth(c *ui.Context, m Metric) float32 {
	tok := theme.TokensOf(c)
	tone := m.effectiveTone()
	hasPill := tone != MetricToneDefault
	valWeight := 400
	if hasPill {
		valWeight = 500
	}
	total := measureRoundText(c, m.Label, tok.Typography.Caption, 400)
	total += theme.SpaceMicro + measureRoundText(c, m.displayValue(true), tok.Typography.Caption, valWeight)
	if m.Known && m.Unit != "" {
		total += theme.SpaceMicro + measureRoundText(c, m.Unit, tok.Typography.Micro, 400)
	}
	if m.Quality != "" {
		total += theme.SpaceMicro + measureRoundText(c, "· "+m.Quality, tok.Typography.Micro, 400)
	}
	if hasPill {
		if metricToneIcon(tone) != nil {
			total += 12 + theme.SpaceMicro
		}
		// 7 DIP horizontal padding on each side + 1 DIP border on each side.
		total += 16
	}
	return total + 1
}

type roundOutcomeKey struct{}
type roundMetricKey struct {
	id         string
	occurrence int
}
type roundSepKey struct{ index int }

func renderRoundMetricItem(c *ui.Context, m Metric, occurrence int, tok theme.Tokens) {
	c.Key(roundMetricKey{id: m.ID, occurrence: occurrence})
	tone := m.effectiveTone()
	palette, hasTone := metricTonePalette(tok, tone)
	if hasTone {
		ui.Row(c).Height(22).Shrink(0).Padding(0, 7).Radius(theme.RadiusPill).
			Background(palette.Surface).Border(1, palette.Border).
			AlignItems(ui.Center).Gap(theme.SpaceMicro).
			Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.tooltip()).Children(func() {
			if icon := metricToneIcon(tone); icon != nil {
				ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
			}
			if m.Label != "" {
				metricText(c, m.Label).TextColor(palette.Text)
			}
			metricText(c, m.displayValue(true)).FontWeight(500).TextColor(palette.Text)
			if m.Known && m.Unit != "" {
				metricText(c, m.Unit).FontSize(tok.Typography.Micro).TextColor(palette.Text)
			}
			if m.Quality != "" {
				metricText(c, "· "+m.Quality).FontSize(tok.Typography.Micro).TextColor(palette.Text)
			}
		})
		return
	}
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		Role(ui.RoleGroup).Label(m.summary()).Tooltip(m.tooltip()).Children(func() {
		if m.Label != "" {
			metricText(c, m.Label).TextColor(tok.Text.Muted)
		}
		v := metricText(c, m.displayValue(true)).FontWeight(400)
		if m.Known {
			v.TextColor(tok.Text.Secondary)
		} else {
			v.TextColor(tok.Text.Muted)
		}
		if m.Known && m.Unit != "" {
			metricText(c, m.Unit).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
		}
		if m.Quality != "" {
			metricText(c, "· "+m.Quality).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
		}
	})
}

func renderRoundReadings(c *ui.Context, root ui.Element, s MetricsSnapshot, ids []string, tok theme.Tokens) {
	slotBudget := ui.Local(root, "round-slot-width", func() float32 { return 0 })
	items := selectedMetrics(s.Metrics, ids)
	slot := ui.Row(c).Basis(0).Grow(1).MinWidth(0).Height(30).Gap(roundReadingSepGap).AlignItems(ui.Center).Justify(ui.End).Clip()

	budget := *slotBudget
	if budget > 0 && (s.Outcome != "" || len(items) > 0) {
		sepW := measureRoundText(c, "·", tok.Typography.Caption, 400)
		normalJoin := roundReadingSepGap + sepW + roundReadingSepGap
		widths := make([]float32, len(items))
		keep := make([]bool, len(items))
		for i, m := range items {
			widths[i] = measureRoundMetricWidth(c, m)
		}
		outcomeW := float32(0)
		if s.Outcome != "" {
			outcomeW = measureRoundText(c, s.Outcome, tok.Typography.Caption, 500) + 1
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
			case hasKeptBefore && hasKeptAfter[i]:
				// Replacing an existing gap between prev and a following pill:
				// keep the gap to the following pill and add the join from prev.
				if prevKeptNormal && !isPill {
					add += normalJoin
				} else {
					add += roundReadingSepGap
				}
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

		slot.Children(func() {
			prevNormal := false
			hasAny := false
			if keepOutcome {
				c.Key(roundOutcomeKey{})
				metricText(c, s.Outcome).FontWeight(500).TextColor(tok.Text.Secondary)
				prevNormal = true
				hasAny = true
			}
			for i, m := range items {
				if !keep[i] {
					continue
				}
				isPill := m.effectiveTone() != MetricToneDefault
				if hasAny && prevNormal && !isPill {
					c.Key(roundSepKey{index: i})
					metricText(c, "·").TextColor(tok.Text.Muted).AccessHidden(true)
				}
				renderRoundMetricItem(c, m, i, tok)
				prevNormal = !isPill
				hasAny = true
			}
		})
	}

	svc := c.Services()
	slot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if r.W == *slotBudget {
			return
		}
		*slotBudget = r.W
		svc.Invalidate()
	})
}

type roundActionWidth struct {
	rest, current float32
	interacting   bool
	settle        time.Time
}

func (w *roundActionWidth) expanded() bool { return w.rest > 0 && w.current > w.rest+1 }

func (w *roundActionWidth) measure(p *ui.Painter, width float32, interacting bool) bool {
	if w.interacting && !interacting {
		// Let a hover or focus label finish retracting before measuring its resting width.
		w.settle = p.Now().Add(theme.DurationNormal)
	}
	w.interacting = interacting
	wasExpanded, oldRest := w.expanded(), w.rest
	w.current = width
	if width > 0 {
		switch {
		case w.rest == 0 || width < w.rest:
			w.rest = width
		case !interacting && width > w.rest:
			if delay := w.settle.Sub(p.Now()); delay > 0 {
				p.After(delay)
			} else {
				w.rest = width
			}
		}
	}
	return w.rest != oldRest || w.expanded() != wasExpanded
}

// RoundMetrics renders only a caller-confirmed ending in the matching original
// slot. Caller keys each instance by original ref and retains its snapshot.
// Readings converge cleanly without wrapping or scrolling; flagged readings
// stay prioritized in narrow widths while actions float cleanly without
// shifting or reflowing the trailing readings and detail trigger.
func RoundMetrics(c *ui.Context, o MetricsOptions) ui.Element {
	if !o.Snapshot.Terminal || o.Slot != o.Snapshot.Ref {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	key := struct {
		Kind string
		Ref  MetricsRef
	}{"round", o.Snapshot.Ref}
	root := ui.Box(c.Key(key)).Height(36).FillWidth().MinWidth(0).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	open := ui.Local(root, "metrics-open", func() bool { return false })
	actions := ui.Local(root, "round-action-width", func() roundActionWidth { return roundActionWidth{} })
	if o.Actions == nil {
		*actions = roundActionWidth{}
	}
	return root.Children(func() {
		if o.Actions != nil {
			// Built first so keyboard Tab order matches visual order (actions ->
			// details), elevated via ZIndex(2) so hover-expanding labels cover
			// readings cleanly, and clipped before the trailing Details trigger.
			endReserve := compactDetailButtonSize + theme.SpaceInline
			ui.Row(c).Absolute().Top(0).Bottom(0).Start(0).End(endReserve).ClipX().ZIndex(2).AlignItems(ui.Center).Children(func() {
				actionsRow := ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceHairline)
				if actions.expanded() {
					actionsRow.Background(tok.Surface.Canvas).Radius(tok.Radius.Control)
				}
				actionsRow.Children(o.Actions)
				_, _, over := actionsRow.PointerPosition()
				interacting := over || actionsRow.FocusWithin()
				svc := c.Services()
				actionsRow.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if actions.measure(p, r.W, interacting) {
						svc.Invalidate()
					}
				})
			})
		}
		// Base row owns stable readings and detail geometry so expanding
		// hover actions on the leading edge never shift or drop readings.
		base := ui.Row(c).Fill().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center)
		base.Children(func() {
			if o.Actions != nil && actions.rest > 0 {
				ui.Box(c).Width(actions.rest).Height(1).Shrink(0).AccessHidden(true)
			}
			ids := o.IDs
			if ids == nil {
				ids = []string{MetricIDModel, MetricIDThinking, MetricIDElapsed, MetricIDTotal, MetricIDSpeed, MetricIDHit}
			}
			renderRoundReadings(c, root, o.Snapshot, ids, tok)
			alertTone := snapshotAlertTone(o.Snapshot.Metrics)
			b := metricsRoundDetailButton(c, open, alertTone, false)
			metricDetails(c, b, open, o, "round")
		})
	})
}
