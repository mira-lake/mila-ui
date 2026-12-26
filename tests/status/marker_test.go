package status_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTaskMarkerCompletionAndDecorationFollowFacts(t *testing.T) {
	stateSig := ui.NewSignal(status.Done)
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

	stateSig.Set(status.Pending)
	textSig.Set("3")
	tt.Frame()
	stateSig.Set(status.Done)
	tt.Frame()
	entering := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(entering, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() {
		t.Fatal("later completion did not reveal and settle")
	}

	stateSig.Set(status.Failed)
	tt.Frame()
	failed := bytes.Clone(tt.Image().Pix)
	iconSig.Set(icons.UserRound())
	tt.Frame()
	if !bytes.Equal(failed, tt.Image().Pix) {
		t.Fatal("caller icon concealed the failure cross")
	}

	stateSig.Set(status.Unknown)
	textSig.Set("")
	iconSig.Set(nil)
	tt.Frame()
	unknown := bytes.Clone(tt.Image().Pix)
	stateSig.Set(255)
	tt.Frame()
	if !bytes.Equal(unknown, tt.Image().Pix) {
		t.Fatal("unsupported phase lost the neutral unknown mark")
	}

	stateSig.Set(status.Done)
	redSig.Set(true)
	tt.Frame()
	first = bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(first, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() {
		t.Fatal("reduced-motion completion kept animating")
	}
}

func TestTaskMarkerCompletionUnderLateDisabledAncestor(t *testing.T) {
	stateSig := ui.NewSignal(status.Pending)
	tt := testkit.New(t, func() {
		row := ui.Row()
		row.Children(func() {
			status.TaskMarker(stateSig.Get, status.TaskMarkerOptions{})
		})
		row.Disabled(func() bool { return stateSig.Get() == status.Done })
	}, testkit.WithSize(60, 40))
	stateSig.Set(status.Done)
	tt.SettleFrames(2)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("late disabled ancestor left the check reveal active")
	}
}

func TestTaskMarkerFailedVisibleBorderInPureBlack(t *testing.T) {
	var marker ui.Element
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			marker = status.TaskMarker(func() status.State { return status.Failed }, status.TaskMarkerOptions{})
		})
	}, testkit.WithSize(64, 64), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tt.Frame()

	r := marker.Bounds()
	img := tt.Image()
	canvas := img.RGBAAt(2, 2)

	// Sample cardinal perimeter points of the 16x16 circular marker; in pure
	// black mode, the failed marker must keep a visible circular boundary
	// rather than dissolving into the canvas.
	probes := [][2]int{
		{int(r.X + r.W/2), int(r.Y)},
		{int(r.X + r.W/2), int(r.Y + r.H - 1)},
		{int(r.X), int(r.Y + r.H/2)},
		{int(r.X + r.W - 1), int(r.Y + r.H/2)},
	}
	visibleEdges := 0
	for _, pt := range probes {
		px := img.RGBAAt(pt[0], pt[1])
		if px != canvas && px != (color.RGBA{}) {
			visibleEdges++
		}
	}
	if visibleEdges < 4 {
		t.Fatalf("failed TaskMarker lost circular perimeter in pure black mode: visibleEdges=%d/4 bounds=%+v canvas=%v", visibleEdges, r, canvas)
	}
}
