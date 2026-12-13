package input_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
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
				input.AutoValue(value, input.AutoValueOptions{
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
						input.AutoValue(value, input.AutoValueOptions{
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
				input.NumberInput(value, input.NumberOptions{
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
				input.NumberInput(value, input.NumberOptions{
					Label:    prop.Str("Quantity"),
					Min:      "0",
					Max:      "20",
					Step:     "1",
					OnChange: func(v string) { changes = append(changes, v) },
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field, _ := h.AccessByRole(ui.RoleTextField, "Quantity")
		h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("12")
		armDisable = true
		h.Key(0, ui.KeyEnter)
		if !disabled.Peek() || value.Peek() != "5" || len(changes) != 0 {
			t.Fatalf("same-turn disable allowed submit: disabled=%v value=%q changes=%v", disabled.Peek(), value.Peek(), changes)
		}
	})
}

func TestCodeInputAncestorDisabledBlocksKeysAndPaste(t *testing.T) {
	state := input.NewCodeInput(4)
	state.SetCells([]string{"1", "2", "", "4"})
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			input.CodeInput(state, input.CodeInputOptions{Label: prop.Str("Code"), Uppercase: true})
		})
	}, testkit.WithSize(280, 100))
	h.SetLocale("en")

	if err := h.Click("Code, digit 3"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	h.SetClipboard("9876")
	h.Command("paste")
	h.Type("7")
	if !slices.Equal(state.Cells(), []string{"1", "2", "", "4"}) {
		t.Fatalf("ancestor-disabled CodeInput mutated cells: %q", state.Cells())
	}
}

func TestSearchAndPasswordRevealLiveDisabledGuards(t *testing.T) {
	t.Run("ancestor disabled blocks SearchInput clear button and Escape", func(t *testing.T) {
		query := ui.NewSignal("active")
		disabled := ui.NewSignal(false)
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260)).Disabled(disabled).Children(func() {
				input.SearchInput(query, input.SearchOptions{
					Label:   prop.Str("Search"),
					OnClear: func() { clears++ },
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Search"); err != nil {
			t.Fatal(err)
		}
		disabled.Set(true)
		// Frame 1 paints the disabled snapshot and posts the reactive Show update
		// without mutating sibling subtrees inside Draw; Escape is blocked immediately.
		h.Frame()
		h.Key(0, ui.KeyEscape)
		if query.Peek() != "active" || clears != 0 {
			t.Fatalf("ancestor-disabled Escape cleared query: query=%q clears=%d", query.Peek(), clears)
		}
		// Frame 2 applies the posted disabled snapshot and settles cleanly.
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("clear button should stay hidden when ancestor is disabled")
		}
	})

	t.Run("ancestor disable blocks password reveal click and re-enable restores it", func(t *testing.T) {
		secret := ui.NewSignal("local-secret")
		reveal := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(260)).Disabled(disabled)
			parent.Children(func() {
				input.PasswordInput(secret, input.Options{
					Label:  prop.Str("Password"),
					Reveal: reveal,
				})
			})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		revBtn := h.MustAccessByRole(ui.RoleButton, "Show password")
		disabled.Set(true)
		h.SettleFrames(2)
		h.ClickAt(revBtn.Bounds.Center())
		if !disabled.Peek() || reveal.Peek() {
			t.Fatalf("ancestor disable allowed reveal toggle: disabled=%v reveal=%v", disabled.Peek(), reveal.Peek())
		}
		disabled.Set(false)
		h.SettleFrames(2)
		if err := h.Click("Show password"); err != nil {
			t.Fatal(err)
		}
		if !reveal.Peek() {
			t.Fatal("re-enabled reveal toggle failed")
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
							input.DecimalInput(value, input.DecimalInputOptions{Label: prop.Str("Huge"), Step: "1"})
						} else {
							input.NumberInput(value, input.NumberOptions{Label: prop.Str("Huge"), Step: "1"})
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
						input.DecimalInput(fineVal, input.DecimalInputOptions{Label: prop.Str("Fine"), Step: step1025})
						input.DecimalInput(leadVal, input.DecimalInputOptions{Label: prop.Str("Lead"), Step: "1"})
					} else {
						input.NumberInput(fineVal, input.NumberOptions{Label: prop.Str("Fine"), Step: step1025})
						input.NumberInput(leadVal, input.NumberOptions{Label: prop.Str("Lead"), Step: "1"})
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

			h.ClickAt(ui.Point{X: fineField.Bounds.X + 10, Y: fineField.Bounds.Y + fineField.Bounds.H/2})
			h.Key(0, ui.KeyUp)
			if fineVal.Peek() != step1025x2 {
				t.Fatalf("%s 1025-digit Up step failed: len=%d tail=%q", kind, len(fineVal.Peek()), fineVal.Peek()[len(fineVal.Peek())-4:])
			}
			h.ClickAt(ui.Point{X: leadField.Bounds.X + 10, Y: leadField.Bounds.Y + leadField.Bounds.H/2})
			h.Key(0, ui.KeyUp)
			if leadVal.Peek() != "6" {
				t.Fatalf("%s leading-zero Up step = %q, want 6", kind, leadVal.Peek())
			}
		})
	}
}

func TestCodeInputPasteExpansionAndInstanceIsolation(t *testing.T) {
	t.Run("6-char paste into 4-slot cell 2 distributes across 6 slots after expansion", func(t *testing.T) {
		state := input.NewCodeInput(4)
		h := testkit.New(t, func() {
			input.CodeInput(state, input.CodeInputOptions{Label: prop.Str("Code")})
		}, testkit.WithSize(360, 100))
		h.SetLocale("en")

		if err := h.Click("Code, digit 2"); err != nil {
			t.Fatal(err)
		}
		h.SetClipboard("123456")
		state.Resize(6)
		h.Frame()
		h.Command("paste")
		if got := state.Value(); got != "123456" {
			t.Fatalf("expanded slot paste = %q, want 123456 (cells=%q)", got, state.Cells())
		}
	})

	t.Run("same-position DynamicOn switch A->B->A isolates paste per owner", func(t *testing.T) {
		stateA := input.NewCodeInput(4)
		stateB := input.NewCodeInput(4)
		stateA.SetCells([]string{"1", "1", "1", "1"})
		stateB.SetCells([]string{"2", "2", "2", "2"})
		active := ui.NewSignal(stateA)
		h := testkit.New(t, func() {
			ui.DynamicOn(active.Get, func(st *input.CodeInputState) {
				input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("Code")})
			})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		if err := h.Click("Code, digit 1"); err != nil {
			t.Fatal(err)
		}
		h.SetClipboard("9876")
		active.Set(stateB)
		h.Frame()
		// DynamicOn focuses the freshly mounted stateB; paste targets B and never touches A.
		h.Command("paste")
		if stateB.Value() != "9876" || stateA.Value() != "1111" {
			t.Fatalf("DynamicOn paste crossed owners: A=%q B=%q", stateA.Value(), stateB.Value())
		}
		active.Set(stateA)
		h.Frame()
		if stateA.Value() != "1111" {
			t.Fatalf("stateA mutated after A->B->A: %q", stateA.Value())
		}
	})

	t.Run("unmount/remount A->B->A does not replay stale paste on A", func(t *testing.T) {
		stateA := input.NewCodeInput(4)
		stateB := input.NewCodeInput(4)
		stateA.SetCells([]string{"1", "1", "1", "1"})
		stateB.SetCells([]string{"2", "2", "2", "2"})
		showA := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(showA, func() {
				input.CodeInput(stateA, input.CodeInputOptions{Label: prop.Str("Code A")})
			}, func() {
				input.CodeInput(stateB, input.CodeInputOptions{Label: prop.Str("Code B")})
			})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		if err := h.Click("Code A, digit 1"); err != nil {
			t.Fatal(err)
		}
		h.SetClipboard("9876")
		showA.Set(false)
		h.Frame()
		h.Command("paste")
		if stateB.Value() != "2222" || stateA.Value() != "1111" {
			t.Fatalf("unmounted paste mutated states: A=%q B=%q", stateA.Value(), stateB.Value())
		}
		showA.Set(true)
		h.Frame()
		if stateA.Value() != "1111" {
			t.Fatalf("remounted A replayed stale paste: A=%q", stateA.Value())
		}
	})
}

func TestReentrantDisableDuringOnChangeStopsSecondWriteAndAutoSubmit(t *testing.T) {
	t.Run("NumberInput edit Up stops before second write when first OnChange disables parent", func(t *testing.T) {
		value := ui.NewSignal("10")
		disabled := ui.NewSignal(false)
		var changes []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Disabled(disabled).Children(func() {
				input.NumberInput(value, input.NumberOptions{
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

		field, _ := h.AccessByRole(ui.RoleTextField, "Quantity")
		h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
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
				input.NumberInput(value, input.NumberOptions{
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
				input.AutoValue(value, input.AutoValueOptions{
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
			input.AutoValue(value, input.AutoValueOptions{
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
					input.DecimalInput(sig, input.DecimalInputOptions{
						Label: prop.Str("Amount"),
						Min:   "0",
						Max:   "10",
						Step:  "1",
					})
				})
			})
		}, testkit.WithSize(340, 140))
		h.SetLocale("en")

		ed, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("missing Amount editor")
		}
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + ed.Bounds.H/2})
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("abc")
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if !ed.Invalid || ed.Value != "abc" {
			t.Fatalf("expected invalid draft on A: %+v", ed)
		}

		// Swap to B which has the exact same initial string "1".
		active.Set(valB)
		h.Frame()
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Invalid || ed.Value != "1" || h.HasText("Enter a number") {
			t.Fatalf("host B inherited A's invalid draft or error: %+v", ed)
		}

		// Undo on B must not recall A's draft; editing B must not touch A.
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + ed.Bounds.H/2})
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
						input.DecimalInput(value, input.DecimalInputOptions{
							Label: prop.Str("Amount"),
							Min:   "0",
							Max:   "10",
							Step:  "1",
						}).OnChange(func() { changes++ })
					})
				}, testkit.WithSize(340, 140))
				h.SetLocale("en")

				if strings.HasPrefix(mode, "key-") {
					ed, _ := h.AccessByRole(ui.RoleTextField, "Amount")
					h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + ed.Bounds.H/2})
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

func TestActionSearchPasswordOwnerSwapIsolation(t *testing.T) {
	t.Run("ActionInput button press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			name := "A-to-B"
			if bounceBack {
				name = "A-to-B-to-A"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
				active := ui.NewSignal(a)
				var submitted []string
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300)).Children(func() {
						ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
							input.ActionInput(sig, input.ActionInputOptions{
								Input:    input.Options{Label: prop.Str("Query")},
								Action:   prop.Str("Find"),
								OnSubmit: func(v string) { submitted = append(submitted, v) },
							})
						})
					})
				}, testkit.WithSize(340, 100))
				h.SetLocale("en")

				btn, ok := h.AccessByRole(ui.RoleButton, "Find")
				if !ok {
					t.Fatal("missing Find button")
				}
				pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				h.Press(pt, 0)
				active.Set(b)
				h.Frame()
				if bounceBack {
					active.Set(a)
					h.Frame()
				}
				h.Release(pt)
				if len(submitted) != 0 {
					t.Fatalf("stale button press survived %s swap: submitted=%q", name, submitted)
				}
				if err := h.Click("Find"); err != nil {
					t.Fatal(err)
				}
				want := "beta"
				if bounceBack {
					want = "alpha"
				}
				if !slices.Equal(submitted, []string{want}) {
					t.Fatalf("fresh click after %s = %q, want [%q]", name, submitted, want)
				}
			})
		}
	})

	t.Run("ActionInput Enter targets new owner after DynamicOn remount", func(t *testing.T) {
		for _, readOnly := range []bool{false, true} {
			name := "editable"
			if readOnly {
				name = "readonly"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
				active := ui.NewSignal(a)
				var submitted []string
				h := testkit.New(t, func() {
					ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
						input.ActionInput(sig, input.ActionInputOptions{
							Input:    input.Options{Label: prop.Str("Query"), ReadOnly: prop.Flag(readOnly)},
							Action:   prop.Str("Find"),
							OnSubmit: func(v string) { submitted = append(submitted, v) },
						})
					})
				}, testkit.WithSize(340, 100))
				h.SetLocale("en")
				if err := h.Click("Query"); err != nil {
					t.Fatal(err)
				}
				// DynamicOn remounts B cleanly and keeps focus in place; Enter submits B, never A.
				active.Set(b)
				h.Frame()
				h.Key(0, ui.KeyEnter)
				if !slices.Equal(submitted, []string{"beta"}) {
					t.Fatalf("Enter (%s) after remount = %q, want [beta]", name, submitted)
				}
			})
		}
	})

	t.Run("SearchInput clear button press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			name := "A-to-B"
			if bounceBack {
				name = "A-to-B-to-A"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("first"), ui.NewSignal("second")
				active := ui.NewSignal(a)
				clears := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
							input.SearchInput(sig, input.SearchOptions{
								Label:   prop.Str("Search"),
								OnClear: func() { clears++ },
							})
						})
					})
				}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				btn, ok := h.AccessByRole(ui.RoleButton, "Clear search")
				if !ok {
					t.Fatal("missing Clear search button")
				}
				pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				h.Press(pt, 0)
				active.Set(b)
				h.Frame()
				if bounceBack {
					active.Set(a)
					h.Frame()
				}
				h.Release(pt)
				if a.Peek() != "first" || b.Peek() != "second" || clears != 0 {
					t.Fatalf("stale clear press survived %s swap: a=%q b=%q clears=%d", name, a.Peek(), b.Peek(), clears)
				}
			})
		}
	})

	t.Run("PasswordInput and FloatInput reveal press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, isFloat := range []bool{false, true} {
			for _, bounceBack := range []bool{false, true} {
				label := "Password"
				if isFloat {
					label = "FloatPassword"
				}
				swapName := "A-to-B"
				if bounceBack {
					swapName = "A-to-B-to-A"
				}
				t.Run(label+"/"+swapName, func(t *testing.T) {
					type pair struct {
						val *ui.Signal[string]
						rev *ui.Signal[bool]
					}
					valA, valB := ui.NewSignal("secret-a"), ui.NewSignal("secret-b")
					revA, revB := ui.NewSignal(false), ui.NewSignal(false)
					active := ui.NewSignal(pair{val: valA, rev: revA})
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(280)).Children(func() {
							ui.DynamicOn(active.Get, func(p pair) {
								if isFloat {
									input.FloatInput(p.val, input.FloatOptions{
										Label:    prop.Str(label),
										Password: true,
										Reveal:   p.rev,
									})
								} else {
									input.PasswordInput(p.val, input.Options{
										Label:  prop.Str(label),
										Reveal: p.rev,
									})
								}
							})
						})
					}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
					h.SetLocale("en")

					btn, ok := h.AccessByRole(ui.RoleButton, "Show password")
					if !ok {
						t.Fatal("missing Show password button")
					}
					pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
					h.Press(pt, 0)
					active.Set(pair{val: valB, rev: revB})
					h.Frame()
					if bounceBack {
						active.Set(pair{val: valA, rev: revA})
						h.Frame()
					}
					h.Release(pt)
					if revA.Peek() || revB.Peek() {
						t.Fatalf("stale reveal press survived %s/%s swap: revA=%v revB=%v", label, swapName, revA.Peek(), revB.Peek())
					}
				})
			}
		}
	})
}
