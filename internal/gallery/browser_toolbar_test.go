package gallery

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserSiblingPagerStaysTogether(t *testing.T) {
	for _, width := range []int{360, 390, 768} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/MarkdownReader-01")
				tt := ui.NewTesterWith(s.View, width, 844, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true},
				})
				tt.SetLocale(locale)
				tt.Frame()
				page, ok := tt.Find("1 / 16")
				if !ok {
					t.Fatal("missing sibling position")
				}
				for _, key := range []string{"siblingPrev", "siblingNext"} {
					label := galleryText(locale, key)
					r, ok := tt.Find(label)
					if !ok || math.Abs(float64(r.Y+r.H/2-page.Y-page.H/2)) > 1 || r.X < 0 || r.X+r.W > float32(width) {
						t.Errorf("pager %q split or clipped: control=%v position=%v", label, r, page)
					}
				}
				markdownImage(t, tt, fmt.Sprintf("pager-%d-%s", width, locale))
				mustClick(t, tt, galleryText(locale, "siblingNext"))
				if s.BrowserLocation() != "#components/MarkdownReader-02" {
					t.Fatalf("next selected %q", s.BrowserLocation())
				}
				mustClick(t, tt, galleryText(locale, "siblingPrev"))
				if s.BrowserLocation() != "#components/MarkdownReader-01" {
					t.Fatalf("previous selected %q", s.BrowserLocation())
				}
			})
		}
	}
}
