package split_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
)

func TestWindowControlsSpaceBlurClearsSpaceActive(t *testing.T) {
	var closeCalls int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Row().Style(s.Height(40)).Children(func() {
				split.WindowControls(split.WindowControlsOptions{
					MinimizeLabel: prop.Str("Minimize"),
					OnMinimize:    func() {},
					CloseLabel:    prop.Str("Close"),
					OnClose:       func() { closeCalls++ },
				})
			})
			ui.Button("Other")
		})
	}, testkit.WithSize(260, 100))
	h.SettleFrames(2)

	closeAt := h.MustFind("Close").Center()
	outside := ui.Point{X: 8, Y: 88}

	// Start a Space press on Close, blur via Tab, and release Space elsewhere.
	h.MustFocus("Close")
	h.KeyPress(0, ui.KeySpace)
	h.Key(0, ui.KeyTab)
	h.KeyRelease(0, ui.KeySpace)
	h.Frame()

	// Perform a pointer press + drag off + release so hidePress resets to false
	// while Close returns to idle (pointerActive == false).
	h.Press(closeAt, 0)
	h.MoveTo(outside)
	h.Release(outside)
	h.Frame()

	// An unrelated press outside must not treat Close as still Space-active and
	// restyle it via cancelActivePress -> hidePress.Set(true).
	before := h.Stats()
	h.Press(outside, 0)
	h.Release(outside)
	h.Frame()
	if restyled := h.Stats().Restyled - before.Restyled; restyled != 0 {
		t.Fatalf("stale spaceActive after Space+blur restyled Close on unrelated outside press: restyled=%d", restyled)
	}

	// Normal keyboard and pointer activation still work cleanly.
	h.MustFocus("Close")
	h.Key(0, ui.KeySpace)
	if closeCalls != 1 {
		t.Fatalf("Space activation after blur recovery: calls=%d, want 1", closeCalls)
	}
}
