package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagInputChipFocusRoundTripDuringPressCancelsRemoval(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)

	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{
			Label: prop.Str("Tags"),
		})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	chip, ok := h.AccessByRole(ui.RoleButton, "Remove alpha")
	if !ok {
		t.Fatalf("missing alpha chip button; access=%+v", h.AccessAll())
	}
	pt := ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2}

	// Press alpha, move keyboard focus away to beta and back to alpha, then release.
	h.Press(pt, 0)
	h.Key(0, ui.KeyRight)
	if !h.Focused("Remove beta") {
		t.Fatalf("expected focus to move to beta while alpha held")
	}
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Remove alpha") {
		t.Fatalf("expected focus to return to alpha before release")
	}
	h.Release(pt)
	h.Frame()

	if !slices.Equal(values.Peek(), []string{"alpha", "beta"}) {
		t.Fatalf("releasing alpha after focus round-trip deleted chip: values=%v", values.Peek())
	}

	// A clean subsequent click must still remove the chip.
	h.ClickAt(pt)
	h.Frame()
	if !slices.Equal(values.Peek(), []string{"beta"}) {
		t.Fatalf("clean click after canceled round-trip failed to remove chip: values=%v", values.Peek())
	}
}

func TestTagInputDynamicLabelLinksLabelledBy(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	labelSig := ui.NewSignal("")

	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{
			Label: labelSig.Get,
		})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Transition Label from initially empty to non-empty after mount.
	labelSig.Set("Project tags")
	h.SettleFrames(2)

	// Clicking the dynamically mounted label text must focus the input via LabelledBy.
	labelBounds := h.MustFind("Project tags")
	h.ClickAt(labelBounds.Center())
	h.Frame()
	if !h.Focused("Project tags") {
		t.Fatal("clicking dynamically mounted label did not focus tag input (missing LabelledBy link)")
	}
}

func TestSuggestionsAutoCompleteResetsWhenDirectoryNil(t *testing.T) {
	// Baseline plain input without Suggestions getter.
	plainState := taginput.NewState("")
	plainValues := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
	plain := testkit.New(t, func() {
		taginput.Input(plainState, plainValues, taginput.Options{Label: prop.Str("Plain")})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	plainNode := plain.MustAccessByRole(ui.RoleTextField, "Plain")
	if plainNode.AutoComplete != ui.AutoCompleteNone {
		t.Fatalf("plain input AutoComplete = %q, want none", plainNode.AutoComplete)
	}

	dir := ui.NewSignalFunc([]string(nil), nil)
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{
			Label:       prop.Str("Tags"),
			Suggestions: dir.Get,
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Initially nil directory behaves like a plain text field.
	node := h.MustAccessByRole(ui.RoleTextField, "Tags")
	if node.AutoComplete != ui.AutoCompleteNone {
		t.Fatalf("initial nil directory AutoComplete = %q, want none", node.AutoComplete)
	}

	// Non-nil empty directory activates combobox + list autocomplete.
	dir.Set([]string{})
	h.SettleFrames(2)
	combo := h.MustAccessByRole(ui.RoleComboBox, "Tags")
	if combo.AutoComplete != ui.AutoCompleteList {
		t.Fatalf("empty non-nil directory AutoComplete = %q, want list", combo.AutoComplete)
	}

	// Open with a match, then switch directory back to nil.
	dir.Set([]string{"beta"})
	h.Frame()
	h.MustClick("Tags")
	h.Type("b")
	dir.Set(nil)
	h.SettleFrames(2)

	node = h.MustAccessByRole(ui.RoleTextField, "Tags")
	if node.Expanded || node.AutoComplete != ui.AutoCompleteNone {
		t.Fatalf("after returning to nil directory: expanded=%t AutoComplete=%q, want false/none", node.Expanded, node.AutoComplete)
	}
}

func TestEmptyStringChipNotHighlightedAsDuplicate(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"", "alpha"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags")})
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	emptyChip := h.MustAccessByRole(ui.RoleButton, "Remove ")
	alphaChip := h.MustAccessByRole(ui.RoleButton, "Remove alpha")
	img := h.Image()
	emptyPx := img.RGBAAt(int(emptyChip.Bounds.X+4), int(emptyChip.Bounds.Y+4))
	alphaPx := img.RGBAAt(int(alphaChip.Bounds.X+4), int(alphaChip.Bounds.Y+4))
	if emptyPx != alphaPx {
		t.Fatalf("empty-string chip resting background %v differed from normal chip %v", emptyPx, alphaPx)
	}
}

func TestSuggestionsEmptyQueryAutoHighlightCurrentBehavior(t *testing.T) {
	t.Run("backspace_to_empty_clears_highlight", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"beta"} },
		}, true)
		f.Type("b")
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if row, ok := f.AccessByRole(ui.RoleListItem, "beta"); ok && row.Focused {
			t.Fatal("clearing query to empty must not auto-highlight first suggestion")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 0, "alpha")

		// Arrow keys still enter the candidate list and allow Enter to commit.
		f.Key(0, ui.KeyDown)
		f.Frame()
		row := f.MustAccessByRole(ui.RoleListItem, "beta")
		if !row.Focused {
			t.Fatal("Down arrow from empty query did not highlight first suggestion")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("whitespace_only_and_host_clear", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"beta"} },
		}, true)
		f.Type(" ")
		f.Frame()
		if row, ok := f.AccessByRole(ui.RoleListItem, "beta"); ok && row.Focused {
			t.Fatal("whitespace-only query must not auto-highlight first suggestion")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, " ", 0, "alpha")

		f.setDraft("b")
		f.Key(0, ui.KeyEscape)
		f.setDraft("")
		if _, open := f.AccessByRole(ui.RoleList, ""); open {
			t.Fatal("host clear after Escape must not reopen suggestion popup")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 0, "alpha")

		// Arrow key still opens and enters the list from closed empty query.
		f.Key(0, ui.KeyDown)
		f.Frame()
		if row := f.MustAccessByRole(ui.RoleListItem, "beta"); !row.Focused {
			t.Fatal("Down arrow on closed empty query did not highlight first suggestion")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "beta")
	})
}

func TestSuggestionsPressAcrossDraftReplaceCurrentBehavior(t *testing.T) {
	t.Run("replace_draft_invalidates_press", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"beta", "best"} },
		}, true)
		f.Type("b")
		f.Frame()
		pt := f.MustAccessByRole(ui.RoleListItem, "beta").Bounds.Center()
		f.Press(pt, 0)
		f.setDraft("eta")
		f.Release(pt)
		f.Frame()
		f.check(t, "eta", 0, "alpha")

		// A fresh click after the canceled press commits normally.
		pt = f.MustAccessByRole(ui.RoleListItem, "beta").Bounds.Center()
		f.ClickAt(pt)
		f.Frame()
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("round_trip_draft_replace_invalidates_press", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"beta", "best"} },
		}, true)
		f.Type("b")
		f.Frame()
		pt := f.MustAccessByRole(ui.RoleListItem, "beta").Bounds.Center()
		f.Press(pt, 0)
		f.setDraft("eta")
		f.setDraft("b")
		f.Release(pt)
		f.Frame()
		f.check(t, "b", 0, "alpha")
	})
}
