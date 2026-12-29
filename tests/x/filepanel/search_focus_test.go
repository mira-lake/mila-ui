package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRefreshKeepsSearchCursor(t *testing.T) {
	var st filepanel.State
	d := filepanel.Data{Tree: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "a.go"},
	}}
	var picked []string
	o := filepanel.Options{
		Width: 800,
		OnSelectFile: func(p string) {
			picked = append(picked, p)
		},
	}
	tt := newFilesTester(t, &st, &d, &o,
		theme.AppearanceLight, 800, 520, "en")

	clickNamed(t, tt, "Search files")
	tt.Type("a.go")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()

	st.Refresh()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if len(picked) != 1 || picked[0] != "a.go" {
		t.Fatalf("picks=%q", picked)
	}
}

func TestSearchAgainAfterNarrowOpen(t *testing.T) {
	for _, width := range []int{390, 800} {
		for _, down := range []bool{false, true} {
			var st filepanel.State
			d := filepanel.Data{Tree: []*filetree.FileNode{{ID: "a", Name: "a.go", Path: "a.go"}}}
			picks := 0
			tt := newFilesTester(t, &st, &d, &filepanel.Options{Width: float32(width), OnSelectFile: func(p string) {
				picks++
				d.Document = &filepanel.Document{Path: p}
				st.Refresh()
			}}, theme.AppearanceLight, width, 520, "en")
			clickNamed(t, tt, "Search files")
			tt.Type("a.go")
			tt.Frame()
			if down {
				tt.Key(0, ui.KeyDown)
				tt.Frame()
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Frame()
			if picks != 1 || d.Document.Path != "a.go" {
				t.Fatalf("width %d down %v opened %d", width, down, picks)
			}
			tt.Key(ui.Cmd, ui.KeyP)
			tt.Frame()
			tt.Frame()
			if s, ok := tt.AccessByRole(ui.RoleTextField, "Search files"); !ok || !s.Focused {
				t.Errorf("width %d down %v lost search shortcut", width, down)
			}
		}
	}
}
