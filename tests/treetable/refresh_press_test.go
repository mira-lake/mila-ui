package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreePressDuringRefresh(t *testing.T) {
	for _, update := range []string{"reply", "replace"} {
		for _, target := range []string{"arrow", "body", "padding", "check", "enter", "exit"} {
			t.Run(update+"/"+target, func(t *testing.T) {
				rows := []treetable.Row{{ID: "a", Children: []treetable.Row{{ID: "leaf"}}}, {ID: "b", HasChildren: true}}
				st, err := treetable.NewState(rows)
				if err != nil {
					t.Fatal(err)
				}
				defer st.Close()
				mode := ui.NewSignal(target != "enter")
				if target == "exit" {
					st.SetChecked("a", true)
				}
				h := testkit.New(t, func() {
					treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 220}}, nil, treetable.CollectionOptions{
						BatchMode: mode, Tree: treetable.Options{RetainCells: true, Selectable: prop.True},
					}).Style(s.Size(s.Fill, s.Fill))
				}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
				var req treetable.Request
				if update == "reply" {
					var ok bool
					req, ok = st.RequestChildren("b")
					if !ok {
						t.Fatal("request")
					}
					h.Frame()
				}
				var p ui.Point
				switch target {
				case "arrow":
					p = h.MustAccessByRole(ui.RoleDisclosure, "展开 a").Bounds.Center()
				case "body":
					p = h.MustAccessByRole(ui.RoleText, "a").Bounds.Center()
				case "padding":
					p = h.MustAccessByRole(ui.RoleRow, "a").Bounds.Center()
				case "check":
					p = h.MustAccessByRole(ui.RoleCheckBox, "选择 a").Bounds.Center()
				case "enter":
					p = h.MustAccessByRole(ui.RoleButton, "批量管理").Bounds.Center()
				case "exit":
					p = h.MustAccessByRole(ui.RoleButton, "完成").Bounds.Center()
				}
				h.Press(p, 0)
				if update == "reply" {
					err = st.ReceiveChildren(req, []treetable.Row{{ID: "other"}}, nil)
				} else {
					err = st.ReplaceRows(rows)
				}
				if err != nil {
					t.Fatal(err)
				}
				h.Frame()
				h.Release(p)
				switch target {
				case "enter", "exit":
					if mode.Peek() != (target == "enter") {
						t.Fatal("mode unchanged")
					}
				case "check":
					if st.CheckState("a") != ui.CheckOn {
						t.Fatal("unchecked")
					}
				default:
					if !st.IsExpanded("a") {
						t.Fatal("collapsed")
					}
				}
			})
		}
	}
}

func TestBulkPressIncludesPendingBranches(t *testing.T) {
	for _, label := range []string{"清除选择", "完成"} {
		t.Run(label, func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{{ID: "a"}, {ID: "u", HasChildren: true}, {ID: "v", HasChildren: true}})
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			st.SetChecked("a", true)
			st.SetChecked("u", true)
			mode := ui.NewSignal(true)
			h := testkit.New(t, func() {
				treetable.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{
					BatchMode: mode,
					Tree:      treetable.Options{Selectable: prop.True},
					BulkActions: func() []selectionbar.Action {
						return []selectionbar.Action{{ID: "act", Label: "Act", OnClick: func() {}}}
					},
				})
			}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
			p := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
			h.Press(p, 0)
			st.SetChecked("v", true)
			h.Frame()
			h.Release(p)
			if !mode.Peek() || st.PendingBranchCount() != 2 {
				t.Fatalf("mode=%v pending=%v", mode.Peek(), st.PendingBranchIDs())
			}
		})
	}
}

func TestCollectionNilBatch(t *testing.T) {
	mode := ui.NewSignal(false)
	h := testkit.New(t, func() {
		treetable.CollectionView(nil, []ui.TableColumn{{ID: "name"}}, nil, treetable.CollectionOptions{BatchMode: mode})
	}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
	h.MustClick("批量管理")
	if !mode.Peek() {
		t.Fatal("batch mode did not open")
	}
	h.MustClick("完成")
	if mode.Peek() {
		t.Fatal("batch mode did not close")
	}
}
