package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

type compositionTest struct {
	*ui.Tester
	events    []func()
	rawBatch  func()
	markOnKey bool
}

func newCompositionTest(t *testing.T, label string, view func(*ui.Context)) *compositionTest {
	t.Helper()
	f := &compositionTest{}
	builds := 0
	f.Tester = ui.NewTester(func(c *ui.Context) {
		builds++
		frame := builds
		if batch := f.rawBatch; batch != nil {
			// Deliver raw keys to the previous editor before building its
			// replacement. Tester defers nested frames during this call.
			f.rawBatch = nil
			batch()
			if builds != frame {
				t.Fatal("unexpected build during raw key delivery")
			}
		}
		ui.Column(c).Fill().ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && f.markOnKey {
				f.markOnKey = false
				f.Compose("3", 1)
			}
		}).Children(func() { view(c) })
		// Clipboard completions drain in order before Tester renders the
		// input they send. Each event uses the same mounted editor.
		for _, event := range f.events {
			c.WriteClipboardThen("", func(error) {
				if builds != frame {
					t.Fatal("unexpected build between input events")
				}
				event()
			})
		}
		f.events = nil
	}, 360, 120)
	f.SetLocale("en")
	if err := f.Click(label); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *compositionTest) betweenBuilds(events ...func()) {
	f.events = events
	f.Frame()
}

// Some backends deliver a raw key during preedit. Tester normally filters it.
// Start composing during key capture so the mounted editor receives that key.
func (f *compositionTest) keyDuringPreedit(t *testing.T, mods ui.Modifiers, key ui.Key, beforeKey ...func()) {
	t.Helper()
	f.rawBatch = func() {
		for _, before := range beforeKey {
			before()
		}
		f.markOnKey = true
		f.Key(mods, key)
		if f.markOnKey {
			t.Fatal("key did not reach the mounted field")
		}
	}
	f.Frame()
}

func newCodeCompositionTest(t *testing.T) (*compositionTest, *input.CodeInputState) {
	t.Helper()
	s := input.NewCodeInput(3)
	s.Cells[0], s.Cells[2] = "2", "9"
	f := newCompositionTest(t, "Code, digit 2", func(c *ui.Context) {
		input.CodeInput(c, s, input.CodeInputOptions{Label: "Code", Uppercase: true})
	})
	return f, s
}

func TestDecimalInputCompositionGuardsArrowSteps(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
		want string
	}{
		{"up", ui.KeyUp, "1.25"},
		{"down", ui.KeyDown, "0.75"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := "1.00"
			f := newCompositionTest(t, "Amount", func(c *ui.Context) {
				input.DecimalInput(c, &value, input.DecimalInputOptions{
					Label: "Amount", Min: "0.00", Max: "5.00", Step: "0.25",
				})
			})
			ed, ok := f.AccessByRole(ui.RoleTextField, "Amount")
			if !ok {
				t.Fatal("missing DecimalInput text field")
			}
			f.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+10)
			f.keyDuringPreedit(t, 0, tc.key)
			if value != "1.00" {
				t.Fatalf("%s during IME composition stepped value to %q, want 1.00", tc.name, value)
			}
			// End composition and verify ordinary arrow keys step again.
			f.Compose("", 0)
			f.Key(0, tc.key)
			if value != tc.want {
				t.Fatalf("%s after composition ended = %q, want %q", tc.name, value, tc.want)
			}
		})
	}
}

func TestCodeInputCompositionBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name                string
		key                 ui.Key
		wantFocus, previous string
	}{
		{"left", ui.KeyLeft, "Code, digit 1", "2"},
		{"right", ui.KeyRight, "Code, digit 3", "2"},
		{"backspace", ui.KeyBackspace, "Code, digit 1", ""},
	} {
		for _, chord := range []struct {
			name string
			mods ui.Modifiers
		}{{"plain", 0}, {"ctrl", ui.Ctrl}} {
			t.Run(tc.name+"/start/"+chord.name, func(t *testing.T) {
				f, s := newCodeCompositionTest(t)
				f.keyDuringPreedit(t, chord.mods, tc.key)
				// The next unmodified key still belongs to the input method.
				f.Key(0, ui.KeyRight)
				if !slices.Equal(s.Cells, []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("preedit key changed cells or focus: cells=%q", s.Cells)
				}
				f.Type("b")
				if !slices.Equal(s.Cells, []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
					t.Fatalf("commit did not normalize and advance: cells=%q", s.Cells)
				}
			})
		}
		t.Run(tc.name+"/end", func(t *testing.T) {
			f, s := newCodeCompositionTest(t)
			f.Compose("x", 1)
			f.betweenBuilds(func() { f.Compose("", 0) }, func() { f.Key(0, tc.key) })
			if !slices.Equal(s.Cells, []string{tc.previous, "", "9"}) || !f.Focused(tc.wantFocus) {
				t.Fatalf("after preedit: cells=%q, want previous cell %q and focus on %q", s.Cells, tc.previous, tc.wantFocus)
			}
		})
	}
}

func TestCodeInputCommitWhileNextCandidateIsMarked(t *testing.T) {
	f, s := newCodeCompositionTest(t)
	f.betweenBuilds(func() { f.Type("b") }, func() { f.Compose("x", 1) })
	if !f.Focused("Code, digit 2") {
		t.Fatal("earlier commit moved focus during the next composition")
	}
	f.Compose("", 0)
	if !slices.Equal(s.Cells, []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
		t.Fatalf("committed cell did not finish after cancellation: cells=%q", s.Cells)
	}
}

func TestCodeInputDeferredCommitStaysWithBinding(t *testing.T) {
	state := input.NewCodeInput(3)
	f := newCompositionTest(t, "Code, digit 2", func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true})
	})
	f.betweenBuilds(func() { f.Type("b") }, func() { f.Compose("x", 1) })
	replacement := input.NewCodeInput(3)
	replacement.Cells[1] = "b"
	f.betweenBuilds(func() { f.Compose("", 0) }, func() { state = replacement })
	if replacement.Cells[1] != "b" || !f.Focused("Code, digit 2") {
		t.Fatalf("deferred commit reached the replacement field: cells=%q", replacement.Cells)
	}
}

func TestCodeInputSameValueCandidateCommit(t *testing.T) {
	for _, commit := range []bool{false, true} {
		name := "cancel"
		if commit {
			name = "commit"
		}
		t.Run(name, func(t *testing.T) {
			f, s := newCodeCompositionTest(t)
			if err := f.Click("Code, digit 1"); err != nil {
				t.Fatal(err)
			}
			mark := func() { f.Compose("x", 1) }
			end := func() { f.Compose("", 0) }
			if commit {
				f.betweenBuilds(mark, end, func() { f.Type("2") })
				if !slices.Equal(s.Cells, []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("same-value replacement did not advance: cells=%q", s.Cells)
				}
			} else {
				f.Key(0, ui.KeyEnd)
				f.betweenBuilds(mark, end)
				if !slices.Equal(s.Cells, []string{"2", "", "9"}) || !f.Focused("Code, digit 1") {
					t.Fatalf("pure preedit advanced or edited a neighbor: cells=%q", s.Cells)
				}
			}
		})
	}
}

type actionCompositionTest struct {
	*compositionTest
	value         string
	sent, notices []string
}

func newActionCompositionTest(t *testing.T) *actionCompositionTest {
	t.Helper()
	f := &actionCompositionTest{}
	f.compositionTest = newCompositionTest(t, "Query", func(c *ui.Context) {
		input.ActionInput(c, &f.value, input.ActionInputOptions{
			Input: input.Options{Label: "Query"}, Action: "Find",
			OnSubmit: func(v string) { f.sent = append(f.sent, v) },
		}).OnSubmit(func() { f.notices = append(f.notices, f.value) })
	})
	return f
}

func (f *actionCompositionTest) check(t *testing.T, value string, sent ...string) {
	t.Helper()
	if f.value != value || !slices.Equal(f.sent, sent) || !slices.Equal(f.notices, sent) {
		t.Fatalf("value=%q actions=%q notices=%q, want value=%q submissions=%q", f.value, f.sent, f.notices, value, sent)
	}
}

func TestActionInputCompositionBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
	}{
		{"Enter", 0}, {"Shift+Enter", ui.Shift}, {"Ctrl+Enter", ui.Ctrl},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newActionCompositionTest(t)
			f.Type("draft")
			f.keyDuringPreedit(t, tc.mods, ui.KeyEnter)
			f.check(t, "draft")
			f.Type("文")
			f.check(t, "draft文")
			f.Compose("x", 1)
			f.betweenBuilds(func() { f.Compose("", 0) }, func() { f.Key(0, ui.KeyEnter) })
			f.check(t, "draft文", "draft文")
		})
	}
}

func TestActionInputControlEnterLeavesOrdinaryDraft(t *testing.T) {
	f := newActionCompositionTest(t)
	f.Type("draft")
	f.Key(ui.Ctrl, ui.KeyEnter)
	f.check(t, "draft")
	f.Key(0, ui.KeyEnter)
	f.check(t, "draft", "draft")
}

func TestActionInputCandidateAndSubmitOrder(t *testing.T) {
	for _, order := range []string{"same frame", "after rebuild", "submit first", "submit before raw Enter"} {
		t.Run(order, func(t *testing.T) {
			f := newActionCompositionTest(t)
			mark := func() { f.Compose("x", 1) }
			confirm := func() { f.Key(ui.Ctrl, ui.KeyEnter) }
			commit := func() { f.Type("文本") }
			enter := func() { f.Key(0, ui.KeyEnter) }
			want := "文本"
			switch order {
			case "same frame":
				f.betweenBuilds(mark, confirm, commit, enter)
			case "after rebuild":
				f.betweenBuilds(mark, confirm, commit)
				f.check(t, want)
				enter()
			case "submit first":
				want = "current"
				f.Type(want)
				f.betweenBuilds(enter, mark, confirm)
			case "submit before raw Enter":
				want = "current"
				f.Type(want)
				f.keyDuringPreedit(t, 0, ui.KeyEnter, enter)
			}
			f.Frame()
			f.check(t, want, want)
		})
	}
}

func TestActionInputCallerTextKeyLeavesCandidate(t *testing.T) {
	var value string
	var actions []string
	f := newCompositionTest(t, "Query", func(c *ui.Context) {
		input.ActionInput(c, &value, input.ActionInputOptions{
			Input: input.Options{Label: "Query"}, Action: "Find",
			OnSubmit: func(v string) { actions = append(actions, v) },
		}).OnTextKey(func(k ui.TextKey) bool { return k.Key == ui.KeyEscape }).
			ObserveInput(func(ui.InputEvent) {})
	})
	f.keyDuringPreedit(t, ui.Shift, ui.KeyEnter)
	if len(actions) != 0 {
		t.Fatalf("candidate submitted %q through the caller's key handler", actions)
	}
	f.Key(0, ui.KeyEnter)
	if !slices.Equal(actions, []string{value}) {
		t.Fatalf("ordinary Enter submitted %q, want [%q]", actions, value)
	}
}

func TestActionInputConsumedEnterBeforeCandidate(t *testing.T) {
	var value string
	calls, keys := 0, 0
	f := newCompositionTest(t, "Query", func(c *ui.Context) {
		input.ActionInput(c, &value, input.ActionInputOptions{
			Input: input.Options{Label: "Query"}, Action: "Find", OnSubmit: func(string) { calls++ },
		}).OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEnter {
				keys++
				return keys == 1
			}
			return false
		})
	})
	f.keyDuringPreedit(t, 0, ui.KeyEnter, func() { f.Key(0, ui.KeyEnter) })
	if keys != 2 || calls != 0 {
		t.Fatalf("consumed Enter followed by a candidate: keys=%d actions=%d", keys, calls)
	}
	f.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("fresh Enter: got %d actions, want 1", calls)
	}
}

func TestActionInputReadOnlyEnterRechecksAvailability(t *testing.T) {
	value := "draft"
	var sent []string
	opts := input.ActionInputOptions{
		Input: input.Options{Label: "Query", ReadOnly: true}, Action: "Find",
		OnSubmit: func(v string) { sent = append(sent, v) },
	}
	f := newCompositionTest(t, "Query", func(c *ui.Context) { input.ActionInput(c, &value, opts) })
	enter := func() { f.Key(0, ui.KeyEnter) }
	enter()
	f.betweenBuilds(enter, func() { opts.Busy = true })
	opts.Busy = false
	f.Frame()
	f.betweenBuilds(enter, func() { opts.Input.Disabled = true })
	if !slices.Equal(sent, []string{"draft"}) {
		t.Fatalf("read-only Enter submitted %q, want only the available action", sent)
	}
}

func TestNumberEditorPreeditKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
		want string
	}{
		{"enter", 0, ui.KeyEnter, "23"}, {"escape", 0, ui.KeyEscape, "8"},
		{"up", 0, ui.KeyUp, "24"}, {"down", 0, ui.KeyDown, "22"},
		{"shift up", ui.Shift, ui.KeyUp, "33"}, {"shift down", ui.Shift, ui.KeyDown, "13"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := "8"
			var changes []string
			f := newCompositionTest(t, "Quantity", func(c *ui.Context) {
				input.NumberInput(c, &value, input.NumberOptions{Label: "Quantity", ReduceMotion: true, OnChange: func(v string) { changes = append(changes, v) }})
			})
			f.Key(ui.Ctrl, ui.KeyA)
			f.Type("2")
			f.keyDuringPreedit(t, tc.mods, tc.key)
			if value != "8" || len(changes) != 0 {
				t.Fatalf("candidate key changed value to %q, notifications %v", value, changes)
			}
			f.Type("3")
			field, ok := f.AccessByRole(ui.RoleTextField, "Quantity")
			if !ok || !field.Focused || field.Value != "23" {
				t.Fatalf("candidate key lost the editing buffer: %+v", field)
			}
			f.Key(tc.mods, tc.key)
			if value != tc.want || !f.Focused("Quantity") {
				t.Fatalf("after commit: value=%q, changes=%v, want %q with focus", value, changes, tc.want)
			}
			if tc.key == ui.KeyEscape && len(changes) != 0 {
				t.Fatalf("cancel emitted %v", changes)
			}
		})
	}
}

func TestNumberDisplayModifiedKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
	}{
		{"ctrl enter", ui.Ctrl, ui.KeyEnter}, {"shift space", ui.Shift, ui.KeySpace},
		{"alt up", ui.Alt, ui.KeyUp}, {"ctrl shift down", ui.Ctrl | ui.Shift, ui.KeyDown},
		{"shift home", ui.Shift, ui.KeyHome}, {"super end", ui.Super, ui.KeyEnd},
		{"ctrl page up", ui.Ctrl, ui.KeyPageUp}, {"shift page down", ui.Shift, ui.KeyPageDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := "20"
			hostCalls, changes := 0, 0
			register := false
			tt := ui.NewTester(func(c *ui.Context) {
				input.NumberInput(c, &value, input.NumberOptions{Label: "Count", Min: "1", Max: "99", OnChange: func(string) { changes++ }})
				if register {
					c.OnWindowShortcut(tc.mods, tc.key, func() { hostCalls++ })
				}
			}, 280, 80)
			tt.Key(0, ui.KeyTab)
			tt.Key(tc.mods, tc.key)
			tt.Type("4")
			field, ok := tt.AccessByRole(ui.RoleTextField, "Count")
			if !ok || !field.Focused || field.Value != "20" {
				t.Fatalf("modified chord changed the display or entered the editor: %+v", field)
			}
			tt.Key(0, ui.KeyUp)
			if value != "21" || changes != 1 {
				t.Fatalf("modified chord stepped or started editing: value=%q changes=%d", value, changes)
			}
			register = true
			tt.Frame()
			tt.Key(tc.mods, tc.key)
			if hostCalls != 1 || value != "21" || changes != 1 {
				t.Fatalf("host calls=%d, value=%q, changes=%d", hostCalls, value, changes)
			}
		})
	}
}

func TestNumberPreeditStepAcrossHostReplacement(t *testing.T) {
	for _, tc := range []struct {
		name, afterKey, afterClick string
		marked                     bool
		changes                    []string
	}{
		{"candidate", "42", "43", true, nil},
		{"ordinary", "43", "44", false, []string{"43"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := "8"
			var changes []string
			hostKeys := 0
			replace := true
			f := newCompositionTest(t, "Quantity", func(c *ui.Context) {
				ui.Column(c).ObserveInput(func(ev ui.InputEvent) {
					if replace && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyUp {
						replace = false
						value = "42"
					}
				}).Children(func() {
					input.NumberInput(c, &value, input.NumberOptions{Label: "Quantity", OnChange: func(v string) { changes = append(changes, v) }})
				})
				c.OnWindowShortcut(0, ui.KeyUp, func() { hostKeys++ })
			})
			f.markOnKey = tc.marked
			f.Key(0, ui.KeyUp)
			if replace || f.markOnKey || hostKeys != 0 || value != tc.afterKey || !slices.Equal(changes, tc.changes) {
				t.Fatalf("retiring editor: value=%q changes=%v host keys=%d", value, changes, hostKeys)
			}
			if err := f.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value != tc.afterClick || !slices.Equal(changes, append(tc.changes, tc.afterClick)) {
				t.Fatalf("fresh step after replacement: value=%q changes=%v", value, changes)
			}
		})
	}
}

func TestNumberArrowAfterTabGoesToHost(t *testing.T) {
	value := "8"
	calls := 0
	f := newCompositionTest(t, "Quantity", func(c *ui.Context) {
		input.NumberInput(c, &value, input.NumberOptions{Label: "Quantity"})
		c.OnWindowShortcut(0, ui.KeyUp, func() { calls++ })
	})
	f.betweenBuilds(func() { f.Key(0, ui.KeyTab) }, func() { f.Key(0, ui.KeyUp) })
	if !f.Focused("Decrease") || calls != 1 || value != "8" {
		t.Fatalf("stepper focused=%v, host calls=%d, value=%q", f.Focused("Decrease"), calls, value)
	}
}
