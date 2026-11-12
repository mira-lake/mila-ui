package gallery

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

var fileTreeIDs = []string{"file-tree-basic", "file-tree-multiple", "file-tree-loading", "file-tree-search", "file-tree-status", "file-tree-actions", "file-tree-compact", "file-tree-large"}

func fileTreeIndex(id string) int { return slices.Index(fileTreeIDs, id) }

type fileTreeFamily struct{ Forms, Previews [8]*fileTreeDemo }

type fileTreeDemo struct {
	Tree       mila.FileTreeState
	Read       *mila.FileTreeRead
	Due        time.Time
	FailRead   bool
	FailAction bool
	ReadOnly   bool
	Last       string
	code       exampleCodeCache[bool]
}

func (f *fileTreeFamily) form(index int, preview bool) *fileTreeDemo {
	forms := &f.Forms
	if preview {
		forms = &f.Previews
	}
	if forms[index] == nil {
		forms[index] = newFileTreeDemo(index)
	}
	return forms[index]
}

func fileTreeCopy(language, key string) string { return galleryText(language, "fileTree"+key) }

func newFileTreeDemo(index int) *fileTreeDemo {
	d := &fileTreeDemo{FailRead: index == 2}
	d.Tree.Ref = mila.FileRef{Server: "sample", Session: "project", Root: "/workspace/mila-ui", Source: "memory", Window: fmt.Sprintf("tree-%d", index)}
	d.Tree.CWD = d.Tree.Ref.Root
	leaf := func(name string) *mila.FileNode {
		return &mila.FileNode{ID: name, Name: name, Path: path.Join(d.Tree.CWD, name)}
	}
	dir := func(name string, children ...*mila.FileNode) *mila.FileNode {
		return &mila.FileNode{ID: name, Name: name, Path: path.Join(d.Tree.CWD, name), Directory: true, Loaded: true, Children: children}
	}
	src := dir("src", leaf("theme.go"), leaf("button.go"), leaf("file_tree.go"))
	src.Expanded = true
	docs := dir("docs", leaf("components.md"), leaf("accessibility.md"))
	d.Tree.Nodes = []*mila.FileNode{src, docs, dir("assets", leaf("logo.svg")), leaf("go.mod"), leaf("README.md")}
	if index == 2 {
		docs.Loaded, docs.Children = false, nil
		docs.Name = "remote-docs"
		partial := dir("partial-docs", leaf("cached.md"))
		partial.Partial = true
		d.Tree.Nodes = append(d.Tree.Nodes, partial)
	}
	if index == 4 {
		src.Children[0].Status, src.Children[0].StatusLabel = "M", "Modified"
		src.Children[1].Status, src.Children[1].StatusLabel = "A", "Added"
		src.Children[2].Status, src.Children[2].StatusLabel = "!", "Diagnostic"
		src.Children[0].StatusTone = mila.FileTreeStatusWarning
		src.Children[1].StatusTone = mila.FileTreeStatusSuccess
		src.Children[2].StatusTone = mila.FileTreeStatusDanger
		d.Tree.Nodes[3].ReadOnly = true
	}
	if index == 6 {
		a := dir("src", dir("components", dir("tree", leaf("view.go"), leaf("state.go"))))
		a.Expanded = true
		d.Tree.Nodes = []*mila.FileNode{a, docs, leaf("go.mod")}
	}
	if index == 7 {
		files := make([]*mila.FileNode, 5000)
		for i := range files {
			files[i] = leaf(fmt.Sprintf("component_%04d.go", i+1))
		}
		d.Tree.Nodes = files
	}

	var locate func([]*mila.FileNode, string)
	locate = func(nodes []*mila.FileNode, parent string) {
		for _, node := range nodes {
			node.Path = path.Join(parent, node.Name)
			locate(node.Children, node.Path)
		}
	}
	locate(d.Tree.Nodes, d.Tree.CWD)
	return d
}

func (d *fileTreeDemo) find(item mila.FileTreeItem) *mila.FileNode {
	var result *mila.FileNode
	var visit func([]*mila.FileNode)
	visit = func(nodes []*mila.FileNode) {
		for _, n := range nodes {
			if n.ID == item.ID && n.Path == item.Ref.Path {
				result = n
			}
			visit(n.Children)
		}
	}
	visit(d.Tree.Nodes)
	return result
}

func (d *fileTreeDemo) apply(q mila.FileTreeActionRequest) {
	if d.FailAction {
		d.FailAction = false
		d.Tree.ResolveAction(q, "模拟操作失败；名称草稿已保留。")
		return
	}
	target := d.find(q.Target)
	if target == nil {
		d.Tree.ResolveAction(q, "对象已不在当前快照中。")
		return
	}
	remove := func(items []mila.FileTreeItem) []*mila.FileNode {
		ids := map[string]bool{}
		for _, item := range items {
			ids[item.ID] = true
		}
		var removed []*mila.FileNode
		var walk func([]*mila.FileNode) []*mila.FileNode
		walk = func(nodes []*mila.FileNode) []*mila.FileNode {
			kept := nodes[:0]
			for _, n := range nodes {
				if ids[n.ID] {
					removed = append(removed, n)
					continue
				}
				n.Children = walk(n.Children)
				kept = append(kept, n)
			}
			return kept
		}
		d.Tree.Nodes = walk(d.Tree.Nodes)
		return removed
	}
	var updatePaths func(*mila.FileNode, string)
	updatePaths = func(n *mila.FileNode, location string) {
		n.Path = location
		for _, child := range n.Children {
			updatePaths(child, path.Join(location, child.Name))
		}
	}
	switch q.Action {
	case mila.FileTreeRename, mila.FileTreeNewFile, mila.FileTreeNewDirectory:
		parent := path.Dir(target.Path)
		if q.Action != mila.FileTreeRename {
			parent = target.Path
		}
		newPath := path.Join(parent, q.Name)
		// The synthetic host is authoritative about duplicate names too.
		var duplicate bool
		var check func([]*mila.FileNode)
		check = func(nodes []*mila.FileNode) {
			for _, n := range nodes {
				duplicate = duplicate || n != target && n.Path == newPath
				check(n.Children)
			}
		}
		check(d.Tree.Nodes)
		if duplicate {
			d.Tree.ResolveAction(q, "已存在同名文件。")
			return
		}
		if q.Action == mila.FileTreeRename {
			target.Name = q.Name
			updatePaths(target, newPath)
		} else {
			target.Children = append(target.Children, &mila.FileNode{ID: fmt.Sprintf("created-%d", q.Request), Name: q.Name, Path: newPath, Directory: q.Action == mila.FileTreeNewDirectory, Loaded: true})
			target.Expanded = true
		}
	case mila.FileTreeDelete:
		remove(q.Items)
	case mila.FileTreeMove:
		for _, node := range remove(q.Items) {
			updatePaths(node, path.Join(target.Path, node.Name))
			target.Children = append(target.Children, node)
		}
		target.Expanded = true
	}
	d.Tree.Invalidate()
	d.Tree.ResolveAction(q, "")
	d.Last = string(q.Action) + " · " + q.Target.Ref.Path
}

func renderFileTree(c *ui.Context, index int, d *fileTreeDemo) {
	if d.Read != nil {
		if c.Now().Before(d.Due) {
			c.After(d.Due.Sub(c.Now()))
		} else {
			q := *d.Read
			d.Read = nil
			if d.FailRead {
				d.FailRead = false
				d.Tree.Apply(q, nil, "模拟连接失败；可重试。")
			} else {
				d.Tree.Apply(q, []*mila.FileNode{{ID: "remote-guide", Name: "guide.md", Path: path.Join(q.Item.Ref.Path, "guide.md")}}, "")
			}
		}
	}
	o := mila.FileTreeOptions{Label: "mila-ui", Height: 352, Multiple: index == 1 || index == 5, Compact: index == 6, Search: index == 3 || index == 7, ReadOnly: d.ReadOnly}
	o.Activate = func(item mila.FileTreeItem, permanent bool) {
		mode := "preview"
		if permanent {
			mode = "open"
		}
		d.Last = mode + " · " + item.Ref.Path
	}
	if index == 2 {
		now := c.Now()
		o.Read = func(q mila.FileTreeRead) { d.Read, d.Due = &q, now.Add(600*time.Millisecond) }
	}
	if index == 5 {
		o.Action = d.apply
	}
	mila.FileTree(c, &d.Tree, o)
}

func fileTreeCode(index int, d *fileTreeDemo) string {
	return d.code.get(d.ReadOnly, func() string {
		return fmt.Sprintf("// Keep this state per tree/window; populate nodes from the host.\nstate := mila.FileTreeState{Ref: source, Nodes: nodes}\n\n// In the view, under a stable key:\nmila.FileTree(c, &state, mila.FileTreeOptions{\n    Label: \"mila-ui\", Height: 352, Multiple: %t,\n    Compact: %t, Search: %t, ReadOnly: %t,\n    Activate: activateOriginal, // item and permanent-open intent\n%s%s})", index == 1 || index == 5, index == 6, index == 3 || index == 7, d.ReadOnly,
			map[bool]string{true: "    Read: readOriginalDirectory, // state.Apply(token, nodes, errorText)\n"}[index == 2],
			map[bool]string{true: "    Action: requestOriginalOperation, // state.ResolveAction(request, result)\n"}[index == 5])
	})
}

func (s *State) fileTreeSections(index int) []documentSection {
	d := s.FileTrees.form(index, false)
	return []documentSection{{ID: "usage", Title: fileTreeCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		o := documentExampleOptions{
			ID: "usage", Label: fileTreeCopy(c.Locale(), "Usage"), Code: fileTreeCode(index, d),
			Preview: func() { ui.Column(c).FillWidth().MaxWidth(620).Children(func() { renderFileTree(c, index, d) }) },
		}
		if index == 3 || index == 5 {
			o.Settings = func() {
				if index == 3 {
					mila.Button(c, fileTreeCopy(c.Locale(), "Locate"), mila.ButtonOptions{}).OnClick(func() {
						ref := d.Tree.Ref
						ref.Path = path.Join(ref.Root, "docs", "accessibility.md")
						d.Tree.Reveal(mila.FileTreeItem{Ref: ref, ID: "accessibility.md"})
					})
				}
				if index == 5 {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						mila.Checkbox(c, &d.ReadOnly, mila.CheckboxOptions{Label: fileTreeCopy(c.Locale(), "ReadOnly")})
						mila.Checkbox(c, &d.FailAction, mila.CheckboxOptions{Label: fileTreeCopy(c.Locale(), "FailNext")})
					})
				}
			}
		}
		if d.Last != "" {
			o.Feedback = func() { ui.Text(c, d.Last).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted) }
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: fileTreeCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, fileTreeCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}

func fileTreeCatalogEntry(index int) CatalogEntry {
	id := fileTreeIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 209 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织", Doc: "docs/file-tree.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.fileTreeSections(index) {
				section.Body(c, d.ContentWidth)
			}
		},
		sections: func(s *State) []documentSection { return s.fileTreeSections(index) },
	}
}
