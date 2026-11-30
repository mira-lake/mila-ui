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
			ui.Icon(c, icons.Folder()).Size(16, 16).TextColor(c.Theme().TextMuted).Shrink(0).AccessHidden(true)
		})
		legacyClosed := renderFileIcon(dark, func(c *ui.Context) {
			ui.Icon(c, icons.FolderClosed()).Size(16, 16).TextColor(c.Theme().TextMuted).Shrink(0).AccessHidden(true)
		})
		if bytes.Equal(closed.Pix, open.Pix) || bytes.Equal(closed.Pix, muted.Pix) {
			t.Errorf("folder state and tint should be visually distinct in dark=%t", dark)
		}
		if !bytes.Equal(muted.Pix, expectedMuted.Pix) {
			t.Errorf("monochrome closed folder should use the clean Folder() glyph in dark=%t", dark)
		}
		if bytes.Equal(muted.Pix, legacyClosed.Pix) {
			t.Errorf("closed folder should no longer render the inner horizontal bar in dark=%t", dark)
		}
	}
}

func TestFileTypeAndFolderTintConcentrations(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		render := func(draw func(*ui.Context)) *image.RGBA {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Row(c).Padding(4).Children(func() { draw(c) })
			}, 32, 32)
			tt.Frame()
			return tt.Image()
		}

		// File type: 0% monochrome, unset default (40%), explicit 40%, 100% vivid.
		mono := render(func(c *ui.Context) { icons.DrawFileTypeTinted(c, "main.go", 16, theme.TintPercent(0)) })
		def := render(func(c *ui.Context) { icons.DrawFileTypeTinted(c, "main.go", 16, theme.Tint{}) })
		explicit40 := render(func(c *ui.Context) {
			icons.DrawFileTypeTinted(c, "main.go", 16, theme.TintPercent(theme.DefaultTagTintPercent))
		})
		vivid := render(func(c *ui.Context) { icons.DrawFileTypeTinted(c, "main.go", 16, theme.TintPercent(100)) })
		compatColor := render(func(c *ui.Context) { icons.DrawFileType(c, "main.go", 16, false) })
		compatMono := render(func(c *ui.Context) { icons.DrawFileType(c, "main.go", 16, true) })

		if !bytes.Equal(def.Pix, explicit40.Pix) {
			t.Errorf("%s: unset file tint should equal explicit %g%%", mode, theme.DefaultTagTintPercent)
		}
		if !bytes.Equal(compatColor.Pix, def.Pix) || !bytes.Equal(compatMono.Pix, mono.Pix) {
			t.Errorf("%s: DrawFileType bool compat did not match DrawFileTypeTinted", mode)
		}
		if bytes.Equal(mono.Pix, def.Pix) || bytes.Equal(def.Pix, vivid.Pix) || bytes.Equal(mono.Pix, vivid.Pix) {
			t.Errorf("%s: 0%%, 40%%, and 100%% file icon tints must be visually distinct", mode)
		}

		// Unknown / plain-text files stay neutral at any tint concentration.
		txtMono := render(func(c *ui.Context) { icons.DrawFileTypeTinted(c, "notes.txt", 16, theme.TintPercent(0)) })
		txtVivid := render(func(c *ui.Context) { icons.DrawFileTypeTinted(c, "notes.txt", 16, theme.TintPercent(100)) })
		if !bytes.Equal(txtMono.Pix, txtVivid.Pix) {
			t.Errorf("%s: plain text icon should stay neutral across tint concentrations", mode)
		}

		// Folder: closed and open contours, 0% / 40% / 100% tint progression.
		fMono := render(func(c *ui.Context) { icons.DrawFolderTinted(c, true, 16, theme.TintPercent(0)) })
		fDef := render(func(c *ui.Context) { icons.DrawFolderTinted(c, true, 16, theme.Tint{}) })
		fVivid := render(func(c *ui.Context) { icons.DrawFolderTinted(c, true, 16, theme.TintPercent(100)) })
		fClosedDef := render(func(c *ui.Context) { icons.DrawFolderTinted(c, false, 16, theme.Tint{}) })
		if bytes.Equal(fMono.Pix, fDef.Pix) || bytes.Equal(fDef.Pix, fVivid.Pix) || bytes.Equal(fClosedDef.Pix, fDef.Pix) {
			t.Errorf("%s: folder open/closed states and 0%%/40%%/100%% tints must be distinct", mode)
		}

		// FileTypePalette matches standalone DrawFileTypeTinted/DrawFolderTinted bit-for-bit,
		// and a zero-value palette falls back cleanly.
		pal := icons.NewFileTypePalette(theme.TokensFor(app.Theme), app.Theme.TextMuted)
		var zeroPal icons.FileTypePalette
		for _, tc := range []struct {
			name string
			tint theme.Tint
			want *image.RGBA
		}{
			{"main.go", theme.TintPercent(0), mono},
			{"main.go", theme.Tint{}, def},
			{"main.go", theme.TintPercent(100), vivid},
		} {
			got := render(func(c *ui.Context) { pal.DrawFile(c, tc.name, 16, tc.tint) })
			if !bytes.Equal(got.Pix, tc.want.Pix) {
				t.Errorf("%s: FileTypePalette.DrawFile(%q, %v) diverged from DrawFileTypeTinted", mode, tc.name, tc.tint)
			}
			gotZero := render(func(c *ui.Context) { zeroPal.DrawFile(c, tc.name, 16, tc.tint) })
			if !bytes.Equal(gotZero.Pix, tc.want.Pix) {
				t.Errorf("%s: zero FileTypePalette.DrawFile(%q, %v) diverged from DrawFileTypeTinted", mode, tc.name, tc.tint)
			}
		}
		for _, tc := range []struct {
			open bool
			tint theme.Tint
			want *image.RGBA
		}{
			{true, theme.TintPercent(0), fMono},
			{true, theme.Tint{}, fDef},
			{true, theme.TintPercent(100), fVivid},
			{false, theme.Tint{}, fClosedDef},
		} {
			got := render(func(c *ui.Context) { pal.DrawFolder(c, tc.open, 16, tc.tint) })
			if !bytes.Equal(got.Pix, tc.want.Pix) {
				t.Errorf("%s: FileTypePalette.DrawFolder(%t, %v) diverged from DrawFolderTinted", mode, tc.open, tc.tint)
			}
			gotZero := render(func(c *ui.Context) { zeroPal.DrawFolder(c, tc.open, 16, tc.tint) })
			if !bytes.Equal(gotZero.Pix, tc.want.Pix) {
				t.Errorf("%s: zero FileTypePalette.DrawFolder(%t, %v) diverged from DrawFolderTinted", mode, tc.open, tc.tint)
			}
		}
	}
}
