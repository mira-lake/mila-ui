// Package taskchecklistexamples contains canonical, compilable Mila UI task checklist usage examples.
package taskchecklistexamples

import (
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

// PlanModel holds host-owned state for live task checklist examples.
type PlanModel struct {
	Plan        stepper.State
	Initialized bool
}

// TaskChecklist01 demonstrates standard and narrow task checklists with summary counters and item actions.
//
//mila:example TaskChecklist-01
func TaskChecklist01(taskGroupWindowKey string, inspectOriginalTask func(string)) {
	// Standard checklist
	checklist.TaskChecklist([]checklist.TaskChecklistItem{
		{
			ID:          "copy",
			Title:       "Check labels and icons",
			Detail:      "Button labels now match their icons.",
			State:       status.Done,
			ActionLabel: "View",
		},
		{
			ID:          "layout",
			Title:       "Check the narrow layout",
			Detail:      "Check that icons and actions stay aligned when descriptions wrap.",
			State:       status.Running,
			ActionLabel: "View",
		},
		{
			ID:          "feedback",
			Title:       "Check save feedback",
			Detail:      "The example failed its check. Add the missing error message.",
			State:       status.Failed,
			ActionLabel: "View",
		},
		{
			ID:          "spacing",
			Title:       "Review overall spacing",
			Detail:      "Waiting for the current layout adjustments.",
			State:       status.Pending,
			ActionLabel: "View",
		},
	}, checklist.TaskChecklistOptions{
		Title:       prop.Str("Interface checklist"),
		Description: prop.Str("Each row separates status, description, and actions."),
		ShowSummary: true,
		OnAction:    inspectOriginalTask, // receives the original item ID; does not complete it
	}).Key(taskGroupWindowKey)

	// Narrow checklist
	checklist.TaskChecklist([]checklist.TaskChecklistItem{
		{ID: "copy", Title: "Check labels and icons", State: status.Done},
		{ID: "layout", Title: "Check the alignment when task titles and descriptions wrap in a narrow list", State: status.Running},
		{ID: "feedback", Title: "Check save feedback", State: status.Failed},
		{ID: "spacing", Title: "Review overall spacing", State: status.Pending},
	}, checklist.TaskChecklistOptions{
		Title:       prop.Str("Current to-dos"),
		ShowSummary: true,
	}).Key(taskGroupWindowKey + "-narrow")
}

// TaskChecklist02 demonstrates projecting live stepper.State updates into a task checklist.
//
//mila:example TaskChecklist-02
func TaskChecklist02(model *PlanModel, taskGroupWindowKey string, inspectOriginalTask func(string)) {
	// Retain model (*PlanModel) with the owning task group or window.
	if !model.Initialized {
		_ = model.Plan.Replace([]stepper.StepItem{
			{ID: "review", Title: "Review scope", Detail: "Check task scope and completion criteria.", State: status.Done},
			{ID: "build", Title: "Build changes", Detail: "Implement the components in this plan.", State: status.Running},
			{ID: "test", Title: "Verify results", Detail: "Verify interaction and presentation.", State: status.Pending},
			{ID: "ship", Title: "Deliver for review", Detail: "Present the actual result for review.", State: status.Pending},
		}, "build")
		model.Initialized = true
	}

	// Bind to subsequent updates of the same plan state.
	items := func() []checklist.TaskChecklistItem {
		steps := model.Plan.StepItems()
		out := make([]checklist.TaskChecklistItem, len(steps))
		for i, step := range steps {
			out[i] = checklist.TaskChecklistItem{
				ID:          step.ID,
				Title:       step.Title,
				Detail:      step.Detail,
				State:       step.State,
				ActionLabel: "View",
			}
		}
		return out
	}
	checklist.TaskChecklist(items, checklist.TaskChecklistOptions{
		Title:       prop.Str("Implementation plan"),
		Description: prop.Str("Live step updates for a task list."),
		ShowSummary: true,
		OnAction:    inspectOriginalTask,
	}).Key(taskGroupWindowKey)

	// Adopt host results on the owning window's UI thread:
	//   model.Plan.Update("build", status.Running, "The host updated this step.")
	//   model.Plan.SetCurrent("build") // Highlights only; does not complete other items.
	//   _ = model.Plan.Replace(nextSnapshot, nextCurrentID)
}
