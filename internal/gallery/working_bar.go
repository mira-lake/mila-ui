package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

// Internal instance slots are independent of presentation order and component codes.
// Slots 4 and 8 are retired; remaining slots keep their original identities.
var workingIDs = []string{"working-codex", "working-kimi", "working-claude", "working-gemini", "", "working-lifecycle", "working-raster", "working-orb", "", "working-particles", "particle-orb", "working-particle-ring", "particle-ring"}
var workingFormCodes = [...]string{
	0:  "Working-03",
	1:  "Working-04",
	2:  "Working-05",
	3:  "Working-06",
	5:  "Working-02",
	6:  "Working-07",
	7:  "Working-08",
	9:  "Working-09",
	10: "ActivityIndicator-01",
	11: "Working-10",
	12: "ActivityIndicator-02",
}
var workingMetricIDs = []string{working.MetricIDModel, working.MetricIDThinking, working.MetricIDElapsed, working.MetricIDTotal, working.MetricIDSpeed, working.MetricIDHit, "first", working.MetricIDInput, working.MetricIDRead, working.MetricIDWrite, working.MetricIDOutput, working.MetricIDReasoning}
var workingMetricGroupKeys = [...]string{
	"GroupIdentity", "GroupIdentity",
	"GroupReadings", "GroupReadings", "GroupReadings",
	"GroupQuality", "GroupQuality",
	"GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens", "GroupTokens",
}

func workingIndex(id string) int { return stringIndex(workingIDs, id) }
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
	changed, ticked                *ui.Signal[bool]
}

type workingBarFamily struct {
	initialized                      bool
	Forms, Previews, Modules         [13]workingBarDemo
	RoundForm, RoundModule, RoundPrv workingRoundMetricsDemo
}

func (f *workingBarFamily) ensure() *workingBarFamily {
	if f.initialized {
		return f
	}
	f.Forms[5].Live, f.Modules[5].Live = true, true
	f.Forms[5].Activity, f.Modules[5].Activity, f.Previews[5].Activity = workingIDs[0], workingIDs[0], workingIDs[0]
	f.RoundPrv.Scenario = ui.NewSignal(roundScenarioWarning)
	f.initialized = true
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

const workingSeedSeconds = 84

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
			values := [...]string{"Sol", "high", "", "24,800", "≈ 42", "85.7", "0.8", "22,400", "19,200", "0", "2,400", "1,200"}
			compact := [...]string{"", "", "", "24.8k", "≈ 42", "85.7", "0.8", "22.4k", "19.2k", "", "2.4k", "1.2k"}
			seconds := d.Tick
			if d.Round <= 4 {
				seconds += workingSeedSeconds
			}
			if d.Updated {
				seconds++
				values[3], values[4], values[10] = "24,900", "≈ 43", "2,500"
				compact[3], compact[4], compact[10] = "24.9k", "≈ 43", "2.5k"
			}
			values[2] = formatTurnElapsed(seconds)
			compact[2] = values[2]
			if d.Tick > 0 {
				delta, speed := workingSimulatedOutput(d.Tick)
				if d.Updated {
					delta += 100
				}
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
				if d.Disconnected && m.Known && id != working.MetricIDModel && id != working.MetricIDThinking {
					m.Quality = workCopy(language, "Stale")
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
		if choice := stringIndex(workingIDs, d.Activity); intContains(workingAppearanceSlots[:], choice) {
			index = choice
		} else {
			index = 0
		}
	}
	if index == 10 || index == 12 {
		index--
	}
	return intIndex(workingAppearanceSlots[:], index)
}

// The composer also reads the plain observation fields. Signal configuration
// edits separately so the live clock never invalidates settings or usage code.
func (d *workingBarDemo) edits() *ui.Signal[bool] {
	if d.changed == nil {
		d.changed = ui.NewSignal(false)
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
		d.ticked = ui.NewSignal(false)
	}
	var curOpts workingBarSpec
	optsVer := memoVersion(func() bool {
		edits.Get()
		if workingHasReadings(index) {
			d.ticked.Get()
		}
		curOpts = d.options(index, c.Locale())
		return true
	})
	opts := func() workingBarSpec { optsVer.Get(); return curOpts }
	reduced := func() bool { edits.Get(); return d.Reduced }
	if index == 10 || index == 12 {
		tok := theme.TokensOf()
		return ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(14), style.Padding(16, 0)).Children(func() {
			galleryWithReduced(reduced, func() {
				pOpts := working.ParticleOrbOptions{
					Size:  144,
					Phase: func() working.WorkingOrbPhase { return opts().OrbPhase },
				}
				active := func() bool { return opts().AnimateActivity }
				if index == 12 {
					working.ParticleRing(active, pOpts).Key("particle-orb")
				} else {
					working.ParticleOrb(active, pOpts).Key("particle-orb")
				}
			})
			ui.Text(func() string { return opts().Status }).Style(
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
			working.Bar(func() working.BarData { return opts().BarData }, working.BarOptions{
				MetricsOptions: working.MetricsOptions{IDs: ids},
				Activity:       cfg.activity,
			}).Key("working-bar")
		})
	}, style.Width(style.Fill), style.MinWidth(0))
	if workingHasReadings(index) {
		root.Hidden(func() bool { return !opts().Visible })
	}
	return root
}

func (s *State) workingBarSections(index int) documentDetail {
	s.WorkingBars.ensure()
	var d *workingBarDemo
	title := workCopy(s.locale, "Usage")
	if index == 10 || index == 12 {
		title = workCopy(s.locale, "ActivityIndicator")
	}
	module := s.Browser.ModuleStageOnly
	if s.Browser.ModuleStageOnly {
		d = &s.WorkingBars.Modules[index]
	} else {
		d = &s.WorkingBars.Forms[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: title,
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
		Code: compiledExample(workingFormCodes[index]),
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
		sections: func(s *State) documentDetail { return s.workingBarSections(index) },
	}
}
