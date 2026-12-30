package planreviewexamples_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	example "github.com/mira-lake/mila-ui/examples/planreview"
	"github.com/mira-lake/mila-ui/x/planreview"
)

func TestPlanReview(t *testing.T) {
	var state planreview.State
	p := ui.NewSignal(&planreview.Plan{ID: "a", Version: "1", Title: "Export", Markdown: "Begin", Phase: planreview.Ready})
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() { example.PlanReview01(&state, p, open, nil) }, 460, 540)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("Export") {
		t.Fatal("missing proposal")
	}
}
