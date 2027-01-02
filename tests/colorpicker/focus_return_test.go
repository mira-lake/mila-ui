package colorpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerOnOpenChangeClosePreservesHostFocus(t *testing.T) {
	modes := []string{"escape-input-dest", "escape-hue-dest", "setopen-dest", "escape-open-dialog"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2F6BFF"))
			dlgOpen := ui.NewSignal(false)
			var dest ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
						OnOpenChange: func(open bool) {
							if open {
								return
							}
							if mode == "escape-open-dialog" {
								dlgOpen.Set(true)
							} else if dest.Valid() {
								dest.Focus()
							}
						},
					})
					dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Saved")}, func() {
					ui.Button("DialogAction").OnClick(func() { dlgOpen.Set(false) }).Focus()
				}, nil, nil)
			}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			trig := h.MustAccessByRole(ui.RoleColorWell, "Accent")
			h.ClickAt(trig.Bounds.Center())
			h.SettleFrames(2)
			if !st.Open() {
				t.Fatal("picker did not open")
			}

			if mode == "escape-hue-dest" {
				if err := h.Focus("Hue"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := h.Click("Color value"); err != nil {
					t.Fatal(err)
				}
			}
			h.Frame()

			if mode == "setopen-dest" {
				st.SetOpen(false)
			} else {
				h.Key(0, ui.KeyEscape)
			}
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("picker did not close")
			}
			if mode == "escape-open-dialog" {
				if !dlgOpen.Peek() || !h.Focused("DialogAction") {
					t.Fatalf("OnOpenChange(false) dialog lost focus: open=%t dialogFocused=%t",
						dlgOpen.Peek(), h.Focused("DialogAction"))
				}
				return
			}
			if !h.Focused("Destination") || h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused {
				t.Fatalf("closePicker clobbered OnOpenChange(false) dest.Focus(): destFocused=%t triggerFocused=%t",
					h.Focused("Destination"), h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused)
			}
		})
	}
}

func TestColorPickerKeepFocusToolbarPreservesEditor(t *testing.T) {
	modes := []string{"escape-direct", "submit-then-escape", "hue-then-reclick-trigger"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2F6BFF"))
			editorText := ui.NewSignal("")

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
					ui.Row().KeepFocus().Style(s.Gap(8)).Children(func() {
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label: prop.Str("Accent"),
						})
					})
				})
			}, testkit.WithSize(460, 580), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
			h.ClickAt(editor.Bounds.Center())
			h.Type("hi")
			h.Frame()
			if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
				t.Fatal("editor did not receive initial focus")
			}

			trig := h.MustAccessByRole(ui.RoleColorWell, "Accent")
			h.ClickAt(trig.Bounds.Center())
			h.SettleFrames(2)
			if !st.Open() {
				t.Fatal("picker did not open")
			}

			switch mode {
			case "escape-direct":
				h.Key(0, ui.KeyEscape)
			case "submit-then-escape":
				if err := h.Click("Color value"); err != nil {
					t.Fatal(err)
				}
				h.Key(ui.Cmd, ui.KeyA)
				h.Type("#112233")
				h.Key(0, ui.KeyEnter)
				h.Frame()
				h.Key(0, ui.KeyEscape)
			case "hue-then-reclick-trigger":
				if err := h.Focus("Hue"); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				trigNow := h.MustAccessByRole(ui.RoleColorWell, "Accent")
				h.ClickAt(trigNow.Bounds.Center())
			}
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("picker remained open")
			}
			ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
			well := h.MustAccessByRole(ui.RoleColorWell, "Accent")
			if !ed.Focused || well.Focused {
				t.Fatalf("KeepFocus toolbar %s stole editor focus: editorFocused=%t triggerFocused=%t",
					mode, ed.Focused, well.Focused)
			}
			h.Type("!")
			h.Frame()
			if editorText.Peek() != "hi!" {
				t.Fatalf("editor text after close = %q, want %q", editorText.Peek(), "hi!")
			}
		})
	}
}

func TestColorPickerExternalFocusEscapeDoesNotStealFocus(t *testing.T) {
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2F6BFF"))
	var outside ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
			outside = ui.Button("Outside").Style(s.Width(140), s.Height(32))
		})
	}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trig := h.MustAccessByRole(ui.RoleColorWell, "Accent")
	h.ClickAt(trig.Bounds.Center())
	h.SettleFrames(2)
	if !st.Open() {
		t.Fatal("picker did not open")
	}

	outside.Focus()
	h.Frame()
	if !h.Focused("Outside") {
		t.Fatal("Outside did not receive focus")
	}

	h.Key(0, ui.KeyEscape)
	h.SettleFrames(2)

	if st.Open() {
		t.Fatal("Escape did not close picker")
	}
	if !h.Focused("Outside") || h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused {
		t.Fatalf("Escape while focus was on Outside stole focus onto trigger: outsideFocused=%t triggerFocused=%t",
			h.Focused("Outside"), h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused)
	}
}

func TestColorPickerNormalEscapeReturnsFocusToTrigger(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		motionName := "motion"
		if reduced {
			motionName = "reduced"
		}
		for _, tc := range []struct {
			name      string
			startOpen bool
			focusIn   string
		}{
			{name: "clicked-trigger-escape", startOpen: false, focusIn: ""},
			{name: "clicked-trigger-input-escape", startOpen: false, focusIn: "Color value"},
			{name: "programmatic-open-hue-escape", startOpen: true, focusIn: "Hue"},
			{name: "programmatic-open-direct-escape", startOpen: true, focusIn: ""},
		} {
			t.Run(motionName+"/"+tc.name, func(t *testing.T) {
				st := colorpicker.NewState(tc.startOpen, colorpicker.FormatHex)
				col := ui.NewSignal(s.Hex("#2F6BFF"))

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label: prop.Str("Accent"),
						})
					})
				}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")
				h.Frame()

				if !tc.startOpen {
					trig := h.MustAccessByRole(ui.RoleColorWell, "Accent")
					h.ClickAt(trig.Bounds.Center())
					h.SettleFrames(2)
				}
				if !st.Open() {
					t.Fatal("picker did not open")
				}

				if tc.focusIn != "" {
					if err := h.Focus(tc.focusIn); err != nil {
						t.Fatal(err)
					}
					h.Frame()
				}

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(3)

				if st.Open() {
					t.Fatal("Escape did not close picker")
				}
				if !h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused {
					t.Fatal("normal Escape did not return focus to trigger")
				}
			})
		}
	}
}

func TestColorPickerProgrammaticCloseNoInitialFocusDoesNotSteal(t *testing.T) {
	for _, mode := range []string{"set-open-false", "outside-click"} {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2F6BFF"))

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			if !st.Open() {
				t.Fatal("picker did not start open")
			}

			if mode == "set-open-false" {
				st.SetOpen(false)
			} else {
				panel := h.MustAccessByRole(ui.RolePopup, "Accent")
				h.ClickOutside(panel.Bounds)
			}
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("picker remained open")
			}
			if h.MustAccessByRole(ui.RoleColorWell, "Accent").Focused {
				t.Fatalf("%s unexpectedly stole focus onto trigger", mode)
			}
		})
	}
}
