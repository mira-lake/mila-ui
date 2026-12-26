package gallery

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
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

	tok := s.Appearance.Tokens()
	allowedMark := tok.ToneFromSeed(tok.Status.Success.Mark).Mark
	checkMark := func(locale, status string, want style.Color) {
		t.Helper()
		label := galleryText(locale, status)
		title := strings.Join([]string{galleryText(locale, "requestReviewCommand"), galleryText(locale, "requestReviewSummary"), label}, " ")
		head, found := tt.AccessByRole(ui.RoleDisclosure, title)
		text, visible := tt.Find(label)
		if !found || !visible {
			t.Fatalf("missing approval header or visible status %q", title)
		}
		// Only inspect the mark beside the status, excluding the label and actions.
		pixels := galleryRegionPixels(tt, int(text.X+text.W), int(text.Y), int(head.Bounds.X+head.Bounds.W), int(text.Y+text.H))
		hasMark := func(c style.Color) bool {
			return bytes.Contains(pixels, bytes.Repeat([]byte{c.R, c.G, c.B, c.A}, 3))
		}
		if !hasMark(want) || (want != allowedMark && hasMark(allowedMark)) {
			t.Fatalf("unexpected mark beside %q, want %v", label, want)
		}
	}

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

	// Allow once locks the local decision and reveals Reset.
	tt.ClickAt(allowEN.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[approvalCommand].detail.decision.Peek(); got != "Allowed" {
		t.Fatalf("expected retained decision Allowed on command detail, got %q", got)
	}
	if !tt.HasText(galleryText("en", "requestReviewAllowed")) {
		t.Fatal("expected Allowed status text in English")
	}
	checkMark("en", "requestReviewAllowed", allowedMark)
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
	if got := s.Approvals[approvalCommand].detail.decision.Peek(); got != "Allowed" {
		t.Fatalf("expected decision Allowed preserved across locale switch, got %q", got)
	}
	if !s.Approvals[approvalCommand].detail.state.Open() {
		t.Fatal("expected disclosure open state preserved across locale switch")
	}
	if !tt.HasText(galleryText("zh-Hans", "requestReviewAllowed")) {
		t.Fatal("expected Chinese Allowed status after switching back to zh-Hans")
	}
	checkMark("zh-Hans", "requestReviewAllowed", allowedMark)
	resetZH, ok := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "requestReviewReset"))
	if !ok {
		t.Fatal("expected Chinese Reset button after switching back to zh-Hans")
	}

	// Declining after a reset should give distinct feedback.
	tt.ClickAt(resetZH.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[approvalCommand].detail.decision.Peek(); got != "" {
		t.Fatalf("expected decision cleared on reset, got %q", got)
	}
	checkMark("zh-Hans", "requestReviewPending", tok.Status.Warning.Mark)
	if tt.HasText(galleryText("zh-Hans", "requestReviewAllowed")) {
		t.Fatal("reset left the allowed status visible")
	}
	tt.SetLocale("en")
	tt.Frame()
	declineEN, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewDecline"))
	if !ok || declineEN.Disabled {
		t.Fatalf("expected enabled Decline button after reset, got ok=%v disabled=%v", ok, declineEN.Disabled)
	}
	tt.ClickAt(declineEN.Bounds.Center())
	tt.Frame()
	if got := s.Approvals[approvalCommand].detail.decision.Peek(); got != "Declined" {
		t.Fatalf("expected decision Declined, got %q", got)
	}
	if !tt.HasText(galleryText("en", "requestReviewDeclined")) {
		t.Fatal("expected Declined status text")
	}
	checkMark("en", "requestReviewDeclined", tok.Status.Danger.Mark)
	declinedPix := tt.Image().Pix
	if bytes.Equal(allowedPix, declinedPix) {
		t.Fatal("expected allowed and declined decisions to render distinct visuals")
	}
	_ = resetEN

	// Close resets retained Approvals slots cleanly.
	s.Close()
	if s.Approvals[approvalCommand].detail.decision != nil {
		t.Fatal("expected State.Close to clear Approvals slots")
	}
}

func TestApprovalCompactPreviewOmitsResetButton(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt := newGalleryTester(t, func() {
		previewApproval(s, approvalCommand)
	}, 420, 280, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()

	if s.Approvals[approvalCommand].preview.state.Open() {
		t.Fatal("compact catalog preview should start collapsed")
	}
	// Even when answered, compact preview omits the Reset button.
	s.Approvals[approvalCommand].preview.decision.Set("Allowed")
	tt.Frame()
	if _, hasReset := tt.AccessByRole(ui.RoleButton, galleryText("en", "requestReviewReset")); hasReset {
		t.Fatal("compact catalog preview must omit Reset button")
	}
}

func TestApprovalRoutesAndDiscovery(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	for _, path := range []string{"module/request-review", "request-review", "850", "Approval-01"} {
		s.RestoreBrowserLocation("#components/" + path)
		if got := s.BrowserLocation(); got != "#components/Approval-01" {
			t.Errorf("%s opened %s", path, got)
		}
	}
	s.RestoreBrowserLocation("#components/module/tool-calls")
	entries := browserModuleEntries(s.Browser.Module)
	want := []string{"ToolCall-01", "ToolCall-02", "ToolCall-03", "ToolCall-04", "ToolCall-05", "ToolCall-06", "ToolCall-07", "ToolCall-08", "Approval-01", "Approval-02", "Approval-03", "Approval-04"}
	if len(entries) != len(want) {
		t.Fatalf("tool calls has %d forms", len(entries))
	}
	for i, e := range entries {
		if e.Code != want[i] {
			t.Errorf("position %d = %s, want %s", i+1, e.Code, want[i])
		}
		s.RestoreBrowserLocation("#components/" + e.ID)
		if s.BrowserLocation() != "#components/"+want[i] {
			t.Errorf("wrong route for %s", e.ID)
		}
		if e.Guide == "approval" {
			for _, query := range []string{e.Name, e.EnglishName} {
				if matches := browserMatches(query, ""); len(matches) == 0 || matches[0].Code != e.Code {
					t.Errorf("search %q did not lead to %s", query, e.Code)
				}
			}
		}
	}
}

func TestApprovalFilesAndReadOnlyResult(t *testing.T) {
	for _, index := range []int{approvalFiles, approvalResult} {
		t.Run(approvalCodes[index], func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			entry, _ := LookupCatalogCode(approvalCodes[index])
			tt := newGalleryTester(t, func() { entry.sections(s).Stages[0].Preview(800) }, 800, 780, reducedMotionTesterOptions)
			tt.SetLocale("en")
			tt.Frame()
			mustClick(t, tt, "docs/export.md")
			d := &s.Approvals[index].detail
			if d.state.File() != 1 || !tt.HasText("#2 / 2") {
				t.Fatal("second file did not open")
			}
			mustClick(t, tt, "Copy diff")
			if !strings.Contains(tt.Clipboard(), "+Default format: Markdown") {
				t.Fatalf("wrong patch: %q", tt.Clipboard())
			}
			if index == approvalResult {
				if !tt.HasText("Completed") || tt.HasText("Allow once") || tt.HasText("Decline") {
					t.Fatal("expected a completed result without decisions")
				}
				return
			}
			mustClick(t, tt, "Allow once")
			if !tt.HasText("Allowed once") || tt.HasText("Completed") {
				t.Fatal("expected only the local decision")
			}
			mustClick(t, tt, "Reset example")
			mustClick(t, tt, "Decline")
			if !tt.HasText("Declined") {
				t.Fatal("missing decline decision")
			}
		})
	}
}

func TestApprovalQuestionDraftAndOwners(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	entry, _ := LookupCatalogCode("Approval-04")
	surface := ui.NewSignal("detail")
	tt := newGalleryTester(t, func() {
		render := func() { entry.sections(s).Stages[0].Preview(800) }
		ui.DynamicOn(surface.Get, func(view string) {
			switch view {
			case "module":
				s.withModuleStage(entry.Index, render)
			case "preview":
				s.browserPreview(entry)
			default:
				render()
			}
		})
	}, 800, 820, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	owners := &s.Approvals[approvalQuestions]
	st := &owners.detail.state
	if submit, ok := tt.AccessByRole(ui.RoleButton, "Submit answers"); !ok || !submit.Disabled || st.Answer(0) != "" {
		t.Fatal("expected unanswered questions")
	}
	mustClick(t, tt, "PDF")
	field, ok := tt.AccessByRole(ui.RoleTextField, "What title should the report have?")
	if !ok {
		t.Fatal("missing title input")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("Spring")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if st.Answer(0) != "PDF" || st.Answer(1) != "Spring" {
		t.Fatal("locale change lost answers")
	}
	for _, view := range []string{"module", "preview", "detail"} {
		surface.Set(view)
		tt.Frame()
	}
	if owners.module.decision == nil || owners.preview.decision == nil || owners.module.state.Answer(0) != "" || owners.preview.state.Answer(1) != "" {
		t.Fatal("draft leaked across views")
	}
	mustClick(t, tt, "提交回答")
	if !tt.HasText("本地回答 · PDF · Spring") {
		t.Fatal("missing local answers")
	}
	mustClick(t, tt, "重新演示")
	if st.Answer(0) != "" || st.Answer(1) != "" {
		t.Fatal("reset retained answers")
	}
}
