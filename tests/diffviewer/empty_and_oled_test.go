package diffviewer_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerEmptyOverlayCoversSplitDivider(t *testing.T) {
	state := &editor.DiffState{
		Old:    editor.NewBuffer(""),
		New:    editor.NewBuffer(""),
		Layout: editor.DiffSplit,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		diffviewer.DiffViewer(c, state, diffviewer.Options{
			Title:      "Empty comparison",
			Height:     240,
			HideHeader: true,
			HideStatus: true,
		})
	}, 600, 260)
	tt.Frame()
	img := tt.Image()
	bg := img.RGBAAt(20, 20)
	midX := 300
	for _, y := range []int{16, 28, 212, 224} {
		for dx := -2; dx <= 2; dx++ {
			if got := img.RGBAAt(midX+dx, y); got != bg {
				t.Fatalf("split divider leaked through empty overlay at (%d,%d): got=%v want=%v", midX+dx, y, got, bg)
			}
		}
	}
}

func TestDiffViewerOLEDCollapsedSeparatorHasHairlineBorder(t *testing.T) {
	var oldLines, newLines []string
	for i := 1; i <= 30; i++ {
		line := "unchanged context line"
		if i == 1 || i == 30 {
			oldLines = append(oldLines, "old change")
			newLines = append(newLines, "new change")
		} else {
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
	}
	state := &editor.DiffState{
		Old:    editor.NewBuffer(strings.Join(oldLines, "\n")),
		New:    editor.NewBuffer(strings.Join(newLines, "\n")),
		Layout: editor.DiffSplit,
	}
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	wantBorder := blackApp.Tokens().Border.Hairline
	wantRGBA := color.RGBA{R: wantBorder.R, G: wantBorder.G, B: wantBorder.B, A: 255}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(blackApp.Theme)
		diffviewer.DiffViewer(c, state, diffviewer.Options{
			Title:      "Folded diff",
			Height:     300,
			HideHeader: true,
			HideStatus: true,
		})
	}, 640, 320)
	tt.SetLocale("en")
	tt.Frame()
	var sepBounds ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleGroup && strings.Contains(a.Name, "unmodified") {
			sepBounds = a.Bounds
			break
		}
	}
	if sepBounds.H <= 0 {
		t.Fatal("missing collapsed unmodified separator group")
	}
	img := tt.Image()
	foundBorder := false
	for x := int(sepBounds.X) + 12; x < int(sepBounds.X+sepBounds.W)-12; x++ {
		for y := int(sepBounds.Y) + 2; y <= int(sepBounds.Y)+6; y++ {
			if img.RGBAAt(x, y) == wantRGBA {
				foundBorder = true
				break
			}
		}
		if foundBorder {
			break
		}
	}
	if !foundBorder {
		t.Fatalf("OLED collapsed separator missing hairline border (%v) within %+v", wantRGBA, sepBounds)
	}
}
