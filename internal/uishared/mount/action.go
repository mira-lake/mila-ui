package mount

import "github.com/egoist/mygo/ui"

// ScheduleAction attaches a private change handler in the current child scope.
// It runs when the completed tree allows actions. A nil action adds no element.
func ScheduleAction(c *ui.Context, key any, action func()) {
	if action == nil {
		return
	}
	ui.Box(c.Key(key)).Absolute().Size(0, 0).AccessHidden(true).
		SetChanged().OnChange(action)
}
