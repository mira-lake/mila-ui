package gauge_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	"math"
	"testing"
	"time"
)

func TestGaugeMotionContinuityThresholdAndReduced(t *testing.T) {
	now := time.Unix(1, 0)
	m := gaugecore.GaugeMotion{}
	m.Begin(now, .95, false)
	previous := 0.0
	for i := 0; i <= 700; i += 10 {
		value, active := m.Sample(now.Add(time.Duration(i) * time.Millisecond))
		if value < previous || value > .95 || (i == 700 && active) {
			t.Fatalf("overshoot or failure to settle at %d: %g", i, value)
		}
		previous = value
	}
	at := now.Add(200 * time.Millisecond)
	before, _ := m.Sample(at)
	m.Retarget(at, .1, false)
	after, _ := m.Sample(at)
	if before != after {
		t.Fatal("retarget jumped")
	}
	m.Retarget(at, .8, true)
	value, active := m.Sample(at)
	if value != .8 || active {
		t.Fatal("reduced motion did not land")
	}
	o := gaugecore.GaugeOptions{Thresholds: []gaugecore.GaugeThreshold{{From: 90, Tone: gaugecore.GaugeDanger, Label: "Critical"}, {From: 0, Tone: gaugecore.GaugeSuccess, Label: "Normal"}, {From: 70, Tone: gaugecore.GaugeWarning, Label: "High"}, {From: math.NaN(), Label: "Invalid"}}}
	for _, tc := range []struct {
		value float64
		want  string
	}{{69.999, "Normal"}, {70, "High"}, {89.99, "High"}, {90, "Critical"}} {
		_, label := gaugecore.GaugeBand(o, tc.value)
		if label != tc.want {
			t.Fatalf("threshold at %g: %s", tc.value, label)
		}
	}
}

func TestGaugeMotionTracksContinuousUpdates(t *testing.T) {
	start := time.Unix(1, 0)
	m := gaugecore.GaugeMotion{}
	m.Begin(start, 0, false)
	var displayed float64
	for i := 1; i <= 60; i++ {
		now := start.Add(time.Duration(i) * time.Second / 60)
		target := float64(i) / 60
		m.Retarget(now, target, false)
		displayed, _ = m.Sample(now)
		if displayed < 0 || displayed > target {
			t.Fatalf("continuous updates overshot at %d: %g", i, displayed)
		}
	}
	if displayed < .75 {
		t.Fatalf("continuous updates repeatedly restarted easing: displayed %g, target 1", displayed)
	}
}
