package gallery

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func TestBrowserSiblingPagerStaysTogether(t *testing.T) {
	for _, width := range []int{360, 390, 768} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/MarkdownReader-01")
				tt := newGalleryTester(t, s.View, float32(width), 844, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true},
				})
				tt.SetLocale(locale)
				tt.Frame()
				page, ok := tt.Find("1 / 14")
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

func TestBrowserLanguagePickerKeepsWideLabelSpace(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, width := range []int{360, 768, 960, 1440} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.PreviewVersion = true, "build-123"
				s.ConfigureTypeface(galleryfont.Family)
				s.ConfigureLanguage(func(string) {})
				s.RestoreBrowserLocation("#components/DesignFoundation-01")
				tt := newGalleryTester(t, s.View, float32(width), 900)
				tt.SetLocale(locale)
				wantValue := "简体中文"
				if locale == "en" {
					wantValue = "English"
				}
				if width >= int(browserNarrowWidth) && width < 1080 {
					wantValue = "中文"
					if locale == "en" {
						wantValue = "EN"
					}
				}
				picker, ok := tt.AccessByRole(ui.RolePopUpButton, galleryText(locale, "shellLanguage"))
				if !ok || picker.Value != wantValue || picker.Bounds.W <= 0 ||
					picker.Bounds.X < 0 || picker.Bounds.X+picker.Bounds.W > float32(width)+0.5 {
					t.Fatalf("language picker got %+v, want %q inside %d DIP", picker, wantValue, width)
				}
			})
		}
	}
}
