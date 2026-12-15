package button_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonPhaseAcrossEpoch(t *testing.T) {
	for name, at := range map[string]time.Time{"pre-epoch": time.Unix(-1, 0), "epoch": time.Unix(0, 0)} {
		t.Run("outline/"+name, func(t *testing.T) {
			view := func() {
				style := button.Style{IconOnly: true, Busy: prop.True}
				button.LoadingButton("Load", button.Options{Style: style})
			}
			// 546 seconds is an integer number of both 2.1s and 2.6s cycles.
			positive := time.Unix(1092+at.Unix()%546, 0)
			before := testkit.New(t, view, testkit.WithSize(44, 44), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(at))
			after := testkit.New(t, view, testkit.WithSize(44, 44), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(positive))
			before.SetScale(3)
			after.SetScale(3)
			var initial []byte
			var moved bool
			for _, delta := range []time.Duration{0, 350 * time.Millisecond, 700 * time.Millisecond, 700 * time.Millisecond} {
				for _, tt := range []*testkit.Harness{before, after} {
					tt.Advance(delta)
					tt.Frame()
				}
				got, want := bytes.Clone(before.Image().Pix), bytes.Clone(after.Image().Pix)
				if !bytes.Equal(got, want) {
					t.Fatalf("render differs at equivalent phases %v and %v", before.Now(), after.Now())
				}
				if initial == nil {
					initial = bytes.Clone(got)
				} else if !bytes.Equal(initial, got) {
					moved = true
				}
			}
			if !moved {
				t.Fatal("marker stayed still for all sampled phases")
			}
		})
	}
}
