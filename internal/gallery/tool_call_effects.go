package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type executionEffectsDemo struct {
	clock          stageClock
	active         string
	until          time.Time
	compareRunning bool
	indicator      string
	markerOnly     bool
	transitionPending     [5]bool
	transitionStarts      [5]time.Time
	transitionOpen        [5]bool
}

type transitionScenario struct {
	id         string
	toolKey    string
	icon       func() *ui.SVG
	category   string
	duration   time.Duration
	runSummary string
	endSummary string
	outcome    string
	endStatus  string
	hasDetail  bool
}

var transitionScenarios = [5]transitionScenario{
	{
		id:         "transition-success",
		toolKey:    "callCommand",
		icon:       icons.Terminal,
		category:   "command",
		duration:   2000 * time.Millisecond,
		runSummary: "callEffectRunTests",
		endSummary: "callEffectTestsPassed",
		outcome:    "completed",
		endStatus:  "callDone",
		hasDetail:  true,
	},
	{
		id:         "transition-inplace",
		toolKey:    "callCommand",
		icon:       icons.Terminal,
		category:   "command",
		duration:   1600 * time.Millisecond,
		runSummary: "callEffectSameSummary",
		endSummary: "callEffectSameSummary",
		outcome:    "completed",
		endStatus:  "callDone",
	},
	{
		id:         "transition-failed",
		toolKey:    "callCommand",
		icon:       icons.Terminal,
		category:   "command",
		duration:   1400 * time.Millisecond,
		runSummary: "callEffectCheckFixtures",
		endSummary: "callEffectFixturesFailed",
		outcome:    "failed",
		endStatus:  "callError",
	},
	{
		id:         "transition-canceled",
		toolKey:    "callTraceSearch",
		icon:       icons.Search,
		category:   "search",
		duration:   1100 * time.Millisecond,
		runSummary: "callEffectIndexWorkspace",
		endSummary: "callEffectCanceledSummary",
		outcome:    "canceled",
		endStatus:  "callHeadDeleteStatus",
	},
	{
		id:         "transition-interrupted",
		toolKey:    "callHeadEditName",
		icon:       icons.FilePenLine,
		category:   "edit",
		duration:   2500 * time.Millisecond,
		runSummary: "callEffectNarrowRunning",
		endSummary: "callEffectNarrowInterrupted",
		outcome:    "interrupted",
		endStatus:  "tcInterrupted",
	},
}

var transitionStreamLines = []string{
	"$ go test ./ui/card ./ui/spinner",
	"=== RUN   TestToolCallStatusHandoff",
	"=== RUN   TestToolCallSummaryRoll",
	"--- PASS: 49 checks · 0 failed",
}

func (d *executionEffectsDemo) selectedVariant() spinner.Variant {
	if d.indicator == "arc" {
		return spinner.Arc
	}
	return spinner.DotMatrix
}

func (d *executionEffectsDemo) render(c *ui.Context, prefs *toolCallIconSettings, active bool) {
	if d.indicator == "" {
		d.indicator = "dot-matrix"
	}
	frame := d.clock.toolFrame(c, active)
	now := frame.now
	if d.active != "" && d.until.IsZero() {
		d.until = now.Add(6 * time.Second)
	}
	for i := range d.transitionPending {
		if d.transitionPending[i] {
			d.transitionPending[i] = false
			d.transitionStarts[i] = now
		}
	}
	on := now.Before(d.until)
	var nextWake time.Duration
	scheduleWake := func(wait time.Duration) {
		if wait <= 0 {
			return
		}
		if nextWake == 0 || wait < nextWake {
			nextWake = wait
		}
	}
	if on {
		scheduleWake(d.until.Sub(now))
	}

	transitionRunningCount := 0
	for i, sc := range transitionScenarios {
		if d.transitionStarts[i].IsZero() {
			continue
		}
		elapsed := now.Sub(d.transitionStarts[i])
		if elapsed < sc.duration {
			transitionRunningCount++
			rem := sc.duration - elapsed
			tick := 100*time.Millisecond - elapsed%(100*time.Millisecond)
			scheduleWake(min(rem, tick))
		}
	}
	if nextWake > 0 {
		frame.after(c, nextWake)
	}

	tok := theme.TokensFor(c.Theme())
	owner := ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(16)
	dispatch := ui.Local(owner, "dispatch", func() taskcard.State { return taskcard.State{} })
	group := ui.Local(owner, "group", func() card.ToolGroupState { return card.ToolGroupState{} })
	compareGroup := ui.Local(owner, "compare-group", func() card.ToolGroupState { return card.ToolGroupState{} })
	transitionGroup := ui.Local(owner, "transition-group", func() card.ToolGroupState { return card.ToolGroupState{} })
	variant := d.selectedVariant()

	owner.Children(func() {
		// 1. Existing execution effects index (preserved contract).
		card.ToolGroup(c.Key("effects"), group, card.ToolGroupOptions{
			Style:  prefs.selectedGroupStyle(),
			Header: card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(), Succeeded: true, HideStatusText: true},
			Rows: func() {
				for _, effect := range []struct {
					name, caption string
					icon          *ui.SVG
					category      string
				}{
					{"callCommand", "callEffectOutline", icons.Terminal(), "command"},
					{"callHeadCompactName", "callEffectFold", icons.Layers(), "system"},
					{"callHeadRetryName", "callEffectWave", icons.RotateCw(), "system"},
					{"callHeadRecapName", "callEffectBeam", icons.BookOpenText(), "system"},
					{"callHeadTaskName", "", nil, "agent"},
				} {
					name := galleryText(c.Locale(), effect.name)
					busy := on && d.active == effect.name
					status := "callEffectIdle"
					if busy {
						status = "callBusy"
					}
					ui.Row(c.Key(effect.name)).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Children(func() {
							if effect.name == "callHeadTaskName" {
								record := inventoryMaterials["callHeadTask"]
								taskcard.Card(c, dispatch, taskcard.Options{Attempt: *record.Dispatch, ToolName: name, IconColor: prefs.colorForCategory(c.Theme(), effect.category), Style: prefs.selectedCardStyle(),
									Observation: taskcard.Observation{Phase: taskcard.Dispatched}, Labels: taskLabels(c.Locale()), ReduceMotion: !busy})
								return
							}
							card.ToolCall(c, nil, card.ToolCallOptions{
								Style: prefs.selectedCardStyle(), Name: name, Icon: effect.icon, IconColor: prefs.colorForCategory(c.Theme(), effect.category),
								Summary: galleryText(c.Locale(), effect.caption), Status: galleryText(c.Locale(), status),
								Busy: busy, HideStatusText: true,
								ActivityIndicator:  variant,
								ActivityMarkerOnly: d.markerOnly,
								CompactionField:    effect.name == "callHeadCompactName",
								RetryField:         effect.name == "callHeadRetryName",
								RecapBeam:          effect.name == "callHeadRecapName",
							})
						})
						label := galleryText(c.Locale(), "callEffectPlay", map[string]any{"name": name})
						button.IconButton(c, label, icons.Play(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(label).OnClick(func() {
							d.active, d.until = effect.name, time.Time{}
							if effect.name == "callHeadTaskName" {
								*dispatch = taskcard.State{Expanded: dispatch.Expanded}
							}
						})
					})
				}
			},
		})

		// 2. Indicator: Running indicator comparison (Dot Matrix vs Arc & ActivityMarkerOnly).
		ui.Column(c.Key("indicator-section")).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c.Key("indicator-bar")).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				toggleLabel := galleryText(c.Locale(), "callEffectCompareStart")
				toggleIcon := icons.Play()
				if d.compareRunning {
					toggleLabel = galleryText(c.Locale(), "callEffectCompareStop")
					toggleIcon = icons.Square()
				}
				button.Button(c.Key("toggle-compare"), toggleLabel, button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  toggleIcon,
				}).OnClick(func() {
					d.compareRunning = !d.compareRunning
				})
				checkbox.Checkbox(c.Key("marker-only"), &d.markerOnly, checkbox.Options{
					Label: galleryText(c.Locale(), "callEffectMarkerOnly"),
				})
			})
			card.ToolGroup(c.Key("indicator-group"), compareGroup, card.ToolGroupOptions{
				Style: prefs.selectedGroupStyle(),
				Header: card.ToolCallOptions{
					Name:              galleryText(c.Locale(), "callEffectIndicatorGroup"),
					Icon:              icons.Sparkles(),
					Busy:              d.compareRunning,
					Succeeded:         !d.compareRunning,
					ActivityIndicator: spinner.DotMatrix,
					HideStatusText:    true,
				},
				Rows: func() {
					rows := []struct {
						key, toolKey, summaryKey string
						icon                     *ui.SVG
						category                 string
						variant                  spinner.Variant
						markerOnly               bool
						attention                bool
						retryField               bool
						compactField             bool
					}{
						{"matrix-only", "callCommand", "callEffectMatrixOnly", icons.Terminal(), "command", spinner.DotMatrix, true, false, false, false},
						{"matrix-outline", "callCommand", "callEffectMatrixOutline", icons.Terminal(), "command", spinner.DotMatrix, false, false, false, false},
						{"arc-only", "callCommand", "callEffectArcOnly", icons.Terminal(), "command", spinner.Arc, true, false, false, false},
						{"arc-outline", "callCommand", "callEffectArcOutline", icons.Terminal(), "command", spinner.Arc, false, false, false, false},
						{"semantic-wait", "callPermissionName", "callEffectWaitingSemantic", icons.Shield(), "interaction", spinner.Arc, true, true, false, false},
						{"semantic-retry", "callHeadRetryName", "callEffectRetrySemantic", icons.RotateCw(), "system", spinner.Arc, true, false, true, false},
						{"semantic-compact", "callHeadCompactName", "callEffectCompactSemantic", icons.Layers(), "system", spinner.Arc, true, false, false, true},
					}
					for _, row := range rows {
						o := card.ToolCallOptions{
							Style:              prefs.selectedCardStyle(),
							Name:               galleryText(c.Locale(), row.toolKey),
							Icon:               row.icon,
							IconColor:          prefs.colorForCategory(c.Theme(), row.category),
							Summary:            galleryText(c.Locale(), row.summaryKey),
							ActivityIndicator:  row.variant,
							ActivityMarkerOnly: row.markerOnly,
							CompactionField:    row.compactField,
							RetryField:         row.retryField,
							HideStatusText:     !row.attention,
						}
						if row.attention {
							o.Attention = true
							o.Status = galleryText(c.Locale(), "callWaiting")
						} else if d.compareRunning {
							o.Busy = true
							o.Status = galleryText(c.Locale(), "callBusy")
						} else {
							o.Succeeded = true
							o.Status = galleryText(c.Locale(), "callDone")
						}
						card.ToolCall(c.Key(row.key), nil, o)
					}
				},
			})
		})

		// 3. Transition: Running -> Settled status & summary roll transition workbench.
		ui.Column(c.Key("transition-section")).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c.Key("transition-bar")).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				button.Button(c.Key("replay-transition"), galleryText(c.Locale(), "callEffectReplayAll"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
					Icon:  icons.RotateCcw(),
				}).OnClick(func() {
					for i := range d.transitionPending {
						d.transitionPending[i] = true
					}
				})
				segmented.Segmented(c.Key("transition-variant"), &d.indicator, []segmented.SegmentOption{
					{ID: "dot-matrix", Label: galleryText(c.Locale(), "callEffectVariantMatrix")},
					{ID: "arc", Label: galleryText(c.Locale(), "callEffectVariantArc")},
				}, segmented.Options{
					Size:  button.Small,
					Label: galleryText(c.Locale(), "callEffectVariantLabel"),
				})
			})
			card.ToolGroup(c.Key("transition-group"), transitionGroup, card.ToolGroupOptions{
				Style: prefs.selectedGroupStyle(),
				Header: card.ToolCallOptions{
					Name:              galleryText(c.Locale(), "callEffectTransitionGroup"),
					Icon:              icons.CheckCheck(),
					Busy:              transitionRunningCount > 0,
					Succeeded:         transitionRunningCount == 0,
					ActivityIndicator: variant,
					HideStatusText:    true,
				},
				Rows: func() {
					for i, sc := range transitionScenarios {
						idx := i
						scenario := sc
						running := !d.transitionStarts[idx].IsZero() && now.Sub(d.transitionStarts[idx]) < scenario.duration
						var elapsed time.Duration
						if d.transitionStarts[idx].IsZero() || !running {
							elapsed = scenario.duration
						} else {
							elapsed = now.Sub(d.transitionStarts[idx])
						}

						o := card.ToolCallOptions{
							Style:              prefs.selectedCardStyle(),
							Name:               galleryText(c.Locale(), scenario.toolKey),
							Icon:               scenario.icon(),
							IconColor:          prefs.colorForCategory(c.Theme(), scenario.category),
							Elapsed:            toolCallElapsed(elapsed),
							ActivityIndicator:  variant,
							ActivityMarkerOnly: d.markerOnly,
						}
						if running {
							o.Busy = true
							o.Summary = galleryText(c.Locale(), scenario.runSummary)
							o.Status = galleryText(c.Locale(), "callBusy")
							// Rows with visible terminal status pills also show the live
							// status word so readers can inspect status-pill text rolling.
							o.HideStatusText = scenario.outcome == "completed"
						} else {
							o.Summary = galleryText(c.Locale(), scenario.endSummary)
							o.Status = galleryText(c.Locale(), scenario.endStatus)
							applyToolCallOutcome(c, &o, scenario.outcome)
							o.HideStatusText = scenario.outcome == "completed"
						}
						if scenario.hasDetail {
							visibleLines := len(transitionStreamLines)
							if running {
								visibleLines = min(len(transitionStreamLines), 1+int(elapsed/(500*time.Millisecond)))
							}
							output := strings.Join(transitionStreamLines[:visibleLines], "\n")
							o.Detail = func() {
								ui.Text(c, output).Font("monospace").FontSize(12).LineHeight(1.5).TextColor(tok.Text.Secondary)
							}
						}

						var expanded *bool
						if scenario.hasDetail {
							expanded = &d.transitionOpen[idx]
						}
						ui.Row(c.Key(scenario.id)).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								card.ToolCall(c.Key("card"), expanded, o)
							})
							replayLabel := galleryText(c.Locale(), "callEffectReplayRow", map[string]any{"name": o.Name + " " + scenario.id})
							button.IconButton(c.Key("replay"), replayLabel, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(replayLabel).OnClick(func() {
								d.transitionPending[idx] = true
							})
						})
					}
				},
			})
		})
	})
}
