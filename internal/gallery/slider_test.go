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
		if !ok || e.Legacy || e.Index != []int{139, 140, 141, 142, 143, 144, 255, 256}[i] || navigationGroup(e) != "选择与日期" {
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
			if i < 6 {
				for _, key := range []string{"sliderHideBubble", "sliderElasticReduced"} {
					if err := tt.Click(galleryText("zh-Hans", key)); err != nil {
						t.Fatal(err)
					}
				}
				if !d.HideBubble || !d.ReduceMotion || s.Sliders.Previews[i].HideBubble || s.Sliders.Forms[(i+1)%len(sliderIDs)].HideBubble {
					t.Fatal("bubble/motion settings leaked or not adopted")
				}
			}
			code := sliderCode(i, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("usage mismatch")
			}
			if i < 6 && (!strings.Contains(code, "HideBubble: true") || !strings.Contains(code, "ReduceMotion: true")) {
				t.Fatalf("missing bubble/motion options in generated code: %s", code)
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
				mustClick(t, tt, "24")
				if !d.Accent || !d.Stepped || !d.ReduceMotion || d.Segments != "24" || s.Sliders.Previews[form].Accent || s.Sliders.Previews[form].Segments != "0" {
					t.Fatal("settings leaked or not adopted")
				}
				code := sliderCode(form, d, "zh-Hans")
				if !strings.Contains(code, "Step: 5") || !strings.Contains(code, "ReduceMotion: true") || !strings.Contains(code, "Color: c.Theme().Accent") || !strings.Contains(code, "Segments: 24") {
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

func TestSliderInputGalleryDraftReplacement(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Slider-06")
	tt := ui.NewTester(s.View, 390, 844)
	label := galleryText("zh-Hans", "sliderInputLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("059.0")
	number, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || number.Value != "059.0" || s.Sliders.Forms[5].Value != 60 {
		t.Fatalf("real caller lost numeric draft: %+v value=%g", number, s.Sliders.Forms[5].Value)
	}
	control, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel"))
	if !ok {
		t.Fatal("missing numeric composition's native slider")
	}
	x, y := control.Bounds.X+10+(control.Bounds.W-20)*.25, control.Bounds.Y+10
	tt.Press(x, y)
	number, _ = tt.AccessByRole(ui.RoleTextField, label)
	if number.Value != "25" || number.Invalid || s.Sliders.Forms[5].Value != 25 {
		t.Fatalf("real caller delayed slider intent: %+v value=%g", number, s.Sliders.Forms[5].Value)
	}
	tt.Release(x, y)
	s.Sliders.Forms[5].Value = 80
	tt.Frame()
	number, _ = tt.AccessByRole(ui.RoleTextField, label)
	if number.Value != "80" || s.Sliders.Previews[5].Value != 60 || s.Sliders.Forms[0].Value != 60 {
		t.Fatalf("external update failed or leaked across owners: %+v", number)
	}
}

func TestElasticSliderGalleryLiveInput(t *testing.T) {
	for _, forms := range [][2]int{{6, 7}, {7, 6}} {
		form, other := forms[0], forms[1]
		t.Run(sliderIDs[form], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + sliderIDs[form])
			tt := ui.NewTester(s.View, 390, 844)
			label := galleryText("zh-Hans", "sliderLabel")
			control, ok := tt.AccessByRole(ui.RoleSlider, label)
			if !ok {
				t.Fatal("missing live elastic slider")
			}
			r := control.Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			tt.Move(r.X+r.W+25, y)
			tt.Release(r.X+r.W+25, y)
			d := &s.Sliders.Forms[form]
			if d.Value != 100 || !tt.HasText("100%") {
				t.Fatalf("endpoint pull did not update the real readout: %g", d.Value)
			}
			tt.Key(0, ui.KeyLeft)
			if d.Value != 99 || !tt.HasText("99%") || !tt.Focused(label) {
				t.Fatalf("keyboard did not edit the focused preview after the drag: %g", d.Value)
			}
			s.RestoreBrowserLocation("#components/module/slider")
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() || d.Value != 99 || s.Sliders.Previews[form].Value != 60 || s.Sliders.Forms[other].Value != 60 {
				t.Fatal("leaving the slider detail did not settle or preserve independent values")
			}
			s.RestoreBrowserLocation("#components/" + sliderIDs[form])
			tt.Frame()
			if !tt.HasText("99%") {
				t.Fatal("returning to detail did not restore the readout")
			}
		})
	}
}

func TestSliderRangeGalleryTrackAndKeys(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Slider-05")
	tt := ui.NewTester(s.View, 390, 844)
	label := galleryText("zh-Hans", "sliderRangeLabel")
	group, ok := tt.AccessByRole(ui.RoleGroup, label)
	if !ok {
		t.Fatal("missing range control")
	}
	r := group.Bounds
	tt.ClickAt(r.X+r.W*.35, r.Y+r.H/2)
	d := &s.Sliders.Forms[4]
	minimum, _ := tt.AccessByRole(ui.RoleSlider, label+" minimum")
	if d.Low != 35 || d.High != 80 || !minimum.Focused || !tt.HasText("35 – 80") {
		t.Fatalf("track click failed to edit and focus the nearer thumb: %g–%g, focused=%t", d.Low, d.High, minimum.Focused)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if d.Low != 35 || d.High != 85 || !tt.HasText("35 – 85") {
		t.Fatalf("keyboard did not edit the other thumb: %g–%g", d.Low, d.High)
	}
}
