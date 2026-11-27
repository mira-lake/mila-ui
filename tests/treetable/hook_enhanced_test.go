//go:build mila_enhanced

package treetable_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestNativeDisclosureRequestsChildrenOnce(t *testing.T) {
	s := treeState(t)
	var requests []treetable.TreeTableRequest
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{
			OnLoad: func(r treetable.TreeTableRequest) { requests = append(requests, r) },
		}).Fill()
	}, 400, 280)
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Legacy")
	if !ok {
		t.Fatal("missing lazy branch")
	}
	tt.ClickAt(row.Bounds.X+18, row.Bounds.Y+row.Bounds.H/2)
	tt.Frame()
	if !s.IsExpanded("legacy") || s.LoadState("legacy") != treetable.TreeTableLoading ||
		len(requests) != 1 || requests[0].ID != "legacy" {
		t.Fatalf("native arrow: expanded=%v requests=%v", s.IsExpanded("legacy"), requests)
	}
	if err := s.ReceiveChildren(requests[0], []treetable.TreeTableRow{{ID: "child"}}, nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("child") || len(requests) != 1 {
		t.Fatal("adopting the reply lost the child or issued another load")
	}
}

func TestRowRevealSettlesWithWindow(t *testing.T) {
	for _, cause := range []string{"inactive", "hidden"} {
		t.Run(cause, func(t *testing.T) {
			s := treeState(t)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Fill()
			}, 400, 280)
			initial, _ := tt.Find("Legacy")
			s.SetExpanded("platform", true)
			tt.Frame()
			tt.Advance(48 * time.Millisecond)
			moving, ok := tt.Find("Legacy")
			if !ok || moving.Y <= initial.Y || !tt.FramePending() {
				t.Fatalf("expected a moving retained row: initial=%v moving=%v", initial, moving)
			}
			if cause == "hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.SetWindowActive(false)
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("unavailable window retained a row transition")
			}
			before := builds
			tt.Advance(500 * time.Millisecond)
			if builds != before {
				t.Fatalf("unavailable window continued rebuilding: %d builds", builds-before)
			}
			tt.SetWindowHidden(false)
			tt.SetWindowActive(true)
			tt.Frame()
			settled, ok := tt.Find("Legacy")
			if !ok || settled.Y <= moving.Y || tt.FramePending() {
				t.Fatalf("restoring the window replayed the reveal: moving=%v settled=%v", moving, settled)
			}
		})
	}
}
