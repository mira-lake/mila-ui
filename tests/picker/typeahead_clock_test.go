package picker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSelectTypeaheadWindowClock(t *testing.T) {
	const timeout = 700 * time.Millisecond
	for _, tc := range []struct {
		gap  time.Duration
		want string
	}{
		{timeout - time.Nanosecond, "ab"},
		{timeout, "ab"},
		{timeout + time.Nanosecond, "b"},
	} {
		t.Run(tc.gap.String(), func(t *testing.T) {
			selected := ui.NewSignal("c")
			h := testkit.New(t, func() {
				picker.Select(selected, []picker.SelectOption{
					{ID: "a", Label: "Apple"},
					{ID: "ab", Label: "Abiu"},
					{ID: "b", Label: "Banana"},
					{ID: "c", Label: "Cherry"},
				}, picker.SelectOptions{Label: prop.Str("Fruit")})
			}, testkit.WithReduceMotion(true))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Fruit")
			start := h.Now()
			h.Key(0, ui.KeyA)
			// Key and Advance each finish with one frame.
			frame := h.Now().Sub(start)
			h.Advance(tc.gap - 2*frame)
			if gap := h.Now().Sub(start); gap != tc.gap {
				t.Fatalf("key interval = %v, want %v", gap, tc.gap)
			}
			h.Key(0, ui.KeyB)
			if selected.Peek() != "c" {
				t.Fatal("typeahead committed before confirmation")
			}
			h.Key(0, ui.KeyEnter)
			if got := selected.Peek(); got != tc.want {
				t.Fatalf("selected %q, want %q", got, tc.want)
			}
		})
	}
}
