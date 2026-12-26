package turnchanges_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TestTurnChangesZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state turnchanges.State
	preview := &editor.DiffState{
		Old:    editor.NewBuffer("alpha\nbeta\n"),
		New:    editor.NewBuffer("alpha\ngamma\n"),
		Layout: editor.DiffUnified,
	}
	files := []turnchanges.FileChange{
		{
			ID:    "f1",
			Path:  "cmd/app/main.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
			Diff:  preview,
		},
		{
			ID:    "f2",
			Path:  "README.md",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 12, Status: diffviewer.StatsComplete},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				turnchanges.Card(&state, files, turnchanges.Options{
					Title:         prop.Str("Changed files"),
					PreviewHeight: 160,
				}).Key("turnchanges-idle")
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand card and open inline file diff preview, settle, verify zero idle repaints, then unmount while open.
	h.MustClick("Changed files")
	testkit.Settle(t, h, 120)
	h.MustClick("main.go")
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// The exiting card still paints after the preview's owner is gone.
	// Reopen during that transition and verify the preview is usable.
	h.MustAccessByRole(ui.RoleTextField, "New text")
	h.MustClick("Changed files")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTextField, "New text"); ok {
		t.Fatal("collapsed card still exposes the preview")
	}
	h.MustClick("Changed files")
	testkit.Settle(t, h, 120)
	h.MustAccessByRole(ui.RoleTextField, "New text")
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
