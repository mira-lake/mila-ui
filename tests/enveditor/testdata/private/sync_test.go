package enveditor

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSyncRetainsPublishedOrderUntilRowsMove(t *testing.T) {
	ui.TakeTurn(t)
	e := editor{
		Options: Options{Environment: true}, state: &State{},
		rows: make(map[string]*rowState), order: ui.NewSignalFunc([]string(nil), slices.Equal),
		valid: ui.NewSignal(false), exportRev: ui.NewSignal(uint64(0)), importDiagRev: ui.NewSignal(0), issues: ui.NewSignal(0),
	}
	rows := make([]Variable, 256)
	for i := range rows {
		key := fmt.Sprintf("KEY_%d", i)
		rows[i] = Variable{ID: key, Key: key}
	}
	e.sync(rows)
	previous := e.order.Peek()
	first, last := e.rows[previous[0]], e.rows[previous[len(rows)-1]]
	same := slices.Clone(rows)
	n := testing.AllocsPerRun(100, func() { e.sync(same) })
	t.Logf("equivalent %d-row sync: %.2f allocations", len(rows), n)
	if n != 0 {
		t.Errorf("equivalent sync allocated %.2f times", n)
	}
	first.key.Set("draft")
	e.state.store.MarkResync()
	e.sync(same)
	if first.key.Peek() != rows[0].Key {
		t.Fatal("equivalent snapshot did not restore rejected draft")
	}
	rows[0].Value = "accepted"
	e.sync(rows)
	if first.value.Peek() != "accepted" || &previous[0] != &e.order.Peek()[0] {
		t.Fatal("same-order update lost value or replaced order")
	}
	rows[0], rows[len(rows)-1] = rows[len(rows)-1], rows[0]
	e.sync(rows)
	current := e.order.Peek()
	if previous[0] != first.id || previous[len(rows)-1] != last.id || e.rows[current[0]] != last || e.rows[current[len(rows)-1]] != first || first.index.Peek() != len(rows) {
		t.Fatal("reorder mutated its published predecessor or lost row identities")
	}
}
