package numberinput_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestNumberInputInvalidHostFocus(t *testing.T) {
	for _, action := range []string{"submit", "escape", "host write", "blur", "blur and rebind"} {
		t.Run(action, func(t *testing.T) {
			value := ui.NewSignal("broken")
			if action == "host write" {
				value.Set("5")
			}
			var h *numberHost
			h = newNumberHost(t, value, numberinput.NumberOptions{
				OnChange: func(v string) {
					if v != "8" {
						return
					}
					if action == "blur and rebind" {
						h.owner.Set(ui.NewSignal("broken"))
						ui.Flush()
						return
					}
					value.Set("broken")
				},
			})
			h.draft(t, "8")
			var changes []string
			blurred := false
			switch action {
			case "submit":
				h.view.Key(0, ui.KeyEnter)
				changes = []string{"8"}
			case "escape":
				h.view.Key(0, ui.KeyEscape)
			case "host write":
				value.Set("broken")
			case "blur", "blur and rebind":
				h.view.MustFocus("Done")
				blurred = true
				changes = []string{"8"}
			}
			h.view.Frame()
			h.want(t, "broken", changes...)
			count := 0
			for _, field := range h.view.AccessAll() {
				if field.Role == ui.RoleTextField && field.Name == "Quantity" {
					count++
					if field.Value != "broken" || !field.Invalid || field.Focused == blurred {
						t.Errorf("after %s: value=%q invalid=%t focused=%t", action, field.Value, field.Invalid, field.Focused)
					}
				}
			}
			if count != 1 {
				t.Errorf("Quantity text fields after %s = %d, want 1", action, count)
			}
			if blurred {
				if !h.view.Focused("Done") {
					t.Fatal("rejected blur took focus back from Done")
				}
				h.view.MustFocus("Quantity")
			}
			h.view.Key(ui.Cmd, ui.KeyA)
			h.view.Type("9")
			h.view.Key(0, ui.KeyEnter)
			h.want(t, "9", append(changes, "9")...)
			if action == "blur and rebind" && value.Peek() != "8" {
				t.Fatalf("old binding changed after rebind to %q", value.Peek())
			}
		})
	}
}

func TestNumberInputScrubToInvalidOwner(t *testing.T) {
	for _, end := range []string{"submit", "blur"} {
		t.Run(end, func(t *testing.T) {
			first, second := ui.NewSignal("10"), ui.NewSignal("broken")
			h := newNumberHost(t, first, numberinput.NumberOptions{Scrub: true})
			pt := h.point(t, ui.RoleTextField, "Quantity")
			h.view.Press(pt, 0)
			h.owner.Set(second)
			h.view.Frame()
			pt.X += 20
			h.view.MoveTo(pt)
			h.view.Release(pt)
			h.want(t, "broken")
			h.draft(t, "12")
			if end == "submit" {
				h.view.Key(0, ui.KeyEnter)
			} else {
				h.view.MustClick("Done")
			}
			h.want(t, "12", "12")
			if first.Peek() != "10" {
				t.Fatalf("old scrub changed the first binding to %q", first.Peek())
			}
		})
	}
}

func TestNumberInputCandidateKeyOnInvalidReplacement(t *testing.T) {
	value := ui.NewSignal("5")
	changes, hostKeys := 0, 0
	h := newCompositionTest(t, "Quantity", func() {
		ui.Column().ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyUp {
				value.Set("broken")
			}
		}).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:    prop.Str("Quantity"),
				OnChange: func(string) { changes++ },
			})
		})
		ui.Shortcut(0, ui.KeyUp, func() { hostKeys++ })
	})
	h.keyDuringPreedit(t, 0, ui.KeyUp)
	field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
	if !field.Focused || !field.Invalid || field.Value != "broken" || value.Peek() != "broken" || changes != 0 || hostKeys != 0 {
		t.Fatalf("candidate on replacement: field=%q invalid=%t focused=%t value=%q changes=%d host keys=%d", field.Value, field.Invalid, field.Focused, value.Peek(), changes, hostKeys)
	}
}

func TestNumberInputRefocusBeforePostedBlur(t *testing.T) {
	h := newNumberHost(t, ui.NewSignal("5"), numberinput.NumberOptions{Max: "10", ClampOnBlur: true})
	h.draft(t, "17")
	h.view.MustFocus("Done")
	h.view.MustFocus("Quantity")
	h.view.Frame()
	h.want(t, "5")
	if field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity"); !field.Focused || !field.Invalid || field.Value != "17" {
		t.Fatalf("refocus did not preserve draft 17: %+v", field)
	}
	h.view.Key(ui.Cmd, ui.KeyA)
	h.view.Type("9")
	h.want(t, "5")
	h.view.MustFocus("Done")
	h.view.Frame()
	h.view.Frame()
	h.want(t, "9", "9")
	if !h.view.Focused("Done") {
		t.Fatal("delayed commit took focus back from Done")
	}
}

func TestNumberInputStepAtLimitReplacesDraft(t *testing.T) {
	for _, tc := range []struct {
		value string
		key   ui.Key
	}{
		{"10", ui.KeyUp},
		{"0", ui.KeyDown},
	} {
		t.Run(tc.value, func(t *testing.T) {
			h := newNumberHost(t, ui.NewSignal(tc.value), numberinput.NumberOptions{Min: "0", Max: "10"})
			h.draft(t, "x")
			if !h.view.MustAccessByRole(ui.RoleTextField, "Quantity").Invalid {
				t.Fatal("expected invalid draft before stepping")
			}
			h.view.Key(0, tc.key)
			h.want(t, tc.value)
			if field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity"); field.Value != tc.value || field.Invalid || !field.Focused {
				t.Fatalf("expected focused, valid %q after stepping, got %+v", tc.value, field)
			}
		})
	}
}

func TestNumberInputRangeReset(t *testing.T) {
	value := ui.NewSignal("5")
	h := newNumberHost(t, value, numberinput.NumberOptions{Min: "-1", Max: "10"})
	check := func(min, max, now float64) {
		t.Helper()
		h.view.Frame()
		field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity")
		if field.Min != min || field.Max != max || field.Now != now || field.Value != value.Peek() {
			t.Errorf("value=%q range=(%v,%v,%v), want %q (%v,%v,%v)", field.Value, field.Min, field.Max, field.Now, value.Peek(), min, max, now)
		}
	}
	check(-1, 10, 5)
	value.Set("")
	check(0, 0, 0)
	value.Set("6")
	check(-1, 10, 6)
	h.want(t, "6")

	// Unbounded NumberInput exposes zero range.
	unboundedVal := ui.NewSignal("6")
	hu := newNumberHost(t, unboundedVal, numberinput.NumberOptions{})
	field := hu.view.MustAccessByRole(ui.RoleTextField, "Quantity")
	if field.Min != 0 || field.Max != 0 || field.Now != 0 {
		t.Errorf("unbounded range=(%v,%v,%v), want (0,0,0)", field.Min, field.Max, field.Now)
	}
}

func TestNumberInputUnavailableInvalidHost(t *testing.T) {
	for _, state := range []string{"read only", "disabled", "ancestor disabled"} {
		t.Run(state, func(t *testing.T) {
			value := ui.NewSignal("bad")
			h := newNumberHost(t, value, numberinput.NumberOptions{Min: "0", Max: "10"})
			switch state {
			case "read only":
				h.readOnly.Set(true)
			case "disabled":
				h.disabled.Set(true)
			case "ancestor disabled":
				h.lateDisabled.Set(true)
			}
			for _, raw := range []string{"bad", "12", "5", ""} {
				value.Set(raw)
				h.view.Frame()
				field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity")
				invalid := raw == "bad" || raw == "12"
				if field.Invalid != invalid || field.Value != raw || field.Role.Ranged() {
					t.Errorf("%q invalid=%t value=%q ranged=%t", raw, field.Invalid, field.Value, field.Role.Ranged())
				}
			}
		})
	}
}
