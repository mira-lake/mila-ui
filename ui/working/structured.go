package working

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func metricCallout(read func() Metric) {
	c := ui.Current()
	ui.Show(func() bool { m := read(); return m.effectiveTone() != MetricToneDefault && m.diagnosticNote() != "" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 8), theme.Style(func(t *theme.Tokens) s.Attr {
			p, _ := metricTonePalette(t, read().effectiveTone())
			border := s.BorderWidth(0, 0, 0, 2)
			if c.Direction() == ui.RightToLeft {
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

func detailRow(read func() Metric, indent bool) {
	hit := ui.Untrack(read).ID == MetricIDHit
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
		} else {
			sub := ui.NewMemo(func() string {
				return metricDetailSubtext(read())
			})
			ui.Show(func() bool { return sub.Get() != "" }, func() {
				text := ui.Text(sub).Style(s.MinWidth(0), s.LineHeight(1.4), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) })).Selectable()
				if indent {
					text.Style(s.PaddingStart(12))
				}
			})
		}
		metricCallout(read)
	})
}

func heroMetric(read func() Metric) {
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
		sub := ui.NewMemo(func() string {
			m := read()
			if !m.Known || m.Unit == "" {
				return m.Quality
			}
			if m.Quality == "" {
				return m.Unit
			}
			return m.Unit + " · " + m.Quality
		})
		ui.Show(func() bool { return sub.Get() != "" }, func() { ui.Text(sub).Style(micro) })
	})
}

type detailSections struct {
	subtitle                  string
	heroes, tokens, hit, rest []Metric
}

func splitDetails(metrics []Metric) detailSections {
	var result detailSections
	lookup := metricLookup{metrics: metrics}
	used := make(map[string]bool, len(metrics))
	var subtitle []string
	for _, id := range []string{MetricIDModel, MetricIDThinking} {
		if m := lookup.find(id); m != nil && m.Known && m.Value != "" {
			subtitle = append(subtitle, m.Value)
			used[id] = true
		}
	}
	result.subtitle = strings.Join(subtitle, " · ")
	take := func(ids ...string) []Metric {
		var out []Metric
		for _, id := range ids {
			if m := lookup.find(id); m != nil {
				out = append(out, *m)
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
			result.rest = append(result.rest, m)
		}
	}
	return result
}

func structuredDetails(opts ui.Reader[MetricsOptions], locale string, open, basisOpen *ui.Signal[bool]) {
	sections := ui.NewMemoFunc(func() detailSections { return splitDetails(opts.Get().Snapshot.Metrics) }, nil)
	muted := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) })
	micro := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) })
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Start), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			ui.Text(i18n.TextFor(locale, "metricsRound", map[string]any{"round": opts.Peek().Snapshot.Ref.Round})).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Body), s.TextColor(t.Text.Primary)) }))
			ui.Show(func() bool { return sections.Get().subtitle != "" }, func() {
				ui.Text(func() string { return sections.Get().subtitle }).Style(muted).Selectable()
			})
		})
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Show(func() bool { return opts.Get().Snapshot.Outcome != "" }, func() {
				ui.Text(func() string { return opts.Get().Snapshot.Outcome }).Style(muted, s.SingleLine(true))
			})
			closeButton := button.IconButton(i18n.TextFor(locale, "metricsClose", nil), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).
				Style(s.Size(22), s.MinHeight(22), muted, theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Hover(s.TextColor(t.Text.Primary)), s.Pressed(s.TextColor(t.Text.Primary)))
				}))
			detailAction(closeButton, func() { open.Set(false) })
		})
	})
	key := func(m Metric) string { return m.ID }
	heroes := func() []Metric { return sections.Get().heroes }
	ui.Show(func() bool { return len(heroes()) != 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 0), s.BorderWidth(1, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Start)).Children(func() {
				ui.ForStore(heroes, key, func(m *ui.Store[Metric]) { heroMetric(m.Get) })
			})
			ui.ForStore(heroes, key, func(m *ui.Store[Metric]) { metricCallout(m.Get) })
		})
	})
	ui.Show(func() bool { return len(sections.Get().tokens) != 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
			ui.Text(i18n.TextFor(locale, "metricsTokenBreakdown", nil)).Style(micro, s.FontWeight(500))
			ui.ForStore(func() []Metric { return sections.Get().tokens }, key, func(m *ui.Store[Metric]) {
				id := m.Peek().ID
				detailRow(m.Get, id == MetricIDRead || id == MetricIDWrite || id == MetricIDReasoning)
			})
		})
	})
	render := func(m *ui.Store[Metric]) { detailRow(m.Get, false) }
	ui.ForStore(func() []Metric { return sections.Get().hit }, key, render)
	ui.Show(func() bool {
		snap := opts.Get().Snapshot
		return len(sections.Get().rest) > 0 || snap.RequestCount != "" || snap.SpeedBasis != ""
	}, func() {
		ui.Column().Style(detailDivider(), s.Gap(theme.SpaceInline)).Children(func() {
			ui.ForStore(func() []Metric { return sections.Get().rest }, key, render)
			basisMetadata(opts, locale, basisOpen)
		})
	})
	ui.Show(func() bool { snap := opts.Get().Snapshot; return snap.Source != "" || snap.Observed != "" }, func() {
		ui.Column().Style(detailDivider(), s.Gap(theme.SpaceMicro)).Children(func() {
			field := func(name string, read func() string) {
				ui.Show(func() bool { return read() != "" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
						ui.Text(i18n.TextFor(locale, name, nil)).Style(micro, s.SingleLine(true))
						v := ui.Text(read).Style(micro, s.SingleLine(true)).Selectable()
						if name == "metricsObserved" {
							v.Style(s.FontFeatures("tnum"))
						}
					})
				})
			}
			field("metricsSource", func() string { return opts.Get().Snapshot.Source })
			field("metricsObserved", func() string { return opts.Get().Snapshot.Observed })
		})
	})
}
