package numberinput_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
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
				numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "5.00", Step: "0.25",
				})
			})
			ed, ok := f.AccessByRole(ui.RoleTextField, "Amount")
			if !ok {
				t.Fatal("missing DecimalInput text field")
			}
			f.ClickAt(ed.Bounds.Center())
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
				numberinput.NumberInput(value, numberinput.NumberOptions{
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
				numberinput.NumberInput(value, numberinput.NumberOptions{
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
					numberinput.NumberInput(value, numberinput.NumberOptions{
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
		numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str("Quantity")})
		ui.Shortcut(0, ui.KeyUp, func() { calls++ })
	})
	f.Key(0, ui.KeyTab)
	f.Key(0, ui.KeyUp)
	if !f.Focused("Decrease") || calls != 1 || value.Peek() != "8" {
		t.Fatalf("stepper focused=%v, host calls=%d, value=%q", f.Focused("Decrease"), calls, value.Peek())
	}
}

func TestAutoValueCompositionReplacement(t *testing.T) {
	value := ui.NewSignal("custom")
	var changes []string
	f := newCompositionTest(t, "Branch", func() {
		numberinput.AutoValue(value, numberinput.AutoValueOptions{Label: prop.Str("Branch"), AutoValue: prop.Str("auto"), OnChange: func(v string) { changes = append(changes, v) }})
	})
	f.Key(ui.Ctrl, ui.KeyA)
	f.Compose("ni", 2)
	if value.Peek() != "custom" || len(changes) != 0 {
		t.Fatalf("preedit value=%q changes=%q", value.Peek(), changes)
	}
	f.Type("你")
	if value.Peek() != "你" || !slices.Equal(changes, []string{"你"}) {
		t.Fatalf("committed value=%q changes=%q", value.Peek(), changes)
	}
}

func TestDecimalInputCompositionBlur(t *testing.T) {
	value := ui.NewSignal("1")
	var changes []string
	f := newCompositionTest(t, "Amount", func() {
		numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), OnChange: func(v string) { changes = append(changes, v) }})
		ui.Button("Other")
	})
	f.ClickAt(f.MustAccessByRole(ui.RoleTextField, "Amount").Bounds.Center())
	f.Key(0, ui.KeyEnd)
	f.Compose("2", 1)
	if err := f.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "12" || !slices.Equal(changes, []string{"12"}) {
		t.Fatalf("blur value=%q changes=%q", value.Peek(), changes)
	}
}

func TestDecimalHostRejection(t *testing.T) {
	v := ui.NewSignal("5")
	f := newCompositionTest(t, "Amount", func() {
		numberinput.DecimalInput(v, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), OnChange: func(string) { v.Set("5") }})
	})
	f.ClickAt(f.MustAccessByRole(ui.RoleTextField, "Amount").Bounds.Center())
	f.Key(0, ui.KeyUp)
	if got := f.MustAccessByRole(ui.RoleTextField, "Amount").Value; got != "5" {
		t.Fatalf("after rejection: %q", got)
	}
}

func TestNumberSubmitValidation(t *testing.T) {
	for _, tc := range []struct {
		start, draft, want string
		mods               ui.Modifiers
	}{
		{"5", "6", "6", ui.Shift}, {"5", "x", "", ui.Shift}, {"broken", "", "", 0},
	} {
		t.Run(tc.start+tc.draft, func(t *testing.T) {
			v := ui.NewSignal(tc.start)
			var submitted string
			f := newCompositionTest(t, "Count", func() {
				numberinput.NumberInput(v, numberinput.NumberOptions{Label: prop.Str("Count")}).OnSubmit(func() { submitted = v.Peek() })
			})
			if tc.draft == "" {
				f.Key(0, ui.KeyEscape)
			} else {
				f.Key(ui.Ctrl, ui.KeyA)
				f.Type(tc.draft)
			}
			f.Key(tc.mods, ui.KeyEnter)
			if submitted != tc.want {
				t.Fatalf("submitted %q, want %q", submitted, tc.want)
			}
		})
	}
}

func TestAutoValueRefocusBeforeBlurCommit(t *testing.T) {
	v := ui.NewSignal("1")
	f := newCompositionTest(t, "Edit", func() {
		numberinput.AutoValue(v, numberinput.AutoValueOptions{Label: prop.Str("Edit")})
		ui.Button("Done")
	})
	f.Key(0, ui.KeyEnd)
	f.Type("2")
	f.MustFocus("Done")
	f.MustFocus("Edit")
	f.Type("3")
	if v.Peek() != "123" {
		t.Fatalf("after refocus: %q", v.Peek())
	}
}

func TestDecimalDisableDuringComposition(t *testing.T) {
	for _, text := range []string{"2", "x"} {
		t.Run(text, func(t *testing.T) {
			v, disabled := ui.NewSignal("1"), ui.NewSignal(false)
			calls := 0
			f := newCompositionTest(t, "Amount", func() {
				numberinput.DecimalInput(v, numberinput.DecimalInputOptions{
					Label: prop.Str("Amount"), OnChange: func(string) { calls++ },
				}).Disabled(disabled)
			})
			f.ClickAt(f.MustAccessByRole(ui.RoleTextField, "Amount").Bounds.Center())
			f.Key(0, ui.KeyEnd)
			f.Compose(text, 1)
			disabled.Set(true)
			f.Frame()
			disabled.Set(false)
			f.Frame()
			field := f.MustAccessByRole(ui.RoleTextField, "Amount")
			if calls != 0 || v.Peek() != "1" || field.Value != "1" || field.Invalid {
				t.Fatalf("after disable: calls=%d host=%q text=%q invalid=%t", calls, v.Peek(), field.Value, field.Invalid)
			}
		})
	}
}

func TestNumberShiftEnterStopsAtEditor(t *testing.T) {
	value := ui.NewSignal("5")
	calls := 0
	f := newCompositionTest(t, "Count", func() {
		ui.Column().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEnter {
				calls++
			}
			return false
		}).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str("Count")})
		})
	})
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("6")
	f.Key(ui.Shift, ui.KeyEnter)
	if value.Peek() != "6" || calls != 0 {
		t.Fatalf("value=%q parent calls=%d", value.Peek(), calls)
	}
}

func TestNumberClampAfterEscape(t *testing.T) {
	value := ui.NewSignal("5")
	var submitted string
	f := newCompositionTest(t, "Count", func() {
		numberinput.NumberInput(value, numberinput.NumberOptions{
			Label: prop.Str("Count"), Min: "10", ClampOnBlur: true,
		}).OnSubmit(func() { submitted = value.Peek() })
	})
	f.Key(0, ui.KeyEscape)
	f.Key(0, ui.KeyEnter)
	if value.Peek() != "10" || submitted != "10" {
		t.Fatalf("value=%q submitted=%q", value.Peek(), submitted)
	}
}

func TestNumberInputShiftEnterOverride(t *testing.T) {
	for _, draft := range []string{"6", "x"} {
		t.Run(draft, func(t *testing.T) {
			v := ui.NewSignal("5")
			var handled bool
			changes, submits := 0, 0
			h := testkit.New(t, func() {
				ed := numberinput.NumberInput(v, numberinput.NumberOptions{
					Label:    prop.Str("Qty"),
					OnChange: func(string) { changes++ },
				}).OnSubmit(func() { submits++ })
				ed.Element.OnKey(func(k ui.KeyEvent) bool {
					if ed.Composing() || k.Key != ui.KeyEnter || k.Mods != ui.Shift {
						return false
					}
					handled = true
					return true
				})
			})
			h.MustClick("Qty")
			h.Key(ui.Cmd, ui.KeyA)
			h.Type(draft)
			h.Key(ui.Shift, ui.KeyEnter)
			h.Key(0, ui.KeyEnd)
			h.Type("7")
			got := h.MustAccessByRole(ui.RoleTextField, "Qty").Value
			if !handled || changes != 0 || submits != 0 ||
				v.Peek() != "5" || got != draft+"7" {
				t.Fatalf("handled=%t changes=%d submits=%d host=%q text=%q",
					handled, changes, submits, v.Peek(), got)
			}
		})
	}
}

func TestAutoValueRefocusKeepsComposition(t *testing.T) {
	v := ui.NewSignal("aa")
	var changes []string
	var saved string
	h := testkit.New(t, func() {
		numberinput.AutoValue(v, numberinput.AutoValueOptions{
			Label:    prop.Str("Branch"),
			OnChange: func(s string) { changes = append(changes, s) },
		})
		next := ui.Button("Next")
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { next.Focus() })
		ui.Shortcut(ui.Cmd, ui.KeyS, func() { saved = v.Peek() })
	})
	h.MustClick("Branch")
	h.Key(0, ui.KeyEnd)
	h.Compose("n", 1)
	h.Key(ui.Cmd, ui.KeyK)
	if !h.Focused("Next") {
		t.Fatal("shortcut did not move focus")
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.SettleFrames(3)
	h.Key(ui.Cmd, ui.KeyS)
	f := h.MustAccessByRole(ui.RoleTextField, "Branch")
	if f.Value != "aan" || saved != "aan" || v.Peek() != "aan" ||
		len(changes) != 1 || changes[0] != "aan" {
		t.Fatalf("field=%q focused=%t host=%q saved=%q changes=%q",
			f.Value, f.Focused, v.Peek(), saved, changes)
	}
}

func TestNumberRefocusValidatesComposition(t *testing.T) {
	v := ui.NewSignal("5")
	h := newCompositionTest(t, "Count", func() {
		numberinput.NumberInput(v, numberinput.NumberOptions{Label: prop.Str("Count"), Max: "10"})
		next := ui.Button("Next")
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { next.Focus() })
	})
	h.Key(0, ui.KeyEnd)
	h.Compose("99", 2)
	h.Key(ui.Cmd, ui.KeyK)
	if !h.Focused("Next") {
		t.Fatal("shortcut did not move focus")
	}
	h.MustFocus("Count")
	h.SettleFrames(3)
	f := h.MustAccessByRole(ui.RoleTextField, "Count")
	if !f.Focused || !f.Invalid || f.Value != "599" || v.Peek() != "5" {
		t.Fatalf("focused=%v invalid=%v value=%q host=%q", f.Focused, f.Invalid, f.Value, v.Peek())
	}
}
