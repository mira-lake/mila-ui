package status_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestTaskMarkerUnknownStateDisplaysSuppliedIcon(t *testing.T) {
	render := func(st status.State, icon *ui.SVG) []byte {
		h := testkit.New(t, func() {
			status.TaskMarker(func() status.State { return st }, status.TaskMarkerOptions{
				Icon: func() *ui.SVG { return icon },
			})
		}, testkit.WithSize(32, 32), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		return bytes.Clone(h.Image().Pix)
	}

	pendingStar := render(status.Pending, icons.Star())
	unknownStar := render(status.Unknown, icons.Star())
	unknownNone := render(status.Unknown, nil)
	if bytes.Equal(unknownStar, unknownNone) {
		t.Fatal("TaskMarker ignored supplied Icon on Unknown state and fell back to minus")
	}
	if !bytes.Equal(unknownStar, pendingStar) {
		t.Fatal("TaskMarker rendered Unknown+Icon differently from Pending+Icon")
	}
}
