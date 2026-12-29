package filetree

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSearchFocusChangeSupersedesResult(t *testing.T) {
	for _, mode := range []string{"replace", "select", "source"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			st := State{Query: "go", Nodes: []*FileNode{
				{ID: "a", Name: "a.go", Path: "/a.go"},
				{ID: "b", Name: "b.go", Path: "/b.go"},
			}}
			calls := 0
			tt := ui.NewTester(func() {
				FileTree(&st, Options{Search: true, OnSelection: func([]Item) { calls++ }})
			}, 420, 320)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("Search loaded names or paths"); err != nil {
				t.Fatal(err)
			}
			rt := st.view.views[0]
			changed := false
			rt.activeSearchInput.OnFocus(func(on bool) {
				if on {
					return
				}
				changed = true
				switch mode {
				case "source":
					st.Ref.Source = "next"
					st.Replace([]*FileNode{{ID: "a", Name: "other.go", Path: "/other.go"}})
				case "select":
					st.SetSelected("b")
				default:
					st.Replace(st.Nodes[1:])
				}
			})
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			want := ""
			if mode == "select" {
				want = "b"
			}
			if !changed || calls != 0 || st.Selected != want {
				t.Fatalf("changed=%v calls=%d selected=%q want %q", changed, calls, st.Selected, want)
			}
		})
	}
}
