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
	background := theme.PaletteFor(parent).Inset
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
			red, green := false, false
			newX, newY := 301, 20
			if tc.layout == editor.DiffUnified {
				newX, newY = 1, 41
			}
			for y := 20; y < 40; y++ {
				for x := 1; x < 44; x++ {
					old, new := img.RGBAAt(x, y), img.RGBAAt(newX+x-1, newY+y-20)
					red = red || int(old.R) > 2*int(old.G) && old.R > 120
					green = green || new.G > new.R && new.G > 120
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
