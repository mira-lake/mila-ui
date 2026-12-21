package gallery

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestApprovalDemoLocaleRetentionAndStates(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Approval-01")

	tt := newGalleryTester(t, s.View, 1100, 820, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Initial Chinese copy and open command card.
	if !tt.HasText(galleryText("zh-Hans", "requestReviewCommand")) || !tt.HasText(galleryText("zh-Hans", "requestReviewPending")) {
		t.Fatal("expected initial Chinese command approval card")
	}
	allowBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "requestReviewAllow"))
	if !ok || allowBtn.Disabled {
		t.Fatalf("expected enabled Chinese Allow button, got ok=%v disabled=%v", ok, allowBtn.Disabled)
	}
	if _, hasReset := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "requestReviewReset")); hasReset {
		t.Fatal("reset button should stay hidden before a decision")
	}

	// Switch ZH -> EN before answering: all labels and action buttons update live.
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(galleryText("en", "requestReviewCommand")) || !tt.HasText(galleryText("en", "requestReviewPending")) {
		t.Fatal("expected English command approval copy after live locale switch")
	}
	allowEN, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewAllow"))
	if !ok || allowEN.Disabled {
		t.Fatalf("expected enabled English Allow button after locale switch, got ok=%v disabled=%v", ok, allowEN.Disabled)
	}

	// Choose Allow -> Succeeded + ReadOnly + spaced Reset button.
	tt.ClickAt(allowEN.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[0].decision.Peek(); got != "Allowed" {
		t.Fatalf("expected retained decision Allowed on Approvals[0], got %q", got)
	}
	if !tt.HasText(galleryText("en", "requestReviewAllowed")) {
		t.Fatal("expected Allowed status text in English")
	}
	allowEN, ok = tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewAllow"))
	if !ok || !allowEN.Disabled {
		t.Fatalf("expected Allow button disabled after answering, got ok=%v disabled=%v", ok, allowEN.Disabled)
	}
	resetEN, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewReset"))
	if !ok {
		t.Fatal("expected Reset button after answering")
	}
	allowedPix := append([]byte(nil), tt.Image().Pix...)

	// Switch EN -> ZH while answered: decision and open state survive and labels translate live.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if got := s.Approvals[0].decision.Peek(); got != "Allowed" {
		t.Fatalf("expected decision Allowed preserved across locale switch, got %q", got)
	}
	if !s.Approvals[0].state.Open() {
		t.Fatal("expected disclosure open state preserved across locale switch")
	}
	if !tt.HasText(galleryText("zh-Hans", "requestReviewAllowed")) {
		t.Fatal("expected Chinese Allowed status after switching back to zh-Hans")
	}
	resetZH, ok := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "requestReviewReset"))
	if !ok {
		t.Fatal("expected Chinese Reset button after switching back to zh-Hans")
	}

	// Reset and choose Decline -> Failed state renders distinct visual emphasis from Succeeded.
	tt.ClickAt(resetZH.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[0].decision.Peek(); got != "" {
		t.Fatalf("expected decision cleared on reset, got %q", got)
	}
	tt.SetLocale("en")
	tt.Frame()
	declineEN, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewDecline"))
	if !ok || declineEN.Disabled {
		t.Fatalf("expected enabled Decline button after reset, got ok=%v disabled=%v", ok, declineEN.Disabled)
	}
	tt.ClickAt(declineEN.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[0].decision.Peek(); got != "Declined" {
		t.Fatalf("expected decision Declined, got %q", got)
	}
	if !tt.HasText(galleryText("en", "requestReviewDeclined")) {
		t.Fatal("expected Declined status text")
	}
	declinedPix := tt.Image().Pix
	if bytes.Equal(allowedPix, declinedPix) {
		t.Fatal("expected Succeeded and Failed approval states to render distinct visuals")
	}
	_ = resetEN

	// Close resets retained Approvals slots cleanly.
	s.Close()
	if s.Approvals[0].decision != nil {
		t.Fatal("expected State.Close to clear Approvals slots")
	}
}

func TestApprovalCompactPreviewOmitsResetButton(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt := newGalleryTester(t, func() {
		renderApprovalExample(&s.Approvals[1], true)
	}, 420, 280, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()

	if s.Approvals[1].state.Open() {
		t.Fatal("compact catalog preview should start collapsed")
	}
	// Even when answered, compact preview omits the Reset button.
	s.Approvals[1].decision.Set("Allowed")
	tt.Frame()
	if _, hasReset := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewReset")); hasReset {
		t.Fatal("compact catalog preview must omit Reset button")
	}
}
