package numberinput_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func inputColor(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func inputContainsColor(img *image.RGBA, r ui.Rect, c s.Color) bool {
	want := inputColor(c)
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) == want {
				return true
			}
		}
	}
	return false
}

func checkOuterFocusRing(t *testing.T, h *testkit.Harness, r ui.Rect, scale float32) {
	t.Helper()
	tok := h.Tokens().Peek()
	img := h.Image()
	left, top := int(r.X*scale), int(r.Y*scale)
	right, bottom := int((r.X+r.W)*scale), int((r.Y+r.H)*scale)
	cx, cy := (left+right)/2, (top+bottom)/2
	check := func(x, y int, want s.Color) {
		t.Helper()
		if got := img.RGBAAt(x, y); got != inputColor(want) {
			t.Errorf("pixel (%d,%d) = %v, want %v around %v", x, y, got, inputColor(want), r)
		}
	}
	gap, width := int(tok.Focus.Offset*scale), int(tok.Focus.Width*scale)
	for d := 0; d <= gap+width+1; d++ {
		want := tok.Surface.Canvas
		if d == 0 {
			want = tok.Border.Control
		} else if d > gap && d <= gap+width {
			want = tok.Focus.Ring
		}
		check(cx, top-d, want)
		check(cx, bottom-1+d, want)
		check(left-d, cy, want)
		check(right-1+d, cy, want)
	}
}

func TestDecimalInputRendersVectorStepperButtons(t *testing.T) {
	val := ui.NewSignal("1.50")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			numberinput.DecimalInput(val, numberinput.DecimalInputOptions{
				Label: prop.Str("Amount"),
				Step:  "0.25",
			})
		})
	}, testkit.WithSize(320, 120))
	h.SetLocale("en")
	h.Frame()
	img := h.Image()

	for _, name := range []string{"Decrease", "Increase"} {
		btn, ok := h.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing %s stepper button", name)
		}
		if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("%s button has empty bounds %+v", name, btn.Bounds)
		}
		bg := img.RGBAAt(int(btn.Bounds.X+2), int(btn.Bounds.Y+2))
		inkPixels := 0
		for y := int(btn.Bounds.Y + 4); y < int(btn.Bounds.Y+btn.Bounds.H-4); y++ {
			for x := int(btn.Bounds.X + 4); x < int(btn.Bounds.X+btn.Bounds.W-4); x++ {
				if img.RGBAAt(x, y) != bg {
					inkPixels++
				}
			}
		}
		if inkPixels < 8 {
			t.Fatalf("%s stepper button missing rendered vector icon (inkPixels=%d)", name, inkPixels)
		}
	}

	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "1.75" {
		t.Fatalf("Increase stepped value to %q, want 1.75", val.Peek())
	}
	if err := h.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "1.50" {
		t.Fatalf("Decrease stepped value to %q, want 1.50", val.Peek())
	}
}

func TestDecimalInputFirstFrameDisplayBlurStepLocaleAndFocusRing(t *testing.T) {
	t.Run("blur normalization and stepping update display on first frame", func(t *testing.T) {
		val := ui.NewSignal("0.10")
		var changes []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				numberinput.DecimalInput(val, numberinput.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "1.00", Step: "0.05",
				}).OnChange(func() { changes = append(changes, val.Peek()) })
				ui.Button("Other")
			})
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		ed, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("inner editor missing Label from DecimalInputOptions")
		}
		h.ClickAt(ed.Bounds.Center())

		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("0.2")
		h.Key(0, ui.KeyTab)
		if h.Animating() {
			t.Fatal("blur normalization left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val.Peek() != "0.20" {
			t.Fatalf("blur normalization lagged: editor=%q value=%q", ed.Value, val.Peek())
		}

		h.ClickAt(ed.Bounds.Center())
		h.Key(ui.Ctrl, ui.KeyA)
		h.Key(0, ui.KeyBackspace)
		h.Key(0, ui.KeyTab)
		if h.Animating() {
			t.Fatal("empty-blur restore left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val.Peek() != "0.20" {
			t.Fatalf("empty blur did not restore on first frame: editor=%q value=%q", ed.Value, val.Peek())
		}

		h.ClickAt(ed.Bounds.Center())
		h.Key(0, ui.KeyUp)
		if h.Animating() {
			t.Fatal("KeyUp step left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.25" || val.Peek() != "0.25" {
			t.Fatalf("KeyUp step lagged: editor=%q value=%q", ed.Value, val.Peek())
		}

		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("Increase click left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.30" || val.Peek() != "0.30" {
			t.Fatalf("Increase click lagged: editor=%q value=%q", ed.Value, val.Peek())
		}
		if len(changes) != 3 {
			t.Fatalf("changes = %v, want 3 entries", changes)
		}
	})

	t.Run("zh-Hans stepper labels", func(t *testing.T) {
		val := ui.NewSignal("1.00")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				numberinput.DecimalInput(val, numberinput.DecimalInputOptions{Label: prop.Str("金额"), Step: "0.50"})
			})
		}, testkit.WithSize(320, 120))
		h.SetLocale("zh-Hans")
		if _, ok := h.AccessByRole(ui.RoleButton, "减少"); !ok {
			t.Fatal("missing zh-Hans decrease button label")
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "增加"); !ok {
			t.Fatal("missing zh-Hans increase button label")
		}
		if err := h.Click("增加"); err != nil {
			t.Fatal(err)
		}
		if val.Peek() != "1.50" {
			t.Fatalf("zh-Hans Increase stepped to %q, want 1.50", val.Peek())
		}
	})

	t.Run("outer focus ring on valid and invalid states", func(t *testing.T) {
		val := ui.NewSignal("1.00")
		var frameEl ui.Element
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				frameEl = numberinput.DecimalInput(val, numberinput.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "5.00", Step: "0.50",
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Frame()

		tok := h.Tokens().Peek()
		frameRect := frameEl.Bounds()
		ed, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("missing Amount editor")
		}
		h.ClickAt(ed.Bounds.Center())
		h.Frame()

		hasOuterColor := func(want s.Color) bool {
			img := h.Image()
			target := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
			midX := int(frameRect.X + frameRect.W/2)
			for dy := 1; dy <= 6; dy++ {
				y := int(frameRect.Y) - dy
				if y >= 0 && img.RGBAAt(midX, y) == target {
					return true
				}
			}
			return false
		}
		if !hasOuterColor(tok.Focus.Ring) {
			t.Fatalf("focused DecimalInput missing outer focus ring %v above %+v", tok.Focus.Ring, frameRect)
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("abc")
		h.Frame()
		if !hasOuterColor(tok.Focus.InvalidRing) {
			t.Fatalf("invalid focused DecimalInput missing outer invalid focus ring %v above %+v", tok.Focus.InvalidRing, frameRect)
		}
	})
}

func TestNumberInputFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			vNumber := ui.NewSignal("42")
			var numberEl *ui.TextInputElement

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					numberEl = numberinput.NumberInput(vNumber, numberinput.NumberOptions{
						Label:      prop.Str("ReadOnlyNumber"),
						Appearance: input.Filled,
						ReadOnly:   prop.True,
					})
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()

			tok := h.Tokens().Peek()
			compositeFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantFill := color.RGBA{R: compositeFill.R, G: compositeFill.G, B: compositeFill.B, A: 255}
			compositeEdge := theme.Composite(tok.Disabled.Border, compositeFill)
			wantEdge := color.RGBA{R: compositeEdge.R, G: compositeEdge.G, B: compositeEdge.B, A: 255}
			img := h.Image()
			rect := numberEl.Bounds()

			midX := int(rect.X + rect.W/2)
			foundBorder := false
			for dy := -2; dy <= 14; dy++ {
				y := int(rect.Y+rect.H) + dy
				if y >= 0 && y < img.Bounds().Max.Y && img.RGBAAt(midX, y) == wantEdge {
					foundBorder = true
					break
				}
			}
			if !foundBorder {
				t.Fatalf("mode=%s NumberInput (Filled+ReadOnly) missing quiet border %v near bottom of %+v", mode, wantEdge, rect)
			}

			bg := img.RGBAAt(int(rect.X+rect.W-12), int(rect.Y+rect.H/2))
			if bg != wantFill {
				t.Fatalf("mode=%s NumberInput (Filled+ReadOnly) interior = %v, want quiet disabled surface %v", mode, bg, wantFill)
			}
		})
	}
}

func TestDecimalInputUsesExactNativeStepsAndBounds(t *testing.T) {
	value := ui.NewSignal("0.10")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Price"), Min: "0.00", Max: "0.30", Step: "0.10"})
		})
	}, testkit.WithSize(390, 200))
	h.SetLocale("en")
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "0.20" {
		t.Fatalf("first step=%q", value.Peek())
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	_ = h.Click("Increase")
	if value.Peek() != "0.30" {
		t.Fatal("native maximum not respected")
	}
}

func TestDecimalInputContainsNativeControlsInOneField(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			value := ui.NewSignal("5")
			disabled := ui.NewSignal(false)
			var fieldEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(240)).Children(func() {
					fieldEl = numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
						Label: prop.Str("Quantity"),
						Min:   "0",
						Max:   "10",
					}).Disabled(disabled)
				})
			}, testkit.WithSize(390, 200), testkit.WithMode(mode))
			h.SetLocale("en")
			h.Frame()

			frame := fieldEl.Bounds()
			if frame.H != button.Medium.Height() {
				t.Fatalf("missing enclosing input face: %+v", frame)
			}
			for _, label := range []string{"Decrease", "Increase"} {
				btn, ok := h.AccessByRole(ui.RoleButton, label)
				if !ok || btn.Bounds.Y < frame.Y+3 || btn.Bounds.Y+btn.Bounds.H > frame.Y+frame.H-3 || btn.Bounds.X < frame.X+3 || btn.Bounds.X+btn.Bounds.W > frame.X+frame.W-3 {
					t.Fatalf("%s is outside the field's inset: field=%+v button=%+v", label, frame, btn.Bounds)
				}
			}
			if err := h.Click("Quantity"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyUp)
			if value.Peek() != "6" {
				t.Fatal("inset layout lost native keyboard stepping")
			}
			disabled.Set(true)
			h.Frame()
			btn, ok := h.AccessByRole(ui.RoleButton, "Increase")
			if !ok || !btn.Disabled {
				t.Fatal("disabled field left the inset action enabled")
			}
		})
	}
}

func TestNumberInputStableEditWidthAndShiftStep(t *testing.T) {
	val := ui.NewSignal("42")
	var slot ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Align(s.Center)).Children(func() {
			slot = ui.Box()
			slot.Children(func() {
				numberinput.NumberInput(val, numberinput.NumberOptions{
					Label: prop.Str("Amount"),
					Step:  "1",
					Min:   "0",
					Max:   "200",
				})
			})
		})
	}, testkit.WithSize(420, 140))

	h.Frame()
	frameBounds := slot.Bounds()
	displayW := frameBounds.W
	if displayW <= 0 {
		t.Fatalf("invalid display width %v", displayW)
	}

	h.Key(0, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyUp)
	if val.Peek() != "52" {
		t.Fatalf("Shift+Up gave %q, want 52", val.Peek())
	}
	h.Key(ui.Shift, ui.KeyDown)
	if val.Peek() != "42" {
		t.Fatalf("Shift+Down gave %q, want 42", val.Peek())
	}

	field := h.MustAccessByRole(ui.RoleTextField, "Amount")
	h.ClickAt(field.Bounds.Center())
	h.Frame()
	editW := slot.Bounds().W
	if math.Abs(float64(editW-displayW)) > 6 {
		t.Fatalf("NumberInput width jumped from %.1f to %.1f on edit mode", displayW, editW)
	}
}

func TestNumberInputBorderlessAndMiniSteppers(t *testing.T) {
	t.Run("borderless omits outer border and focus ring", func(t *testing.T) {
		numVal := ui.NewSignal("5")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(20),
				s.Gap(16),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				numberinput.NumberInput(numVal, numberinput.NumberOptions{
					Label:      prop.Str("Number borderless"),
					Appearance: input.Borderless,
					Size:       button.Mini,
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		bg := h.Image().RGBAAt(2, 2)
		if err := h.Click("Number borderless"); err != nil {
			t.Fatalf("focus Number borderless: %v", err)
		}
		h.Frame()
		node, ok := h.AccessByRole(ui.RoleTextField, "Number borderless")
		if !ok {
			t.Fatal("missing focused Number borderless")
		}
		img := h.Image()
		ringY := max(0, int(node.Bounds.Y)-2)
		sampleX := int(node.Bounds.X + node.Bounds.W*0.75)
		if got := img.RGBAAt(sampleX, ringY); got != bg {
			t.Fatalf("Number borderless painted outer focus ring pixel %+v != canvas %+v at (%d,%d)", got, bg, sampleX, ringY)
		}
		if got := img.RGBAAt(sampleX, int(node.Bounds.Y)); got != bg {
			t.Fatalf("Number borderless painted top border pixel %+v != canvas %+v at (%d,%d)", got, bg, sampleX, int(node.Bounds.Y))
		}
	})

	t.Run("mini stepper buttons stay within frame", func(t *testing.T) {
		num := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(240), s.Padding(12), s.Gap(10)).Children(func() {
				numberinput.NumberInput(num, numberinput.NumberOptions{
					Label: prop.Str("Count"),
					Size:  button.Mini,
				})
			})
		}, testkit.WithSize(280, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("zh-Hans")

		numField, ok := h.AccessByRole(ui.RoleTextField, "Count")
		if !ok {
			t.Fatal("missing Mini NumberInput display")
		}
		decBtn, ok := h.AccessByRole(ui.RoleButton, "减少")
		if !ok {
			t.Fatal("missing Mini NumberInput decrease button")
		}
		if decBtn.Bounds.H > theme.ControlHeightMini-2 || decBtn.Bounds.Y < numField.Bounds.Y-1 || decBtn.Bounds.Y+decBtn.Bounds.H > numField.Bounds.Y+numField.Bounds.H+1 {
			t.Fatalf("Mini NumberInput stepper %+v overflows frame %+v", decBtn.Bounds, numField.Bounds)
		}
	})
}

func TestNumericFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, kind := range []string{"decimal", "number", "auto"} {
		for _, scale := range []float32{1, 1.5, 2} {
			t.Run(fmt.Sprintf("%s/%g", kind, scale), func(t *testing.T) {
				var slot ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Background(tok.Surface.Canvas)
					})).Children(func() {
						value := ui.NewSignal("1")
						switch kind {
						case "decimal":
							slot = numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Draft")})
						case "number":
							slot = ui.Column().Style(s.Width(s.Fill))
							slot.Children(func() {
								numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str("Draft")})
							})
						case "auto":
							slot = numberinput.AutoValue(value, numberinput.AutoValueOptions{Label: prop.Str("Draft")})
						}
					})
				}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SetScale(scale)
				h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Draft").Bounds.Center())
				field := h.MustAccessByRole(ui.RoleTextField, "Draft")
				if !field.Focused {
					t.Fatal("input did not receive focus")
				}
				checkOuterFocusRing(t, h, slot.Bounds(), scale)
			})
		}
	}
}
