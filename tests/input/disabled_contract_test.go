package input_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledContractAllControls(t *testing.T) {
	t.Run("Input", func(t *testing.T) {
		val := ui.NewSignal("abc")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.Input(val, input.Options{Label: prop.Str("Name")}).
					OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Name"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("x")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("PasswordInput", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.PasswordInput(val, input.Options{
					Label:  prop.Str("Password"),
					Reveal: reveal,
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Password"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("1")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("FloatInput", func(t *testing.T) {
		val := ui.NewSignal("abc")
		reveal := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.FloatInput(val, input.FloatOptions{
					Label:    prop.Str("Token"),
					Password: true,
					Reveal:   reveal,
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Token"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("z")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SearchInput", func(t *testing.T) {
		val := ui.NewSignal("hello")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.SearchInput(val, input.SearchOptions{
					Label: prop.Str("Search"),
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Search"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("q")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ActionInput", func(t *testing.T) {
		val := ui.NewSignal("query")
		submits := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.ActionInput(val, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Query")},
					Action:   prop.Str("Run"),
					OnSubmit: func(string) { submits++ },
				}).Element
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Run"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return submits },
		})
	})

	t.Run("SelectInput", func(t *testing.T) {
		choice := ui.NewSignal("https")
		val := ui.NewSignal("example.com")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.SelectInput(choice, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Host")},
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Host"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("a")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("NumberInput", func(t *testing.T) {
		val := ui.NewSignal("5")
		steps := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.NumberInput(val, input.NumberOptions{
					Label:    prop.Str("Quantity"),
					Min:      "0",
					Max:      "50",
					Step:     "1",
					Scrub:    true,
					OnChange: func(string) { steps++ },
				}).Element
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Increase"); ok {
					h.ClickAt(btn.Bounds.Center())
				} else if btn, ok := h.AccessByRole(ui.RoleButton, "增加"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return steps },
		})
	})

	t.Run("DecimalInput", func(t *testing.T) {
		val := ui.NewSignal("5.00")
		steps := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.DecimalInput(val, input.DecimalInputOptions{
					Label:    prop.Str("Price"),
					Min:      "0.00",
					Max:      "50.00",
					Step:     "0.50",
					OnChange: func(string) { steps++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Increase"); ok {
					h.ClickAt(btn.Bounds.Center())
				} else if btn, ok := h.AccessByRole(ui.RoleButton, "增加"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return steps },
		})
	})

	t.Run("AutoValue", func(t *testing.T) {
		val := ui.NewSignal("custom-value")
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.AutoValue(val, input.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("auto-branch"),
					BadgeLabel: prop.Str("Auto"),
					OnChange:   func(string) { changes++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Branch"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Frame()
					h.Type("x")
				}
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("CodeInput", func(t *testing.T) {
		st := input.NewCodeInput(4)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("OTP")})
			},
		})
	})
}

func TestNumberInputChainedDisabledSyncsDisplaySteppersScrubAndFrame(t *testing.T) {
	val := ui.NewSignal("10")
	dis := ui.NewSignal(false)
	var changes []string
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(16),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Children(func() {
			ed = input.NumberInput(val, input.NumberOptions{
				Label:    prop.Str("Count"),
				Min:      "0",
				Max:      "100",
				Step:     "1",
				Scrub:    true,
				OnChange: func(v string) { changes = append(changes, v) },
			})
			ed.Disabled(dis)
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if ed == nil || !ed.Valid() {
		t.Fatal("NumberInput returned invalid TextInputElement")
	}

	// Enabled baseline: display slot, Decrease, Increase are enabled; scrub and stepper work.
	field := h.MustAccessByRole(ui.RoleTextField, "Count")
	dec := h.MustAccessByRole(ui.RoleButton, "Decrease")
	inc := h.MustAccessByRole(ui.RoleButton, "Increase")
	if field.Disabled || dec.Disabled || inc.Disabled {
		t.Fatalf("expected enabled baseline: field=%v dec=%v inc=%v", field.Disabled, dec.Disabled, inc.Disabled)
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "11" {
		t.Fatalf("initial Increase gave %q, want 11", val.Peek())
	}

	// Disable via chained ed.Disabled(dis): display slot, steppers, scrub, and frame all disable.
	dis.Set(true)
	h.SettleFrames(2)

	field = h.MustAccessByRole(ui.RoleTextField, "Count")
	dec = h.MustAccessByRole(ui.RoleButton, "Decrease")
	inc = h.MustAccessByRole(ui.RoleButton, "Increase")
	if !field.Disabled || !dec.Disabled || !inc.Disabled {
		t.Fatalf("chained Disabled(true) missed sibling/display: field=%v dec=%v inc=%v", field.Disabled, dec.Disabled, inc.Disabled)
	}

	// Scrubbing and clicking steppers while disabled must be no-ops.
	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 32, Y: cy})
	h.Release(ui.Point{X: cx + 32, Y: cy})
	h.ClickAt(inc.Bounds.Center())
	h.ClickAt(dec.Bounds.Center())
	if val.Peek() != "11" || len(changes) != 1 {
		t.Fatalf("disabled NumberInput mutated: val=%q changes=%v", val.Peek(), changes)
	}

	// Frame interior adopts disabled surface token.
	tok := h.Tokens().Peek()
	wantDisabledFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
	if !inputContainsColor(h.Image(), field.Bounds, wantDisabledFill) {
		t.Fatalf("disabled NumberInput frame did not paint disabled surface %v", wantDisabledFill)
	}

	// Re-enable via dis.Set(false): must recover without self-lock!
	dis.Set(false)
	h.SettleFrames(2)

	field = h.MustAccessByRole(ui.RoleTextField, "Count")
	dec = h.MustAccessByRole(ui.RoleButton, "Decrease")
	inc = h.MustAccessByRole(ui.RoleButton, "Increase")
	if field.Disabled || dec.Disabled || inc.Disabled {
		t.Fatalf("re-enable self-locked NumberInput: field=%v dec=%v inc=%v", field.Disabled, dec.Disabled, inc.Disabled)
	}

	// Stepper works after re-enable.
	if err := h.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "10" {
		t.Fatalf("Decrease after re-enable gave %q, want 10", val.Peek())
	}

	// Scrub works after re-enable.
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 24, Y: cy})
	h.Release(ui.Point{X: cx + 24, Y: cy})
	if val.Peek() != "13" {
		t.Fatalf("scrub after re-enable gave %q, want 13", val.Peek())
	}

	// Direct text edit works after re-enable.
	h.ClickAt(ui.Point{X: cx, Y: cy})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("25")
	h.Key(0, ui.KeyEnter)
	if val.Peek() != "25" {
		t.Fatalf("edit after re-enable gave %q, want 25", val.Peek())
	}
}

func TestNumberInputUndoBoundaryAndCallerHooks(t *testing.T) {
	val := ui.NewSignal("5")
	var changes []string
	callerKeys := 0
	callerChanges := 0
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
			ed = input.NumberInput(val, input.NumberOptions{
				Label:    prop.Str("Quantity"),
				Min:      "0",
				Max:      "100",
				Step:     "1",
				OnChange: func(v string) { changes = append(changes, v) },
			})
			ed.OnChange(func() { callerChanges++ })
			ed.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods == ui.Ctrl {
					callerKeys++
					return true
				}
				return false
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Session 1: edit 5 -> 12 and commit with Enter.
	field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
	h.ClickAt(field.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyEnter)
	if callerKeys != 1 {
		t.Fatalf("caller OnTextKey was clobbered: callerKeys=%d", callerKeys)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("12")
	if callerChanges == 0 {
		t.Fatal("caller OnChange was clobbered")
	}
	h.Key(0, ui.KeyEnter)
	if val.Peek() != "12" || !slices.Equal(changes, []string{"12"}) {
		t.Fatalf("session 1 commit failed: val=%q changes=%v", val.Peek(), changes)
	}

	// Session 2: enter edit mode again; Ctrl+Z must NOT undo session 1's committed value!
	field = h.MustAccessByRole(ui.RoleTextField, "Quantity")
	h.ClickAt(field.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyZ)
	edInfo := h.MustAccessByRole(ui.RoleTextField, "Quantity")
	if edInfo.Value != "12" || val.Peek() != "12" {
		t.Fatalf("undo leaked across edit session boundary: ed=%q val=%q", edInfo.Value, val.Peek())
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Quantity") {
		t.Fatal("Escape did not return focus to display slot")
	}
}

func TestChainedDisabledSyncsSiblingButtonsAndChromeBidirectionally(t *testing.T) {
	t.Run("PasswordInput reveal button", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.PasswordInput(val, input.Options{
					Label:  prop.Str("Secret"),
					Reveal: reveal,
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Show password")
		if btn.Disabled {
			t.Fatal("reveal button disabled initially")
		}
		dis.Set(true)
		h.SettleFrames(2)
		btn = h.MustAccessByRole(ui.RoleButton, "Show password")
		if !btn.Disabled {
			t.Fatal("chained Disabled(true) did not disable reveal button")
		}
		h.ClickAt(btn.Bounds.Center())
		if reveal.Peek() {
			t.Fatal("disabled reveal button toggled")
		}
		dis.Set(false)
		h.SettleFrames(2)
		btn = h.MustAccessByRole(ui.RoleButton, "Show password")
		if btn.Disabled {
			t.Fatal("chained Disabled(false) did not re-enable reveal button")
		}
		h.MustClick("Show password")
		if !reveal.Peek() {
			t.Fatal("re-enabled reveal button did not toggle")
		}
	})

	t.Run("FloatInput reveal button", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.FloatInput(val, input.FloatOptions{
					Label:    prop.Str("Passphrase"),
					Password: true,
					Reveal:   reveal,
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		dis.Set(true)
		h.SettleFrames(2)
		if !h.MustAccessByRole(ui.RoleButton, "Show password").Disabled {
			t.Fatal("chained Disabled(true) did not disable FloatInput reveal button")
		}
		dis.Set(false)
		h.SettleFrames(2)
		if h.MustAccessByRole(ui.RoleButton, "Show password").Disabled {
			t.Fatal("chained Disabled(false) did not re-enable FloatInput reveal button")
		}
		h.MustClick("Show password")
		if !reveal.Peek() {
			t.Fatal("re-enabled FloatInput reveal button did not toggle")
		}
	})

	t.Run("SearchInput clear button", func(t *testing.T) {
		query := ui.NewSignal("hello")
		dis := ui.NewSignal(false)
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.SearchInput(query, input.SearchOptions{
					Label:   prop.Str("Search"),
					OnClear: func() { clears++ },
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
			t.Fatal("Clear search missing when enabled and non-empty")
		}
		dis.Set(true)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("chained Disabled(true) left Clear search visible")
		}
		dis.Set(false)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
			t.Fatal("chained Disabled(false) did not restore Clear search")
		}
		h.MustClick("Clear search")
		if query.Peek() != "" || clears != 1 {
			t.Fatalf("Clear search after re-enable failed: query=%q clears=%d", query.Peek(), clears)
		}
	})

	t.Run("ActionInput action button", func(t *testing.T) {
		val := ui.NewSignal("cmd")
		dis := ui.NewSignal(false)
		submits := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.ActionInput(val, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Command")},
					Action:   prop.Str("Run"),
					OnSubmit: func(string) { submits++ },
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		dis.Set(true)
		h.SettleFrames(2)
		btn := h.MustAccessByRole(ui.RoleButton, "Run")
		if !btn.Disabled {
			t.Fatal("chained Disabled(true) did not disable ActionInput button")
		}
		h.ClickAt(btn.Bounds.Center())
		if submits != 0 {
			t.Fatal("disabled ActionInput button fired")
		}
		dis.Set(false)
		h.SettleFrames(2)
		if h.MustAccessByRole(ui.RoleButton, "Run").Disabled {
			t.Fatal("chained Disabled(false) did not re-enable ActionInput button")
		}
		h.MustClick("Run")
		if submits != 1 {
			t.Fatalf("re-enabled ActionInput button failed: submits=%d", submits)
		}
	})

	t.Run("SelectInput choice trigger", func(t *testing.T) {
		scheme := ui.NewSignal("https")
		host := ui.NewSignal("example.com")
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
				input.SelectInput(scheme, host, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Host")},
				}).Disabled(dis)
			})
		}, testkit.WithSize(340, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		dis.Set(true)
		h.SettleFrames(2)
		if info, ok := h.AccessNamed("Scheme"); !ok || !info.Disabled {
			t.Fatalf("chained Disabled(true) did not disable SelectInput choice trigger: ok=%v info=%+v", ok, info)
		}
		dis.Set(false)
		h.SettleFrames(2)
		if info, ok := h.AccessNamed("Scheme"); !ok || info.Disabled {
			t.Fatalf("chained Disabled(false) did not re-enable SelectInput choice trigger: ok=%v info=%+v", ok, info)
		}
		h.MustClick("Scheme")
		h.MustClick("http")
		if scheme.Peek() != "http" {
			t.Fatalf("re-enabled SelectInput choice failed: scheme=%q", scheme.Peek())
		}
	})

	t.Run("InputGroup per-segment Disabled", func(t *testing.T) {
		area := ui.NewSignal("021")
		phone := ui.NewSignal("1234")
		areaDis := ui.NewSignal(true)
		h := testkit.New(t, func() {
			input.InputGroup("Contact", []input.InputSegment{
				{ID: "area", Value: area, Width: 88, Disabled: areaDis.Get, Options: input.Options{Label: prop.Str("Area")}},
				{ID: "phone", Value: phone, Options: input.Options{Label: prop.Str("Phone")}},
			})
		}, testkit.WithSize(340, 100))
		h.SettleFrames(2)

		if !h.MustAccessByRole(ui.RoleTextField, "Area").Disabled {
			t.Fatal("InputSegment.Disabled did not disable Area segment")
		}
		if h.MustAccessByRole(ui.RoleTextField, "Phone").Disabled {
			t.Fatal("InputSegment.Disabled leaked to sibling Phone segment")
		}
		h.MustClick("Phone")
		h.Key(0, ui.KeyEnd)
		h.Type("5")
		if phone.Peek() != "12345" {
			t.Fatalf("enabled Phone segment failed: %q", phone.Peek())
		}
		areaDis.Set(false)
		h.SettleFrames(2)
		if h.MustAccessByRole(ui.RoleTextField, "Area").Disabled {
			t.Fatal("Area segment remained disabled after clearing InputSegment.Disabled")
		}
		h.MustClick("Area")
		h.Key(0, ui.KeyEnd)
		h.Type("0")
		if area.Peek() != "0210" {
			t.Fatalf("re-enabled Area segment failed: %q", area.Peek())
		}
	})
}

func TestNumberInputNativeOnSubmitOrderAndInvalidGuard(t *testing.T) {
	val := ui.NewSignal("5")
	var submitted []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
			input.NumberInput(val, input.NumberOptions{
				Label: prop.Str("Count"),
				Min:   "0",
				Max:   "50",
				Step:  "1",
			}).OnSubmit(func() {
				submitted = append(submitted, val.Peek())
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Valid draft: Enter commits numeric value FIRST, then runs caller OnSubmit.
	field := h.MustAccessByRole(ui.RoleTextField, "Count")
	h.ClickAt(field.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("27")
	h.Key(0, ui.KeyEnter)
	if val.Peek() != "27" || !slices.Equal(submitted, []string{"27"}) {
		t.Fatalf("valid submit order mismatch: val=%q submitted=%v", val.Peek(), submitted)
	}

	// Invalid draft: Enter records fault, keeps editor open, and blocks caller OnSubmit.
	field = h.MustAccessByRole(ui.RoleTextField, "Count")
	h.ClickAt(field.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("999")
	h.Key(0, ui.KeyEnter)
	if val.Peek() != "27" || len(submitted) != 1 {
		t.Fatalf("invalid draft fired caller OnSubmit or overwrote val: val=%q submitted=%v", val.Peek(), submitted)
	}
}

func TestAutoValueSameBatchRejectionAndUndoSync(t *testing.T) {
	t.Run("SameBatchRejectionKeepsLastBoundSynced", func(t *testing.T) {
		val := ui.NewSignal("keep")
		reject := true
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.AutoValue(val, input.AutoValueOptions{
					Label: prop.Str("Model"),
					OnChange: func(next string) {
						if reject && next == "keepx" {
							val.Set("keep")
						}
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

		field := h.MustAccessByRole(ui.RoleTextField, "Model")
		h.ClickAt(field.Bounds.Center())
		h.Key(0, ui.KeyEnd)
		h.Type("x")
		if val.Peek() != "keep" {
			t.Fatalf("host rejection did not keep old value: got %q", val.Peek())
		}
		// SyncHost must have run despite same-batch restore to "keep", adopting
		// the host value back to display mode instead of leaving stale draft "keepx".
		if got := h.MustAccessByRole(ui.RoleTextField, "Model").Value; got != "keep" {
			t.Fatalf("after same-batch rejection, displayed value = %q, want keep", got)
		}
		// Re-entering edit mode and typing must succeed cleanly.
		reject = false
		field = h.MustAccessByRole(ui.RoleTextField, "Model")
		h.ClickAt(field.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("good")
		if val.Peek() != "good" {
			t.Fatalf("edit after same-batch rejection failed: got %q, want good", val.Peek())
		}
	})

	t.Run("NativeUndoSyncsControlledDraft", func(t *testing.T) {
		val := ui.NewSignal("alpha")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.AutoValue(val, input.AutoValueOptions{Label: prop.Str("Endpoint")})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

		field := h.MustAccessByRole(ui.RoleTextField, "Endpoint")
		h.ClickAt(field.Bounds.Center())
		h.Key(0, ui.KeyEnd)
		h.Type("1")
		if val.Peek() != "alpha1" {
			t.Fatalf("typed value = %q, want alpha1", val.Peek())
		}
		h.Key(ui.Cmd, ui.KeyZ)
		if val.Peek() != "alpha" {
			t.Fatalf("native undo did not sync AutoValue signal: got %q, want alpha", val.Peek())
		}
	})
}
