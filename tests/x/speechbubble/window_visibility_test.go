package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestSpeechBubbleDisclosureSnapsWhenUnavailable(t *testing.T) {
	body := strings.Repeat("Long message line that overflows the collapsed preview.\n", 12)
	for _, mode := range []string{"hidden", "inactive", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			expanded := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(disabled).Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Content:      func() { ui.Text(body) },
						Expanded:     expanded,
						PreviewLines: 3,
					})
				})
			}, testkit.WithSize(360, 640))
			tt.SetLocale("en")
			tt.Advance(time.Second)

			setBlocked := func(blocked bool) {
				switch mode {
				case "hidden":
					tt.SetWindowHidden(blocked)
				case "inactive":
					tt.SetWindowActive(!blocked)
				case "disabled":
					disabled.Set(blocked)
				}
				tt.Frame()
				tt.Frame()
			}
			setBlocked(true)
			expanded.Set(true)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("expanding while %s scheduled disclosure frames", mode)
			}
			setBlocked(false)
			if tt.FrameRequested() || !tt.HasText("Show less") {
				t.Fatalf("after restoring from %s, expanded bubble did not settle (pending=%v)", mode, tt.FrameRequested())
			}
			setBlocked(true)
			expanded.Set(false)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("collapsing while window %s scheduled disclosure frames", mode)
			}
		})
	}
}
