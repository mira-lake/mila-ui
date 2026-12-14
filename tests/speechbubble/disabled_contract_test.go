package speechbubble_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestSpeechBubbleDisabledContracts(t *testing.T) {
	t.Run("attachment", func(t *testing.T) {
		var opened int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return speechbubble.Attachment(speechbubble.AttachmentOptions{
					Name:     prop.Str("spec.pdf"),
					Metadata: prop.Str("128 KB"),
					OnOpen:   func() { opened++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if r, ok := h.Find("spec.pdf"); ok {
					h.ClickAt(r.Center())
				}
			},
			Fires: func() int { return opened },
		})
	})

	t.Run("bubble_inline_tag", func(t *testing.T) {
		const body = "Run /plan now"
		tag := makeTag(body, "/plan", "plan", speechbubble.TagCommand, "Plan command")
		var clicked int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return speechbubble.Bubble(speechbubble.Options{
					Text:             prop.Str(body),
					PreviewLines:     -1,
					InlineTags:       []speechbubble.InlineTag{tag},
					OnInlineTagClick: func(speechbubble.InlineTag) { clicked++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if r, ok := h.Find("/plan"); ok {
					h.ClickAt(r.Center())
				}
			},
			Fires: func() int { return clicked },
		})
	})

	t.Run("bubble_disclosure", func(t *testing.T) {
		body := strings.Repeat("Long message line for disabled disclosure check.\n", 10)
		var toggles int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				expanded := ui.NewSignal(false)
				ui.Watch(expanded.Get, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return speechbubble.Bubble(speechbubble.Options{
					Text:         prop.Str(body),
					Expanded:     expanded,
					PreviewLines: 2,
					Attachments: func() {
						speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf")})
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				for _, label := range []string{"Show all", "Show less", "展开全部", "收起"} {
					if r, ok := h.Find(label); ok {
						h.ClickAt(r.Center())
						return
					}
				}
			},
			Fires: func() int { return toggles },
		})
	})
}
