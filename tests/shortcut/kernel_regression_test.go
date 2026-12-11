package shortcut_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
		bound := initial
		var state shortcut.RecorderState
		lateDisable := false
		changes := 0

		tt := ui.NewTester(func(c *ui.Context) {
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				Label: "Palette", Platform: shortcut.PlatformStandard,
				Clearable: true, HasReset: true, ResetValue: reset, ReduceMotion: true,
				OnChange: func(shortcut.ChangeDetail) { changes++ },
			}).Disabled(lateDisable)
		}, 480, 160)
		tt.SetLocale("en")

		clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear shortcut")
		if !ok {
			t.Fatal("missing Clear shortcut button")
		}
		x, y := clearBtn.Bounds.X+clearBtn.Bounds.W/2, clearBtn.Bounds.Y+clearBtn.Bounds.H/2
		tt.Press(x, y)
		lateDisable = true
		tt.Release(x, y)
		if bound != initial || changes != 0 {
			t.Fatalf("late-disabled Clear fired: bound=%v changes=%d", bound, changes)
		}
	})

	t.Run("late disabled standalone conflict banner blocks confirmation", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		bound := initial
		var state shortcut.RecorderState
		lateDisableBanner := false
		changes := 0

		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(600).Children(func() {
				opts := shortcut.RecorderOptions{
					BindingID: "open", Label: "Open", Platform: shortcut.PlatformStandard,
					HideConflictBanner: true, ReduceMotion: true,
					Bindings: []shortcut.Binding{{ID: "print", Label: "Print", Chord: candidate}},
					OnChange: func(shortcut.ChangeDetail) { changes++ },
				}
				shortcut.Recorder(c.Key("rec"), &bound, &state, opts)
				shortcut.ConflictBanner(c.Key("banner"), &bound, &state, opts).Disabled(lateDisableBanner)
			})
		}, 640, 260)
		tt.SetLocale("en")
		t.Cleanup(state.Close)

		state.Start()
		tt.Frame()
		tt.Key(candidate.Modifiers, candidate.Key)
		useBtn, ok := tt.AccessByRole(ui.RoleButton, "Use anyway")
		if !ok {
			t.Fatal("missing Use anyway button")
		}
		x, y := useBtn.Bounds.X+8, useBtn.Bounds.Y+8
		tt.Press(x, y)
		lateDisableBanner = true
		tt.Release(x, y)
		if bound != initial || changes != 0 {
			t.Fatalf("late-disabled ConflictBanner committed: bound=%v changes=%d", bound, changes)
		}
	})
}
