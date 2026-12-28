package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComposerGalleryRegistrationAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-01")
	if !ok {
		t.Fatal("Composer-01 not registered")
	}
	if entry.ID != "composer-shell" || entry.Index != 743 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 900)
	tt.SetLocale("en")

	// Open detail page: toggle narrow width and submit a prompt on Form owner.
	s.RestoreBrowserLocation("#components/Composer-01")
	tt.Frame()
	if err := tt.Click("Narrow (360 px)"); err != nil {
		t.Fatalf("switch narrow width on detail page: %v", err)
	}
	s.Composers.Module.seed("en")
	if s.Composers.Form.WidthKey.Peek() != "narrow" || s.Composers.Module.WidthKey.Peek() == "narrow" {
		t.Fatalf("detail width state not isolated: form=%q module=%q", s.Composers.Form.WidthKey.Peek(), s.Composers.Module.WidthKey.Peek())
	}
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer on detail page: %v", err)
	}
	tt.Type("inspect routing")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Composers.Form.LastAction != "submitted" || s.Composers.Form.LastEvent.Text != "inspect routing" {
		t.Fatalf("detail form submission failed: %+v", s.Composers.Form)
	}
	if s.Composers.Module.LastAction != "" || s.Composers.Preview.LastAction != "" {
		t.Fatal("detail submission leaked into Module or Preview owners")
	}

	// Open module view and verify independent Module owner stage.
	s.RestoreBrowserLocation("#components/module/composer")
	tt.Frame()
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer on module page: %v", err)
	}
	tt.Type("module prompt")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Composers.Module.LastAction != "submitted" || s.Composers.Module.LastEvent.Text != "module prompt" {
		t.Fatalf("module submission failed: %+v", s.Composers.Module)
	}
	if s.Composers.Form.LastEvent.Text != "inspect routing" || s.Composers.Preview.LastAction != "" {
		t.Fatalf("module submission leaked: form=%+v preview=%+v", s.Composers.Form, s.Composers.Preview)
	}

	// Verify independent Preview owner in browserPreview (light theme).
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		s.browserPreview(entry)
	}, 720, 420)
	previewTester.SetLocale("en")
	if err := previewTester.Click("Message composer"); err != nil {
		t.Fatalf("focus preview composer: %v", err)
	}
	previewTester.Type("preview prompt")
	previewTester.Key(ui.Ctrl, ui.KeyEnter)
	if s.Composers.Preview.LastAction != "submitted" || s.Composers.Preview.LastEvent.Text != "preview prompt" {
		t.Fatalf("preview submission failed: %+v", s.Composers.Preview)
	}
	if s.Composers.Form.LastEvent.Text != "inspect routing" {
		t.Fatalf("preview submission mutated Form owner: %+v", s.Composers.Form)
	}

	// Light theme and narrow viewport build cleanly without panic.
	s.Dark = false
	narrowTester := newGalleryTester(t, func() { s.View() }, 390, 844)
	narrowTester.SetLocale("en")
	narrowTester.Frame()
}

func TestComposerCompletionGalleryRegistrationAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-02")
	if !ok {
		t.Fatal("Composer-02 not registered")
	}
	if entry.ID != "composer-completion" || entry.Index != 744 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-02 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-02 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 900)
	tt.SetLocale("en")

	// Open Composer-02 detail page, trigger #codex, Tab to xhigh, accept and submit.
	s.RestoreBrowserLocation("#components/Composer-02")
	tt.Frame()
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-02 on detail page: %v", err)
	}
	tt.Type("#codex")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if s.Composers.CompletionForm.Composer.Text != "#gpt-5.4(xhigh) " {
		t.Fatalf("Composer-02 detail completion text = %q", s.Composers.CompletionForm.Composer.Text)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Composers.CompletionForm.LastAction != "submitted" || len(s.Composers.CompletionForm.LastEvent.References) != 1 {
		t.Fatalf("Composer-02 detail submit failed: %+v", s.Composers.CompletionForm)
	}
	if s.Composers.CompletionModule.LastAction != "" || s.Composers.CompletionPreview.LastAction != "" {
		t.Fatal("Composer-02 detail submission leaked into Module or Preview owners")
	}

	// Verify independent Preview owner in browserPreview.
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		s.browserPreview(entry)
	}, 720, 460)
	previewTester.SetLocale("en")
	if err := previewTester.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-02 preview: %v", err)
	}
	previewTester.Type("@tests")
	previewTester.Key(0, ui.KeyTab)
	previewState := &s.Composers.CompletionPreview.Composer
	if previewState.Text != "@tests/" || len(previewState.References()) != 0 {
		t.Fatalf("Composer-02 preview folder browse = %q, refs = %+v", previewState.Text, previewState.References())
	}
	previewTester.Type("com")
	previewTester.Key(0, ui.KeyTab)
	if previewState.Text != "@tests/composer/" || len(previewState.References()) != 0 {
		t.Fatalf("Composer-02 preview nested browse = %q, refs = %+v", previewState.Text, previewState.References())
	}
	previewTester.Key(0, ui.KeyTab)
	previewTester.Type("@scripts")
	// Fuzzy search offers the folder for direct selection before a slash is typed.
	previewTester.Key(0, ui.KeyEnter)
	if previewState.Text != "@attachments_test.go @scripts/ " {
		t.Fatalf("Composer-02 preview completion text = %q", previewState.Text)
	}
	refs := previewState.References()
	if len(refs) != 2 || refs[0].Category != "file" || refs[0].FullToken != "@tests/composer/attachments_test.go" ||
		refs[1].Category != "folder" || refs[1].FullToken != "@scripts/" {
		t.Fatalf("Composer-02 preview references = %+v", refs)
	}
	if _, ok := previewTester.Find("Remove scripts/"); ok {
		t.Fatal("reference chips should be hidden from the bottom dock by default")
	}
	s.Composers.CompletionPreview.ShowDockRefs.Set(true)
	previewTester.Frame()
	refChip, ok := previewTester.Find("Remove scripts/")
	send, hasSend := previewTester.Find("Send")
	if !ok || !hasSend || refChip.Y < send.Y || refChip.Y+refChip.H > send.Y+send.H {
		t.Fatalf("reference remove control is outside the send row: chip=%+v send=%+v", refChip, send)
	}
	if err := previewTester.Click("Remove scripts/"); err != nil {
		t.Fatalf("remove reference from Composer-02 toolbar: %v", err)
	}
	if previewState.Text != "@attachments_test.go " || len(previewState.References()) != 1 {
		t.Fatalf("Composer-02 chip removal left draft %q, refs=%+v", previewState.Text, previewState.References())
	}
	if s.Composers.CompletionForm.Composer.Text != "" {
		t.Fatalf("Composer-02 preview mutated Form owner: %q", s.Composers.CompletionForm.Composer.Text)
	}
	if err := tt.Click("@tests/ Browse tests/"); err != nil {
		t.Fatalf("open tests with the Composer-02 quick trigger: %v", err)
	}
	if text := s.Composers.CompletionForm.Composer.Text; text != "@tests/" || !tt.Focused("Message composer") {
		t.Fatalf("Composer-02 quick browse draft = %q, focused = %t", text, tt.Focused("Message composer"))
	}
	if _, ok := tt.AccessNamed("tests/composer/"); !ok {
		t.Fatal("Composer-02 quick browse did not show tests/composer/")
	}
}

func TestComposerCompletionDistinctOutlineAndSingleSettingsHeading(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-02")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(lang)
			tt.Frame()

			entry, ok := LookupCatalogCode("Composer-02")
			if !ok {
				t.Fatal("Composer-02 not registered")
			}
			s.locale = lang
			detail := entry.sections(s)
			if len(detail.Stages) != 2 {
				t.Fatalf("Composer-02 stages = %d, want 2", len(detail.Stages))
			}
			firstTitle := detail.Stages[0].Title
			secondTitle := detail.Stages[1].Title
			pageTitle := composerCompletionCopy(lang, "Title")
			if firstTitle == pageTitle {
				t.Fatalf("Composer-02 stage 1 title %q duplicates page title %q", firstTitle, pageTitle)
			}
			if strings.EqualFold(firstTitle, secondTitle) || strings.HasPrefix(strings.ToLower(secondTitle), strings.ToLower(firstTitle[:min(len(firstTitle), 8)])) {
				t.Fatalf("Composer-02 TOC entries share prefix: %q vs %q", firstTitle, secondTitle)
			}

			// Verify both TOC items are distinct and clickable, and the settings section title is not duplicated in body.
			toc1 := galleryText(lang, "browserContents01", map[string]any{"section": firstTitle})
			toc2 := galleryText(lang, "browserContents01", map[string]any{"section": secondTitle})
			r1, ok1 := tt.Find(toc1)
			r2, ok2 := tt.Find(toc2)
			if !ok1 || !ok2 || r1.W <= 0 || r2.W <= 0 {
				t.Fatalf("Composer-02 TOC buttons missing: toc1=%q(%v) toc2=%q(%v)", toc1, ok1, toc2, ok2)
			}

			sectionTitle := composerCompletionCopy(lang, "StageSettings")
			visibleCount := 0
			headingCount := 0
			for _, node := range tt.AccessAll() {
				if node.Name != sectionTitle {
					continue
				}
				if node.Role == ui.RoleHeading {
					headingCount++
				}
				if node.Role != ui.RoleRegion && node.Role != ui.RoleGroup {
					visibleCount++
				}
			}
			if visibleCount != 1 || headingCount != 1 {
				t.Fatalf("Composer-02 settings title %q counts: visible=%d (want 1), heading=%d (want 1)", sectionTitle, visibleCount, headingCount)
			}
			mustClick(t, tt, toc2)
			if s.documentState().Active != "completion-settings" {
				t.Fatalf("clicking Composer-02 settings TOC did not select completion-settings: active=%q", s.documentState().Active)
			}
		})
	}
}

func TestComposerAttachmentsGalleryRegistrationAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-03")
	if !ok {
		t.Fatal("Composer-03 not registered")
	}
	if entry.ID != "composer-attachments" || entry.Index != 745 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-03 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-03 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 900)
	tt.SetLocale("en")

	// Open Composer-03 detail page: verify pre-seeded attachments and collapsed card.
	s.RestoreBrowserLocation("#components/Composer-03")
	tt.Frame()
	if s.Composers.AttachmentsForm.Files == nil || s.Composers.AttachmentsForm.Files.Len() != 2 {
		t.Fatalf("expected 2 pre-seeded files on Form owner, got %v", s.Composers.AttachmentsForm.Files)
	}
	if len(s.Composers.AttachmentsForm.Composer.PastedSnippets()) != 1 {
		t.Fatalf("expected 1 pre-seeded pasted snippet on Form owner, got %d", len(s.Composers.AttachmentsForm.Composer.PastedSnippets()))
	}

	// Click image thumbnail to open ImageViewer, then Escape to close.
	if err := tt.Click("Inspect image latency-overview.png"); err != nil {
		t.Fatalf("open ImageViewer from Composer-03 thumbnail: %v", err)
	}
	if !s.Composers.AttachmentsForm.Viewer.IsOpen() {
		t.Fatal("expected ImageViewer to open on Form owner")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Composers.AttachmentsForm.Viewer.IsOpen() {
		t.Fatal("expected Escape to close ImageViewer on Form owner")
	}

	// Expand collapsed pasted card and restore it into the editor, then submit.
	if err := tt.Click("Preview pasted text (14 lines)"); err != nil {
		t.Fatalf("open pasted card popover: %v", err)
	}
	if err := tt.Click("Restore to editor"); err != nil {
		t.Fatalf("restore pasted card to editor: %v", err)
	}
	if len(s.Composers.AttachmentsForm.Composer.PastedSnippets()) != 0 {
		t.Fatalf("expected pasted card removed after restore, got %d", len(s.Composers.AttachmentsForm.Composer.PastedSnippets()))
	}
	if s.Composers.AttachmentsForm.Composer.Text == "" {
		t.Fatal("expected restored log text inside editor")
	}
	if err := tt.Click("Send"); err != nil {
		t.Fatalf("submit Composer-03 detail form: %v", err)
	}
	if s.Composers.AttachmentsForm.LastAction != "submitted" || len(s.Composers.AttachmentsForm.LastEvent.Attachments) != 2 {
		t.Fatalf("unexpected Composer-03 submit event: %+v", s.Composers.AttachmentsForm)
	}
	if s.Composers.AttachmentsModule.LastAction != "" || s.Composers.AttachmentsPreview.LastAction != "" {
		t.Fatal("Composer-03 Form submission leaked into Module or Preview owners")
	}

	// Verify independent Preview owner in browserPreview (light theme).
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		s.browserPreview(entry)
	}, 720, 460)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if s.Composers.AttachmentsPreview.Files == nil || s.Composers.AttachmentsPreview.Files.Len() != 2 {
		t.Fatalf("expected 2 pre-seeded files on Preview owner")
	}
	if err := previewTester.Click("Send"); err != nil {
		t.Fatalf("submit Composer-03 preview: %v", err)
	}
	if s.Composers.AttachmentsPreview.LastAction != "submitted" {
		t.Fatalf("expected Preview owner submission, got %+v", s.Composers.AttachmentsPreview)
	}

	// Light theme and narrow viewport build cleanly without panic.
	s.Dark = false
	narrowTester := newGalleryTester(t, func() { s.View() }, 390, 844)
	narrowTester.SetLocale("en")
	narrowTester.Frame()
	s.Close()
}

func TestComposerAttachmentsInlineAnchorsAndResetSync(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	t.Cleanup(func() { s.Close() })

	tt := newGalleryTester(t, func() { s.View() }, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/Composer-03")
	tt.Frame()

	d := &s.Composers.AttachmentsForm
	// Initial seeded state has a realistic draft bound 1-to-1 with all 3 attachments.
	for _, want := range []string{"[Image 1]", "[File 1]", "[Paste 1]"} {
		if !strings.Contains(d.Composer.Text, want) {
			t.Fatalf("expected seeded draft to contain %q, got %q", want, d.Composer.Text)
		}
	}

	// Removing the seeded screenshot chip from the Dock removes [Image 1] while keeping [File 1] & [Paste 1].
	if err := tt.Click("Remove latency-overview.png"); err != nil {
		t.Fatalf("click Remove latency-overview.png: %v", err)
	}
	tt.Frame()
	if d.Files.Len() != 1 || strings.Contains(d.Composer.Text, "[Image 1]") {
		t.Fatalf("removing seeded screenshot chip must also remove [Image 1]; files=%d text=%q", d.Files.Len(), d.Composer.Text)
	}
	if !strings.Contains(d.Composer.Text, "[File 1]") || !strings.Contains(d.Composer.Text, "[Paste 1]") {
		t.Fatalf("expected remaining seeded anchors preserved, got %q", d.Composer.Text)
	}

	// Inserting a new screenshot continues cleanly at [Image 2] and removes cleanly via its chip.
	if err := tt.Click("Insert screenshot"); err != nil {
		t.Fatalf("click Insert screenshot: %v", err)
	}
	tt.Frame()
	if d.Files.Len() != 2 || !strings.Contains(d.Composer.Text, "[Image 2]") {
		t.Fatalf("expected 2 files and [Image 2] after Insert screenshot, got files=%d text=%q", d.Files.Len(), d.Composer.Text)
	}
	if err := tt.Click("Remove capture-01.png"); err != nil {
		t.Fatalf("click Remove capture-01.png: %v", err)
	}
	tt.Frame()
	if d.Files.Len() != 1 || strings.Contains(d.Composer.Text, "[Image 2]") {
		t.Fatalf("removing capture-01.png must also remove [Image 2]; files=%d text=%q", d.Files.Len(), d.Composer.Text)
	}

	// Reset attachments restores all 3 attachments and their matching 3 inline anchors cleanly.
	if err := tt.Click("Reset attachments"); err != nil {
		t.Fatalf("click Reset attachments: %v", err)
	}
	tt.Frame()
	if d.Files.Len() != 2 || len(d.Composer.PastedSnippets()) != 1 {
		t.Fatalf("Reset attachments expected 2 files & 1 snippet, got files=%d snippets=%d", d.Files.Len(), len(d.Composer.PastedSnippets()))
	}
	for _, want := range []string{"[Image 1]", "[File 1]", "[Paste 1]"} {
		if !strings.Contains(d.Composer.Text, want) {
			t.Fatalf("Reset attachments missing seeded anchor %q in %q", want, d.Composer.Text)
		}
	}

	// Clear attachments removes all chips and strips all 3 anchors while preserving surrounding prose.
	if err := tt.Click("Clear attachments"); err != nil {
		t.Fatalf("click Clear attachments: %v", err)
	}
	tt.Frame()
	if d.Files.Len() != 0 || len(d.Composer.PastedSnippets()) != 0 {
		t.Fatalf("Clear attachments left attachments behind: files=%d snippets=%d", d.Files.Len(), len(d.Composer.PastedSnippets()))
	}
	for _, orphan := range []string{"[Image 1]", "[File 1]", "[Paste 1]"} {
		if strings.Contains(d.Composer.Text, orphan) {
			t.Fatalf("Clear attachments left orphan anchor %q in %q", orphan, d.Composer.Text)
		}
	}

	// Clear all empties both draft text and all attachments so user can start blank.
	if err := tt.Click("Reset attachments"); err != nil {
		t.Fatalf("click Reset attachments before Clear all: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Clear all"); err != nil {
		t.Fatalf("click Clear all: %v", err)
	}
	tt.Frame()
	if d.Composer.Text != "" || d.Files.Len() != 0 || len(d.Composer.PastedSnippets()) != 0 {
		t.Fatalf("Clear all left state behind: text=%q files=%d snippets=%d", d.Composer.Text, d.Files.Len(), len(d.Composer.PastedSnippets()))
	}
}

func TestComposerAttachmentsCatalogCardKeepsSendVisible(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-03")
	if !ok {
		t.Fatal("Composer-03 not registered")
	}
	s := New()
	t.Cleanup(s.Close)

	cardW := float32(300)
	previewH := catalogPreviewHeight(entry)
	tt := newGalleryTester(t, func() {
		mode := theme.AppearanceLight
		if s.Dark {
			mode = theme.AppearanceDark
		}
		theme.Adopt(ui.NewSignal(mode))
		s.renderCatalogCard(entry, cardW, previewH)
	}, 360, 480)
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-03 catalog card editor: %v", err)
	}
	tt.Type("line one\nline two\nline three\nline four")
	tt.Frame()

	sendRect, ok := tt.Find("Send")
	if !ok {
		t.Fatal("Send button missing in 300-DIP Composer-03 catalog card")
	}
	if sendRect.W <= 0 || sendRect.H <= 0 || sendRect.Y+sendRect.H > previewH {
		t.Fatalf("Send button clipped in 300-DIP Composer-03 catalog card: rect=%+v previewH=%v", sendRect, previewH)
	}
	if err := tt.Click("Send"); err != nil {
		t.Fatalf("click Send in 300-DIP Composer-03 catalog card: %v", err)
	}
	if s.Composers.AttachmentsPreview.LastAction != "submitted" {
		t.Fatalf("expected catalog preview submission, got %+v", s.Composers.AttachmentsPreview)
	}
}

func TestGalleryCloseCancelsComposerAttachmentPreparation(t *testing.T) {
	s := New()
	s.ComponentsOnly = true

	prepare := ui.NewSignal(false)
	queued := false
	tt := newGalleryTester(t, func() {
		s.View()
		ui.Watch(prepare.Get, func(active, _ bool) {
			if active {
				queued = s.Composers.AttachmentsForm.Files.EnqueuePNGBytes(ui.Current(), "abandoned.png", composerAttachmentsChartPNG(), dropzone.BatchOptions{})
			}
		})
	}, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/Composer-03")
	tt.Frame()

	files := s.Composers.AttachmentsForm.Files
	if files == nil {
		t.Fatal("expected seeded AttachmentsForm.Files")
	}
	prepare.Set(true)
	if !queued {
		t.Fatal("EnqueuePNGBytes returned false")
	}

	s.Close()
	files.FlushAsync()
	if files.Len() != 0 {
		t.Fatalf("expected Gallery.Close to clear items and prevent queued screenshot from applying: len=%d", files.Len())
	}
	if files.PendingAsync() {
		t.Fatal("PendingAsync still true after Gallery.Close and FlushAsync")
	}
	if s.Composers.AttachmentsForm.Files != nil {
		t.Fatal("expected AttachmentsForm.Files cleared on Gallery.Close")
	}
}

func TestComposerToolbarGalleryRegistrationAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-04")
	if !ok {
		t.Fatal("Composer-04 not registered")
	}
	if entry.ID != "composer-toolbar" || entry.Index != 746 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-04 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-04 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/Composer-04")
	tt.Frame()

	// Open the embedded modelpicker.Picker capsule inside Composer-04 toolbar and test 3-tier speed + permission.
	if err := tt.Click("GPT-6.2 Sol · Codex · xhigh · Auto Review"); err != nil {
		t.Fatalf("open embedded modelpicker.Picker on Composer-04: %v", err)
	}
	if err := tt.Click("Ultrafast"); err != nil {
		t.Fatalf("select Ultrafast speed tier in Composer-04 popover: %v", err)
	}
	if s.Composers.ToolbarForm.Speed != "ultrafast" || !s.Composers.ToolbarForm.Fast {
		t.Fatalf("expected ToolbarForm.Speed=ultrafast and Fast=true, got speed=%q fast=%v", s.Composers.ToolbarForm.Speed, s.Composers.ToolbarForm.Fast)
	}
	if s.Composers.ToolbarModule.Fast || s.Composers.ToolbarPreview.Fast {
		t.Fatal("ToolbarForm.Fast leaked into Module or Preview owners")
	}
	if err := tt.Click("Full Access"); err != nil {
		t.Fatalf("select Full Access permission in Composer-04 popover: %v", err)
	}
	if s.Composers.ToolbarForm.Permission != "full-access" {
		t.Fatalf("ToolbarForm.Permission = %q, want full-access", s.Composers.ToolbarForm.Permission)
	}
	tt.Key(0, ui.KeyEscape)

	// Pin Plan mode via "+" menu on Detail Form owner.
	if err := tt.Click("More actions"); err != nil {
		t.Fatalf("open + menu on Composer-04: %v", err)
	}
	if err := tt.Click("Pin Plan mode to toolbar"); err != nil {
		t.Fatalf("pin Plan mode on Composer-04: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	if !s.Composers.ToolbarForm.Composer.IsActionPinned("plan") {
		t.Fatal("expected Plan mode pinned on ToolbarForm")
	}
	if s.Composers.ToolbarModule.Composer.IsActionPinned("plan") || s.Composers.ToolbarPreview.Composer.IsActionPinned("plan") {
		t.Fatal("ToolbarForm pin leaked into Module or Preview owners")
	}

	if err := tt.Click("Context capacity 78.0%"); err != nil {
		t.Fatalf("open context capacity on Composer-04: %v", err)
	}
	if !s.Composers.ToolbarForm.Context.Open() {
		t.Fatal("Composer-04 context ring did not open")
	}
	tt.Key(0, ui.KeyEscape)

	// Submit on Detail Form owner and confirm owner isolation.
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-04 editor: %v", err)
	}
	tt.Type("check toolbar wiring")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Composers.ToolbarForm.LastAction != "submitted" {
		t.Fatalf("expected ToolbarForm submit, got %+v", s.Composers.ToolbarForm)
	}
	if s.Composers.ToolbarModule.LastAction != "" || s.Composers.ToolbarPreview.LastAction != "" {
		t.Fatal("ToolbarForm submission leaked into Module or Preview owners")
	}
}

func TestComposerToolbarUsesAttachmentStageAlignment(t *testing.T) {
	var attachments composerAttachmentsDemo
	t.Cleanup(attachments.close)
	var toolbar composerToolbarDemo
	t.Cleanup(toolbar.close)
	s := New()
	t.Cleanup(s.Close)
	renderBounds := func(view func()) ui.Rect {
		t.Helper()
		tt := newGalleryTester(t, view, 960, 360)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		return originalSizeBounds(t, tt, "Message composer")
	}
	want := renderBounds(func() { renderComposerAttachments(&attachments, false, nil) })
	got := renderBounds(func() { s.renderComposerToolbar(&toolbar, false) })
	if got.X != want.X || got.W != want.W {
		t.Fatalf("toolbar editor x=%v width=%v, attachment editor x=%v width=%v", got.X, got.W, want.X, want.W)
	}
}

func TestComposerToolbarAddContextUsesDraftAndFilePicker(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ConfigureHost(func(fn func()) { fn() })
	payload := []byte("package example\n")
	s.ConfigureFilePicker(func(_ dropzone.PickerRequest, deliver func(HostFileSelection)) {
		deliver(HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "snippet.go", Size: int64(len(payload)), Data: payload},
		}})
	})
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-04")
	tt := newGalleryTester(t, s.View, 960, 990)
	tt.SetLocale("en")
	mustClick(t, tt, "Message composer")
	tt.Type("Check the draft")
	d := &s.Composers.ToolbarForm

	mustClick(t, tt, "More actions")
	for _, label := range []string{"Web search", "Browser tools", "MCP connectors"} {
		if tt.HasText(label) {
			t.Fatalf("the add context menu contains %q", label)
		}
	}
	shot(t, tt, "composer-05-add-context")
	tt.Key(0, ui.KeyEscape)

	openAction := func(label string) {
		t.Helper()
		mustClick(t, tt, "More actions")
		mustClick(t, tt, label)
	}
	openAction("Commands")
	if d.Composer.Text != "Check the draft" || !tt.HasText("/plan") {
		t.Fatal("opening Commands changed the draft or failed to show /plan")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Composer.Text != "Check the draft" {
		t.Fatal("dismissing Commands changed the draft")
	}
	openAction("Commands")
	tt.Key(0, ui.KeyEnter)
	if !d.Composer.PlanMode || d.Composer.Text != "Check the draft" {
		t.Fatal("selecting /plan did not toggle Plan while retaining the draft")
	}
	openAction("Skills")
	tt.Key(0, ui.KeyEnter)
	if refs := d.Composer.References(); len(refs) != 1 || refs[0].ID != "skill-mila-ui" {
		t.Fatalf("skill selection did not register a reference: %+v", refs)
	}
	openAction("Reference a folder")
	if tt.HasText("README.md") {
		t.Fatal("the folder action did not open the folder category")
	}
	tt.Key(0, ui.KeyEnter)
	if refs := d.Composer.References(); len(refs) != 2 || refs[1].Category != "folder" {
		t.Fatalf("folder action did not attach a workspace reference: %+v", refs)
	}
	openAction("Add images or files")
	if items := d.Files.Items(); len(items) != 1 || items[0].Name != "snippet.go" || !slices.Equal(items[0].Data, payload) {
		t.Fatalf("file contents did not reach the current Composer: %+v", items)
	}
}

func TestComposerToolbarCatalogCardFitsWithoutClipping(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-04")
	if !ok {
		t.Fatal("Composer-04 not registered")
	}
	s := New()
	t.Cleanup(s.Close)

	cardW := float32(300)
	previewH := catalogPreviewHeight(entry)
	tt := newGalleryTester(t, func() {
		mode := theme.AppearanceLight
		if s.Dark {
			mode = theme.AppearanceDark
		}
		theme.Adopt(ui.NewSignal(mode))
		s.renderCatalogCard(entry, cardW, previewH)
	}, 360, 480)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	for _, lbl := range []string{"More actions", "Context capacity 78.0%", "Send"} {
		rect, ok := tt.Find(lbl)
		if !ok {
			t.Fatalf("control %q missing in 300-DIP Composer-04 catalog card", lbl)
		}
		if rect.W <= 0 || rect.H <= 0 || rect.Y+rect.H > previewH+4 {
			t.Fatalf("control %q clipped in 300-DIP Composer-04 catalog card: rect=%+v previewH=%v", lbl, rect, previewH)
		}
	}
}

func TestComposerActionGuardsMidPressDisableFocusAndWindowState(t *testing.T) {
	disabled := ui.NewSignal(false)
	ignore := ui.NewSignal(false)
	var focusableClicks, keepFocusClicks int
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(8)).Disabled(disabled).IgnoreInput(ignore).Children(func() {
			composerAction(button.Button("Primary action", button.Options{
				Style: button.Style{Size: button.Small},
			}).Key("primary"), func() {
				focusableClicks++
			})
			composerAction(button.Button("Keep focus action", button.Options{
				Style: button.Style{Size: button.Small},
			}).Key("keep-focus").KeepFocus(), func() {
				keepFocusClicks++
			})
		})
	}, 360, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	primary, ok := tt.AccessByRole(ui.RoleButton, "Primary action")
	if !ok {
		t.Fatal("missing Primary action button")
	}
	keepFocus, ok := tt.AccessByRole(ui.RoleButton, "Keep focus action")
	if !ok {
		t.Fatal("missing Keep focus action button")
	}

	// 1. Secondary button capture steal onto Primary action must not fire.
	for _, secondary := range []int{1, 2} {
		tt.PressButton(keepFocus.Bounds.Center(), 0, 1)
		tt.PressButton(primary.Bounds.Center(), secondary, 1)
		tt.ReleaseButton(primary.Bounds.Center(), 0)
		tt.ReleaseButton(primary.Bounds.Center(), secondary)
		if focusableClicks != 0 {
			t.Fatalf("secondary button %d stole click on Primary action", secondary)
		}
	}

	// 2. Mid-press ancestor disable/re-enable (without intervening layout frame) on KeepFocus button must not resurrect click.
	tt.Press(keepFocus.Bounds.Center(), 0)
	disabled.Set(true)
	ui.Flush()
	disabled.Set(false)
	ui.Flush()
	tt.Release(keepFocus.Bounds.Center())
	if keepFocusClicks != 0 {
		t.Fatalf("mid-press disable/re-enable resurrected KeepFocus click (%d)", keepFocusClicks)
	}

	// 3. Mid-press IgnoreInput suppression must cancel the release.
	tt.Press(keepFocus.Bounds.Center(), 0)
	ignore.Set(true)
	ui.Flush()
	tt.Release(keepFocus.Bounds.Center())
	ignore.Set(false)
	tt.Frame()
	if keepFocusClicks != 0 {
		t.Fatalf("mid-press IgnoreInput(true) still fired KeepFocus click (%d)", keepFocusClicks)
	}

	// 4. Mid-press focus loss via Tab must cancel the press.
	tt.Press(primary.Bounds.Center(), 0)
	tt.Key(0, ui.KeyTab)
	tt.Release(primary.Bounds.Center())
	if focusableClicks != 0 {
		t.Fatalf("mid-press Tab focus loss still fired click (%d)", focusableClicks)
	}

	// 5. Inactive or hidden window suppresses activation.
	tt.SetWindowActive(false)
	tt.ClickAt(primary.Bounds.Center())
	if focusableClicks != 0 {
		t.Fatalf("inactive window fired composerAction (%d)", focusableClicks)
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	if err := tt.Focus("Primary action"); err == nil {
		tt.Key(0, ui.KeyEnter)
	}
	if focusableClicks != 0 {
		t.Fatalf("hidden window fired composerAction (%d)", focusableClicks)
	}
	tt.SetWindowHidden(false)
	tt.Frame()

	// 6. Normal click, KeepFocus click, Enter, and Space all work cleanly.
	tt.ClickAt(primary.Bounds.Center())
	tt.ClickAt(keepFocus.Bounds.Center())
	if focusableClicks != 1 || keepFocusClicks != 1 {
		t.Fatalf("normal clicks failed: primary=%d keepFocus=%d", focusableClicks, keepFocusClicks)
	}
	if err := tt.Focus("Primary action"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if focusableClicks != 3 {
		t.Fatalf("keyboard activation failed: primary=%d, want 3", focusableClicks)
	}
}

func (s *State) renderCatalogCard(e CatalogEntry, cardWidth, previewHeight float32) {
	s.Browser.LastFrameVisiblePreviews++
	s.catalogCard(e, func() catalogTile { return catalogTile{width: cardWidth, height: previewHeight} })
}
