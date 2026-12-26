// Package turnchangesexamples contains canonical, compilable Mila UI turn changes summary examples.
package turnchangesexamples

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

// Model holds host-owned turn changes disclosure state and an inline diff buffer.
type Model struct {
	Summary    turnchanges.State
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
	openFullDiffPanel, openSourceFile func(turnchanges.FileChange),
	openAllTurnDiffs func(),
) {
	// Retain model.Summary (turnchanges.State; zero value starts collapsed)
	// and model.InlineDiff (*editor.DiffState) per turn outside View.
	files := []turnchanges.FileChange{
		{
			ID:    "card.go",
			Path:  "x/turnchanges/card.go",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  model.InlineDiff,
		},
		{
			ID:    "viewer.go",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "row.go",
			Path:  "x/turnchanges/row.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 8, Deleted: 2, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "turn-changes.md",
			Path:  "docs/components/turn-changes.md",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 4, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}

	turnchanges.Card(&model.Summary, files, turnchanges.Options{
		VisibleLimit:  5,
		HideFileIcons: false,
		BadgeTint:     theme.Tint{},
		PreviewHeight: 200,
		OnOpenDiff:    openFullDiffPanel,
		OnOpenFile:    openSourceFile,
		OnOpenAll:     openAllTurnDiffs,
	})
}
