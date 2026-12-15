package floatinput_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func TestFloatInputZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	floatVal := ui.NewSignal("")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				floatinput.Input(floatVal, floatinput.Options{
					Label: prop.Str("API endpoint"),
				}).Key("input-float-idle")
			})
			ui.Button("Outside focus target")
		})
	}, testkit.WithSize(440, 260))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("API endpoint")
	h.Type("https://example.invalid")
	h.MustClick("Outside focus target")
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("API endpoint")
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestFloatInputFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, kind := range []string{"inside", "notch"} {
		for _, scale := range []float32{1, 1.5, 2} {
			t.Run(fmt.Sprintf("%s/%g", kind, scale), func(t *testing.T) {
				var slot ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Background(tok.Surface.Canvas)
					})).Children(func() {
						style := floatinput.Inside
						if kind == "notch" {
							style = floatinput.Notch
						}
						slot = ui.Column().Style(s.Width(s.Fill))
						slot.Children(func() {
							floatinput.Input(ui.NewSignal("1"), floatinput.Options{Label: prop.Str("Draft"), Style: style})
						})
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

func TestFloatEditorRetirementStopsCaret(t *testing.T) {
	show := ui.NewSignal(true)
	value := ui.NewSignal("")
	readOnly := ui.NewSignal(false)
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Show(show, func() {
			ed = floatinput.Input(value, floatinput.Options{})
			ed.ReadOnly(readOnly).Label("Draft")
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
	h.MustFocus("Draft")
	h.Type("text")
	h.Compose("ni", 2)
	if !ed.Composing() || h.Timers() != 1 {
		t.Fatalf("before removal: composing=%t timers=%d", ed.Composing(), h.Timers())
	}
	show.Set(false)
	if ed.Valid() || h.Timers() != 0 || value.Peek() != "text" || readOnly.Peek() {
		t.Fatalf("after removal: valid=%t timers=%d draft=%q readOnly=%t", ed.Valid(), h.Timers(), value.Peek(), readOnly.Peek())
	}

	readOnly.Set(true)
	show.Set(true)
	h.MustFocus("Draft")
	h.Type("blocked")
	if value.Peek() != "text" || ed.Composing() || h.Timers() != 0 {
		t.Fatalf("read-only remount: draft=%q composing=%t timers=%d", value.Peek(), ed.Composing(), h.Timers())
	}
	readOnly.Set(false)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new")
	if value.Peek() != "new" || h.Timers() != 1 {
		t.Fatalf("editable remount: draft=%q timers=%d", value.Peek(), h.Timers())
	}
	h.Close()
	if h.Timers() != 0 {
		t.Fatalf("pending timers after close: %d", h.Timers())
	}
}

func TestFloatDynamicOnRemountIsolatesSelectionUndoAndComposition(t *testing.T) {
	a := ui.NewSignal("第一行")
	active := ui.NewSignal(a)
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
			ed = floatinput.Input(sig, floatinput.Options{Label: prop.Str("Name")})
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

	h.MustFocus("Name")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("Hello")
	ed.SetTextSelection(1, 4)

	b := ui.NewSignal("Hello")
	active.Set(b)
	h.Frame()
	if start, end := ed.TextSelection(); start != end || ed.Composing() {
		t.Fatalf("remount leaked selection (%d,%d) or composing=%t", start, end, ed.Composing())
	}
	ed.Focus()
	h.Key(ui.Ctrl, ui.KeyZ)
	if b.Peek() != "Hello" {
		t.Fatalf("remount inherited undo from prior owner: %q", b.Peek())
	}

	ed.SetTextSelection(1, 4)
	b.Set("World")
	if start, end := ed.TextSelection(); start != 1 || end != 4 {
		t.Fatalf("same owner lost selection (%d,%d)", start, end)
	}
	ed.SetTextSelection(1, 1)
	h.Compose("ni", 2)
	if !ed.Composing() {
		t.Fatal("composition did not start")
	}
	active.Set(a)
	h.Frame()
	if ed.Composing() || a.Peek() != "Hello" || b.Peek() != "World" {
		t.Fatalf("composition crossed remount: a=%q b=%q composing=%t", a.Peek(), b.Peek(), ed.Composing())
	}
	ed.Focus()
	h.Type("!")
	if a.Peek() != "!Hello" && a.Peek() != "Hello!" {
		t.Fatalf("new input replaced a stale range: %q", a.Peek())
	}
}

func TestFloatDynamicOnRemountIsolatesEditorsAndClearsUndo(t *testing.T) {
	sigA := ui.NewSignal("alpha")
	sigB := ui.NewSignal("beta")
	active := ui.NewSignal(sigA)
	callerDisabled := ui.NewSignal(false)
	changes := 0
	submits := 0
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
				ed = floatinput.Input(sig, floatinput.Options{Label: prop.Str("Field")})
				ed.OnChange(func() { changes++ })
				ed.OnSubmit(func() { submits++ })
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

	callerDisabled.Set(false)
	h.Frame()
	if err := h.Click("Field"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if sigB.Peek() != "beta" || sigA.Peek() != "alpha1" {
		t.Fatalf("Ctrl+Z resurrected old owner text into B: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}

	h.Key(0, ui.KeyEnd)
	h.Type("!")
	h.Key(0, ui.KeyEnter)
	if sigB.Peek() != "beta!" || sigA.Peek() != "alpha1" {
		t.Fatalf("post-remount edit targeted wrong signal: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}
	if changes < 2 || submits != 1 {
		t.Fatalf("callbacks lost after remount: changes=%d submits=%d", changes, submits)
	}
}

func TestFloatInputPurePaintAnimationBudgetAndMidFlightCancel(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style floatinput.Style
		app   input.Appearance
	}{
		{"notch-outlined", floatinput.Notch, input.Outlined},
		{"inside-outlined", floatinput.Inside, input.Outlined},
		{"notch-underlined", floatinput.Notch, input.Underlined},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					floatinput.Input(value, floatinput.Options{
						Label:      prop.Str("Project"),
						Appearance: tc.app,
						Style:      tc.style,
					})
				})
			}, testkit.WithSize(360, 140))

			h.Frame()
			if err := h.Click("Project"); err != nil {
				t.Fatal(err)
			}
			h.Frame()
			if !h.Animating() {
				t.Fatal("FloatInput did not enter steady animation after focus")
			}
			h.AssertBudget("steady float animation frame", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Frame()
				h.Frame()
			})

			h.SetWindowActive(false)
			h.Frame()
			if h.Animating() {
				t.Fatal("window deactivation did not stop FloatInput animation")
			}
		})
	}
}

func TestFloatInputInitiallyOffscreenEmitsZeroIdleFrames(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Height(600))
			floatinput.Input(value, floatinput.Options{Label: prop.Str("Offscreen")})
		})
	}, testkit.WithSize(320, 200))

	h.Frame()
	value.Set("populated-offscreen")
	h.Frame()
	if h.Animating() {
		t.Fatalf("offscreen FloatInput started animation: animating=%v", h.Animating())
	}
	h.Frame()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("offscreen FloatInput scheduled animation frames: animating=%v requested=%v", h.Animating(), h.FrameRequested())
	}
}

func TestFloatNilAndConstantClosuresNeverPanic(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			floatinput.Input(nil, floatinput.Options{
				Label: func() string { return "ConstFloat" },
				Style: floatinput.Notch,
			})
		})
	}, testkit.WithSize(400, 140))
	h.Frame()
}

func TestFloatFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			vFloatNotch := ui.NewSignal("Beta")
			vFloatInside := ui.NewSignal("Gamma")
			var floatNotchEl, floatInsideEl *ui.TextInputElement

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					floatNotchEl = floatinput.Input(vFloatNotch, floatinput.Options{
						Label:      prop.Str("ReadOnlyNotch"),
						Appearance: input.Filled,
						Style:      floatinput.Notch,
						ReadOnly:   prop.True,
					})
					floatInsideEl = floatinput.Input(vFloatInside, floatinput.Options{
						Label:      prop.Str("ReadOnlyInside"),
						Appearance: input.Filled,
						Style:      floatinput.Inside,
						ReadOnly:   prop.True,
					})
				})
			}, testkit.WithSize(360, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()

			tok := h.Tokens().Peek()
			compositeFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantFill := color.RGBA{R: compositeFill.R, G: compositeFill.G, B: compositeFill.B, A: 255}
			compositeEdge := theme.Composite(tok.Disabled.Border, compositeFill)
			wantEdge := color.RGBA{R: compositeEdge.R, G: compositeEdge.G, B: compositeEdge.B, A: 255}
			img := h.Image()

			for _, tc := range []struct {
				name string
				rect ui.Rect
			}{
				{"FloatInput(Notch)", floatNotchEl.Bounds()},
				{"FloatInput(Inside)", floatInsideEl.Bounds()},
			} {
				midX := int(tc.rect.X + tc.rect.W/2)
				foundBorder := false
				for dy := -2; dy <= 14; dy++ {
					y := int(tc.rect.Y+tc.rect.H) + dy
					if y >= 0 && y < img.Bounds().Max.Y && img.RGBAAt(midX, y) == wantEdge {
						foundBorder = true
						break
					}
				}
				if !foundBorder {
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) missing quiet border %v near bottom of %+v", mode, tc.name, wantEdge, tc.rect)
				}
				bg := img.RGBAAt(int(tc.rect.X+tc.rect.W-12), int(tc.rect.Y+tc.rect.H/2))
				if bg != wantFill {
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) interior = %v, want quiet disabled surface %v", mode, tc.name, bg, wantFill)
				}
			}
		})
	}
}

func TestFloatBorderlessOmitsOuterBorderAndFocusRing(t *testing.T) {
	floatVal := ui.NewSignal("")
	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(20),
			s.Gap(16),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Children(func() {
			floatinput.Input(floatVal, floatinput.Options{
				Label:      prop.Str("Float borderless"),
				Appearance: input.Borderless,
				Style:      floatinput.Inside,
				Error:      prop.Str("Required"),
			})
		})
	}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	bg := h.Image().RGBAAt(2, 2)
	if err := h.Click("Float borderless"); err != nil {
		t.Fatalf("focus Float borderless: %v", err)
	}
	h.Frame()
	node, ok := h.AccessByRole(ui.RoleTextField, "Float borderless")
	if !ok {
		t.Fatal("missing focused Float borderless field")
	}
	img := h.Image()
	ringY := max(0, int(node.Bounds.Y)-2)
	sampleX := int(node.Bounds.X + node.Bounds.W*0.75)
	if got := img.RGBAAt(sampleX, ringY); got != bg {
		t.Fatalf("Float borderless painted outer focus ring pixel %+v != canvas %+v at (%d,%d)", got, bg, sampleX, ringY)
	}
	if got := img.RGBAAt(sampleX, int(node.Bounds.Y)); got != bg {
		t.Fatalf("Float borderless painted top border pixel %+v != canvas %+v at (%d,%d)", got, bg, sampleX, int(node.Bounds.Y))
	}
}

func TestFloatDisabledContractAndRevealSync(t *testing.T) {
	t.Run("FloatInput", func(t *testing.T) {
		val := ui.NewSignal("abc")
		reveal := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return floatinput.Input(val, floatinput.Options{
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

	t.Run("FloatInput reveal button", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				floatinput.Input(val, floatinput.Options{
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

	t.Run("FloatInput reveal press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			swapName := "A-to-B"
			if bounceBack {
				swapName = "A-to-B-to-A"
			}
			t.Run(swapName, func(t *testing.T) {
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
							floatinput.Input(p.val, floatinput.Options{
								Label:    prop.Str("FloatPassword"),
								Password: true,
								Reveal:   p.rev,
							})
						})
					})
				}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				btn, ok := h.AccessByRole(ui.RoleButton, "Show password")
				if !ok {
					t.Fatal("missing Show password button")
				}
				pt := btn.Bounds.Center()
				h.Press(pt, 0)
				active.Set(pair{val: valB, rev: revB})
				h.Frame()
				if bounceBack {
					active.Set(pair{val: valA, rev: revA})
					h.Frame()
				}
				h.Release(pt)
				if revA.Peek() || revB.Peek() {
					t.Fatalf("stale reveal press survived %s swap: revA=%v revB=%v", swapName, revA.Peek(), revB.Peek())
				}
			})
		}
	})
}
