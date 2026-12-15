package filetreeexamples

import (
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FileTree07 demonstrates inline rename, creation, deletion, and drag-and-drop move requests.
//
//mila:example FileTree-07
func FileTree07(state *filetree.State, cb Callbacks) {
	// Handle OnAction on the host and acknowledge completion or rejection via
	// state.ResolveAction(request, errorText).
	filetree.FileTree(state, filetree.Options{
		Label:       prop.Str("mila-ui"),
		Height:      352,
		Multiple:    true,
		Search:      false,
		ReadOnly:    prop.False,
		Density:     filetree.FileTreeDensityCompact,
		FolderClick: filetree.FileTreeFolderClickToggle,
		HideGuides:  false,
		IconTint:    theme.Tint{},
		OnRefresh:   cb.OnRefresh,
		OnActivate:  cb.OnActivate,
		OnAction:    cb.OnAction, // resolves via state.ResolveAction(request, errText)
	}).Key("editable-files")
}

// FileTree08 demonstrates compact single-child folder folding via state.SetCompact(true).
//
//mila:example FileTree-08
func FileTree08(state *filetree.State, cb Callbacks) {
	// Outside View: call state.SetCompact(true) so single-child directory chains
	// (such as src/components/tree) render as one compact path row.
	filetree.FileTree(state, filetree.Options{
		Label:       prop.Str("mila-ui"),
		Height:      352,
		Multiple:    false,
		Search:      false,
		ReadOnly:    prop.False,
		Density:     filetree.FileTreeDensityCompact,
		FolderClick: filetree.FileTreeFolderClickToggle,
		HideGuides:  false,
		IconTint:    theme.Tint{},
		OnRefresh:   cb.OnRefresh,
		OnActivate:  cb.OnActivate,
	}).Key("compact-folders")
}

// FileTree09 demonstrates a virtualized searchable tree backed by thousands of files.
//
//mila:example FileTree-09
func FileTree09(state *filetree.State, cb Callbacks) {
	// FileTree virtualizes large slices on state.Nodes so only visible rows mount.
	filetree.FileTree(state, filetree.Options{
		Label:       prop.Str("mila-ui"),
		Height:      352,
		Multiple:    false,
		Search:      true,
		ReadOnly:    prop.False,
		Density:     filetree.FileTreeDensityCompact,
		FolderClick: filetree.FileTreeFolderClickToggle,
		HideGuides:  false,
		IconTint:    theme.Tint{},
		OnRefresh:   cb.OnRefresh,
		OnActivate:  cb.OnActivate,
	}).Key("large-files")
}

// FileTree10 demonstrates a full workspace explorer with sorting, search, multi-select, and file actions.
//
//mila:example FileTree-10
func FileTree10(state *filetree.State, cb Callbacks) {
	// Outside View: call state.SetSort(filetree.FileTreeSortName) and retain state per window.
	filetree.FileTree(state, filetree.Options{
		Label:       prop.Str("mila-ui"),
		Height:      416,
		Multiple:    true,
		Search:      true,
		ReadOnly:    prop.False,
		Density:     filetree.FileTreeDensityCompact,
		FolderClick: filetree.FileTreeFolderClickToggle,
		HideGuides:  false,
		IconTint:    theme.Tint{},
		OnRefresh:   cb.OnRefresh,
		OnActivate:  cb.OnActivate,
		OnAction:    cb.OnAction,
	}).Key("workspace-explorer")
}
