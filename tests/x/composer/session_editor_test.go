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

func TestSelectionBeforeEditorCallback(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.ReplaceDraft("word")
	show := ui.NewSignal(true)
	var ed *ui.TextAreaElement
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		ui.Show(show.Get, func() {
			composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) {
				if ed != nil {
					if a, z := e.TextSelection(); a != 1 || z != 3 {
						t.Errorf("callback selection %d..%d", a, z)
					}
					e.SetTextSelection(2, 4)
				}
				ed = e
			}})
		})
	})
	h.MustFocus("Message composer")
	ed.SetTextSelection(1, 3)
	h.Frame()
	show.Set(false)
	h.Frame()
	show.Set(true)
	h.Frame()
	h.MustFocus("Message composer")
	h.Type("X")
	if st.Text != "woX" {
		t.Fatalf("override lost: %q", st.Text)
	}
}

func TestDetachedDraftReplacementSelection(t *testing.T) {
	for _, op := range []string{"slot", "checkout"} {
		t.Run(op, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("abc")
			show := ui.NewSignal(true)
			var ed *ui.TextAreaElement
			h := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.Show(show.Get, func() { composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }}) })
			})
			h.MustFocus("Message composer")
			ed.SetTextSelection(1, 1)
			h.Frame()
			show.Set(false)
			h.Frame()
			st.Text = "e\u0301"
			if op == "slot" {
				if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
					t.Fatal("slot failed")
				}
			} else if !st.CheckoutBlock(st.EnqueueBlock("other", nil, nil).ID) || !st.CancelCheckout() {
				t.Fatal("checkout failed")
			}
			show.Set(true)
			h.Frame()
			if a, z := ed.TextSelection(); a != 2 || z != 2 {
				t.Fatalf("stale selection %d..%d in %q", a, z, st.Text)
			}
		})
	}
}
