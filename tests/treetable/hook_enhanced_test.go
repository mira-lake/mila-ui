package treetable_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestNativeDisclosureRequestsChildrenOnce(t *testing.T) {
	st := treeState(t)
	var requests []treetable.TreeTableRequest
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{
			OnLoad: func(r treetable.TreeTableRequest) { requests = append(requests, r) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 280))
	row, ok := h.AccessByRole(ui.RoleRow, "Legacy")
	if !ok {
		t.Fatal("missing lazy branch")
	}
	h.ClickAt(ui.Point{X: row.Bounds.X + 18, Y: row.Bounds.Y + row.Bounds.H/2})
	h.Frame()
	if !st.IsExpanded("legacy") || st.LoadState("legacy") != treetable.TreeTableLoading ||
		len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("disclosure arrow: expanded=%v requests=%v", st.IsExpanded("legacy"), requests)
	}
	if err := st.ReceiveChildren(requests[0], []treetable.TreeTableRow{{ID: "child"}}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText("child") || len(requests) != 1 {
		t.Fatal("adopting the reply lost the child or issued another load")
	}
}

func TestRowRevealSettlesWithWindow(t *testing.T) {
	for _, cause := range []string{"inactive", "hidden"} {
		t.Run(cause, func(t *testing.T) {
			st := treeState(t)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(400, 280))
			initial, _ := h.Find("Legacy")
			st.SetExpanded("platform", true)
			h.Frame()
			h.Advance(48 * time.Millisecond)
			moving, ok := h.Find("Legacy")
			if !ok || moving.Y <= initial.Y || (!h.Animating() && !h.FrameRequested()) {
				t.Fatalf("expected a moving retained row: initial=%v moving=%v animating=%v requested=%v", initial, moving, h.Animating(), h.FrameRequested())
			}
			if cause == "hidden" {
				h.SetWindowHidden(true)
				h.Frame()
				if h.FrameRequested() {
					t.Fatal("hidden window retained a pending row transition on first frame")
				}
				beforeHidden := h.Stats().Frames
				h.Advance(500 * time.Millisecond)
				if h.FrameRequested() || h.Stats().Frames > beforeHidden+1 {
					t.Fatalf("hidden window kept scheduling frames: delta=%d requested=%v",
						h.Stats().Frames-beforeHidden, h.FrameRequested())
				}
				h.SetWindowHidden(false)
				h.SettleMotion(2 * time.Second)
			} else {
				h.SetWindowActive(false)
				h.Frame()
				// Once settled while inactive, no further frames may run and new
				// expansions while inactive must complete with zero animated frames.
				h.SettleMotion(2 * time.Second)
				before := h.Stats().Frames
				h.Advance(500 * time.Millisecond)
				if h.Animating() || h.FrameRequested() || h.Stats().Frames > before+1 {
					t.Fatalf("inactive window kept animating after settle: frames=%d animating=%v requested=%v",
						h.Stats().Frames-before, h.Animating(), h.FrameRequested())
				}
				st.SetExpanded("legacy", true)
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("new expansion in inactive window animated: animating=%v requested=%v",
						h.Animating(), h.FrameRequested())
				}
				st.SetExpanded("legacy", false)
				h.Frame()
				h.SetWindowActive(true)
				h.Frame()
			}
			settled, ok := h.Find("Legacy")
			if !ok || settled.Y <= moving.Y || h.Animating() || h.FrameRequested() {
				t.Fatalf("restoring the window replayed the reveal: moving=%v settled=%v animating=%v requested=%v", moving, settled, h.Animating(), h.FrameRequested())
			}
		})
	}
}
