package gallery

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
			s.FloatingPanels.ensure().Forms[i].ReduceMotion.Set(true)

			tt := newGalleryTester(t, func() {
				c := ui.Current()

				c.SetTheme(theme.Theme(false))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 920, 680)
			tt.SetLocale(locale)
			tt.Advance(time.Second)
			settled := tt.Stats().Frames
			tt.Advance(time.Second)
			if tt.Stats().Frames != settled || galleryPending(tt) {
				t.Fatalf("%s (%s) kept scheduling work while closed (frames %d -> %d, pending=%v)", code, locale, settled, tt.Stats().Frames, galleryPending(tt))
			}
		}
	}
}

func TestFloatingPanelSessionRenameAndAIHelper(t *testing.T) {
	s := New()
	s.locale = "en"
	d := &s.FloatingPanels.ensure().Forms[0]
	d.ReduceMotion.Set(true)
	entry, _ := LookupCatalogCode("FloatingPanel-01")

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		entry.render(s, demoSize{ContentWidth: 760})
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
	if !d.AIBusy.Peek() {
		t.Fatal("AI rename should enter busy state")
	}
	tt.Advance(600 * time.Millisecond)
	if d.AIBusy.Peek() {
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

func TestFloatingPanelSessionRenameSourceRevision(t *testing.T) {
	for _, tc := range []struct {
		name          string
		refreshBefore bool
		replaceID     bool
	}{
		{name: "source refreshed before Enter", refreshBefore: true},
		{name: "host advanced revision after render"},
		{name: "host replaced ID after render", replaceID: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			s.locale = "en"
			d := &s.FloatingPanels.ensure().Forms[0]
			d.ReduceMotion.Set(true)
			entry, _ := LookupCatalogCode("FloatingPanel-01")
			var rejection string
			tt := newGalleryTester(t, func() {
				// Capture the host's error before TextPanel consumes the new source.
				c := ui.Current()
				ui.Watch(d.RenameState.Error, func(err, _ string) {
					if err != "" {
						rejection = err
					}
				})
				c.SetTheme(theme.Theme(false))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 960, 680)
			tt.SetLocale("en")
			session := &d.Sessions[0]
			open := func() {
				t.Helper()
				if err := tt.Click("Rename session: " + session.Title); err != nil {
					t.Fatal(err)
				}
			}

			open()
			tt.Type("Stale draft")
			if got := d.RenameState.Draft(); got != "Stale draft" {
				t.Fatalf("draft = %q, want stale draft", got)
			}
			token := d.RenameState.DraftToken()
			if !token.Valid() {
				t.Fatal("open draft did not yield a valid token")
			}
			const latest = "Updated session title"
			session.Title = latest
			if tc.replaceID {
				session.ID = "session-104/title"
			} else {
				session.Revision++
			}
			revision := session.Revision
			if tc.refreshBefore {
				session.publish()
				tt.Frame()
				if got := d.RenameState.Draft(); got != latest {
					t.Fatalf("source sync set draft to %q, want %q", got, latest)
				}
			}

			// Enter uses the committed editor's callback. Without a refresh it
			// submits the old source to the updated host.
			tt.Key(0, ui.KeyEnter)
			if !tc.refreshBefore {
				session.publish()
				tt.Frame()
			}
			if session.Title != latest || session.Revision != revision {
				t.Fatalf("confirmation changed the host to %q at revision %d", session.Title, session.Revision)
			}
			wantRejection := ""
			if !tc.refreshBefore {
				wantRejection = "This value changed. Review the latest text."
			}
			if rejection != wantRejection {
				t.Fatalf("host error = %q, want %q", rejection, wantRejection)
			}
			wantOpen := !tc.refreshBefore && !tc.replaceID
			if d.RenameState.IsOpen() != wantOpen {
				t.Fatalf("open = %v after Enter, want %v", d.RenameState.IsOpen(), wantOpen)
			}
			if wantOpen {
				if got := d.RenameState.Draft(); got != latest {
					t.Fatalf("refreshed draft = %q, want %q", got, latest)
				}
			}
			if d.RenameState.ReplaceDraftForToken(token, "Stale suggestion") {
				t.Fatal("previous source's suggestion replaced the draft")
			}
			if wantOpen {
				tt.Key(0, ui.KeyEscape)
			}
			open()
			if d.RenameState.Draft() != latest || d.RenameState.Error() != "" {
				t.Fatalf("reopened with draft %q and error %q", d.RenameState.Draft(), d.RenameState.Error())
			}
			tt.Type("New session title")
			if err := tt.Click("Save name"); err != nil {
				t.Fatal(err)
			}
			if d.RenameState.IsOpen() || session.Title != "New session title" || session.Revision != revision+1 {
				t.Fatalf("save left open=%v, title=%q, revision=%d", d.RenameState.IsOpen(), session.Title, session.Revision)
			}
		})
	}
}

func TestFloatingPanelQuickNoteAndComposableForm(t *testing.T) {
	// FloatingPanel-02: Quick Note Panel
	s2 := New()
	s2.locale = "en"
	d2 := &s2.FloatingPanels.ensure().Forms[1]
	d2.ReduceMotion.Set(true)
	entry2, _ := LookupCatalogCode("FloatingPanel-02")
	tt2 := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		entry2.render(s2, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt2.SetLocale("en")

	initialNotes := len(d2.Notes.Peek())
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
	if len(d2.Notes.Peek()) != initialNotes+1 || d2.Notes.Peek()[0] != "- [ ] Ship floating panel" {
		t.Fatalf("unexpected notes after submit: %v", d2.Notes.Peek())
	}

	duplicate := floatingPanelCopy("en", "NoteSeed0")
	mustClick(t, tt2, "Add note")
	tt2.Type(duplicate)
	tt2.Key(ui.Ctrl, ui.KeyEnter)
	if notes := d2.Notes.Peek(); len(notes) != initialNotes+2 || notes[0] != duplicate {
		t.Fatalf("duplicate text was not saved in its own note: %v", notes)
	}
	s2.locale = "zh-Hans"
	tt2.SetLocale(s2.locale)
	tt2.Frame()
	notes := d2.Notes.Peek()
	if len(notes) != 4 || notes[0] != duplicate || notes[1] != "- [ ] Ship floating panel" ||
		notes[2] != floatingPanelCopy(s2.locale, "NoteSeed0") || notes[3] != floatingPanelCopy(s2.locale, "NoteSeed1") {
		t.Fatalf("only the two built-in notes should change language: %v", notes)
	}

	// FloatingPanel-03: Composable Form Panel
	s3 := New()
	s3.locale = "en"
	d3 := &s3.FloatingPanels.ensure().Forms[2]
	d3.ReduceMotion.Set(true)
	entry3, _ := LookupCatalogCode("FloatingPanel-03")
	tt3 := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		entry3.render(s3, demoSize{ContentWidth: 760})
	}, 960, 680)
	tt3.SetLocale("en")

	if err := tt3.Click("Edit project"); err != nil {
		t.Fatal(err)
	}
	if !d3.FormState.IsOpen() {
		t.Fatal("composable form floating panel did not open")
	}
	d3.DraftName.Set("Beacon Studio")
	d3.DraftTag.Set("beacon-")
	tt3.Frame()
	if err := tt3.Click("Save changes"); err != nil {
		t.Fatal(err)
	}
	if d3.FormState.IsOpen() {
		t.Fatal("Save changes did not close composable form panel")
	}
	if d3.ProjectName.Peek() != "Beacon Studio" || d3.ProjectTag.Peek() != "beacon-" {
		t.Fatalf("unexpected project fields: name=%q tag=%q", d3.ProjectName.Peek(), d3.ProjectTag.Peek())
	}
}

func TestFloatingPanelProjectFormFocusAndCorrection(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	s.AdoptAppearance(black)
	s.FloatingPanels.ensure().Forms[2].ReduceMotion.Set(true)
	s.RestoreBrowserLocation("#components/FloatingPanel-03")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	if err := tt.Click("Edit project"); err != nil {
		t.Fatal(err)
	}
	assertField := func(label string, focused bool, edge style.Color) {
		t.Helper()
		field, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok || field.Focused != focused {
			t.Errorf("%s: present=%t focused=%t, want focus=%t", label, ok, field.Focused, focused)
			return
		}
		b := field.Bounds
		if got := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)); got != (color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}) {
			t.Errorf("%s: border %v, want %v", label, got, edge)
		}
	}
	assertField("Project name", true, black.Theme.Focus)
	tt.Key(0, ui.KeyTab)
	assertField("Default session prefix", true, black.Theme.Focus)
	assertField("Project name", false, black.Theme.Border)
	tt.Key(0, ui.KeyTab)
	assertField("Summary", true, black.Theme.Focus)

	name, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
	if !ok {
		t.Fatal("missing project name field")
	}
	tt.ClickAt(ui.Point{X: name.Bounds.X + 15, Y: name.Bounds.Y + name.Bounds.H/2})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if err := tt.Click("Save changes"); err != nil {
		t.Fatal(err)
	}
	const required = "Project name is required."
	name, ok = tt.AccessByRole(ui.RoleTextField, "Project name")
	if !ok || !name.Invalid || name.Description != required {
		t.Fatalf("name should expose its validation error, got %+v", name)
	}
	if _, ok := tt.Find(required); !ok {
		t.Fatal("empty project name did not show a validation message")
	}
	assertField("Project name", true, black.Theme.Danger)
	tt.Type("Beacon Studio")
	assertField("Project name", true, black.Theme.Focus)
	if _, ok := tt.Find(required); ok {
		t.Fatal("validation message remained after editing the name")
	}
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.Find("Beacon Studio"); !ok || !tt.Focused("Edit project") {
		t.Fatal("correcting the name and pressing Enter should save it and return focus to Edit project")
	}
}

func TestFloatingPanelLocaleSwitchRefreshesUntouchedAndPreservesEdits(t *testing.T) {
	s := New()
	s.locale = "zh-Hans"
	for i := range 3 {
		s.FloatingPanels.ensure().Forms[i].ReduceMotion.Set(true)
	}

	e0, _ := LookupCatalogCode("FloatingPanel-01")
	e1, _ := LookupCatalogCode("FloatingPanel-02")
	e2, _ := LookupCatalogCode("FloatingPanel-03")
	activeEntry := ui.NewSignal(0)

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.DynamicOn(activeEntry.Get, func(i int) { []CatalogEntry{e0, e1, e2}[i].render(s, demoSize{ContentWidth: 760}) })
	}, 960, 680)
	tt.SetLocale("zh-Hans")

	// Render all 3 forms initially in zh-Hans.
	activeEntry.Set(1)
	tt.Frame()
	activeEntry.Set(2)
	tt.Frame()
	activeEntry.Set(0)
	tt.Frame()

	// Make user edits on session 0, notes, and a separate untouched form vs edited form.
	d0 := &s.FloatingPanels.Forms[0]
	d1 := &s.FloatingPanels.Forms[1]
	d2 := &s.FloatingPanels.Forms[2]
	if d0.Sessions[0].Title != floatingPanelCopy("zh-Hans", "Session0Title") {
		t.Fatalf("expected zh-Hans seed session title, got %q", d0.Sessions[0].Title)
	}
	d0.Sessions[0].Title = "Custom Session Title"
	d0.Sessions[0].publish()
	d1.Notes.Set(append([]string{"User custom note"}, d1.Notes.Peek()...))
	// Leave the detail summary untouched and edit the module summary.
	s.FloatingPanels.Modules[2].ensure("zh-Hans")
	s.FloatingPanels.Modules[2].ProjectSummary.Set("Custom project summary")

	// Switch locale to English and render all 3 forms.
	s.locale = "en"
	tt.SetLocale("en")
	activeEntry.Set(0)
	tt.Frame()
	activeEntry.Set(1)
	tt.Frame()
	activeEntry.Set(2)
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
	if d1.Notes.Peek()[0] != "User custom note" {
		t.Fatalf("user-added note was lost on locale switch: %v", d1.Notes.Peek())
	}
	if d1.Notes.Peek()[1] != floatingPanelCopy("en", "NoteSeed0") || d1.Notes.Peek()[2] != floatingPanelCopy("en", "NoteSeed1") {
		t.Fatalf("seed notes did not refresh to en: %v", d1.Notes.Peek())
	}

	// Untouched project summary refreshed to English; edited summary preserved.
	if d2.ProjectSummary.Peek() != floatingPanelCopy("en", "ProjectSeedSummary") {
		t.Fatalf("untouched project summary did not refresh to en: %q", d2.ProjectSummary.Peek())
	}
	if s.FloatingPanels.Modules[2].ProjectSummary.Peek() != "Custom project summary" {
		t.Fatalf("user-edited project summary was overwritten: %q", s.FloatingPanels.Modules[2].ProjectSummary.Peek())
	}
}

func TestFloatingPanelPreviewDetailModuleIsolationAndSnippets(t *testing.T) {
	s := New()
	s.locale = "en"
	for i := range 3 {
		s.FloatingPanels.ensure().Forms[i].ReduceMotion.Set(true)
		s.FloatingPanels.Modules[i].ReduceMotion.Set(true)
		s.FloatingPanels.Previews[i].ReduceMotion.Set(true)
	}

	entry0, _ := LookupCatalogCode("FloatingPanel-01")
	mode := ui.NewSignal("preview")
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.DynamicOn(mode.Get, func(mode string) {
			switch mode {
			case "preview":
				s.browserPreview(entry0)
			case "detail":
				s.Browser.ModuleStageOnly = false
				entry0.render(s, demoSize{ContentWidth: 760})
			case "module":
				s.Browser.ModuleStageOnly = true
				entry0.render(s, demoSize{ContentWidth: 760})
			}
		})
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
	mode.Set("detail")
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
	mode.Set("module")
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

	// Verify static compiled code snippets highlight the distinguishing calls for all 3 forms.
	s.Browser.ModuleStageOnly = false
	for i, checks := range [][]string{
		{"row.Anchor.Bind(", "OpenDraft", "floatingpanel.TextPanel(&model.Rename, model.Source.Get,", "DraftToken()", "ReplaceDraftForToken", "win.Update"},
		{"ConfirmUnchanged: true", "floatingpanel.TextPanel(&model.Note, model.Source.Get,", "Add checklist item", "ReplaceDraft"},
		{"floatingpanel.Trigger", "model.Form.Open", "TextAreaBase(model.DraftSummary)"},
	} {
		codeID := fmt.Sprintf("FloatingPanel-%02d", i+1)
		detail := s.floatingPanelSections(i)
		want := compiledExample(codeID)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", codeID, detail.BuildCode != nil)
		}
		for _, needle := range checks {
			if !strings.Contains(want, needle) {
				t.Fatalf("%s snippet missing %q:\n%s", codeID, needle, want)
			}
		}
	}
}

func TestFloatingPanelProjectFormSummaryIMEGuards(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.FloatingPanels.ensure().Forms[2].ReduceMotion.Set(true)
	s.RestoreBrowserLocation("#components/FloatingPanel-03")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")

	if err := tt.Click("Edit project"); err != nil {
		t.Fatal(err)
	}
	// Tab from Project name -> Default session prefix -> Summary.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	summary, ok := tt.AccessByRole(ui.RoleTextField, "Summary")
	if !ok || !summary.Focused {
		t.Fatalf("expected Summary focused after two Tabs, got %+v", summary)
	}
	d := &s.FloatingPanels.Forms[2]
	origDraft := d.DraftSummary.Peek()
	origSaved := d.ProjectSummary.Peek()

	// Move caret to end (clearing Tab's select-all) before starting composition.
	tt.Key(0, ui.KeyRight)

	// During active IME composition, plain Enter, Ctrl/Super+Enter, and Escape
	// must neither insert a newline, submit, nor dismiss the panel.
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Key(ui.Super, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if !d.FormState.IsOpen() {
		t.Fatal("composition-time Enter/Escape closed FloatingPanel-03")
	}
	if strings.Contains(d.DraftSummary.Peek(), "\n") || d.DraftSummary.Peek() != origDraft {
		t.Fatalf("composition-time Enter mutated Summary draft: got %q, want %q", d.DraftSummary.Peek(), origDraft)
	}
	if d.ProjectSummary.Peek() != origSaved {
		t.Fatalf("composition-time keys saved Summary early: got %q", d.ProjectSummary.Peek())
	}

	// Ending composition restores normal Escape dismissal and Ctrl+Enter submit.
	tt.Compose("", 0)
	tt.Type(" updated")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if d.FormState.IsOpen() {
		t.Fatal("Ctrl+Enter after composition ended did not save and close FloatingPanel-03")
	}
	if !strings.HasSuffix(d.ProjectSummary.Peek(), "updated") {
		t.Fatalf("expected updated Summary after Ctrl+Enter, got %q", d.ProjectSummary.Peek())
	}
}

func TestFloatingPanelCompactFieldCompositionBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name, preedit string
		mods          ui.Modifiers
		key           ui.Key
	}{
		{"start/submit", "ni", ui.Ctrl, ui.KeyEnter},
		{"start/escape", "ni", 0, ui.KeyEscape},
		{"end/submit", "", ui.Ctrl, ui.KeyEnter},
		{"end/escape", "", 0, ui.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			d := &s.FloatingPanels.ensure().Forms[2]
			d.ReduceMotion.Set(true)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/FloatingPanel-03")
			var tt *ui.Tester
			var beforeKey func()
			keys := 0
			d.configureForm = func(panel ui.Element) {
				// Start or end composition in capture, after the platform has dispatched
				// the key but before the focused text client receives it.
				panel.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && ev.Key == tc.key {
						keys++
						if beforeKey != nil {
							f := beforeKey
							beforeKey = nil
							f()
						}
					}
				})
			}
			tt = newGalleryTester(t, s.View, 390, 844)
			tt.SetLocale("en")
			if err := tt.Click("Edit project"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Summary") {
				t.Fatal("Summary did not receive focus")
			}
			wantSaved := d.ProjectSummary.Peek()
			const draft = "Updated project summary"
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(draft)
			wantOpen := tc.preedit != ""
			if !wantOpen {
				tt.Compose("ni", 2)
				if tc.key == ui.KeyEnter {
					wantSaved = draft
				}
			}
			beforeKey = func() {
				// Compose repaints the preedit. The existing editor must handle this same key.
				nodes := tt.Stats().Made
				tt.Compose(tc.preedit, len(tc.preedit))
				if tt.Stats().Made != nodes {
					t.Fatal("editor rebuilt between composition and form key")
				}
			}
			tt.KeyPress(tc.mods, tc.key)
			tt.KeyRelease(tc.mods, tc.key)
			if beforeKey != nil {
				t.Fatal("key capture did not inject composition")
			}
			if keys != 1 || d.FormState.IsOpen() != wantOpen || d.ProjectSummary.Peek() != wantSaved {
				t.Fatalf("keys=%d open=%v saved=%q, want 1, %v, %q", keys, d.FormState.IsOpen(), d.ProjectSummary.Peek(), wantOpen, wantSaved)
			}
			if wantOpen && d.DraftSummary.Peek() != draft {
				t.Errorf("composition changed the draft to %q", d.DraftSummary.Peek())
			}
		})
	}
}

func TestFloatingPanelCancelsSuggestionOnCloseAndUnmount(t *testing.T) {
	family := new(floatingPanelFamily).ensure()
	d := &family.Forms[0]
	d.ReduceMotion.Set(true)
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Show(visible, func() { renderFloatingPanel(0, d, false) })
	}, 960, 680)
	tt.SetLocale("en")
	title := d.Sessions[0].Title
	for _, hide := range []bool{false, true} {
		mustClick(t, tt, "Rename session: "+title)
		mustClick(t, tt, "AI rename")
		if !d.AIBusy.Peek() || tt.Timers() == 0 {
			t.Fatal("suggestion timer did not start")
		}
		if hide {
			visible.Set(false)
			tt.Frame()
		} else {
			tt.Key(0, ui.KeyEscape)
		}
		if d.AIBusy.Peek() || tt.Timers() != 0 || d.RenameState.IsOpen() {
			t.Fatalf("hide=%t: open=%t busy=%t timers=%d", hide, d.RenameState.IsOpen(), d.AIBusy.Peek(), tt.Timers())
		}
		visible.Set(true)
		tt.Frame()
		mustClick(t, tt, "Rename session: "+title)
		tt.Advance(time.Second)
		if got := d.RenameState.Draft(); got != title {
			t.Fatalf("stale suggestion changed new draft to %q", got)
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestFloatingPanelSuggestionStopsOnHideAndSourceChange(t *testing.T) {
	family := new(floatingPanelFamily).ensure()
	d := &family.Forms[0]
	d.ReduceMotion.Set(true)
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		renderFloatingPanel(0, d, false)
	}, 960, 680)
	tt.SetLocale("en")
	row := &d.Sessions[0]
	mustClick(t, tt, "Rename session: "+row.Title)
	mustClick(t, tt, "AI rename")
	if !d.AIBusy.Peek() {
		t.Fatal("suggestion never started")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if d.AIBusy.Peek() || tt.Timers() != 0 {
		t.Fatalf("hidden panel busy=%v timers=%d", d.AIBusy.Peek(), tt.Timers())
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if !d.RenameState.IsOpen() || d.RenameState.Draft() != row.Title {
		t.Fatal("restoring the window lost or overwrote its draft")
	}
	mustClick(t, tt, "AI rename")
	if !d.AIBusy.Peek() {
		t.Fatal("restored panel did not start a fresh suggestion")
	}
	row.Title = "Revised title"
	row.Revision++
	row.publish()
	tt.Frame()
	if d.AIBusy.Peek() {
		t.Fatal("replaced source retained pending work")
	}
	tt.Advance(time.Second)
	if d.RenameState.Draft() != row.Title {
		t.Fatal("late suggestion overwrote the revised source")
	}
}

func TestFloatingPanelRenameActionStability(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			s.locale = locale
			d := &s.FloatingPanels.ensure().Forms[0]
			d.ReduceMotion.Set(true)
			entry, _ := LookupCatalogCode("FloatingPanel-01")

			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 1440, 900)
			tt.SetLocale(locale)

			cancelLabel := floatingPanelCopy(locale, "CancelButton")
			saveLabel := floatingPanelCopy(locale, "SaveButton")
			prefixLabel := floatingPanelCopy(locale, "InsertPrefix") + " " + d.ProjectPrefix
			aiLabel := floatingPanelCopy(locale, "AIRename")
			resetLabel := floatingPanelCopy(locale, "ResetOriginal")
			btn := func(label string) ui.AccessInfo {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing button %q", label)
				}
				return info
			}
			assertCenter := func(step, label string, want ui.Point) {
				t.Helper()
				got := btn(label).Bounds.Center()
				if math.Abs(float64(got.X-want.X)) > 0.5 || math.Abs(float64(got.Y-want.Y)) > 0.5 {
					t.Fatalf("%s: %q center shifted from %+v to %+v", step, label, want, got)
				}
			}

			origTitle := d.Sessions[1].Title
			mustClick(t, tt, floatingPanelCopy(locale, "RenameAction")+": "+origTitle)
			if !d.RenameState.IsOpen() {
				t.Fatal("rename panel did not open")
			}

			cancelCenter := btn(cancelLabel).Bounds.Center()
			saveCenter := btn(saveLabel).Bounds.Center()
			prefixBtn := btn(prefixLabel)
			aiBtn := btn(aiLabel)
			resetInit, hasResetInit := tt.AccessByRole(ui.RoleButton, resetLabel)

			mustClick(t, tt, prefixLabel)
			if got := d.RenameState.Draft(); got != d.ProjectPrefix+origTitle {
				t.Fatalf("draft after prefix = %q", got)
			}
			assertCenter("after prefix", cancelLabel, cancelCenter)
			assertCenter("after prefix", saveLabel, saveCenter)
			if !hasResetInit || !resetInit.Disabled {
				t.Fatalf("reset button should be mounted and disabled initially: present=%v disabled=%v", hasResetInit, resetInit.Disabled)
			}
			if math.Abs(float64(prefixBtn.Bounds.Y-resetInit.Bounds.Y)) > 1 || math.Abs(float64(aiBtn.Bounds.Y-resetInit.Bounds.Y)) > 1 {
				t.Fatalf("helper actions wrapped on desktop width: prefix=%+v ai=%+v reset=%+v", prefixBtn.Bounds, aiBtn.Bounds, resetInit.Bounds)
			}
			if btn(resetLabel).Disabled {
				t.Fatal("reset button stayed disabled after inserting prefix")
			}

			// Clicking the original Save button coordinates must still submit.
			tt.ClickAt(saveCenter)
			if d.RenameState.IsOpen() || d.Sessions[1].Title != d.ProjectPrefix+origTitle {
				t.Fatalf("clicking original save center missed: open=%v title=%q", d.RenameState.IsOpen(), d.Sessions[1].Title)
			}

			// Reopen, exercise AI busy state and Reset while verifying disabled state and resting geometry.
			reopenedTitle := d.Sessions[1].Title
			mustClick(t, tt, floatingPanelCopy(locale, "RenameAction")+": "+reopenedTitle)
			cancelCenter = btn(cancelLabel).Bounds.Center()
			saveCenter = btn(saveLabel).Bounds.Center()
			if !btn(resetLabel).Disabled {
				t.Fatal("reset button should start disabled after reopen")
			}

			tt.Type("Draft")
			if btn(resetLabel).Disabled {
				t.Fatal("reset should be available for an edited draft before the suggestion")
			}
			mustClick(t, tt, aiLabel)
			if !d.AIBusy.Peek() {
				t.Fatal("AI rename did not enter busy state")
			}
			if !btn(resetLabel).Disabled {
				t.Fatal("reset button should stay disabled while AI suggestion is busy")
			}
			tt.Advance(600 * time.Millisecond)
			if d.AIBusy.Peek() {
				t.Fatal("AI rename did not finish")
			}
			if btn(resetLabel).Disabled {
				t.Fatal("reset button stayed disabled after AI suggestion updated draft")
			}
			assertCenter("after AI suggestion", cancelLabel, cancelCenter)
			assertCenter("after AI suggestion", saveLabel, saveCenter)

			mustClick(t, tt, resetLabel)
			if got := d.RenameState.Draft(); got != reopenedTitle {
				t.Fatalf("reset draft = %q, want %q", got, reopenedTitle)
			}
			if !btn(resetLabel).Disabled {
				t.Fatal("reset button should disable again after restoring original draft")
			}
			assertCenter("after reset", cancelLabel, cancelCenter)
			assertCenter("after reset", saveLabel, saveCenter)
		})
	}
}

func TestFloatingPanelProjectFormOmitsRedundantSubtitle(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.locale = locale
			d := &s.FloatingPanels.ensure().Forms[2]
			d.ReduceMotion.Set(true)
			entry, _ := LookupCatalogCode("FloatingPanel-03")

			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 960, 680)
			tt.SetLocale(locale)

			mustClick(t, tt, floatingPanelCopy(locale, "EditProject"))
			if !d.FormState.IsOpen() {
				t.Fatal("project form panel did not open")
			}
			if !tt.HasText(floatingPanelCopy(locale, "FormTitle")) {
				t.Fatal("missing project form title")
			}
			if tt.HasText(floatingPanelCopy(locale, "FormSubtitle")) {
				t.Fatal("project form still renders redundant truncated subtitle")
			}
			for _, labelKey := range []string{"ProjectNameLabel", "ProjectPrefixLabel", "ProjectSummaryLabel"} {
				if _, ok := tt.AccessByRole(ui.RoleTextField, floatingPanelCopy(locale, labelKey)); !ok {
					t.Fatalf("missing project form field %s", labelKey)
				}
			}
		})
	}
}
