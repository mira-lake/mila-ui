package meter_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			meter.CompositionTrack(
				tc.total,
				[]meter.CompositionPart{{Text: "track legend", Amount: tc.amount, Color: s.Palette.Accent}},
				meter.CompositionOptions{Fallback: prop.Str("invalid track")},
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

func TestCompositionInPlaceSliceMutation(t *testing.T) {
	partsBacking := []meter.CompositionPart{
		{Amount: 30, Color: s.Palette.Accent, Text: "Initial 30%"},
	}
	partsSig := ui.NewSignalFunc(partsBacking, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			meter.CompositionTrack(100.0, partsSig, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	if tt.HasText("Invalid") {
		t.Fatalf("valid initial composition track rendered fallback: %v", tt.Texts())
	}

	// Mutate backing slice in-place and notify without changing slice header.
	partsBacking[0].Amount = 150
	partsSig.Set(partsBacking)
	tt.Frame()

	if !tt.HasText("Invalid") {
		t.Fatalf("in-place composition slice mutation did not propagate to CompositionTrack: %v", tt.Texts())
	}
}
