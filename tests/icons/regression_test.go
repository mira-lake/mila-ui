package icons_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestMorphReEnableWithSameTickActiveToggleAnimates(t *testing.T) {
	disabled := ui.NewSignal(true)
	active := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Box().Style(s.Padding(8)).Disabled(disabled).Children(func() {
			icons.Morph(icons.MorphSidebar, active, icons.MorphOptions{
				Duration: 300 * time.Millisecond,
			})
		})
	}, testkit.WithSize(64, 64))
	h.SettleFrames(2)

	// Re-enable ancestor and toggle active in the same tick before the next Draw.
	disabled.Set(false)
	active.Set(true)
	h.Frame()

	if !h.FrameRequested() && h.Timers() == 0 && !h.Animating() {
		t.Fatal("Morph snapped immediately instead of animating when ancestor re-enabled and active toggled before Draw")
	}
}
