package markdowneditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMarkdownEditorZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st markdowneditor.State
	t.Cleanup(st.Dismiss)
	st.SetMarkdown("# Project Notes\n\nInitial paragraph with **bold** text and `code`.\n\n- First item\n- Second item\n")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
					Label:       prop.Str("Notes editor"),
					Placeholder: prop.Str("Write markdown..."),
					Height:      420,
					CodeStyle:   codeblock.CodeStyleMila,
					ColorMode:   codeblock.CodeColorAuto,
				}).Key("markdowneditor-idle")
			})
		})
	}, testkit.WithSize(840, 520))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch to Source mode, settle, and verify zero idle repaints.
	st.SetMode(markdowneditor.ModeSource)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Return to Rich mode with formatting bar open, settle, verify zero idle repaints, then unmount while open.
	st.SetMode(markdowneditor.ModeRich)
	st.SetFormattingOpen(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus the rich-text surface while formatting bar is open, then verify clean unmount tears down timers and overlays.
	if a, ok := h.AccessByRole(ui.RoleTextField, "Notes editor"); ok {
		h.ClickAt(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 24})
		h.SettleFrames(4)
	}
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
