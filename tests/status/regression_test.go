package status_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func TestPreferenceFieldReadOnlyBlocksEditAndBegin(t *testing.T) {
	f := &status.PreferenceField[string]{
		ID:       "endpoint",
		Value:    "https://initial.example",
		Known:    true,
		ReadOnly: true,
	}

	f.Edit("https://mutated.example")
	if f.Value != "https://initial.example" || f.Version != 0 || f.State != status.Unchanged {
		t.Fatalf("ReadOnly Edit mutated field: value=%q version=%d state=%v", f.Value, f.Version, f.State)
	}

	ch := f.Begin("save")
	if ch.Request != 0 || ch.Operation != "" || f.State != status.Unchanged {
		t.Fatalf("ReadOnly Begin started save: change=%+v state=%v", ch, f.State)
	}
}

func TestBarPointerMoveWithinSameSegmentSkipsReconcile(t *testing.T) {
	segments := []status.BarSegment{
		{ID: "s0", Status: "ok", Label: "API 0"},
		{ID: "s1", Status: "ok", Label: "API 1"},
		{ID: "s2", Status: "err", Label: "API 2"},
		{ID: "s3", Status: "ok", Label: "API 3"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400), s.Padding(12)).Children(func() {
			status.Bar(segments, status.BarOptions{
				Label: prop.Str("Services"),
				Statuses: func() []status.BarStatus {
					return []status.BarStatus{
						{ID: "ok", Label: "Healthy"},
						{ID: "err", Label: "Down"},
					}
				},
			})
		})
	}, testkit.WithSize(440, 200), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	strip := h.MustAccessByRole(ui.RoleGroup, "Services")
	p1 := ui.Point{X: strip.Bounds.X + 10, Y: strip.Bounds.Y + strip.Bounds.H/2}
	p2 := ui.Point{X: strip.Bounds.X + 11, Y: strip.Bounds.Y + strip.Bounds.H/2}
	h.MoveTo(p1)
	h.Frame()

	before := h.Stats()
	h.MoveTo(p2)
	h.Frame()
	if bindings := h.Stats().Bindings - before.Bindings; bindings != 0 {
		t.Fatalf("1px pointer move within same Bar segment woke reactive bindings: bindings=%d", bindings)
	}
}

func TestBarSegmentCountChangeAndReturnToSameCoordUpdatesHover(t *testing.T) {
	makeSegs := func(prefix string, n int) []status.BarSegment {
		out := make([]status.BarSegment, n)
		for i := range n {
			st := status.BarStatusID("ok")
			if i%2 == 1 {
				st = status.BarStatusID("err")
			}
			out[i] = status.BarSegment{
				ID:     fmt.Sprintf("%s-%d", prefix, i),
				Status: st,
				Label:  fmt.Sprintf("%s %d", prefix, i),
			}
		}
		return out
	}

	segsSig := ui.NewSignalFunc(makeSegs("Quad", 4), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400), s.Padding(12)).Children(func() {
			status.Bar(segsSig, status.BarOptions{
				Label: prop.Str("Services"),
				Statuses: func() []status.BarStatus {
					return []status.BarStatus{
						{ID: "ok", Label: "Healthy"},
						{ID: "err", Label: "Down"},
					}
				},
			})
		})
	}, testkit.WithSize(440, 200), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	strip := h.MustAccessByRole(ui.RoleGroup, "Services")
	midY := strip.Bounds.Y + strip.Bounds.H/2
	p150 := ui.Point{X: strip.Bounds.X + 150, Y: midY}
	p180 := ui.Point{X: strip.Bounds.X + 180, Y: midY}

	// Hover x=150 (segment 1 of 4), then move within the same segment to x=180.
	h.MoveTo(p150)
	h.Frame()
	h.MoveTo(p180)
	h.Frame()

	// Replace with 10 segments while pointer stays at x=180 (now segment 4 of 10).
	segsSig.Set(makeSegs("Ten", 10))
	h.SettleFrames(2)
	tipAt180, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tipAt180.Name, "Ten 4") {
		t.Fatalf("expected tooltip at x=180 after 10-segment swap to show Ten 4, got ok=%v name=%q", ok, tipAt180.Name)
	}
	imgAt180 := bytes.Clone(h.Image().Pix)

	// Jump straight back to x=150 in one move (segment 3 of 10).
	h.MoveTo(p150)
	h.Frame()
	tipAt150, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tipAt150.Name, "Ten 3") {
		t.Fatalf("returning directly to x=150 after segment count change did not update tooltip: ok=%v name=%q (want Ten 3)", ok, tipAt150.Name)
	}
	if bytes.Equal(imgAt180, h.Image().Pix) {
		t.Fatal("returning directly to x=150 after segment count change did not update highlight pixels")
	}
}
