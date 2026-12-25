package backdrop_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHexagonBackdropClearsPressStateOnWindowBlur(t *testing.T) {
	showBtn := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		backdrop.Hexagon(backdrop.HexagonOptions{CellSize: 48}, func() {
			ui.Box().Style(s.Padding(20)).Children(func() {
				ui.Show(showBtn, func() {
					ui.Button("Foreground")
				})
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	btn := tt.MustFind("Foreground")
	// Press on a foreground control so gridLayer observes InputPointerDown (pressing=true),
	// then unmount that control so no InputPointerUp arrives, and blur/reactivate the window.
	tt.Press(btn.Center(), 0)
	showBtn.Set(false)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	tt.SetWindowActive(true)
	tt.Frame()

	resting := append([]byte(nil), tt.Image().Pix...)
	openSpot := ui.Point{X: 300, Y: 220}
	tt.MoveTo(openSpot)
	tt.Advance(32 * time.Millisecond)
	lit := tt.Image().Pix
	if bytes.Equal(resting, lit) {
		t.Fatal("hexagon hover trail stayed blocked after window blur interrupted a foreground press")
	}
}
