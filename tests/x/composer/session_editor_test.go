package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestSessionSelection(t *testing.T) {
	for _, mode := range []string{"away", "caret", "remount", "slot", "checkout"} {
		t.Run(mode, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("A世界D")
			page := ui.NewSignal(0)
			var ed *ui.TextAreaElement
			h := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.DynamicOn(page.Get, func(i int) {
					if i != 1 {
						composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }})
					}
				})
			})
			h.MustFocus("Message composer")
			end := 3
			if mode == "caret" {
				end = 1
			}
			ed.SetTextSelection(1, end)
			h.Frame()
			switch mode {
			case "away", "caret":
				page.Set(1)
				h.Frame()
				page.Set(2)
			case "remount":
				page.Set(2)
			case "slot":
				st.SelectDraftSlot(1)
				h.Frame()
				st.SelectDraftSlot(0)
			case "checkout":
				if !st.CheckoutBlock(st.EnqueueBlock("other", nil, nil).ID) {
					t.Fatal("checkout failed")
				}
				h.Frame()
				if !st.CancelCheckout() {
					t.Fatal("cancel failed")
				}
			}
			h.Frame()
			if a, z := ed.TextSelection(); a != 1 || z != end {
				t.Fatalf("selection %d..%d in %q", a, z, st.Text)
			}
		})
	}
}
