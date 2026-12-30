package treetable_test

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestRetainedRowActions(t *testing.T) {
	for _, gesture := range []string{"touch", "double", "recursive", "arrow expanded", "row expanded", "branch to leaf", "padding to leaf"} {
		t.Run(gesture, func(t *testing.T) {
			rows := []treetable.Row{{ID: "a", Children: []treetable.Row{{ID: "b", Children: []treetable.Row{{ID: "c"}}}}}}
			st, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			mode := treetable.ExpandOnRowClick
			if gesture == "double" {
				mode = treetable.ExpandOnChevronOrDoubleClick
			}
			var activated string
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 180}}, nil, treetable.Options{
					RetainCells: true, ExpandMode: mode, OnActivate: func(id string) { activated = id },
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(480, 250), testkit.WithReduceMotion(true))
			p := h.MustAccessByRole(ui.RoleText, "a").Bounds.Center()
			switch gesture {
			case "touch":
				h.FingerDown(p)
				h.FingerUp(p)
			case "double":
				h.ClickCount(p, 1)
				if st.IsExpanded("a") {
					t.Fatal("first click expanded")
				}
				h.ClickCount(p, 2)
			case "arrow expanded", "row expanded":
				if gesture == "arrow expanded" {
					p = h.MustAccessByRole(ui.RoleDisclosure, "展开 a").Bounds.Center()
				}
				h.Press(p, 0)
				st.SetExpanded("a", true)
				h.Frame()
				h.Release(p)
			case "recursive":
				var mod ui.Modifiers = ui.Shift
				if runtime.GOOS == "darwin" {
					mod = ui.Alt
				}
				p = h.MustAccessByRole(ui.RoleDisclosure, "展开 a").Bounds.Center()
				h.Press(p, mod)
				h.Release(p)
				if !st.IsExpanded("b") {
					t.Fatal("descendant not expanded")
				}
			default:
				if gesture == "padding to leaf" {
					p = h.MustAccessByRole(ui.RoleRow, "a").Bounds.Center()
				}
				h.Press(p, 0)
				if err := st.ReplaceRows([]treetable.Row{{ID: "a"}}); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				h.Release(p)
				if activated != "" {
					t.Fatal("activated replacement leaf")
				}
				h.ClickAt(p)
				if activated != "a" {
					t.Fatal("fresh click did not activate leaf")
				}
				return
			}
			if !st.IsExpanded("a") {
				t.Fatal("branch not expanded")
			}
		})
	}
}
