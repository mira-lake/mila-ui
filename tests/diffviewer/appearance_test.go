package diffviewer_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAutomaticBlackDiffRetainsNativeChangeCues(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	tok := theme.TokensFor(parent)
	background := tok.Surface.Inset
	surface := color.RGBA{R: background.R, G: background.G, B: background.B, A: 255}
	for _, tc := range []struct {
		name       string
		layout     editor.DiffLayout
		indicators editor.DiffIndicators
	}{
		{"split bars", editor.DiffSplit, editor.DiffBars},
		{"unified bars", editor.DiffUnified, editor.DiffBars},
		{"split signs", editor.DiffSplit, editor.DiffClassic},
		{"unified signs", editor.DiffUnified, editor.DiffClassic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := editor.DiffState{
				Old:    editor.NewBuffer("package config\nvar timeout = 10\n"),
				New:    editor.NewBuffer("package config\nvar timeout = 30\n"),
				Inline: editor.DiffInlineChar, Layout: tc.layout, Indicators: tc.indicators,
			}
			for _, b := range []*editor.Buffer{d.Old, d.New} {
				b.SetLanguage(editor.LanguageNamed("go"))
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Height: 130, HideHeader: true, HideStatus: true})
			}, 600, 150)
			img := tt.Image()
			// Sample the blank right half of each changed row, away from the
			// glyphs, divider and scroll gutters.
			for _, p := range [][2]int{{245, 30}, {545, 30}, {545, 51}} {
				if got := img.RGBAAt(p[0], p[1]); got != surface {
					t.Errorf("row at %v = %v, want shared inset %v", p, got, background)
				}
			}
			// The narrow indicator regions still contain distinct deletion
			// and addition ink in both native modes. Include the signs after
			// the gutter when testing DiffClassic.
			matches := func(pixel color.RGBA, ink ui.Color) bool {
				// Antialiased glyphs over black retain the ink's channel ratios.
				peak := max(ink.R, ink.G, ink.B)
				coverage := float32(max(pixel.R, pixel.G, pixel.B)) / float32(peak)
				if coverage < .45 {
					return false
				}
				near := func(got, want uint8) bool {
					delta := float32(got) - float32(want)*coverage
					return delta >= -3 && delta <= 3
				}
				return near(pixel.R, ink.R) && near(pixel.G, ink.G) && near(pixel.B, ink.B)
			}
			red, green := false, false
			newX, newY := 301, 20
			if tc.layout == editor.DiffUnified {
				newX, newY = 1, 41
			}
			for y := 20; y < 40; y++ {
				for x := 1; x < 44; x++ {
					old, new := img.RGBAAt(x, y), img.RGBAAt(newX+x-1, newY+y-20)
					red = red || matches(old, tok.Diff.DeletedText)
					green = green || matches(new, tok.Diff.AddedText)
				}
			}
			if !red || !green {
				t.Errorf("native indicator ink missing: deletion %t, addition %t", red, green)
			}
			// The character highlight changes pixels only near the code.
			d.Inline = editor.DiffInlineNone
			tt.Frame()
			plain := tt.Image()
			changed := 0
			for y := 20; y < 65; y++ {
				for x := 1; x < 599; x++ {
					if img.RGBAAt(x, y) != plain.RGBAAt(x, y) {
						changed++
					}
				}
			}
			if changed == 0 || changed > 1200 {
				t.Errorf("intraline paint changed %d pixels, want localized change", changed)
			}
			// Selection still runs through the native editor and clipboard.
			focusNativeCode(t, tt, "New text")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if got := tt.Clipboard(); got != d.New.String() {
				t.Errorf("native text selection copied %q, want %q", got, d.New.String())
			}
		})
	}
}

func TestDiffTintFollowsAppearanceAndIndicatorMode(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	d := &editor.DiffState{}
	var o diffviewer.DiffViewerOptions
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		diffviewer.DiffViewer(c, d, o)
	}, 440, 400)
	check := func(name string, want bool) {
		t.Helper()
		tt.Frame()
		if d.NoBackground != want {
			t.Errorf("%s: native NoBackground = %t, want %t", name, d.NoBackground, want)
		}
	}
	check("automatic black", true)
	d.Indicators = editor.DiffNoIndicators
	check("background is the only line indicator", false)
	d.Indicators = editor.DiffClassic
	check("classic indicators", true)
	o.Theme = &editor.Theme{Background: ui.Hex("#020304")}
	check("explicit palette", false)
	if d.Theme != o.Theme {
		t.Fatal("explicit palette was replaced")
	}
	o.Theme = nil
	o.ColorMode = codeblock.CodeColorDark
	check("explicit dark", false)
	o.ColorMode = codeblock.CodeColorLight
	check("explicit light", false)
	o.ColorMode = codeblock.CodeColorAuto
	o.Style = codeblock.CodeStyleCatppuccin
	check("named style", false)
	o.Style = codeblock.CodeStyleMila
	d.NoBackground = true
	check("host-disabled tint", true)
	parent = theme.Theme(false)
	check("host-disabled tint on light", true)
	d.NoBackground = false
	check("host-restored tint on light", false)
}

func TestAutomaticBlackDiffReleasesLineTintOnUnmount(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var owned, host editor.DiffState
	host.NoBackground = true
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		if mounted {
			diffviewer.DiffViewer(c.Key("owned"), &owned, diffviewer.DiffViewerOptions{})
			diffviewer.DiffViewer(c.Key("host"), &host, diffviewer.DiffViewerOptions{})
		}
	}, 450, 440)
	if !owned.NoBackground {
		t.Fatal("automatic OLED appearance did not suppress line tint")
	}
	mounted = false
	for range 3 {
		tt.Frame()
	}
	if owned.NoBackground || !host.NoBackground {
		t.Fatalf("unmount left wrong tint preference: viewer-owned=%v host-owned=%v", owned.NoBackground, host.NoBackground)
	}
}

func TestDiffViewerSemanticMarkersAndExplicitHighContrastDiff(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, HighContrastDiff: true})
			d := &editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
			var o diffviewer.DiffViewerOptions
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				diffviewer.DiffViewer(c, d, o)
			}, 440, 400)
			diff := theme.DiffTokensFor(d.Theme.Background, mode, nil)
			if d.Theme.Added != diff.AddedText || d.Theme.Deleted != diff.DeletedText || d.Theme.Modified != diff.ModifiedText {
				t.Fatalf("managed native theme did not adopt diff marker tokens: %+v", d.Theme)
			}
			managed := d.Theme
			tt.Frame()
			if d.Theme != managed {
				t.Fatal("managed native diff rebuilt an unchanged palette")
			}
			o.Theme = app.Editor
			tt.Frame()
			if d.Theme != app.Editor || d.Theme.Added == managed.Added || d.Theme.Deleted == managed.Deleted {
				t.Fatal("explicit high-contrast diff palette was not adopted")
			}
			o.Theme = nil
			tt.Frame()
			if d.Theme.Added != diff.AddedText || d.Theme.Deleted != diff.DeletedText {
				t.Fatal("managed diff markers were not restored after removing the override")
			}
		})
	}
}
