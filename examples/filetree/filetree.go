// Package filetreeexamples contains canonical, compilable Mila UI file tree usage examples.
package filetreeexamples

import (
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Callbacks holds host-owned handlers wired into file tree examples.
type Callbacks struct {
	OnRefresh  func(filetree.FileRef)
	OnActivate func(filetree.Item, bool)
	Read       func(filetree.FileTreeRead)
	OnAction   func(filetree.FileTreeActionRequest)
}

// FileTree02 demonstrates a single-select workspace file tree.
//
//mila:example FileTree-02
func FileTree02(state *filetree.State, cb Callbacks) {
	// Retain state (*filetree.State) per tree/window with Ref and host Nodes.
	// Configure sort, filters, active file, and refresh flags via state.Set* outside View.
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
		OnActivate:  cb.OnActivate, // item and permanent-open intent
	}).Key("workspace-files")
}

// FileTree03 demonstrates a multi-select file tree supporting Shift/Cmd range and toggle selection.
//
//mila:example FileTree-03
func FileTree03(state *filetree.State, cb Callbacks) {
	// Retain state (*filetree.State) per tree/window; inspect selection via state.Selection().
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
	}).Key("multi-select-files")
}

// FileTree04 demonstrates lazy directory loading with asynchronous host read resolution.
//
//mila:example FileTree-04
func FileTree04(state *filetree.State, cb Callbacks) {
	// Mark unloaded directories with Loaded: false (or Partial: true).
	// Publish host replies via state.Apply(token, nodes, errorText) on Window.Update.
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
		Read:        cb.Read, // resolves via state.Apply(token, nodes, errorText)
	}).Key("lazy-files")
}

// FileTree05 demonstrates built-in tree search and programmatic item reveal.
//
//mila:example FileTree-05
func FileTree05(state *filetree.State, cb Callbacks) {
	// Retain state (*filetree.State); reveal any target path via state.Reveal(item).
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
	}).Key("searchable-files")
}

// FileTree06 demonstrates git/diagnostic status badges, ignored folders, symlinks, and dotfiles.
//
//mila:example FileTree-06
func FileTree06(state *filetree.State, cb Callbacks) {
	// Populate Status, StatusLabel, StatusTone, ContainsChanges, Ignored, ReadOnly,
	// and LinkTarget on filetree.FileNode entries; toggle visibility via state.SetHideIgnored
	// and state.SetHideDotFiles.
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
	}).Key("status-files")
}
