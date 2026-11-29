package input_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

type numberHost struct {
	view         *ui.Tester
	value        *string
	options      input.NumberOptions
	lateDisabled bool
	disableRoot  bool
	hidden       bool
	afterBuild   func()
	changes      []string
}

func newNumberHost(t *testing.T, value *string, options input.NumberOptions) *numberHost {
	t.Helper()
	host := &numberHost{value: value, options: options}
	host.options.Label = "Quantity"
	host.options.ReduceMotion = true
	var bound *string
	host.options.OnChange = func(v string) {
		if v != *bound {
			t.Errorf("OnChange(%q) with current binding %q", v, *bound)
		}
		host.changes = append(host.changes, v)
		if options.OnChange != nil {
			options.OnChange(v)
		}
	}
	host.view = ui.NewTester(func(c *ui.Context) {
		parent := ui.Column(c).Width(280)
		parent.Children(func() {
			bound = host.value
			control := input.NumberInput(c.Key("quantity"), bound, host.options)
			if host.disableRoot {
				control.Disabled(true)
			}
			ui.Button(c, "Done")
		})
		parent.Disabled(host.lateDisabled).Hidden(host.hidden)
		if f := host.afterBuild; f != nil {
			host.afterBuild = nil
			f()
		}
	}, 320, 140)
	host.view.SetLocale("en")
	return host
}

func (h *numberHost) point(t *testing.T, role ui.Role, name string) (float32, float32) {
	t.Helper()
	node, ok := h.view.AccessByRole(role, name)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing %q: %+v", name, node)
	}
	return node.Bounds.X + node.Bounds.W/2, node.Bounds.Y + node.Bounds.H/2
}

func (h *numberHost) want(t *testing.T, value string, changes ...string) {
	t.Helper()
	if *h.value != value || !slices.Equal(h.changes, changes) {
		t.Fatalf("value %q, changes %q; want %q, %q", *h.value, h.changes, value, changes)
	}
}

func (h *numberHost) draft(t *testing.T, text string) {
	t.Helper()
	h.view.ClickAt(h.point(t, ui.RoleTextField, "Quantity"))
	h.view.Key(ui.Ctrl, ui.KeyA)
	h.view.Type(text)
}

func TestNumberInputStepButtonBinding(t *testing.T) {
	for _, btn := range []struct{ name, fromFirst, fromSecond, fromUpdate string }{
		{"Increase", "11", "71", "41"},
		{"Decrease", "9", "69", "39"},
	} {
		for _, frames := range []int{0, 2} {
			t.Run(btn.name+"/rebind/"+strconv.Itoa(frames), func(t *testing.T) {
				a, b := "10", "70"
				h := newNumberHost(t, &a, input.NumberOptions{})
				x, y := h.point(t, ui.RoleButton, btn.name)
				h.view.Press(x, y)
				h.value = &b
				for range frames {
					h.view.Frame()
				}
				h.view.Release(x, y)
				h.want(t, "70")
				if a != "10" {
					t.Fatalf("old binding changed to %q", a)
				}
				if err := h.view.Click(btn.name); err != nil {
					t.Fatal(err)
				}
				h.want(t, btn.fromSecond, btn.fromSecond)
			})
		}
		for _, update := range []string{"stable", "before build", "after build"} {
			t.Run(btn.name+"/"+update, func(t *testing.T) {
				a := "10"
				h := newNumberHost(t, &a, input.NumberOptions{})
				x, y := h.point(t, ui.RoleButton, btn.name)
				h.view.Press(x, y)
				h.want(t, "10")
				want := btn.fromUpdate
				switch update {
				case "stable":
					want = btn.fromFirst
				case "before build":
					a = "40"
					h.view.Frame()
				case "after build":
					h.afterBuild = func() { a = "40" }
				}
				h.view.Release(x, y)
				h.want(t, want, want)
			})
		}
	}
}

func TestNumberInputUsesLastSuppliedBinding(t *testing.T) {
	checkNextClick := func(t *testing.T, h *numberHost, a *string, changes ...string) {
		t.Helper()
		wantA := changes[len(changes)-1]
		if *a != wantA {
			t.Fatalf("first binding = %q, want %q", *a, wantA)
		}
		h.want(t, "70", changes...)
		h.view.Frame()
		if err := h.view.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		h.want(t, "71", append(changes, "71")...)
		if *a != wantA {
			t.Fatalf("new click changed first binding to %q", *a)
		}
	}

	t.Run("selection changes after build", func(t *testing.T) {
		a, b := "10", "70"
		h := newNumberHost(t, &a, input.NumberOptions{})
		x, y := h.point(t, ui.RoleButton, "Increase")
		h.view.Press(x, y)
		h.afterBuild = func() { h.value = &b }
		h.view.Release(x, y)
		checkNextClick(t, h, &a, "11")
	})
	t.Run("selection changes in draft callback", func(t *testing.T) {
		a, b := "10", "70"
		var h *numberHost
		h = newNumberHost(t, &a, input.NumberOptions{OnChange: func(v string) {
			if v == "15" {
				h.value = &b
			}
		}})
		h.draft(t, "15")
		h.view.Key(0, ui.KeyUp)
		checkNextClick(t, h, &a, "15", "16")
	})
}

func TestNumberInputBindingReturnsInSameFrame(t *testing.T) {
	a, b := "10", "70"
	owner := &a
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		input.NumberInput(c, owner, input.NumberOptions{
			Label: "Quantity", ReduceMotion: true, OnChange: func(v string) { changes = append(changes, v) },
		})
		c.OnWindowShortcut(0, ui.KeyF2, func() { owner = &a })
	}, 280, 100)
	tt.SetLocale("en")
	inc, ok := tt.AccessByRole(ui.RoleButton, "Increase")
	if !ok {
		t.Fatal("missing Increase button")
	}
	x, y := inc.Bounds.X+inc.Bounds.W/2, inc.Bounds.Y+inc.Bounds.H/2
	tt.Press(x, y)
	owner = &b
	// Build B, then switch back to A in the shortcut action of that pass.
	tt.Key(0, ui.KeyF2)
	tt.Release(x, y)
	if owner != &a || a != "10" || b != "70" || len(changes) != 0 {
		t.Fatalf("press survived rebinding: A=%q B=%q changes=%q", a, b, changes)
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if a != "11" || !slices.Equal(changes, []string{"11"}) {
		t.Fatalf("clean click: A=%q changes=%q", a, changes)
	}
}

func TestNumberInputPressOnDisabledRoot(t *testing.T) {
	value := "5"
	h := newNumberHost(t, &value, input.NumberOptions{})
	h.disableRoot = true
	h.view.Frame()
	inc, ok := h.view.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("button in disabled composite: %+v", inc)
	}
	x, y := h.point(t, ui.RoleButton, "Increase")
	h.view.Press(x, y)
	h.disableRoot = false
	h.view.Frame()
	h.view.Release(x, y)
	h.want(t, "5")
	h.view.ClickAt(x, y)
	h.want(t, "6", "6")
}

func TestNumberInputRetiresInterruptedButtonPress(t *testing.T) {
	for _, cut := range []string{"disabled", "read only", "ancestor disabled", "hidden", "maximum"} {
		t.Run(cut, func(t *testing.T) {
			value := "5"
			h := newNumberHost(t, &value, input.NumberOptions{Max: "10"})
			x, y := h.point(t, ui.RoleButton, "Increase")
			h.view.Press(x, y)
			h.options.Disabled = cut == "disabled"
			h.options.ReadOnly = cut == "read only"
			h.lateDisabled = cut == "ancestor disabled"
			h.hidden = cut == "hidden"
			if cut == "maximum" {
				value = "10"
			}
			h.view.Frame()
			h.options.Disabled, h.options.ReadOnly, h.lateDisabled, h.hidden = false, false, false, false
			value = "5"
			h.view.Frame()
			h.view.Release(x, y)
			h.want(t, "5")
			h.view.ClickAt(x, y)
			h.want(t, "6", "6")
		})
	}
}

func TestNumberInputCurrentExactStep(t *testing.T) {
	for _, tc := range []struct{ button, host, want string }{
		{"Increase", "9,007,199,254,740,993.10", "9007199254740993.15"},
		{"Increase", "9007199254740993.18", "9007199254740993.20"},
		{"Decrease", "-0.18", "-0.20"},
		{"Increase", "9007199254740993.200", "9007199254740993.200"},
		{"Decrease", "-0.30", "-0.30"},
		{"Increase", "0.123", "0.05"},
	} {
		t.Run(tc.button+"/"+tc.host, func(t *testing.T) {
			value := "0.10"
			h := newNumberHost(t, &value, input.NumberOptions{Step: "0.05", Min: "-0.20", Max: "9007199254740993.20"})
			x, y := h.point(t, ui.RoleButton, tc.button)
			h.view.Press(x, y)
			h.afterBuild = func() { value = tc.host }
			h.view.Release(x, y)
			if tc.host == tc.want {
				h.want(t, tc.want)
			} else {
				h.want(t, tc.want, tc.want)
			}
		})
	}
}

func TestNumberInputDisplayKeyUsesCurrentBinding(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
		want string
	}{
		{"up", 0, ui.KeyUp, "40.05"}, {"shift down", ui.Shift, ui.KeyDown, "39.50"},
		{"page up", 0, ui.KeyPageUp, "40.50"}, {"page down", 0, ui.KeyPageDown, "39.50"},
		{"minimum", 0, ui.KeyHome, "0.00"}, {"maximum", 0, ui.KeyEnd, "90.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := "10", "70"
			h := newNumberHost(t, &a, input.NumberOptions{Min: "0", Max: "90", Step: "0.05"})
			h.view.Key(0, ui.KeyTab)
			a = "40"
			h.view.Key(tc.mods, tc.key)
			h.want(t, tc.want, tc.want)
			h.value = &b
			h.view.Key(tc.mods, tc.key)
			h.want(t, "70", tc.want)
			if a != tc.want {
				t.Fatalf("key changed old binding to %q", a)
			}
		})
	}
}

func TestNumberInputEditStepCallbackOrder(t *testing.T) {
	for _, update := range []string{"stable", "before build", "after build", "in draft callback"} {
		t.Run(update, func(t *testing.T) {
			value := "10.00"
			h := newNumberHost(t, &value, input.NumberOptions{Step: "0.25", OnChange: func(s string) {
				if update == "in draft callback" && s == "15.00" {
					value = "40"
				}
			}})
			h.draft(t, "15")
			h.want(t, "10.00")
			switch update {
			case "before build":
				value = "40"
			case "after build":
				h.afterBuild = func() { value = "40" }
			}
			h.view.Key(ui.Shift, ui.KeyDown)
			switch update {
			case "stable":
				h.want(t, "12.50", "15.00", "12.50")
				h.view.Key(0, ui.KeyEscape)
				h.want(t, "10.00", "15.00", "12.50", "10.00")
			case "in draft callback":
				h.want(t, "37.50", "15.00", "37.50")
			default:
				h.want(t, "37.50", "37.50")
			}
		})
	}
}

func TestNumberInputSupersededEdit(t *testing.T) {
	for _, end := range []string{"submit", "cancel", "blur"} {
		for _, update := range []string{"before build", "after build"} {
			t.Run(end+"/"+update, func(t *testing.T) {
				value := "10.00"
				h := newNumberHost(t, &value, input.NumberOptions{Max: "20.00", Step: "0.25", ClampOnBlur: true})
				h.draft(t, "15")
				replace := func() { value = "22.0" }
				if update == "after build" {
					h.afterBuild = replace
				} else {
					replace()
				}
				switch end {
				case "submit":
					h.view.Key(0, ui.KeyEnter)
				case "cancel":
					h.view.Key(0, ui.KeyEscape)
				case "blur":
					if err := h.view.Click("Done"); err != nil {
						t.Fatal(err)
					}
				}
				h.want(t, "22.0")
			})
		}
	}
}

func TestNumberInputScrubBinding(t *testing.T) {
	for _, update := range []string{"replace binding", "replace value", "replace before press"} {
		t.Run(update, func(t *testing.T) {
			a, b := "10", "70"
			h := newNumberHost(t, &a, input.NumberOptions{Scrub: true})
			x, y := h.point(t, ui.RoleTextField, "Quantity")
			if update == "replace before press" {
				a = "40"
			}
			h.view.Press(x, y)
			switch update {
			case "replace binding":
				h.value = &b
			case "replace value":
				a = "40"
			}
			h.view.Move(x+16, y)
			if update == "replace before press" {
				h.want(t, "42", "42")
			}
			h.view.Release(x+16, y)
			switch update {
			case "replace binding":
				h.want(t, "70")
				if a != "10" {
					t.Fatalf("old drag changed original binding to %q", a)
				}
			case "replace value":
				h.want(t, "40")
			case "replace before press":
				h.want(t, "42", "42")
			}
		})
	}
}

func TestNumberInputRepairsAnInvalidHostValueOnBlur(t *testing.T) {
	value := "broken"
	h := newNumberHost(t, &value, input.NumberOptions{Max: "20"})
	h.draft(t, "12")
	if !h.view.Focused("Quantity") {
		t.Fatal("valid draft lost the native editor before committing")
	}
	h.want(t, "broken")
	if err := h.view.Click("Done"); err != nil {
		t.Fatal(err)
	}
	h.want(t, "12", "12")
}

func TestNumberInputEmptyDraftRestoresInvalidHostValidation(t *testing.T) {
	value := "30"
	h := newNumberHost(t, &value, input.NumberOptions{Max: "20"})
	h.view.ClickAt(h.point(t, ui.RoleTextField, "Quantity"))
	h.view.Command("selectAll")
	h.view.Key(0, ui.KeyBackspace)
	h.view.Key(0, ui.KeyEnter)
	h.want(t, "30")
	if field, ok := h.view.AccessByRole(ui.RoleTextField, "Quantity"); !ok || !field.Invalid || !field.Focused || field.Value != "30" {
		t.Fatalf("empty submit did not restore invalid host value: %+v", field)
	}
}
