package tag_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestPaintBeforeUnixEpoch(t *testing.T) {
	makeView := func() func() {
		return func() {
			on := ui.NewSignal(true)
			o := tag.Options{Icon: icons.ArrowRight, Spin: prop.True}
			tag.Tag("Working", o)
			tag.CheckableTag(on, "Active", o)
		}
	}
	// Start the host clocks on whole seconds, 72 seconds (whole turns) apart.
	before := testkit.New(t, makeView(), testkit.WithNow(time.UnixMilli(-1000)), testkit.WithSize(120, 70))
	after := testkit.New(t, makeView(), testkit.WithNow(time.UnixMilli(71_000)), testkit.WithSize(120, 70))
	initial := bytes.Clone(before.Image().Pix)
	advanced := false
	for _, delta := range []time.Duration{0, 317 * time.Millisecond, 683 * time.Millisecond, 137 * time.Millisecond} {
		before.Advance(delta)
		after.Advance(delta)
		if !bytes.Equal(before.Image().Pix, after.Image().Pix) {
			t.Fatalf("paint differs at equivalent phases %v and %v", before.Now(), after.Now())
		}
		if !bytes.Equal(initial, before.Image().Pix) {
			advanced = true
		}
	}
	if !advanced {
		t.Fatal("indicator did not advance across the epoch")
	}
}
