package numberinput_test

import (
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
							numberinput.NumberInput(val, numberinput.NumberOptions{
								Label:    prop.Str("Amount"),
								Step:     "1",
								OnChange: func(string) { changes++ },
							})
						} else {
							numberinput.AutoValue(val, numberinput.AutoValueOptions{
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
					field := h.MustAccessByRole(ui.RoleTextField, "Amount")
					h.ClickAt(field.Bounds.Center())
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
				numberinput.NumberInput(val, numberinput.NumberOptions{
					Label:    prop.Str("Amount"),
					Step:     "1",
					OnChange: func(string) { changes++ },
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		field := h.MustAccessByRole(ui.RoleTextField, "Amount")
		h.ClickAt(field.Bounds.Center())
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

func TestSecondaryPressCaptureTransferRetiresScrub(t *testing.T) {
	num := ui.NewSignal("10")
	query := ui.NewSignal("draft")
	numChanges := 0
	submits := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12), s.Gap(8)).Children(func() {
			numberinput.NumberInput(num, numberinput.NumberOptions{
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

	numInfo := h.MustAccessByRole(ui.RoleTextField, "Count")
	sendInfo := h.MustAccessByRole(ui.RoleButton, "Send")
	numPt := ui.Point{X: numInfo.Bounds.X + 16, Y: numInfo.Bounds.Y + numInfo.Bounds.H/2}
	sendPt := sendInfo.Bounds.Center()

	h.PressButton(numPt, 0, 1)
	h.MoveTo(sendPt)
	beforeSteal := num.Peek()
	beforeStealChanges := numChanges
	h.PressButton(sendPt, 1, 1)
	h.ReleaseButton(sendPt, 0)
	h.ReleaseButton(sendPt, 1)

	h.MoveTo(ui.Point{X: numPt.X + 40, Y: numPt.Y})
	if num.Peek() != beforeSteal || numChanges != beforeStealChanges {
		t.Fatalf("NumberInput scrub stayed stuck after capture loss: before=%q after=%q", beforeSteal, num.Peek())
	}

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
						numberinput.NumberInput(sigA, numberinput.NumberOptions{
							Label: prop.Str("Metric"),
							Min:   "0",
							Max:   "10",
							Step:  "1",
						})
						return
					}
					numberinput.NumberInput(sigB, numberinput.NumberOptions{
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
				numberinput.NumberInput(val, numberinput.NumberOptions{Label: prop.Str("Far"), Step: "1"})
			})
		}, testkit.WithSize(300, 120))
		h.SetLocale("en")
		h.SettleMotion(time.Second)

		val.Set("11")
		h.Frame()
		// The availability probe publishes its first paint after the frame.
		if h.FrameRequested() && !h.Animating() {
			h.Frame()
		}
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
				numberinput.NumberInput(val, numberinput.NumberOptions{Label: prop.Str("HiddenNum"), Step: "1"})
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
				numberinput.NumberInput(val, numberinput.NumberOptions{Label: prop.Str("LiveNum"), Step: "1"})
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

func TestNumberInputDisabledProbeDefersShowUnmountOutOfDraw(t *testing.T) {
	num := ui.NewSignal("5")
	parentDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(8), s.Gap(8)).Disabled(parentDisabled).Children(func() {
			numberinput.NumberInput(num, numberinput.NumberOptions{Label: prop.Str("Qty"), Step: "1"})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	qtyInfo := h.MustAccessByRole(ui.RoleTextField, "Qty")
	h.ClickAt(qtyInfo.Bounds.Center())
	h.Type("9")

	parentDisabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("disabled NumberInput kept requesting frames after settling")
	}

	parentDisabled.Set(false)
	h.Frame()
	h.Frame()
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if num.Peek() != "6" {
		t.Fatalf("NumberInput did not recover after re-enable: num=%q", num.Peek())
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
					numberinput.NumberInput(val, numberinput.NumberOptions{
						Label: prop.Str("RTLCount"),
						Step:  "1",
						Scrub: true,
					})
				})
			}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			field := h.MustAccessByRole(ui.RoleTextField, "RTLCount")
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
