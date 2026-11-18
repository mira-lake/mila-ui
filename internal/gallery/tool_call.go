package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/timer"
)

type toolCallDemo struct {
	historyOpen        [4]bool
	planUpdates        int
	planOpen           [4]bool
	scenario           int
	expanded, rejected bool
	started            time.Time
}

const (
	callCheck = iota
	callFail
	callWrite
)

func toolCallElapsed(elapsed time.Duration) string {
	if elapsed >= time.Minute {
		return timer.FormatDuration(elapsed, timer.Clock)
	}
	tenths := max(0, elapsed) / (100 * time.Millisecond)
	return fmt.Sprintf("%d.%d s", tenths/10, tenths%10)
}

func (d *toolCallDemo) render(c *ui.Context) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	now := c.Now()
	elapsed := now.Sub(d.started)
	duration := 2400 * time.Millisecond
	if d.scenario == callCheck && !d.started.IsZero() {
		duration = 12 * time.Second
	}
	running := !d.started.IsZero() && elapsed < duration
	waiting := d.scenario == callWrite && d.started.IsZero() && !d.rejected
	t := c.Theme()
	var nameWidth float32
	for _, key := range []string{"callTraceSearch", "callTraceRead", "callCommand", "callWriteName", "callPlanName"} {
		w, _ := c.MeasureText(0, ui.Span{Text: text(key), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: text("callCommand"), Summary: "go test ./tests/export", Icon: icons.Terminal(), Status: text("callDone"), StatusIcon: icons.Check(), Elapsed: toolCallElapsed(duration)}
	preface, result := "callCheckIntro", "callCheckOutput"
	switch d.scenario {
	case callFail:
		preface, result = "callFailIntro", "callFailOutput"
		o.Status, o.StatusIcon, o.Failed = text("callError"), icons.CircleAlert(), true
	case callWrite:
		preface, result = "callWriteIntro", "callWriteOutput"
		o.Name, o.Icon, o.Summary = text("callWriteName"), icons.FilePenLine(), "notes/review.md"
	}
	if running {
		o.Busy, o.Failed, o.Status, o.Elapsed, o.StatusIcon = true, false, text("callBusy"), toolCallElapsed(elapsed), icons.Clock()
		c.After(100*time.Millisecond - elapsed%(100*time.Millisecond))
		if elapsed < 700*time.Millisecond {
			result = "callStarting"
			if d.scenario == callCheck || d.scenario == callFail {
				o.Summary = "go test"
			}
			c.After(700*time.Millisecond - elapsed)
		} else {
			result = []string{"callCheckProgress", "callCheckProgress", "callWriteProgress"}[d.scenario]
		}
		c.After(duration - elapsed)
	} else if waiting {
		o.Status, o.Elapsed, o.Attention, o.StatusIcon = text("callWaiting"), "", true, icons.ShieldCheck()
		result = "callWriteContent"
		o.Actions = func() {
			ui.Text(c, text("callWriteContent")).FontSize(12).TextColor(t.TextMuted).FillWidth()
			button.Button(c, text("callAllow"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.started = c.Now() })
			button.Button(c, text("callDeny"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.rejected = true })
		}
	} else if d.rejected {
		o.Status, o.Elapsed, o.StatusIcon = text("callDenied"), "", icons.Minus()
		result = "callDeniedOutput"
	}
	o.Succeeded = !running && !waiting && !d.rejected && !o.Failed
	o.Detail = func() {
		ui.Text(c, o.Summary).FontSize(12).FontWeight(600)
		output := text(result)
		if !running && !waiting && !d.rejected {
			switch d.scenario {
			case callCheck:
				output = "PASS · TestExportOrder\nok   tests/export"
			case callFail:
				output = "FAIL · TestExportOrder\nwant: [B A]\n got: [A B]\nexit status 1"
			case callWrite:
				output = "+ " + text("callCheckOutput")
			}
		}
		ui.Text(c, output).FontSize(12).TextColor(t.TextMuted)
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Padding(16).Gap(14).Children(func() {
		paragraph := func(k string) { ui.Text(c, text(k)).FontSize(15).LineHeight(1.5) }
		history := func(index int, name, summary string, icon *ui.SVG, elapsed time.Duration, detail string) {
			card.ToolCall(c.Key(summary), &d.historyOpen[index], card.ToolCallOptions{
				NameWidth: nameWidth, Name: text(name), Summary: summary, Icon: icon, Succeeded: true, Status: text("callDone"), Elapsed: toolCallElapsed(elapsed),
				Detail: func() { ui.Text(c, detail).FontSize(12).TextColor(t.TextMuted) },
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
				ResultMark: func() {
					progressring.Ring(c, progressring.Options{Total: len(tasks), Completed: done, Size: 16, Color: t.TextMuted, ReduceMotion: true})
				},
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
		paragraph(preface)
		card.ToolCall(c.Key("invocation"), &d.expanded, o)
		if !running && !waiting {
			ui.Text(c, text(result)).FontSize(14).LineHeight(1.5)
		}
		if d.planUpdates > 0 {
			ui.Column(c).FillWidth().Gap(5).Children(func() {
				for i := 1; i <= d.planUpdates; i++ {
					plan(i)
				}
			})
		}
		ui.Divider(c)
		ui.Row(c).FillWidth().Wrap().Gap(5).Children(func() {
			for i, k := range []string{"callCheckAction", "callFailAction", "callWriteAction"} {
				button.Button(c, text(k), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
					d.scenario, d.started, d.rejected, d.expanded = i, c.Now(), false, false
					if i == callWrite {
						d.started = time.Time{}
					}
				})
			}
			button.Button(c, text("callPlanAction"), button.ButtonOptions{Style: button.ButtonStyle{
				Size: button.Small, Variant: button.Quiet, Disabled: d.planUpdates+2 >= len(tasks),
			}}).OnClick(func() { d.planUpdates++ })
		})
	})
}

func toolCallEntry() CatalogEntry {
	return CatalogEntry{Index: 750, ID: "tool-call", Name: galleryText("zh-Hans", "catalog_tool_call_name"), ShortName: galleryText("zh-Hans", "catalog_tool_call_name"), Purpose: galleryText("zh-Hans", "catalog_tool_call_purpose"), NavigationGroup: "AI 组件", NavigationModule: "工具调用", Doc: "tool-call", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "invocation", Title: galleryText(s.locale, "catalog_tool_call_name"), Body: func(c *ui.Context, width float32) { s.toolCall.render(c) }}}
		},
		render: func(s *State, c *ui.Context, d demoSize) { s.toolCall.render(c) },
	}
}
