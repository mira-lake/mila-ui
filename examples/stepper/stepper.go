// Package stepperexamples contains canonical, compilable Mila UI stepper usage examples.
package stepperexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

// Stepper01 demonstrates a standard horizontal numbered stepper backed by host-owned stepper.State.
//
//mila:example Stepper-01
func Stepper01(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// An empty plan is a valid update.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:   prop.Str("Process steps"),
		Current: model.Current,
		Style:   stepper.Numbers,
	})

	// Adopt host results on the owning window's UI thread:
	//   model.Update("verify", status.Running, "The host updated this step.")
	//   model.SetCurrent("verify") // Highlights only; does not complete other items.
	//   _ = model.Replace(nextSnapshot, nextCurrentID)
}

// Stepper02 demonstrates a horizontal icon stepper with per-step icons.
//
//mila:example Stepper-02
func Stepper02(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// Give each step an icon, e.g. {ID: "login", Title: "Login", Icon: icons.UserRound()}.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:   prop.Str("Process steps"),
		Current: model.Current,
		Style:   stepper.Icons,
	})
}

// Stepper03 demonstrates a horizontal stepper with labels and descriptions placed below indicators.
//
//mila:example Stepper-03
func Stepper03(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// Supply StepItem.Detail for descriptions.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:       prop.Str("Process steps"),
		Current:     model.Current,
		Style:       stepper.Numbers,
		LabelsBelow: true,
	})
}

// Stepper04 demonstrates a vertical stepper with step descriptions.
//
//mila:example Stepper-04
func Stepper04(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// Supply StepItem.Detail for descriptions.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:    prop.Str("Process steps"),
		Current:  model.Current,
		Style:    stepper.Numbers,
		Vertical: true,
	})
}

// Stepper05 demonstrates a stepper reporting a failed step while keeping it as the current step.
//
//mila:example Stepper-05
func Stepper05(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// Report status.Failed on the failed step and retain its ID as current.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:   prop.Str("Process steps"),
		Current: model.Current,
		Style:   stepper.Numbers,
	})
}

// Stepper06 demonstrates a selectable stepper with an OnSelect callback and a disabled trailing step.
//
//mila:example Stepper-06
func Stepper06(model *stepper.State, inspectOriginalStep func(string)) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// Set Disabled on steps that cannot be inspected.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:    prop.Str("Process steps"),
		Current:  model.Current,
		Style:    stepper.Numbers,
		OnSelect: inspectOriginalStep,
	})
}

// Stepper07 demonstrates a compact dot-style horizontal stepper.
//
//mila:example Stepper-07
func Stepper07(model *stepper.State) {
	// Retain model (*stepper.State) on the task group or window.
	// The host supplies the plan with model.Replace(steps, currentID).
	// An empty plan is a valid update.
	stepper.Stepper(model.StepItems, stepper.Options{
		Label:   prop.Str("Process steps"),
		Current: model.Current,
		Style:   stepper.Dots,
	})
}
