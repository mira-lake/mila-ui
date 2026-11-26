package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestSliderInputEnterAfterCompositionEnds(t *testing.T) {
	var tt *ui.Tester
	value, changes := 50.0, 0
	builds := 0
	dispatch := false
	tt = ui.NewTester(func(c *ui.Context) {
		builds++
		slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{OnChange: func() { changes++ }},
			InputLabel: "Exact level",
		})
		if dispatch {
			dispatch = false
			frame := builds
			c.WriteClipboardThen("", func(error) { tt.Compose("", 0) })
			c.WriteClipboardThen("", func(error) {
				if builds != frame {
					t.Fatal("unexpected build between composition end and Enter")
				}
				tt.Key(0, ui.KeyEnter)
			})
		}
	}, 340, 120)
	if err := tt.Click("Exact level"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("75")
	tt.Compose("0", 1)
	if _, live := any(ui.TextKey{}).(interface{ Composing() bool }); live {
		dispatch = true
		tt.Frame()
	} else {
		tt.Compose("", 0)
		tt.Key(0, ui.KeyEnter)
	}
	if value != 75 || changes != 1 {
		t.Fatalf("Enter after composition end: value=%g changes=%d, want 75 and 1", value, changes)
	}
}
