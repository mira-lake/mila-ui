package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type executionEffectsDemo struct {
	clock          stageClock
	active         string
	until          time.Time
	markerOnly     bool
	transitionPending     [5]bool
	transitionStarts      [5]time.Time
	transitionOpen        [5]bool
	iconBusy       [14]bool
	busyIconAccent bool
}

type semanticIconRow struct {
	id         string
	toolKey    string
	summaryKey string
	icon       func() *ui.SVG
	category   string
}

var semanticIconRows = [14]semanticIconRow{
	{"icon-layers", "callHeadCompactName", "callEffectIconCompactSummary", icons.Layers, "system"},
	{"icon-terminal", "callCommand", "callEffectIconCommandSummary", icons.Terminal, "command"},
	{"icon-search", "callHeadLookupName", "callEffectIconSearchSummary", icons.Search, "search"},
	{"icon-file-text", "callEffectIconReadName", "callEffectIconReadSummary", icons.FileText, "read"},
	{"icon-file-pen", "callHeadEditName", "callEffectIconEditSummary", icons.FilePenLine, "edit"},
	{"icon-rotate-cw", "callHeadRetryName", "callEffectIconRetrySummary", icons.RotateCw, "system"},
	{"icon-refresh-cw", "callEffectIconSyncName", "callEffectIconSyncSummary", icons.RefreshCw, "system"},
	{"icon-shield", "callHeadPermissionName", "callEffectIconApproveSummary", icons.Shield, "interaction"},
	{"icon-list-todo", "callEffectIconPlanName", "callEffectIconPlanSummary", icons.ListTodo, "plan"},
	{"icon-message", "callHeadAskName", "callEffectIconAskSummary", icons.MessageCircle, "interaction"},
	{"icon-globe", "callHeadWebSearchName", "callEffectIconWebSummary", icons.Globe, "web"},
	{"icon-plug", "callHeadMcpName", "callEffectIconMcpSummary", icons.Plug, "mcp"},
	{"icon-recap", "callHeadRecapName", "callEffectIconRecapSummary", icons.BookOpenText, "system"},
	{"icon-fallback", "callHeadUnrecognizedName", "callEffectIconFallbackSummary", icons.Box, "other"},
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
	"$ go test -v ./tests/card ./tests/spinner",
	"=== RUN   TestToolCallTransitionStatusHandoffAndSummaryRoll",
	"=== RUN   TestToolCallTransitionReceiptIntegrityAndReclassification",
	"--- PASS: TestToolCallTransitionStatusHandoffAndSummaryRoll (0.42s)",
}

func (d *executionEffectsDemo) render(c *ui.Context, prefs *toolCallIconSettings, active bool) {
	frame := d.clock.toolFrame(c, active && c.WindowActive())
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
	transitionGroup := ui.Local(owner, "transition-group", func() card.ToolGroupState { return card.ToolGroupState{} })
	iconGroup := ui.Local(owner, "icon-group", func() card.ToolGroupState { return card.ToolGroupState{} })
	busyIconAccentPtr := &d.busyIconAccent
	if prefs != nil {
		prefs.ensureInit()
		busyIconAccentPtr = &prefs.busyIconAccent
	}
	busyIconAccent := *busyIconAccentPtr

	owner.Children(func() {
		// 1. Existing execution effects index (context receipts sit outside the execution group; all ToolCalls use default Arc spinner).
		renderRows := func(contextReceipts bool) {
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
				if isContextReceipt(strings.TrimSuffix(effect.name, "Name")) != contextReceipts {
					continue
				}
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
						card.ToolCall(c, nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: name, Icon: effect.icon, IconColor: prefs.colorForCategory(c.Theme(), effect.category), BusyIconAccent: busyIconAccent, Summary: galleryText(c.Locale(), effect.caption),
							Status: galleryText(c.Locale(), status), Busy: busy, HideStatusText: true, CompactionField: effect.name == "callHeadCompactName",
							RetryField: effect.name == "callHeadRetryName", RecapBeam: effect.name == "callHeadRecapName"})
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
		}
		card.ToolGroup(c.Key("effects"), group, card.ToolGroupOptions{
			Style:  prefs.selectedGroupStyle(),
			Header: card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(), Succeeded: true, HideStatusText: true},
			Rows:   func() { renderRows(false) },
		})
		renderRows(true)

		// 2. Transition: Running -> Settled status & summary roll transition workbench (default Arc spinner).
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
				checkbox.Checkbox(c.Key("marker-only"), &d.markerOnly, checkbox.Options{
					Label: galleryText(c.Locale(), "callEffectMarkerOnly"),
				})
			})
			card.ToolGroup(c.Key("transition-group"), transitionGroup, card.ToolGroupOptions{
				Style: prefs.selectedGroupStyle(),
				Header: card.ToolCallOptions{
					Name:           galleryText(c.Locale(), "callEffectTransitionGroup"),
					Icon:           icons.CheckCheck(),
					Busy:           transitionRunningCount > 0,
					Succeeded:      transitionRunningCount == 0,
					HideStatusText: true,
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
							BusyIconAccent:     busyIconAccent,
							Elapsed:            toolCallElapsed(elapsed),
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
								// Keep the final PASS line aligned with receipt arrival rather
								// than printing completion output while the header is still busy.
								visibleLines = min(len(transitionStreamLines)-1, 1+int(elapsed/(650*time.Millisecond)))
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

		// 3. Semantic tool icons: all 13 animated 14 DIP Lucide recipes plus one static fallback.
		iconRunningCount := 0
		for _, busy := range d.iconBusy {
			if busy {
				iconRunningCount++
			}
		}
		ui.Column(c.Key("semantic-icons-section")).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c.Key("semantic-icons-bar")).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				toggleLabelKey := "callEffectIconsRunAll"
				toggleIcon := icons.Play()
				if iconRunningCount > 0 {
					toggleLabelKey = "callEffectIconsStopAll"
					toggleIcon = icons.Square()
				}
				button.Button(c.Key("toggle-all-icons"), galleryText(c.Locale(), toggleLabelKey), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  toggleIcon,
				}).OnClick(func() {
					next := iconRunningCount == 0
					for i := range d.iconBusy {
						d.iconBusy[i] = next
					}
				})
				cb := checkbox.Checkbox(c.Key("busy-icon-accent"), busyIconAccentPtr, checkbox.Options{
					Label: galleryText(c.Locale(), "callIconBusyAccentTitle"),
				})
				if prefs != nil {
					cb.OnChange(func() { prefs.savePersisted() })
				}
				ui.Text(c, galleryText(c.Locale(), "callEffectIconsHint")).FontSize(12).TextColor(tok.Text.Muted)
			})
			card.ToolGroup(c.Key("semantic-icons-group"), iconGroup, card.ToolGroupOptions{
				Style: prefs.selectedGroupStyle(),
				Header: card.ToolCallOptions{
					Name:           galleryText(c.Locale(), "callEffectIconGroup"),
					Icon:           icons.Layers(),
					IconColor:      prefs.colorForCategory(c.Theme(), "system"),
					BusyIconAccent: busyIconAccent,
					Busy:           iconRunningCount > 0,
					Succeeded:      iconRunningCount == 0,
					HideStatusText: true,
				},
				Rows: func() {
					for i, item := range semanticIconRows {
						idx := i
						row := item
						busy := d.iconBusy[idx]
						name := galleryText(c.Locale(), row.toolKey)
						statusKey := "callDone"
						if busy {
							statusKey = "callBusy"
						}
						ui.Row(c.Key(row.id)).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								card.ToolCall(c.Key("card"), nil, card.ToolCallOptions{
									Style:              prefs.selectedCardStyle(),
									Name:               name,
									Icon:               row.icon(),
									IconColor:          prefs.colorForCategory(c.Theme(), row.category),
									BusyIconAccent:     busyIconAccent,
									Summary:            galleryText(c.Locale(), row.summaryKey),
									Status:             galleryText(c.Locale(), statusKey),
									Busy:               busy,
									Succeeded:          !busy,
									HideStatusText:     true,
									ActivityMarkerOnly: d.markerOnly,
								})
							})
							btnIcon := icons.Play()
							btnLabelKey := "callEffectIconTogglePlay"
							if busy {
								btnIcon = icons.Square()
								btnLabelKey = "callEffectIconToggleStop"
							}
							btnLabel := galleryText(c.Locale(), btnLabelKey, map[string]any{"name": name})
							button.IconButton(c.Key("toggle"), btnLabel, btnIcon, button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(btnLabel).OnClick(func() {
								d.iconBusy[idx] = !d.iconBusy[idx]
							})
						})
					}
				},
			})
		})
	})
}
