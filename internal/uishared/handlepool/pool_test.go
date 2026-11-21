package handlepool_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

func TestReturnCancelsFocusAndWaitsForBindingPass(t *testing.T) {
	var prior, recycled ui.Handle
	first := true
	tt := ui.NewTester(func(c *ui.Context) {
		if first {
			pool := handlepool.For(c)
			prior = pool.Take()
			ui.Button(c.Key("prior"), "Prior control").Bind(&prior)
			prior.Focus(c)
			pool.Put(prior)
			if got := handlepool.For(c).Take(); got != (ui.Handle{}) {
				t.Error("returned handle is still bound during this pass")
			}
			first = false
		} else {
			if recycled == (ui.Handle{}) {
				recycled = handlepool.For(c).Take()
			}
			ui.Button(c.Key("next"), "Next control").Bind(&recycled)
		}
	}, 240, 160)
	tt.Frame()
	if prior == (ui.Handle{}) || recycled != prior {
		t.Fatal("next pass did not reuse the returned handle")
	}
	if tt.Focused("Next control") {
		t.Fatal("the previous owner's focus request survived the return")
	}
}
