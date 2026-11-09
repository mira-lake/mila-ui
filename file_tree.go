package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
)

type FileNode struct {
	ID, Name, Path                       string
	Directory, Expanded, Loaded, Loading bool
	Error                                string
	Children                             []*FileNode
	request                              uint64
}

// FileTreeRead captures the original directory and source; Apply retains on failure.
type FileTreeRead struct {
	Ref     FileRef
	Node    string
	Request uint64
}
type FileSubscription struct {
	Ref         FileRef
	Directories []string
	CurrentPath string
	Active      bool
}
type FileTreeState struct {
	Ref                  FileRef
	CWD, Query, Selected string
	Nodes                []*FileNode
	serial               uint64
	subscription         FileSubscription
}

func (s *FileTreeState) Begin(n *FileNode) FileTreeRead {
	s.serial++
	n.request = s.serial
	n.Loading = true
	return FileTreeRead{s.Ref, n.ID, s.serial}
}
func (s *FileTreeState) Apply(t FileTreeRead, children []*FileNode, detail string) bool {
	if t.Ref != s.Ref {
		return false
	}
	var found *FileNode
	var find func([]*FileNode)
	find = func(ns []*FileNode) {
		for _, n := range ns {
			if n.ID == t.Node {
				found = n
				return
			}
			find(n.Children)
		}
	}
	find(s.Nodes)
	if found == nil || found.request != t.Request || !found.Loading {
		return false
	}
	found.Loading = false
	found.Error = detail
	if detail == "" {
		fileRetainNodes(found.Children, children)
		found.Children = children
		found.Loaded = true
	}
	return true
}

// Subscription is invoked by host visibility/connection/expansion actions, never
// by rendering. False cancels reads only; execution and file drafts are untouched.
func (s *FileTreeState) Subscription(visible, connected, paused bool, current string) FileSubscription {
	q := FileSubscription{Ref: s.Ref, Active: visible && connected && !paused}
	if !q.Active {
		s.CancelReads()
	}
	if q.Active {
		q.CurrentPath = current
		var visit func([]*FileNode)
		visit = func(ns []*FileNode) {
			for _, n := range ns {
				if n.Directory && n.Expanded {
					q.Directories = append(q.Directories, n.Path)
					visit(n.Children)
				}
			}
		}
		visit(s.Nodes)
	}
	s.subscription = q
	return q
}

type FileTreeOptions struct {
	Read func(FileTreeRead)
	Open func(FileRef)
}

func FileTree(c *ui.Context, s *FileTreeState, o FileTreeOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		ui.Text(c, s.CWD).Selectable()
		c.Key("loaded-query")
		StyleInput(c, ui.TextInput(c, &s.Query)).Placeholder("搜索已加载节点名称／路径")
		ui.Text(c, "范围：已加载节点；不包含未读取目录").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		c.Key("file-native-tree")
		tree := ui.TreeBase(c)
		tree.Root.FillWidth().Children(func() {
			query := strings.ToLower(s.Query)
			matches := fileTreeMatches(s.Nodes, query)
			var node func(*FileNode)
			node = func(n *FileNode) {
				if query != "" && !matches[n] {
					return
				}
				var open *bool
				if n.Directory {
					open = &n.Expanded
				}
				before := n.Expanded
				c.Key(n.ID)
				item := tree.Item(open)
				label := n.Name
				if !n.Loaded && n.Directory {
					label += " · 未取全"
				}
				if n.Loading {
					label += " · 读取中"
				}
				if n.Error != "" {
					label += " · 失败，保留旧节点"
				}
				row := StyleTreeRow(c, item.Row, item.Depth(), s.Selected == n.ID).Label(label)
				row.OnClick(func() {
					s.Selected = n.ID
					if !n.Directory && o.Open != nil {
						r := s.Ref
						r.Path = n.Path
						o.Open(r)
					}
				})
				row.Children(func() {
					if open != nil {
						ui.ButtonBase(c).Size(24, 28).Label("展开或收起 " + n.Name).Children(func() {
							g := "›"
							if n.Expanded {
								g = "⌄"
							}
							ui.Text(c, g)
						}).OnClick(func() {
							n.Expanded = !n.Expanded
							if n.Expanded && o.Read != nil {
								o.Read(s.Begin(n))
							}
						})
					}
					ui.Text(c, label).MinWidth(0).Grow(1)
				})
				// Native direction-key expansion updates the same retained bool. The notice
				// emits only on an actual collapsed-to-expanded transition, not each build.
				if n.Directory && n.Expanded && !before && o.Read != nil {
					t := s.Begin(n)
					o.Read(t)
				}
				item.Group(func() {
					if n.Error != "" {
						ui.Text(c, n.Error).TextColor(c.Theme().Danger)
					}
					for _, ch := range n.Children {
						node(ch)
					}
				})
			}
			for _, n := range s.Nodes {
				node(n)
			}
		})
		var selected func([]*FileNode)
		selected = func(ns []*FileNode) {
			for _, n := range ns {
				if n.ID == s.Selected {
					ui.Text(c, n.Path).Selectable()
				}
				selected(n.Children)
			}
		}
		selected(s.Nodes)
	})
}

// Retain local expansion and loaded subtrees by original ID and literal path.
func fileRetainNodes(old, next []*FileNode) {
	type identity struct{ id, path string }
	previous := make(map[identity]*FileNode, len(old))
	for _, n := range old {
		key := identity{n.ID, n.Path}
		if _, exists := previous[key]; !exists {
			previous[key] = n
		}
	}
	for _, n := range next {
		if p := previous[identity{n.ID, n.Path}]; p != nil {
			n.Expanded = p.Expanded
			if !n.Loaded {
				n.Children = p.Children
				n.Loaded = p.Loaded
			} else {
				fileRetainNodes(p.Children, n.Children)
			}
		}
	}
}

// Match each loaded node once per query/build. No elements or persistent index
// survive this call; closed branches retain their native expansion state.
func fileTreeMatches(nodes []*FileNode, query string) map[*FileNode]bool {
	if query == "" {
		return nil
	}
	matches := make(map[*FileNode]bool)
	var visit func(*FileNode) bool
	visit = func(n *FileNode) bool {
		match := strings.Contains(strings.ToLower(n.Name+" "+n.Path), query)
		for _, child := range n.Children {
			if visit(child) {
				match = true
			}
		}
		matches[n] = match
		return match
	}
	for _, n := range nodes {
		visit(n)
	}
	return matches
}

// CancelReads rejects pending directory results but preserves loaded rows/expansion.
func (s *FileTreeState) CancelReads() {
	var visit func([]*FileNode)
	visit = func(ns []*FileNode) {
		for _, n := range ns {
			n.Loading = false
			n.request = 0
			visit(n.Children)
		}
	}
	visit(s.Nodes)
}
