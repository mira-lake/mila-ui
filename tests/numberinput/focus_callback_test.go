package numberinput_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestAutoValueResetRespectsHostFocus(t *testing.T) {
	t.Run("preserves host destination focus", func(t *testing.T) {
		val := ui.NewSignal("custom-branch")
		var dest ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("main"),
					BadgeLabel: prop.Str("Auto"),
					OnChange: func(v string) {
						if v == "" {
							dest.Focus()
						}
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Reset to auto")
		h.SettleFrames(2)
		if !h.Focused("Destination") {
			t.Fatalf("reset clobbered host destination focus: destFocused=%v branchFocused=%v",
				h.Focused("Destination"), h.Focused("Branch"))
		}
	})

	t.Run("preserves host overlay focus", func(t *testing.T) {
		val := ui.NewSignal("custom-branch")
		showPop := ui.NewSignal(false)
		var anchor ui.Element
		var popBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("main"),
					BadgeLabel: prop.Str("Auto"),
					OnChange: func(v string) {
						if v == "" {
							showPop.Set(true)
							ui.Flush()
							if popBtn.Valid() {
								popBtn.Focus()
							}
						}
					},
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showPop, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						popBtn = button.Button("Overlay action", button.Options{})
					})
				})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Reset to auto")
		h.SettleFrames(2)
		if !h.Focused("Overlay action") {
			t.Fatalf("reset clobbered overlay focus: overlayFocused=%v branchFocused=%v",
				h.Focused("Overlay action"), h.Focused("Branch"))
		}
	})

	t.Run("normal reset returns focus to display trigger", func(t *testing.T) {
		val := ui.NewSignal("custom-branch")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("main"),
					BadgeLabel: prop.Str("Auto"),
				})
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Reset to auto")
		h.SettleFrames(2)
		if !h.Focused("Branch") {
			t.Fatal("normal reset did not return focus to display trigger")
		}
	})
}

func TestAutoValueSubmitNormalizationRespectsHostFocusAndGuards(t *testing.T) {
	t.Run("seed normalization with host dest focus still fires OnSubmit", func(t *testing.T) {
		val := ui.NewSignal("seed")
		var dest ui.Element
		var changes, submits []string

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("auto-default"),
					BadgeLabel: prop.Str("Auto"),
					SeedText:   prop.Str("seed"),
					OnChange: func(v string) {
						changes = append(changes, v)
						dest.Focus()
					},
					OnSubmit: func(v string) {
						submits = append(submits, v)
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Branch")
		h.Frame()
		if len(changes) != 0 {
			t.Fatalf("entering edit fired unexpected OnChange: %v", changes)
		}

		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)

		if val.Peek() != "" {
			t.Fatalf("value = %q, want empty", val.Peek())
		}
		if !slices.Equal(changes, []string{""}) {
			t.Fatalf("changes = %v, want [\"\"]", changes)
		}
		if !slices.Equal(submits, []string{""}) {
			t.Fatalf("submits = %v, want [\"\"] (destFocused=%v branchFocused=%v)",
				submits, h.Focused("Destination"), h.Focused("Branch"))
		}
		if !h.Focused("Destination") || h.Focused("Branch") {
			t.Fatalf("unexpected focus after submit normalization: destFocused=%v branchFocused=%v",
				h.Focused("Destination"), h.Focused("Branch"))
		}
	})

	t.Run("seed normalization disabling ancestor still blocks OnSubmit", func(t *testing.T) {
		val := ui.NewSignal("seed")
		disabled := ui.NewSignal(false)
		var changes, submits []string

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Column().Disabled(disabled).Children(func() {
					numberinput.AutoValue(val, numberinput.AutoValueOptions{
						Label:      prop.Str("Branch"),
						AutoValue:  prop.Str("auto-default"),
						BadgeLabel: prop.Str("Auto"),
						SeedText:   prop.Str("seed"),
						OnChange: func(v string) {
							changes = append(changes, v)
							disabled.Set(true)
						},
						OnSubmit: func(v string) {
							submits = append(submits, v)
						},
					})
				})
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Branch")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)

		if !slices.Equal(changes, []string{""}) {
			t.Fatalf("changes = %v, want [\"\"]", changes)
		}
		if len(submits) != 0 {
			t.Fatalf("OnSubmit fired despite ancestor disabled in OnChange: submits=%v", submits)
		}
	})

	t.Run("seed normalization host override still blocks OnSubmit", func(t *testing.T) {
		val := ui.NewSignal("seed")
		var changes, submits []string

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("auto-default"),
					BadgeLabel: prop.Str("Auto"),
					SeedText:   prop.Str("seed"),
					OnChange: func(v string) {
						changes = append(changes, v)
						val.Set("host-override")
					},
					OnSubmit: func(v string) {
						submits = append(submits, v)
					},
				})
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Branch")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)

		if !slices.Equal(changes, []string{""}) || val.Peek() != "host-override" {
			t.Fatalf("unexpected state after host override: changes=%v value=%q", changes, val.Peek())
		}
		if len(submits) != 0 {
			t.Fatalf("OnSubmit fired despite host value override in OnChange: submits=%v", submits)
		}
	})

	for _, tc := range []struct {
		name      string
		flush     bool
		focusDest bool
	}{
		{"hidden-only", false, false},
		{"hidden-with-flush", true, false},
		{"hidden-with-dest-focus", false, true},
		{"hidden-with-flush-and-dest-focus", true, true},
	} {
		t.Run("seed normalization hiding ancestor blocks OnSubmit/"+tc.name, func(t *testing.T) {
			val := ui.NewSignal("seed")
			hidden := ui.NewSignal(false)
			var dest ui.Element
			var changes, submits []string

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Column().Hidden(hidden).Children(func() {
						numberinput.AutoValue(val, numberinput.AutoValueOptions{
							Label:      prop.Str("Branch"),
							AutoValue:  prop.Str("auto-default"),
							BadgeLabel: prop.Str("Auto"),
							SeedText:   prop.Str("seed"),
							OnChange: func(v string) {
								changes = append(changes, v)
								hidden.Set(true)
								if tc.flush {
									ui.Flush()
								}
								if tc.focusDest {
									dest.Focus()
								}
							},
							OnSubmit: func(v string) {
								submits = append(submits, v)
							},
						})
					})
					dest = button.Button("Destination", button.Options{})
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustClick("Branch")
			h.Frame()
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)

			if !slices.Equal(changes, []string{""}) {
				t.Fatalf("changes = %v, want [\"\"]", changes)
			}
			if len(submits) != 0 {
				t.Fatalf("OnSubmit fired despite ancestor hidden in OnChange: submits=%q", submits)
			}
			if tc.focusDest && !h.Focused("Destination") {
				t.Fatalf("Destination lost focus after hiding ancestor: destFocused=%v", h.Focused("Destination"))
			}
		})
	}

	for _, focusDest := range []bool{false, true} {
		name := "intermediate host value via Flush then revert to Auto blocks OnSubmit"
		if focusDest {
			name += " with dest focus"
		}
		t.Run(name, func(t *testing.T) {
			val := ui.NewSignal("seed")
			var dest ui.Element
			var changes, submits []string

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					numberinput.AutoValue(val, numberinput.AutoValueOptions{
						Label:      prop.Str("Branch"),
						AutoValue:  prop.Str("auto-default"),
						BadgeLabel: prop.Str("Auto"),
						SeedText:   prop.Str("seed"),
						OnChange: func(v string) {
							changes = append(changes, v)
							val.Set("other")
							ui.Flush()
							val.Set("")
							if focusDest {
								dest.Focus()
							}
						},
						OnSubmit: func(v string) {
							submits = append(submits, v)
						},
					})
					dest = button.Button("Destination", button.Options{})
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustClick("Branch")
			h.Frame()
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)

			if !slices.Equal(changes, []string{""}) || val.Peek() != "" {
				t.Fatalf("unexpected state: changes=%v value=%q", changes, val.Peek())
			}
			if len(submits) != 0 {
				t.Fatalf("stale OnSubmit fired after intermediate host adoption: submits=%q", submits)
			}
			if focusDest && !h.Focused("Destination") {
				t.Fatalf("Destination lost focus: destFocused=%v", h.Focused("Destination"))
			}
		})
	}

	t.Run("same-value write in OnChange still fires OnSubmit once", func(t *testing.T) {
		val := ui.NewSignal("seed")
		var dest ui.Element
		var submits []string

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				numberinput.AutoValue(val, numberinput.AutoValueOptions{
					Label:      prop.Str("Branch"),
					AutoValue:  prop.Str("auto-default"),
					BadgeLabel: prop.Str("Auto"),
					SeedText:   prop.Str("seed"),
					OnChange: func(string) {
						val.Set("")
						ui.Flush()
						dest.Focus()
					},
					OnSubmit: func(v string) {
						submits = append(submits, v)
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Branch")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)

		if !slices.Equal(submits, []string{""}) {
			t.Fatalf("submits = %v, want [\"\"]", submits)
		}
		if !h.Focused("Destination") {
			t.Fatalf("Destination did not keep focus: destFocused=%v", h.Focused("Destination"))
		}
	})
}

func runStepperFocusCallbackSuite(t *testing.T, label string, mount func(val *ui.Signal[string], onChange func(string))) {
	t.Run("pointer step preserves host destination focus", func(t *testing.T) {
		val := ui.NewSignal("5")
		var dest ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				mount(val, func(string) {
					dest.Focus()
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Increase")
		h.SettleFrames(2)
		if val.Peek() != "6" {
			t.Fatalf("value = %q, want 6", val.Peek())
		}
		if !h.Focused("Destination") {
			t.Fatalf("pointer stepper clobbered host destination focus: destFocused=%v fieldFocused=%v",
				h.Focused("Destination"), h.Focused(label))
		}
	})

	t.Run("pointer step preserves host overlay focus", func(t *testing.T) {
		val := ui.NewSignal("5")
		showPop := ui.NewSignal(false)
		var anchor ui.Element
		var popBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				mount(val, func(string) {
					showPop.Set(true)
					ui.Flush()
					if popBtn.Valid() {
						popBtn.Focus()
					}
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showPop, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						popBtn = button.Button("Overlay action", button.Options{})
					})
				})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Increase")
		h.SettleFrames(2)
		if !h.Focused("Overlay action") {
			t.Fatalf("pointer stepper clobbered overlay focus: overlayFocused=%v fieldFocused=%v",
				h.Focused("Overlay action"), h.Focused(label))
		}
	})

	for _, tc := range []struct {
		name      string
		initial   string
		button    string
		wantValue string
	}{
		{"keyboard-upper-limit", "9", "Increase", "10"},
		{"keyboard-lower-limit", "1", "Decrease", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal(tc.initial)
			var dest ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					mount(val, func(string) {
						dest.Focus()
					})
					dest = button.Button("Destination", button.Options{})
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			for range 6 {
				if h.Focused(tc.button) {
					break
				}
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused(tc.button) {
				t.Fatalf("failed to tab-focus %s", tc.button)
			}

			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if val.Peek() != tc.wantValue {
				t.Fatalf("value = %q, want %s", val.Peek(), tc.wantValue)
			}
			if !h.Focused("Destination") {
				t.Fatalf("keyboard limit stepper clobbered host destination focus: destFocused=%v fieldFocused=%v",
					h.Focused("Destination"), h.Focused(label))
			}
		})
	}

	t.Run("normal pointer and keyboard limit behavior", func(t *testing.T) {
		val := ui.NewSignal("8")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				mount(val, nil)
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Increase")
		h.SettleFrames(2)
		if val.Peek() != "9" || !h.Focused(label) {
			t.Fatalf("pointer click: value=%q fieldFocused=%v", val.Peek(), h.Focused(label))
		}

		for range 6 {
			if h.Focused("Increase") {
				break
			}
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Increase") {
			t.Fatal("failed to tab-focus Increase")
		}
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if val.Peek() != "10" || !h.Focused(label) {
			t.Fatalf("keyboard upper limit: value=%q fieldFocused=%v", val.Peek(), h.Focused(label))
		}
	})
}

func TestNumberInputStepperRespectsHostFocus(t *testing.T) {
	runStepperFocusCallbackSuite(t, "Count", func(val *ui.Signal[string], onChange func(string)) {
		numberinput.NumberInput(val, numberinput.NumberOptions{
			Label:    prop.Str("Count"),
			Min:      "0",
			Max:      "10",
			Step:     "1",
			OnChange: onChange,
		})
	})
}

func TestDecimalInputStepperRespectsHostFocus(t *testing.T) {
	runStepperFocusCallbackSuite(t, "Amount", func(val *ui.Signal[string], onChange func(string)) {
		numberinput.DecimalInput(val, numberinput.DecimalInputOptions{
			Label:    prop.Str("Amount"),
			Min:      "0",
			Max:      "10",
			Step:     "1",
			OnChange: onChange,
		})
	})
}
