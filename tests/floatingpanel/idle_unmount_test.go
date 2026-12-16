package floatingpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFloatingPanelZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	detail := ui.NewSignal("Initial summary")
	var state floatingpanel.State
	t.Cleanup(state.Dismiss)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					floatingpanel.Trigger(&state, "Open details", floatingpanel.TriggerOptions{}).Key("fp-trigger")

					floatingpanel.Panel(&state, floatingpanel.PanelOptions{
						Title:           prop.Str("Details"),
						Subtitle:        prop.Str("Workspace summary"),
						ShowCloseButton: true,
					}, func() {
						ui.Text(detail)
					}, func() {
						button.Button("Refresh", button.Options{
							Style: button.Style{Variant: button.Primary, Size: button.Small},
						}).Key("fp-refresh").OnClick(func() {
							detail.Set("Updated summary")
						})
					}).Key("fp-panel")
				})
			})
		})
	}, testkit.WithSize(720, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the floating panel overlay, settle, check zero idle repaints, trigger an in-panel action, then unmount while open.
	h.MustClick("Open details")
	testkit.Settle(t, h, 120)
	if !state.IsOpen() || !h.HasText("Workspace summary") {
		t.Fatalf("floating panel did not open: open=%t texts=%v", state.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Refresh")
	testkit.Settle(t, h, 120)
	if !h.HasText("Updated summary") {
		t.Fatalf("in-panel action did not update body: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	state.Dismiss()
}

func TestFloatingTextPanelActiveCaretCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	source := ui.NewSignal(floatingpanel.Source{
		ID:       "doc-1/title",
		Revision: 1,
		Value:    "Quarterly architecture review",
	})
	var state floatingpanel.State
	t.Cleanup(state.Dismiss)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					floatingpanel.Trigger(&state, "Edit title", floatingpanel.TriggerOptions{
						OnOpen: func() {
							state.OpenDraft(state.Anchor(), source.Peek())
						},
					}).Key("fp-text-trigger")

					floatingpanel.TextPanel(&state, source.Get, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:    prop.Str("Edit title"),
							Subtitle: prop.Str("Workspace document"),
						},
						Label:       prop.Str("Document title"),
						Placeholder: prop.Str("Enter title"),
						CancelLabel: prop.Str("Cancel"),
						SubmitLabel: prop.Str("Save"),
						OnConfirm: func(ch floatingpanel.Change) error {
							cur := source.Peek()
							cur.Value = ch.Value
							cur.Revision++
							source.Set(cur)
							return nil
						},
					}).Key("fp-text-panel")
				})
			})
		})
	}, testkit.WithSize(720, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open TextPanel (which focuses the text input and starts the native caret blink timer),
	// move focus to Cancel to confirm idle stability when caret is inactive, then refocus the
	// editor and unmount while open to verify clean timer and overlay teardown.
	h.MustClick("Edit title")
	h.SettleFrames(12)
	if !state.IsOpen() || !h.HasText("Workspace document") {
		t.Fatalf("TextPanel did not open: open=%t texts=%v", state.IsOpen(), h.Texts())
	}
	h.MustFocus("Cancel")
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustFocus("Document title")
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
	state.Dismiss()
}
