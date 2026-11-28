package skeleton_test

import (
	"bytes"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
)

func TestPaintBeforeUnixEpoch(t *testing.T) {
	view := func(c *ui.Context) {
		style := skeleton.Style{Animation: skeleton.Shimmer}
		skeleton.Block(c, skeleton.BlockOptions{Style: style, Width: 96, Height: 12})
		skeleton.Circle(c, 16, skeleton.Style{Animation: skeleton.Pulse})
		skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 2, LineHeight: 8})
	}
	// Tester samples the host clock once, then Advance drives its paint timers.
	start := func(ms int64) *ui.Tester {
		date := js.Global().Get("Date")
		prototype := date.Get("prototype")
		getTime := prototype.Get("getTime")
		prototype.Set("getTime", getTime.Call("bind", date.New(ms)))
		defer prototype.Set("getTime", getTime)
		tt := ui.NewTester(view, 120, 70)
		if tt.Now().UnixMilli() != ms {
			t.Fatalf("tester clock = %v, want Unix millisecond %d", tt.Now(), ms)
		}
		return tt
	}
	// Start the host clocks on whole seconds, 72 seconds (whole turns) apart.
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
