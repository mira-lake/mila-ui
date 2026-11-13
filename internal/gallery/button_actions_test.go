package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestActionButtonGalleryFormsAndNavigation(t *testing.T) {
	for _, id := range []string{"button-copy-icon", "button-copy-text", "button-expand"} {
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + id)
					tt := ui.NewTester(s.View, width, 844)
					label := galleryText("zh-Hans", "actionCopyLabel")
					for cycle := 0; cycle < 2; cycle++ {
						a, ok := tt.AccessByRole(ui.RoleButton, label)
						if !ok || a.Bounds.W < 28 || a.Bounds.W > 260 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
							t.Fatalf("first specimen is not usable: %+v", a)
						}
						mustClick(t, tt, label)
						if tt.Clipboard() != galleryText("zh-Hans", "actionSample") {
							t.Fatal("gallery did not copy the shown sample")
						}
						s.RestoreBrowserLocation("#components/module/button")
						tt.Frame()
						tt.Advance(4 * time.Second)
						s.RestoreBrowserLocation("#components/" + id)
						tt.Frame()
					}
					if directory := os.Getenv("MILA_BUTTON_EVIDENCE"); directory != "" {
						a, _ := tt.AccessByRole(ui.RoleButton, label)
						tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
						tt.Advance(250 * time.Millisecond)
						name := fmt.Sprintf("%s-%d-dark%v.png", id, width, dark)
						f, err := os.Create(filepath.Join(directory, name))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					d := buttonExampleState(&s.ButtonFamily.Examples, id)
					d.Disabled, d.Reduced = true, true
					source := d.actionCode(id, "zh-Hans")
					if !strings.Contains(source, "Disabled: true, ReduceMotion: true") {
						t.Fatal("usage ignores settings")
					}
					if _, err := parser.ParseFile(token.NewFileSet(), "actions.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
						t.Fatal(err)
					}
					tt.SetClipboard("unchanged")
					tt.Frame()
					tt.Click(label)
					if tt.Clipboard() != "unchanged" {
						t.Fatal("disabled specimen wrote clipboard")
					}
				})
			}
		}
	}
}

func TestActionButtonDirectoryAndDocumentAreIndependent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	entry, _ := LookupCatalogCode("Button-15")
	preview := false
	tt := ui.NewTester(func(c *ui.Context) {
		if preview {
			s.browserPreview(c, entry)
		} else {
			renderActionButton(c, entry.ID, buttonExampleState(&s.ButtonFamily.Examples, entry.ID))
		}
	}, 390, 120)
	label := galleryText("zh-Hans", "actionBranchLabel")
	mustClick(t, tt, label)
	if buttonExampleState(&s.ButtonFamily.Examples, entry.ID).Last == "" || buttonExampleState(&s.ButtonFamily.Previews, entry.ID).Last != "" {
		t.Fatal("document action leaked into directory")
	}
	preview = true
	tt.Frame()
	mustClick(t, tt, label)
	if buttonExampleState(&s.ButtonFamily.Previews, entry.ID).Last == "" {
		t.Fatal("directory preview is not interactive")
	}
}
