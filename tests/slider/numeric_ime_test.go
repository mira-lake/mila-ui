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
					slider.SliderInput(value, 0, 100, slider.SliderInputOptions{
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
