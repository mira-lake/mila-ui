package status_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	statusui "github.com/mira-lake/mila-ui/ui/status"
)

func TestSaveFeedbackStatesAndLocale(t *testing.T) {
	st := ui.NewSignal(statusui.Unchanged)
	det := ui.NewSignal("")
	tt := testkit.New(t, func() {
		statusui.SaveFeedback(st.Get, det)
	}, testkit.WithSize(360, 120))
	tt.SetLocale("en")
	tt.Frame()

	for _, tc := range []struct {
		state statusui.SaveState
		busy  bool
	}{
		{statusui.Unchanged, false},
		{statusui.Unsaved, false},
		{statusui.Saving, true},
		{statusui.Confirmed, false},
		{statusui.SaveFailed, false},
		{statusui.SaveUnknown, false},
	} {
		st.Set(tc.state)
		det.Set("scope detail")
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleStatus, "")
		if !ok || info.Busy != tc.busy {
			t.Fatalf("state %v: ok=%v busy=%v want=%v", tc.state, ok, info.Busy, tc.busy)
		}
		if !tt.HasText("scope detail") {
			t.Fatalf("state %v: missing detail text", tc.state)
		}
	}
}
