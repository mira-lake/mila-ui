// Package turnchangesexamples contains canonical, compilable Mila UI turn changes summary examples.
package turnchangesexamples

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned turn changes disclosure state and an inline diff buffer.
type Model struct {
	Summary    diffviewer.TurnChangesState
	InlineDiff *editor.DiffState
}

// NewModel creates host-owned state for TurnChanges01 with an inline unified diff.
func NewModel(oldSource, newSource string) *Model {
	return &Model{
		InlineDiff: &editor.DiffState{
			Old:            editor.NewBuffer(oldSource),
			New:            editor.NewBuffer(newSource),
			Layout:         editor.DiffUnified,
			ContextLines:   2,
			KeepScrollbars: true,
		},
	}
}

// TurnChanges01 demonstrates a collapsible turn changes summary card with inline unified diff preview.
//
//mila:example TurnChanges-01
func TurnChanges01(
	model *Model,
	openFullDiffPanel, openSourceFile func(diffviewer.FileChange),
	openAllTurnDiffs func(),
) {
	// Retain model.Summary (diffviewer.TurnChangesState; zero value starts collapsed)
	// and model.InlineDiff (*editor.DiffState) per turn outside View.
	files := []diffviewer.FileChange{
		{
			ID:    "turn_changes.go",
			Path:  "ui/diffviewer/turn_changes.go",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  model.InlineDiff,
		},
		{
			ID:    "viewer.go",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "turn_changes_path.go",
			Path:  "ui/diffviewer/turn_changes_path.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 8, Deleted: 2, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "diff-viewer.md",
			Path:  "docs/components/diff-viewer.md",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 4, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}

	diffviewer.TurnChanges(&model.Summary, files, diffviewer.TurnChangesOptions{
		VisibleLimit:  5,
		HideFileIcons: false,
		BadgeTint:     theme.Tint{},
		PreviewHeight: 200,
		OnOpenDiff:    openFullDiffPanel,
		OnOpenFile:    openSourceFile,
		OnOpenAll:     openAllTurnDiffs,
	})
}
