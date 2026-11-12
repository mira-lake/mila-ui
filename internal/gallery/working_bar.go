package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// Slot 8 is retired; later demo slots retain their original identities.
var workingIDs = []string{"working-codex", "working-kimi", "working-claude", "working-gemini", "working-readings", "working-lifecycle", "working-raster", "working-orb", "", "working-particles", "particle-orb", "working-particle-ring", "particle-ring"}
var workingVariants = [...]string{"mila.WorkingCodex", "mila.WorkingKimi", "mila.WorkingClaude", "mila.WorkingGemini", "mila.WorkingCodex", "mila.WorkingCodex", "mila.WorkingRaster", "mila.WorkingOrb", "", "mila.WorkingParticles", "mila.WorkingParticles", "mila.WorkingParticleRing", "mila.WorkingParticleRing"}
var workingMetricIDs = []string{"round", "model", "thinking", "elapsed", "total", "speed", "hit", "first", "input", "read", "write", "output", "reasoning"}

func workingIndex(id string) int { return slices.Index(workingIDs, id) }
func workingHasReadings(index int) bool {
	return index == 4 || index == 5 || index == 7 || index == 9 || index == 11
}
func workCopy(language, key string) string { return galleryText(language, "working"+key) }

type workingCodeKey struct {
	Language                                string
	Index, Mode, LastMode, Round            int
	Waiting, Reduced, All, Unknown, Updated bool
}

type workingBarDemo struct {
	Waiting, Reduced, All, Unknown, Updated bool
	Mode                                    int
	lastMode, Round                         int
	Scroll                                  ui.ScrollState
	fixtureKey                              workingCodeKey
	fixture                                 mila.MetricsSnapshot
	fixtureTick                             int
	Live                                    bool
	Tick                                    int
	nextTick                                time.Time
	code                                    exampleCodeCache[workingCodeKey]
}

type workingBarFamily struct{ Forms, Previews, Modules [13]workingBarDemo }

func newWorkingBarFamily() workingBarFamily {
	var f workingBarFamily
	for _, i := range []int{4, 5, 7, 9, 11} {
		f.Forms[i].Live, f.Modules[i].Live = true, true
	}
	return f
}

func (d *workingBarDemo) key(index int, language string) workingCodeKey {
	return workingCodeKey{Language: language, Index: index, Mode: d.Mode, LastMode: d.lastMode, Round: d.Round, Waiting: d.Waiting, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated}
}

func (d *workingBarDemo) options(index int, language string) mila.WorkingBarOptions {
	independent := index == 10 || index == 12
	if d.Mode != 6 {
		d.lastMode = d.Mode
	}
	mode := d.Mode
	if mode == 6 {
		mode = d.lastMode
	}
	round := max(d.Round, 4)
	key := d.key(index, language)
	if key != d.fixtureKey || d.fixtureTick != d.Tick {
		d.fixtureKey = key
		d.fixtureTick = d.Tick
		ref := mila.MetricsRef{Session: "demo-session", Thread: "demo-thread", Round: fmt.Sprint(round), Window: "demo-window"}
		d.fixture = mila.MetricsSnapshot{Ref: ref, Source: workCopy(language, "SampleSource"), Coverage: workCopy(language, "SampleCoverage"), Observed: "2026-11-12T19:00:00+08:00"}
		if !independent && mode >= 3 && mode <= 5 {
			d.fixture.Terminal, d.fixture.Outcome = true, workCopy(language, []string{"Completed", "Stopped", "Failed"}[mode-3])
		}
		if workingHasReadings(index) {
			values := [...]string{fmt.Sprint(round), "Sol", "high", "84.000 s", "24,800", "≈ 42.200", "85.7142857143", "0.800", "22,400", "19,200", "0", "2,400", "1,200"}
			compact := [...]string{"", "", "", "1m 24s", "24.8k", "≈ 42.2", "85.7", "0.8", "22.4k", "19.2k", "", "2.4k", "1.2k"}
			if d.Updated {
				values[3], values[4], values[5], values[11] = "85.000 s", "24,900", "≈ 43.100", "2,500"
				compact[3], compact[4], compact[5], compact[11] = "1m 25s", "24.9k", "≈ 43.1", "2.5k"
			}
			if d.Tick > 0 {
				delta, speed := workingSimulatedOutput(d.Tick)
				seconds := 84 + d.Tick
				if d.Updated {
					delta += 100
					seconds++
				}
				values[3], compact[3] = fmt.Sprintf("%d.000 s", seconds), fmt.Sprintf("%dm %02ds", seconds/60, seconds%60)
				for _, item := range []struct{ index, value int }{{4, 24800 + delta}, {11, 2400 + delta}, {12, 1200 + delta/2}} {
					values[item.index], compact[item.index] = workingInteger(item.value), fmt.Sprintf("%.1fk", float64(item.value)/1000)
				}
				values[5], compact[5] = fmt.Sprintf("≈ %d.000", speed), fmt.Sprintf("≈ %d.0", speed)
				d.fixture.Observed = time.Date(2026, 11, 12, 19, 0, 0, 0, time.FixedZone("CST", 8*3600)).Add(time.Duration(d.Tick) * time.Second).Format(time.RFC3339)
			}
			for i, id := range workingMetricIDs {
				unit := ""
				if i == 4 || i >= 8 {
					unit = "Token"
				}
				if i == 5 {
					unit = "Token/s"
				}
				if i == 6 {
					unit = "%"
				}
				if i == 7 {
					unit = "s"
				}
				m := mila.Metric{ID: id, Label: workCopy(language, "Metric"+fmt.Sprint(i)), Value: values[i], Compact: compact[i], Known: true, Unit: unit}
				if d.Unknown && (i == 5 || i == 6) {
					m.Known, m.Missing = false, workCopy(language, "UnknownValue")
				}
				d.fixture.Metrics = append(d.fixture.Metrics, m)
			}
		}
	}
	execution := []mila.ExecutionState{mila.ExecutionWorking, mila.ExecutionThinking, mila.ExecutionWaiting, mila.ExecutionCompleted, mila.ExecutionStopped, mila.ExecutionFailed, mila.ExecutionReady, mila.ExecutionReady}[max(0, min(mode, 7))]
	label := workingModeLabels[max(0, min(mode, 7))]
	if d.Waiting {
		execution, label = mila.ExecutionWaiting, "Waiting"
	}
	status, visible := workCopy(language, label), d.Mode != 7
	variant, phase := mila.WorkingCodex, mila.OrbWorking
	if index < 4 {
		variant = mila.WorkingActivityVariant(index)
	} else if index == 6 {
		variant = mila.WorkingRaster
	}
	if index >= 7 {
		variant = mila.WorkingOrb
		if index >= 9 {
			variant = mila.WorkingParticles
		}
		if index >= 11 {
			variant = mila.WorkingParticleRing
		}
	}
	switch execution {
	case mila.ExecutionThinking:
		phase = mila.OrbThinking
	case mila.ExecutionWorking:
	default:
		phase = mila.OrbResting
	}
	if independent {
		phase = mila.WorkingOrbPhase(d.orbMode())
		status = workCopy(language, []string{"Running", "Thinking", "Resting", "Paused"}[d.orbMode()])
	}
	var ids []string
	if d.All {
		ids = workingMetricIDs
	}
	return mila.WorkingBarOptions{MetricsOptions: mila.MetricsOptions{Snapshot: d.fixture, Slot: d.fixture.Ref, IDs: ids, Scroll: &d.Scroll}, Visible: visible, Status: status, Execution: execution, Disconnected: !independent && d.Mode == 6, Activity: variant, OrbPhase: phase, AnimateActivity: true, ReduceMotion: d.Reduced}
}

var workingModeLabels = []string{"Running", "Thinking", "Waiting", "Completed", "Stopped", "Failed", "Disconnected", "Empty"}

func (d *workingBarDemo) setMode(mode int) {
	if mode < 2 && d.lastMode >= 3 && d.lastMode <= 5 {
		d.Round = max(d.Round, 4) + 1
		d.Tick, d.Updated = 0, false
	}
	d.Mode = mode
	if mode != 6 {
		d.lastMode = mode
	}
	d.nextTick = time.Time{}
}

func (d *workingBarDemo) orbMode() int {
	return max(0, min(d.Mode, 3))
}

func renderWorkingBar(c *ui.Context, index int, d *workingBarDemo) {
	if index == 5 && d.Mode == 7 {
		return
	}
	if index == 10 || index == 12 {
		o := d.options(index, c.Locale())
		ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(14).Padding(16, 0).Children(func() {
			c.Key("particle-orb")
			opts := mila.ParticleOrbOptions{Size: 144, Phase: o.OrbPhase, Active: o.AnimateActivity, ReduceMotion: o.ReduceMotion}
			if index == 12 {
				mila.ParticleRing(c, opts)
			} else {
				mila.ParticleOrb(c, opts)
			}
			ui.Text(c, o.Status).FontSize(mila.FontBody).FontWeight(500).TextColor(mila.Colors(c.Theme().Dark).Secondary).Role(ui.RoleStatus)
		})
		return
	}
	c.Key("working-bar")
	mila.WorkingBar(c, d.options(index, c.Locale()))
}

func (d *workingBarDemo) source(index int, language string) string {
	return d.code.get(d.key(index, language), func() string {
		// Usage shows the seed observation and host update seam, not a source
		// block rewritten on every simulated clock tick.
		seed := workingBarDemo{Round: d.Round, lastMode: d.lastMode, Waiting: d.Waiting, Reduced: d.Reduced, All: d.All, Unknown: d.Unknown, Updated: d.Updated, Mode: d.Mode}
		o := seed.options(index, language)
		variant := workingVariants[index]
		if index == 10 || index == 12 {
			phase := []string{"OrbWorking", "OrbThinking", "OrbResting", "OrbPaused"}[int(o.OrbPhase)]
			name := "ParticleOrb"
			if index == 12 {
				name = "ParticleRing"
			}
			return fmt.Sprintf("ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(14).Padding(16, 0).Children(func() {\n    mila.%s(c, mila.%sOptions{\n        Size: 144, Phase: mila.%s, Active: %t, ReduceMotion: %t,\n    })\n    ui.Text(c, %q).FontSize(mila.FontBody).FontWeight(500).TextColor(mila.Colors(c.Theme().Dark).Secondary).Role(ui.RoleStatus)\n})", name, name, phase, o.AnimateActivity, o.ReduceMotion, o.Status)
		}
		var source strings.Builder
		if workingHasReadings(index) {
			source.WriteString("// Initial host-formatted observation; retain one ScrollState per instance.\n// Publish later observations on the original Window.Update, preserving ref.\n// The gallery's one-second simulated clock belongs to the demo host.\nref := mila.MetricsRef{Session: \"s\", Thread: \"t\", Round: \"4\", Window: \"w\"}\nsnapshot := mila.MetricsSnapshot{Ref: ref, Metrics: []mila.Metric{\n")
			for _, metric := range o.Snapshot.Metrics {
				fmt.Fprintf(&source, "    {ID: %q, Label: %q, Value: %q, Compact: %q, Unit: %q, Known: %t, Missing: %q, Quality: %q},\n", metric.ID, metric.Label, metric.Value, metric.Compact, metric.Unit, metric.Known, metric.Missing, metric.Quality)
			}
			fmt.Fprintf(&source, "}, Terminal: %t, Outcome: %q, Source: %q, Coverage: %q, Observed: %q}\n\n", o.Snapshot.Terminal, o.Snapshot.Outcome, o.Snapshot.Source, o.Snapshot.Coverage, o.Snapshot.Observed)
		}
		source.WriteString("mila.WorkingBar(c, mila.WorkingBarOptions{\n")
		if workingHasReadings(index) {
			source.WriteString("    MetricsOptions: mila.MetricsOptions{Snapshot: snapshot, Slot: ref, Scroll: &state.Scroll")
			if d.All {
				fmt.Fprintf(&source, ", IDs: %#v", workingMetricIDs)
			}
			source.WriteString("},\n")
		}
		if index >= 7 {
			fmt.Fprintf(&source, "    OrbPhase: mila.%s,\n", []string{"OrbWorking", "OrbThinking", "OrbResting", "OrbPaused"}[int(o.OrbPhase)])
		}
		fmt.Fprintf(&source, "    Visible: %t, Status: %q, Execution: mila.%s,\n    Disconnected: %t, Activity: %s,\n    AnimateActivity: %t, ReduceMotion: %t,\n})", o.Visible, o.Status, []string{"ExecutionUnspecified", "ExecutionWorking", "ExecutionThinking", "ExecutionWaiting", "ExecutionPaused", "ExecutionReady", "ExecutionCompleted", "ExecutionStopped", "ExecutionFailed"}[o.Execution], o.Disconnected, variant, o.AnimateActivity, d.Reduced)
		code := strings.Replace(source.String(), `Round: "4"`, fmt.Sprintf("Round: %q", o.Snapshot.Ref.Round), 1)
		if index == 5 {
			code = fmt.Sprintf("// The host mounts the bar after the first observed round.\nhasObservation := %t\nif hasObservation {\n    %s\n}", d.Mode != 7, strings.ReplaceAll(strings.TrimSuffix(code, "\n"), "\n", "\n    "))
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
				ui.Text(c, workCopy(c.Locale(), "Description"+fmt.Sprint(index))).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(c.Theme().Dark).Secondary)
			}
			s.documentExample(c, documentExampleOptions{
				ID: workingIDs[index], Label: workCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()),
				Preview: func() {
					ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Children(func() { renderWorkingBar(c, index, d) })
				},
				Settings: func() {
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: workCopy(c.Locale(), "ReduceMotion")})
							if index != 5 && index < 7 {
								mila.Checkbox(c, &d.Waiting, mila.CheckboxOptions{Label: workCopy(c.Locale(), "WaitForReply")})
							}
							if workingHasReadings(index) {
								mila.Checkbox(c, &d.Live, mila.CheckboxOptions{Label: workCopy(c.Locale(), "AutoUpdate")})
								mila.Checkbox(c, &d.All, mila.CheckboxOptions{Label: workCopy(c.Locale(), "AllMetrics")})
								mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: workCopy(c.Locale(), "UnknownMetrics")})
								c.Key("update-readings")
								mila.Button(c, workCopy(c.Locale(), "UpdateReadings"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Updated = !d.Updated })
								c.Key("reset-readings")
								mila.Button(c, workCopy(c.Locale(), "ResetReadings"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() {
									d.Tick, d.Updated, d.nextTick = 0, false, time.Time{}
								})
							}
						})
						if index >= 7 {
							labels := []string{"Running", "Thinking", "Waiting", "Completed"}
							if index == 10 || index == 12 {
								labels = []string{"Running", "Thinking", "Resting"}
							}
							ui.Row(c).Wrap().Gap(8).Children(func() {
								for i, label := range labels {
									c.Key(i)
									variant := mila.Neutral
									if d.Mode == i {
										variant = mila.Primary
									}
									mila.Button(c, workCopy(c.Locale(), label), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: variant}}).OnClick(func() { d.setMode(i) })
								}
							})
						}
						if index == 5 {
							ui.Row(c).Wrap().Gap(8).Children(func() {
								for i, label := range workingModeLabels {
									c.Key(i)
									variant := mila.Neutral
									if d.Mode == i {
										variant = mila.Primary
									}
									mila.Button(c, workCopy(c.Locale(), label), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: variant}}).OnClick(func() { d.setMode(i) })
								}
							})
						}
					})
				},
			})
		}},
		{ID: "contract", Title: workCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			key := "Contract"
			if index == 10 || index == 12 {
				key = "ParticleContract"
			}
			ui.Text(c, workCopy(c.Locale(), key)).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

func workingBarCatalogEntry(index int) CatalogEntry {
	page := 209 + index
	if index >= 6 {
		page = 215 + index
	}
	doc := "docs/working-bar.md"
	if index == 10 || index == 12 {
		doc = "docs/particle-orb.md"
		if index == 12 {
			doc = "docs/particle-ring.md"
		}
	}
	group, module := "场景组合", "工作状态条"
	if index == 10 || index == 12 {
		group, module = "专业组件", "活动指示器"
	}
	return CatalogEntry{Index: page, ID: workingIDs[index], Name: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), ShortName: workCopy("zh-Hans", "Title"+fmt.Sprint(index)), Purpose: workCopy("zh-Hans", "Purpose"+fmt.Sprint(index)), NavigationGroup: group, NavigationModule: module, Category: "Mila 专用组合", Doc: doc, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.workingBarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.workingBarSections(index) },
	}
}
