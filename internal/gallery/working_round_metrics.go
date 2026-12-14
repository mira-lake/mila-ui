package gallery

import (
	"fmt"
	"strings"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

const workingRoundMetricsID = "working-round-metrics"

const (
	roundScenarioNormal = iota
	roundScenarioWarning
	roundScenarioDanger
	roundScenarioUnknown
)

type workingRoundMetricsCodeKey struct {
	Language string
	Scenario int
}

type workingRoundMetricsDemo struct {
	Scenario  *ui.Signal[int]
	ForkCount int
	Feedback  *ui.Signal[int]
	code      exampleCodeCache
}

func (d *workingRoundMetricsDemo) init() {
	if d.Scenario == nil {
		d.Scenario = ui.NewSignal(roundScenarioNormal)
	}
	if d.Feedback == nil {
		d.Feedback = ui.NewSignal(0)
	}
}

func roundMetricsCopy(locale, key string) string {
	return galleryText(locale, "workingRound"+key)
}

func (d *workingRoundMetricsDemo) snapshot(locale string) working.MetricsSnapshot {
	d.init()
	ref := working.MetricsRef{Session: "demo-session", Thread: "demo-thread", Round: "4", Window: "demo-round"}
	hit := working.Metric{
		ID: "hit", Label: workCopy(locale, "Metric6"),
		Value: "85.7", Compact: "85.7", Unit: "%", Known: true,
		Group: workCopy(locale, "GroupQuality"),
	}
	modelValue := "Sol"
	readValue, readCompact := "19,200", "19.2k"
	switch d.Scenario.Get() {
	case roundScenarioWarning:
		hit.Value, hit.Compact = "18.2", "18.2"
		hit.Tone = working.MetricToneWarning
		hit.AlertNote = roundMetricsCopy(locale, "WarningNote")
		readValue, readCompact = "4,510", "4.5k"
	case roundScenarioDanger:
		modelValue = "Luna"
		hit.Value, hit.Compact = "2.1", "2.1"
		hit.Tone = working.MetricToneDanger
		hit.AlertNote = roundMetricsCopy(locale, "DangerNote")
		readValue, readCompact = "520", "520"
	case roundScenarioUnknown:
		hit.Known = false
		hit.Value, hit.Compact = "", ""
		hit.Missing = workCopy(locale, "UnknownValue")
		hit.Tone = working.MetricToneWarning
	}
	return working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  workCopy(locale, "Completed"),
		Source:   workCopy(locale, "SampleSource"),
		Coverage: workCopy(locale, "SampleCoverage"),
		Observed: "2026-11-12T19:00:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: workCopy(locale, "Metric1"), Value: modelValue, Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "thinking", Label: workCopy(locale, "Metric2"), Value: "high", Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "elapsed", Label: workCopy(locale, "Metric3"), Value: "1m 24s", Compact: "1m 24s", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "total", Label: workCopy(locale, "Metric4"), Value: "24,800", Compact: "24.8k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "speed", Label: workCopy(locale, "Metric5"), Value: "≈ 42", Compact: "≈ 42", Unit: "Token/s", Known: true, Group: workCopy(locale, "GroupReadings")},
			hit,
			{ID: "first", Label: workCopy(locale, "Metric7"), Value: "0.8", Compact: "0.8", Unit: "s", Known: true, Group: workCopy(locale, "GroupQuality")},
			{ID: "input", Label: workCopy(locale, "Metric8"), Value: "22,400", Compact: "22.4k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "read", Label: workCopy(locale, "Metric9"), Value: readValue, Compact: readCompact, Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "write", Label: workCopy(locale, "Metric10"), Value: "0", Compact: "0", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "output", Label: workCopy(locale, "Metric11"), Value: "2,400", Compact: "2.4k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "reasoning", Label: workCopy(locale, "Metric12"), Value: "1,200", Compact: "1.2k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
		},
	}
}

func renderWorkingRoundMetrics(d *workingRoundMetricsDemo, compactPreview bool) {
	d.init()
	locale := ui.Current().Locale()
	tok := theme.TokensOf()
	wrap := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl))
	if !compactPreview {
		wrap.Style(style.MaxWidth(780))
	}
	wrap.Children(func() {
		lead, body := roundMetricsCopy(locale, "ReplyLead"), roundMetricsCopy(locale, "ReplyBody")
		if !compactPreview {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
				size := paintutil.BodySize(tok)
				ui.Text(lead).Style(size, style.LineHeight(1.6), paintutil.PrimaryText(tok))
				ui.Text(body).Style(size, style.LineHeight(1.6), paintutil.SecondaryText(tok))
			})
		}
		actions := func() {
			copyLabel := roundMetricsCopy(locale, "ActionCopy")
			forkLabel := roundMetricsCopy(locale, "ActionFork")
			look := button.Style{Size: button.Small, Variant: button.Quiet}
			button.CopyButton(copyLabel, lead+"\n"+body, button.CopyButtonOptions{Style: look, ExpandLabel: true}).Key("round-copy")
			button.ExpandingIconButton(forkLabel, icons.GitFork(), look).Key("round-fork").OnClick(func() {
				d.ForkCount++
				d.Feedback.Set(d.ForkCount)
			})
		}
		working.RoundMetrics(
			func() working.MetricsSnapshot { return d.snapshot(locale) },
			func() working.MetricsRef { return d.snapshot(locale).Ref },
			working.MetricsOptions{Actions: actions},
		)
		if !compactPreview {
			ui.Show(func() bool { return d.Feedback.Get() != 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("%s (#%d)", roundMetricsCopy(locale, "FeedbackForked"), d.Feedback.Get())
				}).Style(paintutil.CaptionSize(tok), paintutil.MutedText(tok)).Role(ui.RoleStatus)
			})
		}
	})
}

func (d *workingRoundMetricsDemo) settings() {
	d.init()
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		workingSettingGroup(roundMetricsCopy(locale, "ScenarioSettings"), func() {
			ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
				scenarios := [...]string{
					roundScenarioNormal:  "ScenarioNormal",
					roundScenarioWarning: "ScenarioWarning",
					roundScenarioDanger:  "ScenarioDanger",
					roundScenarioUnknown: "ScenarioUnknown",
				}
				for id, key := range scenarios {
					workingChoice(roundMetricsCopy(locale, key), func() bool { return d.Scenario.Get() == id }, func() {
						d.Scenario.Set(id)
						d.Feedback.Set(0)
					}).Key(key)
				}
			})
		})
	})
}

func (d *workingRoundMetricsDemo) source(locale string) string {
	d.init()
	cacheKey := workingRoundMetricsCodeKey{Language: locale, Scenario: d.Scenario.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		snap := d.snapshot(locale)
		var b strings.Builder
		b.WriteString("ref := working.MetricsRef{Session: \"s\", Thread: \"t\", Round: \"4\", Window: \"w\"}\n")
		b.WriteString("snapshot := working.MetricsSnapshot{\n")
		fmt.Fprintf(&b, "    Ref: ref, Terminal: true, Outcome: %q,\n    Source: %q, Coverage: %q, Observed: %q,\n", snap.Outcome, snap.Source, snap.Coverage, snap.Observed)
		b.WriteString("    Metrics: []working.Metric{\n")
		toneNames := [...]string{"working.MetricToneDefault", "working.MetricToneWarning", "working.MetricToneDanger", "working.MetricTonePositive"}
		for _, m := range snap.Metrics {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %q, Compact: %q, Unit: %q, Known: %t, Group: %q", m.ID, m.Label, m.Value, m.Compact, m.Unit, m.Known, m.Group)
			if m.Missing != "" {
				fmt.Fprintf(&b, ", Missing: %q", m.Missing)
			}
			if m.Tone != working.MetricToneDefault {
				fmt.Fprintf(&b, ", Tone: %s", toneNames[m.Tone])
			}
			if m.AlertNote != "" {
				fmt.Fprintf(&b, ", AlertNote: %q", m.AlertNote)
			}
			b.WriteString("},\n")
		}
		b.WriteString("    },\n}\n\n")
		fmt.Fprintf(&b, "replyText := %q\n", roundMetricsCopy(locale, "ReplyLead")+"\n"+roundMetricsCopy(locale, "ReplyBody"))
		b.WriteString("forks := ui.NewSignal(0)\n")
		b.WriteString("working.RoundMetrics(\n")
		b.WriteString("    func() working.MetricsSnapshot { return snapshot },\n")
		b.WriteString("    func() working.MetricsRef { return ref },\n")
		b.WriteString("    working.MetricsOptions{\n")
		b.WriteString("        Actions: func() {\n")
		b.WriteString("            style := button.Style{Size: button.Small, Variant: button.Quiet}\n")
		fmt.Fprintf(&b, "            button.CopyButton(%q, replyText, button.CopyButtonOptions{Style: style, ExpandLabel: true}).Key(\"round-copy\")\n", roundMetricsCopy(locale, "ActionCopy"))
		fmt.Fprintf(&b, "            button.ExpandingIconButton(%q, icons.GitFork(), style).Key(\"round-fork\").OnClick(func() {\n", roundMetricsCopy(locale, "ActionFork"))
		b.WriteString("                forks.Update(func(n int) int { return n + 1 })\n            })\n        },\n    },\n)\n")
		b.WriteString("ui.Show(func() bool { return forks.Get() > 0 }, func() {\n")
		fmt.Fprintf(&b, "    ui.Textf(\"%%s (#%%d)\", %q, forks).Role(ui.RoleStatus)\n})", roundMetricsCopy(locale, "FeedbackForked"))
		return b.String()
	})
}

func (s *State) workingRoundMetricsSections() documentDetail {
	d := &s.WorkingBars.RoundForm
	if s.Browser.ModuleStageOnly {
		d = &s.WorkingBars.RoundModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: roundMetricsCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				renderWorkingRoundMetrics(d, false)
			},
			Settings: func() {
				d.settings()
			},
		}},
		BuildCode: func() string { return d.source(s.locale) },
	}
}

func workingRoundMetricsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            802,
		NavigationOrder:  12,
		ID:               workingRoundMetricsID,
		Name:             roundMetricsCopy("zh-Hans", "Title"),
		ShortName:        roundMetricsCopy("zh-Hans", "Title"),
		Purpose:          roundMetricsCopy("zh-Hans", "Purpose"),
		PurposeKey:       "workingRoundPurpose",
		NavigationGroup:  "AI 组件",
		NavigationModule: "工作状态条",
		Category:         "Mila 专用组合",
		Topic:            "working-bar", Guide: "working",
		sourceFile:  "working_round_metrics.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.workingRoundMetricsSections(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.workingRoundMetricsSections() },
	}
}
