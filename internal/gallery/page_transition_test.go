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

func TestPageTransitionGalleryKeyboardAndReducedMotion(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	form := &s.PageTransitions.Forms[0]
	copy := func(key string) string { return pageTransitionCopy("zh-Hans", key) }
	mustClick(t, tt, copy("ReduceMotion"))
	if !form.Reduced || form.Effect != "slide" {
		t.Fatal("the detail controls did not keep the selected effect and motion preference")
	}
	title, ok := tt.Find(copy("ConversationTitle"))
	if !ok {
		t.Fatal("the initial page heading is missing")
	}
	mustClick(t, tt, copy("Conversation"))
	tt.Key(0, ui.KeyRight)
	if form.Page != "changes" || !tt.Focused(copy("Changes")) {
		t.Fatal("the keyboard switch did not select and focus Changes")
	}
	if tt.HasText(copy("ChangesTitle")) {
		t.Fatal("the reduced-motion switch showed the incoming page during the exit")
	}
	tt.Advance(120 * time.Millisecond)
	incoming, ok := tt.Find(copy("ChangesTitle"))
	if !ok || incoming.X != title.X || incoming.Y != title.Y {
		t.Fatalf("the reduced-motion page did not fade in place: before=%+v after=%+v", title, incoming)
	}
	tt.Key(0, ui.KeyLeft)
	if form.Page != "conversation" || !tt.Focused(copy("Conversation")) {
		t.Fatal("the form could not reverse the switch with the keyboard")
	}
	s.RestoreBrowserLocation("#components?q=PageTransition-01")
	tt.Frame()
	mustClick(t, tt, copy("Changes"))
	if s.PageTransitions.Previews[0].Page != "changes" || form.Page != "conversation" || !form.Reduced {
		t.Fatal("the catalog and detail did not retain independent host state")
	}
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(copy("ConversationTitle")) || tt.HasText(copy("ChangesTitle")) || tt.FramePending() {
		t.Fatal("returning to the detail did not settle on its own page")
	}
}
