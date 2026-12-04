package working

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricProvenance(m Metric, includeDetail bool) string {
	var parts []string
	candidates := []string{m.Source, m.Observed, m.Coverage}
	if includeDetail {
		candidates = append([]string{m.Detail}, candidates...)
	}
	if m.Known && m.AlertNote != "" && m.effectiveTone() == MetricToneDefault {
		candidates = append([]string{m.AlertNote}, candidates...)
	}
	for _, part := range candidates {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

type metricDetailGroup struct {
	title string
	items []descriptions.DescriptionItem
}

func parseMetricPercent(m Metric) (float32, bool) {
	if !m.Known {
		return 0, false
	}
	for _, raw := range []string{m.Value, m.Compact} {
		s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
		if s == "" {
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100 {
			continue
		}
		return float32(v), true
	}
	return 0, false
}

func renderMetricAlertCallout(c *ui.Context, note string, palette theme.Tone) {
	tok := theme.TokensOf(c)
	if note == "" {
		return
	}
	bar := ui.Column(c).FillWidth().MinWidth(0).Padding(5, 8).Radius(tok.Radius.Control).Background(palette.Surface)
	if c.Direction() == ui.RightToLeft {
		bar.BorderWidth(0, 2, 0, 0).BorderColor(palette.Mark)
	} else {
		bar.BorderWidth(0, 0, 0, 2).BorderColor(palette.Mark)
	}
	bar.Children(func() {
		ui.Text(c, note).MinWidth(0).FontSize(tok.Typography.Caption).LineHeight(1.45).TextColor(palette.Text).Selectable()
	})
}

func groupMetricDetails(c *ui.Context, tok theme.Tokens, metrics []Metric) []metricDetailGroup {
	labelSize := tok.Typography.Label
	var groups []metricDetailGroup
	index := make(map[string]int, len(metrics))
	for _, m := range metrics {
		tone, hasTone := metricTonePalette(tok, m.effectiveTone())
		note := m.diagnosticNote()
		includeDetail := !(hasTone && m.AlertNote == "" && note != "")
		detail := metricProvenance(m, includeDetail)
		if m.Quality != "" {
			if detail != "" {
				detail = m.Quality + " · " + detail
			} else {
				detail = m.Quality
			}
		}
		item := descriptions.DescriptionItem{ID: m.ID, Label: m.Label, Value: m.value(false), Detail: detail}
		if hasTone {
			metric := m
			palette := tone
			callout := note
			item.Content = func() {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Justify(ui.End).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
						if icon := metricToneIcon(metric.effectiveTone()); icon != nil {
							ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
						}
						ui.Text(c, metric.value(false)).FontSize(labelSize).LineHeight(1.5).FontWeight(600).FontFeatures("tnum").TextColor(palette.Text).Selectable()
					})
					renderMetricAlertCallout(c, callout, palette)
				})
			}
		}
		gIdx, ok := index[m.Group]
		if !ok {
			gIdx = len(groups)
			index[m.Group] = gIdx
			groups = append(groups, metricDetailGroup{title: m.Group})
		}
		groups[gIdx].items = append(groups[gIdx].items, item)
	}
	return groups
}

func renderStructuredMetricRow(c *ui.Context, m Metric, tok theme.Tokens, indent bool) {
	c.Key("row-" + m.ID)
	palette, hasTone := metricTonePalette(tok, m.effectiveTone())
	labelColor := tok.Text.Secondary
	valueColor := tok.Text.Primary
	if indent {
		labelColor = tok.Text.Muted
		valueColor = tok.Text.Secondary
	}
	if !m.Known {
		valueColor = tok.Text.Muted
	} else if hasTone {
		valueColor = palette.Text
	}
	note := m.diagnosticNote()
	includeDetail := !(hasTone && m.AlertNote == "" && note != "")
	sub := metricProvenance(m, includeDetail)
	if m.Quality != "" {
		if sub != "" {
			sub = m.Quality + " · " + sub
		} else {
			sub = m.Quality
		}
	}
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro)
	col.Children(func() {
		row := ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(theme.SpaceControl)
		if indent {
			row.PaddingStart(12)
		}
		row.Children(func() {
			ui.Text(c, m.Label).FontSize(tok.Typography.Caption).TextColor(labelColor).SingleLine().Selectable()
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				if hasTone {
					if icon := metricToneIcon(m.effectiveTone()); icon != nil {
						ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
					}
				}
				v := ui.Text(c, m.value(false)).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(valueColor).SingleLine().Selectable()
				if hasTone {
					v.FontWeight(600)
				}
			})
		})
		if sub != "" {
			subEl := ui.Text(c, sub).MinWidth(0).FontSize(tok.Typography.Micro).LineHeight(1.4).TextColor(tok.Text.Muted).Selectable()
			if indent {
				subEl.PaddingStart(12)
			}
		}
		if hasTone {
			renderMetricAlertCallout(c, note, palette)
		}
	})
}

func renderStructuredMetricDetails(c *ui.Context, open, basisOpen *bool, o MetricsOptions, location string, details []Metric, tok theme.Tokens) {
	s := o.Snapshot
	sep := tok.Border.Hairline
	lookup := metricLookup{metrics: details}
	consumed := make(map[string]bool, len(details))

	// 1. Header: round title + model/thinking subtitle on left, outcome + close button on right.
	var subtitleParts []string
	for _, id := range []string{MetricIDModel, MetricIDThinking} {
		if m := lookup.find(id); m != nil && m.Known && m.Value != "" {
			subtitleParts = append(subtitleParts, m.Value)
			consumed[id] = true
		}
	}
	ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
			ui.Text(c, i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
			if len(subtitleParts) > 0 {
				ui.Text(c, strings.Join(subtitleParts, " · ")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Selectable()
			}
		})
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			if s.Outcome != "" {
				ui.Text(c, s.Outcome).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			}
			c.Key("metrics-close")
			closeLabel := i18n.Text(c, "metricsClose", nil)
			cb := button.StyleButton(c, ui.Button(c, ""), button.Style{
				Size: button.Small, Variant: button.Quiet, IconOnly: true,
			}).Size(22, 22).MinHeight(22).Padding(0).Label(closeLabel).Tooltip(closeLabel)
			fg := tok.Text.Muted
			if cb.Hovered() || cb.Pressed() {
				fg = tok.Text.Primary
			}
			cb.Children(func() {
				ui.Icon(c, icons.X()).Size(13, 13).TextColor(fg).AccessHidden(true)
			}).OnClick(func() { *open = false })
		})
	})

	// 2. Hero KPI trio: total / elapsed / speed.
	var heroes []Metric
	for _, id := range []string{MetricIDTotal, MetricIDElapsed, MetricIDSpeed} {
		if m := lookup.find(id); m != nil {
			heroes = append(heroes, *m)
			consumed[id] = true
		}
	}
	if len(heroes) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Padding(10, 0).BorderWidth(1, 0, 1, 0).BorderColor(sep).Gap(theme.SpaceInline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Start).Children(func() {
				for _, m := range heroes {
					c.Key("hero-" + m.ID)
					palette, hasTone := metricTonePalette(tok, m.effectiveTone())
					valColor := tok.Text.Primary
					switch {
					case !m.Known:
						valColor = tok.Text.Muted
					case hasTone:
						valColor = palette.Text
					case m.ID == MetricIDSpeed:
						valColor = tok.Accent.Brand.Text
					}
					ui.Column(c).Basis(0).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
						ui.Text(c, m.Label).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
						ui.Text(c, m.displayValue(false)).FontSize(tok.Typography.Section).FontWeight(600).FontFeatures("tnum").TextColor(valColor).SingleLine().Selectable()
						sub := ""
						if m.Known && m.Unit != "" {
							sub = m.Unit
						}
						if m.Quality != "" {
							if sub != "" {
								sub += " · " + m.Quality
							} else {
								sub = m.Quality
							}
						}
						if sub != "" {
							ui.Text(c, sub).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
						}
					})
				}
			})
			for _, m := range heroes {
				if palette, hasTone := metricTonePalette(tok, m.effectiveTone()); hasTone {
					if note := m.diagnosticNote(); note != "" {
						c.Key("hero-note-" + m.ID)
						renderMetricAlertCallout(c, note, palette)
					}
				}
			}
		})
	}

	// 3. Token breakdown with parent/child hierarchy.
	tokenOrder := []struct {
		id     string
		indent bool
	}{
		{MetricIDInput, false},
		{MetricIDRead, true},
		{MetricIDWrite, true},
		{MetricIDOutput, false},
		{MetricIDReasoning, true},
	}
	var tokenRows []struct {
		metric Metric
		indent bool
	}
	for _, spec := range tokenOrder {
		if m := lookup.find(spec.id); m != nil {
			tokenRows = append(tokenRows, struct {
				metric Metric
				indent bool
			}{*m, spec.indent})
			consumed[spec.id] = true
		}
	}
	if len(tokenRows) > 0 {
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
			ui.Text(c, i18n.Text(c, "metricsTokenBreakdown", nil)).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Text.Muted)
			for _, tr := range tokenRows {
				renderStructuredMetricRow(c, tr.metric, tok, tr.indent)
			}
		})
	}

	// 4. Cache hit bar with semantic emphasis and diagnostic callout.
	if hit := lookup.find(MetricIDHit); hit != nil {
		consumed[MetricIDHit] = true
		palette, hasTone := metricTonePalette(tok, hit.effectiveTone())
		valColor := tok.Text.Primary
		barColor := tok.Accent.Brand.Mark
		if !hit.Known {
			valColor = tok.Text.Muted
		} else if hasTone {
			valColor = palette.Text
			barColor = palette.Mark
		}
		pct, hasPct := parseMetricPercent(*hit)
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(theme.SpaceInline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, hit.Label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).SingleLine().Selectable()
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					if hasTone {
						if icon := metricToneIcon(hit.effectiveTone()); icon != nil {
							ui.Icon(c, icon).Size(12, 12).TextColor(palette.Mark).AccessHidden(true)
						}
					}
					ui.Text(c, hit.value(false)).FontSize(tok.Typography.Caption).FontWeight(600).FontFeatures("tnum").TextColor(valColor).SingleLine().Selectable()
				})
			})
			if hasPct {
				ui.Box(c).FillWidth().Height(3).Radius(theme.RadiusPill).Background(sep).Clip().AccessHidden(true).Children(func() {
					if pct > 0 {
						ui.Box(c).Height(3).WidthPercent(pct).Radius(theme.RadiusPill).Background(barColor)
					}
				})
			}
			if hasTone {
				renderMetricAlertCallout(c, hit.diagnosticNote(), palette)
			}
		})
	}

	// 5. Remaining metrics not already placed above.
	var rest []Metric
	for _, m := range details {
		if !consumed[m.ID] {
			rest = append(rest, m)
		}
	}
	if len(rest) > 0 || s.RequestCount != "" || s.SpeedBasis != "" {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(theme.SpaceInline).Children(func() {
			for _, m := range rest {
				renderStructuredMetricRow(c, m, tok, false)
			}
			if s.RequestCount != "" {
				ui.Text(c, i18n.Text(c, "metricsRequests", map[string]any{"count": s.RequestCount})).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Selectable()
			}
			if s.SpeedBasis != "" {
				ui.Collapsible(c, i18n.Text(c, "metricsSpeedBasis", nil), basisOpen, func() {
					ui.Text(c, s.SpeedBasis).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Selectable()
				})
			}
		})
	}

	// 6. Concise provenance metadata (Source / Observed).
	if s.Source != "" || s.Observed != "" {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Gap(theme.SpaceMicro).Children(func() {
			if s.Source != "" {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, i18n.Text(c, "metricsSource", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
					ui.Text(c, s.Source).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine().Selectable()
				})
			}
			if s.Observed != "" {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, i18n.Text(c, "metricsObserved", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
					ui.Text(c, s.Observed).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Selectable()
				})
			}
		})
	}

	// 7. Optional settings footer.
	if o.Settings != nil {
		ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Justify(ui.End).Children(func() {
			c.Key("metrics-settings")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
		})
	}
}

func metricDetails(c *ui.Context, anchor ui.Element, open *bool, o MetricsOptions, location string) {
	if *open && (c.WindowHidden() || anchor.IsDisabled() || !anchor.InView()) {
		*open = false
	}
	basisOpen := ui.Local(anchor, "speed-open", func() bool { return false })
	content := func() {
		s := o.Snapshot
		tok := theme.TokensOf(c)
		details := s.Metrics
		if o.DetailIDs != nil {
			details = selectedMetrics(details, o.DetailIDs)
		}
		if o.DetailIDs == nil && location == "round" {
			renderStructuredMetricDetails(c, open, basisOpen, o, location, details, tok)
			return
		}
		title := i18n.Text(c, "metricsRound", map[string]any{"round": s.Ref.Round})
		if s.Outcome != "" {
			title = i18n.Text(c, "metricsRoundOutcome", map[string]any{"round": s.Ref.Round, "outcome": s.Outcome})
		}
		sep := tok.Border.Hairline
		ui.Column(c).FillWidth().Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(sep).Children(func() {
			ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600)
		})
		groups := groupMetricDetails(c, tok, details)
		showGroupChrome := len(groups) > 1 || (len(groups) == 1 && groups[0].title != "")
		for i, g := range groups {
			c.Key(struct {
				I     int
				Title string
			}{i, g.title})
			sec := ui.Column(c).FillWidth().Gap(2)
			if showGroupChrome && i > 0 {
				sec.Padding(6, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep)
			}
			sec.Children(func() {
				if showGroupChrome && g.title != "" {
					ui.Text(c, g.title).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Text.Muted).Padding(2, 0, 2, 0)
				}
				listLabel := title
				if g.title != "" {
					listLabel = g.title
				}
				descriptions.Descriptions(c, descriptions.Options{Label: listLabel, Items: g.items, Compact: true, ValueEnd: true, LabelWidth: 104})
			})
		}
		if s.RequestCount != "" || s.SpeedBasis != "" {
			ui.Column(c).FillWidth().Gap(theme.SpaceInline).Children(func() {
				if s.RequestCount != "" {
					ui.Text(c, i18n.Text(c, "metricsRequests", map[string]any{"count": s.RequestCount})).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Selectable()
				}
				if s.SpeedBasis != "" {
					ui.Collapsible(c, i18n.Text(c, "metricsSpeedBasis", nil), basisOpen, func() {
						ui.Text(c, s.SpeedBasis).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Selectable()
					})
				}
			})
		}
		if o.Settings != nil {
			ui.Row(c).FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(sep).Justify(ui.End).Children(func() {
				c.Key("metrics-settings")
				button.StyleButton(c, ui.Button(c, i18n.Text(c, "metricsSettings", nil)), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { o.Settings(s.Ref, location) })
			})
		}
	}
	surface.Popover(c, anchor, open, func() {
		// The native overlay scrollbar sits inside the scroll viewport.
		gutter := max(theme.SpaceControl, c.Theme().ScrollbarWidth+theme.SpaceInline)
		ui.Column(c).FillWidth().MinWidth(0).PaddingEnd(gutter).Gap(theme.SpaceControl).Children(content)
	})
}

func detailButtonFont(c *ui.Context, typography theme.TypographyTokens) ui.Font {
	return ui.Font{Family: typography.UIFont, Size: typography.Caption, Weight: 400, Lang: c.Locale()}
}

func metricsDetailButtonWidth(c *ui.Context, label string, font ui.Font) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: label, Font: font.Family, Size: font.Size, Weight: font.Weight, Lang: font.Lang})
	return max(float32(52), float32(math.Ceil(float64(w)))+14)
}

func metricsDetailButton(c *ui.Context, open *bool, compact bool, width float32, reduceMotion bool) ui.Element {
	tok := theme.TokensOf(c)
	label := i18n.Text(c, "metricsDetails", nil)
	c.Key("metrics-detail")
	if compact {
		b := button.StyleButton(c, ui.Button(c, ""), button.Style{
			Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: reduceMotion,
		}).Size(compactDetailButtonSize, compactDetailButtonSize).MinHeight(compactDetailButtonSize).
			Padding(0).Label(label).Tooltip(label)
		fg := tok.Text.Muted
		if b.Hovered() || b.Pressed() || *open {
			fg = tok.Text.Primary
		}
		b.Children(func() {
			ui.Icon(c, icons.Info()).Size(13, 13).TextColor(fg).AccessHidden(true)
		})
		return b.OnClick(func() { *open = !*open })
	}
	if width <= 0 {
		width = metricsDetailButtonWidth(c, label, detailButtonFont(c, tok.Typography))
	}
	b := button.StyleButton(c, ui.Button(c, label), button.Style{
		Size: button.Small, Variant: button.Quiet, ReduceMotion: reduceMotion,
	}).Width(width).Shrink(0).Padding(0, 6).FontSize(tok.Typography.Caption).FontWeight(400)
	if b.Hovered() || b.Pressed() || *open {
		b.TextColor(tok.Text.Primary)
	} else {
		b.TextColor(tok.Text.Muted)
	}
	return b.OnClick(func() { *open = !*open })
}

const workingMinFullDetailStatusWidth float32 = 120
