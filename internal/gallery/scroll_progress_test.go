package gallery

import (
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScrollProgressGalleryRegistrationAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("ScrollProgress-01")
	if !ok {
		t.Fatal("missing ScrollProgress-01 catalog registration")
	}
	if entry.Index != 803 || entry.ID != "scroll-progress" || entry.EnglishName != "Scroll Progress" {
		t.Fatalf("unexpected ScrollProgress-01 identity: %+v", entry)
	}
	if !strings.Contains(catalogText("en", entry, "purpose"), " ") {
		t.Fatal("missing localized English purpose for ScrollProgress-01")
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ScrollProgress-01")
	*s.documentState().collapsed("go-code") = false
	tt := newGalleryTester(t, s.View, 1280, 960)

	wantCode := compiledExample("ScrollProgress-01")
	if detail := s.scrollProgressSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ScrollProgress-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	if !tt.HasText("scrollprogress.Scroll") || !tt.HasText("HideScrollbar: true") || !tt.HasText("Scrub:    true") {
		t.Fatal("initial ScrollProgress-01 usage snippet mismatch")
	}
	if !s.ScrollProgress.Form.HideScrollbar.Peek() || !s.ScrollProgress.Form.Scrub.Peek() || s.ScrollProgress.Form.RingSizeKey.Peek() != "22" {
		t.Fatalf("unexpected initial defaults: %+v", s.ScrollProgress.Form)
	}

	// Default Ring size is 22 DIP.
	ringNode, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("zh-Hans", "BackToTop"))
	if !ok || ringNode.Bounds.W != 22 || ringNode.Bounds.H != 22 {
		t.Fatalf("expected default 22 DIP Ring button, got ok=%v bounds=%+v", ok, ringNode.Bounds)
	}

	// Jump to 50% and verify the article scrolls and settles.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpMid"))
	tt.Advance(900 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y() <= 0 {
		t.Fatalf("JumpMid did not scroll article: Y=%v MaxY=%v", s.ScrollProgress.Form.Scroll.Y(), s.ScrollProgress.Form.Scroll.MaxY())
	}

	// Clicking the interactive Ring smoothly returns to top.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "BackToTop"))
	tt.Advance(2000 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y() != 0 {
		t.Fatalf("clicking Ring did not return article to top: Y=%v", s.ScrollProgress.Form.Scroll.Y())
	}

	// Switch Position to Right (vertical scrollbar replacement) and scrub the right edge directly.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "PosRight"))
	if s.ScrollProgress.Form.PositionKey.Peek() != "right" {
		t.Fatalf("failed to switch Position to Right: pos=%q", s.ScrollProgress.Form.PositionKey.Peek())
	}
	barNode, ok := tt.AccessByRole(ui.RoleProgress, scrollProgressCopy("zh-Hans", "RingPassiveLabel"))
	if !ok || barNode.Bounds.W != 10 {
		t.Fatalf("expected 10 DIP vertical Right scrub hit target, got ok=%v bounds=%+v", ok, barNode.Bounds)
	}
	midX := barNode.Bounds.X + barNode.Bounds.W/2
	midY := barNode.Bounds.Y + barNode.Bounds.H*0.5
	tt.Press(ui.Point{X: midX, Y: midY}, 0)
	tt.Frame()
	tt.Release(ui.Point{X: midX, Y: midY})
	if math.Abs(float64(s.ScrollProgress.Form.Scroll.Y()-s.ScrollProgress.Form.Scroll.MaxY()*0.5)) > 6 {
		t.Fatalf("scrubbing Right bar at 50%% gave Y=%v MaxY=%v", s.ScrollProgress.Form.Scroll.Y(), s.ScrollProgress.Form.Scroll.MaxY())
	}

	// Switch Ring size to 18 and 28 DIP.
	mustClick(t, tt, "18")
	if n, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("zh-Hans", "BackToTop")); !ok || n.Bounds.W != 18 {
		t.Fatalf("expected 18 DIP Ring after preset click, got ok=%v bounds=%+v", ok, n.Bounds)
	}

	// Toggle Position to Left, toggle HideScrollbar/Scrub/Spring off, and verify state updates while compiled snippet stays static.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "PosLeft"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptHideScrollbar"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptScrub"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptSpring"))
	if s.ScrollProgress.Form.PositionKey.Peek() != "left" || s.ScrollProgress.Form.HideScrollbar.Peek() || s.ScrollProgress.Form.Scrub.Peek() || s.ScrollProgress.Form.Spring.Peek() {
		t.Fatalf("settings did not update state: %+v", s.ScrollProgress.Form)
	}

	// Disable BackToTop; Ring switches from RoleButton to passive RoleProgress.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptBackToTop"))
	if _, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("zh-Hans", "BackToTop")); ok {
		t.Fatal("Ring remained RoleButton after disabling BackToTop")
	}

	// Re-enable BackToTop and enable ReduceMotion: jumping mid-smooth-glide cancels the previous glide cleanly.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptBackToTop"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpEnd"))
	tt.Advance(50 * time.Millisecond)
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptReduceMotion"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpTop"))
	tt.Advance(50 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y() != 0 {
		t.Fatalf("ReduceMotion jump did not cancel in-flight smooth glide: Y=%v", s.ScrollProgress.Form.Scroll.Y())
	}
	if detail := s.scrollProgressSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ScrollProgress-01 compiled snippet drifted across settings")
	}
}

func TestScrollProgressCodeCacheTooltipAndIsolatedAppearances(t *testing.T) {
	s := New()
	defer s.Close()
	wantCode := compiledExample("ScrollProgress-01")
	for _, locale := range []string{"en", "zh-Hans"} {
		s.locale = locale
		detail := s.scrollProgressSections()
		if detail.BuildCode != nil || detail.resolveCode() != wantCode {
			t.Fatalf("ScrollProgress-01 expected static compiled example in %s: dynamic=%v", locale, detail.BuildCode != nil)
		}
	}
	if !strings.Contains(wantCode, `Label: prop.Str("Back to top")`) || !strings.Contains(wantCode, "OnClick:") {
		t.Fatalf("ScrollProgress-01 compiled snippet missing Back to top Label/OnClick:\n%s", wantCode)
	}

	var a, b scrollProgressDemo
	a.seed()
	b.seed()

	// Appearance presets are cached per demo instance and never shared across windows.
	tt := newGalleryTester(t, func() {
		renderScrollProgressAppearances(&a)
		renderScrollProgressAppearances(&b)
	}, 900, 500)
	tt.Frame()
	first := a.appearances
	tt.Frame()
	if a.appearances != first {
		t.Fatal("renderScrollProgressAppearances reconstructed cached presets on steady frame")
	}
	for i := range a.appearances {
		if a.appearances[i] == nil || b.appearances[i] == nil {
			t.Fatalf("preset %d was not initialized", i)
		}
		if a.appearances[i] == b.appearances[i] || a.appearances[i].Theme == b.appearances[i].Theme {
			t.Fatalf("preset %d shared mutable Appearance/Theme across demo instances", i)
		}
	}
}

func TestScrollProgressCopiedUsage(t *testing.T) {
	snippet := compiledExample("ScrollProgress-01")
	if _, err := parser.ParseFile(token.NewFileSet(), "scrollprogress.go", "package example\nfunc view() {\n"+snippet+"\n}", 0); err != nil {
		t.Fatalf("invalid ScrollProgress-01 compiled snippet: %v", err)
	}
	for _, want := range []string{"motion.Reduced()", "scrollprogress.Scroll(", "scrollprogress.Top", "Back to top"} {
		if !strings.Contains(snippet, want) {
			t.Fatalf("ScrollProgress-01 compiled snippet missing %q:\n%s", want, snippet)
		}
	}
}

func TestMotionScrollSettingsPreservePosition(t *testing.T) {
	var d scrollProgressDemo
	tt := newGalleryTester(t, func() { renderScrollProgressShowcase(&d, false) }, 580, 600)
	tt.SetLocale("en")
	mustClick(t, tt, scrollProgressCopy("en", "JumpEnd"))
	tt.Advance(50 * time.Millisecond)
	if !d.Scroll.Scrolling() {
		t.Fatal("smooth jump did not begin")
	}
	d.ReduceMotion.Set(true)
	tt.Frame()
	if d.Scroll.Scrolling() {
		t.Fatal("reduced motion did not cancel the active jump")
	}
	mustClick(t, tt, scrollProgressCopy("en", "JumpMid"))
	y := d.Scroll.Y()
	if y <= 0 || math.Abs(float64(y-d.Scroll.MaxY()/2)) > 1 {
		t.Fatalf("jump missed midpoint: y=%v max=%v", y, d.Scroll.MaxY())
	}
	d.RingSizeKey.Set("28")
	d.PositionKey.Set("right")
	tt.Frame()
	ring, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("en", "BackToTop"))
	if !ok || ring.Bounds.W != 28 || d.Scroll.Y() != y {
		t.Fatalf("resizing disturbed scroll: y=%v ring=%v", d.Scroll.Y(), ring)
	}
	mustClick(t, tt, scrollProgressCopy("en", "BackToTop"))
	if d.Scroll.Y() != 0 {
		t.Fatal("reduced back-to-top did not settle immediately")
	}
}

func TestScrollProgressBarClearsScrolledContentTopAndBottom(t *testing.T) {
	var d scrollProgressDemo
	d.seed()
	d.ReduceMotion.Set(true)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(app)
		renderScrollProgressShowcase(&d, false)
	}, 620, 520)
	tt.SetLocale("en")

	tok := theme.Resolve(theme.AppearanceLight, false)
	panelBg := color.RGBA{R: tok.Surface.Base.R, G: tok.Surface.Base.G, B: tok.Surface.Base.B, A: tok.Surface.Base.A}
	assertUniformStrip := func(img *image.RGBA, label string, x0, y0, x1, y1 int) {
		t.Helper()
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				got := img.RGBAAt(x, y)
				if got != panelBg {
					t.Fatalf("%s: non-background pixel at (%d,%d)=%v, want panel %v (scrolled text encroached into bar lane)", label, x, y, got, panelBg)
				}
			}
		}
	}

	barLabel := scrollProgressCopy("en", "RingPassiveLabel")
	for _, pos := range []string{"top", "bottom"} {
		d.PositionKey.Set(pos)
		tt.Frame()
		bar, ok := tt.AccessByRole(ui.RoleProgress, barLabel)
		if !ok || bar.Bounds.H < 10 {
			t.Fatalf("pos=%s: missing horizontal scrub bar: ok=%v bounds=%+v", pos, ok, bar.Bounds)
		}

		// Sweep multiple scrolled positions so top-content padding alone cannot satisfy the check.
		for _, frac := range []float32{0.2, 0.5, 0.8} {
			d.Scroll.ScrollTo(0, d.Scroll.MaxY()*frac)
			tt.Frame()
			img := tt.Image()
			x0 := int(bar.Bounds.X) + 6
			x1 := int(bar.Bounds.X+bar.Bounds.W) - 56
			if pos == "top" {
				// Top 2 DIP hold the hairline; the remaining 8 DIP of the 10-DIP scrub lane must stay free of text.
				assertUniformStrip(img, "top-bar-lane", x0, int(bar.Bounds.Y)+3, x1, int(bar.Bounds.Y+bar.Bounds.H))
			} else {
				// Bottom 2 DIP hold the hairline; the upper 8 DIP of the 10-DIP scrub lane must stay free of text.
				assertUniformStrip(img, "bottom-bar-lane", x0, int(bar.Bounds.Y), x1, int(bar.Bounds.Y+bar.Bounds.H)-3)
			}
		}

		// Scrubbing on the edge bar seeks accurately.
		yMid := bar.Bounds.Y + bar.Bounds.H*0.5
		from := ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.25, Y: yMid}
		to := ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.75, Y: yMid}
		tt.Press(from, 0)
		tt.MoveTo(to)
		tt.Release(to)
		if math.Abs(float64(d.Scroll.Y()-d.Scroll.MaxY()*0.75)) > 8 {
			t.Fatalf("pos=%s: drag scrub to 75%% gave Y=%v MaxY=%v", pos, d.Scroll.Y(), d.Scroll.MaxY())
		}

		// Clicking Ring returns to top.
		mustClick(t, tt, scrollProgressCopy("en", "BackToTop"))
		if d.Scroll.Y() != 0 {
			t.Fatalf("pos=%s: ring back-to-top left Y=%v", pos, d.Scroll.Y())
		}
	}

	// Switching edge positions and options preserves scroll position at both 50% and 100%.
	for _, jumpKey := range []string{"JumpMid", "JumpEnd"} {
		d.PositionKey.Set("top")
		tt.Frame()
		mustClick(t, tt, scrollProgressCopy("en", jumpKey))
		savedY := d.Scroll.Y()
		if savedY <= 0 {
			t.Fatalf("%s did not scroll", jumpKey)
		}
		for _, pos := range []string{"bottom", "right", "left", "top"} {
			d.PositionKey.Set(pos)
			tt.Frame()
			if d.Scroll.Y() != savedY {
				t.Fatalf("%s: switching Position to %s changed Y from %v to %v", jumpKey, pos, savedY, d.Scroll.Y())
			}
		}
		d.RingSizeKey.Set("28")
		d.Scrub.Set(false)
		d.Spring.Set(false)
		d.BackToTop.Set(false)
		tt.Frame()
		if d.Scroll.Y() != savedY {
			t.Fatalf("%s: toggling options changed Y from %v to %v", jumpKey, savedY, d.Scroll.Y())
		}
		d.RingSizeKey.Set("22")
		d.Scrub.Set(true)
		d.Spring.Set(true)
		d.BackToTop.Set(true)
		tt.Frame()
	}
}
