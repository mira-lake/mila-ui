package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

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
					d.Long, d.EmptyOpen = true, true
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).FillWidth().Padding(16).Direction(direction).Children(func() { renderExpandableCard(c, 6, &d) })
					}, width, 600)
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
					if trigger.X < action.X+action.W && trigger.X+trigger.W > action.X {
						t.Fatal("long title hit area overlaps independent action")
					}
					mustClick(t, tt, flatCardCopy(locale, "Refresh"))
					if d.Version != 2 || !d.Open || !d.More || !d.EmptyOpen {
						t.Fatal("refresh crossed independent section state")
					}
					mustClick(t, tt, title)
					tt.Move(0, 0)
					tt.Advance(time.Second)
					if d.Open || !d.More || !tt.HasText(flatCardCopy(locale, "Empty")) {
						t.Fatal("folding documents changed another section")
					}
					mustClick(t, tt, title)
					tt.Advance(time.Second)
					if direction == ui.LeftToRight {
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("flat-stack-%s-%d-dark%t", locale, width, dark))
					}
					if tt.FramePending() {
						t.Fatal("flat stack did not settle")
					}
				}
			}
		}
	}
}

func TestFlatSectionsGallerySourceAndMountIsolation(t *testing.T) {
	for index := 5; index <= 6; index++ {
		e, ok := LookupCatalogCode(fmt.Sprintf("ExpandableCard-%02d", index+1))
		if !ok || e.Index != 520+index-5 {
			t.Fatalf("flat form changed reserved numeric identity: %+v", e)
		}
		d := expandableCardDemo{}
		d.init(index)
		before := expandableCardSource(index, &d, "en")
		d.Long = true
		after := expandableCardSource(index, &d, "en")
		if before == after || !strings.Contains(after, "Flat: true") || !strings.Contains(after, flatCardTitle("en", true)) {
			t.Fatal("source does not match long-title flat configuration")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-07")
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, flatCardCopy("zh-Hans", "Refresh"))
	if s.ExpandableCards.Forms[6].Version != 2 || s.ExpandableCards.Previews[6].Version > 1 || s.ExpandableCards.Forms[5].initialized {
		t.Fatal("detail refresh crossed form or preview identity")
	}
}
