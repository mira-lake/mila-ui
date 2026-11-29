package gallery

import (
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

	if !tt.HasText("scrollprogress.Top") || !tt.HasText("Back to top") {
		t.Fatal("initial ScrollProgress-01 usage snippet mismatch")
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

	// Toggle Position to Bottom and disable Spring; usage snippet reflects both.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "PosBottom"))
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptSpring"))
	if s.ScrollProgress.Form.PositionKey != "bottom" || s.ScrollProgress.Form.Spring {
		t.Fatalf("settings did not update state: pos=%q spring=%v", s.ScrollProgress.Form.PositionKey, s.ScrollProgress.Form.Spring)
	}
	if !tt.HasText("scrollprogress.Bottom") || !tt.HasText("NoSpring: true") {
		t.Fatal("usage snippet did not reflect Bottom and NoSpring: true")
	}

	// Disable BackToTop; Ring switches from RoleButton to passive RoleProgress.
	mustClick(t, tt, scrollProgressCopy("zh-Hans", "OptBackToTop"))
	if _, ok := tt.AccessByRole(ui.RoleButton, scrollProgressCopy("zh-Hans", "BackToTop")); ok {
		t.Fatal("Ring remained RoleButton after disabling BackToTop")
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, scrollProgressCopy("zh-Hans", "RingPassiveLabel")); !ok {
		t.Fatal("Ring did not switch to passive RoleProgress")
	}
}
