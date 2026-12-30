package working_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestDetailsEscapeBeforeToolCall(t *testing.T) {
	for _, mode := range []string{"single", "held", "inside"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(true)
			data := working.BarData{
				Visible: true, Status: "Ready",
				Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{
					{ID: "total", Label: "Total", Known: true, Value: "1"},
				}},
			}
			h := newWindow(t, func() {
				toolcall.ToolCall(open, toolcall.Options{
					Name: prop.Str("Call"),
					Detail: func() {
						working.Bar(barData(data), working.BarOptions{MetricsOptions: working.MetricsOptions{
							OnSettings: func(working.MetricsRef, string) {},
						}})
					},
				})
			}, 660, 520, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Details")
			h.Key(0, ui.KeyEnter)
			if !h.HasText("Displayed metrics") {
				t.Fatal("no popup")
			}
			if mode == "inside" {
				h.Key(0, ui.KeyTab)
				if !h.Focused("Displayed metrics") {
					t.Fatal("Tab did not reach settings")
				}
			}
			h.KeyPress(0, ui.KeyEscape)
			if mode != "single" {
				h.KeyRepeat(0, ui.KeyEscape)
			}
			h.KeyRelease(0, ui.KeyEscape)
			if !open.Peek() || h.HasText("Displayed metrics") || !h.Focused("Details") {
				t.Fatalf("%s Escape did not close just the popup and return focus", mode)
			}
			h.Key(0, ui.KeyEscape)
			if open.Peek() {
				t.Fatal("fresh Escape did not close parent")
			}
		})
	}
}
