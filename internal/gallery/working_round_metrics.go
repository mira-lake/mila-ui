package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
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
	Narrow   bool
}

type workingRoundMetricsDemo struct {
	Scenario  int
	Narrow    bool
	ForkCount int
	Feedback  string
	code      exampleCodeCache[workingRoundMetricsCodeKey]
}

func roundMetricsCopy(locale, key string) string {
	return galleryText(locale, "workingRound"+key)
}

func (d *workingRoundMetricsDemo) snapshot(locale string) working.MetricsSnapshot {
	ref := working.MetricsRef{Session: "demo-session", Thread: "demo-thread", Round: "4", Window: "demo-round"}
	hit := working.Metric{
		ID: "hit", Label: workCopy(locale, "Metric6"),
		Value: "85.7", Compact: "85.7", Unit: "%", Known: true,
		Group: workCopy(locale, "GroupQuality"),
	}
	modelValue := "Sol"
	readValue, readCompact := "19,200", "19.2k"
	switch d.Scenario {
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

func renderWorkingRoundMetrics(c *ui.Context, d *workingRoundMetricsDemo, compactPreview bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	snap := d.snapshot(locale)
	maxW := float32(780)
	if d.Narrow {
		maxW = 390
	}
	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	if !compactPreview {
		wrap.MaxWidth(maxW)
	}
	wrap.Children(func() {
		if !compactPreview {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				ui.Text(c, roundMetricsCopy(locale, "ReplyLead")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(tok.Text.Primary)
				ui.Text(c, roundMetricsCopy(locale, "ReplyBody")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(tok.Text.Secondary)
			})
		}
		replyText := roundMetricsCopy(locale, "ReplyLead") + "\n" + roundMetricsCopy(locale, "ReplyBody")
		working.RoundMetrics(c, working.MetricsOptions{
			Snapshot: snap,
			Slot:     snap.Ref,
			Actions: func() {
				copyLabel := roundMetricsCopy(locale, "ActionCopy")
				forkLabel := roundMetricsCopy(locale, "ActionFork")
				style := button.Style{Size: button.Small, Variant: button.Quiet}
				c.Key("round-copy")
				button.CopyButton(c, copyLabel, replyText, button.CopyButtonOptions{Style: style, ExpandLabel: true})
				c.Key("round-fork")
				button.ExpandingIconButton(c, forkLabel, icons.GitFork(), style).OnClick(func() {
					d.ForkCount++
					d.Feedback = fmt.Sprintf("%s (#%d)", roundMetricsCopy(locale, "FeedbackForked"), d.ForkCount)
				})
			},
		})
		if !compactPreview && d.Feedback != "" {
			ui.Text(c, d.Feedback).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
		}
	})
}

func (d *workingRoundMetricsDemo) settings(c *ui.Context) {
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		workingSettingGroup(c, roundMetricsCopy(locale, "ScenarioSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				scenarios := []struct {
					id  int
					key string
				}{
					{roundScenarioNormal, "ScenarioNormal"},
					{roundScenarioWarning, "ScenarioWarning"},
					{roundScenarioDanger, "ScenarioDanger"},
					{roundScenarioUnknown, "ScenarioUnknown"},
				}
				for _, sc := range scenarios {
					c.Key(sc.key)
					id := sc.id
					workingChoice(c, roundMetricsCopy(locale, sc.key), d.Scenario == id, func() {
						d.Scenario = id
						d.Feedback = ""
					})
				}
			})
		})
		workingSettingGroup(c, roundMetricsCopy(locale, "WidthSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				c.Key("width-wide")
				workingChoice(c, roundMetricsCopy(locale, "WidthWide"), !d.Narrow, func() { d.Narrow = false })
				c.Key("width-narrow")
				workingChoice(c, roundMetricsCopy(locale, "WidthNarrow"), d.Narrow, func() { d.Narrow = true })
			})
		})
	})
}

func (d *workingRoundMetricsDemo) source(locale string) string {
	return d.code.get(workingRoundMetricsCodeKey{Language: locale, Scenario: d.Scenario, Narrow: d.Narrow}, func() string {
		snap := d.snapshot(locale)
		var b strings.Builder
		b.WriteString("ref := working.MetricsRef{Session: \"s\", Thread: \"t\", Round: \"4\", Window: \"w\"}\n")
		b.WriteString("snapshot := working.MetricsSnapshot{\n")
		fmt.Fprintf(&b, "    Ref: ref, Terminal: true, Outcome: %q,\n", snap.Outcome)
		b.WriteString("    Metrics: []working.Metric{\n")
		toneNames := [...]string{"working.MetricToneDefault", "working.MetricToneWarning", "working.MetricToneDanger", "working.MetricTonePositive"}
		for _, m := range snap.Metrics {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %q, Compact: %q, Unit: %q, Known: %t", m.ID, m.Label, m.Value, m.Compact, m.Unit, m.Known)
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
		b.WriteString("working.RoundMetrics(c, working.MetricsOptions{\n")
		b.WriteString("    Snapshot: snapshot,\n")
		b.WriteString("    Slot:     ref,\n")
		b.WriteString("    Actions: func() {\n")
		b.WriteString("        style := button.Style{Size: button.Small, Variant: button.Quiet}\n")
		fmt.Fprintf(&b, "        c.Key(\"round-copy\")\n        button.CopyButton(c, %q, replyText, button.CopyButtonOptions{Style: style, ExpandLabel: true})\n", roundMetricsCopy(locale, "ActionCopy"))
		fmt.Fprintf(&b, "        c.Key(\"round-fork\")\n        button.ExpandingIconButton(c, %q, icons.GitFork(), style)\n", roundMetricsCopy(locale, "ActionFork"))
		b.WriteString("    },\n})")
		return b.String()
	})
}

func (s *State) workingRoundMetricsSections() []documentSection {
	d := &s.WorkingBars.RoundForm
	if s.Browser.ModuleStageOnly {
		d = &s.WorkingBars.RoundModule
	}
	return []documentSection{
		{ID: "usage", Title: roundMetricsCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, roundMetricsCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    workingRoundMetricsID,
				Label: roundMetricsCopy(c.Locale(), "Title"),
				Code:  d.source(c.Locale()),
				Preview: func() {
					renderWorkingRoundMetrics(c, d, false)
				},
				Settings: func() { d.settings(c) },
			})
		}},
		{ID: "contract", Title: workCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, roundMetricsCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
		Topic:            "working-bar",
		sourceFile:       "working_round_metrics.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.workingRoundMetricsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.workingRoundMetricsSections() },
	}
}
