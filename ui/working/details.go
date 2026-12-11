package working

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	title   string
	metrics []Metric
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

func metricDetailSubtext(m Metric) string {
	includeDetail := !(m.effectiveTone() != MetricToneDefault && m.AlertNote == "" && m.diagnosticNote() != "")
	sub := metricProvenance(m, includeDetail)
	if m.Quality != "" {
		if sub != "" {
			sub = m.Quality + " · " + sub
		} else {
			sub = m.Quality
		}
	}
	return sub
}

const (
	metricsDetailPopoverMaxHeight   float32 = 420
	workingMinFullDetailStatusWidth float32 = 120
)

func detailInk(open *ui.Signal[bool], alert ui.Reader[MetricTone]) s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr {
		ink, selected := t.Text.Muted, t.Text.Primary
		if alert != nil {
			if tone, ok := metricTonePalette(t, alert.Get()); ok {
				ink, selected = tone.Mark, tone.Text
			}
		}
		if open.Get() {
			ink = selected
		}
		return s.Of(s.TextColor(ink), s.Hover(s.TextColor(selected)), s.Pressed(s.TextColor(selected)))
	})
}

func metricsDetailButtonWidth(c *ui.Context, label string, font theme.TypographyTokens) float32 {
	w := c.ShapeText(label, s.Of(s.Font(font.UIFont), s.FontSize(font.Caption), s.FontWeight(400)), 0).Width
	return max(float32(52), float32(math.Ceil(float64(w)))+14)
}

func metricsDetailButton(open *ui.Signal[bool], label *ui.Memo[string], fit *ui.Memo[barFit], reduce func() bool) ui.Element {
	return button.Button(label, button.Options{
		Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotionFunc: reduce},
		Content: func() {
			ui.Icon(icons.Info()).Style(s.Size(14)).AccessHidden(true).Hidden(func() bool { return !fit.Get().compact })
			ui.Text(label).Style(s.SingleLine(true), s.MinWidth(0)).Hidden(func() bool { return fit.Get().compact })
		},
	}).Style(detailInk(open, nil), s.NoShrink(true), theme.Style(func(t *theme.Tokens) s.Attr {
		f := fit.Get()
		if f.compact {
			return s.Of(s.Size(compactDetailButtonSize), s.MinHeight(compactDetailButtonSize), s.Padding(0))
		}
		return s.Of(s.Width(f.detailWidth), s.Padding(0, 6), s.FontSize(t.Typography.Caption), s.FontWeight(400))
	})).Tooltip(func() string {
		if fit.Get().compact {
			return label.Get()
		}
		return ""
	})
}

// A secondary press can transfer capture to this button while the primary
// button is still down elsewhere. Accept only a matching primary release.
func detailAction(b ui.Element, action func()) {
	var primary, blocked bool
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			primary, blocked = ev.Button == 0, false
		case ui.InputPointerUp:
			if ev.Button == 0 {
				blocked = ev.Canceled || !primary
			}
			primary = false
		case ui.InputKeyDown:
			blocked = false
		}
	}).OnClick(func() {
		if blocked {
			blocked = false
			return
		}
		action()
	})
}

func metricDetails(anchor ui.Element, open *ui.Signal[bool], opts ui.Reader[MetricsOptions], location string) {
	c := ui.Current()
	// A disabled ancestor may change during dispatch, before another paint.
	// Its zero-size child has a singular native pose only while disabled.
	var probe ui.Element
	anchor.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(0),
			s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	enabled := func() bool { _, _, ok := probe.WindowToLocal(0, 0); return ok }
	available := overlay.WatchAnchor(anchor, open, nil)
	ref := opts.Peek().Snapshot.Ref
	current := func() bool {
		o := opts.Peek()
		return enabled() && o.Slot == ref && o.Snapshot.Ref == ref && (location != "round" || o.Snapshot.Terminal)
	}
	detailAction(anchor, func() {
		if current() {
			open.Set(!open.Peek())
		}
	})
	basisOpen := ui.NewSignal(false)
	ui.Show(open, func() {
		surface.PopoverWith(anchor, open, surface.PopoverOptions{MaxHeight: metricsDetailPopoverMaxHeight}, func() {
			// Leave room for the native overlay scrollbar.
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingEnd(func() float32 {
				return max(theme.SpaceControl, c.Theme().ScrollbarWidth+theme.SpaceInline)
			}), s.Gap(theme.SpaceControl)).Children(func() {
				ui.DynamicOn(func() string { return i18n.ResolveLocaleIn(c) }, func(locale string) {
					ui.Show(func() bool { return location == "round" && opts.Get().DetailIDs == nil }, func() {
						structuredDetails(opts, locale, open, basisOpen)
					}, func() {
						groupedDetails(opts, locale, basisOpen)
					})
					ui.Show(func() bool { return opts.Get().OnSettings != nil }, func() {
						ui.Row().Style(detailDivider(), s.Justify(s.End)).Children(func() {
							b := button.Button(i18n.TextFor(locale, "metricsSettings", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
							detailAction(b, func() {
								if !open.Peek() || !current() || !available() {
									return
								}
								if fn := opts.Peek().OnSettings; fn != nil {
									fn(ref, location)
								}
							})
						})
					})
				})
			})
		})
	})
}

func detailDivider() s.Attr {
	return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })))
}

func basisMetadata(opts ui.Reader[MetricsOptions], locale string, basisOpen *ui.Signal[bool]) {
	label := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) })
	ui.Show(func() bool { return opts.Get().Snapshot.RequestCount != "" }, func() {
		ui.Text(func() string {
			return i18n.TextFor(locale, "metricsRequests", map[string]any{"count": opts.Get().Snapshot.RequestCount})
		}).Style(label).Selectable()
	})
	ui.Show(func() bool { return opts.Get().Snapshot.SpeedBasis != "" }, func() {
		ui.Collapsible(i18n.TextFor(locale, "metricsSpeedBasis", nil), basisOpen, func() {
			ui.Text(func() string { return opts.Get().Snapshot.SpeedBasis }).Style(label).Selectable()
		})
	})
}

func groupedDetails(opts ui.Reader[MetricsOptions], locale string, basisOpen *ui.Signal[bool]) {
	title := ui.NewMemo(func() string {
		snap := opts.Get().Snapshot
		if snap.Outcome != "" {
			return i18n.TextFor(locale, "metricsRoundOutcome", map[string]any{"round": snap.Ref.Round, "outcome": snap.Outcome})
		}
		return i18n.TextFor(locale, "metricsRound", map[string]any{"round": snap.Ref.Round})
	})
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline }))).Children(func() {
		ui.Text(title).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Body) }))
	})
	groups := ui.NewMemoFunc(func() []metricDetailGroup {
		o := opts.Get()
		metrics := o.Snapshot.Metrics
		if o.DetailIDs != nil {
			metrics = selectedMetrics(metrics, o.DetailIDs)
		}
		var out []metricDetailGroup
		index := make(map[string]int, len(metrics))
		for _, m := range metrics {
			i, ok := index[m.Group]
			if !ok {
				i = len(out)
				index[m.Group] = i
				out = append(out, metricDetailGroup{title: m.Group})
			}
			out[i].metrics = append(out[i].metrics, m)
		}
		return out
	}, nil)
	ui.ForStore(groups, func(g metricDetailGroup) string { return g.title }, func(g *ui.Store[metricDetailGroup]) {
		name := g.Peek().title
		ui.Column().Style(s.Width(s.Fill), s.Gap(2), theme.Style(func(t *theme.Tokens) s.Attr {
			if all := groups.Get(); len(all) > 1 && all[0].title != name {
				return s.Of(s.Padding(6, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Border.Hairline))
			}
			return s.Attr{}
		})).Children(func() {
			if name != "" {
				ui.Text(name).Style(s.FontWeight(500), s.Padding(2, 0), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) }))
			}
			items := ui.NewMemoFunc(func() []descriptions.DescriptionItem {
				metrics := g.Get().metrics
				list := make([]descriptions.DescriptionItem, len(metrics))
				for i, m := range metrics {
					toned := m.effectiveTone() != MetricToneDefault
					sub := metricDetailSubtext(m)
					list[i] = descriptions.DescriptionItem{ID: m.ID, Label: m.Label, Value: m.value(false), Detail: sub}
					if toned {
						id := m.ID
						list[i].Content = func() {
							item := ui.NewMemo(func() Metric {
								lookup := metricLookup{metrics: g.Get().metrics}
								if it := lookup.find(id); it != nil {
									return *it
								}
								return Metric{}
							})
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
								detailValue(item.Get, false, true)
								metricCallout(item.Get)
							})
						}
					}
				}
				return list
			}, nil)
			list := descriptions.Descriptions(descriptions.Options{Label: name, ItemsReader: items, Compact: true, ValueEnd: true, LabelWidth: 104})
			if name == "" {
				list.Label(title)
			}
		})
	})
	ui.Show(func() bool { snap := opts.Get().Snapshot; return snap.RequestCount != "" || snap.SpeedBasis != "" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceInline)).Children(func() { basisMetadata(opts, locale, basisOpen) })
	})
}
