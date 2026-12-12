package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStateCloseDisposesDocumentsAndRetainedStates(t *testing.T) {
	s := New()
	s.ComponentsOnly = true

	// Populate detail documents, catalog search expansion, module documents,
	// command palette items, and deferred code entries.
	s.RestoreBrowserLocation("#components?q=Badge")
	tt := newGalleryTester(t, s.View, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if len(s.Browser.SearchExpanded) == 0 {
		t.Fatal("expected Browser.SearchExpanded to be populated")
	}

	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if len(s.Browser.Expanded) == 0 {
		t.Fatal("expected Browser.Expanded to be populated after rendering normal detail view")
	}
	if len(s.Browser.Documents) == 0 {
		t.Fatal("expected Browser.Documents to be populated after rendering detail view")
	}

	s.RestoreBrowserLocation("#components/module/badge")
	tt.Frame()
	if len(s.Browser.ModuleDocuments) == 0 {
		t.Fatal("expected Browser.ModuleDocuments to be populated after rendering module view")
	}

	s.openBrowserPalette()
	tt.Frame()
	if len(s.Browser.paletteItems) == 0 {
		t.Fatal("expected Browser.paletteItems to be populated when palette opens")
	}
	s.Browser.Palette.Open.Set(false)
	s.Browser.deferredCode = append(s.Browser.deferredCode, deferredCodeEntry{ID: "sample", Label: "Sample", Code: "x()"})

	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt.Frame()
	if s.Keybindings.Form == nil {
		t.Fatal("expected Keybindings.Form to be initialized")
	}
	s.Keybindings.Form.Panel.AddRecorder.Start()
	if !s.Keybindings.Form.Panel.AddRecorder.Recording() {
		t.Fatal("expected keybindings recorder to enter recording state")
	}
	keybindingsForm := s.Keybindings.Form

	s.Shortcuts.Forms[1].PrimaryState.Start()
	s.Shortcuts.Modules[1].Rows[0].State.Start()
	if !s.Shortcuts.Forms[1].PrimaryState.Recording() || !s.Shortcuts.Modules[1].Rows[0].State.Recording() {
		t.Fatal("expected shortcut recorders to enter recording state")
	}

	var anchor floatingpanel.Anchor
	newGalleryTester(t, func() { anchor.Bind(ui.Text("Panel anchor")) }, 300, 100)
	s.FloatingPanels.Forms[0].RenameState.Open(&anchor)
	s.FloatingPanels.Modules[1].NoteState.Open(&anchor)
	s.FloatingPanels.Previews[2].FormState.Open(&anchor)
	if !s.FloatingPanels.Forms[0].RenameState.IsOpen() ||
		!s.FloatingPanels.Modules[1].NoteState.IsOpen() ||
		!s.FloatingPanels.Previews[2].FormState.IsOpen() {
		t.Fatal("expected floating panel states to be open before Close")
	}

	// Open a live HoverCard scope, a HelpTip HoverScope, and a SessionHoverCards scope
	// so all three are simultaneously open before State.Close().
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	hoverTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderHoverCardInline(&s.HoverCards.Forms[0])
		})
	}, 800, 600, reduced)
	hoverTT.SetLocale("en")
	hoverTT.Frame()
	hoverChip, ok := hoverTT.AccessByRole(ui.RoleButton, "internal/http/router.go")
	if !ok {
		t.Fatal("missing HoverCard trigger chip")
	}
	hoverTT.MoveTo(hoverChip.Bounds.Center())
	hoverTT.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !s.HoverCards.Forms[0].Scope.IsOpen() {
		t.Fatal("expected HoverCards.Forms[0].Scope to be open before Close")
	}

	s.HelpTips.BasicForm.seed()
	s.HelpTips.BasicForm.TriggerKey.Set("hover")
	helpTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderHelpTipBasicShowcase(&s.HelpTips.BasicForm, false)
		})
	}, 800, 600, reduced)
	helpTT.SetLocale("en")
	helpTT.Frame()
	helpBtn, ok := helpTT.AccessByRole(ui.RoleButton, helpTipCopy("en", "QuotaHelpTitle"))
	if !ok {
		t.Fatal("missing HelpTip trigger button")
	}
	helpTT.MoveTo(helpBtn.Bounds.Center())
	helpTT.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !s.HelpTips.BasicForm.HoverScope.IsOpen() {
		t.Fatal("expected HelpTips.BasicForm.HoverScope to be open before Close")
	}

	sessionTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderSessionHoverTriggers(&s.SessionHoverCards.Form, false)
		})
	}, 800, 600, reduced)
	sessionTT.SetLocale("en")
	sessionTT.Frame()
	sessRow, ok := sessionTT.AccessByRole(ui.RoleButton, navHoverCopy("en", "TriggerSession"))
	if !ok {
		t.Fatal("missing SessionHoverCards trigger")
	}
	sessionTT.MoveTo(sessRow.Bounds.Center())
	sessionTT.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	if !s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatal("expected SessionHoverCards.Form.Scope to be open before Close")
	}

	s.Query = "Badge"
	s.catalogProjectionFor("")
	if s.Browser.unscopedFilter == nil || s.Browser.catalogFilterLocale != "en" {
		t.Fatal("expected the unscoped query projection to be populated")
	}
	s.Close()
	// Second Close call must be an idempotent no-op.
	s.Close()

	if s.Browser.Documents != nil || s.Browser.ModuleDocuments != nil {
		t.Fatal("Close did not clear Browser.Documents and Browser.ModuleDocuments")
	}
	if s.Browser.unscopedFilter != nil || s.Browser.catalogFilterLocale != "" {
		t.Fatal("Close did not clear the unscoped query projection")
	}
	if s.Browser.Expanded != nil || s.Browser.SearchExpanded != nil || s.Browser.deferredCode != nil || s.Browser.paletteItems != nil {
		t.Fatal("Close did not clear Expanded, SearchExpanded, deferredCode, and paletteItems")
	}
	if s.Keybindings.Form != nil || s.Keybindings.Module != nil || s.Keybindings.Preview != nil {
		t.Fatal("Close did not release Keybindings owners")
	}
	if keybindingsForm.Panel.AddRecorder.Recording() {
		t.Fatal("Close did not close Keybindings AddRecorder")
	}
	if s.Shortcuts.Forms[1].PrimaryState.Recording() || s.Shortcuts.Modules[1].Rows[0].State.Recording() {
		t.Fatal("Close did not close Shortcuts recorder states")
	}
	if s.FloatingPanels.Forms[0].RenameState.IsOpen() ||
		s.FloatingPanels.Modules[1].NoteState.IsOpen() ||
		s.FloatingPanels.Previews[2].FormState.IsOpen() {
		t.Fatal("Close did not close FloatingPanels states")
	}
	if s.HoverCards.Forms[0].Scope.IsOpen() || s.HelpTips.BasicForm.HoverScope.IsOpen() || s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatal("Close did not close open hover scopes")
	}
}
