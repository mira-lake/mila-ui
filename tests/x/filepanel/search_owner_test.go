package filepanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestPanelSearchOwnsResultKeys(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown} {
		var st filepanel.State
		st.Tree.Ref.Source = "workspace"

		data := ui.NewSignal(&filepanel.Data{
			Tree: []*filetree.FileNode{
				{ID: "a", Name: "alpha.go", Path: "alpha.go"},
			},
		})

		var side ui.Element
		var other, panel []string

		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Column().Style(
					s.Width(240),
					s.Height(s.Fill),
				).Children(func() {
					side = filetree.FileTree(&st.Tree, filetree.Options{
						Label: func() string { return "Sidebar" }, HideHeader: true,
						FillHeight: true,
						OnActivate: func(i filetree.Item, _ bool) {
							other = append(other, i.Ref.Path)
						},
					})
				})

				ui.Column().Style(
					s.Grow(1),
					s.Height(s.Fill),
				).Children(func() {
					filepanel.Panel(&st, data, filepanel.Options{
						OnSelectFile: func(p string) {
							panel = append(panel, p)
						},
					})
				})
			})
		}, testkit.WithSize(1300, 550))

		h.SetLocale("en")
		h.SettleFrames(3)
		h.MustClick("Search files")
		h.Type("alpha")
		h.SettleFrames(2)

		if st.Tree.Query != "alpha" || !h.Focused("Search files") {
			t.Fatal("search setup")
		}

		h.KeyPress(0, key)
		if key == ui.KeyEnter {
			h.KeyRepeat(0, key)
		}
		h.KeyRelease(0, key)
		h.SettleFrames(2)

		if key == ui.KeyEnter && (len(panel) != 1 || panel[0] != "alpha.go") {
			t.Errorf("panel opened %v", panel)
		}
		if key == ui.KeyDown && (!h.Focused("File tree") || st.Tree.Selected != "a") {
			t.Errorf("panel focus=%t selection=%q", h.Focused("File tree"), st.Tree.Selected)
		}
		if len(other) != 0 || side.FocusWithin() {
			t.Errorf(
				"key=%v other=%v panel=%v sideFocus=%v",
				key, other, panel, side.FocusWithin(),
			)
		}
	}
}
