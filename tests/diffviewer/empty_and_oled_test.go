package diffviewer_test

import (
	"image/color"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerEmptyOverlayCoversSplitDivider(t *testing.T) {
	state := &editor.DiffState{
		Old:    editor.NewBuffer(""),
		New:    editor.NewBuffer(""),
		Layout: editor.DiffSplit,
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		diffviewer.DiffViewer(state, diffviewer.Options{
			Title:      prop.Str("Empty comparison"),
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
	tt := tester(t, func() {
		ui.Current().SetTheme(blackApp.Theme)
		diffviewer.DiffViewer(state, diffviewer.Options{
			Title:      prop.Str("Folded diff"),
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

func TestDiffViewerNoBackgroundPreservesColoredParent(t *testing.T) {
	parentBg := st.RGB(28, 66, 94)
	wantParent := color.RGBA{R: parentBg.R, G: parentBg.G, B: parentBg.B, A: 255}
	transparentTheme := &editor.Theme{
		Background: st.RGBA(1, 0, 0, 0),
		Text:       st.RGB(235, 240, 246),
		Added:      st.RGB(80, 200, 120),
		Deleted:    st.RGB(230, 90, 90),
		Modified:   st.RGB(90, 160, 240),
	}

	t.Run("empty-diff-overlay", func(t *testing.T) {
		state := &editor.DiffState{
			Old:          editor.NewBuffer(""),
			New:          editor.NewBuffer(""),
			Layout:       editor.DiffSplit,
			NoBackground: true,
		}
		var view ui.Element

		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(true))

			ui.Column().Style(st.Size(st.Fill)).Style(st.Background(parentBg)).Style(st.Padding(12)).Children(func() {
				diffviewer.DiffViewer(state, diffviewer.Options{
					Height:     220,
					HideHeader: true,
					HideStatus: true,
					Theme:      transparentTheme,
				}).Ref(&view)
			})
		}, 600, 260)
		bounds := view.Bounds()
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		// Corners of the empty overlay must show the colored parent, not opaque theme.Background.
		for _, pt := range [][2]int{
			{int(bounds.X) + 16, int(bounds.Y) + 16},
			{int(bounds.X+bounds.W) - 16, int(bounds.Y+bounds.H) - 16},
		} {
			if got := img.RGBAAt(pt[0], pt[1]); got != wantParent {
				t.Fatalf("empty overlay painted opaque background at (%d,%d): got=%v want parent=%v", pt[0], pt[1], got, wantParent)
			}
		}
	})

	t.Run("empty-old-split-filler", func(t *testing.T) {
		state := &editor.DiffState{
			Old:          editor.NewBuffer(""),
			New:          editor.NewBuffer("package added\n\nconst Ready = true"),
			Layout:       editor.DiffSplit,
			NoBackground: true,
		}
		var view ui.Element

		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(true))

			ui.Column().Style(st.Size(st.Fill)).Style(st.Background(parentBg)).Style(st.Padding(12)).Children(func() {
				diffviewer.DiffViewer(state, diffviewer.Options{
					Height:     220,
					HideHeader: true,
					HideStatus: true,
					Theme:      transparentTheme,
				}).Ref(&view)
			})
		}, 640, 260)
		bounds := view.Bounds()
		for range 4 {
			tt.Frame()
		}
		top0 := float32(state.LineTop(editor.DiffNew, 0))
		top1 := float32(state.LineTop(editor.DiffNew, 1))
		lh := top1 - top0
		img := tt.Image()
		// Empty old left pane on row 1 must not paint an opaque background fill over parentBg.
		probeX := int(bounds.X + 80)
		probeY := int(bounds.Y + top0 + lh/2)
		// A native filler now starts on row one. Its diagonal hairlines
		// leave the unpainted pixels between them fully transparent.
		for y := probeY - 3; y <= probeY+3; y++ {
			clearPixels := 0
			for x := probeX; x < probeX+32; x++ {
				if img.RGBAAt(x, y) == wantParent {
					clearPixels++
				}
			}
			if clearPixels < 20 {
				t.Fatalf("empty-old filler obscured the parent on row %d: %d clear pixels", y, clearPixels)
			}
		}
	})
}
