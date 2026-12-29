package numberinput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDecimalInputNativeHistory(t *testing.T) {
	value := ui.NewSignal("1.25")
	var changes, fieldChanges []string
	h := testkit.New(t, func() {
		numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
			Label: prop.Str("Amount"), Step: "0.01",
			OnChange: func(v string) { changes = append(changes, v) },
		}).OnChange(func() { fieldChanges = append(fieldChanges, value.Peek()) })
	}, testkit.WithSize(320, 120))
	h.MustClick("Amount")
	check := func(draft, accepted string, invalid bool, want ...string) {
		t.Helper()
		editor := h.MustAccessByRole(ui.RoleTextField, "Amount")
		if !editor.Focused || editor.Value != draft || editor.Invalid != invalid || value.Peek() != accepted ||
			!slices.Equal(changes, want) || !slices.Equal(fieldChanges, want) {
			t.Fatalf("editor=%+v accepted=%q changes=%v field changes=%v, want draft=%q accepted=%q invalid=%t changes=%v",
				editor, value.Peek(), changes, fieldChanges, draft, accepted, invalid, want)
		}
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("3.5")
	check("3.5", "3.50", false, "3.50")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("3.555")
	check("3.555", "3.50", true, "3.50")
	h.Key(ui.Ctrl, ui.KeyZ)
	check("3.5", "3.50", false, "3.50")
	h.Key(ui.Ctrl, ui.KeyZ)
	check("1.25", "1.25", false, "3.50", "1.25")
	h.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	check("3.5", "3.50", false, "3.50", "1.25", "3.50")
	h.Command("redo")
	check("3.555", "3.50", true, "3.50", "1.25", "3.50")
	value.Set("2.00")
	h.Frame()
	check("2.00", "2.00", false, "3.50", "1.25", "3.50")
}

func TestDecimalInputComposedReplacementHistory(t *testing.T) {
	value := ui.NewSignal("15")
	var changes []string
	h := testkit.New(t, func() {
		numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
			Label: prop.Str("Amount"), OnChange: func(v string) { changes = append(changes, v) },
		})
	}, testkit.WithSize(320, 120))
	h.MustClick("Amount")
	h.Key(0, ui.KeyEnd)
	h.Key(ui.Shift, ui.KeyLeft)
	h.Compose("er", 2)
	if value.Peek() != "15" || len(changes) != 0 {
		t.Fatalf("published partial replacement during composition: %q %v", value.Peek(), changes)
	}
	h.Type("2")
	if value.Peek() != "12" || !slices.Equal(changes, []string{"12"}) {
		t.Fatalf("committed composition: %q %v", value.Peek(), changes)
	}
	h.Command("undo")
	if value.Peek() != "15" || !slices.Equal(changes, []string{"12", "15"}) {
		t.Fatalf("undo did not restore the whole replacement: %q %v", value.Peek(), changes)
	}
}

func TestDecimalInputRebindFromUndo(t *testing.T) {
	a, b := ui.NewSignal("5"), ui.NewSignal("5")
	owner := ui.NewSignal(a)
	var changes []string
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
			numberinput.DecimalInput(sig, numberinput.DecimalInputOptions{
				Label: prop.Str("Amount"),
				OnChange: func(v string) {
					changes = append(changes, v)
					if v == "5" {
						owner.Set(b)
					}
				},
			})
		})
	}, testkit.WithSize(320, 120))
	h.MustClick("Amount")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("8")
	h.Key(ui.Ctrl, ui.KeyZ)
	if owner.Peek() != b || a.Peek() != "5" || b.Peek() != "5" || !slices.Equal(changes, []string{"8", "5"}) {
		t.Fatalf("undo and rebind: first=%q second=%q changes=%v", a.Peek(), b.Peek(), changes)
	}
	h.MustClick("Amount")
	h.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if editor := h.MustAccessByRole(ui.RoleTextField, "Amount"); editor.Value != "5" || b.Peek() != "5" || len(changes) != 2 {
		t.Fatalf("redo crossed owners: editor=%q second=%q changes=%v", editor.Value, b.Peek(), changes)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("7")
	if a.Peek() != "5" || b.Peek() != "7" || !slices.Equal(changes, []string{"8", "5", "7"}) {
		t.Fatalf("rebound edit: first=%q second=%q changes=%v", a.Peek(), b.Peek(), changes)
	}
}

func TestNumberInputHistoryValidatesBeforeSubmit(t *testing.T) {
	h := newNumberHost(t, ui.NewSignal("5"), numberinput.NumberOptions{Max: "10"})
	h.draft(t, "7")
	h.view.Key(ui.Ctrl, ui.KeyA)
	h.view.Type("20")
	check := func(draft string, invalid bool) {
		t.Helper()
		h.want(t, "5")
		editor := h.view.MustAccessByRole(ui.RoleTextField, "Quantity")
		if editor.Value != draft || editor.Invalid != invalid || !editor.Focused {
			t.Fatalf("want draft=%q invalid=%t, got %+v", draft, invalid, editor)
		}
	}
	check("20", true)
	h.view.Key(ui.Ctrl, ui.KeyZ)
	check("7", false)
	h.view.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	check("20", true)
	h.view.Key(ui.Ctrl, ui.KeyZ)
	h.view.Key(0, ui.KeyEnter)
	h.want(t, "7", "7")
}

func TestDecimalStepAtLimitReplacesDraft(t *testing.T) {
	for _, tc := range []struct {
		value string
		key   ui.Key
	}{{"10", ui.KeyUp}, {"0", ui.KeyDown}} {
		t.Run(tc.value, func(t *testing.T) {
			value := ui.NewSignal(tc.value)
			h := testkit.New(t, func() {
				numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), Min: "0", Max: "10", OnChange: func(string) { t.Error("unexpected change") }})
			})
			h.MustClick("Amount")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("x")
			h.Key(0, tc.key)
			if field := h.MustAccessByRole(ui.RoleTextField, "Amount"); field.Invalid || field.Value != tc.value || !field.Focused {
				t.Fatalf("draft=%q invalid=%t", field.Value, field.Invalid)
			}
		})
	}
}

func TestDecimalBoundSignal(t *testing.T) {
	v := ui.NewSignal("10")
	var calls []string
	h := testkit.New(t, func() {
		numberinput.DecimalInput(v, numberinput.DecimalInputOptions{
			Label: prop.Str("Price"),
			Max:   "10.00",
			Step:  "0.01",
			OnChange: func(s string) {
				calls = append(calls, s)
			},
		}).OnChange(func() {
			calls = append(calls, "field="+v.Peek())
		})
	})
	h.MustClickRole(ui.RoleTextField, "Price")
	h.Key(0, ui.KeyUp)
	if v.Peek() != "10" || len(calls) != 0 {
		t.Fatalf("host=%q calls=%q", v.Peek(), calls)
	}
}

func TestDecimalBoundRedo(t *testing.T) {
	v := ui.NewSignal("5.00")
	h := testkit.New(t, func() {
		numberinput.DecimalInput(v, numberinput.DecimalInputOptions{
			Label: prop.Str("Price"),
			Max:   "10.00",
			Step:  "0.01",
		})
	})
	h.MustClickRole(ui.RoleTextField, "Price")
	for _, s := range []string{"10", "8"} {
		h.Key(ui.Cmd, ui.KeyA)
		h.Type(s)
	}
	h.Command("undo")
	field := func() string {
		return h.MustAccessByRole(ui.RoleTextField, "Price").Value
	}
	if field() != "10" || v.Peek() != "10.00" {
		t.Fatal("undo setup", field(), v.Peek())
	}
	h.Key(0, ui.KeyUp)
	afterUp := field()
	h.Command("redo")
	if afterUp != "10" || field() != "8" || v.Peek() != "8.00" {
		t.Fatalf("after Up=%q after redo=%q host=%q",
			afterUp, field(), v.Peek())
	}
}
