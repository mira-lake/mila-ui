package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestSpeechBubbleDisclosureSnapsWhenWindowHiddenOrInactive(t *testing.T) {
	body := strings.Repeat("Long message line that overflows the collapsed preview.\n", 12)
	for _, mode := range []string{"hidden", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			expanded := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					c.Key("msg")
					speechbubble.Bubble(c, speechbubble.Options{
						Content:      func() { ui.Text(c, body) },
						Expanded:     &expanded,
						PreviewLines: 3,
					})
				})
			}, 360, 640)
			tt.SetLocale("en")
			tt.Advance(time.Second)

			if mode == "hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.SetWindowActive(false)
			}
			tt.Frame()

			expanded = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("expanding while window %s scheduled disclosure frames", mode)
			}

			if mode == "hidden" {
				tt.SetWindowHidden(false)
			} else {
				tt.SetWindowActive(true)
			}
			tt.Frame()
			if tt.FramePending() || !tt.HasText("Show less") {
				t.Fatalf("after restoring window from %s, expanded bubble did not settle immediately (pending=%v)", mode, tt.FramePending())
			}

			if mode == "hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.SetWindowActive(false)
			}
			tt.Frame()

			expanded = false
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("collapsing while window %s scheduled disclosure frames", mode)
			}
		})
	}
}
