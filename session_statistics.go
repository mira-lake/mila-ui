package mila

import "github.com/egoist/mygo/ui"

// SessionStatisticsRef identifies an original aggregate, independently of any
// round or current model. Scope distinguishes main, child and auxiliary totals;
// Source distinguishes authoritative aggregate streams. Window is an incarnation.
type SessionStatisticsRef struct{ Session, Window, Scope, Source string }

// SessionStatisticsSnapshot contains host-provided totals, never history-page
// sums. Coverage and Quality remain visible even when collapsed. Source and
// Observed are optional provenance. Metrics reuse the exact formatted values
// used elsewhere; cache/reasoning subsets, ratios and costs are not calculated.
type SessionStatisticsSnapshot struct {
	Ref                                 SessionStatisticsRef
	Metrics                             []Metric
	Coverage, Quality, Source, Observed string
}

// SessionStatisticsState is local to one original ref/window. Retain separate
// states across session switches; updates must not replace this reading state.
type SessionStatisticsState struct {
	Ref                   SessionStatisticsRef
	Expanded, SourcesOpen bool
	Scroll                ui.ScrollState
}

// NewSessionStatisticsState initializes a new card expanded, once per ref.
func NewSessionStatisticsState(ref SessionStatisticsRef) *SessionStatisticsState {
	return &SessionStatisticsState{Ref: ref, Expanded: true}
}

// SessionStatisticsOptions selects only this location's metric order. nil IDs
// uses round/total/input/output/hit; an empty slice disables every value while
// preserving the card and settings. Settings emits original ref and "session";
// nil exposes no action. State must belong to Slot; mismatches render nothing.
// A missing or mismatched snapshot shows unknowns, never another session's data.
type SessionStatisticsOptions struct {
	Slot     SessionStatisticsRef
	Snapshot SessionStatisticsSnapshot
	State    *SessionStatisticsState
	IDs      []string
	Settings func(SessionStatisticsRef, string)
}

var sessionStatisticFields = []struct{ id, label string }{
	{"round", "累计轮次"}, {"total", "累计Token"}, {"input", "总输入"},
	{"output", "总输出"}, {"hit", "缓存命中率"}, {"read", "缓存读取"},
	{"reasoning", "推理"}, {"write", "缓存写入"}, {"requests", "请求次数"}, {"cost", "费用"},
}

func sessionStatisticMetrics(s SessionStatisticsSnapshot) []Metric {
	metrics := make([]Metric, 0, len(sessionStatisticFields))
	for _, field := range sessionStatisticFields {
		m := Metric{ID: field.id, Label: field.label, Missing: "未知"}
		for _, supplied := range s.Metrics {
			if supplied.ID == field.id {
				m = supplied
				if m.Label == "" {
					m.Label = field.label
				}
				if !m.Known && m.Missing == "" {
					m.Missing = "未知"
				}
				break
			}
		}
		metrics = append(metrics, m)
	}
	return metrics
}

// SessionStatistics renders a bounded, locally scrolling independent card.
// It retains no Context/Element, performs no I/O and never changes host focus.
func SessionStatistics(c *ui.Context, o SessionStatisticsOptions) ui.Element {
	if o.State == nil || o.State.Ref != o.Slot {
		return ui.Element{}
	}
	s := o.Snapshot
	if s.Ref != o.Slot {
		s = SessionStatisticsSnapshot{Ref: o.Slot}
	}
	if s.Coverage == "" {
		s.Coverage = "范围：" + o.Slot.Scope + " · 覆盖未提供"
	}
	metrics := sessionStatisticMetrics(s)
	ids := o.IDs
	if ids == nil {
		ids = []string{"round", "total", "input", "output", "hit"}
	}
	root := InfoCard(c).FillWidth().MinWidth(0)
	root.Key(o.Slot)
	return root.Children(func() {
		c.Key("session-disclosure")
		ui.Collapsible(c, "会话统计", &o.State.Expanded, func() {
			c.Key("session-values")
			ui.Scroll(c).TrackScroll(&o.State.Scroll).MaxHeight(320).MinWidth(0).Gap(SpaceSection).Children(func() {
				for _, m := range selectedMetrics(metrics, ids) {
					c.Key(m.ID)
					StableValue(c, ValueOptions{Label: m.Label, Known: m.Known, Value: m.value(false), Missing: m.Missing, Quality: m.Quality})
				}
			})
		})
		if !o.State.Expanded {
			ui.Column(c).Gap(SpaceMicro).Children(func() {
				for _, m := range selectedMetrics(metrics, ids) {
					if m.ID == "round" || m.ID == "total" {
						ui.Text(c, m.summary()).FontSize(FontCaption).FontFeatures("tnum").Selectable()
					}
				}
			})
		}
		for _, line := range []string{s.Coverage, s.Quality} {
			if line != "" {
				ui.Text(c, line).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			}
		}
		c.Key("session-sources")
		ui.Collapsible(c, "来源与时间", &o.State.SourcesOpen, func() {
			if s.Source == "" && s.Observed == "" {
				ui.Text(c, "来源与采样时间未提供").FontSize(FontCaption)
			}
			for _, line := range []string{s.Source, s.Observed} {
				if line != "" {
					ui.Text(c, line).FontSize(FontCaption).Selectable()
				}
			}
			for _, m := range selectedMetrics(metrics, ids) {
				if detail := metricProvenance(m); detail != "" {
					ui.Text(c, m.Label+" · "+detail).FontSize(FontCaption).Selectable()
				}
			}
		})
		if o.Settings != nil {
			c.Key("session-settings")
			StyleButton(c, ui.Button(c, "显示项目"), ButtonStyle{Size: Small, Variant: Quiet}).AlignSelf(ui.Start).OnClick(func() { o.Settings(o.Slot, "session") })
		}
	})
}
