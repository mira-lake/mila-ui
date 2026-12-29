package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestInputRejectsOffGridTimestamp(t *testing.T) {
	const start = 1700000000.0
	const draft = "1700000000.5000005"

	v := ui.NewSignal(start)
	var seen []float64

	h := testkit.New(t, func() {
		slider.Input(v, start, start+1,
			slider.SliderInputOptions{
				Options: slider.Options{
					Step:  0.00001,
					Label: prop.Str("Time"),
					OnChange: func() {
						seen = append(seen, v.Peek())
					},
				},
				InputLabel: prop.Str("Seconds"),
				InputWidth: 250,
			})
	})

	h.MustFocus("Seconds")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type(draft)
	h.Key(0, ui.KeyEnter)

	a, ok := h.AccessByRole(ui.RoleTextField, "Seconds")
	if !ok ||
		!a.Invalid ||
		a.Value != draft ||
		v.Peek() != start ||
		len(seen) != 0 {
		t.Fatalf(
			"draft=%q invalid=%v signal=%g callbacks=%v",
			a.Value, a.Invalid, v.Peek(), seen,
		)
	}
}
