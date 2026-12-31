package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StatusEntry collapses a trigger and its share of the parent's gap. The
// slot survives reversals, so native transitions continue from the last frame.
// Keep the last nonempty presentation while closing, never its input targets.
func StatusEntry[T comparable](slot ui.Element, read func() T, empty T, build func(*ui.Memo[T])) ui.Element {
	value := ui.NewMemo(read)
	gone := ui.NewMemo(func() bool { return value.Get() == empty })
	reduced := motion.Reduced()
	slot.IgnoreInput(gone).AccessHidden(gone).Style(
		s.NoShrink(true), s.Collapse(gone),
		s.When(gone, s.Opacity(0)),
		motion.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}}, false),
	)
	moving := slot.Transitioning()
	// Transitioning reports the previous frame. Keep the content through
	// the first closing layout, before the transition has started.
	shown := ui.NewSignal(false).OwnedWrite()
	ui.AfterFrame(func() { shown.Set(!gone.Peek()) })
	slot.Children(func() {
		ui.Show(func() bool { return !gone.Get() || !reduced.Get() && (shown.Get() || moving.Get()) }, func() {
			last := value.Peek()
			build(ui.NewMemo(func() T {
				if v := value.Get(); v != empty {
					last = v
				}
				return last
			}))
		})
	})
	return slot
}
