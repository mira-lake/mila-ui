package input_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type compositionTest struct {
	*testkit.Harness
	markOnKey  bool
	markOnText string
}

func newCompositionTest(t *testing.T, label string, view func()) *compositionTest {
	t.Helper()
	f := &compositionTest{}
	f.Harness = testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && f.markOnKey {
				f.markOnKey = false
				f.Compose("3", 1)
			}
		}).Children(view)
	}, testkit.WithSize(360, 120))
	f.SetLocale("en")
	if err := f.Click(label); err != nil {
		t.Fatal(err)
	}
	return f
}

// Start composing during key capture so the mounted editor receives a raw key
// while IME preedit is active.
func (f *compositionTest) keyDuringPreedit(t *testing.T, mods ui.Modifiers, key ui.Key, beforeKey ...func()) {
	t.Helper()
	for _, before := range beforeKey {
		before()
	}
	f.markOnKey = true
	f.Key(mods, key)
	if f.markOnKey {
		t.Fatal("key did not reach the mounted field")
	}
}

func newCodeCompositionTest(t *testing.T) (*compositionTest, *input.CodeInputState) {
	t.Helper()
	st := input.NewCodeInput(3)
	st.SetCells([]string{"2", "", "9"})
	var f *compositionTest
	f = newCompositionTest(t, "Code, digit 2", func() {
		input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("Code"), Uppercase: true})
		ui.Watch(func() string { return st.Cell(1) }, func(v, _ string) {
			if f != nil && v != "" && f.markOnText != "" {
				m := f.markOnText
				f.markOnText = ""
				f.Compose(m, len([]rune(m)))
			}
		})
	})
	return f, st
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
			value := ui.NewSignal("1.00")
			f := newCompositionTest(t, "Amount", func() {
				input.DecimalInput(value, input.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "5.00", Step: "0.25",
				})
			})
			ed, ok := f.AccessByRole(ui.RoleTextField, "Amount")
			if !ok {
				t.Fatal("missing DecimalInput text field")
			}
			f.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + 10})
			f.keyDuringPreedit(t, 0, tc.key)
			if value.Peek() != "1.00" {
				t.Fatalf("%s during IME composition stepped value to %q, want 1.00", tc.name, value.Peek())
			}
			f.Compose("", 0)
			f.Key(0, tc.key)
			if value.Peek() != tc.want {
				t.Fatalf("%s after composition ended = %q, want %q", tc.name, value.Peek(), tc.want)
			}
		})
	}
}

func TestCodeInputCompositionBetweenTurns(t *testing.T) {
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
				f, st := newCodeCompositionTest(t)
				f.keyDuringPreedit(t, chord.mods, tc.key)
				// The next unmodified key still belongs to the input method.
				f.Key(0, ui.KeyRight)
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("preedit key changed cells or focus: cells=%q", st.Cells())
				}
				f.Type("b")
				if !slices.Equal(st.Cells(), []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
					t.Fatalf("commit did not normalize and advance: cells=%q", st.Cells())
				}
			})
		}
		t.Run(tc.name+"/end", func(t *testing.T) {
			f, st := newCodeCompositionTest(t)
			f.Compose("x", 1)
			f.Compose("", 0)
			f.Key(0, tc.key)
			if !slices.Equal(st.Cells(), []string{tc.previous, "", "9"}) || !f.Focused(tc.wantFocus) {
				t.Fatalf("after preedit: cells=%q, want previous cell %q and focus on %q", st.Cells(), tc.previous, tc.wantFocus)
			}
		})
	}
}

func TestCodeInputCommitWhileNextCandidateIsMarked(t *testing.T) {
	f, st := newCodeCompositionTest(t)
	f.markOnText = "x"
	f.Type("b")
	if !f.Focused("Code, digit 2") {
		t.Fatal("earlier commit moved focus during the next composition")
	}
	f.Compose("", 0)
	if !slices.Equal(st.Cells(), []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
		t.Fatalf("committed cell did not finish after cancellation: cells=%q", st.Cells())
	}
}

func TestCodeInputDeferredCommitStaysWithBinding(t *testing.T) {
	stateA := input.NewCodeInput(3)
	stateSig := ui.NewSignal(stateA)
	var f *compositionTest
	f = newCompositionTest(t, "Code, digit 2", func() {
		ui.DynamicOn(stateSig.Get, func(st *input.CodeInputState) {
			input.CodeInput(st, input.CodeInputOptions{
				Label:     prop.Str("Code"),
				Uppercase: true,
			})
		})
		ui.Watch(func() string { return stateA.Cell(1) }, func(v, _ string) {
			if f != nil && v != "" && f.markOnText != "" {
				m := f.markOnText
				f.markOnText = ""
				f.Compose(m, len([]rune(m)))
			}
		})
	})
	f.markOnText = "x"
	f.Type("b")
	replacement := input.NewCodeInput(3)
	replacement.SetCell(1, "b")
	stateSig.Set(replacement)
	f.Frame()
	f.Compose("", 0)
	if replacement.Cell(1) != "b" {
		t.Fatalf("deferred commit reached the replacement field: cells=%q", replacement.Cells())
	}
}

func TestCodeInputSameValueCandidateCommit(t *testing.T) {
	for _, commit := range []bool{false, true} {
		name := "cancel"
		if commit {
			name = "commit"
		}
		t.Run(name, func(t *testing.T) {
			f, st := newCodeCompositionTest(t)
			if err := f.Click("Code, digit 1"); err != nil {
				t.Fatal(err)
			}
			if commit {
				f.Compose("x", 1)
				f.Compose("", 0)
				f.Type("2")
				f.Frame()
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("same-value replacement did not advance: cells=%q", st.Cells())
				}
			} else {
				f.Key(0, ui.KeyEnd)
				f.Compose("x", 1)
				f.Compose("", 0)
				f.Frame()
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 1") {
					t.Fatalf("pure preedit advanced or edited a neighbor: cells=%q", st.Cells())
				}
			}
		})
	}
}

type actionCompositionTest struct {
	*compositionTest
	value *ui.Signal[string]
	sent  []string
}

func newActionCompositionTest(t *testing.T) *actionCompositionTest {
	t.Helper()
	f := &actionCompositionTest{value: ui.NewSignal("")}
	f.compositionTest = newCompositionTest(t, "Query", func() {
		input.ActionInput(f.value, input.ActionInputOptions{
			Input:    input.Options{Label: prop.Str("Query")},
			Action:   prop.Str("Find"),
			OnSubmit: func(v string) { f.sent = append(f.sent, v) },
		})
	})
	return f
}

func (f *actionCompositionTest) check(t *testing.T, value string, sent ...string) {
	t.Helper()
	if f.value.Peek() != value || !slices.Equal(f.sent, sent) {
		t.Fatalf("value=%q actions=%q, want value=%q submissions=%q", f.value.Peek(), f.sent, value, sent)
	}
}

func TestActionInputCompositionBetweenTurns(t *testing.T) {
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
			f.Compose("", 0)
			f.Key(0, ui.KeyEnter)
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
	for _, order := range []string{"same turn", "after frame", "submit first", "submit before raw Enter"} {
		t.Run(order, func(t *testing.T) {
			f := newActionCompositionTest(t)
			mark := func() { f.Compose("x", 1) }
			confirm := func() { f.Key(ui.Ctrl, ui.KeyEnter) }
			commit := func() { f.Type("文本") }
			enter := func() { f.Key(0, ui.KeyEnter) }
			want := "文本"
			switch order {
			case "same turn":
				mark()
				confirm()
				commit()
				enter()
			case "after frame":
				mark()
				confirm()
				commit()
				f.Frame()
				f.check(t, want)
				enter()
			case "submit first":
				want = "current"
				f.Type(want)
				enter()
				mark()
				confirm()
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
	value := ui.NewSignal("")
	var actions []string
	f := newCompositionTest(t, "Query", func() {
		ed := input.ActionInput(value, input.ActionInputOptions{
			Input:    input.Options{Label: prop.Str("Query")},
			Action:   prop.Str("Find"),
			OnSubmit: func(v string) { actions = append(actions, v) },
		})
		ed.OnTextKey(func(k ui.TextKey) bool { return k.Key == ui.KeyEscape })
		ed.ObserveInput(func(ui.InputEvent) {})
	})
	f.keyDuringPreedit(t, ui.Shift, ui.KeyEnter)
	if len(actions) != 0 {
		t.Fatalf("candidate submitted %q through the caller's key handler", actions)
	}
	f.Compose("", 0)
	f.Key(0, ui.KeyEnter)
	if !slices.Equal(actions, []string{value.Peek()}) {
		t.Fatalf("ordinary Enter submitted %q, want [%q]", actions, value.Peek())
	}
}

func TestActionInputConsumedEnterBeforeCandidate(t *testing.T) {
	value := ui.NewSignal("")
	calls, keys := 0, 0
	f := newCompositionTest(t, "Query", func() {
		input.ActionInput(value, input.ActionInputOptions{
			Input:    input.Options{Label: prop.Str("Query")},
			Action:   prop.Str("Find"),
			OnSubmit: func(string) { calls++ },
		}).OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEnter {
				keys++
				return keys == 1
			}
			return false
		})
	})
	f.keyDuringPreedit(t, 0, ui.KeyEnter, func() { f.Key(0, ui.KeyEnter) })
	if calls != 0 {
		t.Fatalf("consumed Enter followed by a candidate: keys=%d actions=%d", keys, calls)
	}
	f.Compose("", 0)
	f.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("fresh Enter: got %d actions, want 1", calls)
	}
}

func TestActionInputReadOnlyEnterRechecksAvailability(t *testing.T) {
	value := ui.NewSignal("draft")
	busy := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	var sent []string
	f := newCompositionTest(t, "Query", func() {
		input.ActionInput(value, input.ActionInputOptions{
			Input:    input.Options{Label: prop.Str("Query"), ReadOnly: prop.True},
			Action:   prop.Str("Find"),
			Busy:     busy.Get,
			OnSubmit: func(v string) { sent = append(sent, v) },
		}).Disabled(disabled)
	})
	f.Key(0, ui.KeyEnter)
	busy.Set(true)
	f.Key(0, ui.KeyEnter)
	busy.Set(false)
	f.Frame()
	disabled.Set(true)
	f.Key(0, ui.KeyEnter)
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
			value := ui.NewSignal("8")
			var changes []string
			f := newCompositionTest(t, "Quantity", func() {
				input.NumberInput(value, input.NumberOptions{
					Label:    prop.Str("Quantity"),
					OnChange: func(v string) { changes = append(changes, v) },
				})
			})
			f.Key(ui.Ctrl, ui.KeyA)
			f.Type("2")
			f.keyDuringPreedit(t, tc.mods, tc.key)
			if value.Peek() != "8" || len(changes) != 0 {
				t.Fatalf("candidate key changed value to %q, notifications %v", value.Peek(), changes)
			}
			f.Type("3")
			field, ok := f.AccessByRole(ui.RoleTextField, "Quantity")
			if !ok || !field.Focused || field.Value != "23" {
				t.Fatalf("candidate key lost the editing buffer: %+v", field)
			}
			f.Key(tc.mods, tc.key)
			if value.Peek() != tc.want || !f.Focused("Quantity") {
				t.Fatalf("after commit: value=%q, changes=%v, want %q with focus", value.Peek(), changes, tc.want)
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
			value := ui.NewSignal("20")
			hostCalls, changes := 0, 0
			register := ui.NewSignal(false)
			h := testkit.New(t, func() {
				input.NumberInput(value, input.NumberOptions{
					Label:    prop.Str("Count"),
					Min:      "1",
					Max:      "99",
					OnChange: func(string) { changes++ },
				})
				ui.Show(register, func() {
					ui.Shortcut(tc.mods, tc.key, func() { hostCalls++ })
				})
			}, testkit.WithSize(280, 80))
			h.Key(0, ui.KeyTab)
			h.Key(tc.mods, tc.key)
			h.Type("4")
			field, ok := h.AccessByRole(ui.RoleTextField, "Count")
			if !ok || !field.Focused || field.Value != "20" {
				t.Fatalf("modified chord changed the display or entered the editor: %+v", field)
			}
			h.Key(0, ui.KeyUp)
			if value.Peek() != "21" || changes != 1 {
				t.Fatalf("modified chord stepped or started editing: value=%q changes=%d", value.Peek(), changes)
			}
			register.Set(true)
			h.Frame()
			h.Key(tc.mods, tc.key)
			if hostCalls != 1 || value.Peek() != "21" || changes != 1 {
				t.Fatalf("host calls=%d, value=%q, changes=%d", hostCalls, value.Peek(), changes)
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
			value := ui.NewSignal("8")
			var changes []string
			hostKeys := 0
			replace := true
			f := newCompositionTest(t, "Quantity", func() {
				ui.Column().ObserveInput(func(ev ui.InputEvent) {
					if replace && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyUp {
						replace = false
						value.Set("42")
					}
				}).Children(func() {
					input.NumberInput(value, input.NumberOptions{
						Label:    prop.Str("Quantity"),
						OnChange: func(v string) { changes = append(changes, v) },
					})
				})
				ui.Shortcut(0, ui.KeyUp, func() { hostKeys++ })
			})
			f.markOnKey = tc.marked
			f.Key(0, ui.KeyUp)
			if replace || f.markOnKey || hostKeys != 0 || value.Peek() != tc.afterKey || !slices.Equal(changes, tc.changes) {
				t.Fatalf("retiring editor: value=%q changes=%v host keys=%d", value.Peek(), changes, hostKeys)
			}
			if err := f.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != tc.afterClick || !slices.Equal(changes, append(tc.changes, tc.afterClick)) {
				t.Fatalf("fresh step after replacement: value=%q changes=%v", value.Peek(), changes)
			}
		})
	}
}

func TestNumberArrowAfterTabGoesToHost(t *testing.T) {
	value := ui.NewSignal("8")
	calls := 0
	f := newCompositionTest(t, "Quantity", func() {
		input.NumberInput(value, input.NumberOptions{Label: prop.Str("Quantity")})
		ui.Shortcut(0, ui.KeyUp, func() { calls++ })
	})
	f.Key(0, ui.KeyTab)
	f.Key(0, ui.KeyUp)
	if !f.Focused("Decrease") || calls != 1 || value.Peek() != "8" {
		t.Fatalf("stepper focused=%v, host calls=%d, value=%q", f.Focused("Decrease"), calls, value.Peek())
	}
}
