package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThreadInfoTimeDoesNotReachCopyAction(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		for _, width := range []int{293, 420} {
			t.Run(fmt.Sprintf("%s/%d", lang, width), func(t *testing.T) {
				d := threadInfoModel{}
				d.init()
				tt := newGalleryTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderThreadInfo(&d, 1480) })
				}, float32(width), 1500)
				tt.SetLocale(lang)
				tt.Advance(time.Second)
				stamp, ok := tt.AccessByRole(ui.RoleButton, threadInfoText(lang, "Updated"))
				if !ok {
					t.Fatal("missing timestamp")
				}
				copy, ok := tt.AccessByRole(ui.RoleButton, threadInfoText(lang, "CopySHA"))
				if !ok {
					t.Fatal("missing copy")
				}
				if stamp.Bounds.X+stamp.Bounds.W > copy.Bounds.X-5 {
					t.Fatalf("%s/%d timestamp overlaps copy gap: time=%+v copy=%+v", lang, width, stamp.Bounds, copy.Bounds)
				}
			})
		}
	}
}

func TestFoundationCardCaptionFitsPreview(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.Frame()
	tt.Frame()
	card := s.Browser.CatalogCardHandles["DesignFoundation-01"]
	if card == nil || !card.preview.Valid() {
		t.Fatal("missing foundation card preview")
	}
	preview := card.preview.Bounds()
	caption, ok := tt.Find("标题 / 正文 / 辅助")
	if !ok {
		t.Fatal("missing typography caption")
	}
	if caption.Y+caption.H > preview.Y+preview.H-15 {
		t.Fatalf("caption clipped by preview: caption=%+v preview=%+v", caption, preview)
	}
}

func TestThreadInfoMeasuredTimestampIncludesButtonFace(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		t.Run(lang, func(t *testing.T) {
			d := threadInfoModel{}
			d.init()
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderThreadInfo(&d, 1480) })
			}, 360, 1500)
			tt.SetLocale(lang)
			tt.Frame()
			stamp, ok := tt.AccessByRole(ui.RoleButton, threadInfoText(lang, "Updated"))
			if !ok || stamp.Bounds.W <= 0 {
				t.Fatalf("%s: missing timestamp button face: bounds=%+v", lang, stamp.Bounds)
			}
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, threadInfoText(lang, "CopySHA"))
			if !ok || stamp.Bounds.X+stamp.Bounds.W > copyBtn.Bounds.X {
				t.Fatalf("%s: timestamp face collided with copy button: stamp=%+v copy=%+v", lang, stamp.Bounds, copyBtn.Bounds)
			}
		})
	}
}
