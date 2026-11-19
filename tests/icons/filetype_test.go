package icons_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFileIcon(dark bool, draw func(*ui.Context)) *image.RGBA {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Row(c).Padding(4).Children(func() { draw(c) })
	}, 32, 32)
	tt.Frame()
	return tt.Image()
}

func TestFileTypeMatchesNormalizedBaseName(t *testing.T) {
	fallback := renderFileIcon(false, func(c *ui.Context) { icons.DrawFileType(c, "document.unknown", 16, false) })
	for _, test := range []struct {
		base, path string
	}{
		{"go.mod", " project/go.mod "},
		{"go.work", "workspace/GO.WORK"},
		{".gitignore", "sub/.gitignore"},
		{"Dockerfile", "deploy/DOCKERFILE"},
		{"Makefile", `build\Makefile`},
		{"view.go", `ui\composer\view.go`},
		{"deploy.sh", "scripts/deploy.sh"},
		{"schema.sql", "sql/schema.sql"},
		{"build.dockerfile", "deploy/build.dockerfile"},
		{"deps.lock", "config/deps.lock"},
	} {
		t.Run(test.base, func(t *testing.T) {
			base := renderFileIcon(false, func(c *ui.Context) { icons.DrawFileType(c, test.base, 16, false) })
			path := renderFileIcon(false, func(c *ui.Context) { icons.DrawFileType(c, test.path, 16, false) })
			if bytes.Equal(base.Pix, fallback.Pix) {
				t.Fatal("expected a type-specific icon")
			}
			if !bytes.Equal(base.Pix, path.Pix) {
				t.Errorf("%q should match the icon for %q", test.path, test.base)
			}
		})
	}
}

func TestFolderOpenStateAndMonochrome(t *testing.T) {
	for _, dark := range []bool{false, true} {
		closed := renderFileIcon(dark, func(c *ui.Context) { icons.DrawFolder(c, false, 16, false) })
		open := renderFileIcon(dark, func(c *ui.Context) { icons.DrawFolder(c, true, 16, false) })
		muted := renderFileIcon(dark, func(c *ui.Context) { icons.DrawFolder(c, false, 16, true) })
		expectedMuted := renderFileIcon(dark, func(c *ui.Context) {
			ui.Icon(c, icons.FolderClosed()).Size(16, 16).TextColor(c.Theme().TextMuted).Shrink(0).AccessHidden(true)
		})
		if bytes.Equal(closed.Pix, open.Pix) || bytes.Equal(closed.Pix, muted.Pix) {
			t.Errorf("folder state and tint should be visually distinct in dark=%t", dark)
		}
		if !bytes.Equal(muted.Pix, expectedMuted.Pix) {
			t.Errorf("monochrome folder should use the muted closed glyph in dark=%t", dark)
		}
	}
}
