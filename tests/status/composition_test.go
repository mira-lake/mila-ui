package status_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	statusui "github.com/mira-lake/mila-ui/ui/status"
)

func TestCompositionTrackValidationAndNoInlineLegends(t *testing.T) {
	for _, tc := range []struct {
		total, amount float64
		valid         bool
	}{
		{100, 46.4, true},
		{100, 0, true},
		{-1, 20, false},
		{0, 0, false},
		{10, 20, false},
		{math.NaN(), 1, false},
		{math.Inf(1), 1, false},
		{100, -1, false},
		{100, math.NaN(), false},
		{100, math.Inf(1), false},
		{100, 101, false},
	} {
		tt := testkit.New(t, func() {
			statusui.CompositionTrack(
				tc.total,
				[]statusui.CompositionPart{{Text: "track legend", Amount: tc.amount, Color: s.Palette.Accent}},
				statusui.CompositionOptions{Fallback: prop.Str("invalid track")},
			)
		}, testkit.WithSize(390, 200))
		if tt.HasText("invalid track") == tc.valid {
			t.Fatalf("validation differs: %+v", tc)
		}
		if tt.HasText("track legend") {
			t.Fatal("CompositionTrack rendered inline legend text")
		}
	}
}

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
