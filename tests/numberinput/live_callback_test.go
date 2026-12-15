package numberinput_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestAutoValueLiveSiblingDisableAndHostSupersede(t *testing.T) {
	t.Run("ancestor disable blocks reset click and re-enable restores it", func(t *testing.T) {
		value := ui.NewSignal("custom-branch")
		disabled := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(280)).Disabled(disabled)
			parent.Children(func() {
				numberinput.AutoValue(value, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("auto-branch"),
					BadgeLabel: prop.Str("Auto"),
					SeedText:   prop.Str("sa-"),
					OnChange:   func(string) { changes++ },
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		resetBtn := h.MustAccessByRole(ui.RoleButton, "Reset to auto")
		pt := resetBtn.Bounds.Center()
		disabled.Set(true)
		h.SettleFrames(2)
		h.ClickAt(pt)
		if !disabled.Peek() || value.Peek() != "custom-branch" || changes != 0 {
			t.Fatalf("ancestor disable allowed reset: disabled=%v value=%q changes=%d", disabled.Peek(), value.Peek(), changes)
		}

		disabled.Set(false)
		h.SettleFrames(2)
		if err := h.Click("Reset to auto"); err != nil {
			t.Fatal(err)
		}
		if value.Peek() != "" || changes != 1 {
			t.Fatalf("enabled reset failed: value=%q changes=%d", value.Peek(), changes)
		}
	})

	t.Run("external host write supersedes active edit before submit and cancel", func(t *testing.T) {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
			name := "Enter"
			if key == ui.KeyEscape {
				name = "Escape"
			}
			t.Run(name, func(t *testing.T) {
				value := ui.NewSignal("initial")
				var submits []string
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						numberinput.AutoValue(value, numberinput.AutoValueOptions{
							Label:     prop.Str("Branch"),
							AutoValue: prop.Str("auto-branch"),
							SeedText:  prop.Str("sa-"),
							OnSubmit:  func(v string) { submits = append(submits, v) },
						})
					})
				}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if err := h.Click("Branch"); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				h.Type("-draft")
				value.Set("host-override")
				h.Key(0, key)
				if value.Peek() != "host-override" || len(submits) != 0 {
					t.Fatalf("superseded %s clobbered host: value=%q submits=%v", name, value.Peek(), submits)
				}
			})
		}
	})
}

func TestNumberInputLiveSiblingDisableBlocksStepAndSubmit(t *testing.T) {
	t.Run("ancestor disable blocks stepper click and re-enable restores it", func(t *testing.T) {
		value := ui.NewSignal("5")
		disabled := ui.NewSignal(false)
		var changes []string
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(280)).Disabled(disabled)
			parent.Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label:    prop.Str("Quantity"),
					Min:      "0",
					Max:      "20",
					Step:     "1",
					OnChange: func(v string) { changes = append(changes, v) },
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		inc := h.MustAccessByRole(ui.RoleButton, "Increase")
		disabled.Set(true)
		h.SettleFrames(2)
		h.ClickAt(inc.Bounds.Center())
		if !disabled.Peek() || value.Peek() != "5" || len(changes) != 0 {
			t.Fatalf("ancestor disable allowed Increase: disabled=%v value=%q changes=%v", disabled.Peek(), value.Peek(), changes)
		}

		disabled.Set(false)
		h.SettleFrames(2)
		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if value.Peek() != "6" || !slices.Equal(changes, []string{"6"}) {
			t.Fatalf("re-enabled Increase failed: value=%q changes=%v", value.Peek(), changes)
		}
	})

	t.Run("same-turn ancestor disable blocks editor submit", func(t *testing.T) {
		value := ui.NewSignal("5")
		armDisable := false
		disabled := ui.NewSignal(false)
		var changes []string
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(280)).Disabled(disabled)
			parent.ObserveInput(func(ev ui.InputEvent) {
				if armDisable && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter {
					armDisable = false
					disabled.Set(true)
				}
			})
			parent.Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label:    prop.Str("Quantity"),
					Min:      "0",
					Max:      "20",
					Step:     "1",
					OnChange: func(v string) { changes = append(changes, v) },
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
		h.ClickAt(field.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("12")
		armDisable = true
		h.Key(0, ui.KeyEnter)
		if !disabled.Peek() || value.Peek() != "5" || len(changes) != 0 {
			t.Fatalf("same-turn disable allowed submit: disabled=%v value=%q changes=%v", disabled.Peek(), value.Peek(), changes)
		}
	})
}

func TestNumericInputsHandle4096DigitCarryRemount1025ScaleAndLeadingZeros(t *testing.T) {
	nines4096 := strings.Repeat("9", 4096)
	carry4097 := "1" + strings.Repeat("0", 4096)
	carry4097Plus1 := "1" + strings.Repeat("0", 4095) + "1"
	step1025 := "0." + strings.Repeat("0", 1024) + "1"
	step1025x2 := "0." + strings.Repeat("0", 1024) + "2"
	longLeadingZeros := strings.Repeat("0", 5000) + "5"

	for _, kind := range []string{"DecimalInput", "NumberInput"} {
		t.Run(kind+"/4096-to-4097-carry-and-remount", func(t *testing.T) {
			value := ui.NewSignal(nines4096)
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
					ui.Show(mounted, func() {
						if kind == "DecimalInput" {
							numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Huge"), Step: "1"})
						} else {
							numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str("Huge"), Step: "1"})
						}
					})
				})
			}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if err := h.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != carry4097 {
				t.Fatalf("%s 4096->4097 carry failed: got len=%d", kind, len(value.Peek()))
			}

			mounted.Set(false)
			h.Frame()
			mounted.Set(true)
			h.Frame()
			field, ok := h.AccessByRole(ui.RoleTextField, "Huge")
			if !ok || field.Invalid || field.Value != carry4097 {
				t.Fatalf("%s remounted 4097-digit value invalid=%v ok=%v len=%d", kind, field.Invalid, ok, len(field.Value))
			}
			if err := h.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != carry4097Plus1 {
				t.Fatalf("%s second step after remount failed: len=%d tail=%q", kind, len(value.Peek()), value.Peek()[len(value.Peek())-4:])
			}
		})

		t.Run(kind+"/1025-digit-step-and-long-leading-zeros", func(t *testing.T) {
			fineVal := ui.NewSignal(step1025)
			leadVal := ui.NewSignal(longLeadingZeros)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(12), s.Gap(8)).Children(func() {
					if kind == "DecimalInput" {
						numberinput.DecimalInput(fineVal, numberinput.DecimalInputOptions{Label: prop.Str("Fine"), Step: step1025})
						numberinput.DecimalInput(leadVal, numberinput.DecimalInputOptions{Label: prop.Str("Lead"), Step: "1"})
					} else {
						numberinput.NumberInput(fineVal, numberinput.NumberOptions{Label: prop.Str("Fine"), Step: step1025})
						numberinput.NumberInput(leadVal, numberinput.NumberOptions{Label: prop.Str("Lead"), Step: "1"})
					}
				})
			}, testkit.WithSize(340, 180), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			fineField, ok := h.AccessByRole(ui.RoleTextField, "Fine")
			if !ok || fineField.Invalid {
				t.Fatalf("%s 1025-digit field invalid=%v ok=%v", kind, fineField.Invalid, ok)
			}
			leadField, ok := h.AccessByRole(ui.RoleTextField, "Lead")
			if !ok || leadField.Invalid || leadField.Value != "5" {
				t.Fatalf("%s leading-zero field invalid=%v value=%q", kind, leadField.Invalid, leadField.Value)
			}

			h.ClickAt(fineField.Bounds.Center())
			h.Key(0, ui.KeyUp)
			if fineVal.Peek() != step1025x2 {
				t.Fatalf("%s 1025-digit Up step failed: len=%d tail=%q", kind, len(fineVal.Peek()), fineVal.Peek()[len(fineVal.Peek())-4:])
			}
			h.ClickAt(leadField.Bounds.Center())
			h.Key(0, ui.KeyUp)
			if leadVal.Peek() != "6" {
				t.Fatalf("%s leading-zero Up step = %q, want 6", kind, leadVal.Peek())
			}
		})
	}
}

func TestReentrantDisableDuringOnChangeStopsSecondWriteAndAutoSubmit(t *testing.T) {
	t.Run("NumberInput edit Up stops before second write when first OnChange disables parent", func(t *testing.T) {
		value := ui.NewSignal("10")
		disabled := ui.NewSignal(false)
		var changes []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Disabled(disabled).Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label: prop.Str("Quantity"),
					Step:  "1",
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled.Set(true)
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
		h.ClickAt(field.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("15")
		h.Key(0, ui.KeyUp)
		if value.Peek() != "15" || !slices.Equal(changes, []string{"15"}) {
			t.Fatalf("re-entrant disable in first OnChange still stepped: value=%q changes=%v", value.Peek(), changes)
		}
	})

	t.Run("NumberInput display Up stops when first OnChange disables parent", func(t *testing.T) {
		value := ui.NewSignal("10")
		disabled := ui.NewSignal(false)
		var changes []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Disabled(disabled).Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label: prop.Str("Quantity"),
					Step:  "1",
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled.Set(true)
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyUp)
		h.Key(0, ui.KeyUp)
		if value.Peek() != "11" || !slices.Equal(changes, []string{"11"}) {
			t.Fatalf("display step continued after parent disabled: value=%q changes=%v", value.Peek(), changes)
		}
	})

	t.Run("AutoValue OnChange disabling parent blocks OnSubmit", func(t *testing.T) {
		value := ui.NewSignal("")
		disabled := ui.NewSignal(false)
		var changes, submits []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Disabled(disabled).Children(func() {
				numberinput.AutoValue(value, numberinput.AutoValueOptions{
					Label:     prop.Str("Branch"),
					AutoValue: prop.Str("sa-auto"),
					SeedText:  prop.Str("sa-"),
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled.Set(true)
					},
					OnSubmit: func(v string) {
						submits = append(submits, v)
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Branch"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		h.Type("disable-me")
		h.Key(0, ui.KeyEnter)
		if !slices.Equal(changes, []string{"sa-disable-me"}) || len(submits) != 0 {
			t.Fatalf("AutoValue fired OnSubmit after OnChange disabled parent: changes=%v submits=%v", changes, submits)
		}
	})

	t.Run("AutoValue OnChange mutating host suppresses stale OnSubmit", func(t *testing.T) {
		value := ui.NewSignal("")
		var changes, submits []string
		h := testkit.New(t, func() {
			numberinput.AutoValue(value, numberinput.AutoValueOptions{
				Label:     prop.Str("Branch"),
				AutoValue: prop.Str("sa-auto"),
				SeedText:  prop.Str("sa-"),
				OnChange: func(v string) {
					changes = append(changes, v)
					if v == "sa-submitted" {
						value.Set("overridden")
					}
				},
				OnSubmit: func(v string) {
					submits = append(submits, v)
				},
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Branch"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		h.Type("submitted")
		h.Key(0, ui.KeyEnter)
		if !slices.Equal(changes, []string{"sa-submitted"}) || value.Peek() != "overridden" || len(submits) != 0 {
			t.Fatalf("AutoValue fired OnSubmit despite OnChange overriding host: changes=%v value=%q submits=%v", changes, value.Peek(), submits)
		}
	})
}

func TestDecimalInputEqualValueHostSwapAndSameFrameDisable(t *testing.T) {
	t.Run("equal-value host swap clears invalid draft, error, and undo history", func(t *testing.T) {
		valA, valB := ui.NewSignal("1"), ui.NewSignal("1")
		active := ui.NewSignal(valA)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
					numberinput.DecimalInput(sig, numberinput.DecimalInputOptions{
						Label: prop.Str("Amount"),
						Min:   "0",
						Max:   "10",
						Step:  "1",
					})
				})
			})
		}, testkit.WithSize(340, 140))
		h.SetLocale("en")

		ed := h.MustAccessByRole(ui.RoleTextField, "Amount")
		h.ClickAt(ed.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("abc")
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if !ed.Invalid || ed.Value != "abc" {
			t.Fatalf("expected invalid draft on A: %+v", ed)
		}

		active.Set(valB)
		h.Frame()
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Invalid || ed.Value != "1" || h.HasText("Enter a number") {
			t.Fatalf("host B inherited A's invalid draft or error: %+v", ed)
		}

		h.ClickAt(ed.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyZ)
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "1" || valA.Peek() != "1" || valB.Peek() != "1" {
			t.Fatalf("Ctrl+Z leaked A's undo onto B: ed=%q A=%q B=%q", ed.Value, valA.Peek(), valB.Peek())
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("4")
		if valB.Peek() != "4" || valA.Peek() != "1" {
			t.Fatalf("editing B affected A: A=%q B=%q", valA.Peek(), valB.Peek())
		}
	})

	t.Run("ancestor disable blocks DecimalInput step buttons and arrow keys", func(t *testing.T) {
		for _, mode := range []string{"button-increase", "button-decrease", "key-up", "key-down"} {
			t.Run(mode, func(t *testing.T) {
				value := ui.NewSignal("5")
				disabled := ui.NewSignal(false)
				changes := 0
				h := testkit.New(t, func() {
					parent := ui.Column().Style(s.Width(280)).Disabled(disabled)
					parent.Children(func() {
						numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
							Label: prop.Str("Amount"),
							Min:   "0",
							Max:   "10",
							Step:  "1",
						}).OnChange(func() { changes++ })
					})
				}, testkit.WithSize(340, 140))
				h.SetLocale("en")

				if strings.HasPrefix(mode, "key-") {
					ed := h.MustAccessByRole(ui.RoleTextField, "Amount")
					h.ClickAt(ed.Bounds.Center())
				}
				incPt := h.MustAccessByRole(ui.RoleButton, "Increase").Bounds.Center()
				decPt := h.MustAccessByRole(ui.RoleButton, "Decrease").Bounds.Center()
				disabled.Set(true)
				h.SettleFrames(2)
				switch mode {
				case "button-increase":
					h.ClickAt(incPt)
				case "button-decrease":
					h.ClickAt(decPt)
				case "key-up":
					h.Key(0, ui.KeyUp)
				case "key-down":
					h.Key(0, ui.KeyDown)
				}
				if !disabled.Peek() || value.Peek() != "5" || changes != 0 {
					t.Fatalf("%s mutated after ancestor disable: disabled=%v value=%q changes=%d", mode, disabled.Peek(), value.Peek(), changes)
				}
			})
		}
	})
}
