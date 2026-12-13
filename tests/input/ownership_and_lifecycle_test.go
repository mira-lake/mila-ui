package input_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputGroupSameIDUpdateFreshAndInPlaceNotify(t *testing.T) {
	for _, mode := range []string{"fresh-slice", "in-place-notify"} {
		t.Run(mode, func(t *testing.T) {
			sigA := ui.NewSignal("A1")
			sigB := ui.NewSignal("B1")
			phone := ui.NewSignal("999")
			var refA, refB, phoneRef ui.Element

			segs := []input.InputSegment{
				{
					ID:    "area",
					Value: sigA,
					Ref:   &refA,
					Width: 100,
					Options: input.Options{
						Label: func() string { return "Area A" },
					},
				},
				{
					ID:      "phone",
					Value:   phone,
					Ref:     &phoneRef,
					Options: input.Options{Label: prop.Str("Phone")},
				},
			}
			segSig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })

			h := testkit.New(t, func() {
				input.InputGroup("Contact", segSig)
			}, testkit.WithSize(360, 100))

			if !refA.Valid() || refB.Valid() {
				t.Fatalf("initial refs mismatch: refA=%v refB=%v", refA.Valid(), refB.Valid())
			}
			if err := h.Click("Area A"); err != nil {
				t.Fatal(err)
			}
			h.Type("x")
			if sigA.Peek() != "A1x" {
				t.Fatalf("initial edit failed: sigA=%q", sigA.Peek())
			}

			// Options-only update (same Value and Ref) keeps editor & undo intact.
			if mode == "fresh-slice" {
				next := slices.Clone(segSig.Peek())
				next[0].Options.Label = func() string { return "Area A2" }
				segSig.Set(next)
			} else {
				segs[0].Options.Label = func() string { return "Area A2" }
				segSig.Notify()
			}
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTextField, "Area A2"); !ok {
				t.Fatal("same-ID options-only update did not refresh Label")
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if sigA.Peek() != "A1" {
				t.Fatalf("options-only update discarded native undo: sigA=%q", sigA.Peek())
			}

			// Replace same-ID segment's Value, Label, and Ref.
			if mode == "fresh-slice" {
				next := slices.Clone(segSig.Peek())
				next[0].Value = sigB
				next[0].Ref = &refB
				next[0].Options.Label = func() string { return "Area B" }
				segSig.Set(next)
			} else {
				segs[0].Value = sigB
				segs[0].Ref = &refB
				segs[0].Options.Label = func() string { return "Area B" }
				segSig.Notify()
			}
			h.Frame()

			if refA != (ui.Element{}) {
				t.Fatal("old segment Ref was not cleared on same-ID owner replacement")
			}
			if !refB.Valid() {
				t.Fatal("new segment Ref was not populated on same-ID owner replacement")
			}
			if _, ok := h.AccessByRole(ui.RoleTextField, "Area B"); !ok {
				t.Fatal("replaced segment label did not update to Area B")
			}

			if err := h.Click("Area B"); err != nil {
				t.Fatal(err)
			}
			h.Type("z")
			if sigB.Peek() != "B1z" || sigA.Peek() != "A1" {
				t.Fatalf("same-ID replacement wrote wrong signal: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Removing the segment unmounts it and clears refB.
			if mode == "fresh-slice" {
				segSig.Set(slices.Clone(segSig.Peek()[1:]))
			} else {
				segSig.Set(segs[1:])
			}
			h.Frame()
			if refB != (ui.Element{}) {
				t.Fatal("removing segment did not clear refB on unmount")
			}
		})
	}
}

func TestDynamicOnRemountIsolatesEditorsAndClearsUndo(t *testing.T) {
	type kindSpec struct {
		name      string
		hasSubmit bool
		build     func(sig *ui.Signal[string], onAction func(string)) *ui.TextInputElement
	}

	kinds := []kindSpec{
		{
			name:      "Input",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				return input.Input(sig, input.Options{Label: prop.Str("Field")})
			},
		},
		{
			name:      "PasswordInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				rev := ui.NewSignal(true)
				return input.PasswordInput(sig, input.Options{Label: prop.Str("Field"), Reveal: rev})
			},
		},
		{
			name:      "SearchInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				return input.SearchInput(sig, input.SearchOptions{Label: prop.Str("Field")})
			},
		},
		{
			name:      "ActionInput",
			hasSubmit: false,
			build: func(sig *ui.Signal[string], onAction func(string)) *ui.TextInputElement {
				return input.ActionInput(sig, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Field")},
					Action:   prop.Str("Go"),
					OnSubmit: onAction,
				})
			},
		},
		{
			name:      "SelectInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				choice := ui.NewSignal("https")
				return input.SelectInput(choice, sig, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Field")},
				})
			},
		},
		{
			name:      "FloatInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				return input.FloatInput(sig, input.FloatOptions{Label: prop.Str("Field")})
			},
		},
	}

	for _, tc := range kinds {
		t.Run(tc.name, func(t *testing.T) {
			sigA := ui.NewSignal("alpha")
			sigB := ui.NewSignal("beta")
			active := ui.NewSignal(sigA)
			callerDisabled := ui.NewSignal(false)
			changes := 0
			submits := 0
			var actions []string
			var ed *ui.TextInputElement

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
					ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
						ed = tc.build(sig, func(v string) { actions = append(actions, v) })
						ed.OnChange(func() { changes++ })
						if tc.hasSubmit {
							ed.OnSubmit(func() { submits++ })
						}
						ed.Element.Disabled(callerDisabled)
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))

			if err := h.Click("Field"); err != nil {
				t.Fatal(err)
			}
			h.Type("1")
			if sigA.Peek() != "alpha1" || changes != 1 {
				t.Fatalf("owner A edit failed: sigA=%q changes=%d", sigA.Peek(), changes)
			}

			// Disable returned editor via caller handle, then remount A -> B.
			callerDisabled.Set(true)
			active.Set(sigB)
			h.Frame()

			if !ed.Valid() {
				t.Fatal("remounted editor invalid")
			}
			info, ok := h.AccessByRole(ui.RoleTextField, "Field")
			if !ok || !info.Disabled {
				t.Fatalf("caller Disabled(true) was dropped across remount: %+v", info)
			}
			h.Type("blocked")
			if sigB.Peek() != "beta" || sigA.Peek() != "alpha1" {
				t.Fatalf("disabled editor accepted input after remount: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Re-enable returned editor, verify undo never resurrects owner A's text.
			callerDisabled.Set(false)
			h.Frame()
			if err := h.Click("Field"); err != nil {
				t.Fatal(err)
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if sigB.Peek() != "beta" || sigA.Peek() != "alpha1" {
				t.Fatalf("Ctrl+Z resurrected old owner text into B: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Editing writes B, preserves A, and invokes fresh callbacks.
			h.Key(0, ui.KeyEnd)
			h.Type("!")
			h.Key(0, ui.KeyEnter)
			if sigB.Peek() != "beta!" || sigA.Peek() != "alpha1" {
				t.Fatalf("post-remount edit targeted wrong signal: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}
			if changes < 2 {
				t.Fatalf("caller OnChange lost after remount: changes=%d", changes)
			}
			if tc.hasSubmit && submits != 1 {
				t.Fatalf("caller OnSubmit lost after remount: submits=%d", submits)
			}
			if !tc.hasSubmit && !slices.Equal(actions, []string{"beta!"}) {
				t.Fatalf("ActionInput OnSubmit lost or observed wrong owner: actions=%v", actions)
			}
		})
	}

	t.Run("same-text remount clears undo and updates SettingRow", func(t *testing.T) {
		sigA := ui.NewSignal("same")
		sigB := ui.NewSignal("same")
		active := ui.NewSignal(sigA)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Gap(8)).Children(func() {
				ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
					input.SettingRow(input.FieldOptions{Label: prop.Str("Bound row")}, func() ui.Element {
						return input.Input(sig, input.Options{}).Element
					})
				})
			})
		}, testkit.WithSize(360, 180))

		if err := h.Click("Bound row"); err != nil {
			t.Fatal(err)
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("same")
		// Now owner A has undo history from prior text to "same"; remount to B which also holds "same".
		active.Set(sigB)
		h.Frame()

		if _, ok := h.AccessByRole(ui.RoleTextField, "Bound row"); !ok {
			t.Fatal("SettingRow LabelledBy broke across remount")
		}
		if err := h.Click("Bound row"); err != nil {
			t.Fatal(err)
		}
		h.Key(ui.Ctrl, ui.KeyZ)
		if sigB.Peek() != "same" {
			t.Fatalf("same-text remount leaked undo history from A to B: sigB=%q", sigB.Peek())
		}
	})
}

func TestNumberInputAndAutoValueBlurPreservesNextInputFocus(t *testing.T) {
	for _, control := range []string{"NumberInput", "AutoValue"} {
		for _, nav := range []string{"click", "tab"} {
			t.Run(control+"/"+nav, func(t *testing.T) {
				val := ui.NewSignal("5")
				if control == "AutoValue" {
					val.Set("")
				}
				nextVal := ui.NewSignal("")
				changes := 0

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300), s.Padding(12), s.Gap(8)).Children(func() {
						if control == "NumberInput" {
							input.NumberInput(val, input.NumberOptions{
								Label:    prop.Str("Amount"),
								Step:     "1",
								OnChange: func(string) { changes++ },
							})
						} else {
							input.AutoValue(val, input.AutoValueOptions{
								Label:      prop.Str("Branch"),
								AutoValue:  prop.Str("sa-auto"),
								BadgeLabel: prop.Str("Auto"),
								SeedText:   prop.Str("sa-"),
								OnChange:   func(string) { changes++ },
							})
						}
						input.Input(nextVal, input.Options{Label: prop.Str("Next field")})
					})
				}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if control == "NumberInput" {
					field, ok := h.AccessByRole(ui.RoleTextField, "Amount")
					if !ok {
						t.Fatal("missing Amount field")
					}
					h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
					h.Key(ui.Ctrl, ui.KeyA)
					h.Type("42")
				} else {
					if err := h.Click("Branch"); err != nil {
						t.Fatal(err)
					}
					h.Frame()
					h.Type("custom")
				}

				if nav == "click" {
					if err := h.Click("Next field"); err != nil {
						t.Fatal(err)
					}
				} else {
					// Tab out of the active editor onto the next focusable input.
					for range 4 {
						h.Key(0, ui.KeyTab)
						if h.Focused("Next field") {
							break
						}
					}
				}

				if !h.Focused("Next field") {
					t.Fatalf("%s blur via %s stole focus away from Next field", control, nav)
				}
				h.Type("hello")
				if nextVal.Peek() != "hello" {
					t.Fatalf("%s blur via %s lost typing in Next field: got %q", control, nav, nextVal.Peek())
				}
				if control == "NumberInput" {
					if val.Peek() != "42" || changes != 1 {
						t.Fatalf("NumberInput blur commit mismatch: val=%q changes=%d", val.Peek(), changes)
					}
				} else {
					if val.Peek() != "sa-custom" || changes != 1 {
						t.Fatalf("AutoValue blur commit mismatch: val=%q changes=%d", val.Peek(), changes)
					}
				}
			})
		}
	}

	t.Run("ancestor disable during NumberInput edit suppresses blur commit", func(t *testing.T) {
		val := ui.NewSignal("5")
		parentDisabled := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(8)).Disabled(parentDisabled).Children(func() {
				input.NumberInput(val, input.NumberOptions{
					Label:    prop.Str("Amount"),
					Step:     "1",
					OnChange: func(string) { changes++ },
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field, _ := h.AccessByRole(ui.RoleTextField, "Amount")
		h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("42")
		if val.Peek() != "5" {
			t.Fatalf("draft should not have committed before blur: %q", val.Peek())
		}
		parentDisabled.Set(true)
		h.Frame()
		h.Frame()
		if val.Peek() != "5" || changes != 0 {
			t.Fatalf("ancestor disable committed uncommitted NumberInput draft: val=%q changes=%d", val.Peek(), changes)
		}
	})
}

func TestSecondaryPressCaptureTransferRejectsUnpressedActionAndRetiresScrub(t *testing.T) {
	num := ui.NewSignal("10")
	query := ui.NewSignal("draft")
	numChanges := 0
	submits := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12), s.Gap(8)).Children(func() {
			input.NumberInput(num, input.NumberOptions{
				Label:    prop.Str("Count"),
				Step:     "1",
				Scrub:    true,
				OnChange: func(string) { numChanges++ },
			})
			input.ActionInput(query, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Query")},
				Action:   prop.Str("Send"),
				OnSubmit: func(string) { submits++ },
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	numInfo, ok := h.AccessByRole(ui.RoleTextField, "Count")
	if !ok {
		t.Fatal("Count field missing")
	}
	sendInfo, ok := h.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("Send button missing")
	}
	numPt := ui.Point{X: numInfo.Bounds.X + 16, Y: numInfo.Bounds.Y + numInfo.Bounds.H/2}
	sendPt := ui.Point{X: sendInfo.Bounds.X + sendInfo.Bounds.W/2, Y: sendInfo.Bounds.Y + sendInfo.Bounds.H/2}

	// Press primary on NumberInput display slot, move to sibling Send button,
	// press secondary button (no context menu) to transfer SDK capture, then
	// release primary.
	h.PressButton(numPt, 0, 1)
	h.MoveTo(sendPt)
	beforeSteal := num.Peek()
	beforeStealChanges := numChanges
	h.PressButton(sendPt, 1, 1)
	h.ReleaseButton(sendPt, 0)
	h.ReleaseButton(sendPt, 1)

	// Active scrub must be retired cleanly: moving pointer now produces zero steps.
	h.MoveTo(ui.Point{X: numPt.X + 40, Y: numPt.Y})
	if num.Peek() != beforeSteal || numChanges != beforeStealChanges {
		t.Fatalf("NumberInput scrub stayed stuck after capture loss: before=%q after=%q", beforeSteal, num.Peek())
	}

	// Subsequent Space activation and normal click on Send must each submit once.
	beforeActions := submits
	for range 6 {
		h.Key(0, ui.KeyTab)
		if h.Focused("Send") {
			break
		}
	}
	if !h.Focused("Send") {
		t.Fatal("could not focus Send button via Tab")
	}
	h.Key(0, ui.KeySpace)
	if submits != beforeActions+1 {
		t.Fatalf("Space activation after capture transfer failed: submits=%d want %d", submits, beforeActions+1)
	}
	if err := h.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if submits != beforeActions+2 {
		t.Fatalf("normal primary click after capture transfer failed: submits=%d want %d", submits, beforeActions+2)
	}
}

func TestZeroValueCodeInputStateSubscribesBeforeResizeAndSetCells(t *testing.T) {
	var st input.CodeInputState
	watchedValue := ""
	watchedComplete := false

	h := testkit.New(t, func() {
		ui.Watch(st.Value, func(v, _ string) { watchedValue = v })
		ui.Watch(st.Complete, func(c, _ bool) { watchedComplete = c })
		input.CodeInput(&st, input.CodeInputOptions{Label: prop.Str("OTP")})
	}, testkit.WithSize(360, 100))
	h.SetLocale("en")

	countCells := func() int {
		n := 0
		for _, node := range h.Access().Nodes {
			if node.Role == ui.RoleTextField {
				n++
			}
		}
		return n
	}

	if countCells() != 0 || watchedValue != "" || watchedComplete {
		t.Fatalf("initial zero-value state unexpected: cells=%d val=%q complete=%v", countCells(), watchedValue, watchedComplete)
	}

	st.SetCells([]string{"1", "2"})
	h.Frame()
	if countCells() != 2 || watchedValue != "12" || !watchedComplete {
		t.Fatalf("SetCells on zero-value state did not notify mounted slots/watchers: cells=%d val=%q complete=%v", countCells(), watchedValue, watchedComplete)
	}

	st.Resize(0)
	h.Frame()
	if countCells() != 0 || watchedValue != "" || watchedComplete {
		t.Fatalf("Resize(0) did not clear slots/watchers: cells=%d val=%q complete=%v", countCells(), watchedValue, watchedComplete)
	}

	st.Resize(4)
	h.Frame()
	if countCells() != 4 || watchedValue != "" || watchedComplete {
		t.Fatalf("Resize(4) did not mount 4 empty slots: cells=%d val=%q complete=%v", countCells(), watchedValue, watchedComplete)
	}
}

func TestCodeInputDeferredPostRespectsHostWritesFocusMoveAndIME(t *testing.T) {
	t.Run("host SetCell before Post preserves different and same-value writes", func(t *testing.T) {
		st := input.NewCodeInput(4)
		hookMode := ""
		h := testkit.New(t, func() {
			ui.Watch(func() string { return st.Cell(0) }, func(v, _ string) {
				switch hookMode {
				case "diff":
					if v == "1" {
						hookMode = ""
						st.SetCell(0, "AB")
					}
				case "same":
					if v == "2" {
						hookMode = ""
						st.SetCell(0, "2")
					}
				}
			})
			input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("PIN")})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		if err := h.Click("PIN, digit 1"); err != nil {
			t.Fatal(err)
		}
		hookMode = "diff"
		h.Type("1")
		h.Frame()
		if st.Cell(0) != "AB" {
			t.Fatalf("stale Post normalized host SetCell(0, AB): got %q", st.Cell(0))
		}
		if !h.Focused("PIN, digit 1") {
			t.Fatal("stale Post moved focus after host SetCell(0, AB)")
		}

		// Clear cell 0 and test same-value host SetCell(0, "2") before Post.
		st.Clear()
		h.Frame()
		if err := h.Click("PIN, digit 1"); err != nil {
			t.Fatal(err)
		}
		hookMode = "same"
		h.Type("2")
		h.Frame()
		if st.Cell(0) != "2" || !h.Focused("PIN, digit 1") {
			t.Fatalf("stale Post moved focus after same-value host SetCell: val=%q focused1=%v focused2=%v",
				st.Cell(0), h.Focused("PIN, digit 1"), h.Focused("PIN, digit 2"))
		}
	})

	t.Run("focus move before Post normalizes invalid text without stealing focus", func(t *testing.T) {
		st := input.NewCodeInput(4)
		var outsideBtn ui.Element
		armFocusMove := false
		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Watch(func() string { return st.Cell(0) }, func(v, _ string) {
					if armFocusMove && v != "" {
						armFocusMove = false
						outsideBtn.Focus()
					}
				})
				input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("PIN")})
				outsideBtn = ui.Button("Outside")
			})
		}, testkit.WithSize(320, 140))
		h.SetLocale("en")

		if err := h.Click("PIN, digit 1"); err != nil {
			t.Fatal(err)
		}
		armFocusMove = true
		h.Type("x")
		h.Frame()
		if st.Cell(0) != "" {
			t.Fatalf("invalid natively-typed text was not normalized after focus move: got %q", st.Cell(0))
		}
		if !h.Focused("Outside") {
			t.Fatal("normalization stole focus back from Outside")
		}

		// Valid digit with focus move before Post keeps digit and does not steal focus.
		if err := h.Click("PIN, digit 1"); err != nil {
			t.Fatal(err)
		}
		armFocusMove = true
		h.Type("7")
		h.Frame()
		if st.Cell(0) != "7" || !h.Focused("Outside") {
			t.Fatalf("valid edit after focus move failed: cell0=%q focusedOutside=%v", st.Cell(0), h.Focused("Outside"))
		}
	})

	t.Run("host SetCell during deferred IME invalidates stale deferred edit", func(t *testing.T) {
		st := input.NewCodeInput(4)
		h := testkit.New(t, func() {
			input.CodeInput(st, input.CodeInputOptions{Label: prop.Str("PIN")})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		if err := h.Click("PIN, digit 1"); err != nil {
			t.Fatal(err)
		}
		h.Compose("3", 1)
		st.SetCell(0, "9")
		h.Compose("", 0)
		h.Frame()
		if st.Cell(0) != "9" || !h.Focused("PIN, digit 1") {
			t.Fatalf("IME end after host SetCell clobbered host value or focus: cell0=%q focused1=%v", st.Cell(0), h.Focused("PIN, digit 1"))
		}
	})
}

func TestNumberInputSameBatchOwnerAndLimitsSwap(t *testing.T) {
	for _, tc := range []struct {
		name      string
		valA      string
		valB      string
		wantFrame string
		wantStep  string
		wantNow   float64
	}{
		{name: "unequal-values", valA: "5", valB: "1.5", wantFrame: "1.50", wantStep: "1.75", wantNow: 1.5},
		{name: "equal-values", valA: "1", valB: "1", wantFrame: "1.00", wantStep: "1.25", wantNow: 1.0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal(0)
			sigA := ui.NewSignal(tc.valA)
			sigB := ui.NewSignal(tc.valB)

			h := testkit.New(t, func() {
				ui.DynamicOn(sel.Get, func(idx int) {
					if idx == 0 {
						input.NumberInput(sigA, input.NumberOptions{
							Label: prop.Str("Metric"),
							Min:   "0",
							Max:   "10",
							Step:  "1",
						})
						return
					}
					input.NumberInput(sigB, input.NumberOptions{
						Label: prop.Str("Metric"),
						Min:   "0.00",
						Max:   "2.00",
						Step:  "0.25",
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			sel.Set(1)
			h.Frame()

			info, ok := h.AccessByRole(ui.RoleTextField, "Metric")
			if !ok {
				t.Fatal("Metric field missing after swap")
			}
			if info.Value != tc.wantFrame || info.Invalid {
				t.Fatalf("Frame 1 after same-batch swap: value=%q invalid=%v want=%q", info.Value, info.Invalid, tc.wantFrame)
			}
			if info.Min != 0 || info.Max != 2 || info.Now != tc.wantNow {
				t.Fatalf("accessible Range did not adopt B limits: min=%v max=%v now=%v", info.Min, info.Max, info.Now)
			}

			if err := h.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if sigB.Peek() != tc.wantStep || sigA.Peek() != tc.valA {
				t.Fatalf("first step used stale step/owner: sigA=%q sigB=%q want=%q", sigA.Peek(), sigB.Peek(), tc.wantStep)
			}
		})
	}
}

func TestNumberInputDisplaySlotSuppressesRollWhenOffscreenHiddenOrInactive(t *testing.T) {
	t.Run("initially offscreen emits zero frames and shows final text", func(t *testing.T) {
		val := ui.NewSignal("10")
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(280), s.Height(100)).Children(func() {
				ui.Box().Style(s.Height(400))
				input.NumberInput(val, input.NumberOptions{Label: prop.Str("Far"), Step: "1"})
			})
		}, testkit.WithSize(300, 120))
		h.SetLocale("en")
		h.SettleMotion(time.Second)

		val.Set("11")
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("offscreen NumberInput started rolling: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		scroll.ScrollTo(0, 380)
		h.Frame()
		if info, ok := h.AccessByRole(ui.RoleTextField, "Far"); !ok || info.Value != "11" {
			t.Fatalf("offscreen NumberInput did not show updated value on scroll-in: %+v", info)
		}
	})

	t.Run("hidden ancestor emits zero frames and shows final text", func(t *testing.T) {
		val := ui.NewSignal("10")
		hidden := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Hidden(hidden).Children(func() {
				input.NumberInput(val, input.NumberOptions{Label: prop.Str("HiddenNum"), Step: "1"})
			})
		}, testkit.WithSize(300, 120))
		h.SetLocale("en")
		h.SettleMotion(time.Second)

		val.Set("12")
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("hidden NumberInput started rolling: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		hidden.Set(false)
		h.Frame()
		if info, ok := h.AccessByRole(ui.RoleTextField, "HiddenNum"); !ok || info.Value != "12" {
			t.Fatalf("hidden NumberInput did not show updated value on reveal: %+v", info)
		}
	})

	t.Run("window deactivation stops active roll immediately", func(t *testing.T) {
		val := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(8)).Children(func() {
				input.NumberInput(val, input.NumberOptions{Label: prop.Str("LiveNum"), Step: "1"})
			})
		}, testkit.WithSize(300, 120))
		h.SetLocale("en")
		h.SettleMotion(time.Second)

		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("expected Increase to start rolling")
		}
		h.SetWindowActive(false)
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("inactive window kept NumberInput rolling: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		val.Set("12")
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("inactive window started new NumberInput roll: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		h.SetWindowActive(true)
		h.Frame()
		if info, ok := h.AccessByRole(ui.RoleTextField, "LiveNum"); !ok || info.Value != "12" {
			t.Fatalf("reactivated NumberInput did not show updated value: %+v", info)
		}
	})
}

func TestDisabledProbeDefersShowUnmountOutOfDraw(t *testing.T) {
	query := ui.NewSignal("hello")
	num := ui.NewSignal("5")
	parentDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(8), s.Gap(8)).Disabled(parentDisabled).Children(func() {
			input.SearchInput(query, input.SearchOptions{Label: prop.Str("Search")})
			input.NumberInput(num, input.NumberOptions{Label: prop.Str("Qty"), Step: "1"})
		})
	}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Start editing Qty, then rapidly disable and release ancestor.
	qtyInfo, _ := h.AccessByRole(ui.RoleTextField, "Qty")
	h.ClickAt(ui.Point{X: qtyInfo.Bounds.X + 10, Y: qtyInfo.Bounds.Y + qtyInfo.Bounds.H/2})
	h.Type("9")

	parentDisabled.Set(true)
	h.Frame()
	// Draw must not synchronously unmount sibling Show branches mid-paint;
	// Frame 2 applies the posted snapshot and settles with zero further requests.
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
		t.Fatal("Clear search did not hide after posted disabled snapshot")
	}
	if h.FrameRequested() {
		t.Fatal("disabled SearchInput/NumberInput kept requesting frames after settling")
	}

	// Rapid re-enable makes controls immediately usable again.
	parentDisabled.Set(false)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
		t.Fatal("Clear search did not reappear after re-enable")
	}
	if err := h.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "" {
		t.Fatalf("Clear search did not work after re-enable: query=%q", query.Peek())
	}
}

func TestActionInputIconOnlyContentAndTooltip(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		name := "text-and-icon"
		if iconOnly {
			name = "icon-only"
		}
		t.Run(name, func(t *testing.T) {
			val := ui.NewSignal("hello")
			submits := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
					input.ActionInput(val, input.ActionInputOptions{
						Input:    input.Options{Label: prop.Str("Message")},
						Action:   prop.Str("Send"),
						Icon:     icons.Mail,
						IconOnly: iconOnly,
						OnSubmit: func(string) { submits++ },
					})
				})
			}, testkit.WithSize(340, 100))

			btn, ok := h.AccessByRole(ui.RoleButton, "Send")
			if !ok {
				t.Fatalf("Send button missing when iconOnly=%v", iconOnly)
			}
			if iconOnly && btn.Bounds.W > 40 {
				t.Fatalf("IconOnly=true button stayed wide: %v", btn.Bounds.W)
			}
			if !iconOnly && btn.Bounds.W < 40 {
				t.Fatalf("IconOnly=false button stayed narrow: %v", btn.Bounds.W)
			}
			if iconOnly && btn.Description != "Send" {
				t.Fatalf("IconOnly=true missing tooltip description: %+v", btn)
			}
			if !iconOnly && btn.Description != "" {
				t.Fatalf("IconOnly=false unexpectedly kept tooltip description: %+v", btn)
			}
			h.MoveTo(ui.Point{X: 1, Y: 1})
			h.Advance(time.Second)
			h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			h.Advance(time.Second)
			_, hasTooltip := h.AccessByRole(ui.RoleTooltip, "")
			if iconOnly != hasTooltip {
				t.Fatalf("IconOnly=%v tooltip popup mismatch: hasTooltip=%v", iconOnly, hasTooltip)
			}
			if err := h.Click("Send"); err != nil {
				t.Fatal(err)
			}
			if submits != 1 {
				t.Fatalf("Send click failed: submits=%d", submits)
			}
		})
	}
}

func TestNumberInputRTLPhysicalHorizontalScrub(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scale float32
		dragX float32
		want  string
	}{
		{name: "unscaled-right-increases", scale: 1, dragX: 24, want: "13"},
		{name: "unscaled-left-decreases", scale: 1, dragX: -16, want: "8"},
		{name: "scaled-2x-right-increases", scale: 2, dragX: 32, want: "12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal("10")
			h := testkit.New(t, func() {
				box := ui.Column().Style(s.Width(180), s.Padding(12)).Direction(ui.RightToLeft)
				if tc.scale != 1 {
					box.Style(s.Pose(s.Transform{ScaleX: tc.scale, ScaleY: tc.scale, OriginX: s.Frac(0), OriginY: s.Frac(0)}))
				}
				box.Children(func() {
					input.NumberInput(val, input.NumberOptions{
						Label: prop.Str("RTLCount"),
						Step:  "1",
						Scrub: true,
					})
				})
			}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			field, ok := h.AccessByRole(ui.RoleTextField, "RTLCount")
			if !ok {
				t.Fatal("RTLCount field missing")
			}
			cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
			h.Press(ui.Point{X: cx, Y: cy}, 0)
			h.MoveTo(ui.Point{X: cx + tc.dragX, Y: cy})
			h.Release(ui.Point{X: cx + tc.dragX, Y: cy})
			if val.Peek() != tc.want {
				t.Fatalf("RTL physical scrub drag=%v scale=%v: got %q want %q", tc.dragX, tc.scale, val.Peek(), tc.want)
			}
		})
	}
}

func TestActionInputNativeOnSubmitPrecedenceAndIME(t *testing.T) {
	val := ui.NewSignal("query")
	busy := ui.NewSignal(false)
	nativeSubmits := 0
	var actionSubmits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
			ed := input.ActionInput(val, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Search")},
				Action:   prop.Str("Run"),
				Busy:     busy.Get,
				OnSubmit: func(v string) { actionSubmits = append(actionSubmits, v) },
			})
			ed.OnSubmit(func() { nativeSubmits++ })
		})
	}, testkit.WithSize(340, 100))

	if err := h.Click("Search"); err != nil {
		t.Fatal(err)
	}

	// While IME composing, Enter chooses candidate and triggers neither callback.
	h.Compose("ni", 2)
	h.Key(0, ui.KeyEnter)
	if nativeSubmits != 0 || len(actionSubmits) != 0 {
		t.Fatalf("IME candidate Enter fired callbacks: native=%d action=%v", nativeSubmits, actionSubmits)
	}
	h.Compose("", 0)

	// Unmodified Enter and Shift+Enter are consumed by chained native
	// TextInputElement.OnSubmit before ActionInput's outer frame OnKey runs.
	h.Key(0, ui.KeyEnter)
	if nativeSubmits != 1 || len(actionSubmits) != 0 {
		t.Fatalf("unmodified Enter precedence mismatch: native=%d action=%v", nativeSubmits, actionSubmits)
	}
	h.Key(ui.Shift, ui.KeyEnter)
	if nativeSubmits != 2 || len(actionSubmits) != 0 {
		t.Fatalf("Shift+Enter precedence mismatch with chained native OnSubmit: native=%d action=%v", nativeSubmits, actionSubmits)
	}

	// Clicking the attached button always invokes ActionInputOptions.OnSubmit.
	if err := h.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if nativeSubmits != 2 || !slices.Equal(actionSubmits, []string{"query"}) {
		t.Fatalf("button click should invoke ActionInputOptions.OnSubmit: native=%d action=%v", nativeSubmits, actionSubmits)
	}

	// Busy blocks ActionInput action while leaving native editor editable.
	runBtn, ok := h.AccessByRole(ui.RoleButton, "Run")
	if !ok {
		t.Fatal("Run button missing")
	}
	runPt := ui.Point{X: runBtn.Bounds.X + runBtn.Bounds.W/2, Y: runBtn.Bounds.Y + runBtn.Bounds.H/2}
	busy.Set(true)
	h.Frame()
	h.ClickAt(runPt)
	if len(actionSubmits) != 1 {
		t.Fatalf("Busy button fired action: %v", actionSubmits)
	}
	if err := h.Click("Search"); err != nil {
		t.Fatal(err)
	}
	h.Type("2")
	if val.Peek() != "query2" {
		t.Fatalf("Busy blocked typing in ActionInput editor: val=%q", val.Peek())
	}
}
