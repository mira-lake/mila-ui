package status_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestPaintBeforeUnixEpoch(t *testing.T) {
	view := func() {
		marker := ui.Box().Style(s.Size(24, 24), s.Align(s.Center), s.Justify(s.Center))
		glyph, ink := status.StatusRunning.Glyph(), status.StatusRunning.Color()
		status.Symbol(marker, func() status.State { return status.StatusRunning }, status.SymbolOptions{
			Glyph: func() *ui.SVG { return glyph },
			Color: func() s.Color { return ink },
			Size:  17,
		})
	}
	start := func(ms int64) *testkit.Harness {
		tt := testkit.New(t, view, testkit.WithSize(120, 70), testkit.WithNow(time.UnixMilli(ms)))
		return tt
	}
	// Start the clocks on whole seconds, 72 seconds (whole turns) apart.
	before, after := start(-1000), start(71_000)
	initial := bytes.Clone(before.Image().Pix)
	for _, delta := range []time.Duration{0, 317 * time.Millisecond, 683 * time.Millisecond, 137 * time.Millisecond} {
		before.Advance(delta)
		after.Advance(delta)
		if !bytes.Equal(before.Image().Pix, after.Image().Pix) {
			t.Fatalf("paint differs at equivalent phases %v and %v", before.Now(), after.Now())
		}
	}
	if bytes.Equal(initial, before.Image().Pix) {
		t.Fatal("indicator did not advance across the epoch")
	}
}
