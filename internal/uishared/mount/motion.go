package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Reduced shares the local option across paint and reactive bindings.
func Reduced(local bool, override func() bool) ui.Reader[bool] {
	if override != nil {
		return motion.Reduced(ui.NewMemo(override))
	}
	return motion.Reduced(local)
}

// LiveReduced samples a function at the point of use.
func LiveReduced(local bool, override func() bool) ui.Reader[bool] {
	if override != nil {
		return motion.Reduced(override)
	}
	return motion.Reduced(local)
}

// ForceReduced lets a fixed opt-out veto a dynamic preference.
func ForceReduced(local bool, override func() bool) ui.Reader[bool] {
	if local {
		override = nil
	}
	return LiveReduced(local, override)
}

// OptionsReduced reads a dynamic options snapshot only when the window
// permits motion. Track the window even for constant option functions.
func OptionsReduced(dynamic, initial bool, read func() bool) ui.Reader[bool] {
	if !dynamic {
		return motion.Reduced(initial)
	}
	base := motion.Reduced(false)
	return ui.NewMemo(func() bool { return base.Get() || read() })
}
