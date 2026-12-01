package gallery

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var fileTreeIDs = []string{"file-tree-basic", "file-tree-multiple", "file-tree-loading", "file-tree-search", "file-tree-status", "file-tree-actions", "file-tree-compact", "file-tree-large", "file-tree-explorer"}

func fileTreeIndex(id string) int { return slices.Index(fileTreeIDs, id) }

type fileTreeFamily struct{ Forms, Previews, Modules [9]*fileTreeDemo }

type fileTreeDemo struct {
	Tree                                                                                   filetree.State
	Reads                                                                                  map[filetree.Item]fileTreeDemoRead
	RefreshDue                                                                             time.Time
	FailRead                                                                               bool
	FailAction                                                                             bool
	ReadOnly                                                                               bool
	Last                                                                                   string
	Active                                                                                 filetree.Item
	Comfortable, NoGuides, SortNames, HideIgnored, HideDotFiles, FollowActive, ClickToggle bool
	TintPct                                                                                float64
	TintEdit                                                                               settings.SliderEdit
	code                                                                                   exampleCodeCache[fileTreeCodeConfig]
}

type fileTreeDemoRead struct {
	Token filetree.FileTreeRead
	Due   time.Time
	Fail  bool
}

type fileTreeCodeConfig struct {
	Index                                                                                            int
	ReadOnly, Comfortable, NoGuides, SortNames, HideIgnored, HideDotFiles, FollowActive, ClickToggle bool
	TintPct                                                                                          int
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

func (f *fileTreeFamily) module(index int) *fileTreeDemo {
	if f.Modules[index] == nil {
		f.Modules[index] = newFileTreeDemo(index)
	}
	return f.Modules[index]
}

func fileTreeCopy(language, key string) string { return galleryText(language, "fileTree"+key) }

func newFileTreeDemo(index int) *fileTreeDemo {
	d := &fileTreeDemo{
		FailRead:    index == 2,
		Reads:       map[filetree.Item]fileTreeDemoRead{},
		SortNames:   index == 8,
		ClickToggle: true,
		TintPct:     float64(theme.DefaultTintPercent),
	}
	d.Tree.Ref = filetree.FileRef{Server: "sample", Session: "project", Root: "/workspace/mila-ui", Source: "memory", Window: fmt.Sprintf("tree-%d", index)}
	d.Tree.CWD = d.Tree.Ref.Root
	leaf := func(name string) *filetree.FileNode {
		return &filetree.FileNode{ID: name, Name: name, Path: path.Join(d.Tree.CWD, name)}
	}
	dir := func(name string, children ...*filetree.FileNode) *filetree.FileNode {
		return &filetree.FileNode{ID: name, Name: name, Path: path.Join(d.Tree.CWD, name), Directory: true, Loaded: true, Children: children}
	}
	src := dir("src", leaf("theme.go"), leaf("button.go"), leaf("file_tree.go"))
	src.Expanded = true
	docs := dir("docs", leaf("components.md"), leaf("accessibility.md"))
	d.Tree.Nodes = []*filetree.FileNode{src, docs, dir("assets", leaf("logo.svg")), leaf("go.mod"), leaf("README.md")}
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
		src.Children[0].StatusTone = filetree.FileTreeStatusWarning
		src.Children[1].StatusTone = filetree.FileTreeStatusSuccess
		src.Children[2].StatusTone = filetree.FileTreeStatusDanger
		d.Tree.Nodes[3].ReadOnly = true
		src.ContainsChanges = true
		src.Children[0].Modified = true
		ignored := dir("node_modules", leaf("cached.js"))
		ignored.Ignored = true
		ignored.Children[0].Ignored = true
		link := dir("shared")
		link.LinkTarget = "/workspace/shared"
		d.Tree.Nodes = append(d.Tree.Nodes, ignored, link, leaf(".env"))
	}
	if index == 6 {
		a := dir("src", dir("components", dir("tree", leaf("view.go"), leaf("state.go"))))
		a.Expanded = true
		d.Tree.Nodes = []*filetree.FileNode{a, docs, leaf("go.mod")}
	}
	if index == 7 {
		files := make([]*filetree.FileNode, 5000)
		for i := range files {
			files[i] = leaf(fmt.Sprintf("component_%04d.go", i+1))
		}
		d.Tree.Nodes = files
	}

	if index == 8 {
		diagnostics := dir("diagnostics", leaf("basic-probes.test.mjs"), leaf("check-artifact.test.mjs"), leaf("check-launch.test.mjs"), leaf("check-session.test.mjs"), leaf("functional-check-http.test.mjs"), leaf("functional-checks.test.mjs"), leaf("sync-probe.test.mjs"))
		fixtures := dir("fixtures", leaf("archive-native.mjs"), leaf("codex-background-output-native-0.163.json"), leaf("codex-guardian-native-0.163.json"), leaf("codex-guardian-permissions-native-0.146.json"), leaf("codex-plan-native-0.163.json"), leaf("codex-rate-estimate-0.57.json"), leaf("parallel-parent.mjs"))
		tree := dir("src", dir("components", dir("tree", leaf("view.tsx"), leaf("theme.css"), leaf("schema.json"), leaf("state.rs"), leaf("task.py"))))
		diagnostics.Expanded, fixtures.Expanded = true, true
		tree.Expanded, tree.Children[0].Expanded, tree.Children[0].Children[0].Expanded = true, true, true
		fixtures.ContainsChanges = true
		fixtures.Children[1].Status, fixtures.Children[1].StatusLabel, fixtures.Children[1].StatusTone = "M", "Modified", filetree.FileTreeStatusWarning
		diagnostics.Children[0].Modified = true
		ignored := dir("node_modules", leaf("index.cjs"))
		ignored.Ignored = true
		ignored.Children[0].Ignored = true
		link := dir("shared")
		link.LinkTarget = "/workspace/shared"
		d.Tree.Nodes = []*filetree.FileNode{diagnostics, fixtures, tree, ignored, link, leaf(".env"), leaf("README.md"), leaf("go.mod")}
	}

	var locate func([]*filetree.FileNode, string)
	locate = func(nodes []*filetree.FileNode, parent string) {
		for _, node := range nodes {
			node.Path = path.Join(parent, node.Name)
			locate(node.Children, node.Path)
		}
	}
	locate(d.Tree.Nodes, d.Tree.CWD)
	first := d.Tree.Nodes[0]
	if first.Directory && len(first.Children) > 0 {
		first = first.Children[0]
	}
	active := d.Tree.Ref
	active.Path = first.Path
	d.Active = filetree.Item{Ref: active, ID: first.ID}
	return d
}

func (d *fileTreeDemo) find(item filetree.Item) *filetree.FileNode {
	var result *filetree.FileNode
	var visit func([]*filetree.FileNode)
	visit = func(nodes []*filetree.FileNode) {
		for _, n := range nodes {
			if d.Tree.Item(n) == item {
				result = n
			}
			visit(n.Children)
		}
	}
	visit(d.Tree.Nodes)
	return result
}

func (d *fileTreeDemo) apply(q filetree.FileTreeActionRequest) {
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
	remove := func(items []filetree.Item) []*filetree.FileNode {
		chosen := make(map[filetree.Item]bool, len(items))
		for _, item := range items {
			chosen[item] = true
		}
		var removed []*filetree.FileNode
		var walk func([]*filetree.FileNode) []*filetree.FileNode
		walk = func(nodes []*filetree.FileNode) []*filetree.FileNode {
			kept := nodes[:0]
			for _, n := range nodes {
				if chosen[d.Tree.Item(n)] {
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
	var updatePaths func(*filetree.FileNode, string)
	updatePaths = func(n *filetree.FileNode, location string) {
		n.Path = location
		for _, child := range n.Children {
			updatePaths(child, path.Join(location, child.Name))
		}
	}
	switch q.Action {
	case filetree.FileTreeRename, filetree.FileTreeNewFile, filetree.FileTreeNewDirectory:
		parent := path.Dir(target.Path)
		if q.Action != filetree.FileTreeRename {
			parent = target.Path
		}
		newPath := path.Join(parent, q.Name)
		// The synthetic host is authoritative about duplicate names too.
		var duplicate bool
		var check func([]*filetree.FileNode)
		check = func(nodes []*filetree.FileNode) {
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
		if q.Action == filetree.FileTreeRename {
			target.Name = q.Name
			updatePaths(target, newPath)
		} else {
			target.Children = append(target.Children, &filetree.FileNode{ID: fmt.Sprintf("created-%d", q.Request), Name: q.Name, Path: newPath, Directory: q.Action == filetree.FileTreeNewDirectory, Loaded: true})
			target.Expanded = true
		}
	case filetree.FileTreeDelete:
		remove(q.Items)
	case filetree.FileTreeMove:
		names := make(map[string]bool, len(target.Children)+len(q.Items))
		for _, child := range target.Children {
			names[child.Name] = true
		}
		for _, item := range q.Items {
			node := d.find(item)
			if node == nil {
				d.Tree.ResolveAction(q, "对象已不在当前快照中。")
				return
			}
			if names[node.Name] {
				d.Tree.ResolveAction(q, "已存在同名文件。")
				return
			}
			names[node.Name] = true
		}
		for _, node := range remove(q.Items) {
			updatePaths(node, path.Join(target.Path, node.Name))
			target.Children = append(target.Children, node)
		}
		target.Expanded = true
	}
	var followActive func([]*filetree.FileNode)
	followActive = func(nodes []*filetree.FileNode) {
		for _, n := range nodes {
			if n.ID == d.Active.ID {
				d.Active.Ref.Path = n.Path
			}
			followActive(n.Children)
		}
	}
	followActive(d.Tree.Nodes)
	d.Tree.Invalidate()
	d.Tree.ResolveAction(q, "")
	d.Last = string(q.Action) + " · " + q.Target.Ref.Path
}

func renderFileTree(c *ui.Context, index int, d *fileTreeDemo) {
	for key, pending := range d.Reads {
		if c.Now().Before(pending.Due) {
			c.After(pending.Due.Sub(c.Now()))
			continue
		}
		delete(d.Reads, key)
		if pending.Fail {
			d.Tree.Apply(pending.Token, nil, "模拟连接失败；可重试。")
		} else {
			d.Tree.Apply(pending.Token, []*filetree.FileNode{{ID: pending.Token.Node + "-guide", Name: "guide.md", Path: path.Join(key.Ref.Path, "guide.md")}}, "")
		}
	}
	if !d.RefreshDue.IsZero() {
		if c.Now().Before(d.RefreshDue) {
			c.After(d.RefreshDue.Sub(c.Now()))
		} else {
			d.RefreshDue = time.Time{}
			d.Tree.Replace(slices.Clone(d.Tree.Nodes))
			d.Last = fileTreeCopy(c.Locale(), "Refreshed")
		}
	}
	liveTint := d.TintEdit.Preview(d.TintPct)
	o := filetree.Options{Label: "mila-ui", Height: 352, Multiple: index == 1 || index == 5 || index == 8, Compact: index == 6, Search: index == 3 || index == 7 || index == 8, ReadOnly: d.ReadOnly,
		Active: d.Active, AutoReveal: d.FollowActive, HideGuides: d.NoGuides, IconTint: theme.TintPercent(float32(liveTint)), HideIgnored: d.HideIgnored, HideDotFiles: d.HideDotFiles, Refreshing: !d.RefreshDue.IsZero()}
	if d.Comfortable {
		o.Density = filetree.FileTreeDensityComfortable
	}
	if d.SortNames {
		o.Sort = filetree.FileTreeSortName
	}
	if !d.ClickToggle {
		o.FolderClick = filetree.FileTreeFolderClickSelectOnly
	}
	if index == 8 {
		o.Height = 416
	}
	now := c.Now()
	o.Refresh = func(ref filetree.FileRef) { d.RefreshDue = now.Add(450 * time.Millisecond) }
	o.Activate = func(item filetree.Item, permanent bool) {
		d.Active = item
		mode := "preview"
		if permanent {
			mode = "open"
		}
		d.Last = mode + " · " + item.Ref.Path
	}
	if index == 2 {
		o.Read = func(q filetree.FileTreeRead) {
			d.Reads[q.Item] = fileTreeDemoRead{Token: q, Due: now.Add(600 * time.Millisecond), Fail: d.FailRead}
			d.FailRead = false
		}
	}
	if index == 5 || index == 8 {
		o.Action = d.apply
	}
	filetree.FileTree(c, &d.Tree, o)
}

func fileTreeCode(index int, d *fileTreeDemo) string {
	tintPct := int(math.Round(d.TintPct))
	config := fileTreeCodeConfig{index, d.ReadOnly, d.Comfortable, d.NoGuides, d.SortNames, d.HideIgnored, d.HideDotFiles, d.FollowActive, d.ClickToggle, tintPct}
	return d.code.get(config, func() string {
		density, sort, folderClick := "filetree.FileTreeDensityCompact", "filetree.FileTreeSortHost", "filetree.FileTreeFolderClickToggle"
		if d.Comfortable {
			density = "filetree.FileTreeDensityComfortable"
		}
		if d.SortNames {
			sort = "filetree.FileTreeSortName"
		}
		if !d.ClickToggle {
			folderClick = "filetree.FileTreeFolderClickSelectOnly"
		}
		height := 352
		if index == 8 {
			height = 416
		}
		callbacks := ""
		if index == 2 {
			callbacks += "    Read: readOriginalDirectory, // state.Apply(token, nodes, errorText)\n"
		}
		if index == 5 || index == 8 {
			callbacks += "    Action: requestOriginalOperation, // state.ResolveAction(request, result)\n"
		}
		return fmt.Sprintf("// Keep this state per tree/window; populate nodes from the host.\nstate := filetree.State{Ref: source, Nodes: nodes}\n\n// In the view, under a stable key:\nfiletree.FileTree(c, &state, filetree.Options{\n    Label: \"mila-ui\", Height: %d, Multiple: %t,\n    Compact: %t, Search: %t, ReadOnly: %t,\n    Density: %s, Sort: %s,\n    FolderClick: %s,\n    HideGuides: %t, IconTint: theme.TintPercent(%d),\n    HideIgnored: %t, HideDotFiles: %t,\n    Active: activeOriginalFile, AutoReveal: %t,\n    Refresh: refreshOriginalTree, Refreshing: isRefreshing,\n    Activate: activateOriginal, // item and permanent-open intent\n%s})", height, index == 1 || index == 5 || index == 8, index == 6, index == 3 || index == 7 || index == 8, d.ReadOnly, density, sort, folderClick, d.NoGuides, tintPct, d.HideIgnored, d.HideDotFiles, d.FollowActive, callbacks)
	})
}

func (s *State) fileTreeSections(index int) []documentSection {
	var d *fileTreeDemo
	if s.Browser.ModuleStageOnly {
		d = s.FileTrees.module(index)
	} else {
		d = s.FileTrees.form(index, false)
	}
	return []documentSection{{ID: "usage", Title: fileTreeCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		o := documentExampleOptions{
			ID: "usage", Label: fileTreeCopy(c.Locale(), "Usage"), Code: fileTreeCode(index, d),
			Preview: func() { ui.Column(c).FillWidth().MaxWidth(620).Children(func() { renderFileTree(c, index, d) }) },
		}
		if index == 0 || index == 3 || index == 4 || index == 5 || index == 8 {
			o.Settings = func() {
				if index == 0 || index == 8 {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.ClickToggle, checkbox.Options{Label: fileTreeCopy(c.Locale(), "ClickToggle")})
						checkbox.Checkbox(c, &d.Comfortable, checkbox.Options{Label: fileTreeCopy(c.Locale(), "Comfortable")})
						checkbox.Checkbox(c, &d.NoGuides, checkbox.Options{Label: fileTreeCopy(c.Locale(), "NoGuides")})
						checkbox.Checkbox(c, &d.FollowActive, checkbox.Options{Label: fileTreeCopy(c.Locale(), "FollowActive")})
					})
				}
				if index == 3 || index == 4 || index == 8 {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.SortNames, checkbox.Options{Label: fileTreeCopy(c.Locale(), "SortNames")})
						checkbox.Checkbox(c, &d.HideIgnored, checkbox.Options{Label: fileTreeCopy(c.Locale(), "HideIgnored")})
						checkbox.Checkbox(c, &d.HideDotFiles, checkbox.Options{Label: fileTreeCopy(c.Locale(), "HideDotFiles")})
					})
				}
				if index == 3 {
					button.Button(c, fileTreeCopy(c.Locale(), "Locate"), button.Options{}).AlignSelf(ui.Start).OnClick(func() {
						ref := d.Tree.Ref
						ref.Path = path.Join(ref.Root, "docs", "accessibility.md")
						d.Tree.Reveal(filetree.Item{Ref: ref, ID: "accessibility.md"})
					})
				}
				if index == 5 || index == 8 {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: fileTreeCopy(c.Locale(), "ReadOnly")})
						checkbox.Checkbox(c, &d.FailAction, checkbox.Options{Label: fileTreeCopy(c.Locale(), "FailNext")})
					})
				}
				if index == 0 || index == 4 || index == 8 {
					renderFileIconTintSetting(c, "file-tree-tint-section", &d.TintEdit, &d.TintPct)
				}
			}
		}
		if d.Last != "" {
			o.Feedback = func() {
				ui.Text(c, d.Last).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: fileTreeCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, fileTreeCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func fileTreeCatalogEntry(index int) CatalogEntry {
	id := fileTreeIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 307 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织", Topic: "file-tree", sourceFile: "file_tree.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.fileTreeSections(index) {
				section.Body(c, d.ContentWidth)
			}
		},
		sections: func(s *State) []documentSection { return s.fileTreeSections(index) },
	}
}
