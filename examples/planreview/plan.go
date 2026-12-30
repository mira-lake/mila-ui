package planreviewexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/planreview"
)

// PlanReview01 shares a review draft between two independent surfaces.
//
//mila:example PlanReview-01
func PlanReview01(state *planreview.State, plan *ui.Signal[*planreview.Plan], open *ui.Signal[bool], decide func(planreview.Decision)) {
	planreview.Card(state, planreview.CardOptions{Plan: plan.Get, OnOpen: func() { open.Set(true) }, OnDecide: decide})
	ui.Show(open, func() {
		planreview.Panel(state, planreview.PanelOptions{Plan: plan.Get, OnClose: func() { open.Set(false) }})
	})
}
