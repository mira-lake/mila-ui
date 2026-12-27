package modelpicker

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Inspect the retained track without the outer slider hiding the empty catalog.
func TestReasoningTrackClearsAccessibleRange(t *testing.T) {
	ui.TakeTurn(t)
	levels := ui.NewSignalFunc([]Level{{ID: "a", Label: "First"}, {ID: "b", Label: "Last"}}, nil)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		mountReasoningTrack(ui.Current(), ui.NewSignal("b"), levels.Get, true, prop.Str("Effort"), slidercore.ReasoningInset, nil, reasoningTrackHooks{})
	}, 320, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleSlider, "Effort"); !ok || a.Value != "Last" || a.Now != 1 || a.Max != 1 {
		t.Fatalf("initial range %+v", a)
	}
	levels.Set(nil)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleSlider, "Effort"); !ok || a.Min != 0 || a.Now != 0 || a.Max != 0 || a.Value != "—" {
		t.Fatalf("empty range %+v", a)
	}
}
