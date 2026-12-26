package textarea_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaDisabledContract(t *testing.T) {
	t.Run("Bordered", func(t *testing.T) {
		val := ui.NewSignal("hello")
		invalid := ui.NewSignal(false)
		readOnly := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				ta := textarea.TextArea(val, textarea.Options{
					Label:    prop.Str("Notes"),
					Invalid:  invalid.Get,
					ReadOnly: readOnly.Get,
				})
				ta.OnChange(func() { fires++ })
				return ta.Element
			},
			ChurnInternal: func(h *testkit.Harness) {
				invalid.Set(true)
				readOnly.Set(true)
				h.Frame()
				readOnly.Set(false)
				invalid.Set(false)
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Notes"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("x")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Borderless", func(t *testing.T) {
		val := ui.NewSignal("draft")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				ta := textarea.TextArea(val, textarea.Options{
					Label:      prop.Str("Prompt"),
					Borderless: true,
				})
				ta.OnChange(func() { fires++ })
				return ta.Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Prompt"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("y")
				}
			},
			Fires: func() int { return fires },
		})
	})
}

func TestTextAreaDynamicOnSwapIsolatesUndoIMEAndSelection(t *testing.T) {
	sigA := ui.NewSignal("same")
	sigB := ui.NewSignal("same")
	active := ui.NewSignal(sigA)
	var changes []string
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
				ed = textarea.TextArea(sig, textarea.Options{
					Label:    prop.Str("Field Label"),
					MinLines: 2,
					MaxLines: 4,
				})
				ed.OnChange(func() {
					if sig != nil {
						changes = append(changes, sig.Peek())
					} else {
						changes = append(changes, "<nil>")
					}
				})
			})
		})
	}, testkit.WithSize(380, 220))

	if ed == nil || !ed.Valid() {
		t.Fatal("expected valid *ui.TextAreaElement")
	}

	tt.MustClick("Field Label")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if sigA.Peek() != "same!" || len(changes) != 1 || changes[0] != "same!" {
		t.Fatalf("edit on sigA failed: sigA=%q changes=%v", sigA.Peek(), changes)
	}
	tt.Compose("ime", 3)
	if !ed.Composing() {
		t.Fatal("expected active IME composition on sigA")
	}

	// Remounting via ui.DynamicOn clears IME, selection, focus, and undo history.
	active.Set(sigB)
	tt.Frame()
	if ed.Composing() {
		t.Fatal("IME composition survived ui.DynamicOn swap")
	}
	if st, en := ed.TextSelection(); st != en {
		t.Fatalf("non-empty selection survived swap: (%d,%d)", st, en)
	}
	tt.MustClick("Field Label")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if sigB.Peek() != "same" || sigA.Peek() != "same!" {
		t.Fatalf("undo leaked across swap: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}

	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("?")
	if sigB.Peek() != "same?" || len(changes) != 2 || changes[1] != "same?" {
		t.Fatalf("edit on sigB failed: sigB=%q changes=%v", sigB.Peek(), changes)
	}

	// Swapping to nil creates an isolated local fallback draft.
	active.Set(nil)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleTextField, "Field Label"); info.Value != "" {
		t.Fatalf("nil fallback value = %q, want empty", info.Value)
	}
	tt.MustClick("Field Label")
	tt.Type("local")
	if sigA.Peek() != "same!" || sigB.Peek() != "same?" {
		t.Fatalf("nil fallback mutated external signals: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}
}

func TestTextAreaNilValueAndReactiveProps(t *testing.T) {
	labelSig := ui.NewSignal("InitialLabel")
	hintSig := ui.NewSignal("InitialHint")
	roSig := ui.NewSignal(false)
	invSig := ui.NewSignal(false)
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			ed = textarea.TextArea(nil, textarea.Options{
				Label:       labelSig.Get,
				Placeholder: hintSig.Get,
				MinLines:    2,
				MaxLines:    4,
				MaxLength:   5,
				ReadOnly:    roSig.Get,
				Invalid:     invSig.Get,
			})
		})
	}, testkit.WithSize(340, 220))

	info := tt.MustAccessByRole(ui.RoleTextField, "InitialLabel")
	if info.Placeholder != "InitialHint" || info.Disabled || info.ReadOnly || info.Invalid {
		t.Fatalf("initial props failed: %+v", info)
	}

	labelSig.Set("LiveLabel")
	hintSig.Set("LiveHint")
	tt.Frame()
	info = tt.MustAccessByRole(ui.RoleTextField, "LiveLabel")
	if info.Placeholder != "LiveHint" {
		t.Fatalf("reactive placeholder = %q, want LiveHint", info.Placeholder)
	}

	tt.MustClick("LiveLabel")
	tt.Type("123456789")
	if got := tt.MustAccessByRole(ui.RoleTextField, "LiveLabel").Value; got != "12345" {
		t.Fatalf("MaxLength(5) = %q, want %q", got, "12345")
	}

	ed.SetTextSelection(0, 5)
	a, b := ed.TextSelection()
	if a != 0 || b != 5 {
		t.Fatalf("TextSelection = (%d,%d), want (0,5)", a, b)
	}
	ed.ReplaceText(0, 5, "ok")
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleTextField, "LiveLabel").Value; got != "ok" {
		t.Fatalf("ReplaceText = %q, want %q", got, "ok")
	}

	roSig.Set(true)
	invSig.Set(true)
	tt.Frame()
	info = tt.MustAccessByRole(ui.RoleTextField, "LiveLabel")
	if !info.ReadOnly || !info.Invalid {
		t.Fatalf("reactive ReadOnly/Invalid failed: %+v", info)
	}
}

func TestTextAreaDynamicNativeThemedSubtree(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	nativeSig := ui.NewSignal(lightTok.Native)
	val := ui.NewSignal("themed")

	tt := testkit.New(t, func() {
		ui.Themed(nativeSig).Children(func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				textarea.TextArea(val, textarea.Options{Label: prop.Str("Scoped")})
			})
		})
	}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

	box := tt.MustFind("Scoped")
	midX, midY := int(box.X+box.W-16), int(box.Y+box.H-16)
	gotLight := tt.Image().RGBAAt(midX, midY)
	wantLight := color.RGBA{R: lightTok.Surface.Inset.R, G: lightTok.Surface.Inset.G, B: lightTok.Surface.Inset.B, A: 255}
	if gotLight != wantLight {
		t.Fatalf("light themed interior = %v, want %v", gotLight, wantLight)
	}

	nativeSig.Set(darkTok.Native)
	tt.Frame()
	tt.Frame()
	gotDark := tt.Image().RGBAAt(midX, midY)
	wantDark := color.RGBA{R: darkTok.Surface.Inset.R, G: darkTok.Surface.Inset.G, B: darkTok.Surface.Inset.B, A: 255}
	if gotDark != wantDark {
		t.Fatalf("dark ui.Themed(signal) interior = %v, want %v", gotDark, wantDark)
	}
}

func TestTextAreaMaxLengthUTF16CodeUnits(t *testing.T) {
	for _, tc := range []struct {
		maxLen int
		input  string
		want   string
	}{
		{1, "😀a", ""},
		{2, "😀a", "😀"},
		{3, "😀a", "😀a"},
		{3, "a\nbc", "a\nb"},
	} {
		t.Run("max="+string(rune('0'+tc.maxLen)), func(t *testing.T) {
			val := ui.NewSignal("")
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
					textarea.TextArea(val, textarea.Options{
						Label:     prop.Str("Notes"),
						MaxLength: tc.maxLen,
					})
				})
			}, testkit.WithSize(340, 180))
			tt.MustClick("Notes")
			tt.Type(tc.input)
			if got := val.Peek(); got != tc.want {
				t.Fatalf("MaxLength(%d) typing %q = %q, want %q", tc.maxLen, tc.input, got, tc.want)
			}
			// Host assignments are not truncated by MaxLength.
			val.Set("host-value-longer-than-limit")
			tt.Frame()
			if got := tt.MustAccessByRole(ui.RoleTextField, "Notes").Value; got != "host-value-longer-than-limit" {
				t.Fatalf("host Set was unexpectedly truncated: %q", got)
			}
		})
	}
}

func TestTextAreaVisualStateAvoidsRedundantPaintReads(t *testing.T) {
	val := ui.NewSignal("line1\nline2\nline3\nline4")
	roSig := ui.NewSignal(false)
	invSig := ui.NewSignal(false)
	roReads, invReads := 0, 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			textarea.TextArea(val, textarea.Options{
				Label: prop.Str("Notes"),
				ReadOnly: func() bool {
					roReads++
					return roSig.Get()
				},
				Invalid: func() bool {
					invReads++
					return invSig.Get()
				},
			})
		})
	}, testkit.WithSize(340, 200))

	tt.SettleFrames(2)
	// Focus and type to force overlayCanvas DrawOver repaints; getters must not re-run.
	tt.MustClick("Notes")
	tt.Frame()
	roReads, invReads = 0, 0
	tt.Type("abc")
	tt.Frame()
	if roReads != 0 || invReads != 0 {
		t.Fatalf("typing/painting re-read host state getters: readOnly=%d invalid=%d, want 0, 0", roReads, invReads)
	}
	// Flipping Invalid updates the shared memo once (not separately for style, repaint, and DrawOver).
	invSig.Set(true)
	tt.Frame()
	if invReads > 2 {
		t.Fatalf("Invalid flip read getter %d times (expected shared state memo, not redundant reads)", invReads)
	}
}
