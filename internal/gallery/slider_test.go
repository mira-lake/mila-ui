package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSliderCatalogFormsAndCode(t *testing.T) {
	for i, id := range sliderIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != []int{139, 140, 141, 142, 143, 144, 216, 217}[i] || navigationGroup(e) != "基础控件" {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText(galleryText("zh-Hans", "sliderUsage")) {
				t.Fatal("missing real view")
			}
			if err := tt.Click(galleryText("zh-Hans", "sliderDisabled")); err != nil {
				t.Fatal(err)
			}
			d := &s.Sliders.Forms[i]
			if !d.Disabled || s.Sliders.Previews[i].Disabled || s.Sliders.Forms[(i+1)%len(sliderIDs)].Disabled {
				t.Fatal("settings leaked")
			}
			code := sliderCode(i, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("usage mismatch")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			s.Close()
		}
	}
}

func TestElasticSliderGallerySettingsAndEvidence(t *testing.T) {
	for _, form := range []int{6, 7} {
		for _, width := range []int{390, 1280} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation(fmt.Sprintf("#components/Slider-%02d", form+1))
				tt := ui.NewTester(s.View, width, 900)
				if _, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel")); !ok {
					t.Fatal("missing live elastic slider")
				}
				shot(t, tt, fmt.Sprintf("elastic-gallery-%d-%d-%t", form+1, width, dark))
				d := &s.Sliders.Forms[form]
				for _, key := range []string{"sliderElasticAccent", "sliderElasticStep", "sliderElasticReduced"} {
					mustClick(t, tt, galleryText("zh-Hans", key))
				}
				if !d.Accent || !d.Stepped || !d.ReduceMotion || s.Sliders.Previews[form].Accent {
					t.Fatal("settings leaked or not adopted")
				}
				code := sliderCode(form, d, "zh-Hans")
				if !strings.Contains(code, "Step: 5") || !strings.Contains(code, "ReduceMotion: true") || !strings.Contains(code, "Color: c.Theme().Accent") {
					t.Fatal(code)
				}
				if strings.Contains(code, "Slim: true") != (form == 7) {
					t.Fatal("density usage mismatch")
				}
				shot(t, tt, fmt.Sprintf("elastic-gallery-accent-%d-%d-%t", form+1, width, dark))
				s.RestoreBrowserLocation("#components/module/slider")
				tt.Frame()
				tt.Advance(time.Second)
				if s.Sliders.Forms[form].Value != 60 || !d.Accent {
					t.Fatal("presentation reset state")
				}
				s.Close()
			}
		}
	}
}
