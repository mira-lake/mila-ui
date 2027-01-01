package undobutton_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestPendingSurvivesTransientDisable(t *testing.T) {
	var st undobutton.State
	t.Cleanup(st.Reset)
	var c *ui.Context
	var b ui.Element
	disabled := ui.NewSignal(false)
	calls := 0

	h := testkit.New(t, func() {
		c = ui.Current()
		b = undobutton.Button(&st, "Delete", undobutton.Options{
			OnCommit: func(uint64) { calls++ },
		}).Disabled(disabled)
	})

	h.MustClick("Delete")
	h.Advance(300 * time.Millisecond)

	if !b.Focused() || st.Phase() != undobutton.Pending {
		t.Fatal("expected a focused pending button")
	}

	lost := false
	c.Post(func() { disabled.Set(true) })
	c.Post(func() {
		lost = !b.Focused()
		disabled.Set(false)
	})

	h.Advance(3 * time.Second)
	if !lost || calls != 1 || st.Phase() != undobutton.Committing {
		t.Fatalf("lost=%t commits=%d phase=%v", lost, calls, st.Phase())
	}
}
