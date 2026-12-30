package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	tt "github.com/mira-lake/mila-ui/ui/treetable"
)

func TestDisclosureRejectsSecondaryCapture(t *testing.T) {
	st, err := tt.NewState([]tt.Row{
		{ID: "a", HasChildren: true},
		{ID: "b", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jobs := make(chan tt.Request, 2)
	h := testkit.New(t, func() {
		tt.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 220}}, nil, tt.Options{
			OnLoad: func(q tt.Request) { jobs <- q },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

	a := h.MustAccessByRole(ui.RoleDisclosure, "展开 a").Bounds.Center()
	b := h.MustAccessByRole(ui.RoleDisclosure, "展开 b").Bounds.Center()

	h.PressButton(a, 0, 1)
	h.PressButton(b, 1, 1)
	h.ReleaseButton(b, 0)
	h.ReleaseButton(b, 1)

	if len(jobs) > 0 {
		t.Fatalf("OnLoad=%s openB=%v", (<-jobs).ID, st.IsExpanded("b"))
	}
	h.Press(b, 0)
	h.Release(b)
	if len(jobs) != 1 || (<-jobs).ID != "b" {
		t.Fatal("fresh click did not load b")
	}
}
