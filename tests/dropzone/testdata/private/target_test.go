package dropzone

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestTargetPaintSampling(t *testing.T) {
	ui.TakeTurn(t)
	var radius *ui.Animated
	tt := ui.NewTester(func() {
		zone := ui.Column()
		radius = ui.NewAnimated(0, smoothSpring)
		off := ui.NewMemo(func() bool { return false })
		v := &dropzoneView{
			state: NewState(), tokReader: paintutil.ObserveTheme(zone),
			dragging: ui.NewSignal(false), promptHovered: ui.NewSignal(false),
			pointerNormX: ui.NewSignal(float32(0)), pointerNormY: ui.NewSignal(float32(0)),
			effReduced: off, effDisabled: off,
		}
		v.attachTargetOverlay(zone, radius)
	}, 200, 100)
	defer tt.Close()
	tt.Frame()
	var x float32
	n := testing.AllocsPerRun(50, func() {
		x = 1 - x
		radius.Jump(x)
		ui.Flush()
	})
	if n > 0 {
		t.Errorf("radius change allocated %.0f times", n)
	}
}
