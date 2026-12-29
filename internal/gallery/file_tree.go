package gallery

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var fileTreeIDs = []string{"file-tree-basic", "file-tree-multiple", "file-tree-loading", "file-tree-search", "file-tree-status", "file-tree-actions", "file-tree-compact", "file-tree-large", "file-tree-explorer"}
var fileTreeCodes = []string{"FileTree-02", "FileTree-03", "FileTree-04", "FileTree-05", "FileTree-06", "FileTree-07", "FileTree-08", "FileTree-09", "FileTree-10"}

func fileTreeIndex(id string) int { return stringIndex(fileTreeIDs, id) }

type fileTreeFamily struct{ Forms, Previews, Modules [9]*fileTreeDemo }

type fileTreeDemo struct {
	Tree       filetree.State
	Reads      map[filetree.Item]fileTreeDemoRead
	RefreshDue *ui.Signal[time.Time]
	refreshRef filetree.FileRef
	nextRead   *ui.Signal[time.Time]
	FailRead   bool

	FailAction, ReadOnly             *ui.Signal[bool]
	Last                             *ui.Signal[string]
	lastActivated                    filetree.Item
	Active                           *ui.Signal[*filetree.Item]
	Comfortable, NoGuides, SortNames *ui.Signal[bool]
	HideIgnored, HideDotFiles        *ui.Signal[bool]
	FollowActive, ClickToggle        *ui.Signal[bool]
	IconTint                         *ui.Signal[theme.Tint]
	TintEdit                         settings.SliderEdit
}

type fileTreeDemoRead struct {
	Token filetree.FileTreeRead
	Due   time.Time
	Fail  bool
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
		FailRead:  index == 2,
		Reads:     map[filetree.Item]fileTreeDemoRead{},
		SortNames: ui.NewSignal(index == 8), ClickToggle: ui.NewSignal(true),
		RefreshDue: ui.NewSignal(time.Time{}), nextRead: ui.NewSignal(time.Time{}),
		FailAction: ui.NewSignal(false), ReadOnly: ui.NewSignal(false), Last: ui.NewSignal(""),
		Comfortable: ui.NewSignal(false), NoGuides: ui.NewSignal(false), HideIgnored: ui.NewSignal(false), HideDotFiles: ui.NewSignal(false), FollowActive: ui.NewSignal(false),
		IconTint: ui.NewSignal(theme.Tint{}),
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
	d.Active = ui.NewSignalFunc(&filetree.Item{Ref: active, ID: first.ID}, func(a, b *filetree.Item) bool { return *a == *b })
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

func (d *fileTreeDemo) apply(locale string, q filetree.FileTreeActionRequest) {
	if d.FailAction.Peek() {
		d.FailAction.Set(false)
		key := "ErrorSimulatedAction"
		if q.Action == filetree.FileTreeMove {
			key = "ErrorSimulatedMove"
		}
		d.Tree.ResolveAction(q, fileTreeCopy(locale, key))
		return
	}
	target := d.find(q.Target)
	if target == nil {
		d.Tree.ResolveAction(q, fileTreeCopy(locale, "ErrorNotInSnapshot"))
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
			clear(nodes[len(kept):])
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
	var lastMoved *filetree.FileNode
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
			d.Tree.ResolveAction(q, fileTreeCopy(locale, "ErrorDuplicateName"))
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
				d.Tree.ResolveAction(q, fileTreeCopy(locale, "ErrorNotInSnapshot"))
				return
			}
			if names[node.Name] {
				d.Tree.ResolveAction(q, fileTreeCopy(locale, "ErrorDuplicateName"))
				return
			}
			names[node.Name] = true
		}
		for _, node := range remove(q.Items) {
			lastMoved = node
			updatePaths(node, path.Join(target.Path, node.Name))
			target.Children = append(target.Children, node)
		}
		target.Expanded = true
	}
	active := *d.Active.Peek()
	var followActive func([]*filetree.FileNode)
	followActive = func(nodes []*filetree.FileNode) {
		for _, n := range nodes {
			if n.ID == active.ID {
				active.Ref.Path = n.Path
			}
			followActive(n.Children)
		}
	}
	followActive(d.Tree.Nodes)
	d.Active.Set(new(active))
	d.Tree.Invalidate()
	d.Tree.ResolveAction(q, "")
	if lastMoved != nil {
		d.Tree.Locate(d.Tree.Item(lastMoved), false)
	}
	d.lastActivated = filetree.Item{}
	d.Last.Set(string(q.Action) + " · " + q.Target.Ref.Path)
}

func (d *fileTreeDemo) scheduleReads() {
	var next time.Time
	for _, read := range d.Reads {
		if next.IsZero() || read.Due.Before(next) {
			next = read.Due
		}
	}
	d.nextRead.Set(next)
}

func (d *fileTreeDemo) finishReads() {
	c := ui.Current()
	for key, pending := range d.Reads {
		if c.Now().Before(pending.Due) {
			continue
		}
		delete(d.Reads, key)
		if pending.Fail {
			d.Tree.Apply(pending.Token, nil, fileTreeCopy(c.Locale(), "ErrorSimulatedRead"))
		} else {
			d.Tree.Apply(pending.Token, []*filetree.FileNode{{ID: pending.Token.Node + "-guide", Name: "guide.md", Path: path.Join(key.Ref.Path, "guide.md")}}, "")
		}
	}
	d.scheduleReads()
}

func renderFileTree(index int, d *fileTreeDemo) {
	syncSort := func(byName bool) filetree.FileTreeSort {
		if byName {
			return filetree.FileTreeSortName
		}
		return filetree.FileTreeSortHost
	}
	d.Tree.SetCompact(index == 6)
	d.Tree.SetActive(*d.Active.Peek())
	d.Tree.SetAutoReveal(d.FollowActive.Peek())
	d.Tree.SetHideIgnored(d.HideIgnored.Peek())
	d.Tree.SetHideDotFiles(d.HideDotFiles.Peek())
	d.Tree.SetRefreshing(!d.RefreshDue.Peek().IsZero())
	d.Tree.SetSort(syncSort(d.SortNames.Peek()))

	readers.WatchAny(func() any {
		item := *d.Active.Get()
		if item == (filetree.Item{}) {
			return nil
		}
		return item
	}, func(next, _ any) {
		item, _ := next.(filetree.Item)
		d.Tree.SetActive(item)
	})
	readers.WatchBool(d.FollowActive.Get, func(on, _ bool) {
		d.Tree.SetAutoReveal(on)
	})
	readers.WatchBool(d.HideIgnored.Get, func(on, _ bool) {
		d.Tree.SetHideIgnored(on)
	})
	readers.WatchBool(d.HideDotFiles.Get, func(on, _ bool) {
		d.Tree.SetHideDotFiles(on)
	})
	readers.WatchBool(func() bool { return !d.RefreshDue.Get().IsZero() }, func(busy, _ bool) {
		d.Tree.SetRefreshing(busy)
	})
	readers.WatchBool(d.SortNames.Get, func(byName, _ bool) {
		d.Tree.SetSort(syncSort(byName))
	})

	type treeViewConfig struct {
		hideGuides  bool
		iconTint    theme.Tint
		density     filetree.FileTreeDensity
		folderClick filetree.FileTreeFolderClick
	}
	ui.DynamicOn(func() treeViewConfig {
		density := filetree.FileTreeDensityCompact
		if d.Comfortable.Get() {
			density = filetree.FileTreeDensityComfortable
		}
		folderClick := filetree.FileTreeFolderClickSelectOnly
		if d.ClickToggle.Get() {
			folderClick = filetree.FileTreeFolderClickToggle
		}
		return treeViewConfig{
			hideGuides:  d.NoGuides.Get(),
			iconTint:    d.TintEdit.PreviewTint(d.IconTint.Get()),
			density:     density,
			folderClick: folderClick,
		}
	}, func(cfg treeViewConfig) {
		o := filetree.Options{
			Label:       prop.Str("mila-ui"),
			Height:      352,
			Multiple:    index == 1 || index == 5 || index == 8,
			Search:      index == 3 || index == 7 || index == 8,
			ReadOnly:    d.ReadOnly.Get,
			HideGuides:  cfg.hideGuides,
			IconTint:    cfg.iconTint,
			Density:     cfg.density,
			FolderClick: cfg.folderClick,
		}
		if index == 8 {
			o.Height = 416
		}
		o.OnRefresh = func(ref filetree.FileRef) {
			d.refreshRef = ref
			d.RefreshDue.Set(ui.Current().Now().Add(450 * time.Millisecond))
		}
		o.OnActivate = func(item filetree.Item, permanent bool) {
			d.Active.Set(new(item))
			d.lastActivated = item
			mode := "preview"
			if permanent {
				mode = "open"
			}
			d.Last.Set(mode + " · " + item.Ref.Path)
		}
		if index == 1 {
			o.OnSelection = func(items []filetree.Item) {
				if d.lastActivated != (filetree.Item{}) && !slices.Contains(items, d.lastActivated) {
					d.lastActivated = filetree.Item{}
					d.Last.Set("")
				}
			}
		}
		if index == 2 {
			o.Read = func(q filetree.FileTreeRead) {
				d.Reads[q.Item] = fileTreeDemoRead{Token: q, Due: ui.Current().Now().Add(600 * time.Millisecond), Fail: d.FailRead}
				d.FailRead = false
				d.scheduleReads()
			}
		}
		if index == 5 || index == 8 {
			o.OnAction = func(q filetree.FileTreeActionRequest) { d.apply(ui.Current().Locale(), q) }
		}
		root := filetree.FileTree(&d.Tree, o)
		treeDemoDeadline(root, d.RefreshDue, func() {
			d.RefreshDue.Set(time.Time{})
			current := d.Tree.Ref
			current.Path = d.Tree.CWD
			if current != d.refreshRef {
				return
			}
			var cloned []*filetree.FileNode
			if d.Tree.Nodes != nil {
				cloned = make([]*filetree.FileNode, len(d.Tree.Nodes))
				copy(cloned, d.Tree.Nodes)
			}
			d.Tree.Replace(cloned)
			d.lastActivated = filetree.Item{}
			d.Last.Set(fileTreeCopy(ui.Current().Locale(), "Refreshed"))
		})
		if index == 2 {
			treeDemoDeadline(root, d.nextRead, d.finishReads)
		}
	})
}

// A hidden fixture keeps the original deadline but owns no running timer.
// On re-entry only the current request can complete.
func treeDemoDeadline(root ui.Element, due *ui.Signal[time.Time], finish func()) {
	gate := overlay.TrackAvailability(root, nil, nil)
	readers.WatchAny(func() any {
		if !stageVisible(gate.Get()) {
			return nil
		}
		at := due.Get()
		if at.IsZero() {
			return nil
		}
		return at
	}, func(next, _ any) {
		at, _ := next.(time.Time)
		if at.IsZero() {
			return
		}
		c := ui.Current()
		cancel := c.After(max(0, at.Sub(c.Now())), func() {
			if due.Peek() == at && stageVisible(gate.Peek()) {
				finish()
			}
		})
		ui.OnCleanup(cancel)
	})
}

func fileTreeMultipleFeedback(locale string, d *fileTreeDemo) string {
	sel := d.Tree.Selection()
	last := d.Last.Get()
	// Activation follows the cursor, which can stay on a deselected file.
	if d.lastActivated != (filetree.Item{}) && !slices.Contains(sel, d.lastActivated) {
		last = ""
	}
	if len(sel) == 0 {
		if last != "" {
			return last
		}
		return galleryText(locale, "fileTreeMultipleHint")
	}
	summary := galleryText(locale, "tableSelection", map[string]any{"count": len(sel)})
	if last != "" {
		return summary + " · " + last
	}
	return summary + " · " + sel[len(sel)-1].Ref.Path
}

func fileTreeStatusFeedback(locale string, d *fileTreeDemo) string {
	sel := d.Tree.Selection()
	if len(sel) == 0 {
		return galleryText(locale, "fileTreeStatusHint")
	}
	item := sel[len(sel)-1]
	node := d.find(item)
	if node == nil {
		return item.Ref.Path
	}
	parts := make([]string, 0, 6)
	if node.LinkTarget != "" {
		parts = append(parts, i18n.TextFor(locale, "fileTreeLink", nil)+": "+node.LinkTarget)
	}
	if node.Modified {
		parts = append(parts, i18n.TextFor(locale, "fileTreeModified", nil))
	}
	if node.Directory && node.ContainsChanges {
		parts = append(parts, i18n.TextFor(locale, "fileTreeContainsChanges", nil))
	}
	if node.ReadOnly {
		parts = append(parts, i18n.TextFor(locale, "fileTreeReadOnly", nil))
	}
	if node.Ignored {
		parts = append(parts, i18n.TextFor(locale, "fileTreeIgnored", nil))
	}
	if node.Status != "" {
		label := node.StatusLabel
		switch node.Status {
		case "M":
			label = i18n.TextFor(locale, "codeEditorModified", nil)
		case "A":
			label = i18n.TextFor(locale, "turnChangesAdded", nil)
		case "!":
			label = fileTreeCopy(locale, "StatusDiagnostic")
		}
		if label != "" {
			parts = append(parts, node.Status+": "+label)
		} else {
			parts = append(parts, node.Status)
		}
	}
	if strings.HasPrefix(node.Name, ".") {
		parts = append(parts, fileTreeCopy(locale, "StatusDotfile"))
	}
	if len(parts) == 0 {
		return node.Path
	}
	return node.Name + " · " + strings.Join(parts, " · ")
}

func (s *State) fileTreeSections(index int) documentDetail {
	var d *fileTreeDemo
	if s.Browser.ModuleStageOnly {
		d = s.FileTrees.module(index)
	} else {
		d = s.FileTrees.form(index, false)
	}
	var settings func()
	if index == 0 || index == 3 || index == 4 || index == 5 || index == 7 || index == 8 {
		settings = func() {
			c := ui.Current()
			if index == 0 || index == 8 {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.ClickToggle, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "ClickToggle") }})
					checkbox.Checkbox(d.Comfortable, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "Comfortable") }})
					checkbox.Checkbox(d.NoGuides, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "NoGuides") }})
					checkbox.Checkbox(d.FollowActive, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "FollowActive") }})
				})
			}
			if index == 3 || index == 4 || index == 8 {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.SortNames, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "SortNames") }})
					checkbox.Checkbox(d.HideIgnored, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "HideIgnored") }})
					checkbox.Checkbox(d.HideDotFiles, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "HideDotFiles") }})
				})
			}
			if index == 3 {
				button.Button(liveText(fileTreeCopy, "Locate"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() {
					ref := d.Tree.Ref
					ref.Path = path.Join(ref.Root, "docs", "accessibility.md")
					d.Tree.Reveal(filetree.Item{Ref: ref, ID: "accessibility.md"})
				})
			}
			if index == 7 {
				button.Button(func() string { return galleryText(c.Locale(), "reorderListDemoLocateLast") }, button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() {
					if len(d.Tree.Nodes) == 0 {
						return
					}
					lastNode := d.Tree.Nodes[len(d.Tree.Nodes)-1]
					d.Tree.Reveal(d.Tree.Item(lastNode))
				})
			}
			if index == 5 || index == 8 {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "ReadOnly") }})
					checkbox.Checkbox(d.FailAction, checkbox.Options{Label: func() string { return fileTreeCopy(c.Locale(), "FailNext") }})
				})
			}
			if index == 0 || index == 4 || index == 8 {
				renderIconTintSection("file-tree-tint-section", &d.TintEdit, d.IconTint)
			}
		}
	}
	feedback := func() {
		c := ui.Current()
		tok := theme.TokensOf()
		if index == 1 {
			ui.Text(func() string {
				return fileTreeMultipleFeedback(c.Locale(), d)
			}).Role(ui.RoleStatus).Style(paintutil.MutedCaption(tok))
			return
		}
		ui.Text(func() string {
			if last := d.Last.Get(); last != "" {
				return last
			}
			return galleryText(c.Locale(), "fileTreeIdleFeedback")
		}).Role(ui.RoleStatus).Style(paintutil.MutedCaption(tok))
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: fileTreeCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				c := ui.Current()
				tok := theme.TokensOf()
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(620), style.Gap(8)).Children(func() {
					renderFileTree(index, d)
					if index == 4 {
						ui.Text(func() string {
							return fileTreeStatusFeedback(c.Locale(), d)
						}).Role(ui.RoleStatus).Style(paintutil.MutedCaption(tok), style.Width(style.Fill))
					}
					if index == 7 {
						ui.Text(func() string {
							return galleryText(c.Locale(), "fileTreeLargeEndHint")
						}).Style(paintutil.MutedCaption(tok), style.Width(style.Fill))
					}
				})
			},
			Settings: settings,
			Feedback: feedback,
		}},
		Code: compiledExample(fileTreeCodes[index]),
	}
}

func fileTreeCatalogEntry(index int) CatalogEntry {
	id := fileTreeIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{key: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织", Topic: "file-tree", Guide: "file-tree", sourceFile: "file_tree.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.fileTreeSections(index) },
	}
}
