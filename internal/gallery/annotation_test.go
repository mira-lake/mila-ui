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
		form.Notes.Message = "Current opinion"
		if module.Notes.Message != "" || preview.Notes.Message != "" {
			t.Fatal("feedback escaped its owner")
		}
		for _, dark := range []bool{false, true} {
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(dark)); renderAnnotation(c, module, false) }, 820, 1000)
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
		}
		if i == 5 {
			form.Document = form.Next
			if _, err := form.Notes.Feedback(form.Document); err != annotation.ErrDocumentChanged || len(form.Notes.Notes()) != 2 {
				t.Fatal("new document adopted old notes")
			}
		}
	}
}

func TestAnnotationSourceCacheAndIdle(t *testing.T) {
	var family annotationFamily
	d := family.owner(2, false, false, "en")
	source := annotationUsage(d)
	if !strings.Contains(source, "Embedded: false") || !strings.Contains(source, "OnSubmit: submitFeedback") {
		t.Fatal("usage omitted host submission or mode")
	}
	d.Notes.Message = "Another current opinion"
	if n := testing.AllocsPerRun(100, func() { annotationUsage(d) }); n != 0 {
		t.Fatalf("unchanged usage allocated %g times", n)
	}
	if annotationUsage(d) != source {
		t.Fatal("feedback typing rebuilt the usage syntax")
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; renderAnnotation(c, d, false) }, 820, 1000)
	count := builds
	tt.Advance(time.Second)
	if builds != count || tt.FramePending() {
		t.Fatal("annotation idle view kept rebuilding")
	}
}
