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
	reduced, hidden := motion.Reduced(), ui.Current().WindowHidden()
	slot.IgnoreInput(gone).AccessHidden(gone).Style(
		s.NoShrink(true), s.Collapse(gone),
		s.When(gone, s.Opacity(0)),
		motion.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}}, hidden.Get),
	)
	moving := slot.Transitioning()
	// Transitioning reports the previous frame. Keep the content through
	// the first closing layout, before the transition has started.
	shown := ui.NewSignal(false).OwnedWrite()
	alive := Alive()
	ui.AfterFrame(func() {
		// An earlier hook in this frame may have disposed the entry.
		if *alive {
			shown.Set(!gone.Peek() && !slot.Bounds().Empty())
		}
	})
	slot.Children(func() {
		last := empty
		ui.Show(func() bool {
			// A transition may retain content, never mount an empty slot.
			return !gone.Get() || last != empty && !hidden.Get() && !reduced.Get() && (shown.Get() || moving.Get())
		}, func() {
			last = value.Peek()
			ui.OnCleanup(func() { last = empty })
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
