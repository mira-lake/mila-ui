package textarea_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaValueFuncSwapStabilityAndSessionRetirement(t *testing.T) {
	sigA := ui.NewSignal("same")
	sigB := ui.NewSignal("same")
	active := ui.NewSignal(sigA)
	callerDisabled := ui.NewSignal(false)
	var changes []string
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			input.SettingRow(input.FieldOptions{Label: prop.Str("Field Label")}, func() ui.Element {
				ed = textarea.TextArea(nil, textarea.Options{
					ValueFunc: active.Get,
					MinLines:  2,
					MaxLines:  4,
				})
				ed.OnChange(func() {
					if cur := active.Peek(); cur != nil {
						changes = append(changes, cur.Peek())
					} else {
						changes = append(changes, "<nil>")
					}
				})
				ed.Element.Disabled(callerDisabled)
				return ed.Element
			})
		})
	}, testkit.WithSize(380, 220))

	if ed == nil || !ed.Valid() {
		t.Fatal("expected concrete valid *ui.TextAreaElement")
	}
	idBefore := ed.Element.ID()

	// Edit sigA and start IME composition before swapping to sigB (same text "same" after edit or different).
	tt.MustClick("Field Label")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if sigA.Peek() != "same!" || len(changes) != 1 || changes[0] != "same!" {
		t.Fatalf("edit on sigA failed: sigA=%q changes=%v", sigA.Peek(), changes)
	}
	// Reset sigA back to "same" via host? Keep sigA="same!" and also test identical-text swap next.
	tt.Compose("ime", 3)
	if !ed.Composing() {
		t.Fatal("expected active IME composition on sigA")
	}

	// Swap A -> B: must keep same *ui.TextAreaElement ID, blur focus, clear IME, and retire undo history.
	active.Set(sigB)
	tt.Frame()
	if ed.Element.ID() != idBefore {
		t.Fatalf("TextArea element identity changed across ValueFunc swap: %d -> %d", idBefore, ed.Element.ID())
	}
	if ed.Composing() {
		t.Fatal("IME composition survived ValueFunc swap")
	}
	if tt.Focused("Field Label") {
		t.Fatal("focus was not evicted on ValueFunc owner swap")
	}
	info := tt.MustAccessByRole(ui.RoleTextField, "Field Label")
	if info.Value != "same" {
		t.Fatalf("after A->B swap value = %q, want %q", info.Value, "same")
	}

	// Focus B and press Undo: must NOT undo into A's history.
	tt.MustClick("Field Label")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if sigB.Peek() != "same" || sigA.Peek() != "same!" {
		t.Fatalf("undo leaked across ValueFunc swap: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}

	// Type into B: caller OnChange attached once before swap must still fire.
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("?")
	if sigB.Peek() != "same?" || len(changes) != 2 || changes[1] != "same?" {
		t.Fatalf("caller OnChange did not survive ValueFunc swap: sigB=%q changes=%v", sigB.Peek(), changes)
	}

	// Identical-text swap B ("same?") -> C ("same?"): must still clear undo history!
	sigC := ui.NewSignal("same?")
	active.Set(sigC)
	tt.Frame()
	tt.MustClick("Field Label")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if sigC.Peek() != "same?" {
		t.Fatalf("identical-text swap preserved prior undo stack: sigC=%q", sigC.Peek())
	}

	// Caller-owned Disabled(true) must survive ValueFunc swap without being unlocked!
	callerDisabled.Set(true)
	tt.Frame()
	active.Set(sigA)
	tt.Frame()
	if disInfo := tt.MustAccessByRole(ui.RoleTextField, "Field Label"); !disInfo.Disabled {
		t.Fatal("ValueFunc swap cleared caller-owned Disabled(true)")
	}
	callerDisabled.Set(false)
	tt.Frame()

	// Swap to nil fallback and back to sigB without panicking.
	active.Set(nil)
	tt.Frame()
	if nilInfo := tt.MustAccessByRole(ui.RoleTextField, "Field Label"); nilInfo.Value != "" {
		t.Fatalf("nil ValueFunc fallback value = %q, want empty", nilInfo.Value)
	}
	tt.MustClick("Field Label")
	tt.Type("local")
	if sigA.Peek() != "same!" || sigB.Peek() != "same?" {
		t.Fatalf("nil fallback edit mutated external signals: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
	}
	active.Set(sigB)
	tt.Frame()
	if backInfo := tt.MustAccessByRole(ui.RoleTextField, "Field Label"); backInfo.Value != "same?" {
		t.Fatalf("swap back to sigB = %q, want %q", backInfo.Value, "same?")
	}
}

func TestTextAreaNilValueStaticClosuresAndFuncPrecedence(t *testing.T) {
	disSig := ui.NewSignal(false)
	roSig := ui.NewSignal(false)
	invSig := ui.NewSignal(false)
	borderlessSig := ui.NewSignal(false)
	maxLenSig := ui.NewSignal(5)
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			// Pass nil value, constant-returning closures (0 StaticEffects!),
			// and *Func overrides returning false over static true fields.
			ed = textarea.TextArea(nil, textarea.Options{
				Label:           "StaticLabel",
				LabelFunc:       func() string { return "DynamicLabel" },
				PlaceholderFunc: func() string { return "DynamicHint" },
				SizeFunc:        func() theme.ControlSize { return theme.ControlMedium },
				MinLinesFunc:    func() int { return 2 },
				MaxLinesFunc:    func() int { return 4 },
				MaxLength:       100,
				MaxLengthFunc:   maxLenSig.Get,
				Disabled:        true,
				DisabledFunc:    disSig.Get,
				ReadOnly:        true,
				ReadOnlyFunc:    roSig.Get,
				Invalid:         true,
				InvalidFunc:     invSig.Get,
				Borderless:      true,
				BorderlessFunc:  borderlessSig.Get,
				FillHeight:      true,
				FillHeightFunc:  func() bool { return false },
			})
		})
	}, testkit.WithSize(340, 220))

	info := tt.MustAccessByRole(ui.RoleTextField, "DynamicLabel")
	if info.Placeholder != "DynamicHint" || info.Disabled || info.ReadOnly || info.Invalid {
		t.Fatalf("*Func override precedence failed: %+v", info)
	}

	tt.MustClick("DynamicLabel")
	tt.Type("123456789")
	if got := tt.MustAccessByRole(ui.RoleTextField, "DynamicLabel").Value; got != "12345" {
		t.Fatalf("MaxLengthFunc(5) = %q, want %q", got, "12345")
	}

	// ReplaceText and SetTextSelection work directly on concrete *ui.TextAreaElement.
	ed.SetTextSelection(0, 5)
	a, b := ed.TextSelection()
	if a != 0 || b != 5 {
		t.Fatalf("TextSelection = (%d,%d), want (0,5)", a, b)
	}
	ed.ReplaceText(0, 5, "ok")
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleTextField, "DynamicLabel").Value; got != "ok" {
		t.Fatalf("ReplaceText = %q, want %q", got, "ok")
	}

	// Dynamic BorderlessFunc toggle works cleanly.
	borderlessSig.Set(true)
	tt.Frame()
	borderlessSig.Set(false)
	tt.Frame()
}

func TestTextAreaDynamicNativeThemedSubtree(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	nativeSig := ui.NewSignal(lightTok.Native)
	val := ui.NewSignal("themed")

	tt := testkit.New(t, func() {
		ui.Themed(nativeSig).Children(func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				textarea.TextArea(val, textarea.Options{Label: "Scoped"})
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

func TestTextAreaSameBatchOwnerSwapBlocksStaleReplaceText(t *testing.T) {
	sigA := ui.NewSignal("alpha-content")
	sigB := ui.NewSignal("beta-original")
	active := ui.NewSignal(sigA)
	var ed *ui.TextAreaElement
	var callbackSawB []string

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
			ed = textarea.TextArea(nil, textarea.Options{
				Label:     "Doc",
				ValueFunc: active.Get,
			})
			ed.OnChange(func() {
				callbackSawB = append(callbackSawB, sigB.Peek())
			})
			ui.ButtonBase().Label("SwapAndEdit").Style(s.Width(100), s.Height(24)).OnClick(func() {
				// Runs inside a single reactive.Batch: active switches A -> B
				// and ReplaceText commits a stale edit against A's buffer before
				// valSync installs B.
				active.Set(sigB)
				ed.ReplaceText(0, 5, "STALE")
			})
		})
	}, testkit.WithSize(360, 220))

	tt.MustClick("SwapAndEdit")
	tt.Frame()

	if sigB.Peek() != "beta-original" {
		t.Fatalf("stale edit overwrote newly selected document B: got %q, want %q", sigB.Peek(), "beta-original")
	}
	if sigA.Peek() != "alpha-content" {
		t.Fatalf("document A mutated unexpectedly: got %q, want %q", sigA.Peek(), "alpha-content")
	}
	for i, seen := range callbackSawB {
		if seen != "beta-original" {
			t.Fatalf("OnChange[%d] observed corrupted B=%q, want %q", i, seen, "beta-original")
		}
	}
	if info := tt.MustAccessByRole(ui.RoleTextField, "Doc"); info.Value != "beta-original" {
		t.Fatalf("final editor value = %q, want %q", info.Value, "beta-original")
	}
}

func TestTextAreaOwnerSwapCollapsesSelectionAndClearsSameTextUndo(t *testing.T) {
	sigA := ui.NewSignal("abcdef")
	sigB := ui.NewSignal("123456")
	active := ui.NewSignal(sigA)
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			ed = textarea.TextArea(nil, textarea.Options{
				Label:     "SelectionDoc",
				ValueFunc: active.Get,
			})
		})
	}, testkit.WithSize(360, 180))

	tt.MustClick("SelectionDoc")
	ed.SetTextSelection(1, 4)
	if st, en := ed.TextSelection(); st != 1 || en != 4 {
		t.Fatalf("initial selection = (%d,%d), want (1,4)", st, en)
	}

	// Swap to equal-length B and verify selection is collapsed BEFORE any click.
	active.Set(sigB)
	tt.Frame()
	if st, en := ed.TextSelection(); st != 0 || en != 0 {
		t.Fatalf("owner swap retained non-empty selection (%d,%d), want (0,0)", st, en)
	}

	// Programmatically refocus and type: must insert at 0 without replacing B[1:4].
	ed.Focus()
	tt.Frame()
	tt.Type("Z")
	if sigB.Peek() != "Z123456" {
		t.Fatalf("typing after owner swap replaced stale selection: got %q, want %q", sigB.Peek(), "Z123456")
	}

	// Swap to a third owner with identical text: undo must remain empty and selection collapsed.
	sigC := ui.NewSignal("Z123456")
	ed.SetTextSelection(2, 5)
	active.Set(sigC)
	tt.Frame()
	if st, en := ed.TextSelection(); st != 0 || en != 0 {
		t.Fatalf("identical-text owner swap kept selection (%d,%d), want (0,0)", st, en)
	}
	ed.Focus()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if sigC.Peek() != "Z123456" {
		t.Fatalf("identical-text owner swap kept undo history: got %q, want %q", sigC.Peek(), "Z123456")
	}
}

func TestTextAreaDynamicDisabledAndCallerDisabledIndependent(t *testing.T) {
	val := ui.NewSignal("hello")
	optDisabled := ui.NewSignal(true)
	callerDisabled := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			ed := textarea.TextArea(val, textarea.Options{
				Label:        "DualDisabled",
				DisabledFunc: optDisabled.Get,
			})
			ed.Element.Disabled(callerDisabled)
		})
	}, testkit.WithSize(360, 180))

	checkLocked := func(stage string) {
		t.Helper()
		if info := tt.MustAccessByRole(ui.RoleTextField, "DualDisabled"); !info.Disabled {
			t.Fatalf("%s: expected accessibility Disabled=true", stage)
		}
		tt.ClickAt(tt.MustFind("DualDisabled").Center())
		tt.Type("X")
		if val.Peek() != "hello" {
			t.Fatalf("%s: disabled textarea accepted edit: %q", stage, val.Peek())
		}
	}

	checkLocked("both-disabled")

	// Clearing DisabledFunc must NOT clear caller's Disabled(true).
	optDisabled.Set(false)
	tt.Frame()
	checkLocked("only-caller-disabled")

	// Re-enabling DisabledFunc and clearing caller Disabled must still stay disabled.
	optDisabled.Set(true)
	tt.Frame()
	callerDisabled.Set(false)
	tt.Frame()
	checkLocked("only-option-disabled")

	// Clearing both finally enables editing.
	optDisabled.Set(false)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleTextField, "DualDisabled"); info.Disabled {
		t.Fatal("expected enabled after both disabled sources cleared")
	}
	tt.MustClick("DualDisabled")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if val.Peek() != "hello!" {
		t.Fatalf("editing after both unlocked = %q, want %q", val.Peek(), "hello!")
	}

	// Static caller .Disabled(true) combined with dynamic DisabledFunc true -> false.
	val2 := ui.NewSignal("locked")
	opt2 := ui.NewSignal(true)
	tt2 := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			textarea.TextArea(val2, textarea.Options{
				Label:        "StaticCallerLock",
				DisabledFunc: opt2.Get,
			}).Element.Disabled(true)
		})
	}, testkit.WithSize(360, 180))
	opt2.Set(false)
	tt2.Frame()
	if info := tt2.MustAccessByRole(ui.RoleTextField, "StaticCallerLock"); !info.Disabled {
		t.Fatal("DisabledFunc true->false cleared static caller .Disabled(true)")
	}
	tt2.ClickAt(tt2.MustFind("StaticCallerLock").Center())
	tt2.Type("X")
	if val2.Peek() != "locked" {
		t.Fatalf("static caller-disabled textarea mutated: %q", val2.Peek())
	}
}
