package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
			var tt *ui.Tester
			var batch, beforeKey func()
			var listen bool
			escapes := 0
			value, changes := 50.0, 0
			tt = ui.NewTester(func(c *ui.Context) {
				if f := batch; f != nil {
					batch = nil
					f()
				}
				parent := ui.Column(c)
				if listen {
					parent.OnShortcut(0, ui.KeyEscape, func() { escapes++ })
				}
				parent.ObserveInput(func(ev ui.InputEvent) {
					if f := beforeKey; f != nil && ev.Kind == ui.InputKeyDown {
						beforeKey = nil
						f()
					}
				}).Children(func() {
					slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
						Options:    slider.Options{OnChange: func() { changes++ }},
						InputLabel: "Exact level",
					})
				})
			}, 340, 120)
			if err := tt.Click("Exact level"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("07")
			if tc.startsMarked {
				tt.Compose("5", 1)
			}
			batch = func() {
				if tc.plainBefore {
					tt.Key(0, ui.KeyEnter)
				}
				// Deliver composition after the platform key filter and before
				// the field handles the key. All edits use the same built view.
				if !tc.startsMarked {
					beforeKey = func() { tt.Compose("5", 1) }
					tt.Key(0, tc.keys[0])
				}
				tt.Compose("", 0)
				if len(tc.keys) > 1 {
					tt.Key(0, tc.keys[1])
				}
				if tc.plainAfter {
					tt.Key(0, ui.KeyEnter)
				}
				// A newly mounted shortcut receives unhandled keys from this batch.
				// A previously registered shortcut would precede the editor's OnTextKey.
				listen = true
			}
			tt.Frame()
			if beforeKey != nil {
				t.Fatal("the editor did not receive the batched key")
			}
			if escapes != tc.wantEscapes {
				t.Fatalf("outer shortcut received %d Escapes, want %d", escapes, tc.wantEscapes)
			}
			if !tc.plainBefore && !tc.plainAfter {
				field := sliderAccess(t, tt, ui.RoleTextField, "Exact level")
				if value != 50 || changes != 0 || field.Invalid || !field.Focused || field.Value != "07" {
					t.Fatalf("marked key finished the draft: value=%g changes=%d field=%+v", value, changes, field)
				}
				tt.Key(0, ui.KeyEnter)
			}
			if value != 7 || changes != 1 || sliderAccess(t, tt, ui.RoleTextField, "Exact level").Value != "7" {
				t.Fatalf("ordinary Enter: value=%g changes=%d, want 7 and one change", value, changes)
			}
		})
	}
}
