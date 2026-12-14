package toggle_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestPaintBeforeUnixEpoch(t *testing.T) {
	start := func(ms int64) *testkit.Harness {
		on := ui.NewSignal(true)
		h := testkit.New(t, func() {
			toggle.Switch(on, toggle.SwitchOptions{Busy: prop.True})
		}, testkit.WithSize(120, 70), testkit.WithNow(time.UnixMilli(ms).UTC()))
		// testkit.New runs one initial Frame() after setting WithNow (+16 ms).
		if got := h.Now().UnixMilli(); got < ms || got > ms+32 {
			t.Fatalf("tester clock = %v, want near Unix millisecond %d", h.Now(), ms)
		}
		return h
	}
	// Start host clocks on whole seconds, 72 seconds (whole turns) apart.
	before, after := start(-1000), start(71_000)
	if before.Now().UnixMilli() >= 0 || after.Now().Sub(before.Now()) != 72*time.Second {
		t.Fatalf("clocks before=%v after=%v not 72s apart across epoch", before.Now(), after.Now())
	}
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
