package diffviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func label(key string) func() string {
	c := ui.Current()
	return func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) }
}

// Capture can move between siblings or outlive the target's owner.
// Tie each primary release and Space activation to the original press.
func activation[T comparable](b ui.Element, owner func() T) func() bool {
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(b)
	return allowAction(b, probe, owner)
}

func allowAction[T comparable](b ui.Element, probe *paintutil.HostProbe, owner func() T) func() bool {
	hidden := ui.Current().WindowHidden()
	blocked := mount.GuardTargetRelease(b, probe, func() func() bool {
		atPress := owner()
		return func() bool { ui.Flush(); return atPress == owner() }
	})
	return func() bool { return !blocked() && b.Valid() && !hidden.Peek() && !probe.IsDisabledSync() }
}

func bindAction[T comparable](b ui.Element, owner func() T, run func()) {
	bindAllowed(b, activation(b, owner), run)
}

func bindAllowed(b ui.Element, allow func() bool, run func()) {
	act := func() {
		if allow() {
			run()
		}
	}
	b.OnClick(act).OnShortcut(0, ui.KeyEnter, act)
}
