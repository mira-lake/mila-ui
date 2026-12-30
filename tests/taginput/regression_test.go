package taginput_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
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

func TestSuggestionsStationaryPointerEmptyQueryAndReorder(t *testing.T) {
	t.Run("stationary_pointer_backspace_to_empty", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"apple", "beta"} },
		}, true)
		f.Type("b")
		f.Frame()
		betaRow := f.MustAccessByRole(ui.RoleListItem, "beta")
		pt := betaRow.Bounds.Center()
		f.MoveTo(pt)
		f.Frame()

		// Backspace to empty shifts "apple" under the stationary pointer.
		f.Key(0, ui.KeyBackspace)
		f.SettleFrames(2)
		if row, ok := f.AccessByRole(ui.RoleListItem, "apple"); ok && row.Focused {
			t.Fatal("stationary pointer re-activated shifted row after clearing query")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 0, "alpha")

		// Real pointer movement over "apple" still activates it.
		f.MoveTo(ui.Point{X: pt.X + 4, Y: pt.Y})
		f.Frame()
		if row := f.MustAccessByRole(ui.RoleListItem, "apple"); !row.Focused {
			t.Fatal("real pointer movement did not activate hovered suggestion")
		}
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "apple")
	})

	t.Run("stationary_pointer_does_not_steal_reorder_scroll", func(t *testing.T) {
		initial := make([]string, 40)
		for i := range initial {
			initial[i] = fmt.Sprintf("Choice %02d", i)
		}
		options := ui.NewSignalFunc(initial, slices.Equal)
		state := taginput.NewState("")
		values := ui.NewSignalFunc([]string{"web"}, slices.Equal)
		h := testkit.New(t, func() {
			taginput.Input(state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: options.Get,
			})
		}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustClick("Tags")

		h.Type("Ch")
		h.Frame()
		firstPt := h.MustAccessByRole(ui.RoleListItem, "Choice 00").Bounds.Center()
		h.MoveTo(firstPt)
		h.Key(0, ui.KeyDown)
		h.Frame()
		if row := h.MustAccessByRole(ui.RoleListItem, "Choice 01"); !row.Focused {
			t.Fatal("Down arrow did not focus Choice 01")
		}

		// Reorder Choice 00 and Choice 01 to the end while pointer sits stationary at top row.
		reordered := append(slices.Clone(initial[2:]), initial[0], initial[1])
		options.Set(reordered)
		h.SettleFrames(3)

		row := h.MustAccessByRole(ui.RoleListItem, "Choice 01")
		if !row.Focused || row.Offscreen {
			t.Fatalf("stationary pointer broke reorder highlight/scroll: focused=%t offscreen=%t bounds=%v", row.Focused, row.Offscreen, row.Bounds)
		}
		h.Key(0, ui.KeyEnter)
		if !slices.Equal(values.Peek(), []string{"web", "Choice 01"}) {
			t.Fatalf("committed tags = %q, want [web Choice 01]", values.Peek())
		}
	})
}

func TestSuggestionsTouchSwipeCancelsClickAndTapCommits(t *testing.T) {
	options := make([]string, 40)
	for i := range options {
		options[i] = fmt.Sprintf("Choice %02d", i)
	}

	t.Run("horizontal_swipe_past_slop_inside_wide_row_cancels", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return options },
		}, true)
		f.Key(0, ui.KeyDown)
		f.Frame()
		b := f.MustAccessByRole(ui.RoleListItem, "Choice 01").Bounds
		start := ui.Point{X: b.X + b.W*0.35, Y: b.Y + b.H/2}
		end := ui.Point{X: start.X + 48, Y: start.Y}
		if !b.Contains(start) || !b.Contains(end) {
			t.Fatalf("swipe endpoints not inside wide row %v: start=%v end=%v", b, start, end)
		}
		f.FingerDown(start)
		f.FingerMove(end)
		f.FingerUp(end)
		f.Frame()
		f.check(t, "", 0, "alpha")
	})

	t.Run("clean_touch_tap_commits", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return options },
		}, true)
		f.Key(0, ui.KeyDown)
		f.Frame()
		pt := f.MustAccessByRole(ui.RoleListItem, "Choice 01").Bounds.Center()
		f.FingerDown(pt)
		f.FingerUp(pt)
		f.Frame()
		f.check(t, "", 1, "alpha", "Choice 01")
	})

	t.Run("touch_tap_across_draft_replace_cancels", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{
			Suggestions: func() []string { return []string{"beta", "best"} },
		}, true)
		f.Type("b")
		f.Frame()
		pt := f.MustAccessByRole(ui.RoleListItem, "beta").Bounds.Center()
		f.FingerDown(pt)
		f.setDraft("eta")
		f.FingerUp(pt)
		f.Frame()
		f.check(t, "eta", 0, "alpha")
	})
}

func TestSuggestionSelectionPaint(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"beta", "best"} }}, true)
	f.Type("b")
	f.Frame()
	tok := f.Tokens().Peek()
	check := func(name string, fill s.Color) {
		t.Helper()
		row := f.MustAccessByRole(ui.RoleListItem, name)
		if !row.Selected {
			t.Errorf("%s lacks accessible selection", name)
		}
		pt := row.Bounds.Center()
		got := f.Image().RGBAAt(int(pt.X), int(pt.Y))
		if want := theme.Composite(fill, tok.Surface.OverlayOpaque); !testkit.ColorNear(got, want) {
			t.Errorf("%s suggestion = %v, want %v", name, got, want)
		}
	}
	f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "best").Bounds.Center())
	f.Frame()
	check("best", tok.Selection.SurfaceHover)
	f.Key(0, ui.KeyUp)
	check("beta", tok.Selection.Surface)
}

func TestChipFrameTracksInteractionWithoutResizing(t *testing.T) {
	for _, ac := range append(testkit.StandardAppearances(), testkit.AppearanceCase{Name: "black-high", Opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}}) {
		t.Run(ac.Name, func(t *testing.T) {
			state := taginput.NewState("")
			values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
			invalid, disabled := ui.NewSignal(false), ui.NewSignal(false)
			h := testkit.New(t, func() {
				taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags"), Invalid: invalid.Get}).Disabled(disabled.Get)
			}, testkit.WithSize(420, 160), testkit.WithAppearanceOptions(ac.Opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			tok := h.Tokens().Peek()
			chip := h.MustAccessByRole(ui.RoleButton, "Remove alpha")
			r := chip.Bounds
			check := func(phase string, edge s.Color) {
				t.Helper()
				h.SettleFrames(2)
				current := h.MustAccessByRole(ui.RoleButton, "Remove alpha")
				if current.ID != chip.ID || current.Bounds != r || r.H != 24 {
					t.Fatalf("%s: chip changed: %v -> %v", phase, r, current.Bounds)
				}
				img := h.Image()
				x, y := int(r.X), int(r.Center().Y)
				bg := tok.Surface.Raised
				if disabled.Peek() {
					bg = tok.Disabled.Surface
				}
				for dx, want := range map[int]s.Color{0: theme.Composite(edge, bg), 4: bg} {
					p := img.RGBAAt(x+dx, y)
					if !testkit.RGBANear(p, testkit.ColorFromStyle(want), 1) {
						t.Errorf("%s: chip at offset %d = %v, want %v", phase, dx, p, want)
					}
				}
			}
			check("idle", tok.Border.Subtle)
			h.MoveTo(r.Center())
			hover := tok.Border.Control
			if ac.Opts.HighContrast {
				hover = tok.Border.Strong
			}
			check("hover", hover)
			h.MoveTo(ui.Point{})
			if err := h.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyLeft)
			if !h.Focused("Remove alpha") {
				t.Fatal("arrow did not focus chip")
			}
			check("focus", tok.Focus.Ring)
			h.Key(0, ui.KeyRight)
			invalid.Set(true)
			check("invalid field", tok.Border.Subtle)
			disabled.Set(true)
			h.MoveTo(r.Center())
			check("disabled", tok.Disabled.Border)
		})
	}
}
