package testkit

import (
	"fmt"
	"image"
	"image/color"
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

// ForEachMode runs fn as a subtest for each of the three default appearance
// modes (Light, Dark, and pure-black OLED).
func ForEachMode(t *testing.T, fn func(t *testing.T, mode theme.AppearanceMode)) {
	t.Helper()
	if fn == nil {
		t.Fatal("testkit: ForEachMode requires a non-nil callback")
	}
	for _, ac := range StandardAppearances() {
		mode := ac.Opts.Mode
		t.Run(ac.Name, func(t *testing.T) {
			fn(t, mode)
		})
	}
}

// PeakContrast returns the maximum WCAG contrast ratio among pixels inside r
// (in pixel coordinates) of img measured against bg.
func PeakContrast(img image.Image, r ui.Rect, bg color.RGBA) float64 {
	return peakContrastInset(img, r, bg, 0)
}

func peakContrastInset(img image.Image, r ui.Rect, bg color.RGBA, insetPx int) float64 {
	rgba := ToRGBA(img)
	if rgba == nil {
		return 0
	}
	var clip image.Rectangle
	if insetPx > 0 {
		if r.W <= 0 || r.H <= 0 {
			return 0
		}
		x0, y0 := int(r.X)+insetPx, int(r.Y)+insetPx
		x1, y1 := int(r.X+r.W)-insetPx, int(r.Y+r.H)-insetPx
		if x0 >= x1 || y0 >= y1 {
			return 0
		}
		clip = image.Rect(x0, y0, x1, y1).Intersect(rgba.Bounds())
	} else {
		clip = pixelClip(rgba.Bounds(), r)
	}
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

// PixelRect converts window DIP rect r to physical pixel coordinates using the
// harness's window scale factor.
func (h *Harness) PixelRect(r ui.Rect) ui.Rect {
	return h.pixelRect(r)
}

func (h *Harness) pixelRect(r ui.Rect) ui.Rect {
	scale := h.windowScale()
	return ui.Rect{
		X: r.X * scale,
		Y: r.Y * scale,
		W: r.W * scale,
		H: r.H * scale,
	}
}

// TextContrastOptions configures text contrast verification in
// AssertTextContrastWith. Zero values use standard defaults.
type TextContrastOptions struct {
	// MinRatio is the required minimum WCAG contrast ratio. Non-positive values
	// default to theme.ContrastNormalText.
	MinRatio float64
	// InsetPx shrinks the sampled pixel rectangle inward by InsetPx physical
	// pixels on all four sides (for example InsetPx: 1 to exclude surrounding
	// borders on compact keycaps or badges).
	InsetPx int
}

// AssertTextContrast locates the rendered text label inside h and verifies that
// its strongest pixel achieves at least minRatio contrast against bg. When
// minRatio <= 0, theme.ContrastNormalText is used.
func AssertTextContrast(t testing.TB, h *Harness, label string, bg color.RGBA, minRatio float64) {
	t.Helper()
	assertTextContrastWith(t, h, label, bg, TextContrastOptions{MinRatio: minRatio})
}

// AssertTextContrast locates label and verifies that its strongest rendered
// pixel achieves at least minRatio contrast against bg (defaulting to
// theme.ContrastNormalText when minRatio <= 0).
func (h *Harness) AssertTextContrast(label string, bg color.RGBA, minRatio float64) {
	h.t.Helper()
	assertTextContrastWith(h.t, h, label, bg, TextContrastOptions{MinRatio: minRatio})
}

// AssertTextContrastWith locates label and verifies that its strongest rendered
// pixel achieves the configured minimum WCAG contrast against bg, optionally
// insetting the sampled pixel bounds by opts.InsetPx physical pixels.
func AssertTextContrastWith(t testing.TB, h *Harness, label string, bg color.RGBA, opts TextContrastOptions) {
	t.Helper()
	assertTextContrastWith(t, h, label, bg, opts)
}

// AssertTextContrastWith locates label and verifies that its strongest rendered
// pixel achieves the configured minimum WCAG contrast against bg, optionally
// insetting the sampled pixel bounds by opts.InsetPx physical pixels.
func (h *Harness) AssertTextContrastWith(label string, bg color.RGBA, opts TextContrastOptions) {
	h.t.Helper()
	assertTextContrastWith(h.t, h, label, bg, opts)
}

func assertTextContrastWith(t testing.TB, h *Harness, label string, bg color.RGBA, opts TextContrastOptions) {
	t.Helper()
	minRatio := opts.MinRatio
	if minRatio <= 0 {
		minRatio = theme.ContrastNormalText
	}
	r, ok := h.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("testkit: AssertTextContrast: missing text %q", label)
	}
	peak := peakContrastInset(h.Image(), h.pixelRect(r), bg, opts.InsetPx)
	if peak < minRatio {
		t.Errorf("testkit: text %q peak contrast = %.2f, want >= %.2f (bg=%v, insetPx=%d)", label, peak, minRatio, bg, opts.InsetPx)
	}
}

// AssertOuterFocusRing verifies that a focused control at DIP rect r renders
// its control border at d=0, canvas gap across 1..gap, focus ring across
// gap+1..gap+width, and outer canvas at gap+width+1 along all four edge
// midpoints at scale. When scale <= 0, the harness's effective pixel scale is
// used.
func AssertOuterFocusRing(t testing.TB, h *Harness, r ui.Rect, scale float32) {
	t.Helper()
	assertOuterFocusRing(t, h, r, scale)
}

// AssertOuterFocusRing verifies the outer focus ring geometry around DIP rect r
// at scale (using the harness's effective pixel scale when scale <= 0).
func (h *Harness) AssertOuterFocusRing(r ui.Rect, scale float32) {
	h.t.Helper()
	assertOuterFocusRing(h.t, h, r, scale)
}

func assertOuterFocusRing(t testing.TB, h *Harness, r ui.Rect, scale float32) {
	t.Helper()
	if h.Tokens() == nil {
		t.Fatal("testkit: AssertOuterFocusRing requires an adopted theme")
	}
	tok := h.Tokens().Peek()
	img := h.Image()
	if img == nil {
		t.Fatal("testkit: AssertOuterFocusRing: nil framebuffer image")
	}
	if scale <= 0 {
		scale = h.windowScale()
	}
	left, top := int(r.X*scale), int(r.Y*scale)
	right, bottom := int((r.X+r.W)*scale), int((r.Y+r.H)*scale)
	cx, cy := (left+right)/2, (top+bottom)/2
	check := func(x, y int, want s.Color) {
		t.Helper()
		wantRGBA := ColorFromStyle(want)
		if got := img.RGBAAt(x, y); got != wantRGBA {
			t.Errorf("testkit: outer focus ring pixel (%d,%d) = %v, want %v around %v (scale=%g)", x, y, got, wantRGBA, r, scale)
		}
	}
	gap, width := int(tok.Focus.Offset*scale), int(tok.Focus.Width*scale)
	for d := 0; d <= gap+width+1; d++ {
		want := tok.Surface.Canvas
		if d == 0 {
			want = tok.Border.Control
		} else if d > gap && d <= gap+width {
			want = tok.Focus.Ring
		}
		check(cx, top-d, want)
		check(cx, bottom-1+d, want)
		check(left-d, cy, want)
		check(right-1+d, cy, want)
	}
}

// AssertSingleRingInputFocus verifies that a focused framed input at DIP rect r
// paints its single-ring focus border flush along all four edges (inward from r)
// at scale with pure Canvas pixels immediately outside r (no outer gap ring).
func AssertSingleRingInputFocus(t testing.TB, h *Harness, r ui.Rect, scale float32) {
	t.Helper()
	assertSingleRingInputFocus(t, h, r, scale)
}

// AssertInsetFocusRing verifies that a focused control at DIP rect r paints
// its inset Focus.Ring along all four edge midpoints inside r.
func AssertInsetFocusRing(t testing.TB, h *Harness, r ui.Rect) {
	t.Helper()
	assertInsetFocusRing(t, h, r)
}

// AssertInsetFocusRing verifies that a focused control at DIP rect r paints
// its inset Focus.Ring along all four edge midpoints inside r.
func (h *Harness) AssertInsetFocusRing(r ui.Rect) {
	h.t.Helper()
	assertInsetFocusRing(h.t, h, r)
}

func assertInsetFocusRing(t testing.TB, h *Harness, r ui.Rect) {
	t.Helper()
	if h.Tokens() == nil {
		t.Fatal("testkit: AssertInsetFocusRing requires an adopted theme")
	}
	tok := h.Tokens().Peek()
	img := h.Image()
	if img == nil {
		t.Fatal("testkit: AssertInsetFocusRing: nil framebuffer image")
	}
	ringBand := max(tok.Focus.Width, 2) + 4
	for _, side := range []struct {
		name string
		area ui.Rect
	}{
		{"top", ui.Rect{X: r.X + r.W/2 - 6, Y: r.Y, W: 12, H: ringBand}},
		{"bottom", ui.Rect{X: r.X + r.W/2 - 6, Y: r.Y + r.H - ringBand, W: 12, H: ringBand}},
		{"left", ui.Rect{X: r.X, Y: r.Y + r.H/2 - 6, W: ringBand, H: 12}},
		{"right", ui.Rect{X: r.X + r.W - ringBand, Y: r.Y + r.H/2 - 6, W: ringBand, H: 12}},
	} {
		if !AreaHasColor(img, h.pixelRect(side.area), tok.Focus.Ring, 2) {
			t.Errorf("testkit: inset Focus.Ring %v missing on %s edge %v of %v", tok.Focus.Ring, side.name, side.area, r)
		}
	}
}

func assertSingleRingInputFocus(t testing.TB, h *Harness, r ui.Rect, scale float32) {
	t.Helper()
	if h.Tokens() == nil {
		t.Fatal("testkit: AssertSingleRingInputFocus requires an adopted theme")
	}
	tok := h.Tokens().Peek()
	img := h.Image()
	if img == nil {
		t.Fatal("testkit: AssertSingleRingInputFocus: nil framebuffer image")
	}
	if scale <= 0 {
		scale = h.windowScale()
	}
	left, top := int(r.X*scale), int(r.Y*scale)
	right, bottom := int((r.X+r.W)*scale), int((r.Y+r.H)*scale)
	cx, cy := (left+right)/2, (top+bottom)/2
	check := func(x, y int, want s.Color) {
		t.Helper()
		wantRGBA := ColorFromStyle(want)
		if got := img.RGBAAt(x, y); got != wantRGBA {
			t.Errorf("testkit: single-ring input focus pixel (%d,%d) = %v, want %v around %v (scale=%g)", x, y, got, wantRGBA, r, scale)
		}
	}
	focusW := max(tok.Focus.Width, theme.BorderWidthStrong)
	width := int(focusW * scale)
	for d := 0; d < width; d++ {
		check(cx, top+d, tok.Focus.Ring)
		check(cx, bottom-1-d, tok.Focus.Ring)
		check(left+d, cy, tok.Focus.Ring)
		check(right-1-d, cy, tok.Focus.Ring)
	}
	outerSpan := int((tok.Focus.Offset + focusW + 1) * scale)
	for d := 1; d <= outerSpan; d++ {
		check(cx, top-d, tok.Surface.Canvas)
		check(cx, bottom-1+d, tok.Surface.Canvas)
		check(left-d, cy, tok.Surface.Canvas)
		check(right-1+d, cy, tok.Surface.Canvas)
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

// DarkMenuAppearances covers each dark palette, contrast setting and panel material.
func DarkMenuAppearances() []AppearanceCase {
	var cases []AppearanceCase
	for _, preset := range theme.PresetsFor(theme.AppearanceDark) {
		for _, hc := range []bool{false, true} {
			for _, material := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
				cases = append(cases, AppearanceCase{
					Name: fmt.Sprintf("%s/hc=%t/material=%d", preset.Name, hc, material),
					Opts: theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: preset.ID, HighContrast: hc, PanelMaterial: material},
				})
			}
		}
	}
	return cases
}
