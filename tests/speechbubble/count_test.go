package speechbubble_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestBubbleAttachmentCountFollowsDisclosureAndHostUpdates(t *testing.T) {
	for _, locale := range []struct{ language, more, four, one string }{
		{"zh-Hans", "展开全部", "附件 4 个", "附件 1 个"},
		{"en", "Show all", "4 attachments", "1 attachment"},
	} {
		t.Run(locale.language, func(t *testing.T) {
			count := ui.NewSignal(4)
			expanded := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.DynamicOn(count.Get, func(n int) {
					speechbubble.Bubble(speechbubble.Options{
						Text: prop.Str(strings.Repeat("Message line.\n", 10)), Expanded: expanded,
						AttachmentCount: n, Attachments: func() {
							for range n {
								speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf")})
							}
						},
					})
				})
			}, testkit.WithSize(260, 1000))
			tt.SetLocale(locale.language)
			tt.Advance(time.Second)
			toggle, ok := tt.Find(locale.more)
			hint, visible := tt.Find(locale.four)
			if !ok || !visible || hint.X < toggle.X+toggle.W || hint.X+hint.W > 260 ||
				math.Abs(float64(hint.Y+hint.H/2-toggle.Y-toggle.H/2)) > 1 {
				t.Fatalf("attachment count is not aligned beside disclosure: toggle=%+v count=%+v", toggle, hint)
			}
			if _, action := tt.AccessByRole(ui.RoleButton, locale.four); action {
				t.Fatal("attachment summary became another action")
			}
			if err := tt.Click(locale.more); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !expanded.Peek() || !tt.HasText(locale.four) || tt.FrameRequested() {
				t.Fatal("opening lost the count or failed to settle")
			}
			count.Set(1)
			tt.Frame()
			tt.Advance(time.Second)
			if !tt.HasText(locale.one) || tt.HasText(locale.four) {
				t.Fatal("attachment count or plural did not follow the host")
			}
			for _, empty := range []int{0, -1} {
				count.Set(empty)
				tt.Frame()
				tt.Advance(time.Second)
				if tt.HasText(locale.one) || tt.HasText(locale.four) {
					t.Fatal("nonpositive count kept the summary")
				}
			}
		})
	}
}
