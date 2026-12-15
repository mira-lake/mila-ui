package radiocardsexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	radiocardsexamples "github.com/mira-lake/mila-ui/examples/radiocards"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name        string
		view        func(*radiocardsexamples.Model)
		clickLabel  string
		wantID      string
		lockedLabel string
	}{
		{"RadioCards01", radiocardsexamples.RadioCards01, "Compact", "compact", ""},
		{"RadioCards02", radiocardsexamples.RadioCards02, "Focus", "focus", ""},
		{"RadioCards03", radiocardsexamples.RadioCards03, "Local plan", "compact", ""},
		{"RadioCards04", radiocardsexamples.RadioCards04, "Dedicated plan", "focus", ""},
		{"RadioCards05", radiocardsexamples.RadioCards05, "Compact", "compact", ""},
		{"RadioCards06", radiocardsexamples.RadioCards06, "Local plan", "compact", "Dedicated plan"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := &radiocardsexamples.Model{Selected: ui.NewSignal("balanced")}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 720, 480)
			defer tt.Close()

			if err := tt.Click(tc.clickLabel); err != nil {
				t.Fatalf("click %q: %v", tc.clickLabel, err)
			}
			if got := model.Selected.Peek(); got != tc.wantID {
				t.Fatalf("selected = %q, want %q", got, tc.wantID)
			}
			if tc.lockedLabel != "" {
				if acc, ok := tt.AccessByRole(ui.RoleRadio, tc.lockedLabel); !ok || !acc.Disabled {
					t.Fatalf("disabled option %q: ok=%v acc=%+v", tc.lockedLabel, ok, acc)
				}
			}
		})
	}
}
