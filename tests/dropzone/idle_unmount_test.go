package dropzone_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDropzoneZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := dropzone.NewState()
	t.Cleanup(st.Close)

	pngBytes := encodeSamplePNG(t, 16, 16, color.RGBA{R: 64, G: 132, B: 210, A: 255})

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				dropzone.View(st, dropzone.Options{
					Label:    prop.Str("Attach project files"),
					Accept:   prop.Str(".pdf,image/*"),
					MaxFiles: func() int { return 4 },
					MaxSize:  func() int64 { return 10 * 1024 * 1024 },
				}).Key("dropzone-idle")
			})
		})
	}, testkit.WithSize(560, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Ingest a file, verify the item row settles cleanly, then unmount with active state.
	item, ok := st.AddPNGBytes("diagram.png", pngBytes)
	if !ok {
		t.Fatal("AddPNGBytes failed")
	}
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("diagram.png") {
		t.Fatalf("added file row missing: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Remove the file, re-settle, and verify zero idle repaints before unmount.
	if !st.Remove(item.ID) {
		t.Fatal("Remove failed")
	}
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Close()
}
