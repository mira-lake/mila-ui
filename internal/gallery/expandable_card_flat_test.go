package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlatSectionsGalleryLayoutsAndEvidence(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{240, 390, 1280} {
			for _, dark := range []bool{false, true} {
				for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
					d := expandableCardDemo{}
					d.init(6)
					d.Long.Set(true)
					d.EmptyOpen.Set(true)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Direction(direction).Children(func() { renderExpandableCard(6, &d) })
					}, float32(width), 600)
					tt.SetLocale(locale)
					tt.Frame()
					tt.Advance(time.Second)
					title := flatCardTitle(locale, true)
					for _, name := range []string{title, flatCardCopy(locale, "Refresh"), flatCardCopy(locale, "Activity"), flatCardCopy(locale, "Saved")} {
						b, ok := tt.Find(name)
						if !ok || b.W <= 0 || b.X < 16 || b.X+b.W > float32(width)-16 {
							t.Fatalf("%s escaped host %s/%d/%t/%v: %+v", name, locale, width, dark, direction, b)
						}
					}
					trigger, _ := tt.Find(title)
					action, _ := tt.Find(flatCardCopy(locale, "Refresh"))
					count, _ := tt.Find("3")
					// Preserve readable title space before the count. Testing the
					// trigger's outer bounds alone misses a zero-width text column.
					if direction == ui.LeftToRight && count.X-trigger.X < 48 ||
						direction == ui.RightToLeft && trigger.X+trigger.W-count.X-count.W < 48 {
						t.Fatalf("title lost its reading space before the count: trigger=%+v count=%+v", trigger, count)
					}
					if action.X < trigger.X || action.X+action.W > trigger.X+trigger.W || action.Y < trigger.Y || action.Y+action.H > trigger.Y+trigger.H || count.X < action.X+action.W && count.X+count.W > action.X {
						t.Fatalf("invalid action bounds: trigger=%v count=%v action=%v", trigger, count, action)
					}
					mustClick(t, tt, flatCardCopy(locale, "Refresh"))
					if d.Version.Peek() != 2 || !d.Open.Peek() || !d.More.Peek() || !d.EmptyOpen.Peek() {
						t.Fatal("refresh crossed independent section state")
					}
					mustClick(t, tt, title)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Advance(time.Second)
					if d.Open.Peek() || !d.More.Peek() || !tt.HasText(flatCardCopy(locale, "Empty")) {
						t.Fatal("folding documents changed another section")
					}
					mustClick(t, tt, title)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Advance(time.Second)
					if direction == ui.LeftToRight {
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("flat-stack-%s-%d-dark%t", locale, width, dark))
						tt.MoveTo(ui.Point{X: trigger.X + 18, Y: trigger.Y + trigger.H/2})
						tt.Advance(time.Second)
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("flat-hover-%s-%d-dark%t", locale, width, dark))
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						tt.Advance(time.Second)
					}
					if galleryPending(tt) {
						t.Fatal("flat stack did not settle")
					}
				}
			}
		}
	}
}

func TestFlatSectionsCopiedUsage(t *testing.T) {
	for index := 5; index <= 6; index++ {
		code := fmt.Sprintf("ExpandableCard-%02d", index+1)
		want := compiledExample(code)
		for _, needle := range []string{"Flat:    true", "Refresh documents", "Reference documents"} {
			if !strings.Contains(want, needle) {
				t.Fatalf("%s snippet missing %q:\n%s", code, needle, want)
			}
		}
		if _, err := parser.ParseFile(token.NewFileSet(), code+".go", "package example\nfunc view() {\n"+want+"\n}\n", 0); err != nil {
			t.Fatalf("%s snippet failed syntax check: %v", code, err)
		}
	}
}

func TestFlatSectionsGallerySourceAndMountIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	for index := 5; index <= 6; index++ {
		code := fmt.Sprintf("ExpandableCard-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.Index != 520+index-5 {
			t.Fatalf("flat form changed reserved numeric identity: %+v", e)
		}
		detail := s.expandableCardSections(index)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
	}
	s.ExpandableCards.Forms[5] = expandableCardDemo{}
	s.ExpandableCards.Forms[6] = expandableCardDemo{}
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-07")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, flatCardCopy("zh-Hans", "Refresh"))
	s.ExpandableCards.Previews[6].init(6)
	if s.ExpandableCards.Forms[6].Version.Peek() != 2 || s.ExpandableCards.Previews[6].Version.Peek() > 1 || s.ExpandableCards.Forms[5].Open != nil {
		t.Fatal("detail refresh crossed form or preview identity")
	}
}
