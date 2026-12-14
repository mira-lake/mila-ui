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

func TestCompositionInvalidInputsAndKnownZero(t *testing.T) {
	for _, total := range []float64{-1, 0, math.NaN(), math.Inf(1), 10} {
		tt := testkit.New(t, func() {
			statusui.CompositionBar(
				total,
				[]statusui.CompositionPart{{Text: "資料 20 MiB", Amount: 20, Color: s.Palette.Accent}},
				statusui.CompositionOptions{Fallback: prop.Str("ratio unavailable")},
			)
		}, testkit.WithSize(390, 200))
		if _, ok := tt.Find("ratio unavailable"); !ok {
			t.Errorf("total %v fabricated ratio", total)
		}
		if _, ok := tt.Find("資料 20 MiB"); !ok {
			t.Errorf("total %v lost legend", total)
		}
	}
	known := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		statusui.StableValue("0", statusui.ValueOptions{
			Label:   prop.Str("Count"),
			Known:   known.Get,
			Missing: prop.Str("Unknown"),
		})
	}, testkit.WithSize(390, 200))
	if _, ok := tt.Find("Unknown"); !ok {
		t.Fatal("missing lost")
	}
	known.Set(true)
	tt.Frame()
	if _, ok := tt.Find("0"); !ok {
		t.Fatal("known zero lost")
	}
}

func TestLocalRecoveryNeedsCallback(t *testing.T) {
	calls := 0
	secondCalls := 0
	mode := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.DynamicOn(mode.Get, func(m int) {
			var onAction func()
			switch m {
			case 1:
				onAction = func() { calls++ }
			case 2:
				onAction = func() { secondCalls++ }
			}
			statusui.LocalFeedback("Unavailable", statusui.LocalFeedbackOptions{
				ActionLabel: prop.Str("Retry"),
				OnAction:    onAction,
			})
		})
	}, testkit.WithSize(390, 200))
	_ = tt.Click("Retry")
	if calls != 0 {
		t.Fatal("nil callback action")
	}
	mode.Set(1)
	tt.Frame()
	tt.MustClick("Retry")
	if calls != 1 {
		t.Fatal("recovery intent was not delivered")
	}
	mode.Set(2)
	tt.Frame()
	tt.MustClick("Retry")
	if calls != 1 || secondCalls != 1 {
		t.Fatalf("closure replacement failed: calls=%d secondCalls=%d", calls, secondCalls)
	}
}

func TestCompositionTrackRejectsInvalidWithoutLosingBarLegends(t *testing.T) {
	for _, tc := range []struct {
		total, amount float64
		valid         bool
	}{{100, 46.4, true}, {100, 0, true}, {0, 0, false}, {math.NaN(), 1, false}, {math.Inf(1), 1, false}, {100, -1, false}, {100, math.NaN(), false}, {100, math.Inf(1), false}, {100, 101, false}} {
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				statusui.CompositionTrack(
					tc.total,
					[]statusui.CompositionPart{{Text: "track legend", Amount: tc.amount, Color: s.Palette.Accent}},
					statusui.CompositionOptions{Fallback: prop.Str("invalid track")},
				)
				statusui.CompositionBar(
					tc.total,
					[]statusui.CompositionPart{{Text: "bar legend", Amount: tc.amount, Color: s.Palette.Accent}},
					statusui.CompositionOptions{Fallback: prop.Str("invalid bar")},
				)
			})
		}, testkit.WithSize(390, 300))
		if tt.HasText("invalid track") == tc.valid || tt.HasText("invalid bar") == tc.valid {
			t.Fatalf("validation differs: %+v", tc)
		}
		if tt.HasText("track legend") || !tt.HasText("bar legend") {
			t.Fatal("legend responsibility changed")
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
