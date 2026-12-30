package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	tt "github.com/mira-lake/mila-ui/ui/treetable"
)

func TestSelectionPressRequiresSameIntent_Batch(t *testing.T) {
	st, err := tt.NewState([]tt.Row{{ID: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	mode := ui.NewSignal(false)
	hits := 0
	h := testkit.New(t, func() {
		tt.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, tt.CollectionOptions{
			BatchMode: mode,
			Tree: tt.Options{
				OnSelectionChange: func() { hits++ },
			},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

	p := h.MustAccessByRole(ui.RoleButton, "批量管理").Bounds.Center()
	h.Press(p, 0)

	mode.Set(true)
	st.SetChecked("a", true)
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "完成")
	h.Release(p)

	if !mode.Peek() || hits != 0 || st.CheckedLeafCount() != 1 {
		t.Fatalf("mode=%v checked=%v hits=%d",
			mode.Peek(), st.CheckedLeafIDs(), hits)
	}
	h.Press(p, 0)
	h.Release(p)
	if mode.Peek() || hits != 1 {
		t.Fatalf("fresh click checked=%v hits=%d", st.CheckedLeafIDs(), hits)
	}
}

func TestSelectionPressRequiresSameIntent_Clear(t *testing.T) {
	st, err := tt.NewState([]tt.Row{
		{ID: "r", Children: []tt.Row{{ID: "a"}, {ID: "b"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	st.SetChecked("a", true)
	st.SetChecked("b", true)
	hits := 0
	h := testkit.New(t, func() {
		tt.CollectionView(st, []ui.TableColumn{{ID: "name"}}, nil, tt.CollectionOptions{
			BulkActions: func() []selectionbar.Action {
				return []selectionbar.Action{{ID: "act", Label: "Act", OnClick: func() {}}}
			},
			Tree: tt.Options{
				Selectable:        prop.True,
				OnSelectionChange: func() { hits++ },
			},
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

	q, ok := st.RequestChildren("r")
	if !ok {
		t.Fatal("RequestChildren failed")
	}
	h.Frame()

	p := h.MustAccessByRole(ui.RoleButton, "清除选择").Bounds.Center()
	h.Press(p, 0)

	if err := st.ReceiveChildren(q, []tt.Row{{ID: "c"}, {ID: "d"}}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	before := st.CheckedLeafIDs()
	h.Release(p)

	if hits != 0 || st.CheckState("r") != ui.CheckOn {
		t.Fatalf("clear %v -> %v hits=%d", before, st.CheckedLeafIDs(), hits)
	}
	h.Press(p, 0)
	h.Release(p)
	if st.CheckedLeafCount() != 0 || hits != 1 {
		t.Fatalf("fresh click checked=%v hits=%d", st.CheckedLeafIDs(), hits)
	}
}

func TestSelectionPressRequiresSameIntent_Check(t *testing.T) {
	st, err := tt.NewState([]tt.Row{
		{ID: "r", Children: []tt.Row{{ID: "a"}, {ID: "b"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	st.SetChecked("a", true)
	hits := 0
	h := testkit.New(t, func() {
		tt.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 220}}, nil, tt.Options{
			Selectable:        prop.True,
			RetainCells:       true,
			OnSelectionChange: func() { hits++ },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))

	q, ok := st.RequestChildren("r")
	if !ok {
		t.Fatal("RequestChildren failed")
	}
	h.Frame()

	p := h.MustAccessByRole(ui.RoleCheckBox, "选择 r").Bounds.Center()
	h.Press(p, 0)

	if err := st.ReceiveChildren(q, []tt.Row{{ID: "a"}}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	before := st.CheckedLeafIDs()
	h.Release(p)

	if hits != 0 || st.CheckState("r") != ui.CheckOn {
		t.Fatalf("check %v -> %v hits=%d", before, st.CheckedLeafIDs(), hits)
	}
	h.Press(p, 0)
	h.Release(p)
	if st.CheckState("r") != ui.CheckOff || hits != 1 {
		t.Fatalf("fresh click checked=%v hits=%d", st.CheckedLeafIDs(), hits)
	}
}
