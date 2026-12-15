package filetree_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFileTreeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := filetree.State{
		Ref: filetree.FileRef{Server: "local", Session: "s1", Root: "/workspace", Source: "disk", Window: "w1"},
		Nodes: []*filetree.FileNode{
			{
				ID:        "src",
				Name:      "src",
				Path:      "/workspace/src",
				Directory: true,
				Expanded:  true,
				Loaded:    true,
				Children: []*filetree.FileNode{
					{ID: "main", Name: "main.go", Path: "/workspace/src/main.go"},
					{ID: "util", Name: "util.go", Path: "/workspace/src/util.go"},
				},
			},
			{
				ID:        "docs",
				Name:      "docs",
				Path:      "/workspace/docs",
				Directory: true,
				Expanded:  false,
				Loaded:    true,
				Children: []*filetree.FileNode{
					{ID: "readme", Name: "guide.md", Path: "/workspace/docs/guide.md"},
				},
			},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				filetree.FileTree(&st, filetree.Options{
					Label:  prop.Str("Project files"),
					Height: 280,
					Search: true,
				}).Key("filetree-idle")
			})
		})
	}, testkit.WithSize(400, 380))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle directory disclosure and select a file, settle, and re-verify zero idle repaints.
	h.MustClick("docs")
	testkit.Settle(t, h, 120)
	if !h.HasText("guide.md") {
		t.Fatalf("expanding docs directory did not reveal child: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("main.go")
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
