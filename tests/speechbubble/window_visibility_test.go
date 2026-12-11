package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestSpeechBubbleDisclosureSnapsWhenWindowHiddenOrInactive(t *testing.T) {
	body := strings.Repeat("Long message line that overflows the collapsed preview.\n", 12)
	for _, mode := range []string{"hidden", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			expanded := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Content:      func() { ui.Text(body) },
						Expanded:     expanded,
						PreviewLines: 3,
					})
				})
			}, testkit.WithSize(360, 640))
			tt.SetLocale("en")
			tt.Advance(time.Second)

			if mode == "hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.SetWindowActive(false)
			}
			tt.Frame()

			expanded.Set(true)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("expanding while window %s scheduled disclosure frames", mode)
			}

			if mode == "hidden" {
				tt.SetWindowHidden(false)
			} else {
				tt.SetWindowActive(true)
			}
			tt.Frame()
			if tt.FrameRequested() || !tt.HasText("Show less") {
				t.Fatalf("after restoring window from %s, expanded bubble did not settle immediately (pending=%v)", mode, tt.FrameRequested())
			}

			if mode == "hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.SetWindowActive(false)
			}
			tt.Frame()

			expanded.Set(false)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("collapsing while window %s scheduled disclosure frames", mode)
			}
		})
	}
}
