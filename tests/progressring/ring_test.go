package progressring_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProgressRingSizesAndSemantics(t *testing.T) {
	cases := []struct {
		size float32
		want float32
	}{
		{progressring.Small, 20},
		{progressring.Medium, 24},
		{progressring.Large, 28},
		{progressring.XLarge, 36},
		{0, 28},
		{-10, 28},
		{float32(math.NaN()), 28},
		{8, 16},
		{96, 64},
	}
	for _, tc := range cases {
		tt := ui.NewTester(func(c *ui.Context) {
			progressring.Ring(c, progressring.Options{
				Total: 5, Completed: 3, InProgress: 1,
				Size: tc.size, Center: "3", Label: "Plan progress",
			})
		}, 120, 120)
		n, ok := tt.AccessByRole(ui.RoleMeter, "Plan progress")
		if !ok || n.Bounds.W != tc.want || n.Bounds.H != tc.want {
			t.Fatalf("size %v: bounds=%+v ok=%v want=%v", tc.size, n.Bounds, ok, tc.want)
		}
		if n.Min != 0 || n.Max != 5 || n.Now != 3 || n.Value != "3 / 5" {
			t.Fatalf("unexpected meter range/value: min=%v max=%v now=%v value=%q", n.Min, n.Max, n.Now, n.Value)
		}
		if tt.HasText("3") != (tc.want >= 22) {
			t.Fatalf("size %v (resolved %v): center text visibility mismatch", tc.size, tc.want)
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Plan progress") {
			t.Fatal("progress ring became a keyboard focus stop")
		}
	}

	ttZero := ui.NewTester(func(c *ui.Context) {
		progressring.Ring(c, progressring.Options{Total: 0, Label: "Empty plan"})
	}, 80, 80)
	if _, ok := ttZero.AccessByRole(ui.RoleGroup, "Empty plan"); !ok {
		t.Fatal("empty progress ring missing group semantics")
	}
}

func TestProgressRingDiscreteAndContinuousModes(t *testing.T) {
	render := func(total, done, active int, dark bool) []byte {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			progressring.Ring(c, progressring.Options{
				Total: total, Completed: done, InProgress: active,
				Size: progressring.Large,
			})
		}, 60, 60)
		if tt.FramePending() {
			t.Fatal("initial mount started an unrequested animation")
		}
		return bytes.Clone(tt.Image().Pix)
	}

	for _, dark := range []bool{false, true} {
		// Single item is unbroken, whereas 2+ items have discrete notches.
		one := render(1, 1, 0, dark)
		two := render(2, 2, 0, dark)
		if bytes.Equal(one, two) {
			t.Fatalf("dark=%v: 1-item solid ring matched 2-segment ring", dark)
		}

		// 5 items with 3 done differs from 5 items with 2 done and from 5 items with 3 done + 1 active.
		five2 := render(5, 2, 0, dark)
		five3 := render(5, 3, 0, dark)
		five3Active := render(5, 3, 1, dark)
		if bytes.Equal(five2, five3) || bytes.Equal(five3, five3Active) {
			t.Fatalf("dark=%v: segmented progress did not reflect completed/in-progress counts", dark)
		}

		// > 8 items falls back smoothly to a continuous progress ring.
		twelve0 := render(12, 0, 0, dark)
		twelve6 := render(12, 6, 0, dark)
		twelve12 := render(12, 12, 0, dark)
		if bytes.Equal(twelve0, twelve6) || bytes.Equal(twelve6, twelve12) {
			t.Fatalf("dark=%v: continuous fallback did not reflect ratio", dark)
		}
	}
}

func TestProgressRingTransitionsAndReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		done := 2
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(true))
			progressring.Ring(c, progressring.Options{
				Total: 5, Completed: done, InProgress: 1,
				Size: progressring.Large, Center: "2", ReduceMotion: reduced,
			})
		}, 80, 80)
		if tt.FramePending() {
			t.Fatal("initial mount left pending frame")
		}

		done = 3
		tt.Frame()
		if reduced {
			if tt.FramePending() {
				t.Fatal("reduced motion queued animation frames")
			}
			continue
		}
		if !tt.FramePending() {
			t.Fatal("state change did not animate")
		}
		mid := bytes.Clone(tt.Image().Pix)
		tt.Advance(90 * time.Millisecond)
		if bytes.Equal(mid, tt.Image().Pix) {
			t.Fatal("progress ring did not advance mid-transition")
		}
		tt.Advance(250 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("transition did not settle within 340ms")
		}
		settled := builds
		tt.Advance(time.Second)
		if tt.FramePending() || builds != settled {
			t.Fatalf("settled ring stayed active while idle: pending=%v builds=%d->%d", tt.FramePending(), settled, builds)
		}
	}
}
