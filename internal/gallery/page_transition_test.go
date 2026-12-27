package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageTransitionGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("PageTransition-01")
	if !ok || e.Legacy || e.NavigationGroup != "视觉与动效" || e.NavigationModule != "页面过渡" ||
		e.Topic != "page-transition" || e.sections == nil {
		t.Fatalf("incomplete registration: %+v", e)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	if !tt.HasText(e.Code) || !tt.HasText(pageTransitionCopy("zh-Hans", "Usage")) {
		t.Fatal("page transition form did not render")
	}
	preview := s.PageTransitions.Previews[0].Page.Peek()
	mustClick(t, tt, pageTransitionCopy("zh-Hans", "Changes"))
	if s.PageTransitions.Forms[0].Page.Peek() != "changes" {
		t.Fatal("page control did not update the host page")
	}
	if s.PageTransitions.Previews[0].Page.Peek() != preview {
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
	if s.PageTransitions.Forms[0].Effect.Peek() != "rise" {
		t.Fatal("effect control did not update the form")
	}
	detail := s.pageTransitionSections()
	want := compiledExample("PageTransition-01")
	if detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("PageTransition-01 code mismatch (dynamic=%v):\ngot:\n%s\nwant:\n%s", detail.BuildCode != nil, detail.resolveCode(), want)
	}
	if !strings.Contains(want, "pagetransition.Slide") || !strings.Contains(want, "pagetransition.Forward") {
		t.Fatalf("compiled PageTransition-01 snippet missing Slide/Forward: %s", want)
	}
}

func TestPageTransitionGalleryKeyboardAndReducedMotion(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	form := &s.PageTransitions.Forms[0]
	copy := func(key string) string { return pageTransitionCopy("zh-Hans", key) }
	mustClick(t, tt, copy("ReduceMotion"))
	if !form.Reduced.Peek() || form.Effect.Peek() != "slide" {
		t.Fatal("the detail controls did not keep the selected effect and motion preference")
	}
	if back, ok := tt.AccessByRole(ui.RoleRadio, copy("Back")); !ok || !back.Disabled {
		t.Fatal("slide direction remained available with reduced motion")
	}
	title, ok := tt.Find(copy("ConversationTitle"))
	if !ok {
		t.Fatal("the initial page heading is missing")
	}
	mustClick(t, tt, copy("Conversation"))
	tt.Key(0, ui.KeyRight)
	if form.Page.Peek() != "changes" || !tt.Focused(copy("Changes")) {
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
	if form.Page.Peek() != "conversation" || !tt.Focused(copy("Conversation")) {
		t.Fatal("the form could not reverse the switch with the keyboard")
	}
	s.RestoreBrowserLocation("#components?q=PageTransition-01")
	tt.Frame()
	mustClick(t, tt, copy("Changes"))
	if s.PageTransitions.Previews[0].Page.Peek() != "changes" || form.Page.Peek() != "conversation" || !form.Reduced.Peek() {
		t.Fatal("the catalog and detail did not retain independent host state")
	}
	s.RestoreBrowserLocation("#components/PageTransition-01")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(copy("ConversationTitle")) || tt.HasText(copy("ChangesTitle")) || (tt.FrameRequested() || tt.Timers() != 0) {
		t.Fatal("returning to the detail did not settle on its own page")
	}
}

func TestPageTransitionGalleryInstantAndDirection(t *testing.T) {
	d := new(pageTransitionFamily).ensure()
	form := &d.Forms[0]
	tt := newGalleryTester(t, func() { renderPageTransition(form, false) }, 440, 580)
	tt.SetLocale("en")
	mustClick(t, tt, "Back")
	mustClick(t, tt, "Instant")
	if back, ok := tt.AccessByRole(ui.RoleRadio, "Back"); !ok || !back.Disabled || !back.Checked {
		t.Fatal("Instant did not keep the previous direction disabled and selected")
	}
	tt.Advance(300 * time.Millisecond)
	mustClick(t, tt, "Changes")
	if !tt.HasText("Changed files") || tt.HasText("Review the release") {
		t.Fatal("Instant did not show the new page on the same frame")
	}
	mustClick(t, tt, "Slide")
	if back, ok := tt.AccessByRole(ui.RoleRadio, "Back"); !ok || back.Disabled || !back.Checked {
		t.Fatal("Slide did not restore the previous direction")
	}
}

func TestPageTransitionDetailShowsWholeQuestion(t *testing.T) {
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{300, 660} {
			d := new(pageTransitionFamily).ensure()
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(black.Theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					renderPageTransition(&d.Forms[0], false)
					ui.Text("After the stage")
				})
			}, float32(width), 850)
			tt.SetLocale(locale)
			label := pageTransitionCopy(locale, "OpenQuestionBody")
			r, ok := tt.Find(label)
			after, _ := tt.Find("After the stage")
			if !ok || r.H < ui.ShapeText(label, style.Of(style.Font(black.Theme.Font), style.FontSize(12)), r.W).Height || after.Y-(r.Y+r.H) < 8 {
				t.Errorf("width %d, %s: question body clipped to %v, present=%t", width, locale, r, ok)
				continue
			}
			// The padding between the text and the card border belongs to the page surface.
			px := tt.Image().RGBAAt(int(r.X-3), int(r.Y+r.H/2))
			if px.R != 0 || px.G != 0 || px.B != 0 {
				t.Errorf("width %d, %s: OLED question surface %v", width, locale, px)
			}
		}
	}
}

func TestPageTransitionSlideHasClearEdges(t *testing.T) {
	d := new(pageTransitionFamily).ensure().Forms[0]
	tt := newGalleryTester(t, func() {
		pagetransition.Region(d.Page.Get, pagetransition.Options{
			Effect:    pagetransition.Slide,
			Direction: func() pagetransition.Direction { return pageTransitionDirection(d.Direction.Get()) },
		}, func(page string) { pageTransitionPage(page, false) })
	}, 660, 352)
	tt.SetLocale("en")
	for _, step := range []struct {
		direction, page string
		left            int
	}{
		{"forward", "changes", 0}, {"back", "conversation", 630},
	} {
		tt.Advance(time.Second)
		d.Direction.Set(step.direction)
		d.Page.Set(step.page)
		tt.Frame()
		im := tt.Image()
		for y := 0; y < im.Bounds().Dy(); y++ {
			for x := step.left; x < step.left+30; x++ {
				if im.RGBAAt(x, y) != im.RGBAAt(x, 2) {
					t.Fatalf("%s slide retained content at (%d, %d)", step.direction, x, y)
				}
			}
		}
	}
}
