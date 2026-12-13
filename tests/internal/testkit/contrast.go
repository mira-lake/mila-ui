package testkit

import (
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AppearanceCase pairs a subtest label with a canonical AppearanceOptions value.
type AppearanceCase struct {
	Name string
	Opts theme.AppearanceOptions
}

// StandardAppearances returns the canonical Light, Dark, and pure-black OLED
// appearance cases.
func StandardAppearances() []AppearanceCase {
	return []AppearanceCase{
		{Name: "light", Opts: theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{Name: "dark", Opts: theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{Name: "black", Opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
	}
}

// ContrastAppearances returns the canonical Light, Dark, pure-black OLED, and
// HighContrast appearance cases for WCAG contrast verification.
func ContrastAppearances() []AppearanceCase {
	return []AppearanceCase{
		{Name: "light", Opts: theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{Name: "dark", Opts: theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{Name: "black", Opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{Name: "high-contrast", Opts: theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
	}
}

// PeakContrast returns the maximum WCAG contrast ratio among pixels inside r
// (in pixel coordinates) of img measured against bg.
func PeakContrast(img image.Image, r ui.Rect, bg color.RGBA) float64 {
	rgba := ToRGBA(img)
	if rgba == nil {
		return 0
	}
	clip := image.Rect(
		int(math.Floor(float64(r.X))),
		int(math.Floor(float64(r.Y))),
		int(math.Ceil(float64(r.X+r.W))),
		int(math.Ceil(float64(r.Y+r.H))),
	).Intersect(rgba.Bounds())
	if clip.Empty() {
		return 0
	}
	bgColor := s.RGB(bg.R, bg.G, bg.B)
	peak := 1.0
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		for x := clip.Min.X; x < clip.Max.X; x++ {
			p := rgba.RGBAAt(x, y)
			ratio := theme.ContrastRatio(s.RGB(p.R, p.G, p.B), bgColor)
			if ratio > peak {
				peak = ratio
			}
		}
	}
	return peak
}

func (h *Harness) pixelRect(r ui.Rect) ui.Rect {
	img := h.Image()
	if img == nil || h.ctx == nil {
		return r
	}
	sz := ui.Untrack(func() ui.Size { return h.ctx.Size().Peek() })
	if sz.Width <= 0 || sz.Height <= 0 {
		return r
	}
	sx := float32(img.Bounds().Dx()) / sz.Width
	sy := float32(img.Bounds().Dy()) / sz.Height
	if sx <= 0 {
		sx = 1
	}
	if sy <= 0 {
		sy = 1
	}
	return ui.Rect{
		X: r.X * sx,
		Y: r.Y * sy,
		W: r.W * sx,
		H: r.H * sy,
	}
}

// AssertTextContrast locates the rendered text label inside h and verifies that
// its strongest pixel achieves at least minRatio contrast against bg. When
// minRatio <= 0, theme.ContrastNormalText is used.
func AssertTextContrast(t testing.TB, h *Harness, label string, bg color.RGBA, minRatio float64) {
	t.Helper()
	assertTextContrast(t, h, label, bg, minRatio)
}

// AssertTextContrast locates label and verifies that its strongest rendered
// pixel achieves at least minRatio contrast against bg (defaulting to
// theme.ContrastNormalText when minRatio <= 0).
func (h *Harness) AssertTextContrast(label string, bg color.RGBA, minRatio float64) {
	h.t.Helper()
	assertTextContrast(h.t, h, label, bg, minRatio)
}

func assertTextContrast(t testing.TB, h *Harness, label string, bg color.RGBA, minRatio float64) {
	t.Helper()
	if minRatio <= 0 {
		minRatio = theme.ContrastNormalText
	}
	r, ok := h.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("testkit: AssertTextContrast: missing text %q", label)
	}
	peak := PeakContrast(h.Image(), h.pixelRect(r), bg)
	if peak < minRatio {
		t.Errorf("testkit: text %q peak contrast = %.2f, want >= %.2f (bg=%v)", label, peak, minRatio, bg)
	}
}

// AssertLiveThemeSwitch cycles h live across Light, Dark, and pure-black OLED
// modes and asserts that each mode paints distinct pixels inside probeRect
// (or the full framebuffer when probeRect is nil).
func AssertLiveThemeSwitch(t testing.TB, h *Harness, probeRect func() ui.Rect) {
	t.Helper()
	assertLiveThemeSwitch(t, h, probeRect)
}

// AssertLiveThemeSwitch cycles the harness live across Light, Dark, and
// pure-black OLED modes and asserts that each mode paints distinct pixels
// inside probeRect (or the full framebuffer when probeRect is nil).
func (h *Harness) AssertLiveThemeSwitch(probeRect func() ui.Rect) {
	h.t.Helper()
	assertLiveThemeSwitch(h.t, h, probeRect)
}

func assertLiveThemeSwitch(t testing.TB, h *Harness, probeRect func() ui.Rect) {
	t.Helper()
	type captured struct {
		name string
		img  *image.RGBA
	}
	var snaps []captured
	for _, ac := range StandardAppearances() {
		h.SetMode(ac.Opts.Mode)
		h.Frame()
		snap := h.SnapshotRGBA()
		if probeRect != nil {
			r := probeRect()
			if r.W <= 0 || r.H <= 0 {
				t.Fatalf("testkit: AssertLiveThemeSwitch(%s): empty probe rect %+v", ac.Name, r)
			}
			snap = CropRGBA(snap, h.pixelRect(r))
		}
		for _, prev := range snaps {
			if ImagesEqual(prev.img, snap) {
				t.Errorf("testkit: live theme switch %q rendered identical pixels to %q", ac.Name, prev.name)
			}
		}
		snaps = append(snaps, captured{name: ac.Name, img: snap})
	}
}
