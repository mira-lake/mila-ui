package dropzone_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDropzoneDirectionAndDisabledBounds(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	disabled := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	picks := 0
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:       prop.Str("Upload"),
				OnPickFiles: func(dropzone.PickerRequest) { picks++ },
			}).Disabled(disabled)
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		h.SetDirection(dir)
		h.Frame()
		button, ok := h.AccessByRole(ui.RoleButton, "Upload")
		if !ok || button.Bounds.W <= 0 {
			t.Fatal("missing upload button")
		}
		initial := button.Bounds
		pt := ui.Point{X: initial.X + initial.W/2, Y: initial.Y + initial.H/2}
		before := picks
		h.Press(pt, 0)
		disabled.Set(true)
		h.Release(pt)
		h.Frame()
		blocked, ok := h.AccessByRole(ui.RoleButton, "Upload")
		if picks != before || !ok || !blocked.Disabled || blocked.Bounds != initial || scroll.MaxX() != 0 || scroll.MaxY() != 0 {
			t.Fatalf("%v: disabled bounds %v, initial %v, scroll limits %v,%v, picks=%d", dir, blocked.Bounds, initial, scroll.MaxX(), scroll.MaxY(), picks)
		}
		disabled.Set(false)
		h.Frame()
		h.ClickAt(pt)
		if picks != before+1 {
			t.Fatalf("%v: re-enabled pick count %d, want %d", dir, picks, before+1)
		}
	}
}
