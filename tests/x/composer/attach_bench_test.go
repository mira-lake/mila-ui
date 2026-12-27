package composer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func BenchmarkAttachAnchors(b *testing.B) {
	for _, count := range []int{1, 10, 100} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			st := composer.NewState()
			ids := make([]string, count)
			for i := range ids {
				ids[i] = st.AddPastedSnippet("payload").ID
			}
			tt := attachHarness(b, st, composer.Options{})
			text := strings.Repeat("字", 1000)
			b.ReportAllocs()
			for b.Loop() {
				st.ReplaceDraft(text)
				for _, id := range ids {
					st.QueueAttachmentAnchor(id, "paste", "snippet")
				}
				tt.Frame()
				tt.Frame()
			}
			if len(st.References()) != count {
				b.Fatalf("missing anchors %v", st.Text)
			}
		})
	}
}

func BenchmarkAttachRefresh(b *testing.B) {
	for _, kind := range []string{"cards", "empty slots", "disabled"} {
		b.Run(kind, func(b *testing.B) {
			st := composer.NewState()
			o := composer.Options{}
			switch kind {
			case "cards":
				for i := range 100 {
					st.AddDraftAttachment(composer.QueuedAttachment{Name: fmt.Sprint(i)})
					st.AddPastedSnippet("payload")
				}
			case "empty slots":
				o.DraftBox.Slots = 8
				for i := 1; i < 8; i++ {
					st.SelectDraftSlot(i)
					st.ReplaceDraft(strings.Repeat(" ", 1<<18))
				}
				st.SelectDraftSlot(0)
			}
			b.Cleanup(st.Close)
			o.Attachments.Enabled = prop.True
			tt := testkit.NewToolbar(b, 860, 480, false, func() { composer.Composer(st, o).Disabled(kind == "disabled") })
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				st.Refresh()
				tt.Frame()
			}
		})
	}
}
