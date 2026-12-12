package gallery

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

	if !tt.HasText("scrollprogress.Scroll") || !tt.HasText("HideScrollbar: true") || !tt.HasText("Scrub: true") {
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
	if s.ScrollProgress.Form.PositionKey.Peek() != "right" || !tt.HasText("scrollprogress.Right") {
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
	if !tt.HasText("Size: 18") {
		t.Fatal("usage snippet did not reflect Size: 18")
	}

	// Toggle Position to Left, toggle HideScrollbar/Scrub/Spring off, and verify usage snippet updates.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "PosLeft"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptHideScrollbar"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptScrub"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptSpring"))
	if s.ScrollProgress.Form.PositionKey.Peek() != "left" || s.ScrollProgress.Form.HideScrollbar.Peek() || s.ScrollProgress.Form.Scrub.Peek() || s.ScrollProgress.Form.Spring.Peek() {
		t.Fatalf("settings did not update state: %+v", s.ScrollProgress.Form)
	}
	if !tt.HasText("scrollprogress.Left") || !tt.HasText("NoSpring: true") {
		t.Fatal("usage snippet did not reflect Left and NoSpring: true")
	}

	// Disable BackToTop; Ring switches from RoleButton to passive RoleProgress.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptBackToTop"))
	if _, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("zh-Hans", "BackToTop")); ok {
		t.Fatal("Ring remained RoleButton after disabling BackToTop")
	}

	// Re-enable BackToTop and enable ReduceMotion: usage snippet switches to zero-duration ScrollTo,
	// and jumping mid-smooth-glide cancels the previous glide cleanly.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptBackToTop"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpEnd"))
	tt.Advance(50 * time.Millisecond)
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptReduceMotion"))
	if !tt.HasText("scroll.ScrollTo(0, 0)") {
		t.Fatal("usage snippet did not reflect ReduceMotion instant ScrollTo")
	}
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpTop"))
	tt.Advance(50 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y() != 0 {
		t.Fatalf("ReduceMotion jump did not cancel in-flight smooth glide: Y=%v", s.ScrollProgress.Form.Scroll.Y())
	}
}

func TestScrollProgressCodeCacheTooltipAndIsolatedAppearances(t *testing.T) {
	var a, b scrollProgressDemo
	a.seed()
	b.seed()

	enLabel := scrollProgressCopy("en", "BackToTop")
	src := scrollProgressUsageCode(&a, "en")
	if !strings.Contains(src, fmt.Sprintf("Label: %q", enLabel)) || !strings.Contains(src, fmt.Sprintf("Tooltip: %q", enLabel)) {
		t.Fatalf("English BackToTop snippet missing localized Label/Tooltip:\n%s", src)
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = scrollProgressUsageCode(&a, "en") }); allocs != 0 {
		t.Fatalf("scrollProgressUsageCode allocated when unchanged: %g", allocs)
	}

	zhLabel := scrollProgressCopy("zh-Hans", "BackToTop")
	zhSrc := scrollProgressUsageCode(&a, "zh-Hans")
	if zhSrc == src || !strings.Contains(zhSrc, fmt.Sprintf("Label: %q", zhLabel)) || !strings.Contains(zhSrc, fmt.Sprintf("Tooltip: %q", zhLabel)) {
		t.Fatalf("switching locale en -> zh-Hans did not localize BackToTop snippet:\n%s", zhSrc)
	}
	if strings.Contains(zhSrc, enLabel) {
		t.Fatalf("zh-Hans snippet retained English BackToTop copy:\n%s", zhSrc)
	}

	a.BackToTop.Set(false)
	noTopSrc := scrollProgressUsageCode(&a, "en")
	if strings.Contains(noTopSrc, `Tooltip:`) || noTopSrc == src {
		t.Fatalf("disabling BackToTop did not remove Tooltip:\n%s", noTopSrc)
	}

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
	var defDemo scrollProgressDemo
	defDemo.seed()
	var reducedDemo scrollProgressDemo
	reducedDemo.seed()
	reducedDemo.ReduceMotion.Set(true)

	source := `package input_test
import (
	"testing"
	"time"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
)
func TestCopiedScrollProgressUsage(t *testing.T) {
	for _, mode := range []string{"default", "window", "local"} {
		t.Run(mode, func(t *testing.T) {
			policy := ui.NewSignal(motion.Policy{ReduceMotion: mode == "window"})
			renderArticle := func() { ui.Text("Article").Style(style.Height(1400)) }
			var state *ui.ScrollState
			tt := ui.NewTester(func() {
				motion.Adopt(policy)
				if mode == "local" {
` + scrollProgressUsageCode(&reducedDemo, "en") + `
					state = scroll
				} else {
` + scrollProgressUsageCode(&defDemo, "en") + `
					state = scroll
				}
			}, 600, 400)
			defer tt.Close()
			tt.Frame()
			state.ScrollTo(0, state.MaxY())
			tt.Frame()
			if state.Y() <= 0 { t.Fatal("article did not scroll") }
			if err := tt.Click("` + scrollProgressCopy("en", "BackToTop") + `"); err != nil { t.Fatal(err) }
			if mode == "default" {
				tt.Advance(50*time.Millisecond)
				if !state.Scrolling() || state.Y() <= 0 { t.Fatal("expected a smooth return") }
				policy.Set(motion.Policy{ReduceMotion: true})
				tt.Frame()
			} else if state.Y() != 0 {
				t.Fatalf("reduced return left y=%v", state.Y())
			}
			if state.Scrolling() { t.Fatal("still scrolling with reduced motion") }
		})
	}
}
`
	testCopiedUsage(t, source, "TestCopiedScrollProgressUsage")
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
