package dragmotion_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
)

func TestSprings(t *testing.T) {
	for _, tc := range []struct {
		name     string
		got      ui.Animation
		duration time.Duration
		bounce   float64
	}{
		{"neighbor", dragmotion.NeighborSpring(), 220 * time.Millisecond, .03},
		{"settle", dragmotion.SettleSpring(), 195 * time.Millisecond, .02},
		{"decline", dragmotion.DeclineSpring(), 250 * time.Millisecond, .14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.Spring.Duration != tc.duration || tc.got.Spring.Bounce != tc.bounce {
				t.Fatalf("spring = %+v, want duration %v and bounce %v", tc.got.Spring, tc.duration, tc.bounce)
			}
		})
	}
}

func TestTiming(t *testing.T) {
	if dragmotion.DropGlowHold != 150*time.Millisecond {
		t.Errorf("drop glow hold = %v", dragmotion.DropGlowHold)
	}
	if dragmotion.AutoScrollMaxDelta != 40*time.Millisecond {
		t.Errorf("auto-scroll max delta = %v", dragmotion.AutoScrollMaxDelta)
	}
	if dragmotion.TimerTickPad != time.Millisecond {
		t.Errorf("timer tick pad = %v", dragmotion.TimerTickPad)
	}
}
