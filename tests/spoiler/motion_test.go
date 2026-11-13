package spoiler_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spoiler"
)

func TestConcealedMotionPaintsWithoutRebuildingAndPauses(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil} {
		var state spoiler.State
		options := spoiler.Options{Label: "Account", Variant: variant}
		builds := 0
		offscreen := false
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Scroll(c).Size(300, 100).Children(func() {
				if offscreen {
					ui.Box(c).Height(400).Shrink(0)
				}
				c.Key("account")
				spoiler.Text(c, &state, "reader@example.com", options)
			})
		}, 300, 100)
		tt.SetLocale("en")
		before, count := snapshot(t, tt), builds
		tt.Advance(240 * time.Millisecond)
		if bytes.Equal(before, snapshot(t, tt)) || builds != count || !tt.FramePending() {
			t.Fatalf("variant %d: concealed motion must repaint without rebuilding", variant)
		}
		if tt.HasText("reader@example.com") {
			t.Fatal("moving cover exposed the concealed value")
		}
		assertResting := func(reason string) {
			t.Helper()
			still, n := snapshot(t, tt), builds
			tt.Advance(time.Second)
			if !bytes.Equal(still, snapshot(t, tt)) || builds != n || tt.FramePending() {
				t.Fatalf("variant %d: motion continued %s", variant, reason)
			}
		}
		options.Disabled = true
		tt.Frame()
		assertResting("while disabled")
		options.Disabled = false
		offscreen = true
		tt.Frame()
		assertResting("outside the scroll viewport")
		offscreen = false
		tt.Frame()
		tt.Advance(140 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("concealed motion failed to resume in view")
		}
		state.Revealed = true
		tt.Frame()
		tt.Advance(time.Second)
		assertResting("after the reveal settled")
		state.Revealed = false
		tt.Frame()
		if tt.HasText("reader@example.com") {
			t.Fatal("reconcealment left readable text in its transition")
		}
		tt.Advance(time.Second)
		if !tt.FramePending() {
			t.Fatal("reconcealed cover failed to resume idle motion")
		}
		options.ReduceMotion = true
		tt.Frame()
		assertResting("with instance reduced motion")
		options.ReduceMotion = false
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		assertResting("with system reduced motion")
	}
}
