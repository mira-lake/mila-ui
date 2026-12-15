package speechbubble_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestSpeechBubbleZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	expanded := ui.NewSignal(false)
	const body = "Run /check against the workspace and confirm every artifact stays reproducible across runs. " +
		"Include a summary of layout timings, memory usage, and teardown diagnostics for the release log."

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				speechbubble.Bubble(speechbubble.Options{
					Text:         prop.Str(body),
					Metadata:     prop.Str("10:42"),
					Alignment:    speechbubble.End,
					MaxWidth:     360,
					PreviewLines: 2,
					Expanded:     expanded,
					InlineTags: []speechbubble.InlineTag{
						{ID: "cmd-check", Start: 4, End: 10, Kind: speechbubble.TagCommand, Label: "/check"},
					},
					Attachments: func() {
						speechbubble.Attachment(speechbubble.AttachmentOptions{
							Name:     prop.Str("report.md"),
							Metadata: prop.Str("4.2 KB"),
							OnOpen:   func() {},
						})
					},
					AttachmentCount: 1,
				}).Key("speechbubble-idle")
			})
		})
	}, testkit.WithSize(480, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle expanded preview state and verify animated height/fade settles cleanly to zero idle repaints.
	expanded.Set(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	expanded.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
