package working

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricCallout(read func() Metric, rtl ui.Reader[bool]) {
	ui.Show(func() bool { m := read(); return m.effectiveTone() != MetricToneDefault && m.diagnosticNote() != "" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 8), theme.Style(func(t *theme.Tokens) s.Attr {
			p, _ := metricTonePalette(t, read().effectiveTone())
			border := s.BorderWidth(0, 0, 0, 2)
			if rtl.Get() {
				border = s.BorderWidth(0, 2, 0, 0)
			}
			return s.Of(s.Radius(t.Radius.Control), s.Background(p.Surface), s.BorderColor(p.Mark), border)
		})).Children(func() {
			ui.Text(func() string { return read().diagnosticNote() }).Style(s.MinWidth(0), s.LineHeight(1.45), theme.Style(func(t *theme.Tokens) s.Attr {
				p, _ := metricTonePalette(t, read().effectiveTone())
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(p.Text))
			})).Selectable()
		})
	})
}

func detailValue(read func() Metric, indent, grouped bool) {
	row := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	if grouped {
		row.Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.End))
	}
	row.Children(func() {
		ui.Show(func() bool { return read().isAlert() }, func() {
			ui.Icon(func() *ui.SVG { return metricToneIcon(read().effectiveTone()) }).Style(s.Size(12), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color {
				p, _ := metricTonePalette(t, read().effectiveTone())
				return p.Mark
			}))).AccessHidden(true)
		})
		v := ui.Text(func() string { return read().value(false) }).Style(s.FontFeatures("tnum"), theme.Style(func(t *theme.Tokens) s.Attr {
			m := read()
			ink := t.Text.Primary
			if indent {
				ink = t.Text.Secondary
			}
			weight := s.Weight(400)
			if m.ID == MetricIDHit || grouped {
				weight = 600
			}
			if p, ok := metricTonePalette(t, m.effectiveTone()); ok {
				ink = p.Text
				weight = 600
			} else if !m.Known {
				ink = t.Text.Muted
			}
			size := t.Typography.Caption
			if grouped {
				size = t.Typography.Label
			}
			return s.Of(s.FontSize(size), s.FontWeight(weight), s.TextColor(ink))
		})).Selectable()
		if grouped {
			v.Style(s.LineHeight(1.5))
		} else {
			v.Style(s.SingleLine(true))
		}
	})
}

func detailRow(read func() Metric, indent bool, rtl ui.Reader[bool]) {
	hit := readers.UntrackValue(read).ID == MetricIDHit
	col := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro))
	if hit {
		col.Style(detailDivider(), s.Gap(theme.SpaceInline))
	}
	col.Children(func() {
		row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(theme.SpaceControl))
		if indent {
			row.Style(s.PaddingStart(12))
		}
		row.Children(func() {
			ui.Text(func() string { return read().Label }).Style(s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
				ink := t.Text.Secondary
				if indent {
					ink = t.Text.Muted
				}
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink))
			})).Selectable()
			detailValue(read, indent, false)
		})
		if hit {
			ui.Show(func() bool { _, ok := parseMetricPercent(read()); return ok }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(3), s.Radius(theme.RadiusPill), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })), s.Overflow(s.Clip)).AccessHidden(true).Children(func() {
					ui.Box().Style(s.Height(3), s.Width(func() s.Length { p, _ := parseMetricPercent(read()); return s.Percent(p) }), s.Radius(theme.RadiusPill), s.Background(theme.Color(func(t *theme.Tokens) s.Color {
						if p, ok := metricTonePalette(t, read().effectiveTone()); ok {
							return p.Mark
						}
						return t.Accent.Brand.Mark
					})))
				})
			})
		}
		detailNotes(read, indent)
		metricCallout(read, rtl)
	})
}

func detailNotes(read func() Metric, indent bool) {
	sub := ui.NewMemo(func() string { return metricDetailSubtext(read()) })
	ui.Show(func() bool { return sub.Get() != "" }, func() {
		text := ui.Text(sub).Style(s.MinWidth(0), s.LineHeight(1.4), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) })).Selectable()
		if indent {
			text.Style(s.PaddingStart(12))
		}
	})
}

func heroMetric(read func() Metric, rtl ui.Reader[bool]) {
	micro := theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted), s.SingleLine(true))
	})
	ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		ui.Text(func() string { return read().Label }).Style(micro)
		ui.Text(func() string { return read().displayValue(false) }).Style(s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), theme.Style(func(t *theme.Tokens) s.Attr {
			m := read()
			ink := t.Text.Primary
			if p, ok := metricTonePalette(t, m.effectiveTone()); ok {
				ink = p.Text
			} else if !m.Known {
				ink = t.Text.Muted
			} else if m.ID == MetricIDSpeed {
				ink = t.Accent.Brand.Text
			}
			return s.Of(s.FontSize(t.Typography.Section), s.TextColor(ink))
		})).Selectable()
		ui.Show(func() bool { m := read(); return m.Known && m.Unit != "" }, func() { ui.Text(func() string { return read().Unit }).Style(micro) })
		detailNotes(read, false)
		metricCallout(read, rtl)
	})
}

type detailSections struct {
	subtitle                  string
	heroes, tokens, hit, rest []string
	metrics                   []Metric
	byID                      map[string]int
}

func splitDetails(metrics []Metric) *detailSections {
	result := &detailSections{metrics: metrics, byID: make(map[string]int, len(metrics))}
	for i, m := range metrics {
		result.byID[m.ID] = i
	}
	used := make(map[string]bool)
	var subtitle []string
	for _, id := range []string{MetricIDModel, MetricIDThinking} {
		if i, ok := result.byID[id]; ok && metrics[i].Known && metrics[i].Value != "" {
			m := metrics[i]
			if m.Unit != "" || m.effectiveTone() != MetricToneDefault || metricDetailSubtext(m) != "" {
				continue
			}
			subtitle = append(subtitle, m.Value)
			used[id] = true
		}
	}
	result.subtitle = strings.Join(subtitle, " · ")
	take := func(ids ...string) []string {
		var out []string
		for _, id := range ids {
			if _, ok := result.byID[id]; ok {
				out = append(out, id)
				used[id] = true
			}
		}
		return out
	}
	result.heroes = take(MetricIDTotal, MetricIDElapsed, MetricIDSpeed)
	result.tokens = take(MetricIDInput, MetricIDRead, MetricIDWrite, MetricIDOutput, MetricIDReasoning)
	result.hit = take(MetricIDHit)
	for _, m := range metrics {
		if !used[m.ID] {
			result.rest = append(result.rest, m.ID)
		}
	}
	return result
}

func structuredDetails(src metricsSource, locale string, open, basisOpen *ui.Signal[bool], rtl ui.Reader[bool]) {
	readMetrics := detailMetrics(src)
	sections := ui.NewMemo(func() *detailSections { return splitDetails(readMetrics()) })
	muted := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) })
	micro := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) })
	heading := ui.NewMemo(func() string {
		return roundHeading(locale, src.snapshot().Ref.Round, "")
	})
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Start), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Text(heading).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Body), s.TextColor(t.Text.Primary)) }))
			ui.Show(func() bool { return sections.Get().subtitle != "" }, func() {
				ui.Text(func() string { return sections.Get().subtitle }).Style(muted).Selectable()
			})
		})
		ui.Row().Style(s.MinWidth(22), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Show(func() bool { return src.snapshot().Outcome != "" }, func() {
				outcome := func() string { return src.snapshot().Outcome }
				ui.Text(outcome).Style(muted, s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…")).Tooltip(outcome)
			})
			closeButton := button.IconButton(i18n.TextFor(locale, "metricsClose", nil), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).
				Style(s.NoShrink(true), s.Size(22), s.MinHeight(22), muted, theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Hover(s.TextColor(t.Text.Primary)), s.Pressed(s.TextColor(t.Text.Primary)))
				}))
			detailAction(closeButton, nil, func() { open.Set(false) })
		})
	})
	forMetrics := func(ids func() []string, render func(func() Metric)) {
		mount.ForStrings(ids, func(id string) {
			item := observeMetric(func() Metric {
				s := sections.Get()
				if i, ok := s.byID[id]; ok {
					return s.metrics[i]
				}
				return Metric{}
			})
			render(item)
		})
	}
	heroes := func() []string { return sections.Get().heroes }
	ui.Show(func() bool { return len(heroes()) != 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 0), s.BorderWidth(1, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Start)).Children(func() {
				forMetrics(heroes, func(read func() Metric) { heroMetric(read, rtl) })
			})
		})
	})
	ui.Show(func() bool { return len(sections.Get().tokens) != 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Text(i18n.TextFor(locale, "metricsTokenBreakdown", nil)).Style(micro, s.FontWeight(500))
			forMetrics(func() []string { return sections.Get().tokens }, func(read func() Metric) {
				id := readers.UntrackValue(read).ID
				detailRow(read, id == MetricIDRead || id == MetricIDWrite || id == MetricIDReasoning, rtl)
			})
		})
	})
	render := func(read func() Metric) { detailRow(read, false, rtl) }
	forMetrics(func() []string { return sections.Get().hit }, render)
	ui.Show(func() bool {
		snap := src.snapshot()
		return len(sections.Get().rest) > 0 || snap.RequestCount != "" || snap.SpeedBasis != ""
	}, func() {
		ui.Column().Style(detailDivider(), s.Gap(theme.SpaceInline)).Children(func() {
			forMetrics(func() []string { return sections.Get().rest }, render)
			basisMetadata(src, locale, basisOpen)
		})
	})
}

func snapshotMetadata(src metricsSource, locale string) {
	micro := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) })
	ui.Show(func() bool {
		snap := src.snapshot()
		return snap.Source != "" || snap.Observed != "" || snap.Coverage != ""
	}, func() {
		ui.Column().Style(detailDivider(), s.Gap(theme.SpaceMicro)).Children(func() {
			field := func(name string, read func() string) {
				ui.Show(func() bool { return read() != "" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
						ui.Text(i18n.TextFor(locale, name, nil)).Style(micro, s.SingleLine(true))
						v := ui.Text(read).Style(micro, s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(read).Selectable()
						if name == "metricsObserved" {
							v.Style(s.FontFeatures("tnum"))
						}
					})
				})
			}
			field("metricsSource", func() string { return src.snapshot().Source })
			field("metricsObserved", func() string { return src.snapshot().Observed })
			coverage := func() string { return src.snapshot().Coverage }
			ui.Show(func() bool { return coverage() != "" }, func() { ui.Text(coverage).Style(micro, s.MinWidth(0)).Selectable() })
		})
	})
}
