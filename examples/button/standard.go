package buttonexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Button02 demonstrates buttons with leading and trailing icons.
//
//mila:example Button-02
func Button02(addProject, continueAction func()) {
	// Leading icon
	button.Button("Add project", button.Options{
		Icon: icons.Plus,
	}).OnClick(addProject)

	// Trailing icon
	button.Button("Continue", button.Options{
		EndIcon: icons.ArrowRight,
	}).OnClick(continueAction)
}

// Button03 demonstrates an action group of square icon-only buttons.
//
//mila:example Button-03
func Button03(copyAction, refresh, undo, redo, remove func()) {
	button.ActionGroup().Style(style.Gap(12)).Children(func() {
		face := button.Style{Variant: button.Quiet}
		button.IconButton("Copy", icons.Copy(), face).Key("icon-copy").OnClick(copyAction)
		button.IconButton("Refresh", icons.RefreshCw(), face).Key("icon-refresh").OnClick(refresh)
		button.IconButton("Undo", icons.Undo2(), face).Key("icon-undo").OnClick(undo)
		button.IconButton("Redo", icons.Redo2(), face).Key("icon-redo").OnClick(redo)

		face.Variant = button.Danger
		button.IconButton("Remove", icons.Trash(), face).Key("icon-remove").OnClick(remove)
	})
}

// Button04 demonstrates labeled and icon-only toggle buttons bound to host signals.
//
//mila:example Button-04
func Button04(fast, favorite *ui.Signal[bool]) {
	// Text and icon toggle; initialize fast with ui.NewSignal(false) on the owning model.
	button.ToggleButton(fast, "Fast", button.Options{
		Icon: icons.Zap,
	}) // Observe changes with OnChange.

	// Icon-only toggle; initialize favorite with ui.NewSignal(false) on the owning model.
	button.ToggleButton(favorite, "Favorite", button.Options{
		Icon:  icons.Star,
		Style: button.Style{IconOnly: true},
	})
}

// Button05 demonstrates a two-mode toggle button switching between Plan and Build.
//
//mila:example Button-05
func Button05(buildMode *ui.Signal[bool]) {
	// Initialize buildMode with ui.NewSignal(false) on the owning model: false shows Plan, true shows Build.
	button.ModeButton(buildMode, [2]button.ButtonMode{
		{Label: prop.Str("Plan"), Icon: icons.Lightbulb, Variant: button.Neutral},
		{Label: prop.Str("Build"), Icon: icons.Wrench, Variant: button.Primary},
	}, button.Style{}) // Observe changes with OnChange.
}

// Button09 demonstrates animated icon rotation on click and on toggle.
//
//mila:example Button-09
func Button09(angle *ui.Signal[float32], expanded *ui.Signal[bool]) {
	// Spin on click; initialize angle with ui.NewSignal(float32(0)) on the owning model.
	button.Button("Rotate icon", button.Options{
		Icon:      icons.RefreshCw,
		IconAngle: angle.Get,
	}).OnClick(func() { angle.Set(angle.Peek() + 360) })

	// Rotate on toggle; initialize expanded with ui.NewSignal(false) on the owning model.
	chevronAngle := func() float32 {
		if expanded.Get() {
			return 180
		}
		return 0
	}
	button.ToggleButton(expanded, "Expand details", button.Options{
		Icon:      icons.ChevronDown,
		IconAngle: chevronAngle,
	})
}
