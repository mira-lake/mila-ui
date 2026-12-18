package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMarkdownReaderZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st markdownui.State
	t.Cleanup(st.Reset)

	const doc = "# Release Notes\n\n" +
		"Settled prose with **bold**, *italic*, and `inline` code.\n\n" +
		"## Highlights\n\n" +
		"- Zero idle frame requests at rest\n" +
		"- Deterministic unmount teardown\n\n" +
		"```go\npackage main\n\nfunc main() {}\n```\n"
	source := ui.NewSignal(doc)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				markdownui.Reader(&st, source, markdownui.MarkdownReaderOptions{
					Title:         prop.Str("RELEASE.md"),
					Height:        360,
					Controls:      true,
					CopySource:    true,
					CopyCode:      true,
					TrackHeadings: true,
					FocusRail:     true,
					Find:          true,
					Style:         codeblock.CodeStyleMila,
					ColorMode:     codeblock.CodeColorAuto,
				}).Key("markdown-reader-idle")
			})
		})
	}, testkit.WithSize(760, 520))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open find bar, search, close find bar, and verify return to zero idle repaints.
	st.SetFindOpen(true)
	st.SetFindQuery("idle")
	h.SettleFrames(4)
	st.SetFindOpen(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reopen find bar (focusing its native text input) and verify clean unmount tears down timers.
	st.SetFindOpen(true)
	h.SettleFrames(2)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Reset()
}
