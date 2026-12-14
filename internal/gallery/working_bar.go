package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

// Internal instance slots are independent of presentation order and component codes.
// Slots 4 and 8 are retired; remaining slots keep their original identities.
var workingIDs = []string{"working-codex", "working-kimi", "working-claude", "working-gemini", "", "working-lifecycle", "working-raster", "working-orb", "", "working-particles", "particle-orb", "working-particle-ring", "particle-ring"}
var workingVariants = [...]string{"working.ActivityCodex", "working.ActivityKimi", "working.ActivityClaude", "working.ActivityGemini", "", "working.ActivityCodex", "working.ActivityRaster", "working.ActivityOrb", "", "working.ActivityParticles", "working.ActivityParticles", "working.ActivityParticleRing", "working.ActivityParticleRing"}
var workingMetricIDs = []string{working.MetricIDModel, working.MetricIDThinking, working.MetricIDElapsed, working.MetricIDTotal, working.MetricIDSpeed, working.MetricIDHit, "first", working.MetricIDInput, working.MetricIDRead, working.MetricIDWrite, working.MetricIDOutput, working.MetricIDReasoning}
var workingMetricGroupKeys = [...]string{
	"GroupIdentity", "GroupIdentity",
	"GroupReadings", "GroupReadings", "GroupReadings",
	"GroupQuality", "GroupQuality",
	"GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens",
}

func workingIndex(id string) int { return slices.Index(workingIDs, id) }
func workingHasReadings(index int) bool {
	return index == 5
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
	Disconnected, Empty            bool
	DataOpen                       *ui.Signal[bool]
	Activity                       string
	Mode, Round                    int
	Scroll                         *ui.ScrollState
	fixtureKey                     workingCodeKey
	fixture                        working.MetricsSnapshot
	fixtureTick                    int
	Live                           bool
	Tick                           int
	closed                         bool
	clockEpoch                     uint64
	changed, ticked                *ui.Signal[struct{}]
	code                           exampleCodeCache
}

type workingBarFamily struct {
	Forms, Previews, Modules         [13]workingBarDemo
	RoundForm, RoundModule, RoundPrv workingRoundMetricsDemo
}

func newWorkingBarFamily() workingBarFamily {
	var f workingBarFamily
	f.Forms[5].Live, f.Modules[5].Live = true, true
	f.Forms[5].Activity, f.Modules[5].Activity, f.Previews[5].Activity = workingIDs[0], workingIDs[0], workingIDs[0]
	f.RoundPrv.Scenario = ui.NewSignal(roundScenarioWarning)
	return f
}

func (d *workingBarDemo) key(index int, language string) workingCodeKey {
	return workingCodeKey{Language: language, Index: index, Mode: d.Mode, Round: d.Round, Activity: d.Activity, Disconnected: d.Disconnected, Empty: d.Empty, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated}
}

type workingBarSpec struct {
	working.BarData
	Activity     working.ActivityVariant
	IDs          []string
	ReduceMotion bool
}

func (d *workingBarDemo) options(index int, language string) workingBarSpec {
	independent := index == 10 || index == 12
	mode := d.Mode

	round := max(d.Round, 4)
	key := d.key(index, language)
	if d.fixture.Ref.Round == "" || key != d.fixtureKey || d.fixtureTick != d.Tick {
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
	status, visible := workCopy(language, label), !d.Empty && !d.closed
	variant, phase := working.ActivityVariant(d.activityIndex(index)), working.OrbWorking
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
	if workingHasReadings(index) && d.Scroll == nil {
		d.Scroll = ui.NewScrollState()
	}
	return workingBarSpec{
		BarData: working.BarData{
			Snapshot:        d.fixture,
			Slot:            d.fixture.Ref,
			Visible:         visible,
			Status:          status,
			Execution:       execution,
			Disconnected:    !independent && d.Disconnected,
			AnimateActivity: true,
			OrbPhase:        phase,
		},
		Activity:     variant,
		IDs:          ids,
		ReduceMotion: d.Reduced,
	}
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

// The composer also reads the plain observation fields. Signal configuration
// edits separately so the live clock never invalidates settings or usage code.
func (d *workingBarDemo) edits() *ui.Signal[struct{}] {
	if d.changed == nil {
		d.changed = ui.NewSignal(struct{}{})
	}
	return d.changed
}

func (d *workingBarDemo) resetReadings() {
	d.Tick, d.Updated = 0, false
	d.clockEpoch++
	d.edits().Notify()
}

func (d *workingBarDemo) beginRound() {
	d.startRound(0)
}

func (d *workingBarDemo) startRound(mode int) {
	d.Round = max(d.Round, 4) + 1
	d.Empty, d.Mode = false, mode
	d.resetReadings()
}

func (d *workingBarDemo) setMode(mode int) {
	// Any different observation after a confirmed ending belongs to a new round.
	if d.Empty || (d.Mode >= 3 && mode != d.Mode) {
		d.startRound(mode)
		return
	}
	d.Mode = mode
	d.clockEpoch++
	d.edits().Notify()
}

func (d *workingBarDemo) orbMode() int {
	return max(0, min(d.Mode, 3))
}

func renderWorkingBar(index int, d *workingBarDemo) ui.Element {
	c := ui.Current()
	edits := d.edits()
	if workingHasReadings(index) && d.ticked == nil {
		d.ticked = ui.NewSignal(struct{}{})
	}
	opts := readers.MemoFunc(func() workingBarSpec {
		edits.Get()
		if workingHasReadings(index) {
			d.ticked.Get()
		}
		return d.options(index, c.Locale())
	}, nil)
	reduced := func() bool { edits.Get(); return d.Reduced }
	if index == 10 || index == 12 {
		tok := theme.TokensOf()
		return ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(14), style.Padding(16, 0)).Children(func() {
			galleryWithReduced(reduced, func() {
				pOpts := working.ParticleOrbOptions{
					Size:  144,
					Phase: func() working.WorkingOrbPhase { return opts.Get().OrbPhase },
				}
				active := func() bool { return opts.Get().AnimateActivity }
				if index == 12 {
					working.ParticleRing(active, pOpts).Key("particle-orb")
				} else {
					working.ParticleOrb(active, pOpts).Key("particle-orb")
				}
			})
			ui.Text(func() string { return opts.Get().Status }).Style(
				paintutil.BodySize(tok),
				style.FontWeight(500),
				paintutil.SecondaryText(tok),
			).Role(ui.RoleStatus)
		})
	}
	type barCfg struct {
		activity working.ActivityVariant
		all      bool
	}
	readCfg := func() barCfg {
		edits.Get()
		return barCfg{activity: working.ActivityVariant(d.activityIndex(index)), all: d.All}
	}
	root := galleryWithReduced(reduced, func() {
		ui.DynamicOn(readCfg, func(cfg barCfg) {
			var ids []string
			if cfg.all {
				ids = workingMetricIDs
			}
			working.WorkingBar(func() working.BarData { return opts.Get().BarData }, working.BarOptions{
				MetricsOptions: working.MetricsOptions{IDs: ids},
				Activity:       cfg.activity,
			}).Key("working-bar")
		})
	}, style.Width(style.Fill), style.MinWidth(0))
	if workingHasReadings(index) {
		root.Hidden(func() bool { return !opts.Get().Visible })
	}
	return root
}

func (d *workingBarDemo) source(index int, language string) string {
	d.edits().Get()
	cacheKey := d.key(index, language)
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		// Usage keeps the seed observation while the demo clock advances.
		seed := workingBarDemo{Round: d.Round, Disconnected: d.Disconnected, Empty: d.Empty, Activity: d.Activity, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated, Mode: d.Mode}
		o := seed.options(index, language)
		variant := workingVariants[workingAppearanceSlots[d.activityIndex(index)]]
		wrapReduced := func(code string) string {
			if !o.ReduceMotion {
				return code
			}
			return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n" + code + "\n})"
		}
		if index == 10 || index == 12 {
			phase := []string{"working.OrbWorking", "working.OrbThinking", "working.OrbResting", "working.OrbPaused"}[int(o.OrbPhase)]
			callName, optsName := "working.ParticleOrb", "working.ParticleOrbOptions"
			if index == 12 {
				callName, optsName = "working.ParticleRing", "working.ParticleRingOptions"
			}
			return wrapReduced(fmt.Sprintf(`tok := theme.TokensOf()
ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(14), style.Padding(16, 0)).Children(func() {
    %s(%t, %s{
        Size: 144, Phase: func() working.WorkingOrbPhase { return %s },
    })
    ui.Text(%q).Style(
        style.FontSize(func() float32 { return tok.Get().Typography.Body }),
        style.FontWeight(500),
        style.TextColor(func() style.Color { return tok.Get().Text.Secondary }),
    ).Role(ui.RoleStatus)
})`, callName, o.AnimateActivity, optsName, phase, o.Status))
		}
		var source strings.Builder
		var dataFields strings.Builder
		if o.Activity >= working.ActivityOrb {
			fmt.Fprintf(&dataFields, "        OrbPhase: %s,\n", []string{"working.OrbWorking", "working.OrbThinking", "working.OrbResting", "working.OrbPaused"}[int(o.OrbPhase)])
		}
		fmt.Fprintf(&dataFields, "        Visible: %t, Status: %q, Execution: %s,\n        Disconnected: %t, AnimateActivity: %t,",
			o.Visible, o.Status,
			[]string{"working.ExecutionUnspecified", "working.ExecutionWorking", "working.ExecutionThinking", "working.ExecutionWaiting", "working.ExecutionPaused", "working.ExecutionReady", "working.ExecutionCompleted", "working.ExecutionStopped", "working.ExecutionFailed"}[o.Execution],
			o.Disconnected, o.AnimateActivity)
		if workingHasReadings(index) {
			fmt.Fprintf(&source, `// Publish later observations with snapshot.Set on the UI thread, preserving ref.
ref := working.MetricsRef{Session: "s", Thread: "t", Round: %q, Window: "w"}
initial := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
`, o.Snapshot.Ref.Round)
			for _, metric := range o.Snapshot.Metrics {
				fmt.Fprintf(&source, "    {ID: %q, Label: %q, Value: %q, Compact: %q, Unit: %q, Known: %t, Missing: %q, Quality: %q, Group: %q},\n", metric.ID, metric.Label, metric.Value, metric.Compact, metric.Unit, metric.Known, metric.Missing, metric.Quality, metric.Group)
			}
			fmt.Fprintf(&source, "}, Terminal: %t, Outcome: %q, Source: %q, Coverage: %q, Observed: %q}\nsnapshot := ui.NewSignalFunc(initial, nil)\n\n", o.Snapshot.Terminal, o.Snapshot.Outcome, o.Snapshot.Source, o.Snapshot.Coverage, o.Snapshot.Observed)
			source.WriteString("working.WorkingBar(func() working.BarData {\n    return working.BarData{\n        Snapshot: snapshot.Get(), Slot: ref,\n")
			source.WriteString(dataFields.String())
			source.WriteString("\n    }\n}, working.BarOptions{\n    Activity: " + variant + ",")
			if d.All {
				fmt.Fprintf(&source, "\n    MetricsOptions: working.MetricsOptions{IDs: %#v},", workingMetricIDs)
			}
			source.WriteString("\n})")
			return wrapReduced(fmt.Sprintf("// The host mounts the bar after the first observed round.\nhasObservation := %t\nif hasObservation {\n    %s\n}", !d.Empty, strings.ReplaceAll(source.String(), "\n", "\n    ")))
		}
		fmt.Fprintf(&source, "working.WorkingBar(func() working.BarData {\n    return working.BarData{\n%s\n    }\n}, working.BarOptions{Activity: %s})", dataFields.String(), variant)
		return wrapReduced(source.String())
	})
}

func (s *State) workingBarSections(index int) documentDetail {
	var d *workingBarDemo
	module := s.Browser.ModuleStageOnly
	if s.Browser.ModuleStageOnly {
		d = &s.WorkingBars.Modules[index]
	} else {
		d = &s.WorkingBars.Forms[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: workCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(780), style.MinWidth(0)).Children(func() {
					bar := renderWorkingBar(index, d)
					if workingHasReadings(index) {
						page, key := s.Page, s.Browser.Module
						d.bindSimulation(bar, func() bool {
							if module {
								return !s.closed && s.Mode == "module" && s.Browser.Module == key
							}
							return !s.closed && s.Mode == "" && s.Page == page
						})
					}
				})
			},
			Settings: func() {
				d.settings(index)
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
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
	return CatalogEntry{Index: page, NavigationOrder: order, ID: workingIDs[index], Name: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), ShortName: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), Purpose: workCopy("zh-Hans", "Purpose"+fmt.Sprint(index)), NavigationGroup: group, NavigationModule: module, Category: "Mila 专用组合", Topic: topic, Guide: "working", sourceFile: "working_bar.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.workingBarSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.workingBarSections(index) },
	}
}
