package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/timer"
)

type toolReplayFrame struct {
	now    time.Time
	active bool
}

func (frame toolReplayFrame) after(c *ui.Context, delay time.Duration) {
	if frame.active {
		c.After(delay)
	}
}

func (clock *stageClock) toolFrame(c *ui.Context, active bool) toolReplayFrame {
	active = active && !c.WindowHidden()
	return toolReplayFrame{now: clock.now(c.Now(), active), active: active}
}

type toolCallDemo struct {
	overviewClock stageClock
	page          string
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
	planOpen        [4]bool
	planUpdates     int
	events          []*toolCallRecord
}

type toolCallRecord struct {
	reader    sessionRowState
	result    *toolCallRecord
	kind      int
	expanded  bool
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
	if elapsed >= time.Minute {
		formatted := timer.FormatDuration(elapsed, timer.Clock)
		if elapsed < 10*time.Minute && strings.HasPrefix(formatted, "0") {
			return formatted[1:]
		}
		return formatted
	}
	tenths := max(0, elapsed) / (100 * time.Millisecond)
	return fmt.Sprintf("%d.%d s", tenths/10, tenths%10)
}

var toolCallFamilies = [...]struct{ id, title string }{
	{"native", "callFamilyNative"},
	{"semantic", "callFamilySemantic"},
	{"host", "callFamilyHost"},
}

func (d *toolCallDemo) navigation(c *ui.Context) {
	options := make([]segmented.SegmentOption, 0, len(toolCallFamilies)+1)
	for _, family := range toolCallFamilies {
		options = append(options, segmented.SegmentOption{ID: family.id, Label: galleryText(c.Locale(), family.title)})
	}
	options = append(options, segmented.SegmentOption{ID: "index", Label: galleryText(c.Locale(), "callCardIndex")})
	segmented.Segmented(c.Key("page"), &d.page, options, segmented.Options{
		Size: button.Small, Label: galleryText(c.Locale(), "callOverviewSection"),
	})
}

func (d *toolCallDemo) stages(locale string, jumpToCases func(), active bool) []documentStage {
	if d.page == "" {
		d.page = "native"
	}
	stages := []documentStage{{ID: "invocation", Title: galleryText(locale, "callOverviewSection"), DirectStage: true,
		Preview: func(c *ui.Context, _ float32) {
			d.fileDrawer.render(c)
			d.overviewClock.toolFrame(c, active)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
				d.navigation(c)
				if d.page == "index" && jumpToCases != nil {
					button.Button(c.Key("cases-link"), galleryText(c.Locale(), "callSessionCases"), button.Options{
						Icon: icons.ArrowDown(), Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(jumpToCases)
				}
			})
		},
	}}
	if d.page == "index" {
		return append(stages,
			documentStage{ID: "index", Title: galleryText(locale, "callIndexRecords"), DirectStage: true, Preview: func(c *ui.Context, _ float32) { d.renderInventory(c) }},
			documentStage{ID: "cases", Title: galleryText(locale, "callSessionCases"), DirectStage: true, Preview: func(c *ui.Context, _ float32) { d.renderCases(c, active) }},
		)
	}
	if r := d.dispatch.current(); d.page == "host" && r != nil && d.dispatch.Session == r.Envelope.TargetID {
		return append(stages, documentStage{ID: "receiving-session", Title: r.Envelope.Target, DirectStage: true, Preview: func(c *ui.Context, _ float32) {
			d.renderCatalogGroup(c, "received/"+r.Envelope.ID, "callSectionDispatch", 1, func() { d.renderReceivedDispatch(c, r) })
		}})
	}
	var width float32
	for section, spec := range toolCatalogSections {
		if spec.family != d.page {
			continue
		}
		stages = append(stages, documentStage{ID: spec.title, Title: galleryText(locale, spec.title), HeadingInBody: true, DirectStage: true, Preview: func(c *ui.Context, _ float32) {
			if width == 0 {
				width = toolCatalogNameWidth(c, spec.family)
			}
			count := 0
			for _, h := range recordedToolHeads {
				if int(h.section) == section && !isTopLevelToolCard(h.key) {
					count++
				}
			}
			frame := d.overviewClock.toolFrame(c, active)
			d.renderCatalogGroup(c, "family/"+spec.title, spec.title, count, func() {
				for _, h := range recordedToolHeads {
					if int(h.section) != section || isTopLevelToolCard(h.key) {
						continue
					}
					d.renderMaterial(c, h, width, true, frame)
					if h.key == "callCommand" {
						d.commandOutput.render(c, width, &d.iconSettings, frame)
					}
					if h.key == "callHeadApproach" {
						d.summary.render(c, width, &d.iconSettings, frame)
					}
				}
			})
			if section == int(humanEvents) {
				d.renderStandaloneQuestions(c, width, true, frame)
			}
			if section == int(sessionEvents) {
				d.renderContextReceipts(c, width, true, frame)
			}
		}})
	}
	return stages
}

func (d *toolCallDemo) render(c *ui.Context) { d.renderStage(c, true) }

func (d *toolCallDemo) renderStage(c *ui.Context, active bool) {
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(18).Children(func() {
		for i, section := range d.stages(c.Locale(), nil, active) {
			ui.Column(c.Key(section.ID)).FillWidth().MinWidth(0).Gap(7).Children(func() {
				if i > 0 && !section.HeadingInBody {
					ui.Text(c, section.Title).Role(ui.RoleHeading).FontSize(12).FontWeight(500).TextColor(c.Theme().TextMuted)
				}
				section.Preview(c, 0)
			})
		}
	})
}

func (d *toolCallDemo) renderCases(c *ui.Context, active bool) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	if d.selectedCase == "" {
		d.selectedCase = "session"
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(12).Children(func() {
		segmented.Segmented(c.Key("case"), &d.selectedCase, []segmented.SegmentOption{
			{ID: "session", Label: text("callSessionHistory")},
			{ID: "directory", Label: text("callSessionDirectory")},
			{ID: "practice", Label: text("callInventoryExercises")},
		}, segmented.Options{Size: button.Small, Label: text("callSessionCases")})
		switch d.selectedCase {
		case "directory":
			d.renderSession(c.Key("directory"), directorySession)
		case "practice":
			d.renderExercise(c.Key("practice"), active)
		default:
			d.renderSession(c.Key("session"), menuSession)
		}
	})
}

func (d *toolCallDemo) renderOverviewGroup(c *ui.Context, key string, head card.ToolCallOptions, failure string, rows func()) {
	if d.groups == nil {
		d.groups = make(map[string]*card.ToolGroupState)
	}
	group := d.groups[key]
	if group == nil {
		group = &card.ToolGroupState{}
		d.groups[key] = group
	}
	card.ToolGroup(c.Key(key), group, card.ToolGroupOptions{
		Header: head, Style: d.iconSettings.selectedGroupStyle(), FailureText: failure, Rows: rows,
	})
}

func (d *toolCallDemo) renderCatalogGroup(c *ui.Context, key, title string, count int, rows func()) {
	summary := galleryText(c.Locale(), "callIndexCount", map[string]any{"count": count})
	d.renderOverviewGroup(c, key, card.ToolCallOptions{
		Name: galleryText(c.Locale(), title), Icon: icons.Layers(), Summary: summary, ExpandedSummary: summary,
		Succeeded: true, HideStatusText: true,
	}, "", rows)
}

func (d *toolCallDemo) renderExercise(c *ui.Context, active bool) {
	frame := d.overviewClock.toolFrame(c, active)
	now := frame.now
	text := func(k string) string { return galleryText(c.Locale(), k) }
	t := c.Theme()
	var nameWidth float32
	for _, key := range []string{"callTraceSearch", "callTraceRead", "callCommand", "callWriteName", "callPlanName", "callPermissionName"} {
		w, _ := c.MeasureText(0, ui.Span{Text: text(key), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	for _, row := range recordedToolHeads {
		w, _ := c.MeasureText(0, ui.Span{Text: text(row.nameKey()), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	prefs := &d.iconSettings
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Padding(16).Gap(14).Children(func() {
		paragraph := func(k string) { ui.Text(c, text(k)).FontSize(15).LineHeight(1.5) }
		exerciseGroup := func(key string, count int, rows func()) {
			summary := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": count})
			d.renderOverviewGroup(c, "practice/"+key, card.ToolCallOptions{
				Name: text("callGroupName"), Icon: icons.Layers(), Summary: summary, ExpandedSummary: summary, Succeeded: true, HideStatusText: true,
			}, "", rows)
		}
		history := func(index int, name, summary string, icon *ui.SVG, catID string, elapsed time.Duration, detail string) {
			card.ToolCall(c.Key(summary), &d.history[index].open, card.ToolCallOptions{
				Style:     prefs.selectedCardStyle(),
				NameWidth: nameWidth, Name: text(name), Summary: summary, Icon: icon, IconColor: prefs.colorForCategory(c, catID), Succeeded: true, Status: text("callDone"), Elapsed: toolCallElapsed(elapsed),
				Detail: func() {
					var language string
					if name == "callCommand" {
						language = "sh"
					}
					d.history[index].input(c, "cmd", language, summary)
					d.history[index].feedback(c, "out", "", detail)
				},
			})
		}
		// Each invocation keeps the plan it recorded, including its own disclosure.
		plan := func(index int) {
			done := index + 2
			steps := exercisePlan(c.Locale(), done)
			var previous toolPlanSteps
			if index > 0 {
				previous = exercisePlan(c.Locale(), done-1)
			}
			card.ToolCall(c.Key(fmt.Sprintf("plan-%d", index)), &d.planOpen[index], card.ToolCallOptions{
				Style:     prefs.selectedCardStyle(),
				NameWidth: nameWidth, Name: text("callPlanName"), Icon: icons.ListTodo(), IconColor: prefs.colorForCategory(c, "plan"), Summary: steps.summary(c.Locale(), previous),
				Status: text("callPlanRecorded"), Succeeded: true, ResultMark: toolCallPlanMark(c, steps.completed(), len(steps)),
				Detail: func() { steps.render(c) },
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
			elapsed := now.Sub(record.started)
			duration := toolCallExerciseShortRun
			if record.kind == callCheck && !record.started.IsZero() {
				duration = 12 * time.Second
			}
			running := !record.started.IsZero() && elapsed < duration
			o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), NameWidth: nameWidth, Name: text("callCommand"), Summary: "go test ./tests/export", Icon: icons.Terminal(), IconColor: prefs.colorForCategory(c, "command"), BusyIconAccent: prefs.busyIconAccentEnabled(), Status: text("callDone"), Elapsed: toolCallElapsed(duration)}
			preface, result := "callCheckIntro", "callCheckOutput"
			switch record.kind {
			case callFail:
				preface, result = "callFailIntro", "callFailOutput"
				o.Status, o.Failed = text("callError"), true
			case callWrite:
				result = "callWriteOutput"
				o.Name, o.Icon, o.IconColor, o.Summary = text("callWriteName"), icons.FilePenLine(), prefs.colorForCategory(c, "edit"), "notes/review.md"
			}
			if running {
				o.Busy, o.Failed, o.Status, o.Elapsed = true, false, text("callBusy"), toolCallElapsed(elapsed)
				o.HideStatusText = true
				frame.after(c, 100*time.Millisecond-elapsed%(100*time.Millisecond))
				if elapsed < 700*time.Millisecond {
					result = "callStarting"
					if record.kind == callCheck || record.kind == callFail {
						o.Summary = "go test"
					}
					frame.after(c, 700*time.Millisecond-elapsed)
				} else {
					result = []string{"callCheckProgress", "callCheckProgress", "callWriteProgress"}[record.kind]
				}
				frame.after(c, duration-elapsed)
			}
			o.Succeeded = !running && !o.Failed
			o.Detail = func() {
				language := "sh"
				if record.kind == callWrite {
					language = ""
				}
				record.reader.input(c, "cmd", language, o.Summary)
				if running && result == "callStarting" {
					toolCallNotice(c, text("callFeedbackBlock"), text("callAwaitingOutput"))
					return
				}
				output := text(result)
				if !running {
					switch record.kind {
					case callCheck:
						output = "PASS · TestExportOrder\nok   tests/export"
					case callFail:
						output = "FAIL · TestExportOrder\nwant: [B A]\n got: [A B]\nexit status 1"
					case callWrite:
						output = "+ " + text("callCheckOutput")
					}
				}
				record.reader.feedback(c, "out", "", output)
				if !running && record.kind != callWrite {
					code := 0
					if record.kind == callFail {
						code = 1
					}
					toolCallExit(c, code)
				}
			}
			if record.kind != callWrite {
				ui.Text(c, text(preface)).FontSize(15).LineHeight(1.5)
				failure := ""
				if o.Failed {
					failure = galleryText(c.Locale(), "callGroupFailures", map[string]any{"count": 1})
				}
				summary := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": 1})
				d.renderOverviewGroup(c, "practice/"+key, card.ToolCallOptions{
					Name: text("callGroupName"), Icon: icons.Layers(), Summary: summary, ExpandedSummary: summary,
					Busy: running, Status: o.Status, HideStatusText: true,
				}, failure, func() { card.ToolCall(c.Key("execution"), &record.expanded, o) })
			} else {
				card.ToolCall(c.Key("execution"), &record.expanded, o)
			}
			if !running && record.kind != callWrite {
				ui.Text(c, text(result)).FontSize(14).LineHeight(1.5)
			}
		}
		renderExecution(&d.initial, "initial")
		for i, record := range d.events {
			key := fmt.Sprintf("event-%d", i)
			ui.Column(c.Key(key)).FillWidth().Gap(7).Children(func() {
				switch record.kind {
				case callPlan:
					exerciseGroup(key, 1, func() { plan(record.planIndex) })
				case callPermission:
					paragraph("callWriteIntro")
					pending := record.decision == ""
					label, outcome := record.decision, "approved"
					if pending {
						label, outcome = "callWaiting", "waiting"
					} else if record.decision == "callDenied" {
						outcome = "denied"
					}
					options := card.ToolCallOptions{Style: prefs.selectedCardStyle(), NameWidth: nameWidth, Name: text("callPermissionName"), Summary: "notes/review.md",
						Icon: icons.Shield(), IconColor: prefs.colorForCategory(c, "interaction"), BusyIconAccent: prefs.busyIconAccentEnabled(), Status: text(label), CompactStatus: toolCallCompactStatus(c.Locale(), label),
						Detail: func() {
							proposal := permissionProposal{
								description: text("callWriteContent"), targetLabel: text("callApprovalFile"), target: "notes/review.md",
								title: text("callApprovalNoteBlock"), language: "markdown", body: text("callCheckOutput"), wrap: true,
							}
							proposal.render(c, &record.reader)
						},
					}
					applyToolCallOutcome(c, &options, outcome)
					if pending && record.expanded {
						options.Actions = func() {
							permissionDecisions(c, func(allow bool) {
								if record.decision != "" {
									return
								}
								record.expanded = false
								if allow {
									record.decision = "callApprovalAllowedOnce"
									record.result = &toolCallRecord{kind: callWrite, started: now}
								} else {
									record.decision = "callDenied"
								}
							})
						}
					}
					summary := galleryText(c.Locale(), "callGroupRequests", map[string]any{"count": 1})
					writeRunning := false
					if record.result != nil {
						summary = galleryText(c.Locale(), "callGroupCount", map[string]any{"count": 1})
						remaining := record.result.started.Add(toolCallExerciseShortRun).Sub(now)
						writeRunning = remaining > 0
						label = "callDone"
						if writeRunning {
							label = "callBusy"
							// The approval group may close while its write is still running.
							frame.after(c, remaining)
						}
					}
					d.renderOverviewGroup(c, "practice/"+key, card.ToolCallOptions{
						Name: text("callPermissionName"), Icon: icons.Layers(), Summary: summary, ExpandedSummary: summary,
						Status: text(label), Attention: pending, Busy: writeRunning, Succeeded: !pending && !writeRunning, HideStatusText: true,
					}, "", func() {
						card.ToolCall(c.Key("permission"), &record.expanded, options)
						if record.result != nil {
							renderExecution(record.result, key)
						}
					})
					if record.result != nil && !writeRunning {
						ui.Text(c, text("callWriteOutput")).FontSize(14).LineHeight(1.5)
					}
				default:
					renderExecution(record, key)
				}
			})
		}
		ui.Divider(c)
		ui.Row(c).FillWidth().Wrap().Gap(5).Children(func() {
			for i, k := range []string{"callCheckAction", "callFailAction", "callWriteAction"} {
				button.Button(c, text(k), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
					if i == callWrite {
						d.events = append(d.events, &toolCallRecord{kind: callPermission, expanded: true})
					} else {
						d.events = append(d.events, &toolCallRecord{kind: i, started: now})
					}
				})
			}
			button.Button(c, text("callPlanAction"), button.Options{Style: button.Style{
				Size: button.Small, Variant: button.Quiet, Disabled: d.planUpdates+2 >= len(exerciseTaskKeys),
			}}).OnClick(func() {
				d.planUpdates++
				d.events = append(d.events, &toolCallRecord{kind: callPlan, planIndex: d.planUpdates})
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
	entry := toolCallEntry(750, "tool-call", "callOverviewSection", "tool_call.go", func(s *State, c *ui.Context) { s.toolCallOwner().renderStage(c, s.documentStageActive()) })
	preview := entry.sections
	entry.sections = func(s *State) documentDetail {
		if s.Browser.ModuleStageOnly {
			return preview(s)
		}
		return documentDetail{Stages: s.toolCall.stages(s.locale, func() { s.documentState().Pending = "cases" }, s.documentStageActive())}
	}
	return entry
}

func toolCallSettingsEntry() CatalogEntry {
	entry := toolCallEntry(755, "tool-call-icon-colors", "callIconSettingsTitle", "tool_call_settings.go", func(s *State, c *ui.Context) { s.toolCallOwner().iconSettings.render(c) })
	entry.sections = func(s *State) documentDetail {
		return documentDetail{Stages: []documentStage{{ID: "invocation", Title: galleryText(s.locale, "callIconSettingsTitle"), HeadingInBody: true, DirectStage: true, Preview: func(c *ui.Context, _ float32) {
			ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() { s.toolCallOwner().iconSettings.render(c) })
		}}}}
	}
	return entry
}

func toolCallEntry(index int, id, sectionKey, sourceFile string, body func(*State, *ui.Context)) CatalogEntry {
	prefix := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", prefix+"_name")
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", prefix+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "工具调用", Topic: "tool-call", Guide: "tool-call", sourceFile: sourceFile, Measure: MeasureReading, LivePreview: true, customPhoneFrame: true, frame: scrollFrame,
		sections: func(s *State) documentDetail {
			return documentDetail{Stages: []documentStage{{ID: "invocation", Title: galleryText(s.locale, sectionKey), DirectStage: true, Preview: func(c *ui.Context, width float32) {
				ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() { body(s, c) })
			}}}}
		},
		render: func(s *State, c *ui.Context, d demoSize) { body(s, c) },
	}
}
