package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComposerGalleryRegistrationAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-01")
	if !ok {
		t.Fatal("Composer-01 not registered")
	}
	if entry.ID != "composer-shell" || entry.Index != 743 || entry.Doc != "docs/components/composer.md" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "AI 输入框" {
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
	if entry.ID != "composer-completion" || entry.Index != 744 || entry.Doc != "docs/components/composer.md" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-02 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "AI 输入框" {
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
	previewTester.Type("@tool")
	previewTester.Key(0, ui.KeyEnter)
	if s.Composers.CompletionPreview.Composer.Text != "@ui/composer/toolbar.go " {
		t.Fatalf("Composer-02 preview completion text = %q", s.Composers.CompletionPreview.Composer.Text)
	}
	if s.Composers.CompletionForm.Composer.Text != "" {
		t.Fatalf("Composer-02 preview mutated Form owner: %q", s.Composers.CompletionForm.Composer.Text)
	}
}
