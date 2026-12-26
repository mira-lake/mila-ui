package colorpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDraftKeysDuringComposition(t *testing.T) {
	for _, tc := range []struct {
		name, draft string
		key         ui.Key
		commit      bool
	}{
		{"escape on invalid", "incomplete", ui.KeyEscape, true},
		{"escape on canonical", "#123456", ui.KeyEscape, true},
		{"candidate then ordinary Escape", "incomplete", ui.KeyEscape, true},
		{"enter on alternate syntax", "rgb(18, 52, 86)", ui.KeyEnter, true},
		{"escape after clear", "incomplete", ui.KeyEscape, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := colorpicker.NewState(true, colorpicker.FormatHex)
			color := ui.NewSignal(s.Hex("#123456"))
			var tt *testkit.Harness
			markOnKey := false
			tt = testkit.New(t, func() {
				c := ui.Current()
				// Watch window-level keydown transitions (runs inside surface watcher
				// before focused overlay OnTextKey) to inject composition after Tester's
				// pre-dispatch composing filter so candidate keys directly exercise the
				// draft key composition guard.
				ui.Watch(func() bool {
					return c.KeyDown(tc.key)
				}, func(down, prev bool) {
					if down && !prev && markOnKey {
						markOnKey = false
						tt.Compose("ni", 2)
					}
				})
				colorpicker.ColorPicker(state, color, colorpicker.Options{Label: prop.Str("Accent")})
				ui.Shortcut(0, ui.KeyEscape, func() { t.Fatal("picker Escape reached the window") })
			}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(tc.draft)

			// Start IME preedit on keydown capture so candidate Escape/Enter reaches
			// OnTextKey: must NOT dismiss or normalize the draft.
			markOnKey = true
			tt.Key(0, tc.key)
			if markOnKey || !state.Open() || state.Draft() != tc.draft || !tt.Focused("Color value") {
				t.Fatalf("candidate key: delivered=%v open=%v draft=%q focused=%v", !markOnKey, state.Open(), state.Draft(), tt.Focused("Color value"))
			}

			// End composition and press Escape.
			if tc.name == "candidate then ordinary Escape" {
				tt.Compose("", 0)
				markOnKey = true
				tt.Key(0, ui.KeyEscape)
				if markOnKey || !state.Open() || state.Draft() != tc.draft {
					t.Fatalf("second candidate key: delivered=%v open=%v draft=%q", !markOnKey, state.Open(), state.Draft())
				}
			}
			if tc.commit {
				tt.Type("色")
			} else {
				tt.Compose("", 0)
			}
			tt.Key(0, ui.KeyEscape)
			if !state.Open() || state.Invalid() || state.Draft() != "#123456" || color.Peek() != s.Hex("#123456") {
				t.Fatalf("Escape after commit: open=%v invalid=%v draft=%q color=%v", state.Open(), state.Invalid(), state.Draft(), color.Peek())
			}
			tt.Key(0, ui.KeyEscape)
			if state.Open() || !tt.Focused("Accent") {
				t.Fatal("Escape on the restored value did not close and return focus")
			}
		})
	}
}

func TestQueuedDraftEscapeBelongsToEditor(t *testing.T) {
	for _, change := range []string{"color", "state"} {
		t.Run(change, func(t *testing.T) {
			first := colorpicker.NewState(true, colorpicker.FormatHex)
			second := colorpicker.NewState(true, colorpicker.FormatHex)
			first.SetDraft("first draft")
			second.SetDraft("second draft")
			a := ui.NewSignal(s.Hex("#123456"))
			b := ui.NewSignal(s.Hex("#123456"))
			stateSig := ui.NewSignal(first)
			colorSig := ui.NewSignal(a)
			swapOnEscape := false

			tt := testkit.New(t, func() {
				c := ui.Current()
				// Swap the active binding during window-level KeyPressed capture after
				// Escape starts dispatching to the old focused editor and before OnTextKey runs.
				ui.Watch(func() bool {
					return c.KeyDown(ui.KeyEscape)
				}, func(down, prev bool) {
					if down && !prev && swapOnEscape {
						swapOnEscape = false
						if change == "color" {
							colorSig.Set(b)
						} else {
							stateSig.Set(second)
						}
					}
				})
				ui.DynamicOn(stateSig.Get, func(st *colorpicker.State) {
					ui.DynamicOn(colorSig.Get, func(col *ui.Signal[s.Color]) {
						colorpicker.ColorPicker(st, col, colorpicker.Options{})
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			swapOnEscape = true
			tt.Key(0, ui.KeyEscape)
			if swapOnEscape {
				t.Fatal("capture-phase binding swap did not run on Escape")
			}
			want := "#123456"
			if change == "state" {
				want = "second draft"
			}
			curSt := stateSig.Peek()
			if !curSt.Open() || curSt.Draft() != want || a.Peek() != b.Peek() || tt.Focused("Color value") {
				t.Fatalf("replacement editor after in-flight Escape: open=%v draft=%q focused=%v", curSt.Open(), curSt.Draft(), tt.Focused("Color value"))
			}
			if change == "state" && (!first.Open() || first.Draft() != "first draft") {
				t.Fatalf("retired binding mutated by in-flight Escape: open=%v draft=%q", first.Open(), first.Draft())
			}
			tt.Frame()
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			if curSt.Open() != (change == "state") || curSt.Draft() != "#123456" {
				t.Fatalf("fresh Escape in replacement: open=%v draft=%q", curSt.Open(), curSt.Draft())
			}
		})
	}
}

func TestOutsidePressClosesPickerWithUnfinishedDraft(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	state.SetDraft("unfinished")
	color := ui.NewSignal(s.Hex("#123456"))
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, color, colorpicker.Options{Label: prop.Str("Accent")})
	}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
	panel := tt.MustAccessByRole(ui.RolePopup, "Accent")
	tt.ClickOutside(panel.Bounds)
	if state.Open() || tt.Focused("Accent") || color.Peek() != s.Hex("#123456") {
		t.Fatalf("outside press: open=%v focused=%v color=%v", state.Open(), tt.Focused("Accent"), color.Peek())
	}
}
