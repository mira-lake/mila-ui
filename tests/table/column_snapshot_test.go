package table_test

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestColumnSnapshot(t *testing.T) {
	for _, variant := range []string{"control", "reuse", "swap"} {
		t.Run(variant, func(t *testing.T) {
			cols := []ui.TableColumn{
				{ID: "A", Title: "A", Width: 100},
				{ID: "B", Title: "B", Width: 100},
				{ID: "C", Title: "C", Width: 100},
			}
			layout := ui.NewSignalFunc(
				ui.TableLayout{}, ui.TableLayout.Equal,
			)
			h := testkit.New(t, func() {
				table.Table(
					[]int{1}, strconv.Itoa, cols,
					func(int, int) {},
					table.Options{Layout: layout},
				).Style(s.Size(s.Fill))
			}, testkit.WithSize(380, 160),
				testkit.WithReduceMotion(true))

			switch variant {
			case "reuse":
				cols[0].ID = "X"
			case "swap":
				cols[0], cols[1] = cols[1], cols[0]
			}

			center := func(id string) ui.Point {
				return h.MustAccessByRole(
					ui.RoleColumnHeader, id,
				).Bounds.Center()
			}
			a, b, c := center("A"), center("B"), center("C")
			if !(a.X < b.X && b.X < c.X) {
				t.Fatal("expected A B C")
			}

			h.Press(c, 0)
			h.MoveTo(a)
			h.Release(a)
			h.Frame()

			x, y, z := center("A").X, center("B").X, center("C").X
			if got := layout.Peek().Order; !slices.Equal(
				got, []string{"C", "A", "B"},
			) || !(z < x && x < y) {
				t.Fatalf(
					"order=%v want [C A B], centerX(A,B,C)=(%g,%g,%g)",
					got, x, y, z,
				)
			}
		})
	}
}
