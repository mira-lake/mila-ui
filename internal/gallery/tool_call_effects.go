package gallery

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

type executionEffectsDemo struct {
	clock          toolReplayClock
	active         string
	until          time.Time
	markerOnly     *ui.Signal[bool]
	handoffPending [5]bool
	handoffStarts  [5]time.Time
	handoffOpen    [5]*ui.Signal[bool]
	iconBusy       [14]*ui.Signal[bool]
	iconOpen       [14]*ui.Signal[bool]
	busyIconAccent *ui.Signal[bool]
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

type handoffScenario struct {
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

var handoffScenarios = [5]handoffScenario{
	{
		id:         "handoff-success",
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
		id:         "handoff-inplace",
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
		id:         "handoff-failed",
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
		id:         "handoff-canceled",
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
		id:         "handoff-interrupted",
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

var handoffStreamLines = []string{
	"$ go test -v ./tests/card ./tests/spinner",
	"=== RUN   TestToolCallStatusHandoffAndSummaryRoll",
	"=== RUN   TestToolCallReceiptIntegrityAndReclassification",
	"--- PASS: TestToolCallStatusHandoffAndSummaryRoll (0.42s)",
}

func (d *executionEffectsDemo) render(prefs *toolCallIconSettings, active bool) {
	c := ui.Current()
	frame := d.clock.frameWhen(active, c.WindowActive())
	playing := ui.NewSignal("")
	clock := ui.NewSignal(time.Time{})
	handoffs := ui.NewSignal(groupCounts{})
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		if d.active != "" && d.until.IsZero() {
			d.until = now.Add(6 * time.Second)
		}
		for i := range d.handoffPending {
			if d.handoffPending[i] {
				d.handoffPending[i] = false
				d.handoffStarts[i] = now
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

		var counts groupCounts
		for i, sc := range handoffScenarios {
			elapsed := now.Sub(d.handoffStarts[i])
			if !d.handoffStarts[i].IsZero() && elapsed < sc.duration {
				counts.running++
				rem := sc.duration - elapsed
				tick := 100*time.Millisecond - elapsed%(100*time.Millisecond)
				scheduleWake(min(rem, tick))
			} else if sc.outcome == "failed" {
				counts.failures++
			}
		}
		if on {
			playing.Set(d.active)
		} else {
			playing.Set("")
		}
		handoffs.Set(counts)
		clock.Set(now)
		return nextWake
	})
	owner := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.MinWidth(0), s.Gap(16))
	dispatch := ui.NewSignal(taskcard.NewState())
	group, transitionGroup, iconGroup := &toolcall.GroupState{}, &toolcall.GroupState{}, &toolcall.GroupState{}
	marker := toolOpen(&d.markerOnly)
	accent := toolOpen(&d.busyIconAccent)
	if prefs != nil {
		prefs.ensureInit()
		accent = prefs.busyIconAccent
	}
	for i := range d.iconBusy {
		toolOpen(&d.iconBusy[i])
	}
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
				name := liveGallery(effect.name)
				busy := func() bool { return playing.Get() == effect.name }
				ui.Row().Key(effect.name).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						if effect.name == "callHeadTaskName" {
							record := inventoryMaterials["callHeadTask"]
							ui.DynamicOn(dispatch.Get, func(state *taskcard.State) {
								ui.DynamicOn(prefs.readCardStyle, func(cardStyle toolcall.Style) {
									galleryWithReduced(func() bool { return !busy() }, func() {
										taskcard.Card(state, taskcard.Options{
											Attempt:     *record.Dispatch,
											ToolName:    name,
											IconColor:   prefs.iconColor(effect.category),
											Style:       cardStyle,
											Observation: func() taskcard.Observation { return taskcard.Observation{Phase: taskcard.Dispatched} },
											Labels:      liveTaskLabels(),
										})
									}, s.Width(s.Fill), s.MinWidth(0))
								})
							})
							return
						}
						prefs.mountToolCall(effect.category, nil, toolcall.Options{Name: name, Icon: effect.icon, BusyIconAccent: accent.Get, Summary: liveGallery(effect.caption),
							Status: func() string { return galleryText(c.Locale(), ternaryStr(busy(), "callBusy", "callEffectIdle")) }, Busy: busy, HideStatusText: prop.True, CompactionField: prop.Flag(effect.name == "callHeadCompactName"),
							RetryField: prop.Flag(effect.name == "callHeadRetryName"), RecapBeam: prop.Flag(effect.name == "callHeadRecapName")})
					})
					label := func() string { return galleryText(c.Locale(), "callEffectPlay", map[string]any{"name": name()}) }
					button.IconButton(label, icons.Play(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(label).OnClick(func() {
						d.active, d.until = effect.name, time.Time{}
						if effect.name == "callHeadTaskName" {
							dispatch.Set(&taskcard.State{Expanded: dispatch.Peek().Expanded})
						}
						tick()
					})
				})
			}
		}
		prefs.mountToolGroup("", group, toolcall.GroupOptions{
			Header: toolcall.Options{Name: liveGallery("callGroupName"), Icon: icons.Layers(), Succeeded: prop.True, HideStatusText: prop.True},
			Rows:   func() { renderRows(false) },
		})
		renderRows(true)

		// 2. Running -> Settled status & summary roll transition workbench (default Arc spinner).
		ui.Column().Key("handoff-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			prefs.mountToolGroup("", transitionGroup, toolcall.GroupOptions{
				Header: toolcall.Options{
					Name:           liveGallery("callEffectTransitionGroup"),
					Icon:           icons.CheckCheck(),
					Busy:           func() bool { return handoffs.Get().running > 0 },
					Failed:         func() bool { return handoffs.Get().failures > 0 },
					HideStatusText: prop.True,
				},
				Rows: func() {
					ui.Row().Key("handoff-bar").Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(10), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						checkbox.Checkbox(marker, checkbox.Options{
							Label: liveGallery("callEffectMarkerOnly"),
						})
						button.Button(liveGallery("callEffectReplayAll"), button.Options{
							Style: button.Style{Variant: button.Primary, Size: button.Small},
							Icon:  icons.RotateCcw,
						}).OnClick(func() {
							for i := range d.handoffPending {
								d.handoffPending[i] = true
							}
							tick()
						})
					})
					for i, sc := range handoffScenarios {
						idx := i
						scenario := sc
						elapsedTime := ui.NewMemo(func() uint64 {
							now := clock.Get()
							if d.handoffStarts[idx].IsZero() {
								return uint64(scenario.duration)
							}
							return uint64(min(scenario.duration, now.Sub(d.handoffStarts[idx])))
						})
						scenarioName := liveGallery(scenario.toolKey)
						o := toolReceipt(func() toolcall.Options {
							elapsed := time.Duration(elapsedTime.Get())
							running := elapsed < scenario.duration
							o := toolcall.Options{
								Name:               prop.Str(scenarioName()),
								Icon:               scenario.icon(),
								BusyIconAccent:     accent.Get,
								Elapsed:            prop.Str(toolCallElapsed(elapsed)),
								ActivityMarkerOnly: marker.Get,
							}
							if running {
								o.Busy = prop.True
								o.Summary = prop.Str(galleryText(c.Locale(), scenario.runSummary))
								o.Status = prop.Str(galleryText(c.Locale(), "callBusy"))
								// Rows with visible terminal status pills also show the live
								// status word so readers can inspect status-pill text rolling.
								o.HideStatusText = prop.Flag(scenario.outcome == "completed")
							} else {
								o.Summary = prop.Str(galleryText(c.Locale(), scenario.endSummary))
								o.Status = prop.Str(galleryText(c.Locale(), scenario.endStatus))
								applyToolCallOutcome(&o, scenario.outcome)
								o.HideStatusText = prop.Flag(scenario.outcome == "completed")
							}
							return o
						})
						var expanded *ui.Signal[bool]
						if scenario.hasDetail {
							expanded = toolOpen(&d.handoffOpen[idx])
							o.Detail = func() {
								ui.Text(func() string {
									elapsed := time.Duration(elapsedTime.Get())
									visible := len(handoffStreamLines)
									if elapsed < scenario.duration {
										visible = min(visible-1, 1+int(elapsed/(650*time.Millisecond)))
									}
									return strings.Join(handoffStreamLines[:visible], "\n")
								}).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(12), s.LineHeight(1.5), s.TextColor(theme.TokensOf().Peek().Text.Secondary))
							}
						}
						ui.Row().Key(scenario.id).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								prefs.mountToolCall(scenario.category, expanded, o)
							})
							replayLabel := func() string {
								return galleryText(c.Locale(), "callEffectReplayRow", map[string]any{"name": scenarioName() + " " + scenario.id})
							}
							button.IconButton(replayLabel, icons.RotateCcw(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(replayLabel).OnClick(func() {
								d.handoffPending[idx] = true
								tick()
							})
						})
					}
				},
			})
		})

		// 3. Semantic tool icons: all 13 animated 14 DIP Lucide recipes plus one static fallback.
		running := ui.NewMemo(func() bool {
			for _, busy := range d.iconBusy {
				if busy.Get() {
					return true
				}
			}
			return false
		})
		ui.Column().Key("semantic-icons-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Row().Key("semantic-icons-bar").Style(s.Width(s.Fill), s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
				button.Button(func() string {
					return galleryText(c.Locale(), ternaryStr(running.Get(), "callEffectIconsStopAll", "callEffectIconsRunAll"))
				}, button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon: func() *ui.SVG {
						if running.Get() {
							return icons.Square()
						}
						return icons.Play()
					},
				}).OnClick(func() {
					next := !running.Peek()
					for _, busy := range d.iconBusy {
						busy.Set(next)
					}
				})
				cb := checkbox.Checkbox(accent, checkbox.Options{Label: liveGallery("callIconBusyAccentTitle")})
				if prefs != nil {
					cb.OnChange(prefs.savePersisted)
				}
				tokens := theme.TokensOf()
				ui.Text(liveGallery("callEffectIconsHint")).Style(s.FontSize(12), paintutil.MutedText(tokens))
			})
			prefs.mountToolGroup("system", iconGroup, toolcall.GroupOptions{
				Header: toolcall.Options{
					Name:           liveGallery("callEffectIconGroup"),
					Icon:           icons.Layers(),
					BusyIconAccent: accent.Get,
					Busy:           running.Get,
					Succeeded:      inverted(running),
					HideStatusText: prop.True,
				},
				Rows: func() {
					for i, item := range semanticIconRows {
						idx := i
						row := item
						busy := d.iconBusy[idx]
						open := toolOpen(&d.iconOpen[idx])
						name := liveGallery(row.toolKey)
						summary := liveGallery(row.summaryKey)
						ui.Row().Key(row.id).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								prefs.mountToolCall(row.category, open, toolcall.Options{
									Name:               name,
									Icon:               row.icon(),
									BusyIconAccent:     accent.Get,
									Summary:            summary,
									Status:             func() string { return galleryText(c.Locale(), ternaryStr(busy.Get(), "callBusy", "callDone")) },
									Busy:               busy.Get,
									Succeeded:          inverted(busy),
									HideStatusText:     prop.True,
									ActivityMarkerOnly: marker.Get,
									Detail: func() {
										ui.Text(summary).Style(s.FontSize(12), s.LineHeight(1.5), paintutil.MutedText(theme.TokensOf()))
									},
								})
							})
							label := func() string {
								return galleryText(c.Locale(), ternaryStr(busy.Get(), "callEffectIconToggleStop", "callEffectIconTogglePlay"), map[string]any{"name": name()})
							}
							button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: func() *ui.SVG {
								if busy.Get() {
									return icons.Square()
								}
								return icons.Play()
							}}).Tooltip(label).OnClick(toggleFlag(busy))
						})
					}
				},
			})
		})
	})
}
