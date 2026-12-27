package icons_test

import (
	"bytes"
	"context"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFileIcon(t *testing.T, mode theme.AppearanceMode, draw func()) *image.RGBA {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(4)).Children(draw)
	}, testkit.WithSize(32, 32), testkit.WithMode(mode))
	img := testkit.CloneRGBA(h.Image())
	h.Close()
	return img
}

func TestFileTypeMatchesNormalizedBaseName(t *testing.T) {
	fallback := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("document.unknown", 16, theme.Tint{}) })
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
			base := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType(test.base, 16, theme.Tint{}) })
			path := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType(test.path, 16, theme.Tint{}) })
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
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		closed := renderFileIcon(t, mode, func() { icons.DrawFolder(false, 16, theme.Tint{}) })
		open := renderFileIcon(t, mode, func() { icons.DrawFolder(true, 16, theme.Tint{}) })
		muted := renderFileIcon(t, mode, func() { icons.DrawFolder(false, 16, theme.TintPercent(0)) })
		expectedMuted := renderFileIcon(t, mode, func() {
			tok := theme.TokensOf()
			ui.Icon(icons.Folder()).Style(
				s.Width(16), s.Height(16), s.NoShrink(true),
				s.TextColor(func() s.Color { return tok.Get().Text.Muted }),
			).AccessHidden(true)
		})
		legacyClosed := renderFileIcon(t, mode, func() {
			tok := theme.TokensOf()
			ui.Icon(icons.FolderClosed()).Style(
				s.Width(16), s.Height(16), s.NoShrink(true),
				s.TextColor(func() s.Color { return tok.Get().Text.Muted }),
			).AccessHidden(true)
		})
		if bytes.Equal(closed.Pix, open.Pix) || bytes.Equal(closed.Pix, muted.Pix) {
			t.Errorf("folder state and tint should be visually distinct in mode=%s", mode)
		}
		if !bytes.Equal(muted.Pix, expectedMuted.Pix) {
			t.Errorf("monochrome closed folder should use the clean Folder() glyph in mode=%s", mode)
		}
		if bytes.Equal(muted.Pix, legacyClosed.Pix) {
			t.Errorf("closed folder should no longer render the inner horizontal bar in mode=%s", mode)
		}
	}
}

func TestFileTypeAndFolderReactiveUpdates(t *testing.T) {
	name := ui.NewSignal("main.go")
	open := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(4), s.Gap(4)).Children(func() {
			icons.DrawFileType(name, 16, theme.Tint{})
			icons.DrawFolder(open, 16, theme.Tint{})
		})
	}, testkit.WithSize(48, 32), testkit.WithMode(theme.AppearanceLight))

	initial := testkit.CloneRGBA(h.Image())
	name.Set("notes.txt")
	h.Frame()
	if bytes.Equal(initial.Pix, h.Image().Pix) {
		t.Fatal("reactive DrawFileType did not update glyph on filename change")
	}
	afterName := testkit.CloneRGBA(h.Image())

	open.Set(true)
	h.Frame()
	if bytes.Equal(afterName.Pix, h.Image().Pix) {
		t.Fatal("reactive DrawFolder did not update contour on open toggle")
	}
	afterOpen := testkit.CloneRGBA(h.Image())

	h.SetMode(theme.AppearanceDark)
	if bytes.Equal(afterOpen.Pix, h.Image().Pix) {
		t.Fatal("DrawFileType/DrawFolder did not follow scoped theme change")
	}
}

func TestFileTypeAndFolderTintConcentrations(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})

		// File type: 0% monochrome, unset default (40%), explicit 40%, 100% vivid.
		mono := renderFileIcon(t, mode, func() { icons.DrawFileType("main.go", 16, theme.TintPercent(0)) })
		def := renderFileIcon(t, mode, func() { icons.DrawFileType("main.go", 16, theme.Tint{}) })
		explicit40 := renderFileIcon(t, mode, func() {
			icons.DrawFileType("main.go", 16, theme.TintPercent(theme.DefaultTintPercent))
		})
		vivid := renderFileIcon(t, mode, func() { icons.DrawFileType("main.go", 16, theme.TintPercent(100)) })

		if !bytes.Equal(def.Pix, explicit40.Pix) {
			t.Errorf("%s: unset file tint should equal explicit %g%%", mode, theme.DefaultTintPercent)
		}
		if bytes.Equal(mono.Pix, def.Pix) || bytes.Equal(def.Pix, vivid.Pix) || bytes.Equal(mono.Pix, vivid.Pix) {
			t.Errorf("%s: 0%%, 40%%, and 100%% file icon tints must be visually distinct", mode)
		}

		// Unknown / plain-text files stay neutral at any tint concentration.
		txtMono := renderFileIcon(t, mode, func() { icons.DrawFileType("notes.txt", 16, theme.TintPercent(0)) })
		txtVivid := renderFileIcon(t, mode, func() { icons.DrawFileType("notes.txt", 16, theme.TintPercent(100)) })
		if !bytes.Equal(txtMono.Pix, txtVivid.Pix) {
			t.Errorf("%s: plain text icon should stay neutral across tint concentrations", mode)
		}

		// Folder: closed and open contours, 0% / 40% / 100% tint progression.
		fMono := renderFileIcon(t, mode, func() { icons.DrawFolder(true, 16, theme.TintPercent(0)) })
		fDef := renderFileIcon(t, mode, func() { icons.DrawFolder(true, 16, theme.Tint{}) })
		fVivid := renderFileIcon(t, mode, func() { icons.DrawFolder(true, 16, theme.TintPercent(100)) })
		fClosedDef := renderFileIcon(t, mode, func() { icons.DrawFolder(false, 16, theme.Tint{}) })
		if bytes.Equal(fMono.Pix, fDef.Pix) || bytes.Equal(fDef.Pix, fVivid.Pix) || bytes.Equal(fClosedDef.Pix, fDef.Pix) {
			t.Errorf("%s: folder open/closed states and 0%%/40%%/100%% tints must be distinct", mode)
		}

		// FileTypePalette matches standalone DrawFileType/DrawFolder bit-for-bit,
		// and a zero-value palette falls back cleanly.
		pal := icons.NewFileTypePalette(app.TokensPtr(), app.TokensPtr().Text.Muted)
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
			got := renderFileIcon(t, mode, func() { pal.DrawFile(tc.name, 16, tc.tint) })
			if !bytes.Equal(got.Pix, tc.want.Pix) {
				t.Errorf("%s: FileTypePalette.DrawFile(%q, %v) diverged from DrawFileType", mode, tc.name, tc.tint)
			}
			gotZero := renderFileIcon(t, mode, func() { zeroPal.DrawFile(tc.name, 16, tc.tint) })
			if !bytes.Equal(gotZero.Pix, tc.want.Pix) {
				t.Errorf("%s: zero FileTypePalette.DrawFile(%q, %v) diverged from DrawFileType", mode, tc.name, tc.tint)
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
			got := renderFileIcon(t, mode, func() { pal.DrawFolder(tc.open, 16, tc.tint) })
			if !bytes.Equal(got.Pix, tc.want.Pix) {
				t.Errorf("%s: FileTypePalette.DrawFolder(%t, %v) diverged from DrawFolder", mode, tc.open, tc.tint)
			}
			gotZero := renderFileIcon(t, mode, func() { zeroPal.DrawFolder(tc.open, 16, tc.tint) })
			if !bytes.Equal(gotZero.Pix, tc.want.Pix) {
				t.Errorf("%s: zero FileTypePalette.DrawFolder(%t, %v) diverged from DrawFolder", mode, tc.open, tc.tint)
			}
		}
	}
}

func TestFileTypeNamedValuesAndAsyncInputs(t *testing.T) {
	type fileName string
	type folderOpen bool

	wantGo := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("main.go", 16, theme.Tint{}) })
	gotNamedGo := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType(fileName("main.go"), 16, theme.Tint{}) })
	if !bytes.Equal(gotNamedGo.Pix, wantGo.Pix) {
		t.Fatal("DrawFileType dropped named string type instead of matching Go file mark")
	}

	wantOpen := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFolder(true, 16, theme.Tint{}) })
	gotNamedOpen := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFolder(folderOpen(true), 16, theme.Tint{}) })
	if !bytes.Equal(gotNamedOpen.Pix, wantOpen.Pix) {
		t.Fatal("DrawFolder dropped named bool type instead of rendering open folder")
	}

	// Async string and bool inputs start pending and transition cleanly when ready.
	releaseFile := make(chan string, 1)
	releaseOpen := make(chan bool, 1)
	hFile := testkit.New(t, func() {
		asyncName := ui.NewAsync[struct{}, string](nil, func(_ context.Context, _ struct{}) (string, error) {
			return <-releaseFile, nil
		})
		ui.Row().Style(s.Padding(4)).Children(func() {
			icons.DrawFileType(asyncName, 16, theme.Tint{})
		})
	}, testkit.WithSize(32, 32), testkit.WithMode(theme.AppearanceLight))
	releaseFile <- "main.go"
	testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
		if hFile.FrameRequested() {
			hFile.Frame()
		}
		return bytes.Equal(hFile.Image().Pix, wantGo.Pix)
	})
	hFile.Close()

	hFolder := testkit.New(t, func() {
		asyncOpen := ui.NewAsync[struct{}, bool](nil, func(_ context.Context, _ struct{}) (bool, error) {
			return <-releaseOpen, nil
		})
		ui.Row().Style(s.Padding(4)).Children(func() {
			icons.DrawFolder(asyncOpen, 16, theme.Tint{})
		})
	}, testkit.WithSize(32, 32), testkit.WithMode(theme.AppearanceLight))
	releaseOpen <- true
	testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
		if hFolder.FrameRequested() {
			hFolder.Frame()
		}
		return bytes.Equal(hFolder.Image().Pix, wantOpen.Pix)
	})
	hFolder.Close()
}

func TestFileTypeSymbolicPaletteMixAndThemeSwitch(t *testing.T) {
	mode := ui.NewSignal(theme.AppearanceLight)

	// Build a FileTypePalette using unresolved symbolic s.Palette colors and
	// zero Native theme; 0.5 tint must resolve against the scoped native theme
	// rather than mixing symbolic RGB=(0,0,0) as black.
	var symTok theme.Tokens
	symTok.Accent.Teal.Mark = s.Palette.Accent
	symTok.Accent.Amber.Mark = s.Palette.Accent
	symPal := icons.NewFileTypePalette(&symTok, s.Palette.TextMuted)

	h := testkit.New(t, func() {
		theme.Adopt(mode)
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(20, 22, 26)), s.Padding(4)).Children(func() {
			symPal.DrawFolder(true, 16, theme.TintPercent(50))
		})
	}, testkit.WithSize(32, 32), testkit.WithoutTheme())

	renderExpected := func(m theme.AppearanceMode) *image.RGBA {
		tok := theme.Resolve(m, false)
		resolvedAccent := tok.Native.Resolve(s.Palette.Accent)
		resolvedMuted := tok.Native.Resolve(s.Palette.TextMuted)
		mixed := resolvedMuted.MixOklab(resolvedAccent, 0.5)
		ref := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(20, 22, 26)), s.Padding(4)).Children(func() {
				var concreteTok theme.Tokens
				concreteTok.Accent.Amber.Mark = mixed
				concretePal := icons.NewFileTypePalette(&concreteTok, mixed)
				concretePal.DrawFolder(true, 16, theme.TintPercent(100))
			})
		}, testkit.WithSize(32, 32), testkit.WithoutTheme())
		img := testkit.CloneRGBA(ref.Image())
		ref.Close()
		return img
	}

	wantLight := renderExpected(theme.AppearanceLight)
	if !bytes.Equal(h.Image().Pix, wantLight.Pix) {
		t.Fatal("symbolic palette 0.5 tint in Light theme did not match resolved Oklab mix")
	}

	mode.Set(theme.AppearanceDark)
	h.Frame()
	wantDark := renderExpected(theme.AppearanceDark)
	if !bytes.Equal(h.Image().Pix, wantDark.Pix) {
		t.Fatal("symbolic palette 0.5 tint after Light -> Dark switch did not match Dark resolved Oklab mix")
	}
	if bytes.Equal(wantLight.Pix, wantDark.Pix) {
		t.Fatal("expected Light and Dark symbolic palette mixes to differ")
	}

	// Nil tokens safely fall back to default Light tokens.
	nilPal := icons.NewFileTypePalette(nil, s.Color{})
	wantNil := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("main.go", 16, theme.Tint{}) })
	gotNil := renderFileIcon(t, theme.AppearanceLight, func() { nilPal.DrawFile("main.go", 16, theme.Tint{}) })
	if !bytes.Equal(gotNil.Pix, wantNil.Pix) {
		t.Fatal("NewFileTypePalette(nil, zero) diverged from default Light DrawFileType")
	}
}

func TestFileTypePaletteRebuildsMissingNativeTheme(t *testing.T) {
	var marks theme.Tokens
	marks.Accent.Amber.Mark = s.Palette.Focus
	pal := icons.NewFileTypePalette(&marks, s.Palette.Text)
	render := func(snapshot *theme.Tokens) *image.RGBA {
		return renderFileIcon(t, theme.AppearanceLight, func() {
			theme.WithTokens(ui.NewSignal(snapshot), func() { pal.DrawFolder(true, 16, theme.TintPercent(100)) })
		})
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{true, false} {
			tok := theme.Resolve(mode, hc)
			copyTok := *tok
			copyTok.Native = nil
			if !bytes.Equal(render(tok).Pix, render(&copyTok).Pix) {
				t.Errorf("missing native fallback changed the folder mark in %s, high contrast=%t", mode, hc)
			}
		}
	}
}
