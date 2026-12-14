package status_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTaskMarkerCompletionAndDecorationFollowFacts(t *testing.T) {
	stateSig := ui.NewSignal(status.StatusDone)
	textSig := ui.NewSignal("")
	iconSig := ui.NewSignal[*ui.SVG](nil)
	redSig := ui.NewSignal(false)
	var marker ui.Element

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(redSig, func() {
			marker = status.TaskMarker(stateSig.Get, status.TaskMarkerOptions{
				Text: textSig.Get,
				Icon: iconSig.Get,
			}).Key("task")
		})
	}, testkit.WithSize(40, 40))
	tt.Frame()
	bounds := marker.Bounds()
	first := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bounds.W != status.TaskMarkerSize || bounds.H != status.TaskMarkerSize || !bytes.Equal(first, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() {
		t.Fatal("initial completion animated or changed its slot")
	}

	stateSig.Set(status.StatusPending)
	textSig.Set("3")
	tt.Frame()
	stateSig.Set(status.StatusDone)
	tt.Frame()
	entering := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(entering, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() {
		t.Fatal("later completion did not reveal and settle")
	}

	stateSig.Set(status.StatusFailed)
	tt.Frame()
	failed := bytes.Clone(tt.Image().Pix)
	iconSig.Set(icons.UserRound())
	tt.Frame()
	if !bytes.Equal(failed, tt.Image().Pix) {
		t.Fatal("caller icon concealed the failure cross")
	}

	stateSig.Set(status.StatusUnknown)
	textSig.Set("")
	iconSig.Set(nil)
	tt.Frame()
	unknown := bytes.Clone(tt.Image().Pix)
	stateSig.Set(255)
	tt.Frame()
	if !bytes.Equal(unknown, tt.Image().Pix) {
		t.Fatal("unsupported phase lost the neutral unknown mark")
	}

	stateSig.Set(status.StatusDone)
	redSig.Set(true)
	tt.Frame()
	first = bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(first, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() {
		t.Fatal("reduced-motion completion kept animating")
	}
}

func TestTaskMarkerCompletionUnderLateDisabledAncestor(t *testing.T) {
	stateSig := ui.NewSignal(status.StatusPending)
	tt := testkit.New(t, func() {
		row := ui.Row()
		row.Children(func() {
			status.TaskMarker(stateSig.Get, status.TaskMarkerOptions{})
		})
		row.Disabled(func() bool { return stateSig.Get() == status.StatusDone })
	}, testkit.WithSize(60, 40))
	stateSig.Set(status.StatusDone)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("late disabled ancestor left the check reveal active")
	}
}
