package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatingPanelGalleryFormsBilingual(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for i, code := range []string{"FloatingPanel-01", "FloatingPanel-02", "FloatingPanel-03"} {
			entry, ok := LookupCatalogCode(code)
			if !ok {
				t.Fatalf("missing catalog entry %s", code)
			}
			if entry.Index != 766+i {
				t.Fatalf("unexpected index for %s: %d", code, entry.Index)
			}
			s := New()
			s.locale = locale
			s.FloatingPanels.Forms[i].ReduceMotion = true
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				entry.render(s, c, demoSize{ContentWidth: 760})
			}, 920, 680)
			tt.SetLocale(locale)
			tt.Advance(time.Second)
			settled := builds
			tt.Advance(time.Second)
			if builds != settled || tt.FramePending() {
				t.Fatalf("%s (%s) kept rebuilding while closed (builds %d -> %d, pending=%v)", code, locale, settled, builds, tt.FramePending())
			}
		}
	}
}

func TestFloatingPanelSessionRenameAndAIHelper(t *testing.T) {
	s := New()
	s.locale = "en"
	d := &s.FloatingPanels.Forms[0]
	d.ReduceMotion = true
	entry, _ := LookupCatalogCode("FloatingPanel-01")

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		entry.render(s, c, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt.SetLocale("en")

	firstTitle := d.Sessions[0].Title
	if err := tt.Click("Rename session: " + firstTitle); err != nil {
		t.Fatal(err)
	}
	if !d.RenameState.IsOpen() {
		t.Fatal("rename floating panel did not open")
	}

	if err := tt.Click("Insert prefix atlas-"); err != nil {
		t.Fatal(err)
	}
	if got := d.RenameState.Draft(); got != "atlas-"+firstTitle {
		t.Fatalf("expected prefixed draft, got %q", got)
	}

	if err := tt.Click("AI rename"); err != nil {
		t.Fatal(err)
	}
	if !d.AIBusy {
		t.Fatal("AI rename should enter busy state")
	}
	tt.Advance(600 * time.Millisecond)
	if d.AIBusy {
		t.Fatal("AI rename should complete after timer")
	}
	if got := d.RenameState.Draft(); got != d.Sessions[0].Suggestion[0] {
		t.Fatalf("expected AI suggestion %q, got %q", d.Sessions[0].Suggestion[0], got)
	}

	tt.Key(0, ui.KeyEnter)
	if d.RenameState.IsOpen() {
		t.Fatal("Enter did not save and close session rename panel")
	}
	if d.Sessions[0].Title != d.Sessions[0].Suggestion[0] {
		t.Fatalf("expected adopted session title, got %q", d.Sessions[0].Title)
	}
}

func TestFloatingPanelQuickNoteAndComposableForm(t *testing.T) {
	// FloatingPanel-02: Quick Note Panel
	s2 := New()
	s2.locale = "en"
	d2 := &s2.FloatingPanels.Forms[1]
	d2.ReduceMotion = true
	entry2, _ := LookupCatalogCode("FloatingPanel-02")
	tt2 := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		entry2.render(s2, c, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt2.SetLocale("en")

	initialNotes := len(d2.Notes)
	if err := tt2.Click("Add note"); err != nil {
		t.Fatal(err)
	}
	if !d2.NoteState.IsOpen() {
		t.Fatal("note floating panel did not open")
	}
	if err := tt2.Click("Add checklist item"); err != nil {
		t.Fatal(err)
	}
	tt2.Type("Ship floating panel")
	tt2.Key(ui.Ctrl, ui.KeyEnter)
	if d2.NoteState.IsOpen() {
		t.Fatal("Ctrl+Enter did not submit note panel")
	}
	if len(d2.Notes) != initialNotes+1 || d2.Notes[0] != "- [ ] Ship floating panel" {
		t.Fatalf("unexpected notes after submit: %v", d2.Notes)
	}

	// FloatingPanel-03: Composable Form Panel
	s3 := New()
	s3.locale = "en"
	d3 := &s3.FloatingPanels.Forms[2]
	d3.ReduceMotion = true
	entry3, _ := LookupCatalogCode("FloatingPanel-03")
	tt3 := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		entry3.render(s3, c, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt3.SetLocale("en")

	if err := tt3.Click("Edit project"); err != nil {
		t.Fatal(err)
	}
	if !d3.FormState.IsOpen() {
		t.Fatal("composable form floating panel did not open")
	}
	d3.DraftName = "Beacon Studio"
	d3.DraftTag = "beacon-"
	tt3.Frame()
	if err := tt3.Click("Save changes"); err != nil {
		t.Fatal(err)
	}
	if d3.FormState.IsOpen() {
		t.Fatal("Save changes did not close composable form panel")
	}
	if d3.ProjectName != "Beacon Studio" || d3.ProjectTag != "beacon-" {
		t.Fatalf("unexpected project fields: name=%q tag=%q", d3.ProjectName, d3.ProjectTag)
	}
}

func TestFloatingPanelLocaleSwitchRefreshesUntouchedAndPreservesEdits(t *testing.T) {
	s := New()
	s.locale = "zh-Hans"
	for i := range 3 {
		s.FloatingPanels.Forms[i].ReduceMotion = true
	}

	e0, _ := LookupCatalogCode("FloatingPanel-01")
	e1, _ := LookupCatalogCode("FloatingPanel-02")
	e2, _ := LookupCatalogCode("FloatingPanel-03")
	activeEntry := e0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		activeEntry.render(s, c, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt.SetLocale("zh-Hans")

	// Render all 3 forms initially in zh-Hans.
	activeEntry = e1
	tt.Frame()
	activeEntry = e2
	tt.Frame()
	activeEntry = e0
	tt.Frame()

	// Make user edits on session 0, notes, and a separate untouched form vs edited form.
	d0 := &s.FloatingPanels.Forms[0]
	d1 := &s.FloatingPanels.Forms[1]
	d2 := &s.FloatingPanels.Forms[2]
	if d0.Sessions[0].Title != floatingPanelCopy("zh-Hans", "Session0Title") {
		t.Fatalf("expected zh-Hans seed session title, got %q", d0.Sessions[0].Title)
	}
	d0.Sessions[0].Title = "Custom Session Title"
	d1.Notes = append([]string{"User custom note"}, d1.Notes...)
	// Leave d2.ProjectSummary untouched on Forms[2], and edit Modules[2].ProjectSummary.
	s.FloatingPanels.Modules[2].ensure("zh-Hans")
	s.FloatingPanels.Modules[2].ProjectSummary = "Custom project summary"

	// Switch locale to English and render all 3 forms.
	s.locale = "en"
	tt.SetLocale("en")
	activeEntry = e0
	tt.Frame()
	activeEntry = e1
	tt.Frame()
	activeEntry = e2
	tt.Frame()
	s.FloatingPanels.Modules[2].ensure("en")

	// Session 0 edit preserved; sessions 1 & 2 and suggestions refreshed to English.
	if d0.Sessions[0].Title != "Custom Session Title" {
		t.Fatalf("user-edited session title was overwritten on locale switch: %q", d0.Sessions[0].Title)
	}
	if d0.Sessions[1].Title != floatingPanelCopy("en", "Session1Title") {
		t.Fatalf("untouched session title did not refresh to en: %q", d0.Sessions[1].Title)
	}
	if d0.Sessions[0].Suggestion[0] != floatingPanelCopy("en", "Session0SuggestA") {
		t.Fatalf("session suggestion did not refresh to en: %q", d0.Sessions[0].Suggestion[0])
	}

	// Custom note preserved; seed notes refreshed to English.
	if d1.Notes[0] != "User custom note" {
		t.Fatalf("user-added note was lost on locale switch: %v", d1.Notes)
	}
	if d1.Notes[1] != floatingPanelCopy("en", "NoteSeed0") || d1.Notes[2] != floatingPanelCopy("en", "NoteSeed1") {
		t.Fatalf("seed notes did not refresh to en: %v", d1.Notes)
	}

	// Untouched project summary refreshed to English; edited summary preserved.
	if d2.ProjectSummary != floatingPanelCopy("en", "ProjectSeedSummary") {
		t.Fatalf("untouched project summary did not refresh to en: %q", d2.ProjectSummary)
	}
	if s.FloatingPanels.Modules[2].ProjectSummary != "Custom project summary" {
		t.Fatalf("user-edited project summary was overwritten: %q", s.FloatingPanels.Modules[2].ProjectSummary)
	}
}

func TestFloatingPanelPreviewDetailModuleIsolationAndSnippets(t *testing.T) {
	s := New()
	s.locale = "en"
	for i := range 3 {
		s.FloatingPanels.Forms[i].ReduceMotion = true
		s.FloatingPanels.Modules[i].ReduceMotion = true
		s.FloatingPanels.Previews[i].ReduceMotion = true
	}

	entry0, _ := LookupCatalogCode("FloatingPanel-01")
	mode := "preview"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		switch mode {
		case "preview":
			s.browserPreview(c, entry0)
		case "detail":
			s.Browser.ModuleStageOnly = false
			entry0.render(s, c, demoSize{ContentWidth: 760})
		case "module":
			s.Browser.ModuleStageOnly = true
			entry0.render(s, c, demoSize{ContentWidth: 760})
		}
	}, 960, 680)
	tt.SetLocale("en")

	// Open rename panel in Preview stage: must NOT affect Detail or Module states.
	previewTitle := s.FloatingPanels.Previews[0].Sessions[0].Title
	if err := tt.Click("Rename session: " + previewTitle); err != nil {
		t.Fatal(err)
	}
	if !s.FloatingPanels.Previews[0].RenameState.IsOpen() {
		t.Fatal("preview rename panel did not open")
	}
	if s.FloatingPanels.Forms[0].RenameState.IsOpen() || s.FloatingPanels.Modules[0].RenameState.IsOpen() {
		t.Fatal("preview state leaked into detail or module state")
	}

	// Switch to Detail stage and open there: must NOT affect Module state.
	mode = "detail"
	tt.Frame()
	detailTitle := s.FloatingPanels.Forms[0].Sessions[0].Title
	if err := tt.Click("Rename session: " + detailTitle); err != nil {
		t.Fatal(err)
	}
	if !s.FloatingPanels.Forms[0].RenameState.IsOpen() {
		t.Fatal("detail rename panel did not open")
	}
	if s.FloatingPanels.Modules[0].RenameState.IsOpen() {
		t.Fatal("detail state leaked into module state")
	}

	// Switch to Module stage: independent closed state initially, opens cleanly.
	mode = "module"
	tt.Frame()
	if s.FloatingPanels.Modules[0].RenameState.IsOpen() {
		t.Fatal("module rename panel should start closed independently")
	}
	moduleTitle := s.FloatingPanels.Modules[0].Sessions[0].Title
	if err := tt.Click("Rename session: " + moduleTitle); err != nil {
		t.Fatal(err)
	}
	if !s.FloatingPanels.Modules[0].RenameState.IsOpen() {
		t.Fatal("module rename panel did not open")
	}

	// Verify code snippets highlight the distinguishing calls for all 3 forms.
	code0 := floatingPanelCode(0, "en", &s.FloatingPanels.Forms[0])
	for _, want := range []string{"Bind(&row.Handle)", "OpenDraft", "DraftToken()", "ReplaceDraftForToken", "win.Update"} {
		if !strings.Contains(code0, want) {
			t.Fatalf("FloatingPanel-01 snippet missing %q:\n%s", want, code0)
		}
	}
	code1 := floatingPanelCode(1, "en", &s.FloatingPanels.Forms[1])
	for _, want := range []string{"ConfirmUnchanged: true", "Add checklist item", "ReplaceDraft"} {
		if !strings.Contains(code1, want) {
			t.Fatalf("FloatingPanel-02 snippet missing %q:\n%s", want, code1)
		}
	}
	code2 := floatingPanelCode(2, "en", &s.FloatingPanels.Forms[2])
	for _, want := range []string{"floatingpanel.Trigger", "model.Form.Open"} {
		if !strings.Contains(code2, want) {
			t.Fatalf("FloatingPanel-03 snippet missing %q:\n%s", want, code2)
		}
	}
}
