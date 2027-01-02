package working

import (
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

type detailGroups struct {
	titles       []string
	byTitle      map[string][]Metric
	byTitleIndex map[string]map[string]int
}

func parseMetricPercent(m Metric) (float32, bool) {
	if !m.Known {
		return 0, false
	}
	raw, percent := strings.CutSuffix(strings.TrimSpace(m.Value), "%")
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || v < 0 || v > 100 {
		return 0, false
	}
	if !percent {
		if v <= 1 {
			v *= 100
		} else if m.Unit != "%" {
			return 0, false
		}
	}
	return float32(v), true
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
	maxDisplayRoundDigits                   = 6
)

// displayRoundOrdinal reports whether round is a clean positive integer ordinal
// suitable for numbered headings. Opaque turn identifiers, blank strings, signs,
// leading zeros, and overlong numeric IDs fall back to the current-turn label
// without altering exact MetricsRef identity matching.
func displayRoundOrdinal(round string) (string, bool) {
	if len(round) == 0 || len(round) > maxDisplayRoundDigits {
		return "", false
	}
	if round[0] < '1' || round[0] > '9' {
		return "", false
	}
	for i := 1; i < len(round); i++ {
		if round[i] < '0' || round[i] > '9' {
			return "", false
		}
	}
	return round, true
}

func roundHeading(locale, round, outcome string) string {
	if ordinal, ok := displayRoundOrdinal(round); ok {
		if outcome != "" {
			return i18n.TextFor(locale, "metricsRoundOutcome", map[string]any{"round": ordinal, "outcome": outcome})
		}
		return i18n.TextFor(locale, "metricsRound", map[string]any{"round": ordinal})
	}
	if outcome != "" {
		return i18n.TextFor(locale, "metricsCurrentRoundOutcome", map[string]any{"outcome": outcome})
	}
	return i18n.TextFor(locale, "metricsCurrentRound", nil)
}

func detailInk(open *ui.Signal[bool], alert ui.Reader[int]) s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr {
		ink, selected := t.Text.Muted, t.Text.Primary
		if alert != nil {
			if tone, ok := metricTonePalette(t, MetricTone(alert.Get())); ok {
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

func metricsDetailButton(open *ui.Signal[bool], label *ui.Memo[string], fit *ui.Memo[*barFit]) ui.Element {
	return button.Button(label, button.Options{
		Style: button.Style{Size: button.Small, Variant: button.Quiet},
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

func detailAction(b ui.Element, allow func() bool, action func()) {
	button.BindClick(b, nil, func() {
		if allow == nil || allow() {
			action()
		}
	})
}

func metricDetails(anchor ui.Element, open *ui.Signal[bool], src metricsSource, location string) {
	c := ui.Current()
	gate := overlay.TrackAvailability(anchor, nil, nil)
	available := overlay.WatchAnchor(anchor, open, nil)
	ref := src.peekSnapshot().Ref
	current := func() bool {
		snap := src.peekSnapshot()
		return anchor.Valid() && !gate.Peek().Disabled && src.peekSlot() == ref && snap.Ref == ref && (location != "round" || snap.Terminal)
	}
	detailAction(anchor, current, func() {
		open.Set(!open.Peek())
	})
	anchor.OnKey(mount.RepeatActivation)
	mount.IgnoreInheritedRepeat(anchor)
	var escape mount.EscapePress
	anchor.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || !open.Peek() {
			return false
		}
		escape.Take()
		open.Set(false)
		return true
	})
	escape.Bind(anchor)
	basisOpen := ui.NewSignal(false)
	ui.Show(open, func() {
		surface.PopoverWith(anchor, open, surface.PopoverOptions{
			MaxHeight: metricsDetailPopoverMaxHeight,
			Configure: func(panel ui.Element) { escape.Panel(panel) },
		}, func() {
			rtl := mount.WatchRTL(c, anchor)
			// Leave room for the native overlay scrollbar.
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingEnd(func() float32 {
				return max(theme.SpaceControl, c.Theme().ScrollbarWidth+theme.SpaceInline)
			}), s.Gap(theme.SpaceControl)).Children(func() {
				ui.DynamicOn(func() string { return i18n.ResolveLocaleIn(c) }, func(locale string) {
					if location == "round" && src.o.DetailIDs == nil {
						structuredDetails(src, locale, open, basisOpen, rtl)
					} else {
						groupedDetails(src, locale, basisOpen, rtl)
					}
					snapshotMetadata(src, locale)
					if src.o.OnSettings != nil {
						ui.Row().Style(detailDivider(), s.Justify(s.End)).Children(func() {
							b := button.Button(i18n.TextFor(locale, "metricsSettings", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
							detailAction(b, func() bool { return open.Peek() && current() && available() }, func() {
								src.o.OnSettings(ref, location)
							})
						})
					}
				})
			})
		})
	})
}

func detailDivider() s.Attr {
	return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline })))
}

func basisMetadata(src metricsSource, locale string, basisOpen *ui.Signal[bool]) {
	label := theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) })
	ui.Show(func() bool { return src.snapshot().RequestCount != "" }, func() {
		ui.Text(func() string {
			return i18n.TextFor(locale, "metricsRequests", map[string]any{"count": src.snapshot().RequestCount})
		}).Style(label).Selectable()
	})
	ui.Show(func() bool { return src.snapshot().SpeedBasis != "" }, func() {
		ui.Collapsible(i18n.TextFor(locale, "metricsSpeedBasis", nil), basisOpen, func() {
			ui.Text(func() string { return src.snapshot().SpeedBasis }).Style(label).Selectable()
		})
	})
}

// Keep an independent copy so a host reusing its metrics buffer can
// invalidate a row. Status-only updates reuse the previous sections.
func detailMetrics(src metricsSource) func() []Metric {
	var previous []Metric
	version := readers.VersionMemo(func() bool {
		metrics := src.snapshot().Metrics
		if slices.Equal(previous, metrics) {
			return false
		}
		previous = slices.Clone(metrics)
		return true
	})
	return func() []Metric { version.Get(); return previous }
}

// Cache the individual value so unchanged rows do not retain old snapshots.
func observeMetric(read func() Metric) func() Metric {
	var current Metric
	version := readers.VersionMemo(func() bool {
		next := read()
		if next == current {
			return false
		}
		current = next
		return true
	})
	return func() Metric { version.Get(); return current }
}

func groupedDetails(src metricsSource, locale string, basisOpen *ui.Signal[bool], rtl ui.Reader[bool]) {
	title := ui.NewMemo(func() string {
		snap := src.snapshot()
		return roundHeading(locale, snap.Ref.Round, snap.Outcome)
	})
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Border.Hairline }))).Children(func() {
		ui.Text(title).Style(s.FontWeight(600), theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Body) }))
	})
	readMetrics := detailMetrics(src)
	groups := ui.NewMemo(func() *detailGroups {
		metrics := readMetrics()
		if src.o.DetailIDs != nil {
			metrics = selectedMetrics(metrics, src.o.DetailIDs)
		}
		g := &detailGroups{
			byTitle:      make(map[string][]Metric),
			byTitleIndex: make(map[string]map[string]int),
		}
		for _, m := range metrics {
			idx, ok := g.byTitleIndex[m.Group]
			if !ok {
				g.titles = append(g.titles, m.Group)
				idx = make(map[string]int)
				g.byTitleIndex[m.Group] = idx
			}
			g.byTitle[m.Group] = append(g.byTitle[m.Group], m)
			if _, exists := idx[m.ID]; !exists {
				idx[m.ID] = len(g.byTitle[m.Group]) - 1
			}
		}
		return g
	})
	titles := func() []string { return groups.Get().titles }
	mount.ForStrings(titles, func(name string) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2), theme.Style(func(t *theme.Tokens) s.Attr {
			if all := titles(); len(all) > 1 && all[0] != name {
				return s.Of(s.Padding(6, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Border.Hairline))
			}
			return s.Attr{}
		})).Children(func() {
			if name != "" {
				ui.Text(name).Style(s.FontWeight(500), s.Padding(2, 0), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted)) }))
			}
			items := ui.NewMemoFunc(func() []descriptions.DescriptionItem {
				metrics := groups.Get().byTitle[name]
				list := make([]descriptions.DescriptionItem, len(metrics))
				for i, m := range metrics {
					toned := m.effectiveTone() != MetricToneDefault
					sub := metricDetailSubtext(m)
					list[i] = descriptions.DescriptionItem{ID: m.ID, Label: prop.Str(m.Label), Value: prop.Str(m.value(false)), Detail: prop.Str(sub)}
					if toned {
						id := m.ID
						list[i].Content = func() {
							read := observeMetric(func() Metric {
								g := groups.Get()
								if i, ok := g.byTitleIndex[name][id]; ok {
									return g.byTitle[name][i]
								}
								return Metric{}
							})
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
								detailValue(read, false, true)
								metricCallout(read, rtl)
							})
						}
					}
				}
				return list
			}, nil)
			list := descriptions.Descriptions(items, descriptions.Options{Label: prop.Str(name), Compact: true, ValueEnd: true, LabelWidth: 104})
			if name == "" {
				list.Label(title)
			}
		})
	})
	ui.Show(func() bool { snap := src.snapshot(); return snap.RequestCount != "" || snap.SpeedBasis != "" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceInline)).Children(func() { basisMetadata(src, locale, basisOpen) })
	})
}
