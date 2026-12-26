package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

type toolCallDemo struct {
	overviewClock toolReplayClock
	page          string
	route         *ui.Signal[string]
	selectedCase  string
	replay        map[string]*sessionRowState
	groups        map[string]*card.ToolGroupState
	fileDrawer    toolCallFileDrawer

	dispatch        dispatchHost
	commandApproval commandApprovalReplay
	commandOutput   commandOutputReplay
	secretRequest   secretRequestReplay
	compaction      compactionReplay
	recap           recapReplay
	indexRecap      card.RecapState
	retryReplay     capacityRetryReplay
	group           executionGroupDemo
	effects         executionEffectsDemo
	iconSettings    toolCallIconSettings
	story           toolCallStoryDemo
	questionStory   toolCallQuestionStoryDemo
	summary         summaryReplay
	questions       map[string]*questionReplay
	questionSeries  questionReplay
	history         [4]sessionRowState
	initial         toolCallRecord
	planOpen        [4]*ui.Signal[bool]
	planUpdates     int
	events          []*toolCallRecord
}

type toolCallRecord struct {
	reader    sessionRowState
	result    *toolCallRecord
	kind      int
	expanded  *ui.Signal[bool]
	started   time.Time
	decision  string
	planIndex int
}

const (
	callCheck = iota
	callFail
	callWrite
	callPermission
	callPlan
)

const toolCallExerciseShortRun = 2400 * time.Millisecond

func toolCallElapsed(elapsed time.Duration) string {
	elapsed = max(0, elapsed)
	if elapsed >= time.Hour {
		totalSec := int64(elapsed / time.Second)
		return fmt.Sprintf("%dh %02dm %02ds", totalSec/3600, (totalSec%3600)/60, totalSec%60)
	}
	if elapsed >= time.Minute {
		totalSec := int64(elapsed / time.Second)
		return fmt.Sprintf("%dm %02ds", totalSec/60, totalSec%60)
	}
	tenths := elapsed / (100 * time.Millisecond)
	return fmt.Sprintf("%d.%ds", tenths/10, tenths%10)
}

var toolCallFamilies = [...]struct{ id, title string }{
	{"native", "callFamilyNative"},
	{"semantic", "callFamilySemantic"},
	{"host", "callFamilyHost"},
}

// The detail host also uses this key to refresh its outline when the
// selected family or the receiving session changes.
func (d *toolCallDemo) overviewRoute() *ui.Signal[string] {
	if d.page == "" {
		d.page = "native"
	}
	if d.route == nil {
		d.route = ui.NewSignal(d.page)
	}
	return d.route
}
func (d *toolCallDemo) updateRoute() {
	key := d.page
	if d.page == "host" {
		key += "/" + d.dispatch.Session + "/" + d.dispatch.Selected
	}
	d.overviewRoute().Set(key)
}

func (d *toolCallDemo) navigation() {
	c := ui.Current()
	options := func() []segmented.SegmentOption {
		locale := c.Locale()
		opts := make([]segmented.SegmentOption, 0, len(toolCallFamilies)+1)
		for _, family := range toolCallFamilies {
			opts = append(opts, segmented.SegmentOption{ID: family.id, Label: galleryText(locale, family.title)})
		}
		opts = append(opts, segmented.SegmentOption{ID: "index", Label: galleryText(locale, "callCardIndex")})
		return opts
	}
	segmented.Segmented(ui.NewSignal(d.page), options, segmented.Options{
		OnChange: func(id string) { d.page = id; d.updateRoute() },
		Size:     button.Small, Label: liveGallery("callOverviewSection"),
	})
}

func (d *toolCallDemo) stages(locale string, jumpToCases func(), active bool) []documentStage {
	if d.page == "" {
		d.page = "native"
	}
	stages := []documentStage{{ID: "invocation", Title: galleryText(locale, "callOverviewSection"), DirectStage: true,
		Preview: func(_ float32) {
			d.fileDrawer.render()
			d.overviewClock.toolFrame(active)
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
				d.navigation()
				if d.page == "index" && jumpToCases != nil {
					button.Button(liveGallery("callSessionCases"), button.Options{
						Icon: icons.ArrowDown, Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(jumpToCases)
				}
			})
		},
	}}
	if d.page == "index" {
		return append(stages,
			documentStage{ID: "index", Title: galleryText(locale, "callIndexRecords"), DirectStage: true, Preview: func(_ float32) { d.renderInventory() }},
			documentStage{ID: "cases", Title: galleryText(locale, "callSessionCases"), DirectStage: true, Preview: func(_ float32) { d.renderCases(active) }},
		)
	}
	if r := d.dispatch.current(); d.page == "host" && r != nil && d.dispatch.Session == r.Envelope.TargetID {
		return append(stages, documentStage{ID: "receiving-session", Title: r.Envelope.Target, DirectStage: true, Preview: func(_ float32) {
			d.renderCatalogGroup("received/"+r.Envelope.ID, "callSectionDispatch", 1, func() { d.renderReceivedDispatch(r) })
		}})
	}
	var width float32
	for section, spec := range toolCatalogSections {
		if spec.family != d.page {
			continue
		}
		stages = append(stages, documentStage{ID: spec.title, Title: galleryText(locale, spec.title), HeadingInBody: true, DirectStage: true, Preview: func(_ float32) {
			if width == 0 {
				width = toolCatalogNameWidth(spec.family)
			}
			count := 0
			for _, h := range recordedToolHeads {
				if int(h.section) == section && !isTopLevelToolCard(h.key) {
					count++
				}
			}
			frame := d.overviewClock.toolFrame(active)
			d.renderCatalogGroup("family/"+spec.title, spec.title, count, func() {
				for _, h := range recordedToolHeads {
					if int(h.section) != section || isTopLevelToolCard(h.key) {
						continue
					}
					d.renderMaterial(h, width, true, frame)
					if h.key == "callCommand" {
						d.commandOutput.render(width, &d.iconSettings, frame)
					}
					if h.key == "callHeadApproach" {
						d.summary.render(width, &d.iconSettings, frame)
					}
				}
			})
			if section == int(humanEvents) {
				d.renderStandaloneQuestions(width, true, frame)
			}
			if section == int(sessionEvents) {
				d.renderContextReceipts(width, true, frame)
			}
		}})
	}
	return stages
}

func (d *toolCallDemo) render() { d.renderStage(true) }

func (d *toolCallDemo) renderStage(active bool) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780), style.Gap(18)).Children(func() {
		route := d.overviewRoute()
		d.stages("zh-Hans", nil, active)[0].Preview(0)
		ui.DynamicOn(route.Get, func(_ string) {
			for _, section := range d.stages("zh-Hans", nil, active)[1:] {
				ui.Column().Key(section.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(7)).Children(func() {
					if !section.HeadingInBody {
						switch section.ID {
						case "index":
							ui.Text(liveGallery("callIndexRecords")).Role(ui.RoleHeading).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
						case "cases":
							ui.Text(liveGallery("callSessionCases")).Role(ui.RoleHeading).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
						default:
							ui.Text(section.Title).Role(ui.RoleHeading).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
						}
					}
					section.Preview(0)
				})
			}
		})
	})
}

func (d *toolCallDemo) renderCases(active bool) {
	c := ui.Current()
	if d.selectedCase == "" {
		d.selectedCase = "session"
	}
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(780), style.MinWidth(0), style.Gap(12)).Children(func() {
		selected := ui.NewSignal(d.selectedCase)
		segmented.Segmented(selected, func() []segmented.SegmentOption {
			locale := c.Locale()
			return []segmented.SegmentOption{
				{ID: "session", Label: galleryText(locale, "callSessionHistory")},
				{ID: "directory", Label: galleryText(locale, "callSessionDirectory")},
				{ID: "practice", Label: galleryText(locale, "callInventoryExercises")},
			}
		}, segmented.Options{Size: button.Small, Label: liveGallery("callSessionCases"), OnChange: func(id string) { d.selectedCase = id }})
		ui.DynamicOn(selected.Get, func(id string) {
			switch id {
			case "directory":
				d.renderSession(directorySession)
			case "practice":
				d.renderExercise(active)
			default:
				d.renderSession(menuSession)
			}
		})
	})
}

func (d *toolCallDemo) renderOverviewGroup(key string, head card.ToolCallOptions, failure string, rows func()) {
	d.renderOverviewGroupWithCat(key, "", head, failure, rows)
}

func (d *toolCallDemo) renderOverviewGroupWithCat(key, headerCatID string, head card.ToolCallOptions, failure string, rows func()) {
	if d.groups == nil {
		d.groups = make(map[string]*card.ToolGroupState)
	}
	group := d.groups[key]
	if group == nil {
		group = &card.ToolGroupState{}
		d.groups[key] = group
	}
	d.iconSettings.mountToolGroup(headerCatID, group, card.ToolGroupOptions{
		Header: head, FailureText: prop.Str(failure), Rows: rows,
	})
}

func (d *toolCallDemo) renderCatalogGroup(key, title string, count int, rows func()) {
	summary := liveGallery("callIndexCount", map[string]any{"count": count})
	d.renderOverviewGroup(key, card.ToolCallOptions{
		Name: liveGallery(title), Icon: icons.Layers(), Summary: summary, ExpandedSummary: summary,
		Succeeded: prop.True, HideStatusText: prop.True,
	}, "", rows)
}

func (d *toolCallDemo) renderExercise(active bool) {
	c := ui.Current()
	ui.DynamicOn(c.Locale, func(locale string) {
		frame := d.overviewClock.toolFrame(active)

		text := func(k string) string { return galleryText(locale, k) }
		t := ui.Untrack(c.Theme)
		var nameWidth float32
		for _, key := range []string{"callTraceSearch", "callTraceRead", "callCommand", "callWriteName", "callPlanName", "callPermissionName"} {
			w := ui.ShapeRichText([]ui.Span{{Text: text(key)}}, style.Of(style.Font(t.Font), style.FontSize(13), style.FontWeight(600)), 0).Width
			nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
		}
		for _, row := range recordedToolHeads {
			w := ui.ShapeRichText([]ui.Span{{Text: text(row.nameKey())}}, style.Of(style.Font(t.Font), style.FontSize(13), style.FontWeight(600)), 0).Width
			nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
		}
		prefs := &d.iconSettings
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(780), style.MinWidth(0), style.Padding(16), style.Gap(14)).Children(func() {
			paragraph := func(k string) { ui.Text(text(k)).Style(style.FontSize(15), style.LineHeight(1.5)) }
			exerciseGroup := func(key string, count int, rows func()) {
				summary := galleryText(locale, "callGroupCount", map[string]any{"count": count})
				d.renderOverviewGroup("practice/"+key, card.ToolCallOptions{
					Name: prop.Str(text("callGroupName")), Icon: icons.Layers(), Summary: prop.Str(summary), ExpandedSummary: prop.Str(summary), Succeeded: prop.True, HideStatusText: prop.True,
				}, "", rows)
			}
			history := func(index int, name, summary string, icon *ui.SVG, catID string, elapsed time.Duration, detail string) {
				prefs.mountToolCall(catID, toolOpen(&d.history[index].open), card.ToolCallOptions{
					NameWidth: nameWidth, Name: prop.Str(text(name)), Summary: prop.Str(summary), Icon: icon, Succeeded: prop.True, Status: prop.Str(text("callDone")), Elapsed: prop.Str(toolCallElapsed(elapsed)),
					Detail: func() {
						var language string
						if name == "callCommand" {
							language = "sh"
						}
						d.history[index].input("cmd", language, summary)
						d.history[index].feedback("out", "", detail)
					},
				})
			}
			// Each invocation keeps the plan it recorded, including its own disclosure.
			plan := func(index int) {
				done := index + 2
				steps := exercisePlan(locale, done)
				var previous toolPlanSteps
				if index > 0 {
					previous = exercisePlan(locale, done-1)
				}
				prefs.mountToolCall("plan", toolOpen(&d.planOpen[index]), card.ToolCallOptions{
					NameWidth: nameWidth, Name: prop.Str(text("callPlanName")), Icon: icons.ListTodo(), Summary: prop.Str(steps.summary(locale, previous)),
					Status: prop.Str(text("callPlanRecorded")), Succeeded: prop.True, ResultMark: toolCallPlanMark(steps.completed(), len(steps)),
					Detail: func() { steps.render() },
				})
			}
			paragraph("callTraceIntro")
			exerciseGroup("inspect", 3, func() {
				history(0, "callTraceSearch", "TestExportOrder", icons.Search(), "search", 300*time.Millisecond, "tests/export/order_test.go:24")
				history(1, "callTraceRead", "tests/export/order_test.go", icons.FileText(), "read", 100*time.Millisecond, text("callTraceExpectation"))
				plan(0)
			})
			paragraph("callTraceFinding")
			exerciseGroup("history", 2, func() {
				history(2, "callCommand", "go test -race ./tests/export", icons.Terminal(), "command", 3*time.Minute+7*time.Second, "PASS · TestExportOrder")
				history(3, "callCommand", "go test -fuzz=FuzzExportOrder -fuzztime=26h ./tests/export", icons.Terminal(), "command", 26*time.Hour+4*time.Minute+12*time.Second, "PASS · FuzzExportOrder")
			})
			renderExecution := func(record *toolCallRecord, key string) {
				duration := toolCallExerciseShortRun
				if record.kind == callCheck && !record.started.IsZero() {
					duration = 12 * time.Second
				}
				elapsedTime := ui.NewSignal(duration)
				if !record.started.IsZero() {
					frame.drive(func(now time.Time, _ bool) time.Duration {
						elapsed := min(duration, now.Sub(record.started))
						elapsedTime.Set(elapsed)
						return min(duration-elapsed, 100*time.Millisecond-elapsed%(100*time.Millisecond))
					})
				}
				type execution struct {
					head            card.ToolCallOptions
					preface, result string
				}
				view := ui.NewMemo(func() *execution {
					elapsed := elapsedTime.Get()
					running := elapsed < duration
					o := card.ToolCallOptions{NameWidth: nameWidth, Name: prop.Str(text("callCommand")), Summary: prop.Str("go test ./tests/export"), Icon: icons.Terminal(), BusyIconAccent: prefs.readBusyAccent, Status: prop.Str(text("callDone")), Elapsed: prop.Str(toolCallElapsed(duration))}
					preface, result := "callCheckIntro", "callCheckOutput"
					failed := false
					switch record.kind {
					case callFail:
						preface, result = "callFailIntro", "callFailOutput"
						o.Status, failed = prop.Str(text("callError")), true
					case callWrite:
						result = "callWriteOutput"
						o.Name, o.Icon, o.Summary = prop.Str(text("callWriteName")), icons.FilePenLine(), prop.Str("notes/review.md")
					}
					if running {
						failed = false
						o.Busy, o.Status, o.Elapsed = prop.True, prop.Str(text("callBusy")), prop.Str(toolCallElapsed(elapsed))
						o.HideStatusText = prop.True
						if elapsed < 700*time.Millisecond {
							result = "callStarting"
							if record.kind == callCheck || record.kind == callFail {
								o.Summary = prop.Str("go test")
							}
						} else {
							result = []string{"callCheckProgress", "callCheckProgress", "callWriteProgress"}[record.kind]
						}
					}
					o.Failed = prop.Flag(failed)
					o.Succeeded = prop.Flag(!running && !failed)
					return &execution{o, preface, result}
				})
				catID := "command"
				if record.kind == callWrite {
					catID = "edit"
				}
				o := toolReceipt(func() card.ToolCallOptions { return view.Get().head })
				o.Detail = func() {
					language := "sh"
					if record.kind == callWrite {
						language = ""
					}
					record.reader.sourceBlock("cmd", o.Summary, true, codeblock.Options{Language: prop.Str(language), Title: prop.Str(text("callInputBlock"))})
					ui.Show(func() bool { return view.Get().result == "callStarting" }, func() {
						toolCallNotice(text("callFeedbackBlock"), text("callAwaitingOutput"))
					}, func() {
						record.reader.sourceBlock("out", func() string {
							if o.Busy() {
								return text(view.Get().result)
							}
							switch record.kind {
							case callCheck:
								return "PASS · TestExportOrder\nok   tests/export"
							case callFail:
								return "FAIL · TestExportOrder\nwant: [B A]\n got: [A B]\nexit status 1"
							default:
								return "+ " + text("callCheckOutput")
							}
						}, false, codeblock.Options{Title: prop.Str(text("callFeedbackBlock"))})
					})
					if record.kind != callWrite {
						ui.Show(func() bool { return !o.Busy() }, func() {
							code := 0
							if record.kind == callFail {
								code = 1
							}
							toolCallExit(code)
						})
					}
				}
				open := toolOpen(&record.expanded)
				if record.kind == callWrite {
					prefs.mountToolCall(catID, open, o)
					return
				}
				ui.Text(text(view.Peek().preface)).Style(style.FontSize(15), style.LineHeight(1.5))
				summary := galleryText(locale, "callGroupCount", map[string]any{"count": 1})
				if d.groups == nil {
					d.groups = make(map[string]*card.ToolGroupState)
				}
				groupKey := "practice/" + key
				if d.groups[groupKey] == nil {
					d.groups[groupKey] = &card.ToolGroupState{}
				}
				prefs.mountToolGroup("", d.groups[groupKey], card.ToolGroupOptions{Header: card.ToolCallOptions{
					Name: prop.Str(text("callGroupName")), Icon: icons.Layers(), Summary: prop.Str(summary), ExpandedSummary: prop.Str(summary), Busy: o.Busy, Status: o.Status, HideStatusText: prop.True,
				}, FailureText: func() string {
					if o.Failed() {
						return galleryText(locale, "callGroupFailures", map[string]any{"count": 1})
					}
					return ""
				}, Rows: func() { prefs.mountToolCall(catID, open, o) }})
				ui.Show(func() bool { return !o.Busy() }, func() { ui.Text(text(view.Peek().result)).Style(style.FontSize(14), style.LineHeight(1.5)) })
			}
			renderExecution(&d.initial, "initial")
			count := ui.NewSignal(len(d.events))
			ui.For(func() []int { return rowIndices(count.Get()) }, intKey, func(i int) {
				record := d.events[i]
				key := fmt.Sprintf("event-%d", i)
				ui.Column().Key(key).Style(style.Width(style.Fill), style.Gap(7)).Children(func() {
					switch record.kind {
					case callPlan:
						exerciseGroup(key, 1, func() { plan(record.planIndex) })
					case callPermission:
						paragraph("callWriteIntro")
						decision := ui.NewSignal(record.decision)
						options := toolReceipt(func() card.ToolCallOptions {
							_ = decision.Get()
							pending := record.decision == ""
							label, outcome := record.decision, "approved"
							if pending {
								label, outcome = "callWaiting", "waiting"
							} else if record.decision == "callDenied" {
								outcome = "denied"
							}
							options := card.ToolCallOptions{NameWidth: nameWidth, Name: prop.Str(text("callPermissionName")), Summary: prop.Str("notes/review.md"),
								Icon: icons.Shield(), BusyIconAccent: prefs.readBusyAccent, Status: prop.Str(text(label)), CompactStatus: prop.Str(toolCallCompactStatus(locale, label)),
								Detail: func() {
									proposal := permissionProposal{
										description: prop.Str(text("callWriteContent")), targetLabel: prop.Str(text("callApprovalFile")), target: "notes/review.md",
										title: prop.Str(text("callApprovalNoteBlock")), language: "markdown", body: text("callCheckOutput"), wrap: true,
									}
									proposal.render(&record.reader)
									ui.Show(func() bool { return decision.Get() == "" }, func() {
										ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.44))).AccessHidden(true)
										permissionDecisions(func(allow bool) {
											if record.decision != "" {
												return
											}
											record.expanded.Set(false)
											record.decision = "callDenied"
											if allow {
												record.decision = "callApprovalAllowedOnce"
												record.result = &toolCallRecord{kind: callWrite, started: frame.now()}
											}
											decision.Set(record.decision)
										})
									})
								},
							}
							applyToolCallOutcome(&options, outcome)
							return options
						})
						running := ui.NewSignal(false)
						tick := frame.drive(func(now time.Time, _ bool) time.Duration {
							if record.result == nil {
								return 0
							}
							remaining := record.result.started.Add(toolCallExerciseShortRun).Sub(now)
							running.Set(remaining > 0)
							return remaining
						})
						ui.Watch(decision.Get, func(_, _ string) { tick() })
						header := toolReceipt(func() card.ToolCallOptions {
							label := decision.Get()
							pending := label == ""
							if pending {
								label = "callWaiting"
							}
							summary := galleryText(locale, "callGroupRequests", map[string]any{"count": 1})
							writeRunning := false
							if record.result != nil {
								summary = galleryText(locale, "callGroupCount", map[string]any{"count": 1})

								writeRunning = running.Get()
								label = "callDone"
								if writeRunning {
									label = "callBusy"
								}
							}
							return card.ToolCallOptions{
								Name: prop.Str(text("callPermissionName")), Icon: icons.Layers(), Summary: prop.Str(summary), ExpandedSummary: prop.Str(summary),
								Status: prop.Str(text(label)), Attention: prop.Flag(pending), Busy: prop.Flag(writeRunning), Succeeded: prop.Flag(!pending && !writeRunning), HideStatusText: prop.True,
							}
						})
						d.renderOverviewGroup("practice/"+key, header, "", func() {
							prefs.mountToolCall("interaction", record.expanded, options)
							ui.Show(textEquals(decision, "callApprovalAllowedOnce"), func() { renderExecution(record.result, key) })
						})
						ui.Show(func() bool { return decision.Get() == "callApprovalAllowedOnce" && !running.Get() }, func() {
							ui.Text(text("callWriteOutput")).Style(style.FontSize(14), style.LineHeight(1.5))
						})
					default:
						renderExecution(record, key)
					}
				})
			})
			ui.Divider()
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(5)).Children(func() {
				for i, k := range []string{"callCheckAction", "callFailAction", "callWriteAction"} {
					button.Button(text(k), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
						if i == callWrite {
							d.events = append(d.events, &toolCallRecord{kind: callPermission, expanded: ui.NewSignal(true)})
						} else {
							d.events = append(d.events, &toolCallRecord{kind: i, started: frame.now()})
						}
						count.Set(len(d.events))
					})
				}
				button.Button(text("callPlanAction"), button.Options{Style: button.Style{
					Size: button.Small, Variant: button.Quiet}}).Disabled(func() bool { _ = count.Get(); return d.planUpdates+2 >= len(exerciseTaskKeys) }).OnClick(func() {
					d.planUpdates++
					d.events = append(d.events, &toolCallRecord{kind: callPlan, planIndex: d.planUpdates})
					count.Set(len(d.events))
				})
			})
		})
	})
}

func (s *State) toolCallOwner() *toolCallDemo {
	if !s.Browser.ModuleStageOnly {
		return &s.toolCall
	}
	if s.toolCallModule == nil {
		s.toolCallModule = &toolCallDemo{}
	}
	return s.toolCallModule
}

func toolCallOverviewEntry() CatalogEntry {
	entry := toolCallEntry(750, "tool-call", "callOverviewSection", "tool_call.go", func(s *State) { s.toolCallOwner().renderStage(s.documentStageActive()) })
	preview := entry.sections
	entry.sections = func(s *State) documentDetail {
		if s.Browser.ModuleStageOnly {
			return preview(s)
		}
		return documentDetail{Stages: s.toolCall.stages(s.locale, func() { s.documentState().jump("cases") }, s.documentStageActive())}
	}
	return entry
}

func toolCallSettingsEntry() CatalogEntry {
	entry := toolCallEntry(755, "tool-call-icon-colors", "callIconSettingsTitle", "tool_call_settings.go", func(s *State) { s.toolCallOwner().iconSettings.render() })
	entry.sections = func(s *State) documentDetail {
		return documentDetail{Stages: []documentStage{{ID: "invocation", Title: galleryText(s.locale, "callIconSettingsTitle"), HeadingInBody: true, DirectStage: true, Preview: func(_ float32) {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() { s.toolCallOwner().iconSettings.render() })
		}}}}
	}
	return entry
}

func toolCallEntry(index int, id, sectionKey, sourceFile string, body func(*State)) CatalogEntry {
	prefix := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", prefix+"_name")
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", prefix+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "工具调用", Topic: "tool-call", Guide: "tool-call", sourceFile: sourceFile, Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail {
			return documentDetail{Stages: []documentStage{{ID: "invocation", Title: galleryText(s.locale, sectionKey), DirectStage: true, Preview: func(width float32) {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() { body(s) })
			}}}}
		},
		customRender: func(s *State, d demoSize) { body(s) },
	}
}
