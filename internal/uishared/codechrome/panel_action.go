package codechrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// PanelRenderer binds panel actions to the document that received the
// press. Generation, when set, returns the current host generation or
// zero while unavailable. The zero value renders a stable document.
type PanelRenderer struct {
	Generation func() uint64
	// TrackField registers each mounted panel input for composition tracking.
	TrackField func(*ui.TextInputElement)
	// Escape tracks held Escape presses across panel dismissal when non-nil.
	Escape *mount.EscapePress
}

func (p PanelRenderer) generation() uint64 {
	if p.Generation != nil {
		return p.Generation()
	}
	return 1
}

func (p PanelRenderer) action(b ui.Element, run func()) {
	hidden := ui.Current().WindowHidden()
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		gen := p.generation()
		return func() bool { return gen != 0 && gen == p.generation() }
	})
	b.OnClick(func() {
		if !blocked() && !hidden.Peek() && p.generation() != 0 {
			run()
		}
	})
}
