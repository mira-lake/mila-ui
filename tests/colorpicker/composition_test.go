package colorpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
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
			state := colorpicker.State{Open: true}
			color := ui.Hex("#123456")
			var tt *ui.Tester
			var send func()
			markOnKey := false
			tt = ui.NewTester(func(c *ui.Context) {
				// Start preedit after the platform filter, before the field receives its key.
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if markOnKey && ev.Kind == ui.InputKeyDown {
						markOnKey = false
						tt.Compose("ni", 2)
					}
				}).DrawOver(func(*ui.Painter, ui.Rect) {
					if batch := send; batch != nil {
						send = nil
						batch()
					}
				})
				colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{Label: "Accent", ReduceMotion: true})
				c.OnWindowShortcut(0, ui.KeyEscape, func() { t.Fatal("picker Escape reached the window") })
			}, 420, 560)
			tt.SetLocale("en")
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(tc.draft)
			markOnKey = true
			send = func() { tt.Key(0, tc.key) }
			tt.Frame()
			tt.Frame()
			if markOnKey || !state.Open || state.Draft() != tc.draft || !tt.Focused("Color value") {
				t.Fatalf("candidate key: delivered=%v open=%v draft=%q", !markOnKey, state.Open, state.Draft())
			}

			// End composition and press Escape against the same build.
			send = func() {
				if tc.name == "candidate then ordinary Escape" {
					tt.Compose("", 0)
					markOnKey = true
					tt.Key(0, ui.KeyEscape)
				}
				if tc.commit {
					tt.Type("色")
				} else {
					tt.Compose("", 0)
				}
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			tt.Frame()
			if !state.Open || state.Invalid() || state.Draft() != "#123456" || color != ui.Hex("#123456") {
				t.Fatalf("Escape after commit: open=%v invalid=%v draft=%q color=%v", state.Open, state.Invalid(), state.Draft(), color)
			}
			tt.Key(0, ui.KeyEscape)
			if state.Open || !tt.Focused("Accent") {
				t.Fatal("Escape on the restored value did not close and return focus")
			}
		})
	}
}

func TestQueuedDraftEscapeBelongsToEditor(t *testing.T) {
	for _, change := range []string{"color", "state"} {
		t.Run(change, func(t *testing.T) {
			first, second := colorpicker.State{Open: true}, colorpicker.State{Open: true}
			first.SetDraft("first draft")
			second.SetDraft("second draft")
			a, b := ui.Hex("#123456"), ui.Hex("#123456")
			state, color := &first, &a
			var tt *ui.Tester
			swap := false
			tt = ui.NewTester(func(c *ui.Context) {
				colorpicker.ColorPicker(c, state, color, colorpicker.Options{ReduceMotion: true})
				c.Root().DrawOver(func(*ui.Painter, ui.Rect) {
					if swap {
						swap = false
						tt.Key(0, ui.KeyEscape)
						if change == "color" {
							color = &b
						} else {
							state = &second
						}
					}
				})
			}, 420, 560)
			tt.SetLocale("en")
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			swap = true
			tt.Frame()
			tt.Frame()
			want := "#123456"
			if change == "state" {
				want = "second draft"
			}
			if !state.Open || state.Draft() != want || a != b || tt.Focused("Color value") {
				t.Fatalf("replacement editor: open=%v draft=%q focused=%v", state.Open, state.Draft(), tt.Focused("Color value"))
			}
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			if state.Open != (change == "state") || state.Draft() != "#123456" {
				t.Fatalf("fresh Escape in replacement: open=%v draft=%q", state.Open, state.Draft())
			}
		})
	}
}

func TestOutsidePressClosesPickerWithQueuedEscape(t *testing.T) {
	state := colorpicker.State{Open: true}
	state.SetDraft("unfinished")
	color := ui.Hex("#123456")
	var tt *ui.Tester
	send := false
	tt = ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{Label: "Accent", ReduceMotion: true})
		c.Root().DrawOver(func(*ui.Painter, ui.Rect) {
			if send {
				send = false
				tt.Key(0, ui.KeyEscape)
				tt.ClickAt(410, 550)
			}
		})
	}, 420, 560)
	send = true
	tt.Frame()
	tt.Frame()
	if state.Open || tt.Focused("Accent") || color != ui.Hex("#123456") {
		t.Fatalf("outside press: open=%v focused=%v color=%v", state.Open, tt.Focused("Accent"), color)
	}
}
