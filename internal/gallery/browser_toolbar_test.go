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
		narrowInk := 0
		for _, width := range []int{360, 768, 1440} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.PreviewVersion = true, "build-123"
				s.ConfigureTypeface(galleryfont.Family)
				s.ConfigureLanguage(func(string) {})
				s.RestoreBrowserLocation("#components/DesignFoundation-01")
				tt := newGalleryTester(t, s.View, float32(width), 900)
				tt.SetLocale(locale)
				wantWidth, wantValue := float32(96), "简体中文"
				if float32(width) < browserNarrowWidth {
					wantWidth = 80
				}
				if locale == "en" {
					wantValue = "English"
					if float32(width) < browserNarrowWidth {
						wantWidth = 73
					}
				}
				picker, ok := tt.AccessByRole(ui.RolePopUpButton, galleryText(locale, "shellLanguage"))
				if !ok || picker.Value != wantValue || picker.Bounds.W != wantWidth ||
					picker.Bounds.X < 0 || picker.Bounds.X+picker.Bounds.W > float32(width) {
					t.Fatalf("language picker got %+v, want %q at %v DIP", picker, wantValue, wantWidth)
				}
				// Compare the text ink with the complete narrow label. The
				// dark face and muted chevron fall below the text threshold.
				b := picker.Bounds
				img := tt.Image()
				first, last := width, -1
				for x := int(b.X) + 2; x < int(b.X+b.W)-14; x++ {
					for y := int(b.Y) + 5; y < int(b.Y+b.H)-5; y++ {
						pixel := img.RGBAAt(x, y)
						if min(pixel.R, pixel.G, pixel.B) >= 180 {
							first, last = min(first, x), max(last, x)
							break
						}
					}
				}
				ink := last - first + 1
				if ink <= 0 {
					t.Fatal("language picker label did not paint")
				}
				if narrowInk == 0 {
					narrowInk = ink
				}
				if math.Abs(float64(ink-narrowInk)) > 1 {
					t.Errorf("language ink spans %d pixels, narrow label spans %d", ink, narrowInk)
				}
			})
		}
	}
}
