package taginput_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestChipInputFollowsCurrentCommaMode(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true, Suggestions: func() []string { return []string{} }})
	f.values.Set([]string{"北Σ"})
	f.setDraft("北")
	f.Key(ui.Shift, ui.KeyTab)
	if !f.Focused("Remove 北Σ") {
		t.Fatal("expected chip focus with a nonempty draft")
	}
	f.Type("ς,")
	f.check(t, "北ς,", 0, "北Σ")
	if !f.Focused("Tags") || !f.HasText("Create “北ς,”") {
		t.Fatal("an empty directory should still offer creation with a literal comma")
	}
	f.Command("undo")
	f.check(t, "北", 0, "北Σ")

	f.suggestionsSig.Set(nil)
	f.Frame()
	f.Key(ui.Shift, ui.KeyTab)
	if !f.Focused("Remove 北Σ") {
		t.Fatal("expected chip focus after turning suggestions off")
	}
	f.Type("ς,")
	f.check(t, "北ς", 0, "北Σ")
	if !f.Focused("Tags") || !f.HasText("北Σ is already added.") {
		t.Fatal("free entry should consume the delimiter and flag the equivalent spelling")
	}
}

func TestChipNavigationAndRemovalAfterDuplicateReorder(t *testing.T) {
	f := newIMEField(t, taginput.Options{})
	f.values.Set([]string{"same", "middle", "same"})
	f.Key(0, ui.KeyBackspace)
	if !f.Focused("Remove same") {
		t.Fatal("expected the last occurrence to take focus")
	}

	f.values.Set([]string{"left", "same", "middle", "same", "right"})
	f.Frame()
	f.Key(0, ui.KeyRight)
	if !f.Focused("Remove right") {
		t.Fatal("expected the new neighbor of the second occurrence")
	}
	f.Key(0, ui.KeyLeft)
	f.setDraft("keep")
	f.Key(0, ui.KeyDelete)
	f.check(t, "keep", 1, "left", "same", "middle", "right")
	if !f.Focused("Tags") {
		t.Fatal("removal did not return focus to the editor")
	}
}

func TestHoverReusesTagSuggestions(t *testing.T) {
	reads := 0
	f := newIMEField(t, taginput.Options{
		Suggestions: func() []string {
			reads++
			return []string{"beta", "delta"}
		},
	}, true)
	f.Type("e")
	before, made := reads, f.Stats().Made
	f.MustHover("Remove alpha")
	f.MustHover("beta")
	f.MustHover("delta")
	if reads != before || f.Stats().Made != made {
		t.Fatalf("hover triggered %d directory reads and created %d nodes", reads-before, f.Stats().Made-made)
	}
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", "delta")
}

func TestChipHoverBindingCost(t *testing.T) {
	measure := func(n int) int {
		f := newIMEField(t, taginput.Options{}, true)
		tags := make([]string, n)
		for i := range tags {
			tags[i] = fmt.Sprintf("tag%d", i)
		}
		f.values.Set(tags)
		f.Frame()
		a := f.MustAccessByRole(ui.RoleButton, "Remove tag0").Bounds.Center()
		b := f.MustAccessByRole(ui.RoleButton, "Remove tag1").Bounds.Center()
		f.MoveTo(a)
		f.MoveTo(b)
		before := f.Stats().Bindings
		f.MoveTo(a)
		f.MoveTo(b)
		return f.Stats().Bindings - before
	}
	small, large := measure(2), measure(200)
	t.Logf("binding runs for two hover changes with 2 and 200 chips: %d and %d", small, large)
	if small == 0 || large == 0 || large > small+8 {
		t.Fatalf("hover bindings with 2 and 200 chips: %d and %d", small, large)
	}
}

func TestChipPressLosingFocusCancelsRemoval(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyRight} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			f := newIMEField(t, taginput.Options{})
			p := f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
			f.Press(p, 0)
			f.Key(0, key)
			if !f.Focused("Tags") {
				t.Fatal("expected focus to return to editor during press")
			}
			f.Release(p)
			f.check(t, "", 0, "alpha")
			f.Key(0, ui.KeyBackspace)
			f.Key(0, ui.KeyDelete)
			f.check(t, "", 1)
		})
	}
}

func TestChipCommaInputFollowsDynamicSuggestionsOnNewDraft(t *testing.T) {
	t.Run("enables_completion_on_nonempty_draft", func(t *testing.T) {
		state := taginput.NewState("")
		values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
		changes := 0
		h := testkit.New(t, func() {
			taginput.Input(state, values, taginput.Options{
				Label: prop.Str("Tags"),
				Comma: true,
				Suggestions: func() []string {
					if state.Draft.Get() == "" {
						return nil
					}
					return []string{}
				},
				OnChange: func([]string) { changes++ },
			})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustClick("Tags")

		// Control: typing "x," directly in the editor keeps the draft.
		h.Type("x,")
		if state.Draft.Peek() != "x," || changes != 0 || !slices.Equal(values.Peek(), []string{"alpha"}) {
			t.Fatalf("editor control: draft=%q changes=%d values=%v", state.Draft.Peek(), changes, values.Peek())
		}

		// Reset draft, focus alpha chip, and type "x,".
		state.Draft.Set("")
		h.Frame()
		h.Key(0, ui.KeyBackspace)
		if !h.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused")
		}
		h.Type("x,")
		if state.Draft.Peek() != "x," || changes != 0 || !slices.Equal(values.Peek(), []string{"alpha"}) {
			t.Fatalf("chip typing bypassed dynamic completion: draft=%q changes=%d values=%v", state.Draft.Peek(), changes, values.Peek())
		}
		if !h.Focused("Tags") {
			t.Fatal("expected focus returned to editor")
		}
		h.Command("undo")
		if state.Draft.Peek() != "" {
			t.Fatalf("undo after chip typing = %q, want empty", state.Draft.Peek())
		}

		// Paste from focused chip follows the same path.
		h.Key(0, ui.KeyBackspace)
		if !h.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused for paste")
		}
		h.SetClipboard("y,")
		if !h.Command("paste") {
			t.Fatal("chip paste command failed")
		}
		if state.Draft.Peek() != "y," || changes != 0 || !slices.Equal(values.Peek(), []string{"alpha"}) {
			t.Fatalf("chip paste bypassed dynamic completion: draft=%q changes=%d values=%v", state.Draft.Peek(), changes, values.Peek())
		}
	})

	t.Run("disables_completion_on_nonempty_draft_and_preserves_ime_guard", func(t *testing.T) {
		state := taginput.NewState("")
		values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
		changes := 0
		h := testkit.New(t, func() {
			taginput.Input(state, values, taginput.Options{
				Label: prop.Str("Tags"),
				Comma: true,
				Suggestions: func() []string {
					if state.Draft.Get() == "" {
						return []string{"beta"}
					}
					return nil
				},
				OnChange: func([]string) { changes++ },
			})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustClick("Tags")

		// IME commit with trailing comma from chip must still suppress comma split.
		h.Key(0, ui.KeyBackspace)
		if !h.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused")
		}
		h.Compose("bei", 3)
		h.Type("北,")
		if state.Draft.Peek() != "北," || changes != 0 || !slices.Equal(values.Peek(), []string{"alpha"}) {
			t.Fatalf("IME commit from chip split on comma: draft=%q changes=%d values=%v", state.Draft.Peek(), changes, values.Peek())
		}

		// Plain typing from chip when dynamic directory turns nil commits once.
		state.Draft.Set("")
		h.Frame()
		h.Key(0, ui.KeyBackspace)
		if !h.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused")
		}
		h.Type("z,")
		if state.Draft.Peek() != "" || changes != 1 || !slices.Equal(values.Peek(), []string{"alpha", "z"}) {
			t.Fatalf("plain chip comma commit failed: draft=%q changes=%d values=%v", state.Draft.Peek(), changes, values.Peek())
		}
	})
}

func TestSuggestionsTypingAvoidsPerCandidateLabelBindingChurn(t *testing.T) {
	measure := func(n int) int {
		options := make([]string, n)
		for i := range n {
			options[i] = fmt.Sprintf("Choice %04d", i)
		}
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return options },
		}, true)
		f.Key(0, ui.KeyDown)
		f.Frame()
		before := f.Stats().Bindings
		f.Type("C")
		f.Frame()
		return f.Stats().Bindings - before
	}

	b10 := measure(10)
	b1000 := measure(1000)
	t.Logf("suggestion typing binding delta: n=10 -> %d, n=1000 -> %d", b10, b1000)
	if b1000 > b10+32 {
		t.Fatalf("unchanged candidates triggered O(N) binding churn on typing: n=10=%d n=1000=%d", b10, b1000)
	}
}

func TestChipRemovalDoesNotFollowNextChip(t *testing.T) {
	for _, move := range []float32{0, 1, 12} {
		f := newIMEField(t, taginput.Options{})
		f.values.Set([]string{"alpha", "bravo"})
		f.Frame()
		p := f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
		f.ClickAt(p)
		p.X += move
		if move > 5 {
			f.ClickAt(p)
			f.check(t, "", 2)
		} else {
			f.ClickCount(p, 2)
			f.check(t, "", 1, "bravo")
		}
	}
}

func TestDuplicateSupersedesEmptyResults(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"alpha"} }})
	f.values.Set([]string{"alpha"})
	f.Type("alpha")
	f.Key(0, ui.KeyEnter)
	if !f.HasText("alpha is already added.") || f.HasText("No matching options") {
		t.Fatalf("feedback: %v", f.Texts())
	}
}

func TestChipRemovalAfterPostedChange(t *testing.T) {
	var state taginput.State
	original := []string{"alpha", "bravo"}
	values := ui.NewSignalFunc(original, slices.Equal)
	requests := 0
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags"), OnChange: func(next []string) {
			requests++
			// Keep the committed tags visible until the host publishes its snapshot.
			values.Set(original)
			ui.Current().Post(func() { values.Set(next) })
		}})
	}, testkit.WithSize(420, 240))
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
	h.ClickAt(p)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleButton, "Remove bravo").Bounds.Contains(p) {
		t.Fatal("next chip did not replace the first")
	}
	h.ClickCount(p, 2)
	h.Frame()
	if requests != 1 || !slices.Equal(values.Peek(), []string{"bravo"}) {
		t.Fatalf("requests=%d remaining=%v", requests, values.Peek())
	}
}
