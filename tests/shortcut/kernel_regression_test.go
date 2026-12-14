package shortcut_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestResolveEventKeyCoversAllSupportedHIDCodes(t *testing.T) {
	for i := range 26 {
		code := ui.CodeKeyA + ui.KeyCode(i)
		want := ui.KeyA + ui.Key(i)
		if got := shortcut.ResolveEventKey(ui.InputEvent{Kind: ui.InputKeyDown, Code: code}); got != want {
			t.Fatalf("CodeKeyA+%d -> %v, want %v", i, got, want)
		}
	}
	for i := range 9 {
		want := ui.Key1 + ui.Key(i)
		if got := shortcut.ResolveEventKey(ui.InputEvent{Kind: ui.InputKeyDown, Code: ui.CodeDigit1 + ui.KeyCode(i)}); got != want {
			t.Fatalf("CodeDigit1+%d -> %v, want %v", i, got, want)
		}
		if got := shortcut.ResolveEventKey(ui.InputEvent{Kind: ui.InputKeyDown, Code: ui.CodeNumpad1 + ui.KeyCode(i)}); got != want {
			t.Fatalf("CodeNumpad1+%d -> %v, want %v", i, got, want)
		}
	}
	for i := range 12 {
		want := ui.KeyF1 + ui.Key(i)
		if got := shortcut.ResolveEventKey(ui.InputEvent{Kind: ui.InputKeyDown, Code: ui.CodeF1 + ui.KeyCode(i)}); got != want {
			t.Fatalf("CodeF1+%d -> %v, want %v", i, got, want)
		}
	}
	pairs := []struct {
		code ui.KeyCode
		want ui.Key
	}{
		{ui.CodeDigit0, ui.Key0}, {ui.CodeNumpad0, ui.Key0},
		{ui.CodeEnter, ui.KeyEnter}, {ui.CodeNumpadEnter, ui.KeyEnter},
		{ui.CodeEscape, ui.KeyEscape}, {ui.CodeBackspace, ui.KeyBackspace},
		{ui.CodeTab, ui.KeyTab}, {ui.CodeSpace, ui.KeySpace},
		{ui.CodeMinus, ui.KeyMinus}, {ui.CodeNumpadSubtract, ui.KeyMinus},
		{ui.CodeEqual, ui.KeyEqual}, {ui.CodeNumpadEqual, ui.KeyEqual}, {ui.CodeNumpadAdd, ui.KeyEqual},
		{ui.CodeBracketLeft, ui.KeyBracketLeft}, {ui.CodeBracketRight, ui.KeyBracketRight},
		{ui.CodeBackslash, ui.KeyBackslash}, {ui.CodeSemicolon, ui.KeySemicolon},
		{ui.CodeQuote, ui.KeyQuote}, {ui.CodeBackquote, ui.KeyBackquote},
		{ui.CodeComma, ui.KeyComma}, {ui.CodePeriod, ui.KeyPeriod}, {ui.CodeNumpadDecimal, ui.KeyPeriod},
		{ui.CodeSlash, ui.KeySlash}, {ui.CodeNumpadDivide, ui.KeySlash},
		{ui.CodeDelete, ui.KeyDelete}, {ui.CodeInsert, ui.KeyInsert},
		{ui.CodeHome, ui.KeyHome}, {ui.CodeEnd, ui.KeyEnd},
		{ui.CodePageUp, ui.KeyPageUp}, {ui.CodePageDown, ui.KeyPageDown},
		{ui.CodeArrowLeft, ui.KeyLeft}, {ui.CodeArrowRight, ui.KeyRight},
		{ui.CodeArrowUp, ui.KeyUp}, {ui.CodeArrowDown, ui.KeyDown},
		{ui.CodeContextMenu, ui.KeyContextMenu},
	}
	for _, tc := range pairs {
		if got := shortcut.ResolveEventKey(ui.InputEvent{Kind: ui.InputKeyDown, Code: tc.code}); got != tc.want {
			t.Fatalf("code %v -> %v, want %v", tc.code, got, tc.want)
		}
	}
}

func TestLateDisabledRecorderAndConflictBannerBlockActions(t *testing.T) {
	t.Run("late disabled recorder blocks clear and reset", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		reset := shortcut.NewChord(ui.Ctrl, ui.KeyB)
		bound := ui.NewSignal(initial)
		var state shortcut.RecorderState
		lateDisable := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label: prop.Str("Palette"), Platform: shortcut.PlatformStandard,
				Clearable: true, HasReset: prop.True, ResetValue: func() shortcut.Chord { return reset },
				OnChange: func(shortcut.ChangeDetail) { changes++ },
			}).Disabled(lateDisable)
		}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear shortcut")
		p := clearBtn.Bounds.Center()
		h.Press(p, 0)
		lateDisable.Set(true)
		h.Release(p)
		if bound.Peek() != initial || changes != 0 {
			t.Fatalf("late-disabled Clear fired: bound=%v changes=%d", bound.Peek(), changes)
		}
	})

	t.Run("late disabled standalone conflict banner blocks confirmation", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		bound := ui.NewSignal(initial)
		var state shortcut.RecorderState
		lateDisableBanner := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				opts := shortcut.RecorderOptions{
					BindingID: prop.Str("open"), Label: prop.Str("Open"), Platform: shortcut.PlatformStandard,
					HideConflictBanner: true,
					Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: candidate}} },
					OnChange:           func(shortcut.ChangeDetail) { changes++ },
				}
				shortcut.Recorder(bound, &state, opts).Key("rec")
				shortcut.ConflictBanner(bound, &state, opts).Key("banner").Disabled(lateDisableBanner)
			})
		}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		t.Cleanup(state.Close)

		state.Start()
		h.Frame()
		h.Key(candidate.Modifiers, candidate.Key)
		useBtn := h.MustAccessByRole(ui.RoleButton, "Use anyway")
		p := pt(useBtn.Bounds.X+8, useBtn.Bounds.Y+8)
		h.Press(p, 0)
		lateDisableBanner.Set(true)
		h.Release(p)
		if bound.Peek() != initial || changes != 0 {
			t.Fatalf("late-disabled ConflictBanner committed: bound=%v changes=%d", bound.Peek(), changes)
		}
	})
}
