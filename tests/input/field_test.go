package input_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettingRowAssociatesAndPreservesEdit(t *testing.T) {
	draft := ui.NewSignal("old")
	failure := ui.NewSignal("")
	h := testkit.New(t, func() {
		input.SettingsGroup("Preferences", "", func() {
			input.SettingRow(input.FieldOptions{
				Label: prop.Str("Name"),
				Help:  prop.Str("Required"),
				Error: failure.Get,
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
	draft := ui.NewSignal("")
	const helpText = "Shown on your profile"

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Padding(10),
			s.Dynamic(func() s.Attr { return s.Width(width.Get()) }),
		).Children(func() {
			input.SettingRow(input.FieldOptions{
				Label: prop.Str("Workspace"),
				Help:  prop.Str(helpText),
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

	for _, tc := range []struct {
		name string
		opts input.FieldOptions
	}{
		{"stacked", input.FieldOptions{Label: prop.Str("Workspace"), Help: prop.Str(helpText), Stacked: true}},
		{"full-width", input.FieldOptions{Label: prop.Str("Workspace"), Help: prop.Str(helpText), FullWidth: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := ui.NewSignal("")
			hs := testkit.New(t, func() {
				ui.Column().Style(s.Padding(10), s.Width(560)).Children(func() {
					input.SettingRow(tc.opts, func() ui.Element {
						return input.StyleInput(ui.TextInput(d)).Element
					})
				})
			}, testkit.WithSize(900, 220))
			label := hs.MustAccessByRole(ui.RoleText, "Workspace")
			field := hs.MustAccessByRole(ui.RoleTextField, "Workspace")
			if field.Bounds.X != label.Bounds.X || field.Bounds.Y < label.Bounds.Y+label.Bounds.H || field.Bounds.W != 540 {
				t.Errorf("%s: label=%+v field=%+v", tc.name, label.Bounds, field.Bounds)
			}
		})
	}
}

func TestSettingsGroupCriticalWidthNoWrapAndStrongBorders(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       theme.AppearanceMode
		hc         bool
		wantBorder bool
	}{
		{"light", theme.AppearanceLight, false, false},
		{"dark", theme.AppearanceDark, false, false},
		{"light-hc", theme.AppearanceLight, true, true},
		{"oled", theme.AppearanceBlack, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draft := ui.NewSignal("atlas")
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					ui.Column().Style(s.Width(432)).Children(func() {
						input.SettingsGroup("General", "", func() {
							input.SettingRow(input.FieldOptions{
								Label: prop.Str("Workspace"),
							}, func() ui.Element {
								return input.StyleInput(ui.TextInput(draft)).Element
							})
						})
					})
				})
			}, testkit.WithSize(500, 260), testkit.WithMode(tc.mode), testkit.WithHighContrast(tc.hc), testkit.WithReduceMotion(true))
			h.Frame()

			label := h.MustAccessByRole(ui.RoleText, "Workspace")
			field := h.MustAccessByRole(ui.RoleTextField, "Workspace")
			lr, fr := label.Bounds, field.Bounds
			if lr.W != 220 || fr.Y != lr.Y || fr.X != lr.X+220+theme.SpaceControl || fr.W != 160 {
				t.Fatalf("%s: 432 DIP SettingsGroup wrapped or shrank SettingRow: label=%+v field=%+v", tc.name, lr, fr)
			}

			tok := h.Tokens().Peek()
			panelX := lr.X - 20
			panelY := math.Round(float64(lr.Y - 20))
			midX := int(panelX + 216)
			topEdge := h.Image().RGBAAt(midX, int(panelY))
			surfacePx := testkit.ColorFromStyle(tok.Surface.Base)
			borderPx := testkit.ColorFromStyle(theme.Composite(tok.Border.Base, tok.Surface.Base))
			if tc.wantBorder {
				if topEdge != borderPx {
					t.Fatalf("%s: top edge pixel at (%d,%d) = %+v, want Border.Base %+v", tc.name, midX, int(panelY), topEdge, borderPx)
				}
			} else if topEdge != surfacePx {
				t.Fatalf("%s: unexpected border stroke at (%d,%d) = %+v, want Surface.Base %+v", tc.name, midX, int(panelY), topEdge, surfacePx)
			}
		})
	}
}

func ExampleSettingRow() {
	name := ui.NewSignal("")
	view := func() {
		input.SettingsGroup("偏好", "由调用方保存。", func() {
			input.SettingRow(input.FieldOptions{Label: prop.Str("名称"), Stacked: true}, func() ui.Element {
				return input.StyleInput(ui.TextInput(name)).Element
			})
		})
	}
	_ = view
}
