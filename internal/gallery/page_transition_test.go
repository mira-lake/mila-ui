package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPageTransitionGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("PageTransition-01")
	if !ok || e.Legacy || e.NavigationGroup != "基础控件" || e.NavigationModule != "页面过渡" ||
		e.Doc != "docs/components/page-transition.md" || e.sections == nil {
		t.Fatalf("incomplete registration: %+v", e)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	if !tt.HasText(e.Code) || !tt.HasText(pageTransitionCopy("zh-Hans", "Usage")) {
		t.Fatal("page transition form did not render")
	}
	preview := s.PageTransitions.Previews[0].Page
	mustClick(t, tt, pageTransitionCopy("zh-Hans", "Changes"))
	if s.PageTransitions.Forms[0].Page != "changes" {
		t.Fatal("page control did not update the host page")
	}
	if s.PageTransitions.Previews[0].Page != preview {
		t.Fatal("form page state crossed the directory preview")
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(pageTransitionCopy("zh-Hans", "ChangesTitle")) {
		t.Fatal("changed page did not settle")
	}
	if tt.HasText("pageTransition") {
		t.Fatalf("page content showed a raw locale key: %q", tt.Texts())
	}
	mustClick(t, tt, pageTransitionCopy("zh-Hans", "Rise"))
	if s.PageTransitions.Forms[0].Effect != "rise" {
		t.Fatal("effect control did not update the form")
	}
	source := pageTransitionCode(&s.PageTransitions.Forms[0], "zh-Hans")
	if !strings.Contains(source, "pagetransition.Rise") || !strings.Contains(source, "pagetransition.Forward") {
		t.Fatalf("usage source does not reflect the form: %s", source)
	}
}
