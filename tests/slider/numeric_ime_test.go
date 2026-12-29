package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestSliderInputBatchedComposition(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		keys                                  []ui.Key
		wantEscapes                           int
		startsMarked, plainBefore, plainAfter bool
	}{
		{name: "marked Enter", keys: []ui.Key{ui.KeyEnter}},
		{name: "marked Escape", keys: []ui.Key{ui.KeyEscape}},
		{name: "navigation after marked Enter", keys: []ui.Key{ui.KeyEnter, ui.KeyDown}},
		{name: "Escape after marked Enter", keys: []ui.Key{ui.KeyEnter, ui.KeyEscape}, wantEscapes: 1},
		{name: "previously marked field", startsMarked: true, plainAfter: true},
		{name: "ordinary Enter after composition ends", keys: []ui.Key{ui.KeyEnter}, plainAfter: true},
		{name: "ordinary Enter before marked Enter", keys: []ui.Key{ui.KeyEnter}, plainBefore: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var beforeKey func()
			listen := ui.NewSignal(false)
			escapes := 0
			value := ui.NewSignal(50.0)
			changes := 0

			h := testkit.New(t, func() {
				parent := ui.Column()
				parent.ObserveInput(func(ev ui.InputEvent) {
					if f := beforeKey; f != nil && ev.Kind == ui.InputKeyDown {
						beforeKey = nil
						f()
					}
				}).Children(func() {
					ui.Show(listen, func() {
						ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
					})
					slider.Input(value, 0, 100, slider.SliderInputOptions{
						Options:    slider.Options{OnChange: func() { changes++ }},
						InputLabel: prop.Str("Exact level"),
					})
				})
			}, testkit.WithSize(340, 120))

			h.MustClick("Exact level")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("07")
			if tc.startsMarked {
				h.Compose("5", 1)
			}
			listen.Set(true)
			h.Frame()

			if tc.plainBefore {
				h.Key(0, ui.KeyEnter)
			}
			if !tc.startsMarked {
				beforeKey = func() { h.Compose("5", 1) }
				h.Key(0, tc.keys[0])
			}
			h.Compose("", 0)
			if len(tc.keys) > 1 {
				h.Key(0, tc.keys[1])
			}
			if tc.plainAfter {
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()

			if beforeKey != nil {
				t.Fatal("the editor did not receive the batched key")
			}
			if escapes != tc.wantEscapes {
				t.Fatalf("outer shortcut received %d Escapes, want %d", escapes, tc.wantEscapes)
			}
			if !tc.plainBefore && !tc.plainAfter {
				field := sliderAccess(t, h, ui.RoleTextField, "Exact level")
				if value.Peek() != 50 || changes != 0 || field.Invalid || !field.Focused || field.Value != "07" {
					t.Fatalf("marked key finished the draft: value=%g changes=%d field=%+v", value.Peek(), changes, field)
				}
				h.Key(0, ui.KeyEnter)
			}
			if value.Peek() != 7 || changes != 1 || sliderAccess(t, h, ui.RoleTextField, "Exact level").Value != "7" {
				t.Fatalf("ordinary Enter: value=%g changes=%d, want 7 and one change", value.Peek(), changes)
			}
		})
	}
}

func TestSliderInputIMEBlurAndResetFocusHistory(t *testing.T) {
	value := ui.NewSignal(50.0)
	lockSlider := ui.NewSignal(false)
	var lockOnChange bool
	var lockBtn ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			slider.Input(value, 0, 100, slider.SliderInputOptions{
				Options: slider.Options{
					Label: prop.Str("Level"),
					OnChange: func() {
						if lockOnChange && lockBtn.Valid() {
							lockBtn.Focus()
							lockSlider.Set(true)
						}
					},
				},
				InputLabel: prop.Str("Exact level"),
			})
			ui.Show(func() bool { return !lockSlider.Get() }, func() {
				lockBtn = ui.Button("Lock target").Key("lock-target")
			})
		})
	}, testkit.WithSize(360, 140))

	// 1. Clicking the slider track during IME composition must transfer focus
	// to the slider, discard the marked draft, and start a fresh editor
	// without inheriting old undo history.
	h.MustClick("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("12")
	h.Compose("3", 1)
	track := sliderAccess(t, h, ui.RoleSlider, "Level")
	h.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W*0.75, Y: track.Bounds.Y + track.Bounds.H/2})
	h.Frame()
	if !sliderAccess(t, h, ui.RoleSlider, "Level").Focused {
		t.Fatalf("slider did not receive focus when clicked during IME composition (editor focused=%v)",
			sliderAccess(t, h, ui.RoleTextField, "Exact level").Focused)
	}
	afterTrackVal := sliderAccess(t, h, ui.RoleTextField, "Exact level").Value
	if afterTrackVal == "12" || afterTrackVal == "123" || afterTrackVal == "50" {
		t.Fatalf("slider click did not replace IME draft with new value: %q", afterTrackVal)
	}
	h.MustClick("Exact level")
	h.Key(ui.Cmd, ui.KeyZ)
	h.Frame()
	if got := sliderAccess(t, h, ui.RoleTextField, "Exact level").Value; got != afterTrackVal {
		t.Fatalf("undo after IME reset resurrected old draft: got %q, want %q", got, afterTrackVal)
	}

	// 2. If a sibling/target takes focus and unmounts during the slider click
	// that resets an active IME composition (leaving focus empty before
	// layout), the remounted editor must NOT steal focus back via DynamicOn's
	// positional refocus path.
	h.MustClick("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("19")
	h.Compose("8", 1)
	h.MustClick("Lock target")
	// Return to editor with active IME, then press slider while OnChange
	// moves focus to Lock target and hides it so focus clears to none.
	h.MustClick("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("19")
	h.Compose("8", 1)
	lockOnChange = true
	h.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W*0.25, Y: track.Bounds.Y + track.Bounds.H/2})
	lockOnChange = false
	h.Frame()
	if field := sliderAccess(t, h, ui.RoleTextField, "Exact level"); field.Focused {
		t.Fatalf("remounted editor stole focus back after IME reset and focus clear: field=%+v", field)
	}

	// 3. External source change replaces an active draft cleanly.
	h.MustClick("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("88")
	value.Set(30)
	h.Frame()
	if got := sliderAccess(t, h, ui.RoleTextField, "Exact level").Value; got != "30" {
		t.Fatalf("external source update did not replace draft: got %q, want 30", got)
	}
}

func TestSliderInputKeepFocusAfterTrackPress(t *testing.T) {
	value := ui.NewSignal(50.0)
	h := testkit.New(t, func() {
		slider.Input(value, 0, 100, slider.SliderInputOptions{Options: slider.Options{Label: prop.Str("Level"), Step: 1}, InputLabel: prop.Str("Exact level")}).KeepFocus()
	}, testkit.WithSize(340, 120))
	h.MustFocus("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("60")
	track := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	h.ClickAt(ui.Point{X: track.X + track.W/2, Y: track.Y + track.H/2})
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("7")
	if got := sliderAccess(t, h, ui.RoleTextField, "Exact level"); !got.Focused || got.Value != "7" {
		t.Fatalf("first digit: focused=%t value=%q", got.Focused, got.Value)
	}
	h.Type("5")
	h.Key(0, ui.KeyEnter)
	if value.Peek() != 75 {
		t.Fatalf("typed 75, got %g (draft %q)", value.Peek(), sliderAccess(t, h, ui.RoleTextField, "Exact level").Value)
	}
}

func TestSliderRefocusContinuesDraft(t *testing.T) {
	for _, edit := range []string{"compose", "selection", "type"} {
		t.Run(edit, func(t *testing.T) {
			value := ui.NewSignal(20.0)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					slider.Input(value, 0, 100, slider.SliderInputOptions{InputLabel: prop.Str("Exact level")})
					ui.Button("Other")
				})
			}, testkit.WithSize(360, 160))
			h.MustFocus("Exact level")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("75.0")
			h.MustFocus("Other")
			h.MustFocus("Exact level")
			switch edit {
			case "compose":
				h.Compose("9", 1)
			case "selection":
				h.Key(ui.Ctrl, ui.KeyA)
			case "type":
				h.Key(ui.Ctrl, ui.KeyA)
				h.Type("4")
			}
			want := "75.0"
			if edit == "type" {
				want = "4"
			}
			h.SettleFrames(3)
			after := sliderAccess(t, h, ui.RoleTextField, "Exact level")
			if value.Peek() != 20 || after.Value != want || !after.Focused {
				t.Fatalf("value=%g draft=%q, want %q", value.Peek(), after.Value, want)
			}
			if edit == "selection" {
				h.Type("6")
				if got := sliderAccess(t, h, ui.RoleTextField, "Exact level").Value; got != "6" {
					t.Fatalf("selection changed: %q", got)
				}
				h.MustFocus("Other")
				h.SettleFrames(3)
				if value.Peek() != 6 {
					t.Fatalf("final blur committed %g", value.Peek())
				}
			}
		})
	}
}
