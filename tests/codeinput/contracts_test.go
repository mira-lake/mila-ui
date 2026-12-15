package codeinput_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func codeColor(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func codeContainsColor(img *image.RGBA, r ui.Rect, c s.Color) bool {
	want := codeColor(c)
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
		if got := img.RGBAAt(x, y); got != codeColor(want) {
			t.Errorf("pixel (%d,%d) = %v, want %v around %v", x, y, got, codeColor(want), r)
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

func TestCodeInputLocalePreservesEditing(t *testing.T) {
	code := codeinput.NewState(6)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(12)).Children(func() {
			codeinput.Input(code, codeinput.Options{Label: prop.Str("Code")})
		})
	}, testkit.WithSize(390, 140))
	h.SetLocale("zh-Hans")
	if err := h.Click("Code第1位"); err != nil {
		t.Fatal(err)
	}
	h.Type("1")
	h.SetLocale("en")
	if !h.Focused("Code, digit 2") {
		t.Fatal("translation replaced code focus/identity")
	}
	h.Type("2")
	if code.Value() != "12" {
		t.Fatal("language switch changed code cells")
	}
}

func TestCodeEditorRetiresCaret(t *testing.T) {
	show := ui.NewSignal(true)
	code := codeinput.NewState(2)
	const label = "Code, digit 1"
	var sibling *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Show(show, func() {
				codeinput.Input(code, codeinput.Options{Label: prop.Str("Code")})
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
	show.Set(false)
	if h.Timers() != 0 || code.Value() != "" {
		t.Fatalf("immediate retirement: timers=%d code=%q", h.Timers(), code.Value())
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
}

func TestCodeInputZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	codeState := codeinput.NewState(4)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				codeinput.Input(codeState, codeinput.Options{
					Label: prop.Str("Passcode"),
				}).Key("input-code-idle")
			})
			ui.Button("Outside focus target")
		})
	}, testkit.WithSize(440, 220))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Passcode, digit 1")
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestCodeInputFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			const label = "Code, digit 1"
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					codeinput.Input(codeinput.NewState(2), codeinput.Options{Label: prop.Str("Code")})
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SetScale(scale)
			h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
			field := h.MustAccessByRole(ui.RoleTextField, label)
			if !field.Focused {
				t.Fatal("input did not receive focus")
			}
			checkOuterFocusRing(t, h, field.Bounds, scale)
		})
	}
}

func TestCodeInputSettlesWithoutIdleWork(t *testing.T) {
	code := codeinput.NewState(6)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			codeinput.Input(code, codeinput.Options{Label: prop.Str("Code")})
		})
	}, testkit.WithSize(340, 120))

	h.Advance(time.Second)
	h.AssertBudget("resting code input idle", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
		Painted:  testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("unfocused code input kept requesting frames at rest: animating=%v frameRequested=%v", h.Animating(), h.FrameRequested())
	}
}

func BenchmarkCodeInputWarmFrame(b *testing.B) {
	code := codeinput.NewState(6)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			codeinput.Input(code, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
		})
	}, testkit.WithSize(340, 100))
	h.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		h.Frame()
	}
}

func TestCodeDynamicOnRemountIsolatesWithEqualValue(t *testing.T) {
	codeA := codeinput.NewState(3)
	codeB := codeinput.NewState(3)
	codeA.SetCells([]string{"1", "2", "3"})
	codeB.SetCells([]string{"1", "2", "3"})
	sel := ui.NewSignal(0)
	show := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Show(show, func() {
			ui.DynamicOn(sel.Get, func(idx int) {
				code := codeA
				if idx == 1 {
					code = codeB
				}
				codeinput.Input(code, codeinput.Options{Label: prop.Str("Code")})
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Code, digit 1").Bounds.Center())
	h.Key(0, ui.KeyEnd)
	h.Compose("ni", 2)
	if h.Timers() != 1 {
		t.Fatalf("expected active caret timer before remount, got %d", h.Timers())
	}
	sel.Set(1)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyZ)
	if codeA.Value() != "123" || codeB.Value() != "123" {
		t.Fatalf("remount leaked undo or IME: codeA=%q codeB=%q", codeA.Value(), codeB.Value())
	}
	show.Set(false)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("unmount leaked caret timer: %d", h.Timers())
	}
}

func TestCodeInputMultiCharDistributionAndFocusRing(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			state := codeinput.NewState(4)
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")})
				})
			}, testkit.WithSize(360, 120), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			var cell ui.AccessInfo
			for _, info := range h.AccessAll() {
				if info.Role == ui.RoleTextField && info.Focused {
					cell = info
					break
				}
			}
			if cell.Bounds.W <= 0 || !cell.Focused {
				t.Fatalf("first code cell not focused: bounds=%+v focused=%t", cell.Bounds, cell.Focused)
			}
			r := cell.Bounds
			ringArea := ui.Rect{X: r.X + 4, Y: r.Y - 8, W: r.W - 8, H: 7}
			if !codeContainsColor(h.Image(), ringArea, tok.Focus.Ring) {
				t.Fatalf("mode=%s focused code cell missing outer focus ring above %+v", mode, r)
			}

			h.Type("4829")
			if got := state.Value(); got != "4829" {
				t.Fatalf("mode=%s multi-char input gave %q, want %q", mode, got, "4829")
			}

			h.Type("7")
			if got := state.Value(); got != "4827" {
				t.Fatalf("mode=%s final-cell replacement gave %q, want %q", mode, got, "4827")
			}

			h.Key(0, ui.KeyRight)
			h.Type("65")
			if got := state.Value(); got != "4826" {
				t.Fatalf("mode=%s occupied final-cell multi-char commit gave %q, want %q", mode, got, "4826")
			}
		})
	}
}

func TestCodeStateNilZeroAndNilInputNeverPanic(t *testing.T) {
	var nilCode *codeinput.State
	var zeroCode codeinput.State

	if nilCode.Len() != 0 || nilCode.Cell(0) != "" || nilCode.Value() != "" || nilCode.Complete() {
		t.Fatal("nil State returned unexpected values")
	}
	nilCode.SetCell(0, "1")
	nilCode.SetCells([]string{"1"})
	nilCode.Resize(4)
	nilCode.Clear()
	if zeroCode.Len() != 0 || zeroCode.Value() != "" || zeroCode.Complete() {
		t.Fatal("zero-value State returned unexpected values")
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			codeinput.Input(nil, codeinput.Options{
				Label: func() string { return "NilCode" },
			})
		})
	}, testkit.WithSize(400, 120))
	h.Frame()
	if grp, ok := h.AccessByRole(ui.RoleGroup, "NilCode"); !ok || !grp.Disabled {
		t.Fatalf("nil codeinput.Input should render disabled empty group: ok=%v grp=%+v", ok, grp)
	}
}

func TestCodeInputTypingPasteBackspaceAndNoAutomaticSubmit(t *testing.T) {
	state := codeinput.NewState(6)
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
	}, testkit.WithSize(390, 150))
	h.SetLocale("zh-Hans")

	if err := h.Click("Code第1位"); err != nil {
		t.Fatal(err)
	}
	h.Type("a")
	if state.Cell(0) != "A" || !h.Focused("Code第2位") {
		t.Fatal("typing did not normalize and advance")
	}
	h.Key(0, ui.KeyBackspace)
	if state.Cell(0) != "" || !h.Focused("Code第1位") {
		t.Fatal("empty backspace did not clear and return")
	}
	if err := h.Click("Code第3位"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("ab-12 cd")
	h.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "AB12CD" || !state.Complete() {
		t.Fatalf("full paste=%q", state.Value())
	}
	if !h.Focused("Code第6位") {
		t.Fatal("paste focus not on final slot")
	}
	h.Key(0, ui.KeyEnter)
	if state.Value() != "AB12CD" {
		t.Fatal("Enter changed a completed code")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("z")
	if state.Cell(5) != "Z" {
		t.Fatal("selected final slot could not be replaced")
	}
}

func TestCodeInputRejectsInvalidPasteAndDisabledEditing(t *testing.T) {
	state := codeinput.NewState(6)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		codeinput.Input(state, codeinput.Options{Label: prop.Str("Digits")}).Disabled(disabled)
	}, testkit.WithSize(390, 150))
	h.SetLocale("zh-Hans")

	if err := h.Click("Digits第1位"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("12x456")
	h.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "" {
		t.Fatal("invalid paste was silently partially accepted")
	}
	h.SetClipboard("123456")
	h.Key(ui.Ctrl, ui.KeyV)
	disabled.Set(true)
	h.Frame()
	h.Type("9")
	h.Key(0, ui.KeyBackspace)
	if state.Value() != "123456" {
		t.Fatal("disabled code was edited")
	}
}

func TestCodeInputDisabledContractAndAncestorDisabled(t *testing.T) {
	t.Run("disabled contract", func(t *testing.T) {
		st := codeinput.NewState(4)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return codeinput.Input(st, codeinput.Options{Label: prop.Str("OTP")})
			},
		})
	})

	t.Run("ancestor disabled blocks keys and paste", func(t *testing.T) {
		state := codeinput.NewState(4)
		state.SetCells([]string{"1", "2", "", "4"})
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Disabled(disabled).Children(func() {
				codeinput.Input(state, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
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
	})
}

func TestCodeInputPasteExpansionAndInstanceIsolation(t *testing.T) {
	t.Run("6-char paste into 4-slot cell 2 distributes across 6 slots after expansion", func(t *testing.T) {
		state := codeinput.NewState(4)
		h := testkit.New(t, func() {
			codeinput.Input(state, codeinput.Options{Label: prop.Str("Code")})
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
		stateA := codeinput.NewState(4)
		stateB := codeinput.NewState(4)
		stateA.SetCells([]string{"1", "1", "1", "1"})
		stateB.SetCells([]string{"2", "2", "2", "2"})
		active := ui.NewSignal(stateA)
		h := testkit.New(t, func() {
			ui.DynamicOn(active.Get, func(st *codeinput.State) {
				codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
			})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		if err := h.Click("Code, digit 1"); err != nil {
			t.Fatal(err)
		}
		h.SetClipboard("9876")
		active.Set(stateB)
		h.Frame()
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
		stateA := codeinput.NewState(4)
		stateB := codeinput.NewState(4)
		stateA.SetCells([]string{"1", "1", "1", "1"})
		stateB.SetCells([]string{"2", "2", "2", "2"})
		showA := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(showA, func() {
				codeinput.Input(stateA, codeinput.Options{Label: prop.Str("Code A")})
			}, func() {
				codeinput.Input(stateB, codeinput.Options{Label: prop.Str("Code B")})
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

func TestZeroValueCodeInputStateSubscribesBeforeResizeAndSetCells(t *testing.T) {
	var st codeinput.State
	watchedValue := ""
	watchedComplete := false

	h := testkit.New(t, func() {
		ui.Watch(st.Value, func(v, _ string) { watchedValue = v })
		ui.Watch(st.Complete, func(c, _ bool) { watchedComplete = c })
		codeinput.Input(&st, codeinput.Options{Label: prop.Str("OTP")})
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
		st := codeinput.NewState(4)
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
			codeinput.Input(st, codeinput.Options{Label: prop.Str("PIN")})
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
		st := codeinput.NewState(4)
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
				codeinput.Input(st, codeinput.Options{Label: prop.Str("PIN")})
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
		st := codeinput.NewState(4)
		h := testkit.New(t, func() {
			codeinput.Input(st, codeinput.Options{Label: prop.Str("PIN")})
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
