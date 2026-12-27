package numberinput_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNumericDisabledContractAllControls(t *testing.T) {
	t.Run("NumberInput", func(t *testing.T) {
		val := ui.NewSignal("5")
		steps := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return numberinput.NumberInput(val, numberinput.NumberOptions{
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
				return numberinput.DecimalInput(val, numberinput.DecimalInputOptions{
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
				return numberinput.AutoValue(val, numberinput.AutoValueOptions{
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
			ed = numberinput.NumberInput(val, numberinput.NumberOptions{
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

	dis.Set(true)
	h.SettleFrames(2)

	field = h.MustAccessByRole(ui.RoleTextField, "Count")
	dec = h.MustAccessByRole(ui.RoleButton, "Decrease")
	inc = h.MustAccessByRole(ui.RoleButton, "Increase")
	if !field.Disabled || !dec.Disabled || !inc.Disabled {
		t.Fatalf("chained Disabled(true) missed sibling/display: field=%v dec=%v inc=%v", field.Disabled, dec.Disabled, inc.Disabled)
	}

	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 32, Y: cy})
	h.Release(ui.Point{X: cx + 32, Y: cy})
	h.ClickAt(inc.Bounds.Center())
	h.ClickAt(dec.Bounds.Center())
	if val.Peek() != "11" || len(changes) != 1 {
		t.Fatalf("disabled NumberInput mutated: val=%q changes=%v", val.Peek(), changes)
	}

	tok := h.Tokens().Peek()
	wantDisabledFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
	if !testkit.AreaHasColor(h.Image(), field.Bounds, wantDisabledFill, 0) {
		t.Fatalf("disabled NumberInput frame did not paint disabled surface %v", wantDisabledFill)
	}

	dis.Set(false)
	h.SettleFrames(2)

	field = h.MustAccessByRole(ui.RoleTextField, "Count")
	dec = h.MustAccessByRole(ui.RoleButton, "Decrease")
	inc = h.MustAccessByRole(ui.RoleButton, "Increase")
	if field.Disabled || dec.Disabled || inc.Disabled {
		t.Fatalf("re-enable self-locked NumberInput: field=%v dec=%v inc=%v", field.Disabled, dec.Disabled, inc.Disabled)
	}

	if err := h.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "10" {
		t.Fatalf("Decrease after re-enable gave %q, want 10", val.Peek())
	}

	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 24, Y: cy})
	h.Release(ui.Point{X: cx + 24, Y: cy})
	if val.Peek() != "13" {
		t.Fatalf("scrub after re-enable gave %q, want 13", val.Peek())
	}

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
			ed = numberinput.NumberInput(val, numberinput.NumberOptions{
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

func TestNumberInputNativeOnSubmitOrderAndInvalidGuard(t *testing.T) {
	val := ui.NewSignal("5")
	var submitted []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
			numberinput.NumberInput(val, numberinput.NumberOptions{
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

	field := h.MustAccessByRole(ui.RoleTextField, "Count")
	h.ClickAt(field.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("27")
	h.Key(0, ui.KeyEnter)
	if val.Peek() != "27" || !slices.Equal(submitted, []string{"27"}) {
		t.Fatalf("valid submit order mismatch: val=%q submitted=%v", val.Peek(), submitted)
	}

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
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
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
		if got := h.MustAccessByRole(ui.RoleTextField, "Model").Value; got != "keep" {
			t.Fatalf("after same-batch rejection, displayed value = %q, want keep", got)
		}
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
				numberinput.AutoValue(val, numberinput.AutoValueOptions{Label: prop.Str("Endpoint")})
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

func TestNumericEditorRetiresCaret(t *testing.T) {
	for _, kind := range []string{"decimal", "number", "auto"} {
		t.Run(kind, func(t *testing.T) {
			show := ui.NewSignal(true)
			value := ui.NewSignal("1")
			const label = "Draft"
			var sibling *ui.TextInputElement
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Show(show, func() {
						switch kind {
						case "decimal":
							numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str(label)})
						case "number":
							numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str(label)})
						case "auto":
							numberinput.AutoValue(value, numberinput.AutoValueOptions{Label: prop.Str(label)})
						}
					})
					sibling = input.Input(nil, input.Options{Label: prop.Str("Sibling")})
				})
			}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			start := func() {
				t.Helper()
				h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
				h.Key(0, ui.KeyEnd)
				h.Compose("ni", 2)
				if active, _ := h.TextInputActive(); !active || !h.Focused(label) || h.Timers() != 1 {
					t.Fatalf("before retirement: active=%t focused=%t timers=%d", active, h.Focused(label), h.Timers())
				}
			}
			start()
			h.UnmountFocusedInput(show)
			if h.Timers() != 0 || value.Peek() != "1" {
				t.Fatalf("after retirement: timers=%d value=%q", h.Timers(), value.Peek())
			}

			show.Set(true)
			h.Frame()
			start()
			h.MustFocus("Sibling")
			h.Compose("ni", 2)
			next, ok := h.NextTimer()
			show.Set(false)
			if after, _ := h.NextTimer(); !ok || next != after || h.Timers() != 1 || !sibling.Focused() || !sibling.Composing() {
				t.Fatalf("sibling: timers=%d focused=%t composing=%t", h.Timers(), sibling.Focused(), sibling.Composing())
			}
		})
	}
}

func TestNumericZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	numVal := ui.NewSignal("42")
	decVal := ui.NewSignal("1.00")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					numberinput.NumberInput(numVal, numberinput.NumberOptions{
						Label: prop.Str("Workers"),
					}).Key("input-number-idle")
					numberinput.DecimalInput(decVal, numberinput.DecimalInputOptions{
						Label: prop.Str("Amount"), Step: "0.01",
					}).Key("input-decimal-idle")
				})
			})
			ui.Button("Outside focus target")
		})
	}, testkit.WithSize(440, 260))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Amount")
	h.SettleFrames(4)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func BenchmarkDecimalInputWarmFrame(b *testing.B) {
	value := ui.NewSignal("12.50")
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), Step: "0.05"})
		})
	}, testkit.WithSize(340, 100))
	h.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		h.Frame()
	}
}

func TestNumericDynamicOnRemountIsolatesWithEqualValue(t *testing.T) {
	for _, kind := range []string{"number", "decimal", "autovalue"} {
		t.Run(kind, func(t *testing.T) {
			a := ui.NewSignal("5")
			b := ui.NewSignal("5")
			sel := ui.NewSignal(0)
			show := ui.NewSignal(true)
			const label = "Draft"
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					ui.DynamicOn(sel.Get, func(idx int) {
						sig := a
						if idx == 1 {
							sig = b
						}
						switch kind {
						case "number":
							numberinput.NumberInput(sig, numberinput.NumberOptions{Label: prop.Str(label), Min: "0", Max: "10", Step: "1"})
						case "decimal":
							numberinput.DecimalInput(sig, numberinput.DecimalInputOptions{Label: prop.Str(label), Min: "0", Max: "10", Step: "1"})
						case "autovalue":
							numberinput.AutoValue(sig, numberinput.AutoValueOptions{Label: prop.Str(label), AutoValue: prop.Str("auto")})
						}
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
			h.Key(0, ui.KeyEnd)
			h.Compose("ni", 2)
			if h.Timers() != 1 {
				t.Fatalf("expected active caret timer before remount, got %d", h.Timers())
			}
			next, ok := h.NextTimer()
			sel.Set(1)
			if !ok || next > 530*time.Millisecond || h.Focused(label) {
				t.Fatal("old input did not retire with a pending blink")
			}
			if after, pending := h.NextTimer(); pending && (after != next || h.Timers() != 1) {
				t.Fatalf("unexpected timers after replacement: %d, next %v, want %v", h.Timers(), after, next)
			}

			h.Frame()
			h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
			h.Key(ui.Ctrl, ui.KeyZ)
			if a.Peek() != "5" || b.Peek() != "5" {
				t.Fatalf("remount leaked undo or IME: a=%q b=%q", a.Peek(), b.Peek())
			}
			h.UnmountFocusedInput(show)
			h.Frame()
			if h.Timers() != 0 {
				t.Fatalf("unmount leaked caret timer: %d", h.Timers())
			}
		})
	}
}

func TestNumericNilAndConstantClosuresNeverPanic(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			numberinput.NumberInput(nil, numberinput.NumberOptions{
				Label: func() string { return "ConstNum" },
				Min:   "0",
				Max:   "10",
				Step:  "1",
			})
			numberinput.DecimalInput(nil, numberinput.DecimalInputOptions{
				Label: func() string { return "ConstDec" },
				Step:  "0.1",
			})
			numberinput.AutoValue(nil, numberinput.AutoValueOptions{
				Label:      func() string { return "ConstAuto" },
				AutoValue:  func() string { return "default" },
				BadgeLabel: prop.Str("Auto"),
			})
		})
	}, testkit.WithSize(400, 240))
	h.Frame()
}

func TestNumberInputRollPurePaintBudgetAndScaledScrubWindowToLocal(t *testing.T) {
	t.Run("pure paint numeric roll", func(t *testing.T) {
		value := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Padding(16)).Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label: prop.Str("Count"),
					Step:  "1",
				})
			})
		}, testkit.WithSize(320, 120))
		h.SetLocale("en")

		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		h.AssertBudget("NumberInput steady roll frame", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Frame()
			h.Frame()
		})
		h.SettleMotion(2 * time.Second)
	})

	t.Run("scrub under scaled ancestor uses WindowToLocal", func(t *testing.T) {
		value := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(260),
				s.Padding(20),
				s.Pose(s.Transform{ScaleX: 2, ScaleY: 2, OriginX: s.Frac(0), OriginY: s.Frac(0)}),
			).Children(func() {
				numberinput.NumberInput(value, numberinput.NumberOptions{
					Label: prop.Str("Scaled"),
					Step:  "1",
					Scrub: true,
				})
			})
		}, testkit.WithSize(640, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field, ok := h.AccessByRole(ui.RoleTextField, "Scaled")
		if !ok {
			t.Fatal("missing Scaled field")
		}
		cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
		h.Press(ui.Point{X: cx, Y: cy}, 0)
		h.MoveTo(ui.Point{X: cx + 32, Y: cy})
		h.Release(ui.Point{X: cx + 32, Y: cy})
		if value.Peek() != "12" {
			t.Fatalf("scaled scrub produced %q, want 12 (local delta 16px = +2 steps)", value.Peek())
		}
	})
}

func TestNumberInputSubmitRespectsHost(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		val := ui.NewSignal("5")
		var other ui.Element
		calls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				numberinput.NumberInput(val, numberinput.NumberOptions{Label: prop.Str("Count"), Min: "0", Max: "50", Step: "1", OnChange: func(string) {
					if invalid {
						val.Set("999")
					}
				}}).OnSubmit(func() { calls++; other.Focus() })
				other = ui.Button("Next")
			})
		}, testkit.WithSize(320, 150), testkit.WithReduceMotion(true))
		h.MustClick("Count")
		h.Key(ui.Cmd, ui.KeyA)
		h.Type("27")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if invalid {
			if calls != 0 || val.Peek() != "999" {
				t.Errorf("host rejection: calls=%d value=%q", calls, val.Peek())
			}
		} else if calls != 1 || val.Peek() != "27" || !h.Focused("Next") {
			t.Errorf("submit calls=%d value=%q next focused=%t", calls, val.Peek(), h.Focused("Next"))
		}
	}
}

func TestNumberReadOnlyCancelsComposition(t *testing.T) {
	val, ro := ui.NewSignal("5"), ui.NewSignal(false)
	var ed *ui.TextInputElement
	calls := 0
	h := testkit.New(t, func() {
		ed = numberinput.NumberInput(val, numberinput.NumberOptions{Label: prop.Str("Count"), ReadOnly: ro.Get, OnChange: func(string) { calls++ }})
	}, testkit.WithSize(320, 150), testkit.WithReduceMotion(true))
	h.MustClick("Count")
	h.Compose("4", 1)
	if !ed.Composing() {
		t.Fatal("missing composition")
	}
	ro.Set(true)
	h.SettleFrames(2)
	if ed.Composing() || val.Peek() != "5" || calls != 0 {
		t.Fatalf("read-only: composing=%v, value=%q, calls=%d", ed.Composing(), val.Peek(), calls)
	}
}
