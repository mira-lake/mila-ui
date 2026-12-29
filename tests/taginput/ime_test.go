package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

type imeField struct {
	*testkit.Harness
	state          taginput.State
	values         *ui.Signal[[]string]
	suggestionsSig *ui.Signal[[]string]
	changes        int
}

func newIMEField(t *testing.T, options taginput.Options, reduceMotion ...bool) *imeField {
	t.Helper()
	f := &imeField{
		values: ui.NewSignalFunc([]string{"alpha"}, slices.Equal),
	}
	if orig := options.Suggestions; orig != nil {
		f.suggestionsSig = ui.NewSignalFunc([]string{}, nil)
		options.Suggestions = func() []string {
			if f.suggestionsSig.Get() == nil {
				return nil
			}
			return orig()
		}
	}
	options.Label = prop.Str("Tags")
	options.OnChange = func([]string) { f.changes++ }
	var tkOpts []testkit.Option
	tkOpts = append(tkOpts, testkit.WithSize(420, 240))
	if len(reduceMotion) > 0 && reduceMotion[0] {
		tkOpts = append(tkOpts, testkit.WithReduceMotion(true))
	}
	f.Harness = testkit.New(t, func() {
		taginput.Input(&f.state, f.values, options)
	}, tkOpts...)
	f.SetLocale("en")
	if err := f.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *imeField) draft() string {
	if f.state.Draft == nil {
		return ""
	}
	return f.state.Draft.Peek()
}

func (f *imeField) setDraft(v string) {
	f.state.EnsureDraft().Set(v)
	f.Frame()
}

func (f *imeField) check(t *testing.T, draft string, changes int, values ...string) {
	t.Helper()
	gotVals := f.values.Peek()
	if f.draft() != draft || f.changes != changes || !slices.Equal(gotVals, values) {
		t.Fatalf("draft=%q changes=%d values=%q, want %q %d %q", f.draft(), f.changes, gotVals, draft, changes, values)
	}
}

func TestCompositionNavigationBetweenBuilds(t *testing.T) {
	for name, key := range map[string]ui.Key{"left": ui.KeyLeft, "backspace": ui.KeyBackspace} {
		t.Run(name, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{})
			f.Compose("a", 1)
			f.Key(0, key)
			if !f.Focused("Tags") {
				t.Fatal("starting composition moved focus out of the editor")
			}
			f.check(t, "", 0, "alpha")

			f.Compose("", 0)
			f.Key(0, key)
			if !f.Focused("Remove alpha") {
				t.Fatal("end of composition did not restore navigation to the last tag")
			}
			f.check(t, "", 0, "alpha")
		})
	}
}

func TestEnterAfterCompositionEnds(t *testing.T) {
	f := newIMEField(t, taginput.Options{})
	f.Type("beta")
	f.Compose("x", 1)
	f.Compose("", 0)
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", "beta")
}

func TestEnterAfterCandidateConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		suggestions                 []string
		prefix, text, option, added string
	}{
		{"free", nil, "be", "ta", "", "beta"},
		{"suggestion", []string{"Berlin", "Beta"}, "be", "ta", "Beta", "Beta"},
		{"create", []string{}, "be", "ta", "Create “beta”", "beta"},
		{"duplicate", []string{"Beta"}, "AL", "PHA", "", ""},
	} {
		for _, timing := range []string{"direct", "frame-after-commit"} {
			t.Run(tc.name+"/"+timing, func(t *testing.T) {
				var sugFn func() []string
				if tc.suggestions != nil {
					list := slices.Clone(tc.suggestions)
					sugFn = func() []string { return list }
				}
				f := newIMEField(t, taginput.Options{Suggestions: sugFn})
				f.Type(tc.prefix)
				f.Compose("x", 1)
				f.Key(ui.Ctrl, ui.KeyEnter)
				f.Type(tc.text)
				if timing == "frame-after-commit" {
					f.Frame()
					f.check(t, tc.prefix+tc.text, 0, "alpha")
					if f.HasText("alpha is already added.") {
						t.Fatal("candidate confirmation showed duplicate feedback")
					}
					if tc.option != "" {
						if _, ok := f.AccessByRole(ui.RoleListItem, tc.option); !ok {
							t.Fatalf("missing filtered row %q", tc.option)
						}
					}
				}
				f.Key(0, ui.KeyEnter)
				if tc.added == "" {
					f.check(t, "ALPHA", 0, "alpha")
					if !f.HasText("alpha is already added.") {
						t.Fatal("explicit Enter on a duplicate did not show feedback")
					}
				} else {
					f.check(t, "", 1, "alpha", tc.added)
				}
				if !f.Focused("Tags") {
					t.Fatal("confirmation moved focus out of the editor")
				}
			})
		}
	}
}

func TestCommaAtCompositionBoundary(t *testing.T) {
	t.Run("candidate-contains-comma-before-frame", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei,", 4)
		f.Key(ui.Ctrl, ui.KeyEnter)
		f.Type("北,")
		f.check(t, "北,", 0, "alpha")
	})
	t.Run("candidate-contains-comma-after-frame", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei,", 4)
		f.Frame()
		f.Key(ui.Ctrl, ui.KeyEnter)
		f.Type("北,")
		f.check(t, "北,", 0, "alpha")
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "北,")
	})
	t.Run("comma-after-candidate", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei", 3)
		f.Type("北")
		f.Type(",")
		f.check(t, "", 1, "alpha", "北")
	})
	t.Run("comma-after-cancel", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Type("beta")
		f.Compose("x", 1)
		f.Compose("", 0)
		f.Type(",")
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("confirmed-comma-after-clear", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Type("beta")
		f.Compose(",", 1)
		f.Key(ui.Ctrl, ui.KeyEnter)
		f.Compose("", 0)
		f.Type(",")
		f.check(t, "beta,", 0, "alpha")
	})
	t.Run("new-text-after-cancel-and-frame", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("x", 1)
		f.Compose("", 0)
		f.Frame()
		f.Type("beta,")
		f.check(t, "", 1, "alpha", "beta")
	})
}

func TestCandidateKeyKeepsOtherActions(t *testing.T) {
	t.Run("previous-enter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{})
		f.Type("beta")
		f.Key(0, ui.KeyEnter)
		f.Compose("x", 1)
		f.Key(ui.Ctrl, ui.KeyEnter)
		f.Compose("", 0)
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("suggestion-click", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"Beta"} }})
		f.Type("be")
		row, ok := f.AccessByRole(ui.RoleListItem, "Beta")
		if !ok {
			t.Fatal("missing Beta suggestion")
		}
		pt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
		f.ClickAt(pt)
		f.check(t, "", 1, "alpha", "Beta")
	})
}

func TestPendingInputWhenSuggestionsAreRemoved(t *testing.T) {
	t.Run("explicit-enter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"Beta"} }})
		f.Type("be")
		f.suggestionsSig.Set(nil)
		f.Frame()
		f.Type("ta")
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("candidate-comma", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"Beta"} }, Comma: true})
		f.Compose("bei", 3)
		f.suggestionsSig.Set(nil)
		f.Frame()
		f.Type("北,")
		f.check(t, "北,", 0, "alpha")
	})
}

func TestFocusedChipIMEBoundary(t *testing.T) {
	focusAlphaChip := func(t *testing.T, f *imeField) {
		t.Helper()
		f.Key(0, ui.KeyBackspace)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused")
		}
	}

	// 1. Cross-frame commit without Enter while preedit is marked suppresses comma split.
	t.Run("cross-frame-commit-without-enter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		focusAlphaChip(t, f)
		f.Compose("bei", 3)
		f.Frame()
		f.Type("北,")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "北,", 0, "alpha")
	})

	// 2. Enter confirmation survives Compose("") and frame before committed text arrives.
	t.Run("enter-confirmed-across-clear-and-frame", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		focusAlphaChip(t, f)
		f.Compose("bei,", 4)
		f.Key(0, ui.KeyEnter)
		f.Compose("", 0)
		f.Frame()
		f.Type("北,")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "北,", 0, "alpha")
	})

	// 3. Focused chip starts IME -> cancels -> frame -> typing "beta," commits via comma.
	t.Run("cancel-frame-then-comma-commit", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		focusAlphaChip(t, f)
		f.Compose("x", 1)
		f.Compose("", 0)
		f.Frame()
		f.Type("beta,")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})

	// 4. IME committing a single ASCII comma preserves it as candidate text (no comma split).
	t.Run("ime-single-comma-commit", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.setDraft("beta")
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose(",", 1)
		f.Type(",")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "beta,", 0, "alpha")
	})

	// 5. Real cancel (Escape or physical comma key after clear) commits via comma delimiter.
	t.Run("escape-cancel-then-comma-delimiter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.setDraft("beta")
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose("x", 1)
		f.Key(0, ui.KeyEscape)
		f.Compose("", 0)
		f.Type(",")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("physical-comma-key-after-clear", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.setDraft("beta")
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose("x", 1)
		f.Compose("", 0)
		f.Key(0, ui.KeyComma)
		f.Type(",")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("literal-comma-direct", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.setDraft("beta")
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Type(",")
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})
}

func TestFocusedChipIMEIsolatedAcrossChipFocusChange(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"delete-after-shift-tab", ui.KeyDelete},
		{"backspace-after-shift-tab", ui.KeyBackspace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{Comma: true})
			f.values.Set([]string{"first", "second"})
			f.Frame()

			// Focus the second chip and start an IME composition there.
			f.Key(0, ui.KeyBackspace)
			if !f.Focused("Remove second") {
				t.Fatal("expected second chip focused")
			}
			f.Compose("zhong", 5)

			// Move focus to the first chip via Shift+Tab and delete it; the prior
			// chip's IME state must not block Delete/Backspace on the newly focused chip.
			f.Key(ui.Shift, ui.KeyTab)
			if !f.Focused("Remove first") {
				t.Fatal("Shift+Tab did not focus first chip")
			}
			f.Key(0, tc.key)
			if !f.Focused("Tags") {
				t.Fatal("expected focus to return to editor after removing first chip")
			}
			f.check(t, "", 1, "second")
		})
	}
}

func TestChipPressBlockedByComposition(t *testing.T) {
	t.Run("compose_during_press", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{})
		pt := f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
		f.Press(pt, 0)
		f.Compose("test", 4)
		f.Key(0, ui.KeyDelete)
		f.check(t, "", 0, "alpha")
		if !f.Focused("Remove alpha") {
			t.Fatal("expected focus to stay on alpha chip during composition")
		}
		f.Release(pt)
		f.Frame()
		f.check(t, "", 0, "alpha")
	})

	t.Run("compose_starts_and_cancels_before_release", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{})
		pt := f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
		f.Press(pt, 0)
		f.Compose("test", 4)
		f.Compose("", 0)
		f.Release(pt)
		f.Frame()
		f.check(t, "", 0, "alpha")

		// A fresh click after composition ends removes the chip once.
		f.ClickAt(pt)
		f.Frame()
		f.check(t, "", 1)
	})

	t.Run("click_while_focused_chip_composing", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{})
		f.Key(0, ui.KeyBackspace)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused")
		}
		f.Compose("test", 4)
		pt := f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
		f.ClickAt(pt)
		f.Frame()
		f.check(t, "", 0, "alpha")

		// Cancel composition, then fresh click removes once.
		f.Compose("", 0)
		f.ClickAt(pt)
		f.Frame()
		f.check(t, "", 1)
	})
}

func TestTagReadOnlyCancelsComposition(t *testing.T) {
	for _, suggestions := range []bool{false, true} {
		ro := ui.NewSignal(false)
		options := taginput.Options{ReadOnly: ro.Get}
		if suggestions {
			options.Suggestions = func() []string { return []string{"beta"} }
		}
		f := newIMEField(t, options, true)
		f.Type("b")
		f.Compose("文", 1)
		if _, ok := f.TextInputState().Client.MarkedRange(); !ok {
			t.Fatal("missing preedit")
		}
		ro.Set(true)
		f.Frame()
		ro.Set(false)
		f.Frame()
		f.SetFocused(false)
		f.SettleFrames(2)
		if f.draft() != "b" || f.changes != 0 || !slices.Equal(f.values.Peek(), []string{"alpha"}) {
			t.Errorf("suggestions=%t draft=%q changes=%d values=%q", suggestions, f.draft(), f.changes, f.values.Peek())
		}
	}
}

func TestHostAddsDuplicateDuringCompletion(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"alphabet"} }})
	f.Type("alph")
	f.values.Set([]string{"alpha", " ALPH "})
	f.Frame()
	f.Key(0, ui.KeyEnter)
	f.check(t, "alph", 0, "alpha", " ALPH ")
}

func TestOtherChipPressDuringComposition(t *testing.T) {
	for _, chip := range []bool{false, true} {
		f := newIMEField(t, taginput.Options{})
		f.values.Set([]string{"alpha", "beta"})
		f.Frame()
		if chip {
			f.Key(0, ui.KeyBackspace)
		}
		f.Compose("ni", 2)
		f.ClickAt(f.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center())
		if f.changes != 0 {
			t.Errorf("chip=%t: removed during composition", chip)
		} else if f.draft() != "" || (chip && !f.Focused("Remove beta")) || (!chip && !f.Focused("Tags")) {
			t.Errorf("chip=%t: composition interrupted, draft=%q", chip, f.draft())
		}
	}
}

func TestHostRemovesFocusedChip(t *testing.T) {
	f := newIMEField(t, taginput.Options{})
	f.Key(0, ui.KeyBackspace)
	f.values.Set(nil)
	f.Frame()
	f.Type("x")
	f.check(t, "x", 0)
}
