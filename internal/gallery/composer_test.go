package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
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
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 900)
	tt.SetLocale("en")

	// Open detail page: toggle narrow width and submit a prompt on Form owner.
	s.RestoreBrowserLocation("#components/Composer-01")
	tt.Frame()
	if err := tt.Click("Narrow (360 px)"); err != nil {
		t.Fatalf("switch narrow width on detail page: %v", err)
	}
	if s.Composers.Form.WidthKey != "narrow" || s.Composers.Module.WidthKey == "narrow" {
		t.Fatalf("detail width state not isolated: form=%q module=%q", s.Composers.Form.WidthKey, s.Composers.Module.WidthKey)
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
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		s.browserPreview(c, entry)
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
	narrowTester := ui.NewTester(func(c *ui.Context) { s.View(c) }, 390, 844)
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
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 900)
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
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		s.browserPreview(c, entry)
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
	s.Composers.CompletionPreview.ShowDockRefs = true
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
	if _, ok := tt.Access("tests/composer/"); !ok {
		t.Fatal("Composer-02 quick browse did not show tests/composer/")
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
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 900)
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
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		s.browserPreview(c, entry)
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
	narrowTester := ui.NewTester(func(c *ui.Context) { s.View(c) }, 390, 844)
	narrowTester.SetLocale("en")
	narrowTester.Frame()
	s.Close()
}

func TestComposerAttachmentsInlineAnchorsAndResetSync(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	t.Cleanup(func() { s.Close() })

	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 900)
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(s.Dark))
		s.renderCatalogCard(c, entry, cardW, previewH)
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
	var svc ui.Services
	tt := ui.NewTester(func(c *ui.Context) {
		svc = c.Services()
		s.View(c)
	}, 1280, 900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/Composer-03")
	tt.Frame()

	files := s.Composers.AttachmentsForm.Files
	if files == nil {
		t.Fatal("expected seeded AttachmentsForm.Files")
	}
	if !files.EnqueuePNGBytes(svc, "abandoned.png", composerAttachmentsChartPNG()) {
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
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 1900)
	tt.SetLocale("en")
	s.RestoreBrowserLocation("#components/Composer-04")
	tt.Frame()

	// Open the embedded ExecutionPicker capsule inside Composer-04 toolbar and test 3-tier speed + permission.
	if err := tt.Click("GPT-6.2 Sol · xhigh · Auto Review"); err != nil {
		t.Fatalf("open embedded ExecutionPicker on Composer-04: %v", err)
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
	renderBounds := func(view func(*ui.Context)) ui.Rect {
		t.Helper()
		tt := ui.NewTester(view, 960, 360)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		return originalSizeBounds(t, tt, "Message composer")
	}
	want := renderBounds(func(c *ui.Context) { renderComposerAttachments(c, &attachments, false, nil) })
	got := renderBounds(func(c *ui.Context) { s.renderComposerToolbar(c, &toolbar, false) })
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
	tt := ui.NewTester(s.View, 960, 990)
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(s.Dark))
		s.renderCatalogCard(c, entry, cardW, previewH)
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

func TestComposerSettingsGalleryAndLivePreferences(t *testing.T) {
	// Part A: Verify Composer-02 mounts shared Card 2 (Command palette & completion) right on the page.
	s2 := New()
	t.Cleanup(s2.Close)
	s2.ComponentsOnly = true
	tt2 := ui.NewTester(func(c *ui.Context) { s2.View(c) }, 1280, 1800)
	tt2.SetLocale("en")
	s2.RestoreBrowserLocation("#components/Composer-02")
	tt2.Frame()
	if err := tt2.Click("Folders first"); err != nil {
		t.Fatalf("Composer-02 switch mention order to Folders first: %v", err)
	}
	if s2.Composers.CompletionForm.MentionOrder != "folder" || s2.Composers.CompletionModule.MentionOrder == "folder" {
		t.Fatalf("Composer-02 mention order not isolated: form=%q module=%q", s2.Composers.CompletionForm.MentionOrder, s2.Composers.CompletionModule.MentionOrder)
	}
	if sw, ok := tt2.AccessByRole(ui.RoleSwitch, "Include hidden dotfiles"); !ok {
		t.Fatal("Composer-02 missing Include hidden dotfiles switch")
	} else {
		tt2.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	}
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-02 editor: %v", err)
	}
	tt2.Type("@.gitignore")
	if _, ok := tt2.Access(".gitignore"); !ok {
		t.Fatal("expected .gitignore in Composer-02 @ suggestions after enabling Include hidden dotfiles")
	}
	tt2.Key(0, ui.KeyEnter)
	if s2.Composers.CompletionForm.LastPicked != "@.gitignore" {
		t.Fatalf("expected Composer-02 MRU LastPicked=@.gitignore, got %q", s2.Composers.CompletionForm.LastPicked)
	}
	if sw, ok := tt2.AccessByRole(ui.RoleSwitch, "Tab opens folders (Enter selects folder)"); !ok {
		t.Fatal("Composer-02 missing Tab opens folders switch")
	} else {
		tt2.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	}
	s2.Composers.CompletionForm.Composer.ClearDraft()
	tt2.Frame()
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("refocus Composer-02 editor: %v", err)
	}
	tt2.Type("@tests")
	tt2.Key(0, ui.KeyTab)
	if s2.Composers.CompletionForm.Composer.Text != "@tests/ " {
		t.Fatalf("with drill-down disabled on Composer-02, Tab should commit folder directly: got %q", s2.Composers.CompletionForm.Composer.Text)
	}
	if err := tt2.Click("Reset"); err != nil {
		t.Fatalf("Composer-02 click Reset: %v", err)
	}
	if !s2.Composers.CompletionForm.isCompletionDefault() {
		t.Fatalf("Composer-02 Reset did not restore default completion preferences: %+v", s2.Composers.CompletionForm)
	}

	// Part B: Verify Composer-08 (AI Composer Settings Overview) mounts all 3 shared ui/settings cards.
	entry, ok := LookupCatalogCode("Composer-08")
	if !ok {
		t.Fatal("Composer-08 not registered")
	}
	if entry.ID != "composer-settings" || entry.Index != 749 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-08 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-08 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 5200)
	tt.SetLocale("en")

	s.RestoreBrowserLocation("#components/Composer-08")
	tt.Frame()
	editor := originalSizeBounds(t, tt, "Message composer")
	inputCard := originalSizeBounds(t, tt, "Input & submission")
	if inputCard.Y < editor.Y+editor.H {
		t.Fatal("Card 1 (Input & submission) must follow the live preview composer on Composer-08")
	}
	for _, cardTitle := range []string{
		"Input & submission",
		"Multi-slot draft box",
		"Command palette & completion",
		"Attachments & long paste",
		"WorkingBar & top utility rail",
		"Orchestration queue & batches",
	} {
		if !tt.HasText(cardTitle) {
			t.Fatalf("Composer-08 overview did not mount settings card %q", cardTitle)
		}
	}

	// Toggle Card 6 follow-up mode and verify owner isolation + live shortcut guide popover.
	if err := tt.Click("Steer now"); err != nil {
		t.Fatalf("switch follow-up mode to Steer now: %v", err)
	}
	if s.Composers.SettingsForm.FollowUpMode != "steer" || s.Composers.SettingsModule.FollowUpMode == "steer" {
		t.Fatalf("SettingsForm FollowUpMode not isolated: form=%q module=%q", s.Composers.SettingsForm.FollowUpMode, s.Composers.SettingsModule.FollowUpMode)
	}
	if err := tt.Click("Keyboard shortcuts"); err != nil {
		t.Fatalf("open Keyboard shortcuts popover on Composer-08: %v", err)
	}
	if !tt.HasText("Queue follow-up") {
		t.Fatal("Keyboard shortcuts popover did not dynamically reflect Steer->Queue override")
	}
	tt.Key(0, ui.KeyEscape)

	// Insert screenshot button inserts an inline anchor when InlineAnchors is enabled.
	if err := tt.Click("Insert screenshot"); err != nil {
		t.Fatalf("click Insert screenshot on Composer-08: %v", err)
	}
	tt.Frame()
	if !strings.Contains(s.Composers.SettingsForm.Composer.Text, "[Image 1]") {
		t.Fatalf("Insert screenshot did not insert [Image 1] anchor: text=%q", s.Composers.SettingsForm.Composer.Text)
	}

	// Toggle Card 1 usage border mode and Plan card tint, then verify Reset all restores them.
	if err := tt.Click("Green / Amber / Red"); err != nil {
		t.Fatalf("switch Usage border mode to semantic on Composer-08: %v", err)
	}
	if s.Composers.SettingsForm.UsageBorderMode != "semantic" {
		t.Fatalf("UsageBorderMode = %q, want semantic", s.Composers.SettingsForm.UsageBorderMode)
	}
	planTintSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Plan mode card tint")
	if !ok {
		t.Fatal("missing Plan mode card tint switch on Composer-08")
	}
	tt.ClickAt(planTintSwitch.Bounds.X+planTintSwitch.Bounds.W/2, planTintSwitch.Bounds.Y+planTintSwitch.Bounds.H/2)
	if s.Composers.SettingsForm.PlanCardTint {
		t.Fatal("PlanCardTint should be false after toggling off")
	}

	// Reset all restores defaults cleanly.
	if err := tt.Click("Reset all"); err != nil {
		t.Fatalf("click Reset all: %v", err)
	}
	if !s.Composers.SettingsForm.isDefault() {
		t.Fatalf("Reset all did not restore default preferences: %+v", s.Composers.SettingsForm)
	}
	if s.Composers.SettingsForm.UsageBorderMode != "monochrome" || !s.Composers.SettingsForm.PlanCardTint || s.Composers.SettingsForm.UsageRemaining != 78 {
		t.Fatalf("Reset all did not restore usage border defaults: mode=%q tint=%v rem=%.0f",
			s.Composers.SettingsForm.UsageBorderMode, s.Composers.SettingsForm.PlanCardTint, s.Composers.SettingsForm.UsageRemaining)
	}

	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		s.browserPreview(c, entry)
	}, 720, 720)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if !previewTester.HasText("Input & submission") {
		t.Fatal("Composer-08 browserPreview did not render Card 1 settings")
	}
}

func TestComposerUtilityRailWorkingSettings(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-05")
	tt := ui.NewTester(s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()

	heading, ok := tt.AccessByRole(ui.RoleHeading, "Interactive example")
	if !ok {
		t.Fatalf("Composer-05 stage heading is missing: %v", heading.Bounds)
	}
	previousBottom := heading.Bounds.Y + heading.Bounds.H
	code, ok := tt.AccessByRole(ui.RoleButton, "Copy: Composer-05 · Go")
	if !ok || code.Bounds.Y < previousBottom {
		t.Fatal("Composer-05 usage code must follow the interactive stage and settings")
	}

	clickOriginalSize(t, tt, "Details")
	if !tt.HasText("Token breakdown") || !tt.HasText("Cache hit rate") {
		t.Fatal("the narrow WorkingBar lost its full round details")
	}
	tt.Key(0, ui.KeyEscape)
	clickOriginalSize(t, tt, "Paused")
	d := &s.Composers.UtilityRailForm
	if d.WorkingExecKey != "paused" || d.GoalStatusKey != "active" {
		t.Fatal("execution controls should pause WorkingBar independently of Goal")
	}
	clickOriginalSize(t, tt, "Working")
	scrollTo := func(label string) {
		box := originalSizeBounds(t, tt, label)
		tt.Scroll(373, 645, 0, box.Y-330)
		tt.Frame()
	}
	scrollTo("Elapsed, item 1 of 12")
	clickOriginalSize(t, tt, "Elapsed, item 1 of 12")
	tt.Key(0, ui.KeyDown)
	clickOriginalSize(t, tt, "On the bar · Output speed")
	settings := d.WorkingSettings
	options := settings.metrics("en", settings.snapshot("en").Ref, false, "", false)
	if len(options.IDs) != 3 || options.IDs[0] != "total" || options.IDs[1] != "elapsed" || options.IDs[2] != "speed" {
		t.Fatalf("reading settings did not reach the bar: %v", options.IDs)
	}
	if !slices.Equal(options.DetailIDs, workingMetricIDs) {
		t.Fatal("inline reading choices removed data from Details")
	}

	const groupGrip = "Model settings, item 1 of 4"
	scrollTo(groupGrip)
	clickOriginalSize(t, tt, groupGrip)
	tt.Key(0, ui.KeyDown)
	const cacheHit = "Quality · Cache hit rate"
	scrollTo(cacheHit)
	clickOriginalSize(t, tt, cacheHit)

	const todoGrip = "Todo checklist, item 1 of 5"
	scrollTo(todoGrip)
	first := originalSizeBounds(t, tt, todoGrip)
	second := originalSizeBounds(t, tt, "Goal status, item 2 of 5")
	if first.H != 32 {
		t.Fatalf("tool sorting grip = %.0f DIP, want the 32-DIP compact grip", first.H)
	}
	x, y := first.X+first.W/2, first.Y+first.H/2
	toY := second.Y + second.H - 1
	tt.Press(x, y)
	tt.Move(x, toY)
	tt.Release(x, toY)
	tt.Frame()
	if d.RailItems[0].ID != "goal" {
		t.Fatalf("compact tool drag did not change the toolbar order: %v", d.RailItems)
	}
	clickComposerSelect(t, tt, "Todo checklist · Visibility")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if d.RailItems[1].Mode != "off" {
		t.Fatalf("tool mode did not reach the reordered item: %v", d.RailItems)
	}

	s.documentState().Pending = "preview"
	tt.Frame()
	clickOriginalSize(t, tt, "Details")
	options = settings.metrics("en", options.Slot, false, "", false)
	if len(options.DetailIDs) == 0 || options.DetailIDs[0] != "elapsed" ||
		slices.Contains(options.DetailIDs, "hit") || tt.HasText("85.7") {
		t.Fatal("the Details popover did not adopt the new group order and reading visibility")
	}
	if !slices.Equal(options.IDs, []string{"total", "elapsed", "speed"}) {
		t.Fatal("changing Details also changed the inline readings")
	}
}

func clickComposerSelect(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
	if !ok {
		t.Fatalf("missing picker %q", label)
	}
	b := trigger.Bounds
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
}

func TestComposerOrchestrationGalleryAndLiveWorkflow(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-06")
	if !ok {
		t.Fatal("Composer-06 not registered")
	}
	if entry.ID != "composer-orchestration" || entry.Index != 764 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-06 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" || sidebarBadge(entry) != "06" {
		t.Fatalf("unexpected Composer-06 navigation: %s / %s / %s", entry.NavigationGroup, entry.NavigationModule, sidebarBadge(entry))
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 1000)
	tt.SetLocale("en")

	s.RestoreBrowserLocation("#components/Composer-06")
	tt.Frame()

	// Verify default above-TopTray placement renders rail, WorkingBar, /compact barrier, and merged turn badge.
	if !tt.HasText("Queue") || !tt.HasText("Working") || !tt.HasText("/compact") || !tt.HasText("+2") {
		t.Fatal("Composer-06 did not render seeded orchestration rail and WorkingBar")
	}
	if tt.HasText("WorkingBar settings") {
		t.Fatal("Composer-06 should use the WorkingBar without duplicating the Composer-05 settings section")
	}
	controls, ok := tt.Find("Inside Card")
	usage, hasUsage := tt.Find(galleryText("en", "documentCodeCopy"))
	if !ok || !hasUsage || controls.Y >= usage.Y {
		t.Fatal("Composer-06 controls must appear before the Go code footer")
	}
	clickOriginalSize(t, tt, "Details")
	if !tt.HasText("Token breakdown") {
		t.Fatal("Composer-06 should use the same full WorkingBar details as Composer-05")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Switch placement to Inside Card and verify Form owner stays isolated from Module owner.
	if err := tt.Click("Inside Card"); err != nil {
		t.Fatalf("switch to Inside Card: %v", err)
	}
	if s.Composers.OrchestrationForm.PlacementKey != "card" || s.Composers.OrchestrationModule.PlacementKey == "card" {
		t.Fatalf("Composer-06 placement not isolated: form=%q module=%q",
			s.Composers.OrchestrationForm.PlacementKey, s.Composers.OrchestrationModule.PlacementKey)
	}

	// Seeded head is a protected system callback; checkout must reject it.
	blocks := s.Composers.OrchestrationForm.Composer.OrchestrationBlocks()
	if len(blocks) < 2 || blocks[0].Source != composer.TurnSourceAgentCallback {
		t.Fatalf("expected seeded front callback in Composer-06, got %+v", blocks)
	}
	if s.Composers.OrchestrationForm.Composer.CheckoutBlock(blocks[0].ID) {
		t.Fatal("seeded front system callback must not allow checkout")
	}
	// Dispatch the front callback, then check out user turn #1 -> dispatch must pause safely.
	if _, ok := s.Composers.OrchestrationForm.Composer.PopNextBlock(); !ok {
		t.Fatal("failed to pop seeded front callback")
	}
	blocks = s.Composers.OrchestrationForm.Composer.OrchestrationBlocks()
	if len(blocks) == 0 || !s.Composers.OrchestrationForm.Composer.CheckoutBlock(blocks[0].ID) {
		t.Fatal("failed to checkout seeded turn #1")
	}
	tt.Frame()
	if err := tt.Click("Complete Turn"); err != nil {
		t.Fatalf("click Complete Turn while checked out: %v", err)
	}
	if s.Composers.OrchestrationForm.LastAction != "dispatch-paused" {
		t.Fatalf("expected dispatch-paused when head block is checked out, got %q", s.Composers.OrchestrationForm.LastAction)
	}

	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		s.browserPreview(c, entry)
	}, 720, 560)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if !previewTester.HasText("Queue") {
		t.Fatal("Composer-06 browserPreview did not render orchestration rail")
	}
}

func TestComposerUtilityRailGallery(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-05")
	if !ok {
		t.Fatal("Composer-05 not registered")
	}
	if entry.ID != composerUtilityRailID || entry.Index != 763 || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-05 identity: %+v", entry)
	}
	if sidebarBadge(entry) != "05" {
		t.Fatalf("Composer-05 sidebar badge = %q, want 05", sidebarBadge(entry))
	}

	s := New()
	t.Cleanup(s.Close)
	s.locale = "en"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		detail := entry.sections(s)
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(16).Gap(12).Children(func() {
				s.renderDocumentDetail(c, detail, 720)
			})
		})
	}, 780, 960)
	tt.SetLocale("en")
	tt.Frame()

	// Goal starts active, then clicking "Goal off" hides the Goal trigger cleanly.
	if _, ok := tt.Find("Goal"); !ok {
		t.Fatal("expected active Goal trigger in Composer-05")
	}
	if err := tt.Click("Goal off"); err != nil {
		t.Fatalf("click Goal off: %v", err)
	}
	if _, ok := tt.Find("Goal"); ok {
		t.Fatal("expected Goal trigger to hide when switched to Goal off")
	}
	if s.Composers.UtilityRailModule.GoalStatusKey == "inactive" {
		t.Fatal("expected UtilityRailForm and UtilityRailModule owners to stay isolated")
	}
	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		s.browserPreview(c, entry)
	}, 720, 420)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if _, ok := previewTester.Find("Goal"); !ok {
		t.Fatal("Composer-05 browserPreview did not render Goal trigger")
	}
}

func TestComposerOrchestrationChineseActionsAvoidDemoWording(t *testing.T) {
	if got := galleryText("zh-Hans", "composerOrchBtnDispatch"); got != "完成本轮" {
		t.Fatalf("composerOrchBtnDispatch(zh-Hans) = %q, want %q", got, "完成本轮")
	}
	if got := galleryText("zh-Hans", "composerOrchBtnReset"); got != "重置" {
		t.Fatalf("composerOrchBtnReset(zh-Hans) = %q, want %q", got, "重置")
	}
}
