package codeblock_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeBlockZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	source := ui.NewSignal("package sample\n\nfunc Answer() int {\n\treturn 42\n}\n")
	var st codeblock.State

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(520), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{
					Title:       prop.Str("sample.go"),
					Language:    prop.Str("go"),
					Copy:        true,
					Collapsible: true,
					Controls:    true,
					Highlights:  []codeblock.CodeLineRange{{First: 3, Last: 5}},
				}).Key("codeblock-idle")
			})
		})
	}, testkit.WithSize(600, 420))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle line numbers, soft wrap, update source, settle, and re-verify zero idle repaints.
	st.SetLineNumbers(true)
	st.SetWrap(true)
	source.Set("package sample\n\nfunc Answer() int {\n\treturn 43\n}\n")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Collapse and re-expand the code block, settle, verify zero idle repaints, then unmount cleanly.
	st.SetCollapsed(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	st.SetCollapsed(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the Go-to-line panel via Ctrl+G, verify its input owns focus, then unmount while focused.
	clickCodeBody(t, h.Tester, "sample.go")
	h.Key(ui.Ctrl, ui.KeyG)
	h.SettleFrames(4)
	if !h.Focused("Go to line") {
		t.Fatal("Go to line input did not receive focus after Ctrl+G")
	}
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
}
