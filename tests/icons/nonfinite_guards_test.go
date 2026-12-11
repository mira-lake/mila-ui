package icons_test

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnimatedIconsNonFinitePhaseProgressAndRect(t *testing.T) {
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))
	ink := s.RGB(235, 240, 248)

	blank := renderIconImage(t, 32, func(*ui.Painter, ui.Rect) {})

	for _, name := range icons.AnimatedNames() {
		anim, ok := icons.AnimatedByName(name)
		if !ok || anim == nil {
			t.Fatalf("missing animated icon %q", name)
		}
		for _, bad := range []float32{nan, pinf, ninf} {
			if d := anim.SettleDuration(bad); d != 0 {
				t.Fatalf("%s SettleDuration(%v) = %v, want 0", name, bad, d)
			}
		}

		// Non-finite or non-positive rects must be clean no-ops.
		badRects := []ui.Rect{
			{X: nan, Y: 0, W: 24, H: 24},
			{X: 0, Y: pinf, W: 24, H: 24},
			{X: 0, Y: 0, W: nan, H: 24},
			{X: 0, Y: 0, W: 24, H: pinf},
			{X: 0, Y: 0, W: ninf, H: 24},
			{X: 0, Y: 0, W: 0, H: 24},
			{X: 0, Y: 0, W: 24, H: -4},
		}
		for _, br := range badRects {
			gotPaint := renderIconImage(t, 32, func(p *ui.Painter, _ ui.Rect) {
				anim.Paint(p, br, ink, 0.35, false)
			})
			if !bytes.Equal(blank.Pix, gotPaint.Pix) {
				t.Fatalf("%s Paint with invalid rect %+v drew pixels", name, br)
			}
			gotSettle := renderIconImage(t, 32, func(p *ui.Painter, _ ui.Rect) {
				anim.PaintSettle(p, br, ink, 0.35, 0.5)
			})
			if !bytes.Equal(blank.Pix, gotSettle.Pix) {
				t.Fatalf("%s PaintSettle with invalid rect %+v drew pixels", name, br)
			}
		}

		restPaint := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
			anim.Paint(p, r, ink, 0, false)
		})
		restHover := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
			anim.Paint(p, r, ink, 0, true)
		})
		restSettle := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
			anim.PaintSettle(p, r, ink, 0.5, 1)
		})

		for _, bad := range []float32{nan, pinf, ninf} {
			got := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
				anim.Paint(p, r, ink, bad, false)
			})
			if !bytes.Equal(restPaint.Pix, got.Pix) {
				t.Fatalf("%s Paint(phase=%v, hover=false) did not match rest pose", name, bad)
			}
			gotH := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
				anim.Paint(p, r, ink, bad, true)
			})
			if !bytes.Equal(restHover.Pix, gotH.Pix) {
				t.Fatalf("%s Paint(phase=%v, hover=true) did not match hover rest pose", name, bad)
			}
			gotS1 := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
				anim.PaintSettle(p, r, ink, bad, 0.4)
			})
			if !bytes.Equal(restSettle.Pix, gotS1.Pix) {
				t.Fatalf("%s PaintSettle(fromPhase=%v, progress=0.4) did not match rest pose", name, bad)
			}
			gotS2 := renderIconImage(t, 32, func(p *ui.Painter, r ui.Rect) {
				anim.PaintSettle(p, r, ink, 0.4, bad)
			})
			if !bytes.Equal(restSettle.Pix, gotS2.Pix) {
				t.Fatalf("%s PaintSettle(fromPhase=0.4, progress=%v) did not match rest pose", name, bad)
			}
		}
	}
}

func TestFileTypeAndFolderNonFiniteSizeFallback(t *testing.T) {
	badSizes := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -8}

	wantGo := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("main.go", 16, theme.Tint{}) })
	wantTxt := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("notes.txt", 16, theme.Tint{}) })
	wantFolder := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFolder(true, 16, theme.Tint{}) })

	for _, bad := range badSizes {
		gotGo := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("main.go", bad, theme.Tint{}) })
		if !bytes.Equal(wantGo.Pix, gotGo.Pix) {
			t.Fatalf("DrawFileType(main.go, %v) did not fall back to 16 DIP", bad)
		}
		gotTxt := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFileType("notes.txt", bad, theme.Tint{}) })
		if !bytes.Equal(wantTxt.Pix, gotTxt.Pix) {
			t.Fatalf("DrawFileType(notes.txt, %v) did not fall back to 16 DIP", bad)
		}
		gotFolder := renderFileIcon(t, theme.AppearanceLight, func() { icons.DrawFolder(true, bad, theme.Tint{}) })
		if !bytes.Equal(wantFolder.Pix, gotFolder.Pix) {
			t.Fatalf("DrawFolder(open, %v) did not fall back to 16 DIP", bad)
		}
	}
}
