package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestV1DisabledContracts(t *testing.T) {
	t.Run("Panel", func(t *testing.T) {
		data := ui.NewSignal(&filepanel.Data{
			OpenFiles: []string{"main.go"},
			Document: &filepanel.Document{
				Path:     "main.go",
				Kind:     filepanel.KindCode,
				Language: "go",
				Content:  "package main\n",
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st filepanel.State
				return filepanel.Panel(&st, data, filepanel.Options{})
			},
		})
	})

	t.Run("View", func(t *testing.T) {
		doc := ui.NewSignal(&filepanel.Document{
			Path:     "main.go",
			Kind:     filepanel.KindCode,
			Language: "go",
			Content:  "package main\n",
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st filepanel.ViewState
				return filepanel.View(&st, doc, filepanel.ViewOptions{})
			},
		})
	})
}

func TestV1FilesRevealActiveContracts(t *testing.T) {
	makeTree := func() []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID:        "src",
				Path:      "src",
				Name:      "src",
				Directory: true,
				Loaded:    true,
				Children: []*filetree.FileNode{
					{ID: "src/app.go", Path: "src/app.go", Name: "app.go"},
				},
			},
		}
	}

	t.Run("ClosedTreeDoesNotReplayOnLaterOpen", func(t *testing.T) {
		var st filepanel.State
		prefs := filepanel.Prefs{TreeClosed: true}
		data := ui.NewSignal(&filepanel.Data{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document: &filepanel.Document{
				Path:     "src/app.go",
				Kind:     filepanel.KindCode,
				Language: "go",
				Content:  "package src\n",
			},
		})
		h := testkit.New(t, func() {
			filepanel.Panel(&st, data, filepanel.Options{
				Prefs: &prefs,
				Width: 720,
			})
		}, testkit.WithSize(760, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		// Request reveal while the tree pane is closed. It must not leave a stale
		// pending reveal that steals selection/expansion when the tree opens later.
		st.RevealActive(true)
		h.SettleFrames(2)

		prefs.TreeClosed = false
		st.Refresh()
		h.SettleFrames(2)

		if len(st.Tree.Nodes) > 0 && st.Tree.Nodes[0].Expanded {
			t.Fatalf("RevealActive replayed after tree opened later; dir expanded=%v", st.Tree.Nodes[0].Expanded)
		}

		// Calling RevealActive while the tree is visible locates the active file cleanly.
		st.RevealActive(true)
		h.SettleFrames(2)
		if len(st.Tree.Nodes) == 0 || !st.Tree.Nodes[0].Expanded {
			t.Fatalf("RevealActive while visible did not expand parent dir")
		}
		h.AssertClean()
	})

	t.Run("UnmountedRevealDoesNotReplayOnNextMount", func(t *testing.T) {
		var st filepanel.State
		prefs := filepanel.Prefs{TreeClosed: false}
		data := ui.NewSignal(&filepanel.Data{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document: &filepanel.Document{
				Path:     "src/app.go",
				Kind:     filepanel.KindCode,
				Language: "go",
				Content:  "package src\n",
			},
		})

		// Call RevealActive before the panel is mounted; it must not replay on mount.
		st.RevealActive(true)

		h := testkit.New(t, func() {
			filepanel.Panel(&st, data, filepanel.Options{
				Prefs: &prefs,
				Width: 720,
			})
		}, testkit.WithSize(760, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if len(st.Tree.Nodes) > 0 && st.Tree.Nodes[0].Expanded {
			t.Fatalf("unmounted RevealActive replayed on mount; dir expanded=%v", st.Tree.Nodes[0].Expanded)
		}
		h.AssertClean()
	})
}
