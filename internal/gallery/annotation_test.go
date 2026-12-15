package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnnotationFormsOwnersAndVersionChange(t *testing.T) {
	s := New()
	defer s.Close()
	for i, id := range annotationIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Index != 430+i || entry.Code == "" || entry.NavigationModule != "文本批注" {
			t.Fatalf("missing identity %s", id)
		}
		form := s.Annotations.owner(i, false, false, "en")
		preview := s.Annotations.owner(i, true, false, "en")
		module := s.Annotations.owner(i, false, true, "en")
		if form == preview || form == module || preview == module {
			t.Fatal("annotation owners shared")
		}
		form.Notes.SetMessage("Current opinion")
		if module.Notes.Message() != "" || preview.Notes.Message() != "" {
			t.Fatal("feedback escaped its owner")
		}
		for _, dark := range []bool{false, true} {
			tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(dark)); renderAnnotation(module, false) }, 820, 1000)
			tt.SetLocale("en")
			count := 0
			if i >= 2 {
				count = 2
			}
			if len(module.Notes.Notes()) != count {
				t.Fatal("fixture lost its notes")
			}
			name := id + "-light"
			if dark {
				name = id + "-dark"
			}
			shot(t, tt, name)
			tt.Close()
		}
		if i == 5 {
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, 1440, 1600)
			tt.SetLocale("en")
			if err := tt.Click("Submit feedback"); err != nil || form.Receipt.Get() == "" {
				t.Fatalf("version form did not collect current feedback: %v", err)
			}
			if err := tt.Click("Show a new document version"); err != nil {
				t.Fatal(err)
			}
			if action, ok := tt.AccessNamed("Submit feedback"); !ok || !action.Disabled {
				t.Fatal("version form left stale feedback submission enabled")
			}
			if _, err := form.Notes.Feedback(form.Document.Get()); err != annotation.ErrDocumentChanged || len(form.Notes.Notes()) != 2 {
				t.Fatal("new document adopted old notes")
			}
			if err := tt.Click("Reset this example"); err != nil {
				t.Fatal(err)
			}
			if form.Document.Get().Revision() != "v1" || form.Receipt.Get() != "" {
				t.Fatal("reset did not restore the original version form")
			}
		}
	}
}

func TestAnnotationCompiledExamplesAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range annotationCodes {
		detail := s.annotationSections(i)
		want := compiledExample(code)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if !strings.Contains(want, "annotation.Reader(") || !strings.Contains(want, "OnSubmit: submitFeedback") {
			t.Fatalf("%s missing Reader/Review submission contract:\n%s", code, want)
		}
		wantEmbedded := "Embedded: false"
		if i == 1 {
			wantEmbedded = "Embedded: true"
		}
		if !strings.Contains(want, wantEmbedded) {
			t.Fatalf("%s missing %q:\n%s", code, wantEmbedded, want)
		}
	}
	var family annotationFamily
	d := family.owner(2, false, false, "en")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; renderAnnotation(d, false) }, 820, 1000)
	count := builds
	tt.Advance(time.Second)
	if builds != count || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("annotation idle view kept rebuilding")
	}
}

func TestAnnotation05OverlapDoesNotSplitWords(t *testing.T) {
	for _, tc := range []struct {
		locale, wantQuote string
	}{
		{"zh-Hans", "逐步获得新的报告功能。"},
		{"en", "gradually receive the new reports."},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var family annotationFamily
			d := family.owner(4, false, false, tc.locale)
			notes := d.Notes.Notes()
			if len(notes) != 2 {
				t.Fatalf("expected 2 overlapping notes, got %d", len(notes))
			}
			if notes[1].Quote != tc.wantQuote {
				t.Fatalf("TextAnnotation-05 second quote = %q, want %q", notes[1].Quote, tc.wantQuote)
			}
		})
	}
}
