package gallery

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	for _, path := range []string{"module/request-review", "Approval-01"} {
		s.RestoreBrowserLocation("#components/" + path)
		if got := s.BrowserLocation(); got != "#components/Approval-01" {
			t.Errorf("%s opened %s", path, got)
		}
	}
	for _, retired := range []string{"request-review", "850"} {
		r := New()
		r.Mode = "catalog"
		r.RestoreBrowserLocation("#components/" + retired)
		if r.Mode != "catalog" {
			t.Errorf("retired path %q unexpectedly opened %s", retired, r.BrowserLocation())
		}
		r.Close()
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
		s.RestoreBrowserLocation("#components/" + e.Code)
		if s.BrowserLocation() != "#components/"+want[i] {
			t.Errorf("wrong route for %s", e.Code)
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
				s.withModuleStage(entry.Code, render)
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

func TestApprovalFileDecisionAcrossPages(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Approval-03")
	tt := newGalleryTester(t, s.View, 1180, 900, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	open := func(code string) {
		s.RestoreBrowserLocation("#components/" + code)
		tt.Frame()
	}
	checkResult := func() {
		t.Helper()
		for _, text := range []string{"独立模拟", "2 个文件 · 已完成", "本例模拟执行成功的结果，不受审批决定影响，也不会写入文件。", "#1 / 2"} {
			if !tt.HasExactText(text) {
				t.Errorf("result missing %q", text)
			}
		}
		if tt.HasExactText("已拒绝") || tt.HasExactText("允许一次") {
			t.Error("result inherited approval controls or decision")
		}
	}
	checkResult()
	tt.SetLocale("en")
	tt.Frame()
	for _, text := range []string{"Mock run", "2 files · Completed", "Inspect a standalone simulation", "#1 / 2"} {
		if !tt.HasExactText(text) {
			t.Errorf("English result missing %q", text)
		}
	}
	mustClick(t, tt, "Mock run 2 files · Completed Standalone simulation")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasExactText("独立模拟") || !tt.HasExactText("2 个文件 · 已完成") || tt.HasExactText("#1 / 2") {
		t.Fatal("switching language lost the collapsed simulation result")
	}
	mustClick(t, tt, "独立模拟 2 个文件 · 已完成 模拟执行")
	checkResult()
	open("Approval-02")
	for _, lang := range []struct{ locale, title string }{
		{"en", "Approval for two proposed file changes"},
		{"zh-Hans", "审批两个文件的变更提案"},
	} {
		tt.SetLocale(lang.locale)
		tt.Frame()
		if !tt.HasExactText(lang.title) || !tt.HasExactText("PDF → Markdown") {
			t.Errorf("%s proposal lost its title or format change", lang.locale)
		}
	}
	mustClick(t, tt, "docs/export.md")
	mustClick(t, tt, "原文")
	mustClick(t, tt, "拒绝")
	checkDeclined := func() {
		t.Helper()
		for _, text := range []string{"2 个文件", "已拒绝", "#2 / 2", "复制原文"} {
			if !tt.HasExactText(text) {
				t.Errorf("declined proposal missing %q", text)
			}
		}
		status, found := tt.Find("已拒绝")
		head, ok := tt.AccessByRole(ui.RoleDisclosure, "2 个文件 PDF → Markdown 已拒绝")
		if !found || !ok {
			t.Fatal("missing declined proposal header")
		}
		mark := s.Appearance.Tokens().Status.Neutral.Mark
		pixels := galleryRegionPixels(tt, int(status.X+status.W), int(status.Y), int(head.Bounds.X+head.Bounds.W), int(status.Y+status.H))
		if !bytes.Contains(pixels, bytes.Repeat([]byte{mark.R, mark.G, mark.B, mark.A}, 3)) {
			t.Error("decline should use the neutral decision mark")
		}
		if tt.HasText("已完成") || tt.HasExactText("独立模拟") {
			t.Error("proposal inherited the execution result")
		}
	}
	checkDeclined()
	open("Approval-03")
	checkResult()
	open("Approval-02")
	checkDeclined()
	mustClick(t, tt, "复制原文")
	if got := tt.Clipboard(); got != "Default format: Markdown\n" {
		t.Fatalf("declined proposal source = %q", got)
	}
}

func TestApprovalFileScopeAndPreview(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	entry, _ := LookupCatalogCode("Approval-02")
	compact := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(compact.Get, func(preview bool) {
			if preview {
				s.browserPreview(entry)
				return
			}
			entry.sections(s).Stages[0].Preview(420)
		})
	}, 420, 740, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	checkHeader := func(scope, decision string) {
		t.Helper()
		count, ok := tt.Find(scope)
		status, visible := tt.Find(decision)
		if !ok || !visible || count.W <= 0 || status.W <= 0 || count.X+count.W > status.X || count.Y >= status.Y+status.H || status.Y >= count.Y+count.H {
			t.Fatalf("expected %q and %q in one header, got %v and %v", scope, decision, count, status)
		}
	}
	checkHeader("2 files", "Needs approval")
	if !tt.HasExactText("In Source, you can view or copy the full proposed file. No files are written.") {
		t.Error("missing proposal source explanation")
	}
	mustClick(t, tt, "Source")
	mustClick(t, tt, "Copy original source")
	if got := tt.Clipboard(); got != "format = \"markdown\"\n" {
		t.Fatalf("first proposed file = %q", got)
	}
	mustClick(t, tt, "Diff")
	mustClick(t, tt, "Copy diff")
	if got := tt.Clipboard(); !strings.Contains(got, "-format = \"pdf\"") || !strings.Contains(got, "+format = \"markdown\"") {
		t.Fatalf("first patch = %q", got)
	}
	mustClick(t, tt, "2 files PDF → Markdown Needs approval")
	if !tt.HasExactText("Applies to all 2 files") {
		t.Error("collapsed proposal lost decision scope")
	}
	if tt.HasExactText("#1 / 2") {
		t.Fatal("proposal did not collapse")
	}
	checkHeader("2 files", "Needs approval")
	if err := tt.Focus("Allow once"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	checkHeader("2 files", "Needs approval")
	mustClick(t, tt, "Allow once")
	checkHeader("2 files", "Allowed once")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	checkHeader("2 个文件", "已允许一次")
	mustClick(t, tt, "2 个文件 PDF → Markdown 已允许一次")
	checkHeader("2 个文件", "已允许一次")
	if !tt.HasExactText("#1 / 2") {
		t.Error("cannot reopen approved proposal")
	}
	compact.Set(true)
	tt.Frame()
	checkHeader("2 个文件", "待确认")
	mustClick(t, tt, "拒绝")
	checkHeader("2 个文件", "已拒绝")
	if tt.HasExactText("重新演示") || tt.HasExactText("#1 / 2") {
		t.Fatal("compact preview should stay collapsed without reset")
	}
	compact.Set(false)
	tt.Frame()
	checkHeader("2 个文件", "已允许一次")
	mustClick(t, tt, "重新演示")
	checkHeader("2 个文件", "待确认")
}

func TestApprovalCatalogHeaderWidths(t *testing.T) {
	for _, index := range []int{approvalFiles, approvalResult} {
		t.Run(approvalCodes[index], func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			entry, _ := LookupCatalogCode(approvalCodes[index])
			var c *ui.Context
			width := ui.NewSignal(float32(302))
			tt := newGalleryTester(t, func() {
				c = ui.Current()
				theme.AdoptAppearance(s.Appearance)
				s.catalogCard(entry, func() catalogTile {
					return catalogTile{width: width.Get(), height: catalogPreviewHeight(entry)}
				})
			}, 420, 400, reducedMotionTesterOptions)
			typ := s.Appearance.Tokens().Typography
			check := func(text string, size float32, weight style.Weight) {
				t.Helper()
				box, ok := tt.Find(text)
				want := c.ShapeText(text, style.Of(style.FontSize(size), style.FontWeight(weight)), 0).Width
				if !ok || box.W+0.5 < want || box.X < catalogPreviewInset || box.X+box.W > width.Peek()-catalogPreviewInset {
					t.Errorf("tile %.0f: %q requires %.1f DIP, got %v", width.Peek(), text, want, box)
				}
			}
			for _, w := range []float32{302, 304, 357} {
				width.Set(w)
				for _, lang := range []struct{ locale, files, pending, simulation, completed string }{
					{"en", "2 files", "Needs approval", "Mock run", "2 files · Completed"},
					{"zh-Hans", "2 个文件", "待确认", "独立模拟", "2 个文件 · 已完成"},
				} {
					tt.SetLocale(lang.locale)
					tt.Frame()
					if index == approvalResult {
						check(lang.simulation, typ.Label, style.Semibold)
						check(lang.completed, typ.Caption, style.Regular)
					} else {
						if !strings.Contains(catalogSummary(lang.locale, entry), "PDF → Markdown") {
							t.Errorf("%s catalog description omitted the proposed format change", lang.locale)
						}
						for _, node := range tt.AccessAll() {
							if node.Role == ui.RoleDisclosure && strings.Count(node.Name, lang.files) != 1 {
								t.Errorf("expected a single scope in %q", node.Name)
							}
						}
						check(lang.files, typ.Label, style.Semibold)
						if lang.locale == "en" && tt.HasExactText("Pending") {
							check("Pending", typ.Micro, style.Medium)
						} else {
							check(lang.pending, typ.Micro, style.Medium)
						}
					}
				}
			}
			if index == approvalFiles {
				width.Set(302)
				tt.Frame()
				mustClick(t, tt, "允许一次")
				check("已允许一次", typ.Micro, style.Medium)
				tt.SetLocale("en")
				tt.Frame()
				check("2 files", typ.Label, style.Semibold)
				check("Allowed once", typ.Micro, style.Medium)
			}
		})
	}
}

func TestApprovalQuestionsSubmitShortcut(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	entry, _ := LookupCatalogCode("Approval-04")
	tt := newGalleryTester(t, func() { entry.sections(s).Stages[0].Preview(800) }, 800, 820, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "PDF")
	field, ok := tt.AccessByRole(ui.RoleTextField, "What title should the report have?")
	if !ok {
		t.Fatal("missing title input")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("Spring")
	if err := tt.Focus("Submit answers"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Submit answers") {
		t.Fatal("submit not focused")
	}
	decision := s.Approvals[approvalQuestions].detail.decision
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if decision.Peek() != "" {
		t.Fatal("bare key submitted answers")
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if decision.Peek() != "Answered" {
		t.Fatal("shortcut did not submit answers")
	}
}

func TestApprovalCommandStop(t *testing.T) {
	var d approvalDemo
	tt := newGalleryTester(t, func() { renderApprovalExample(&d, approvalCommand, false) }, 650, 480, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Decline · More actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Decline and stop"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Declined and stopped") {
		t.Fatal("missing stop decision")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("已拒绝并停止") {
		t.Fatal("missing translated decision")
	}
}
