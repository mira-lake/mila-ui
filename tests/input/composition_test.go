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
	markOnKey bool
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

func TestInputCompositionRetirementOrder(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		for _, cancel := range []bool{false, true} {
			value := ui.NewSignal("a")
			unavailable := ui.NewSignal(false)
			calls, notifications := 0, 0
			var seen string
			h := newCompositionTest(t, "Draft", func() {
				ui.WatchFunc(value.Get, func(string, string) { notifications++ }, nil)
				ed := input.Input(value, input.Options{Label: prop.Str("Draft")}).OnChange(func() { calls++; seen = value.Peek() })
				if cancel {
					ed.InputMethod(func() bool { return !unavailable.Get() })
				}
				if hidden {
					ed.Hidden(unavailable)
				} else {
					ed.Disabled(unavailable)
				}
			})
			h.Key(0, ui.KeyEnd)
			h.Compose("文", 1)
			notifications = 0
			unavailable.Set(true)
			h.SettleFrames(2)
			if cancel {
				if value.Peek() != "a" || calls != 0 || notifications != 0 {
					t.Errorf("hidden=%t: value=%q calls=%d notifications=%d", hidden, value.Peek(), calls, notifications)
				}
			} else if value.Peek() != "a文" || calls != 1 || seen != "a文" || notifications != 1 {
				t.Errorf("hidden=%t: value=%q calls=%d seen=%q notifications=%d", hidden, value.Peek(), calls, seen, notifications)
			}
		}
	}
}

func TestInputGroupRetiresComposition(t *testing.T) {
	for _, cause := range []string{"static-disabled", "disabled", "replace", "unmount", "read-only"} {
		t.Run(cause, func(t *testing.T) {
			val, next := ui.NewSignal("a"), ui.NewSignal("b")
			disabled, ro := ui.NewSignal(false), ui.NewSignal(false)
			var el ui.Element
			var c *ui.Context
			seg := input.InputSegment{ID: "draft", Ref: &el, Value: val, Options: input.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get}, Disabled: disabled.Get}
			list := ui.NewSignalFunc([]input.InputSegment{seg}, nil)
			calls, notifications := 0, 0
			h := newCompositionTest(t, "Draft", func() {
				c = ui.Current()
				ui.WatchFunc(val.Get, func(string, string) { notifications++ }, nil)
				if cause == "static-disabled" {
					input.Group("Form", []input.InputSegment{seg})
				} else {
					input.Group("Form", list)
				}
				el.OnChange(func() { calls++ })
			})
			h.Key(0, ui.KeyEnd)
			h.Compose("文", 1)
			notifications = 0
			switch cause {
			case "replace":
				seg.Value = next
				list.Set([]input.InputSegment{seg})
			case "unmount":
				list.Set(nil)
			case "read-only":
				ro.Set(true)
				h.SettleFrames(2)
				ro.Set(false)
				h.SettleFrames(2)
				c.Blur()
			default:
				disabled.Set(true)
			}
			h.SettleFrames(2)
			if calls != 0 || notifications != 0 || val.Peek() != "a" || next.Peek() != "b" {
				t.Fatalf("calls=%d notifications=%d old=%q new=%q", calls, notifications, val.Peek(), next.Peek())
			}
		})
	}
}

func TestInputReadOnlyPreservesHostInputMethod(t *testing.T) {
	ro := ui.NewSignal(false)
	h := newCompositionTest(t, "Draft", func() {
		input.Input(ui.NewSignal(""), input.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get}).InputMethod(false)
	})
	ro.Set(true)
	h.Frame()
	ro.Set(false)
	h.Frame()
	if active, off := h.TextInputActive(); !active || !off {
		t.Fatalf("read-only cycle changed input method: active=%v disabled=%v", active, off)
	}
}
