package taginput_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestChipInputFollowsCurrentCommaMode(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true, Suggestions: []string{}})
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
		SuggestionsFunc: func() []string {
			reads++
			return []string{"beta", "delta"}
		},
		ReduceMotion: true,
	})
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
		f := newIMEField(t, taginput.Options{ReduceMotion: true})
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
