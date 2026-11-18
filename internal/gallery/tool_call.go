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

type toolCallDemo struct {
	source    string
	family    string
	reference string
	replay    map[string]*sessionRowState

	commandApproval commandApprovalReplay
	history         [4]sessionRowState
	initial         toolCallRecord
	planOpen        [4]bool
	planUpdates     int
	events          []*toolCallRecord
}

type toolCallRecord struct {
	reader    sessionRowState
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

func toolCallElapsed(elapsed time.Duration) string {
	if elapsed >= time.Minute {
		return timer.FormatDuration(elapsed, timer.Clock)
	}
	tenths := max(0, elapsed) / (100 * time.Millisecond)
	return fmt.Sprintf("%d.%d s", tenths/10, tenths%10)
}

func (d *toolCallDemo) render(c *ui.Context) {
	if d.source == "" {
		d.source = "families"
		d.family = "native"
		d.reference = "session"
	}
	text := func(k string) string { return galleryText(c.Locale(), k) }
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(6).Children(func() {
		ui.Column(c.Key("navigation")).FillWidth().Padding(0, 16).Gap(8).AlignItems(ui.Start).Children(func() {
			segmented.Segmented(c.Key("source"), &d.source, []segmented.SegmentOption{
				{ID: "families", Label: text("callFamilies")},
				{ID: "reference", Label: text("callReferences")},
			}, segmented.SegmentedOptions{Size: button.Small, Label: text("callSessionSource")})
			if d.source == "families" {
				segmented.Segmented(c.Key("family"), &d.family, []segmented.SegmentOption{
					{ID: "native", Label: text("callFamilyNative")},
					{ID: "semantic", Label: text("callFamilySemantic")},
					{ID: "host", Label: text("callFamilyHost")},
				}, segmented.SegmentedOptions{Size: button.Small, Label: text("callFamilies")})
			} else {
				segmented.Segmented(c.Key("reference"), &d.reference, []segmented.SegmentOption{
					{ID: "session", Label: text("callSessionHistory")},
					{ID: "directory", Label: text("callSessionDirectory")},
					{ID: "inventory", Label: text("callSessionInventory")},
					{ID: "authored", Label: text("callInventoryAuthored")},
				}, segmented.SegmentedOptions{Size: button.Small, Label: text("callReferences")})
			}
		})
		switch {
		case d.source == "reference" && d.reference == "session":
			d.renderSession(c.Key("session"), menuSession)
		case d.source == "reference" && d.reference == "directory":
			d.renderSession(c.Key("directory"), directorySession)
		default:
			d.renderInventory(c.Key("inventory"))
		}
	})
}

func (d *toolCallDemo) renderExercise(c *ui.Context) {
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
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Padding(16).Gap(14).Children(func() {
		paragraph := func(k string) { ui.Text(c, text(k)).FontSize(15).LineHeight(1.5) }
		history := func(index int, name, summary string, icon *ui.SVG, elapsed time.Duration, detail string) {
			card.ToolCall(c.Key(summary), &d.history[index].open, card.ToolCallOptions{
				NameWidth: nameWidth, Name: text(name), Summary: summary, Icon: icon, Succeeded: true, Status: text("callDone"), Elapsed: toolCallElapsed(elapsed),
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
		tasks := [...]string{"callTaskLocate", "callTaskOrder", "callTaskRace", "callTaskFuzz", "callTaskVerify"}
		plan := func(index int) {
			done := index + 2
			summary := fmt.Sprintf("%s · %d/%d", text("callPlanTitle"), done, len(tasks))
			card.ToolCall(c.Key(fmt.Sprintf("plan-%d", index)), &d.planOpen[index], card.ToolCallOptions{
				NameWidth: nameWidth, Name: text("callPlanName"), Icon: icons.ListTodo(), Summary: summary,
				Status: text("callPlanRecorded"), Succeeded: true,
				ResultMark: toolCallPlanMark(c, done, len(tasks)),
				Detail: func() {
					for i, key := range tasks {
						mark, state := icons.Circle(), text("callTaskPending")
						if i < done {
							mark, state = icons.CircleCheck(), text("callDone")
						}
						ui.Row(c).Gap(7).AlignItems(ui.Center).Label(text(key) + " · " + state).Children(func() {
							ui.Icon(c, mark).Size(13, 13).TextColor(t.TextMuted).AccessHidden(true)
							ui.Text(c, text(key)).FontSize(12)
						})
					}
				},
			})
		}
		paragraph("callTraceIntro")
		ui.Column(c).FillWidth().Gap(5).Children(func() {
			history(0, "callTraceSearch", "TestExportOrder", icons.Search(), 300*time.Millisecond, "tests/export/order_test.go:24")
			history(1, "callTraceRead", "tests/export/order_test.go", icons.FileText(), 100*time.Millisecond, text("callTraceExpectation"))
			plan(0)
		})
		paragraph("callTraceFinding")
		ui.Column(c).FillWidth().Gap(5).Children(func() {
			history(2, "callCommand", "go test -race ./tests/export", icons.Terminal(), 3*time.Minute+7*time.Second, "PASS · TestExportOrder")
			history(3, "callCommand", "go test -fuzz=FuzzExportOrder -fuzztime=26h ./tests/export", icons.Terminal(), 26*time.Hour+4*time.Minute+12*time.Second, "PASS · FuzzExportOrder")
		})
		renderExecution := func(record *toolCallRecord) {
			now := c.Now()
			elapsed := now.Sub(record.started)
			duration := 2400 * time.Millisecond
			if record.kind == callCheck && !record.started.IsZero() {
				duration = 12 * time.Second
			}
			running := !record.started.IsZero() && elapsed < duration
			o := card.ToolCallOptions{NameWidth: nameWidth, Name: text("callCommand"), Summary: "go test ./tests/export", Icon: icons.Terminal(), Status: text("callDone"), Elapsed: toolCallElapsed(duration)}
			preface, result := "callCheckIntro", "callCheckOutput"
			switch record.kind {
			case callFail:
				preface, result = "callFailIntro", "callFailOutput"
				o.Status, o.Failed = text("callError"), true
			case callWrite:
				result = "callWriteOutput"
				o.Name, o.Icon, o.Summary = text("callWriteName"), icons.FilePenLine(), "notes/review.md"
			}
			if running {
				o.Busy, o.Failed, o.Status, o.Elapsed = true, false, text("callBusy"), toolCallElapsed(elapsed)
				o.HideStatusText = true
				c.After(100*time.Millisecond - elapsed%(100*time.Millisecond))
				if elapsed < 700*time.Millisecond {
					result = "callStarting"
					if record.kind == callCheck || record.kind == callFail {
						o.Summary = "go test"
					}
					c.After(700*time.Millisecond - elapsed)
				} else {
					result = []string{"callCheckProgress", "callCheckProgress", "callWriteProgress"}[record.kind]
				}
				c.After(duration - elapsed)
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
			}
			card.ToolCall(c.Key("execution"), &record.expanded, o)
			if !running {
				ui.Text(c, text(result)).FontSize(14).LineHeight(1.5)
			}
		}
		renderExecution(&d.initial)
		for i, record := range d.events {
			c.Key(fmt.Sprintf("event-%d", i))
			ui.Column(c).FillWidth().Gap(5).Children(func() {
				switch record.kind {
				case callPlan:
					plan(record.planIndex)
				case callPermission:
					paragraph("callWriteIntro")
					pending := record.decision == ""
					label, outcome := record.decision, "approved"
					if pending {
						label, outcome = "callWaiting", "waiting"
					} else if record.decision == "callDenied" {
						outcome = "denied"
					}
					options := card.ToolCallOptions{NameWidth: nameWidth, Name: text("callPermissionName"), Summary: "notes/review.md",
						Icon: icons.Shield(), Status: text(label),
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
									d.events = append(d.events, &toolCallRecord{kind: callWrite, started: c.Now()})
								} else {
									record.decision = "callDenied"
								}
							})
						}
					}
					card.ToolCall(c.Key("permission"), &record.expanded, options)
				default:
					renderExecution(record)
				}
			})
		}
		ui.Divider(c)
		ui.Row(c).FillWidth().Wrap().Gap(5).Children(func() {
			for i, k := range []string{"callCheckAction", "callFailAction", "callWriteAction"} {
				button.Button(c, text(k), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
					if i == callWrite {
						d.events = append(d.events, &toolCallRecord{kind: callPermission, expanded: true})
					} else {
						d.events = append(d.events, &toolCallRecord{kind: i, started: c.Now()})
					}
				})
			}
			button.Button(c, text("callPlanAction"), button.ButtonOptions{Style: button.ButtonStyle{
				Size: button.Small, Variant: button.Quiet, Disabled: d.planUpdates+2 >= len(tasks),
			}}).OnClick(func() {
				d.planUpdates++
				d.events = append(d.events, &toolCallRecord{kind: callPlan, planIndex: d.planUpdates})
			})
		})
	})
}

func toolCallEntry(index int, id, sectionKey string, body func(*State, *ui.Context)) CatalogEntry {
	prefix := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", prefix+"_name")
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", prefix+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "工具调用", Doc: "tool-call", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "invocation", Title: galleryText(s.locale, sectionKey), Body: func(c *ui.Context, width float32) { body(s, c) }}}
		},
		render: func(s *State, c *ui.Context, d demoSize) { body(s, c) },
	}
}
