package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingRowAssociatesAndPreservesEdit(t *testing.T) {
	draft := ui.NewSignal("old")
	failure := ui.NewSignal("")
	stack := ui.NewSignal(false)
	h := testkit.New(t, func() {
		input.SettingsGroup("Preferences", "", func() {
			input.SettingRow(input.FieldOptions{
				Label:       "Name",
				Help:        "Required",
				ErrorFunc:   failure.Get,
				StackedFunc: stack.Get,
			}, func() ui.Element {
				return input.StyleInput(ui.TextInput(draft)).Element
			})
		})
	}, testkit.WithSize(900, 400))

	if err := h.Click("Name"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("edited")
	failure.Set("Rejected")
	stack.Set(true)
	h.Resize(390, 400)
	h.Frame()

	info, ok := h.AccessByRole(ui.RoleTextField, "Name")
	if !ok || !info.Invalid || info.Description == "" || draft.Peek() != "edited" {
		t.Fatalf("field binding or association lost: %+v", info)
	}
	if info.Bounds.X < 20 || info.Bounds.X+info.Bounds.W > 370 {
		t.Fatalf("narrow field escaped padding: %+v", info.Bounds)
	}
	h.Key(0, ui.KeyEnd)
	h.Type(" again")
	if draft.Peek() != "edited again" {
		t.Fatal("key identity lost on stacking")
	}
}

func TestSettingRowWrapsAtContainerWidth(t *testing.T) {
	width := ui.NewSignal[float32](560)
	stackedSig := ui.NewSignal(false)
	fullWidthSig := ui.NewSignal(false)
	draft := ui.NewSignal("")
	const helpText = "Shown on your profile"

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Padding(10),
			s.Dynamic(func() s.Attr { return s.Width(width.Get()) }),
		).Children(func() {
			input.SettingRow(input.FieldOptions{
				Label:         "Workspace",
				Help:          helpText,
				StackedFunc:   stackedSig.Get,
				FullWidthFunc: fullWidthSig.Get,
			}, func() ui.Element {
				return input.StyleInput(ui.TextInput(draft)).Element
			})
		})
	}, testkit.WithSize(900, 220))

	check := func(stacked bool) {
		t.Helper()
		label, labelOK := h.AccessByRole(ui.RoleText, "Workspace")
		field, fieldOK := h.AccessByRole(ui.RoleTextField, "Workspace")
		if !labelOK || !fieldOK || field.Description != helpText {
			t.Fatalf("missing label, control or help: label=%+v field=%+v", label, field)
		}
		lr, r := label.Bounds, field.Bounds
		w := width.Peek()
		if stacked {
			if r.X != lr.X || r.Y < lr.Y+lr.H || r.W != w-20 {
				t.Errorf("width %g: stacked label=%+v field=%+v", w, lr, r)
			}
		} else if lr.W != 220 || r.Y != lr.Y || r.X != lr.X+220+theme.SpaceControl || r.X+r.W != w-10 {
			t.Errorf("width %g: side-by-side label=%+v field=%+v", w, lr, r)
		}
	}
	check(false)
	h.Key(0, ui.KeyTab)
	h.Type("first")
	for _, narrow := range []float32{340, 140} {
		width.Set(narrow)
		h.Frame()
		check(true)
	}
	h.Type(" second")
	if draft.Peek() != "first second" {
		t.Fatalf("typing after automatic stack lost focus or the draft: %q", draft.Peek())
	}
	width.Set(560)
	h.Frame()
	check(false)
	stackedSig.Set(true)
	h.Frame()
	check(true)
	stackedSig.Set(false)
	fullWidthSig.Set(true)
	h.Frame()
	check(true)
}

func ExampleSettingRow() {
	name := ui.NewSignal("")
	view := func() {
		input.SettingsGroup("偏好", "由调用方保存。", func() {
			input.SettingRow(input.FieldOptions{Label: "名称", Stacked: true}, func() ui.Element {
				return input.StyleInput(ui.TextInput(name)).Element
			})
		})
	}
	_ = view
}
