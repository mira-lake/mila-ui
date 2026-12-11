package input_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAutoValueLiveSiblingDisableAndHostSupersede(t *testing.T) {
	t.Run("sibling disable blocks reset click before callback runs", func(t *testing.T) {
		value := "custom-branch"
		armDisable := false
		disabled := false
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parent.Children(func() {
				gate := ui.Box(c.Key("gate"))
				if armDisable {
					gate.SetChanged().OnChange(func() {
						armDisable, disabled = false, true
						parent.Disabled(true)
					})
				}
				c.Key("branch")
				input.AutoValue(c, &value, input.AutoValueOptions{
					Label:        "Branch",
					AutoValue:    "auto-branch",
					BadgeLabel:   "Auto",
					SeedText:     "sa-",
					ReduceMotion: true,
					OnChange:     func(string) { changes++ },
				})
			})
		}, 340, 120)
		tt.SetLocale("en")

		armDisable = true
		if err := tt.Click("Reset to auto"); err != nil {
			t.Fatal(err)
		}
		if !disabled || value != "custom-branch" || changes != 0 {
			t.Fatalf("sibling disable allowed reset: disabled=%v value=%q changes=%d", disabled, value, changes)
		}

		disabled = false
		tt.Frame()
		if err := tt.Click("Reset to auto"); err != nil {
			t.Fatal(err)
		}
		if value != "" || changes != 1 {
			t.Fatalf("enabled reset failed: value=%q changes=%d", value, changes)
		}
	})

	t.Run("external host write supersedes active edit before submit and cancel", func(t *testing.T) {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
			name := "Enter"
			if key == ui.KeyEscape {
				name = "Escape"
			}
			t.Run(name, func(t *testing.T) {
				value := "initial"
				var submits []string
				var afterBuild func()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Width(280).Children(func() {
						c.Key("branch")
						input.AutoValue(c, &value, input.AutoValueOptions{
							Label:        "Branch",
							AutoValue:    "auto-branch",
							SeedText:     "sa-",
							ReduceMotion: true,
							OnSubmit:     func(v string) { submits = append(submits, v) },
						})
					})
					if fn := afterBuild; fn != nil {
						afterBuild = nil
						fn()
					}
				}, 340, 120)
				tt.SetLocale("en")

				if err := tt.Click("Branch"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				tt.Type("-draft")
				afterBuild = func() { value = "host-override" }
				tt.Key(0, key)
				if value != "host-override" || len(submits) != 0 {
					t.Fatalf("superseded %s clobbered host: value=%q submits=%v", name, value, submits)
				}
			})
		}
	})
}

func TestNumberInputLiveSiblingDisableBlocksStepAndSubmit(t *testing.T) {
	t.Run("sibling disable blocks stepper click", func(t *testing.T) {
		value := "5"
		armDisable := false
		disabled := false
		var changes []string
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parent.Children(func() {
				gate := ui.Box(c.Key("gate"))
				if armDisable {
					gate.SetChanged().OnChange(func() {
						armDisable, disabled = false, true
						parent.Disabled(true)
					})
				}
				c.Key("qty")
				input.NumberInput(c, &value, input.NumberOptions{
					Label:        "Quantity",
					Min:          "0",
					Max:          "20",
					Step:         "1",
					ReduceMotion: true,
					OnChange:     func(v string) { changes = append(changes, v) },
				})
			})
		}, 340, 120)
		tt.SetLocale("en")

		armDisable = true
		if err := tt.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if !disabled || value != "5" || len(changes) != 0 {
			t.Fatalf("sibling disable allowed Increase: disabled=%v value=%q changes=%v", disabled, value, changes)
		}

		disabled = false
		tt.Frame()
		if err := tt.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if value != "6" || !slices.Equal(changes, []string{"6"}) {
			t.Fatalf("re-enabled Increase failed: value=%q changes=%v", value, changes)
		}
	})

	t.Run("sibling disable blocks editor submit", func(t *testing.T) {
		value := "5"
		armDisable := false
		disabled := false
		var changes []string
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parent.Children(func() {
				gate := ui.Box(c.Key("gate"))
				if armDisable {
					gate.SetChanged().OnChange(func() {
						armDisable, disabled = false, true
						parent.Disabled(true)
					})
				}
				c.Key("qty")
				input.NumberInput(c, &value, input.NumberOptions{
					Label:        "Quantity",
					Min:          "0",
					Max:          "20",
					Step:         "1",
					ReduceMotion: true,
					OnChange:     func(v string) { changes = append(changes, v) },
				})
			})
		}, 340, 120)
		tt.SetLocale("en")

		field, _ := tt.AccessByRole(ui.RoleTextField, "Quantity")
		tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("12")
		armDisable = true
		tt.Key(0, ui.KeyEnter)
		if !disabled || value != "5" || len(changes) != 0 {
			t.Fatalf("sibling disable allowed submit: disabled=%v value=%q changes=%v", disabled, value, changes)
		}
	})
}

func TestCodeInputAncestorDisabledBlocksKeysAndPaste(t *testing.T) {
	state := input.NewCodeInput(4)
	copy(state.Cells, []string{"1", "2", "", "4"})
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true})
		})
	}, 280, 100)
	tt.SetLocale("en")

	if err := tt.Click("Code, digit 3"); err != nil {
		t.Fatal(err)
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.SetClipboard("9876")
	tt.Command("paste")
	tt.Type("7")
	if !slices.Equal(state.Cells, []string{"1", "2", "", "4"}) {
		t.Fatalf("ancestor-disabled CodeInput mutated cells: %q", state.Cells)
	}
}

func TestSearchAndPasswordRevealLiveDisabledGuards(t *testing.T) {
	t.Run("ancestor disabled blocks SearchInput clear button and Escape", func(t *testing.T) {
		query := "active"
		disabled := false
		clears := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(260).Disabled(disabled).Children(func() {
				c.Key("search")
				input.SearchInput(c, &query, input.SearchOptions{
					Label:        "Search",
					ReduceMotion: true,
					OnClear:      func() { clears++ },
				})
			})
		}, 320, 100)
		tt.SetLocale("en")

		if err := tt.Click("Search"); err != nil {
			t.Fatal(err)
		}
		disabled = true
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("clear button should stay hidden when ancestor is disabled")
		}
		tt.Key(0, ui.KeyEscape)
		if query != "active" || clears != 0 {
			t.Fatalf("ancestor-disabled Escape cleared query: query=%q clears=%d", query, clears)
		}
	})

	t.Run("sibling disable blocks password reveal click", func(t *testing.T) {
		secret := "local-secret"
		reveal := false
		armDisable := false
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			parent := ui.Column(c).Width(260).Disabled(disabled)
			parent.Children(func() {
				gate := ui.Box(c.Key("gate"))
				if armDisable {
					gate.SetChanged().OnChange(func() {
						armDisable, disabled = false, true
						parent.Disabled(true)
					})
				}
				c.Key("pw")
				input.PasswordInput(c, &secret, input.Options{
					Label:  "Password",
					Reveal: &reveal,
				})
			})
		}, 320, 100)
		tt.SetLocale("en")

		armDisable = true
		if err := tt.Click("Show password"); err != nil {
			t.Fatal(err)
		}
		if !disabled || reveal {
			t.Fatalf("sibling disable allowed reveal toggle: disabled=%v reveal=%v", disabled, reveal)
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
			value := nines4096
			mounted := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(300).Padding(12).Children(func() {
					if !mounted {
						return
					}
					c.Key("huge-num")
					if kind == "DecimalInput" {
						input.DecimalInput(c, &value, input.DecimalInputOptions{Label: "Huge", Step: "1"})
					} else {
						input.NumberInput(c, &value, input.NumberOptions{Label: "Huge", Step: "1", ReduceMotion: true})
					}
				})
			}, 340, 120)
			tt.SetLocale("en")

			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value != carry4097 {
				t.Fatalf("%s 4096->4097 carry failed: got len=%d", kind, len(value))
			}

			// Unmount and remount with the 4097-digit value; it must remain valid and steppable.
			mounted = false
			tt.Frame()
			mounted = true
			tt.Frame()
			field, ok := tt.AccessByRole(ui.RoleTextField, "Huge")
			if !ok || field.Invalid || field.Value != carry4097 {
				t.Fatalf("%s remounted 4097-digit value invalid=%v ok=%v len=%d", kind, field.Invalid, ok, len(field.Value))
			}
			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value != carry4097Plus1 {
				t.Fatalf("%s second step after remount failed: len=%d tail=%q", kind, len(value), value[len(value)-4:])
			}
		})

		t.Run(kind+"/1025-digit-step-and-long-leading-zeros", func(t *testing.T) {
			fineVal := step1025
			leadVal := longLeadingZeros
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(300).Padding(12).Gap(8).Children(func() {
					c.Key("fine")
					if kind == "DecimalInput" {
						input.DecimalInput(c, &fineVal, input.DecimalInputOptions{Label: "Fine", Step: step1025})
					} else {
						input.NumberInput(c, &fineVal, input.NumberOptions{Label: "Fine", Step: step1025, ReduceMotion: true})
					}
					c.Key("lead")
					if kind == "DecimalInput" {
						input.DecimalInput(c, &leadVal, input.DecimalInputOptions{Label: "Lead", Step: "1"})
					} else {
						input.NumberInput(c, &leadVal, input.NumberOptions{Label: "Lead", Step: "1", ReduceMotion: true})
					}
				})
			}, 340, 180)
			tt.SetLocale("en")

			fineField, ok := tt.AccessByRole(ui.RoleTextField, "Fine")
			if !ok || fineField.Invalid {
				t.Fatalf("%s 1025-digit field invalid=%v ok=%v", kind, fineField.Invalid, ok)
			}
			leadField, ok := tt.AccessByRole(ui.RoleTextField, "Lead")
			if !ok || leadField.Invalid || leadField.Value != "5" {
				t.Fatalf("%s leading-zero field invalid=%v value=%q", kind, leadField.Invalid, leadField.Value)
			}

			// Step both fields via their keyboard Up shortcut.
			tt.ClickAt(fineField.Bounds.X+10, fineField.Bounds.Y+fineField.Bounds.H/2)
			tt.Key(0, ui.KeyUp)
			if fineVal != step1025x2 {
				t.Fatalf("%s 1025-digit Up step failed: len=%d tail=%q", kind, len(fineVal), fineVal[len(fineVal)-4:])
			}
			tt.ClickAt(leadField.Bounds.X+10, leadField.Bounds.Y+leadField.Bounds.H/2)
			tt.Key(0, ui.KeyUp)
			if leadVal != "6" {
				t.Fatalf("%s leading-zero Up step = %q, want 6", kind, leadVal)
			}
		})
	}
}

func TestCodeInputPasteExpansionAndInstanceIsolation(t *testing.T) {
	t.Run("6-char paste into 4-slot cell 2 distributes across 6 slots after expansion", func(t *testing.T) {
		state := input.NewCodeInput(4)
		tt := ui.NewTester(func(c *ui.Context) {
			c.Key("otp")
			input.CodeInput(c, state, input.CodeInputOptions{Label: "Code"})
		}, 360, 100)
		tt.SetLocale("en")

		if err := tt.Click("Code, digit 2"); err != nil {
			t.Fatal(err)
		}
		tt.SetClipboard("123456")
		state.Cells = make([]string, 6)
		tt.Command("paste")
		if got := state.Value(); got != "123456" {
			t.Fatalf("expanded slot paste = %q, want 123456 (cells=%q)", got, state.Cells)
		}
	})

	t.Run("same-key switch A->B->A discards queued paste from A", func(t *testing.T) {
		stateA := input.NewCodeInput(4)
		stateB := input.NewCodeInput(4)
		copy(stateA.Cells, []string{"1", "1", "1", "1"})
		copy(stateB.Cells, []string{"2", "2", "2", "2"})
		active := stateA
		tt := ui.NewTester(func(c *ui.Context) {
			c.Key("shared-otp")
			input.CodeInput(c, active, input.CodeInputOptions{Label: "Code"})
		}, 320, 100)
		tt.SetLocale("en")

		if err := tt.Click("Code, digit 1"); err != nil {
			t.Fatal(err)
		}
		tt.SetClipboard("9876")
		active = stateB
		tt.Command("paste")
		if stateB.Value() != "2222" {
			t.Fatalf("stateB received stateA paste: %q", stateB.Value())
		}
		active = stateA
		tt.Frame()
		if stateA.Value() != "1111" {
			t.Fatalf("stateA replayed stale paste after A->B->A: %q", stateA.Value())
		}
	})

	t.Run("unmount/remount A->B->A does not replay stale paste on A", func(t *testing.T) {
		stateA := input.NewCodeInput(4)
		stateB := input.NewCodeInput(4)
		copy(stateA.Cells, []string{"1", "1", "1", "1"})
		copy(stateB.Cells, []string{"2", "2", "2", "2"})
		showA := true
		tt := ui.NewTester(func(c *ui.Context) {
			if showA {
				c.Key("otp-a")
				input.CodeInput(c, stateA, input.CodeInputOptions{Label: "Code A"})
			} else {
				c.Key("otp-b")
				input.CodeInput(c, stateB, input.CodeInputOptions{Label: "Code B"})
			}
		}, 320, 100)
		tt.SetLocale("en")

		if err := tt.Click("Code A, digit 1"); err != nil {
			t.Fatal(err)
		}
		tt.SetClipboard("9876")
		showA = false
		tt.Command("paste")
		if stateB.Value() != "2222" || stateA.Value() != "1111" {
			t.Fatalf("unmounted paste mutated states: A=%q B=%q", stateA.Value(), stateB.Value())
		}
		showA = true
		tt.Frame()
		if stateA.Value() != "1111" {
			t.Fatalf("remounted A replayed stale paste: A=%q", stateA.Value())
		}
	})
}

func TestReentrantDisableDuringOnChangeStopsSecondWriteAndAutoSubmit(t *testing.T) {
	t.Run("NumberInput edit Up stops before second write when first OnChange disables parent", func(t *testing.T) {
		value := "10"
		disabled := false
		var changes []string
		var parentEl ui.Element
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parentEl = parent
			parent.Children(func() {
				c.Key("qty")
				input.NumberInput(c, &value, input.NumberOptions{
					Label:        "Quantity",
					Step:         "1",
					ReduceMotion: true,
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled = true
						parentEl.Disabled(true)
					},
				})
			})
		}, 320, 120)
		tt.SetLocale("en")

		field, _ := tt.AccessByRole(ui.RoleTextField, "Quantity")
		tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("15")
		tt.Key(0, ui.KeyUp)
		if value != "15" || !slices.Equal(changes, []string{"15"}) {
			t.Fatalf("re-entrant disable in first OnChange still stepped: value=%q changes=%v", value, changes)
		}
	})

	t.Run("NumberInput batched display events stop when first OnChange disables parent", func(t *testing.T) {
		value := "10"
		disabled := false
		var changes []string
		var parentEl ui.Element
		f := newCompositionTest(t, "Quantity", func(c *ui.Context) {
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parentEl = parent
			parent.Children(func() {
				c.Key("qty")
				input.NumberInput(c, &value, input.NumberOptions{
					Label:        "Quantity",
					Step:         "1",
					ReduceMotion: true,
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled = true
						parentEl.Disabled(true)
					},
				})
			})
		})
		// Cancel edit mode back to resting display slot, then queue two Up keys in one batch.
		f.Key(0, ui.KeyEscape)
		f.betweenBuilds(func() { f.Key(0, ui.KeyUp) }, func() { f.Key(0, ui.KeyUp) })
		if value != "11" || !slices.Equal(changes, []string{"11"}) {
			t.Fatalf("batched display drain continued after parent disabled: value=%q changes=%v", value, changes)
		}
	})

	t.Run("AutoValue OnChange disabling parent blocks OnSubmit", func(t *testing.T) {
		value := ""
		disabled := false
		var changes, submits []string
		var parentEl ui.Element
		f := newCompositionTest(t, "Branch", func(c *ui.Context) {
			parent := ui.Column(c).Width(280).Disabled(disabled)
			parentEl = parent
			parent.Children(func() {
				c.Key("branch")
				input.AutoValue(c, &value, input.AutoValueOptions{
					Label:        "Branch",
					AutoValue:    "sa-auto",
					SeedText:     "sa-",
					ReduceMotion: true,
					OnChange: func(v string) {
						changes = append(changes, v)
						disabled = true
						parentEl.Disabled(true)
					},
					OnSubmit: func(v string) {
						submits = append(submits, v)
					},
				})
			})
		})
		f.Frame()
		f.betweenBuilds(func() { f.Type("disable-me") }, func() { f.Key(0, ui.KeyEnter) })
		if !slices.Equal(changes, []string{"sa-disable-me"}) || len(submits) != 0 {
			t.Fatalf("AutoValue fired OnSubmit after OnChange disabled parent: changes=%v submits=%v", changes, submits)
		}
	})

	t.Run("AutoValue OnChange mutating host suppresses stale OnSubmit", func(t *testing.T) {
		value := ""
		var changes, submits []string
		f := newCompositionTest(t, "Branch", func(c *ui.Context) {
			c.Key("branch2")
			input.AutoValue(c, &value, input.AutoValueOptions{
				Label:        "Branch",
				AutoValue:    "sa-auto",
				SeedText:     "sa-",
				ReduceMotion: true,
				OnChange: func(v string) {
					changes = append(changes, v)
					if v == "sa-submitted" {
						value = "overridden"
					}
				},
				OnSubmit: func(v string) {
					submits = append(submits, v)
				},
			})
		})
		f.Frame()
		f.betweenBuilds(func() { f.Type("submitted") }, func() { f.Key(0, ui.KeyEnter) })
		if !slices.Equal(changes, []string{"sa-submitted"}) || value != "overridden" || len(submits) != 0 {
			t.Fatalf("AutoValue fired OnSubmit despite OnChange overriding host: changes=%v value=%q submits=%v", changes, value, submits)
		}
	})
}

func TestDecimalInputEqualValueHostSwapAndSameFrameDisable(t *testing.T) {
	t.Run("equal-value host swap clears invalid draft, error, and undo history", func(t *testing.T) {
		valA, valB := "1", "1"
		active := &valA
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(280).Padding(12).Children(func() {
				c.Key("amount")
				input.DecimalInput(c, active, input.DecimalInputOptions{
					Label: "Amount",
					Min:   "0",
					Max:   "10",
					Step:  "1",
				})
			})
		}, 340, 140)
		tt.SetLocale("en")

		ed, ok := tt.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("missing Amount editor")
		}
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+ed.Bounds.H/2)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("abc")
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if !ed.Invalid || ed.Value != "abc" {
			t.Fatalf("expected invalid draft on A: %+v", ed)
		}

		// Swap to B which has the exact same initial string "1".
		active = &valB
		tt.Frame()
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Invalid || ed.Value != "1" || tt.HasText("Enter a number") {
			t.Fatalf("host B inherited A's invalid draft or error: %+v", ed)
		}

		// Undo on B must not recall A's draft; editing B must not touch A.
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+ed.Bounds.H/2)
		tt.Key(ui.Ctrl, ui.KeyZ)
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "1" || valA != "1" || valB != "1" {
			t.Fatalf("Ctrl+Z leaked A's undo onto B: ed=%q A=%q B=%q", ed.Value, valA, valB)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("4")
		if valB != "4" || valA != "1" {
			t.Fatalf("editing B affected A: A=%q B=%q", valA, valB)
		}
	})

	t.Run("same-frame sibling disable blocks DecimalInput step buttons and arrow keys", func(t *testing.T) {
		for _, mode := range []string{"button-increase", "button-decrease", "key-up", "key-down"} {
			t.Run(mode, func(t *testing.T) {
				value := "5"
				armDisable := false
				disabled := false
				changes := 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					parent := ui.Column(c).Width(280).Disabled(disabled)
					parent.Children(func() {
						gate := ui.Box(c.Key("gate"))
						if armDisable {
							gate.SetChanged().OnChange(func() {
								armDisable, disabled = false, true
								parent.Disabled(true)
							})
						}
						c.Key("dec")
						input.DecimalInput(c, &value, input.DecimalInputOptions{
							Label: "Amount",
							Min:   "0",
							Max:   "10",
							Step:  "1",
						}).OnChange(func() { changes++ })
					})
				}, 340, 140)
				tt.SetLocale("en")

				if strings.HasPrefix(mode, "key-") {
					ed, _ := tt.AccessByRole(ui.RoleTextField, "Amount")
					tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+ed.Bounds.H/2)
				}
				armDisable = true
				switch mode {
				case "button-increase":
					if err := tt.Click("Increase"); err != nil {
						t.Fatal(err)
					}
				case "button-decrease":
					if err := tt.Click("Decrease"); err != nil {
						t.Fatal(err)
					}
				case "key-up":
					tt.Key(0, ui.KeyUp)
				case "key-down":
					tt.Key(0, ui.KeyDown)
				}
				if !disabled || value != "5" || changes != 0 {
					t.Fatalf("%s mutated after same-frame sibling disable: disabled=%v value=%q changes=%d", mode, disabled, value, changes)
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
				a, b := "alpha", "beta"
				active := &a
				var submitted []string
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Width(300).Children(func() {
						c.Key("act")
						input.ActionInput(c, active, input.ActionInputOptions{
							Input:    input.Options{Label: "Query"},
							Action:   "Find",
							OnSubmit: func(v string) { submitted = append(submitted, v) },
						})
					})
				}, 340, 100)
				tt.SetLocale("en")

				btn, ok := tt.AccessByRole(ui.RoleButton, "Find")
				if !ok {
					t.Fatal("missing Find button")
				}
				x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.Press(x, y)
				active = &b
				tt.Frame()
				if bounceBack {
					active = &a
					tt.Frame()
				}
				tt.Release(x, y)
				if len(submitted) != 0 {
					t.Fatalf("stale button press survived %s swap: submitted=%q", name, submitted)
				}
				// Fresh click works normally on current owner.
				if err := tt.Click("Find"); err != nil {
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

	t.Run("ActionInput pending Enter isolated across owner swap", func(t *testing.T) {
		for _, readOnly := range []bool{false, true} {
			name := "editable"
			if readOnly {
				name = "readonly"
			}
			t.Run(name, func(t *testing.T) {
				a, b := "alpha", "beta"
				active := &a
				var submitted []string
				f := newCompositionTest(t, "Query", func(c *ui.Context) {
					c.Key("act")
					input.ActionInput(c, active, input.ActionInputOptions{
						Input:    input.Options{Label: "Query", ReadOnly: readOnly},
						Action:   "Find",
						OnSubmit: func(v string) { submitted = append(submitted, v) },
					})
				})
				f.betweenBuilds(func() { f.Key(0, ui.KeyEnter) }, func() { active = &b })
				if len(submitted) != 0 {
					t.Fatalf("pending Enter (%s) fired after owner swap: submitted=%q", name, submitted)
				}
				if err := f.Click("Query"); err != nil {
					t.Fatal(err)
				}
				f.Key(0, ui.KeyEnter)
				if !slices.Equal(submitted, []string{"beta"}) {
					t.Fatalf("fresh Enter (%s) on B = %q, want [beta]", name, submitted)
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
				a, b := "first", "second"
				active := &a
				clears := 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Width(280).Children(func() {
						c.Key("search")
						input.SearchInput(c, active, input.SearchOptions{
							Label:        "Search",
							ReduceMotion: true,
							OnClear:      func() { clears++ },
						})
					})
				}, 320, 100)
				tt.SetLocale("en")

				btn, ok := tt.AccessByRole(ui.RoleButton, "Clear search")
				if !ok {
					t.Fatal("missing Clear search button")
				}
				x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.Press(x, y)
				active = &b
				tt.Frame()
				if bounceBack {
					active = &a
					tt.Frame()
				}
				tt.Release(x, y)
				if a != "first" || b != "second" || clears != 0 {
					t.Fatalf("stale clear press survived %s swap: a=%q b=%q clears=%d", name, a, b, clears)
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
					valA, valB := "secret-a", "secret-b"
					revA, revB := false, false
					activeVal, activeRev := &valA, &revA
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						ui.Column(c).Width(280).Children(func() {
							c.Key("pw")
							if isFloat {
								input.FloatInput(c, activeVal, input.FloatOptions{
									Label:        label,
									Password:     true,
									Reveal:       activeRev,
									ReduceMotion: true,
								})
							} else {
								input.PasswordInput(c, activeVal, input.Options{
									Label:  label,
									Reveal: activeRev,
								})
							}
						})
					}, 320, 100)
					tt.SetLocale("en")

					btn, ok := tt.AccessByRole(ui.RoleButton, "Show password")
					if !ok {
						t.Fatal("missing Show password button")
					}
					x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
					tt.Press(x, y)
					activeVal, activeRev = &valB, &revB
					tt.Frame()
					if bounceBack {
						activeVal, activeRev = &valA, &revA
						tt.Frame()
					}
					tt.Release(x, y)
					if revA || revB {
						t.Fatalf("stale reveal press survived %s/%s swap: revA=%v revB=%v", label, swapName, revA, revB)
					}
				})
			}
		}
	})
}
