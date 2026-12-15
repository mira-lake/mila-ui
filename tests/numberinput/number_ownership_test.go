package numberinput_test

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type numberHost struct {
	view         *testkit.Harness
	owner        *ui.Signal[*ui.Signal[string]]
	disabled     *ui.Signal[bool]
	readOnly     *ui.Signal[bool]
	lateDisabled *ui.Signal[bool]
	hidden       *ui.Signal[bool]
	changes      []string
}

func newNumberHost(t *testing.T, value *ui.Signal[string], options numberinput.NumberOptions) *numberHost {
	t.Helper()
	host := &numberHost{
		owner:        ui.NewSignal(value),
		disabled:     ui.NewSignal(false),
		readOnly:     ui.NewSignal(prop.ReadBool(options.ReadOnly)),
		lateDisabled: ui.NewSignal(false),
		hidden:       ui.NewSignal(false),
	}
	userOnChange := options.OnChange
	options.Label = prop.Str("Quantity")
	options.ReadOnly = host.readOnly.Get
	options.OnChange = func(v string) {
		cur := host.owner.Peek()
		if v != cur.Peek() {
			t.Errorf("OnChange(%q) with current binding %q", v, cur.Peek())
		}
		host.changes = append(host.changes, v)
		if userOnChange != nil {
			userOnChange(v)
		}
	}
	host.view = testkit.New(t, func() {
		parent := ui.Column().Style(s.Width(280))
		parent.Children(func() {
			ui.DynamicOn(host.owner.Get, func(sig *ui.Signal[string]) {
				control := numberinput.NumberInput(sig, options)
				control.Disabled(host.disabled)
			})
			ui.Button("Done")
		})
		parent.Disabled(host.lateDisabled).Hidden(host.hidden)
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	host.view.SetLocale("en")
	return host
}

func (h *numberHost) point(t *testing.T, role ui.AccessRole, name string) ui.Point {
	t.Helper()
	node, ok := h.view.AccessByRole(role, name)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing %q: %+v", name, node)
	}
	return ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2}
}

func (h *numberHost) want(t *testing.T, value string, changes ...string) {
	t.Helper()
	got := h.owner.Peek().Peek()
	if got != value || !slices.Equal(h.changes, changes) {
		t.Fatalf("value %q, changes %q; want %q, %q", got, h.changes, value, changes)
	}
}

func (h *numberHost) draft(t *testing.T, text string) {
	t.Helper()
	h.view.ClickAt(h.point(t, ui.RoleTextField, "Quantity"))
	h.view.Key(ui.Cmd, ui.KeyA)
	h.view.Type(text)
	if field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity"); !field.Focused || field.Value != text {
		t.Fatalf("expected focused draft %q, got %+v", text, field)
	}
}

func TestNumberInputStepButtonBinding(t *testing.T) {
	for _, btn := range []struct{ name, fromFirst, fromSecond, fromUpdate string }{
		{"Increase", "11", "71", "41"},
		{"Decrease", "9", "69", "39"},
	} {
		for _, frames := range []int{0, 2} {
			t.Run(btn.name+"/rebind/"+strconv.Itoa(frames), func(t *testing.T) {
				a, b := ui.NewSignal("10"), ui.NewSignal("70")
				h := newNumberHost(t, a, numberinput.NumberOptions{})
				pt := h.point(t, ui.RoleButton, btn.name)
				h.view.Press(pt, 0)
				h.owner.Set(b)
				for range frames {
					h.view.Frame()
				}
				h.view.Release(pt)
				h.want(t, "70")
				if a.Peek() != "10" {
					t.Fatalf("old binding changed to %q", a.Peek())
				}
				if err := h.view.Click(btn.name); err != nil {
					t.Fatal(err)
				}
				h.want(t, btn.fromSecond, btn.fromSecond)
			})
		}
		for _, update := range []string{"stable", "before frame", "direct"} {
			t.Run(btn.name+"/"+update, func(t *testing.T) {
				a := ui.NewSignal("10")
				h := newNumberHost(t, a, numberinput.NumberOptions{})
				pt := h.point(t, ui.RoleButton, btn.name)
				h.view.Press(pt, 0)
				h.want(t, "10")
				want := btn.fromUpdate
				switch update {
				case "stable":
					want = btn.fromFirst
				case "before frame":
					a.Set("40")
					h.view.Frame()
				case "direct":
					a.Set("40")
				}
				h.view.Release(pt)
				h.want(t, want, want)
			})
		}
	}
}

func TestNumberInputUsesLastSuppliedBinding(t *testing.T) {
	t.Run("selection changes in draft callback", func(t *testing.T) {
		a, b := ui.NewSignal("10"), ui.NewSignal("70")
		var h *numberHost
		h = newNumberHost(t, a, numberinput.NumberOptions{OnChange: func(v string) {
			if v == "15" {
				h.owner.Set(b)
			}
		}})
		h.draft(t, "15")
		h.view.Key(0, ui.KeyUp)
		// Swapping owner inside the draft callback stops the second step from mutating b.
		if a.Peek() != "15" || b.Peek() != "70" || !slices.Equal(h.changes, []string{"15"}) {
			t.Fatalf("a=%q b=%q changes=%v", a.Peek(), b.Peek(), h.changes)
		}
		h.view.Frame()
		if err := h.view.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if b.Peek() != "71" || a.Peek() != "15" {
			t.Fatalf("fresh click after swap: a=%q b=%q", a.Peek(), b.Peek())
		}
	})
}

func TestNumberInputBindingReturnsInSameFrame(t *testing.T) {
	a, b := ui.NewSignal("10"), ui.NewSignal("70")
	owner := ui.NewSignal(a)
	var changes []string
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
			numberinput.NumberInput(sig, numberinput.NumberOptions{
				Label:    prop.Str("Quantity"),
				OnChange: func(v string) { changes = append(changes, v) },
			})
		})
		ui.Shortcut(0, ui.KeyF2, func() { owner.Set(a) })
	}, testkit.WithSize(280, 100), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	inc, ok := h.AccessByRole(ui.RoleButton, "Increase")
	if !ok {
		t.Fatal("missing Increase button")
	}
	pt := ui.Point{X: inc.Bounds.X + inc.Bounds.W/2, Y: inc.Bounds.Y + inc.Bounds.H/2}
	h.Press(pt, 0)
	owner.Set(b)
	h.Key(0, ui.KeyF2)
	h.Release(pt)
	if owner.Peek() != a || a.Peek() != "10" || b.Peek() != "70" || len(changes) != 0 {
		t.Fatalf("press survived rebinding: A=%q B=%q changes=%q", a.Peek(), b.Peek(), changes)
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if a.Peek() != "11" || !slices.Equal(changes, []string{"11"}) {
		t.Fatalf("clean click: A=%q changes=%q", a.Peek(), changes)
	}
}

func TestNumberInputPressOnDisabledRoot(t *testing.T) {
	value := ui.NewSignal("5")
	disableRoot := ui.NewSignal(false)
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:    prop.Str("Quantity"),
				OnChange: func(v string) { changes = append(changes, v) },
			}).Disabled(disableRoot)
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	disableRoot.Set(true)
	h.SettleFrames(2)
	inc, ok := h.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("button in disabled composite: %+v", inc)
	}
	pt := ui.Point{X: inc.Bounds.X + inc.Bounds.W/2, Y: inc.Bounds.Y + inc.Bounds.H/2}
	h.Press(pt, 0)
	h.Release(pt)
	if value.Peek() != "5" || len(changes) != 0 {
		t.Fatalf("disabled root press fired: value=%q changes=%v", value.Peek(), changes)
	}
	disableRoot.Set(false)
	h.SettleFrames(2)
	h.ClickAt(pt)
	if value.Peek() != "6" || !slices.Equal(changes, []string{"6"}) {
		t.Fatalf("clean click after re-enable: value=%q changes=%v", value.Peek(), changes)
	}
}

func TestNumberInputRetiresInterruptedButtonPress(t *testing.T) {
	for _, cut := range []string{"disabled", "read only", "ancestor disabled", "hidden", "maximum"} {
		t.Run(cut, func(t *testing.T) {
			value := ui.NewSignal("5")
			h := newNumberHost(t, value, numberinput.NumberOptions{Max: "10"})
			pt := h.point(t, ui.RoleButton, "Increase")
			h.view.Press(pt, 0)
			h.disabled.Set(cut == "disabled")
			h.readOnly.Set(cut == "read only")
			h.lateDisabled.Set(cut == "ancestor disabled")
			h.hidden.Set(cut == "hidden")
			if cut == "maximum" {
				value.Set("10")
			}
			h.view.SettleFrames(2)
			h.view.Release(pt)
			want := "5"
			if cut == "maximum" {
				want = "10"
			}
			h.want(t, want)
			h.disabled.Set(false)
			h.readOnly.Set(false)
			h.lateDisabled.Set(false)
			h.hidden.Set(false)
			value.Set("5")
			h.view.SettleFrames(2)
			h.view.ClickAt(pt)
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
			value := ui.NewSignal("0.10")
			h := newNumberHost(t, value, numberinput.NumberOptions{Step: "0.05", Min: "-0.20", Max: "9007199254740993.20"})
			pt := h.point(t, ui.RoleButton, tc.button)
			h.view.Press(pt, 0)
			value.Set(tc.host)
			h.view.Release(pt)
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
			a, b := ui.NewSignal("10"), ui.NewSignal("70")
			h := newNumberHost(t, a, numberinput.NumberOptions{Min: "0", Max: "90", Step: "0.05"})
			h.view.Key(0, ui.KeyTab)
			a.Set("40")
			h.view.Key(tc.mods, tc.key)
			h.want(t, tc.want, tc.want)
			h.owner.Set(b)
			h.view.Frame()
			h.view.Key(tc.mods, tc.key)
			// Key acts on current binding b (not old a).
			if a.Peek() != tc.want {
				t.Fatalf("key changed old binding to %q", a.Peek())
			}
		})
	}
}

func TestNumberInputEditStepCallbackOrder(t *testing.T) {
	for _, update := range []string{"stable", "external", "in draft callback"} {
		t.Run(update, func(t *testing.T) {
			value := ui.NewSignal("10.00")
			h := newNumberHost(t, value, numberinput.NumberOptions{Step: "0.25", OnChange: func(v string) {
				if update == "in draft callback" && v == "15.00" {
					value.Set("40")
				}
			}})
			h.draft(t, "15")
			h.want(t, "10.00")
			if update == "external" {
				value.Set("40")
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
		t.Run(end, func(t *testing.T) {
			value := ui.NewSignal("10.00")
			h := newNumberHost(t, value, numberinput.NumberOptions{Max: "20.00", Step: "0.25", ClampOnBlur: true})
			h.draft(t, "15")
			value.Set("22.0")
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

func TestNumberInputScrubBinding(t *testing.T) {
	for _, update := range []string{"replace binding", "replace value", "replace before press"} {
		t.Run(update, func(t *testing.T) {
			a, b := ui.NewSignal("10"), ui.NewSignal("70")
			h := newNumberHost(t, a, numberinput.NumberOptions{Scrub: true})
			pt := h.point(t, ui.RoleTextField, "Quantity")
			if update == "replace before press" {
				a.Set("40")
			}
			h.view.Press(pt, 0)
			switch update {
			case "replace binding":
				h.owner.Set(b)
			case "replace value":
				a.Set("40")
			}
			dst := ui.Point{X: pt.X + 16, Y: pt.Y}
			h.view.MoveTo(dst)
			if update == "replace before press" {
				h.want(t, "42", "42")
			}
			h.view.Release(dst)
			switch update {
			case "replace binding":
				h.want(t, "70")
				if a.Peek() != "10" {
					t.Fatalf("old drag changed original binding to %q", a.Peek())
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
	value := ui.NewSignal("broken")
	h := newNumberHost(t, value, numberinput.NumberOptions{Max: "20"})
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
	value := ui.NewSignal("30")
	h := newNumberHost(t, value, numberinput.NumberOptions{Max: "20"})
	h.view.ClickAt(h.point(t, ui.RoleTextField, "Quantity"))
	h.view.Command("selectAll")
	h.view.Key(0, ui.KeyBackspace)
	h.view.Key(0, ui.KeyEnter)
	h.want(t, "30")
	if field, ok := h.view.AccessByRole(ui.RoleTextField, "Quantity"); !ok || !field.Invalid || !field.Focused || field.Value != "30" {
		t.Fatalf("empty submit did not restore invalid host value: %+v", field)
	}
}
