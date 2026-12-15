package filetreeexamples_test

import (
	"fmt"
	"path"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	filetreeexamples "github.com/mira-lake/mila-ui/examples/filetree"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleState(kind string) *filetree.State {
	const root = "/workspace/mila-ui"
	leaf := func(name string) *filetree.FileNode {
		return &filetree.FileNode{ID: name, Name: name, Path: path.Join(root, name)}
	}
	dir := func(name string, children ...*filetree.FileNode) *filetree.FileNode {
		return &filetree.FileNode{ID: name, Name: name, Path: path.Join(root, name), Directory: true, Loaded: true, Children: children}
	}

	st := &filetree.State{
		Ref: filetree.FileRef{Server: "local", Session: "demo", Root: root, Source: "memory", Window: kind},
		CWD: root,
	}
	switch kind {
	case "lazy":
		remote := &filetree.FileNode{ID: "remote-docs", Name: "remote-docs", Path: path.Join(root, "remote-docs"), Directory: true, Loaded: false}
		st.Nodes = []*filetree.FileNode{remote, leaf("README.md")}
	case "status":
		src := dir("src", leaf("theme.go"), leaf("button.go"))
		src.Expanded = true
		src.ContainsChanges = true
		src.Children[0].Status, src.Children[0].StatusLabel, src.Children[0].StatusTone = "M", "Modified", filetree.FileTreeStatusWarning
		ignored := dir("node_modules", leaf("index.js"))
		ignored.Ignored = true
		st.Nodes = []*filetree.FileNode{src, ignored, leaf(".env")}
	case "compact":
		nested := dir("src", dir("components", dir("tree", leaf("view.go"))))
		nested.Expanded = true
		st.Nodes = []*filetree.FileNode{nested, leaf("go.mod")}
		st.SetCompact(true)
	case "large":
		nodes := make([]*filetree.FileNode, 120)
		for i := range nodes {
			nodes[i] = leaf(fmt.Sprintf("component_%04d.go", i+1))
		}
		st.Nodes = nodes
	default:
		src := dir("src", leaf("theme.go"), leaf("button.go"))
		src.Expanded = true
		st.Nodes = []*filetree.FileNode{src, dir("docs", leaf("guide.md")), leaf("README.md")}
		if kind == "explorer" {
			st.SetSort(filetree.FileTreeSortName)
		}
	}
	return st
}

func TestFileTreeExamplesSmoke(t *testing.T) {
	cases := []struct {
		name  string
		kind  string
		want  string
		mount func(*filetree.State, filetreeexamples.Callbacks)
	}{
		{"FileTree-02", "basic", "theme.go", filetreeexamples.FileTree02},
		{"FileTree-03", "basic", "button.go", filetreeexamples.FileTree03},
		{"FileTree-04", "lazy", "remote-docs", filetreeexamples.FileTree04},
		{"FileTree-05", "basic", "README.md", filetreeexamples.FileTree05},
		{"FileTree-06", "status", "theme.go", filetreeexamples.FileTree06},
		{"FileTree-07", "basic", "theme.go", filetreeexamples.FileTree07},
		{"FileTree-08", "compact", "view.go", filetreeexamples.FileTree08},
		{"FileTree-09", "large", "component_0001.go", filetreeexamples.FileTree09},
		{"FileTree-10", "explorer", "README.md", filetreeexamples.FileTree10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			st := sampleState(tc.kind)
			var readReq filetree.FileTreeRead
			cb := filetreeexamples.Callbacks{
				OnRefresh:  func(filetree.FileRef) {},
				OnActivate: func(filetree.Item, bool) {},
				Read: func(q filetree.FileTreeRead) {
					readReq = q
					st.Apply(q, []*filetree.FileNode{{ID: "guide.md", Name: "guide.md", Path: "/workspace/mila-ui/remote-docs/guide.md"}}, "")
				},
				OnAction: func(q filetree.FileTreeActionRequest) {
					st.ResolveAction(q, "")
				},
			}

			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(st, cb)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleTree, "mila-ui"); !ok {
				t.Fatalf("%s: missing mila-ui tree role", tc.name)
			}
			if !tt.HasText(tc.want) {
				t.Fatalf("%s: missing expected row %q; texts=%v", tc.name, tc.want, tt.Texts())
			}
			if tc.kind == "lazy" {
				if err := tt.Click("remote-docs"); err != nil {
					t.Fatalf("select remote-docs: %v", err)
				}
				tt.Key(0, ui.KeyRight)
				tt.Frame()
				if readReq.Node == "" || !tt.HasText("guide.md") {
					t.Fatalf("lazy read did not populate guide.md: req=%+v", readReq)
				}
			}
		})
	}
}
