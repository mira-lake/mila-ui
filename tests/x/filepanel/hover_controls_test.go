package filepanel_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelRevealAfterTabChange(t *testing.T) {
	var state filepanel.State
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		OpenFiles: []string{"README.md", "src/main.go"},
		Document:  &filepanel.Document{Path: "src/main.go", Revision: "1", Content: "package main"},
	}
	opts := filepanel.Options{Width: 580}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 580, 600, "en")
	data.Document = &filepanel.Document{Path: "README.md", Revision: "1", Content: "# Title"}
	state.Refresh()
	state.RevealActive(true)
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "README.md")
	if !ok || !row.Selected || row.Offscreen {
		t.Fatalf("missing selected file: %+v", row)
	}
	r := row.Bounds
	region := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
	first := tt.Image()
	tt.Frame()
	committed := tt.Image()
	tt.Advance(260 * time.Millisecond)
	if diffCountInRect(committed, tt.Image(), region) == 0 {
		t.Fatal("no reveal sweep on selected file")
	}
	tt.Advance(400 * time.Millisecond)
	settled := tt.Image()
	if diff := diffCountInRect(first, settled, region); diff != 0 {
		t.Errorf("expired reveal differs from initial row by %d pixels", diff)
	}
	if diff := diffCountInRect(committed, settled, region); diff != 0 {
		t.Errorf("expired reveal differs from committed row by %d pixels", diff)
	}
}
