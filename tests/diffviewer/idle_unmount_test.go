package diffviewer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDiffViewerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("DiffViewerAndDiffStats", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		d := editor.DiffState{
			Old:      editor.NewBuffer("package main\n\nfunc run() int {\n\treturn 1\n}\n"),
			New:      editor.NewBuffer("package main\n\nfunc run() int {\n\treturn 2\n}\n"),
			Editable: true,
		}
		counts := ui.NewSignal(diffviewer.DiffCounts{Added: 1, Deleted: 1, Status: diffviewer.StatsComplete})
		rev := ui.NewSignal(uint64(0))

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						diffviewer.DiffStats(counts.Get, diffviewer.DiffStatsOptions{
							Variant: diffviewer.StatsBar,
						}).Key("diffstats-idle")

						diffviewer.DiffViewer(&d, diffviewer.Options{
							Revision:  rev.Get,
							Controls:  true,
							CopyNew:   true,
							Style:     codeblock.CodeStyleMila,
							ColorMode: codeblock.CodeColorAuto,
							Height:    300,
						}).Key("diffviewer-idle")
					})
				})
			})
		}, testkit.WithSize(720, 460))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Toggle layout mode and update stats, then verify zero idle repaints.
		d.Layout = editor.DiffUnified
		rev.Set(1)
		counts.Set(diffviewer.DiffCounts{Added: 4, Deleted: 2, Status: diffviewer.StatsComplete})
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open find bar on the editor side, verify its input owns focus, then unmount while focused.
		a := h.MustAccessByRole(ui.RoleTextField, "New text")
		h.ClickAt(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 12})
		h.Key(ui.Ctrl, ui.KeyF)
		h.SettleFrames(4)
		if !h.Focused("Find text") {
			t.Fatal("Find text input did not receive focus after Ctrl+F")
		}
		h.UnmountFocusedInput(mounted)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("TurnChanges", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var state diffviewer.TurnChangesState
		preview := &editor.DiffState{
			Old:    editor.NewBuffer("alpha\nbeta\n"),
			New:    editor.NewBuffer("alpha\ngamma\n"),
			Layout: editor.DiffUnified,
		}
		files := []diffviewer.FileChange{
			{
				ID:    "f1",
				Path:  "cmd/app/main.go",
				Kind:  diffviewer.FileModified,
				Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
				Diff:  preview,
			},
			{
				ID:    "f2",
				Path:  "README.md",
				Kind:  diffviewer.FileAdded,
				Stats: diffviewer.DiffCounts{Added: 12, Status: diffviewer.StatsComplete},
			},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Show(mounted, func() {
					diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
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
	})
}
