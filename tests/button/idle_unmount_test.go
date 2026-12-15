package button_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestButtonZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	toggled := ui.NewSignal(false)
	boldOn := ui.NewSignal(true)
	italicOn := ui.NewSignal(false)
	menuOpen := ui.NewSignal(false)
	var undoState button.UndoButtonState
	t.Cleanup(undoState.Close)

	clicks := 0
	toggleItems := []button.ToggleItem{
		{ID: "bold", Label: "Bold", On: boldOn},
		{ID: "italic", Label: "Italic", On: italicOn},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					button.ActionGroup().Children(func() {
						button.Button("Save", button.Options{
							Style: button.Style{Variant: button.Primary},
						}).Key("save-btn").OnClick(func() { clicks++ })

						button.ToggleButton(toggled, "Pin", button.Options{
							Style: button.Style{Variant: button.Neutral},
						}).Key("pin-toggle")

						button.CopyButton("Copy", "sample payload", button.CopyButtonOptions{}).Key("copy-btn")

						parts := button.MenuButton(menuOpen, "More actions", button.Options{
							Style: button.Style{Variant: button.Neutral},
						})
						parts.Trigger.Key("menu-btn")
						parts.Popup(func(ui.Element) {
							parts.Item().Label("Duplicate").OnClick(func() { menuOpen.Set(false) }).Children(func() {
								ui.Text("Duplicate")
							})
							parts.Item().Label("Archive").OnClick(func() { menuOpen.Set(false) }).Children(func() {
								ui.Text("Archive")
							})
						})
					})

					button.ToggleGroup(toggleItems, button.ToggleGroupOptions{
						Label: prop.Str("Formatting"),
					}).Key("toggle-group")

					button.UndoButton(&undoState, "Delete item", button.UndoButtonOptions{
						Duration: 400 * time.Millisecond,
						OnCommit: func(ticket uint64) {
							undoState.Complete(ticket, nil)
						},
					}).Key("undo-btn")

					button.IconButton("Inspect", icons.Search(), button.Style{Variant: button.Quiet}).Key("icon-btn")
				})
			})
		})
	}, testkit.WithSize(520, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger real button and toggle interactions, then verify settled zero idle repaints.
	h.MustClick("Save")
	h.MustClick("Pin")
	h.MustClick("Italic")
	testkit.Settle(t, h, 120)
	if clicks != 1 || !toggled.Peek() || !italicOn.Peek() {
		t.Fatalf("unexpected interaction state: clicks=%d toggled=%t italic=%t", clicks, toggled.Peek(), italicOn.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the MenuButton popup, verify it settles cleanly, then unmount while open.
	h.MustClick("More actions")
	testkit.Settle(t, h, 120)
	if !menuOpen.Peek() || !h.HasText("Duplicate") {
		t.Fatalf("MenuButton popup did not open before unmount check: open=%t texts=%v", menuOpen.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	undoState.Close()
}

func TestButtonActiveUndoCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var undoState button.UndoButtonState
	t.Cleanup(undoState.Close)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				button.UndoButton(&undoState, "Purge cache", button.UndoButtonOptions{
					Duration: 2 * time.Second,
					OnCommit: func(ticket uint64) {
						undoState.Complete(ticket, nil)
					},
				}).Key("active-undo")
			})
		})
	}, testkit.WithSize(360, 160))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Start the timed undo countdown, step several frames, then unmount mid-countdown.
	h.MustClick("Purge cache")
	h.SettleFrames(6)
	if undoState.Phase() != button.UndoPending {
		t.Fatalf("undo phase = %v, want UndoPending", undoState.Phase())
	}
	testkit.AssertCleanUnmount(t, h, mounted)
	undoState.Close()
}
