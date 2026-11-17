package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThreadInfoTimeDoesNotReachCopyAction(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		for _, width := range []int{293, 420} {
			d := threadInfoModel{}
			d.init()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).FillWidth().Children(func() { renderThreadInfoCommits(c, &d) })
			}, width, 700)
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
		}
	}
}

func TestFoundationCardCaptionFitsPreview(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=DesignFoundation-01")
	var preview ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		s.View(c)
		if h := s.Browser.CatalogCardHandles[0]; h != nil {
			preview = h.preview.Bounds(c)
		}
	}, 1280, 900)
	tt.Frame()
	tt.Frame()
	caption, ok := tt.Find("标题 / 正文 / 辅助")
	if !ok {
		t.Fatal("missing typography caption")
	}
	if caption.Y+caption.H > preview.Y+preview.H-15 {
		t.Fatalf("caption clipped by preview: caption=%+v preview=%+v", caption, preview)
	}
}

func TestContextGaugeGroupedReadingAndCopiedSource(t *testing.T) {
	d := gaugeDemo{}
	d.ensure(5)
	tt := ui.NewTester(func(c *ui.Context) { renderGauge(c, 5, &d) }, 500, 250)
	if !strings.Contains(d.source(5, "zh-Hans"), "134,000 / 200,000 tokens") {
		t.Fatal("copied source differs from the grouped reading")
	}
	if !tt.HasText("134,000 / 200,000 tokens") {
		t.Fatal("context quantities use inconsistent digit grouping")
	}
}

func TestThreadInfoMeasuredTimestampIncludesButtonFace(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		for _, minutes := range []int{3, 12, 65} {
			d := threadInfoModel{}
			d.init()
			var reserved float32
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				reserved = threadInfoTimestampWidth(c, &d, minutes)
				ui.Row(c).Width(reserved).Justify(ui.End).Children(func() { threadInfoTimestamp(c, &d, minutes) })
			}, 200, 50)
			tt.SetLocale(lang)
			stamp, ok := tt.AccessByRole(ui.RoleButton, threadInfoText(lang, "Updated"))
			if !ok || stamp.Bounds.X+stamp.Bounds.W > reserved+.1 {
				t.Fatalf("%s/%d: timestamp face exceeds measured slot: width=%g bounds=%+v", lang, minutes, reserved, stamp.Bounds)
			}
		}
	}
}
