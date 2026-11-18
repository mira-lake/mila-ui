package toggle_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchKeyedInstancesSettleAndUnmount(t *testing.T) {
	first, second := false, true
	mounted, busy := true, false
	builds, changes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Padding(12).Children(func() {
			if mounted {
				c.Key("first")
				toggle.Switch(c, &first, toggle.SwitchOptions{Label: "First", Busy: busy}).OnChange(func() { changes++ })
			}
			c.Key("second")
			toggle.Switch(c, &second, toggle.SwitchOptions{Label: "Second"}).OnChange(func() { changes++ })
		})
	}, 140, 110)
	switchClick(t, tt, "First")
	if !first || !second || changes != 1 {
		t.Fatalf("first activation: values=%v,%v changes=%d", first, second, changes)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("Tab did not move to the second switch")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("Shift+Tab did not return to the first switch")
	}
	tt.Move(130, 100)
	tt.Advance(time.Second)
	assertIdle := func() {
		t.Helper()
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("view did not settle: builds %d -> %d, pending=%v", before, builds, tt.FramePending())
		}
	}
	assertIdle()

	busy = true
	tt.Frame()
	frame := bytes.Clone(tt.Image().Pix)
	before := builds
	tt.Advance(200 * time.Millisecond)
	if before != builds || bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("busy switch must animate through paint alone")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	frame = bytes.Clone(tt.Image().Pix)
	assertIdle()
	if !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("system reduced-motion preference did not stop the busy face")
	}

	tt.SetPreferences(ui.Preferences{})
	mounted = false
	tt.Frame()
	assertIdle()
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "First"); ok {
		t.Fatal("unmounted switch is still accessible")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("remaining switch lost its Tab stop")
	}
	tt.Key(0, ui.KeySpace)
	if !first || second || changes != 2 {
		t.Fatalf("second activation: values=%v,%v changes=%d", first, second, changes)
	}
	busy, mounted = false, true
	tt.Frame()
	if !switchAccess(t, tt, "First").Checked || switchAccess(t, tt, "Second").Checked || changes != 2 {
		t.Fatal("remount changed caller-owned state or published intent")
	}
}
