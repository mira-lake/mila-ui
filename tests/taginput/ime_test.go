package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

type imeField struct {
	*ui.Tester
	options taginput.Options
	state   taginput.State
	values  []string
	changes int
	next    []func()
}

func newIMEField(t *testing.T, options taginput.Options) *imeField {
	t.Helper()
	f := &imeField{options: options, values: []string{"alpha"}}
	f.options.Label = "Tags"
	f.options.OnChange = func([]string) { f.changes++ }
	builds := 0
	f.Tester = ui.NewTester(func(c *ui.Context) {
		builds++
		taginput.Input(c, &f.state, &f.values, f.options)
		frame := builds
		for _, event := range f.next {
			c.WriteClipboardThen("", func(err error) {
				if err != nil || builds != frame {
					t.Fatalf("dispatch before rebuild: frame=%d builds=%d err=%v", frame, builds, err)
				}
				event()
			})
		}
		f.next = nil
	}, 420, 240)
	f.SetLocale("en")
	if err := f.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *imeField) batch(events ...func()) {
	f.next = events
	f.Frame()
}

func (f *imeField) check(t *testing.T, draft string, changes int, values ...string) {
	t.Helper()
	if f.state.Draft != draft || f.changes != changes || !slices.Equal(f.values, values) {
		t.Fatalf("draft=%q changes=%d values=%q, want %q %d %q", f.state.Draft, f.changes, f.values, draft, changes, values)
	}
}

func TestCompositionNavigationBetweenBuilds(t *testing.T) {
	for name, key := range map[string]ui.Key{"left": ui.KeyLeft, "backspace": ui.KeyBackspace} {
		t.Run(name, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{})
			press := func() { f.Key(0, key) }
			f.batch(func() { f.Compose("a", 1) }, press)
			if !f.Focused("Tags") {
				t.Fatal("starting composition moved focus out of the editor")
			}
			f.check(t, "", 0, "alpha")

			f.batch(func() { f.Compose("", 0) }, press)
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
	enter := func() { f.Key(0, ui.KeyEnter) }
	f.batch(func() { f.Compose("", 0) }, enter)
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
		for _, timing := range []string{"same-frame", "rebuild-during-composition", "rebuild-after-commit"} {
			t.Run(tc.name+"/"+timing, func(t *testing.T) {
				f := newIMEField(t, taginput.Options{Suggestions: tc.suggestions})
				f.Type(tc.prefix)
				compose := func() { f.Compose("x", 1) }
				enter := func() { f.Key(0, ui.KeyEnter) }
				var events []func()
				if timing == "rebuild-during-composition" {
					compose()
				} else {
					events = append(events, compose)
				}
				events = append(events, func() { f.Key(ui.Ctrl, ui.KeyEnter) }, func() { f.Type(tc.text) })
				if timing == "rebuild-after-commit" {
					f.batch(events...)
					f.check(t, tc.prefix+tc.text, 0, "alpha")
					if f.HasText("alpha is already added.") {
						t.Fatal("candidate confirmation showed duplicate feedback")
					}
					if tc.option != "" {
						if _, ok := f.AccessByRole(ui.RoleOption, tc.option); !ok {
							t.Fatalf("missing filtered row %q", tc.option)
						}
					}
					enter()
				} else {
					f.batch(append(events, enter)...)
				}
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
	t.Run("candidate-contains-comma-before-rebuild", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.batch(func() { f.Compose("bei,", 4) }, func() { f.Key(ui.Ctrl, ui.KeyEnter) }, func() { f.Type("北,") })
		f.check(t, "北,", 0, "alpha")
	})
	t.Run("candidate-contains-comma-after-rebuild", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei,", 4)
		f.batch(func() { f.Key(ui.Ctrl, ui.KeyEnter) }, func() { f.Type("北,") })
		f.check(t, "北,", 0, "alpha")
		f.Key(0, ui.KeyEnter)
		f.check(t, "", 1, "alpha", "北,")
	})
	t.Run("comma-after-candidate", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei", 3)
		f.batch(func() { f.Type("北") }, func() { f.Type(",") })
		f.check(t, "", 1, "alpha", "北")
	})
	t.Run("comma-after-cancel", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Type("beta")
		f.Compose("x", 1)
		f.batch(func() { f.Compose("", 0) }, func() { f.Type(",") })
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("clear-before-replacement", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("bei", 3)
		f.batch(func() { f.Compose("", 0) }, func() { f.Type("北,") })
		f.check(t, "北,", 0, "alpha")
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
	t.Run("new-text-after-cancel-and-rebuild", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.Compose("x", 1)
		f.Compose("", 0)
		f.Type("beta,")
		f.check(t, "", 1, "alpha", "beta")
	})
}

func TestCandidateKeyKeepsOtherActions(t *testing.T) {
	t.Run("previous-enter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{})
		f.Type("beta")
		f.batch(func() { f.Key(0, ui.KeyEnter) }, func() { f.Compose("x", 1) },
			func() { f.Key(ui.Ctrl, ui.KeyEnter) }, func() { f.Compose("", 0) })
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("suggestion-click", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: []string{"Beta"}})
		f.Type("be")
		row, ok := f.AccessByRole(ui.RoleOption, "Beta")
		if !ok {
			t.Fatal("missing Beta suggestion")
		}
		x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
		f.Press(x, y)
		f.batch(func() { f.Compose("x", 1) }, func() { f.Key(ui.Ctrl, ui.KeyEnter) },
			func() { f.Compose("", 0) }, func() { f.Release(x, y) })
		f.check(t, "", 1, "alpha", "Beta")
	})
}

func TestPendingInputWhenSuggestionsAreRemoved(t *testing.T) {
	t.Run("explicit-enter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: []string{"Beta"}})
		f.Type("be")
		f.batch(func() { f.Type("ta") }, func() { f.Key(0, ui.KeyEnter) }, func() { f.options.Suggestions = nil })
		f.check(t, "", 1, "alpha", "beta")
	})
	t.Run("candidate-comma", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Suggestions: []string{"Beta"}, Comma: true})
		f.Compose("bei", 3)
		f.batch(func() { f.Type("北,") }, func() { f.options.Suggestions = nil })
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

	// 1. Same-batch Compose("") + InputText preserves IME preedit commit (no comma split).
	t.Run("same-batch-clear-then-text", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		focusAlphaChip(t, f)
		f.Compose("bei", 3)
		f.batch(func() { f.Compose("", 0) }, func() { f.Type("北,") })
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "北,", 0, "alpha")
	})

	// 2. Cross-frame commit without Enter while preedit is marked suppresses comma split.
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

	// 3. Enter confirmation survives Compose("") and rebuild before committed text arrives.
	t.Run("enter-confirmed-across-clear-and-rebuild", func(t *testing.T) {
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

	// 4. Focused chip starts IME -> cancels -> rebuilds -> typing "beta," commits via comma.
	t.Run("cancel-rebuild-then-comma-commit", func(t *testing.T) {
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

	// 5. IME committing a single ASCII comma preserves it as candidate text (no comma split).
	t.Run("ime-single-comma-commit", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.state.Draft = "beta"
		f.Frame()
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose(",", 1)
		f.batch(func() { f.Compose("", 0) }, func() { f.Type(",") })
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "beta,", 0, "alpha")
	})

	// 6. Real cancel (Escape or physical comma key after clear) commits via comma delimiter.
	t.Run("escape-cancel-then-comma-delimiter", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.state.Draft = "beta"
		f.Frame()
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose("x", 1)
		f.batch(func() { f.Key(0, ui.KeyEscape) }, func() { f.Compose("", 0) }, func() { f.Type(",") })
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("physical-comma-key-after-clear", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.state.Draft = "beta"
		f.Frame()
		f.Key(ui.Shift, ui.KeyTab)
		if !f.Focused("Remove alpha") {
			t.Fatal("expected alpha chip focused with existing draft")
		}
		f.Compose("x", 1)
		f.batch(func() { f.Compose("", 0) }, func() { f.TypeKey(0, ui.KeyComma, ",") })
		if !f.Focused("Tags") {
			t.Fatal("expected focus moved to editor")
		}
		f.check(t, "", 1, "alpha", "beta")
	})

	t.Run("literal-comma-direct", func(t *testing.T) {
		f := newIMEField(t, taginput.Options{Comma: true})
		f.state.Draft = "beta"
		f.Frame()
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
		name      string
		key       ui.Key
		sameBatch bool
	}{
		{"delete-after-shift-tab", ui.KeyDelete, false},
		{"backspace-after-shift-tab", ui.KeyBackspace, false},
		{"delete-same-batch-shift-tab", ui.KeyDelete, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{Comma: true})
			f.values = []string{"first", "second"}
			f.Frame()

			// Focus the second chip and start an IME composition there.
			f.Key(0, ui.KeyBackspace)
			if !f.Focused("Remove second") {
				t.Fatal("expected second chip focused")
			}
			f.Compose("zhong", 5)

			// Move focus to the first chip via Shift+Tab and delete it; the prior
			// chip's IME state must not block Delete/Backspace on the newly focused chip.
			if tc.sameBatch {
				f.batch(func() { f.Key(ui.Shift, ui.KeyTab) }, func() { f.Key(0, tc.key) })
			} else {
				f.Key(ui.Shift, ui.KeyTab)
				if !f.Focused("Remove first") {
					t.Fatal("Shift+Tab did not focus first chip")
				}
				f.Key(0, tc.key)
			}
			if !f.Focused("Tags") {
				t.Fatal("expected focus to return to editor after removing first chip")
			}
			f.check(t, "", 1, "second")
		})
	}
}
