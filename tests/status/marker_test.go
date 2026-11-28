package status_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestTaskMarkerCompletionAndDecorationFollowFacts(t *testing.T) {
	o := status.TaskMarkerOptions{State: status.StatusDone}
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("task")
		bounds = status.TaskMarker(c, o).Bounds()
	}, 40, 40)
	tt.Frame()
	first := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bounds.W != status.TaskMarkerSize || bounds.H != status.TaskMarkerSize || !bytes.Equal(first, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("initial completion animated or changed its slot")
	}
	o.State = status.StatusPending
	o.Text = "3"
	tt.Frame()
	o.State = status.StatusDone
	tt.Frame()
	entering := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(entering, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("later completion did not reveal and settle")
	}
	o.State = status.StatusFailed
	tt.Frame()
	failed := bytes.Clone(tt.Image().Pix)
	o.Icon = icons.UserRound()
	tt.Frame()
	if !bytes.Equal(failed, tt.Image().Pix) {
		t.Fatal("caller icon concealed the failure cross")
	}
	o.State = status.StatusUnknown
	o.Text = ""
	tt.Frame()
	unknown := bytes.Clone(tt.Image().Pix)
	o.State = 255
	tt.Frame()
	if !bytes.Equal(unknown, tt.Image().Pix) {
		t.Fatal("unsupported phase lost the neutral unknown mark")
	}
	o.State, o.ReduceMotion = status.StatusDone, true
	tt.Frame()
	first = bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(first, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("reduced-motion completion kept animating")
	}
}

func TestTaskMarkerCompletionUnderLateDisabledAncestor(t *testing.T) {
	state := status.StatusPending
	tt := ui.NewTester(func(c *ui.Context) {
		row := ui.Row(c)
		row.Children(func() { status.TaskMarker(c, status.TaskMarkerOptions{State: state}) })
		row.Disabled(state == status.StatusDone)
	}, 60, 40)
	state = status.StatusDone
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late disabled ancestor left the check reveal active")
	}
}
