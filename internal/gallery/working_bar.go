package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

// Internal instance slots are independent of presentation order and component codes.
var workingIDs = []string{"working-codex", "working-kimi", "working-claude", "working-gemini", "working-readings", "working-lifecycle", "working-raster", "working-orb", "", "working-particles", "particle-orb", "working-particle-ring", "particle-ring"}
var workingVariants = [...]string{"working.WorkingCodex", "working.WorkingKimi", "working.WorkingClaude", "working.WorkingGemini", "working.WorkingCodex", "working.WorkingCodex", "working.WorkingRaster", "working.WorkingOrb", "", "working.WorkingParticles", "working.WorkingParticles", "working.WorkingParticleRing", "working.WorkingParticleRing"}
var workingMetricIDs = []string{working.MetricIDModel, working.MetricIDThinking, working.MetricIDElapsed, working.MetricIDTotal, working.MetricIDSpeed, working.MetricIDHit, "first", working.MetricIDInput, working.MetricIDRead, working.MetricIDWrite, working.MetricIDOutput, working.MetricIDReasoning}
var workingMetricGroupKeys = [...]string{
	"GroupIdentity", "GroupIdentity",
	"GroupReadings", "GroupReadings", "GroupReadings",
	"GroupQuality", "GroupQuality",
	"GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens",
}

func workingIndex(id string) int { return slices.Index(workingIDs, id) }
func workingHasReadings(index int) bool {
	return index == 4 || index == 5
}
func workCopy(language, key string) string { return galleryText(language, "working"+key) }

type workingCodeKey struct {
	Language                                            string
	Index, Mode, Round                                  int
	Activity                                            string
	Disconnected, Empty, Reduced, All, Unknown, Updated bool
}

type workingBarDemo struct {
	Reduced, All, Unknown, Updated bool
	Disconnected, Empty, DataOpen  bool
	Activity                       string
	Mode, Round                    int
	Scroll                         ui.ScrollState
	fixtureKey                     workingCodeKey
	fixture                        working.MetricsSnapshot
	fixtureTick                    int
	Live                           bool
	Tick                           int
	nextTick                       time.Time
	code                           exampleCodeCache[workingCodeKey]
}

type workingBarFamily struct {
	Forms, Previews, Modules         [13]workingBarDemo
	RoundForm, RoundModule, RoundPrv workingRoundMetricsDemo
}

func newWorkingBarFamily() workingBarFamily {
	var f workingBarFamily
	for _, i := range []int{4, 5} {
		f.Forms[i].Live, f.Modules[i].Live = true, true
		f.Forms[i].Activity, f.Modules[i].Activity, f.Previews[i].Activity = workingIDs[0], workingIDs[0], workingIDs[0]
	}
	f.RoundPrv.Scenario = roundScenarioWarning
	return f
}

func (d *workingBarDemo) key(index int, language string) workingCodeKey {
	return workingCodeKey{Language: language, Index: index, Mode: d.Mode, Round: d.Round, Activity: d.Activity, Disconnected: d.Disconnected, Empty: d.Empty, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated}
}

func (d *workingBarDemo) options(index int, language string) working.WorkingBarOptions {
	independent := index == 10 || index == 12
	mode := d.Mode

	round := max(d.Round, 4)
	key := d.key(index, language)
	if key != d.fixtureKey || d.fixtureTick != d.Tick {
		d.fixtureKey = key
		d.fixtureTick = d.Tick
		ref := working.MetricsRef{Session: "demo-session", Thread: "demo-thread", Round: fmt.Sprint(round), Window: "demo-window"}
		d.fixture = working.MetricsSnapshot{Ref: ref, Source: workCopy(language, "SampleSource"), Coverage: workCopy(language, "SampleCoverage"), Observed: "2026-11-12T19:00:00+08:00"}
		if !independent && mode >= 3 && mode <= 5 {
			d.fixture.Terminal, d.fixture.Outcome = true, workCopy(language, []string{"Completed", "Stopped", "Failed"}[mode-3])
		}
		if workingHasReadings(index) {
			values := [...]string{"Sol", "high", "1m 24s", "24,800", "≈ 42", "85.7", "0.8", "22,400", "19,200", "0", "2,400", "1,200"}
			compact := [...]string{"", "", "1m 24s", "24.8k", "≈ 42", "85.7", "0.8", "22.4k", "19.2k", "", "2.4k", "1.2k"}
			if d.Updated {
				values[2], values[3], values[4], values[10] = "1m 25s", "24,900", "≈ 43", "2,500"
				compact[2], compact[3], compact[4], compact[10] = "1m 25s", "24.9k", "≈ 43", "2.5k"
			}
			if d.Tick > 0 {
				delta, speed := workingSimulatedOutput(d.Tick)
				seconds := 84 + d.Tick
				if d.Updated {
					delta += 100
					seconds++
				}
				elapsed := fmt.Sprintf("%dm %02ds", seconds/60, seconds%60)
				values[2], compact[2] = elapsed, elapsed
				for _, item := range []struct{ index, value int }{{3, 24800 + delta}, {10, 2400 + delta}, {11, 1200 + delta/2}} {
					values[item.index], compact[item.index] = workingInteger(item.value), fmt.Sprintf("%.1fk", float64(item.value)/1000)
				}
				speedText := fmt.Sprintf("≈ %d", speed)
				values[4], compact[4] = speedText, speedText
				d.fixture.Observed = time.Date(2026, 11, 12, 19, 0, 0, 0, time.FixedZone("CST", 8*3600)).Add(time.Duration(d.Tick) * time.Second).Format(time.RFC3339)
			}
			for i, id := range workingMetricIDs {
				unit := ""
				switch id {
				case "total", "input", "read", "write", "output", "reasoning":
					unit = "Token"
				case "speed":
					unit = "Token/s"
				case "hit":
					unit = "%"
				case "first":
					unit = "s"
				}
				m := working.Metric{ID: id, Label: workCopy(language, "Metric"+fmt.Sprint(i+1)), Value: values[i], Compact: compact[i], Known: true, Unit: unit, Group: workCopy(language, workingMetricGroupKeys[i])}
				if d.Unknown && (id == "speed" || id == "hit") {
					m.Known, m.Missing = false, workCopy(language, "UnknownValue")
				}
				d.fixture.Metrics = append(d.fixture.Metrics, m)
			}
		}
	}
	execution := []working.ExecutionState{working.ExecutionWorking, working.ExecutionThinking, working.ExecutionWaiting, working.ExecutionCompleted, working.ExecutionStopped, working.ExecutionFailed}[max(0, min(mode, 5))]
	label := workingModeLabels[max(0, min(mode, 5))]
	status, visible := workCopy(language, label), !d.Empty
	variant, phase := working.WorkingActivityVariant(d.activityIndex(index)), working.OrbWorking
	switch execution {
	case working.ExecutionThinking:
		phase = working.OrbThinking
	case working.ExecutionWorking:
	default:
		phase = working.OrbResting
	}
	if independent {
		phase = working.WorkingOrbPhase(d.orbMode())
		status = workCopy(language, []string{"Running", "Thinking", "Resting", "Paused"}[d.orbMode()])
	}
	var ids []string
	if d.All {
		ids = workingMetricIDs
	}
	return working.WorkingBarOptions{MetricsOptions: working.MetricsOptions{Snapshot: d.fixture, Slot: d.fixture.Ref, IDs: ids, Scroll: &d.Scroll}, Visible: visible, Status: status, Execution: execution, Disconnected: !independent && d.Disconnected, Activity: variant, OrbPhase: phase, AnimateActivity: true, ReduceMotion: d.Reduced}
}

var workingModeLabels = []string{"Running", "Thinking", "Waiting", "Completed", "Stopped", "Failed"}

// These eight appearance choices share the same state and data capabilities.
var workingAppearanceSlots = [...]int{0, 1, 2, 3, 6, 7, 9, 11}

func (d *workingBarDemo) activityIndex(index int) int {
	if workingHasReadings(index) {
		if choice := slices.Index(workingIDs, d.Activity); slices.Contains(workingAppearanceSlots[:], choice) {
			index = choice
		} else {
			index = 0
		}
	}
	if index == 10 || index == 12 {
		index--
	}
	return slices.Index(workingAppearanceSlots[:], index)
}

func (d *workingBarDemo) beginRound() {
	d.Round = max(d.Round, 4) + 1
	d.Tick, d.Updated, d.Empty, d.Mode = 0, false, false, 0
	d.nextTick = time.Time{}
}

func (d *workingBarDemo) setMode(mode int) {
	// Any different observation after a confirmed ending belongs to a new round.
	if d.Empty || (d.Mode >= 3 && mode != d.Mode) {
		d.beginRound()
	}
	d.Mode = mode
	d.nextTick = time.Time{}
}

func (d *workingBarDemo) orbMode() int {
	return max(0, min(d.Mode, 3))
}

func renderWorkingBar(c *ui.Context, index int, d *workingBarDemo) {
	if index == 5 && d.Empty {
		return
	}
	if index == 10 || index == 12 {
		o := d.options(index, c.Locale())
		ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(14).Padding(16, 0).Children(func() {
			c.Key("particle-orb")
			opts := working.ParticleOrbOptions{Size: 144, Phase: o.OrbPhase, Active: o.AnimateActivity, ReduceMotion: o.ReduceMotion}
			if index == 12 {
				working.ParticleRing(c, opts)
			} else {
				working.ParticleOrb(c, opts)
			}
			ui.Text(c, o.Status).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).TextColor(theme.TokensOf(c).Text.Secondary).Role(ui.RoleStatus)
		})
		return
	}
	c.Key("working-bar")
	working.WorkingBar(c, d.options(index, c.Locale()))
}

func (d *workingBarDemo) source(index int, language string) string {
	return d.code.get(d.key(index, language), func() string {
		// Usage shows the seed observation and host update seam, not a source
		// block rewritten on every simulated clock tick.
		seed := workingBarDemo{Round: d.Round, Disconnected: d.Disconnected, Empty: d.Empty, Activity: d.Activity, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated, Mode: d.Mode}
		o := seed.options(index, language)
		variant := workingVariants[workingAppearanceSlots[d.activityIndex(index)]]
		if index == 10 || index == 12 {
			phase := []string{"working.OrbWorking", "working.OrbThinking", "working.OrbResting", "working.OrbPaused"}[int(o.OrbPhase)]
			callName, optsName := "working.ParticleOrb", "working.ParticleOrbOptions"
			if index == 12 {
				callName, optsName = "working.ParticleRing", "working.ParticleRingOptions"
			}
			return fmt.Sprintf("ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(14).Padding(16, 0).Children(func() {\n    %s(c, %s{\n        Size: 144, Phase: %s, Active: %t, ReduceMotion: %t,\n    })\n    ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).TextColor(theme.TokensOf(c).Text.Secondary).Role(ui.RoleStatus)\n})", callName, optsName, phase, o.AnimateActivity, o.ReduceMotion, o.Status)
		}
		var source strings.Builder
		if workingHasReadings(index) {
			source.WriteString("// Initial host-formatted observation; retain one ScrollState per instance.\n// Publish later observations on the original Window.Update, preserving ref.\n// The gallery's one-second simulated clock belongs to the demo host.\nref := working.MetricsRef{Session: \"s\", Thread: \"t\", Round: \"4\", Window: \"w\"}\nsnapshot := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{\n")
			for _, metric := range o.Snapshot.Metrics {
				fmt.Fprintf(&source, "    {ID: %q, Label: %q, Value: %q, Compact: %q, Unit: %q, Known: %t, Missing: %q, Quality: %q},\n", metric.ID, metric.Label, metric.Value, metric.Compact, metric.Unit, metric.Known, metric.Missing, metric.Quality)
			}
			fmt.Fprintf(&source, "}, Terminal: %t, Outcome: %q, Source: %q, Coverage: %q, Observed: %q}\n\n", o.Snapshot.Terminal, o.Snapshot.Outcome, o.Snapshot.Source, o.Snapshot.Coverage, o.Snapshot.Observed)
		}
		source.WriteString("working.WorkingBar(c, working.WorkingBarOptions{\n")
		if workingHasReadings(index) {
			source.WriteString("    MetricsOptions: working.MetricsOptions{Snapshot: snapshot, Slot: ref, Scroll: &state.Scroll")
			if d.All {
				fmt.Fprintf(&source, ", IDs: %#v", workingMetricIDs)
			}
			source.WriteString("},\n")
		}
		if o.Activity >= working.WorkingOrb {
			fmt.Fprintf(&source, "    OrbPhase: %s,\n", []string{"working.OrbWorking", "working.OrbThinking", "working.OrbResting", "working.OrbPaused"}[int(o.OrbPhase)])
		}
		fmt.Fprintf(&source, "    Visible: %t, Status: %q, Execution: %s,\n    Disconnected: %t, Activity: %s,\n    AnimateActivity: %t, ReduceMotion: %t,\n})", o.Visible, o.Status, []string{"working.ExecutionUnspecified", "working.ExecutionWorking", "working.ExecutionThinking", "working.ExecutionWaiting", "working.ExecutionPaused", "working.ExecutionReady", "working.ExecutionCompleted", "working.ExecutionStopped", "working.ExecutionFailed"}[o.Execution], o.Disconnected, variant, o.AnimateActivity, d.Reduced)
		code := strings.Replace(source.String(), `Round: "4"`, fmt.Sprintf("Round: %q", o.Snapshot.Ref.Round), 1)
		if index == 5 {
			code = fmt.Sprintf("// The host mounts the bar after the first observed round.\nhasObservation := %t\nif hasObservation {\n    %s\n}", !d.Empty, strings.ReplaceAll(strings.TrimSuffix(code, "\n"), "\n", "\n    "))
		}
		return code
	})
}

func (s *State) workingBarSections(index int) []documentSection {
	d := &s.WorkingBars.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.WorkingBars.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: workCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, workCopy(c.Locale(), "Description"+fmt.Sprint(index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			}
			s.documentExample(c, documentExampleOptions{
				ID: workingIDs[index], Label: workCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()),
				Preview: func() {
					ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Children(func() { renderWorkingBar(c, index, d) })
				},
				Settings: func() { d.settings(c, index) },
			})
		}},
		{ID: "contract", Title: workCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			key := "Contract"
			if index == 10 || index == 12 {
				key = "ParticleContract"
			}
			ui.Text(c, workCopy(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func workingBarCatalogEntry(index int) CatalogEntry {
	page := 209 + index
	if index >= 6 {
		page = 215 + index
	}
	topic := "working-bar"
	if index == 10 || index == 12 {
		topic = "particle-orb"
		if index == 12 {
			topic = "particle-ring"
		}
	}
	group, module := "AI 组件", "工作状态条"
	if index == 10 || index == 12 {
		group, module = "专业组件", "活动指示器"
	}
	order := []int{3, 4, 5, 6, 2, 1, 7, 8, 0, 9, 1, 10, 2}[index]
	return CatalogEntry{Index: page, NavigationOrder: order, ID: workingIDs[index], Name: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), ShortName: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), Purpose: workCopy("zh-Hans", "Purpose"+fmt.Sprint(index)), NavigationGroup: group, NavigationModule: module, Category: "Mila 专用组合", Topic: topic, sourceFile: "working_bar.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.workingBarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.workingBarSections(index) },
	}
}
