package gallery

import (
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
	*s.documentState().collapsed(scrollProgressID) = false
	tt := ui.NewTester(s.View, 1280, 960)

	if !tt.HasText("scrollprogress.Scroll") || !tt.HasText("HideScrollbar: true") || !tt.HasText("Scrub: true") {
		t.Fatal("initial ScrollProgress-01 usage snippet mismatch")
	}
	if !s.ScrollProgress.Form.HideScrollbar || !s.ScrollProgress.Form.Scrub || s.ScrollProgress.Form.RingSizeKey != "22" {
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
	if s.ScrollProgress.Form.Scroll.Y <= 0 {
		t.Fatalf("JumpMid did not scroll article: Y=%v MaxY=%v", s.ScrollProgress.Form.Scroll.Y, s.ScrollProgress.Form.Scroll.MaxY)
	}

	// Clicking the interactive Ring smoothly returns to top.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "BackToTop"))
	tt.Advance(2000 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y != 0 {
		t.Fatalf("clicking Ring did not return article to top: Y=%v", s.ScrollProgress.Form.Scroll.Y)
	}

	// Switch Position to Right (vertical scrollbar replacement) and scrub the right edge directly.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "PosRight"))
	if s.ScrollProgress.Form.PositionKey != "right" || !tt.HasText("scrollprogress.Right") {
		t.Fatalf("failed to switch Position to Right: pos=%q", s.ScrollProgress.Form.PositionKey)
	}
	barNode, ok := tt.AccessByRole(ui.RoleProgress, scrollProgressCopy("zh-Hans", "RingPassiveLabel"))
	if !ok || barNode.Bounds.W != 10 {
		t.Fatalf("expected 10 DIP vertical Right scrub hit target, got ok=%v bounds=%+v", ok, barNode.Bounds)
	}
	midX := barNode.Bounds.X + barNode.Bounds.W/2
	midY := barNode.Bounds.Y + barNode.Bounds.H*0.5
	tt.Press(midX, midY)
	tt.Frame()
	tt.Release(midX, midY)
	if math.Abs(float64(s.ScrollProgress.Form.Scroll.Y-s.ScrollProgress.Form.Scroll.MaxY*0.5)) > 6 {
		t.Fatalf("scrubbing Right bar at 50%% gave Y=%v MaxY=%v", s.ScrollProgress.Form.Scroll.Y, s.ScrollProgress.Form.Scroll.MaxY)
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
	if s.ScrollProgress.Form.PositionKey != "left" || s.ScrollProgress.Form.HideScrollbar || s.ScrollProgress.Form.Scrub || s.ScrollProgress.Form.Spring {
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
	if !tt.HasText("ui.Animation{Duration: time.Nanosecond}") {
		t.Fatal("usage snippet did not reflect ReduceMotion instant ScrollTo")
	}
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "JumpTop"))
	tt.Advance(50 * time.Millisecond)
	if s.ScrollProgress.Form.Scroll.Y != 0 {
		t.Fatalf("ReduceMotion jump did not cancel in-flight smooth glide: Y=%v", s.ScrollProgress.Form.Scroll.Y)
	}
}
