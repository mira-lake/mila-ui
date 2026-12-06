package gallery

import (
	"fmt"
	"path"
	"slices"

	"github.com/egoist/mygo/ui"
	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type threadInfoFileTree struct {
	state    filetree.State
	files    map[string]threadInfoFile
	counts   map[string]int
	snapshot []threadInfoFile
}

// Build one retained snapshot from the supplied comparison, without filesystem
// reads. Full paths identify files; compact directory labels are presentation.
func newThreadInfoFileTree(id string, files []threadInfoFile) *threadInfoFileTree {
	tree := &threadInfoFileTree{
		state: filetree.State{Ref: filetree.FileRef{Root: "/workspace/atlas", Source: "git", Window: id}},
		files: make(map[string]threadInfoFile), counts: make(map[string]int),
		snapshot: slices.Clone(files),
	}
	directories := make(map[string]*filetree.FileNode)
	var directory func(string) *filetree.FileNode
	directory = func(name string) *filetree.FileNode {
		if name == "." {
			return nil
		}
		if node := directories[name]; node != nil {
			return node
		}
		parent := directory(path.Dir(name))
		node := &filetree.FileNode{ID: name, Name: path.Base(name), Path: name, Directory: true, Loaded: true, Expanded: true}
		directories[name] = node
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}
	for _, file := range files {
		tree.files[file.Path] = file
		parent := directory(path.Dir(file.Path))
		node := &filetree.FileNode{
			ID: file.Path, Name: path.Base(file.Path), Path: file.Path, Icon: icons.File(),
			StatusLabel: fmt.Sprintf("+%d −%d", file.Added, file.Deleted),
		}
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for dir := path.Dir(file.Path); dir != "."; dir = path.Dir(dir) {
			tree.counts[dir]++
		}
	}
	for name, node := range directories {
		node.StatusLabel = fmt.Sprint(tree.counts[name])
	}
	return tree
}

func renderThreadInfoFiles(c *ui.Context, d *threadInfoModel, id string, files []threadInfoFile) {
	shown := files
	hiddenCount := 0
	if d.FitViewport && id == "files" && d.autoFilesLimit > 0 && d.autoFilesLimit < len(files) && !d.FilesExpanded[id] {
		shown = files[:d.autoFilesLimit]
		hiddenCount = len(files) - d.autoFilesLimit
	}
	tree := d.FileTrees[id]
	if tree == nil {
		tree = newThreadInfoFileTree(id, shown)
		d.FileTrees[id] = tree
	} else if !slices.Equal(tree.snapshot, shown) {
		next := newThreadInfoFileTree(id, shown)
		tree.state.Replace(next.state.Nodes)
		tree.files, tree.counts, tree.snapshot = next.files, next.counts, next.snapshot
	}
	filetree.FileTree(c.Key(id), &tree.state, filetree.Options{
		Label: threadInfoText(c.Locale(), "FilesChanged"), HideHeader: true, FitContent: true, Height: 800,
		Compact: true, ReadOnly: true, IconTint: theme.TintPercent(0),
		OnSelection: func(items []filetree.Item) {
			if len(items) == 1 {
				d.Selected[id] = items[0].Ref.Path
			}
		},
		TrailingWidth: threadInfoFileTrailingWidth,
		Trailing: func(c *ui.Context, item filetree.Item) {
			if file, ok := tree.files[item.Ref.Path]; ok {
				ui.Row(c).AlignItems(ui.Center).PaddingEnd(threadInfoFileRowStatsPadEnd).Children(func() {
					threadInfoFileStats(c, file.Added, file.Deleted, file.Path, true)
				})
			} else {
				count := tree.counts[item.Ref.Path]
				ui.Text(c, fmt.Sprint(count)).FontSize(12).FontFeatures("tnum").TextColor(c.Theme().TextMuted).PaddingEnd(threadInfoFileDirCountPadEnd).
					Tooltip(fmt.Sprintf(threadInfoText(c.Locale(), "ChangedFileCount"), count))
			}
		},
	}).BorderWidth(0).Radius(0)
	if hiddenCount > 0 {
		moreLabel := fmt.Sprintf(threadInfoText(c.Locale(), "MoreItems"), hiddenCount)
		c.Key("files-more-" + id)
		uibutton.Button(c, moreLabel, uibutton.Options{
			Icon: icons.ChevronDown(),
			Style: uibutton.Style{
				Variant: uibutton.Quiet,
				Size:    uibutton.Compact,
			},
		}).FillWidth().Justify(ui.Start).TextColor(c.Theme().TextMuted).OnClick(func() {
			d.FilesExpanded[id] = true
			d.userToggled[id] = true
		})
	}
	// Replace can clear a removed cursor without an input-driven OnSelection.
	d.Selected[id] = tree.state.Selected
}
