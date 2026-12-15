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

func choiceMotionPending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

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
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText(galleryText("zh-Hans", "sliderUsage")) {
				t.Fatal("missing real view")
			}
			if err := tt.Click(galleryText("zh-Hans", "sliderDisabled")); err != nil {
				t.Fatal(err)
			}
			d := &s.Sliders.Forms[i]
			if !d.Disabled.Peek() || s.Sliders.Previews[i].Disabled.Peek() || s.Sliders.Forms[(i+1)%len(sliderIDs)].Disabled.Peek() {
				t.Fatal("settings leaked")
			}
			if i < 6 {
				for _, key := range []string{"sliderHideBubble", "sliderElasticReduced"} {
					if err := tt.Click(galleryText("zh-Hans", key)); err != nil {
						t.Fatal(err)
					}
				}
				if !d.HideBubble.Peek() || !d.ReduceMotion.Peek() || s.Sliders.Previews[i].HideBubble.Peek() || s.Sliders.Forms[(i+1)%len(sliderIDs)].HideBubble.Peek() {
					t.Fatal("bubble/motion settings leaked or not adopted")
				}
			}
			detail := s.sliderSections(i)
			code := detail.resolveCode()
			if i == 0 {
				want := compiledExample("Slider-01")
				if sl, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel")); !ok || !sl.Disabled {
					t.Fatalf("Slider-01 live preview did not respond to Disabled setting: ok=%v acc=%+v", ok, sl)
				}
				if detail.BuildCode != nil || code != want {
					t.Fatalf("Slider-01 expected exact compiled example, dynamic=%v\ngot:\n%s\nwant:\n%s", detail.BuildCode != nil, code, want)
				}
				s.locale = "en"
				tt.SetLocale("en")
				tt.Frame()
				if sl, ok := tt.AccessByRole(ui.RoleSlider, galleryText("en", "sliderLabel")); !ok || !sl.Disabled {
					t.Fatalf("Slider-01 English preview did not reflect Disabled setting: ok=%v acc=%+v", ok, sl)
				}
				if got := s.sliderSections(i).resolveCode(); got != want {
					t.Fatalf("Slider-01 snippet changed under English locale:\ngot:\n%s\nwant:\n%s", got, want)
				}
			} else {
				if !strings.Contains(code, ".Disabled(true)") {
					t.Fatal("usage mismatch")
				}
				if i < 6 && (!strings.Contains(code, "HideBubble: true") || !strings.Contains(code, "theme.WithReducedMotion")) {
					t.Fatalf("missing bubble/motion options in generated code: %s", code)
				}
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.Close()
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
				tt := newGalleryTester(t, s.View, float32(width), 900)
				if _, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel")); !ok {
					t.Fatal("missing live elastic slider")
				}
				shot(t, tt, fmt.Sprintf("elastic-gallery-%d-%d-%t", form+1, width, dark))
				d := &s.Sliders.Forms[form]
				for _, key := range []string{"sliderElasticAccent", "sliderElasticStep", "sliderElasticReduced"} {
					mustClick(t, tt, galleryText("zh-Hans", key))
				}
				mustClick(t, tt, "24")
				if !d.Accent.Peek() || !d.Stepped.Peek() || !d.ReduceMotion.Peek() || d.Segments.Peek() != "24" || s.Sliders.Previews[form].Accent.Peek() || s.Sliders.Previews[form].Segments.Peek() != "0" {
					t.Fatal("settings leaked or not adopted")
				}
				code := sliderCode(form, d, "zh-Hans")
				if !strings.Contains(code, "Step: 5") || !strings.Contains(code, "theme.WithReducedMotion") || !strings.Contains(code, "style.Palette.Accent") || !strings.Contains(code, "Segments: 24") {
					t.Fatal(code)
				}
				if strings.Contains(code, "Slim: true") != (form == 7) {
					t.Fatal("density usage mismatch")
				}
				shot(t, tt, fmt.Sprintf("elastic-gallery-accent-%d-%d-%t", form+1, width, dark))
				s.RestoreBrowserLocation("#components/module/slider")
				tt.Frame()
				tt.Advance(time.Second)
				if s.Sliders.Forms[form].Value.Peek() != 60 || !d.Accent.Peek() {
					t.Fatal("presentation reset state")
				}
				tt.Close()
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
	tt := newGalleryTester(t, s.View, 390, 844)
	label := galleryText("zh-Hans", "sliderInputLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("059.0")
	number, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || number.Value != "059.0" || s.Sliders.Forms[5].Value.Peek() != 60 {
		t.Fatalf("real caller lost numeric draft: %+v value=%g", number, s.Sliders.Forms[5].Value.Peek())
	}
	control, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel"))
	if !ok {
		t.Fatal("missing numeric composition's native slider")
	}
	x, y := control.Bounds.X+10+(control.Bounds.W-20)*.25, control.Bounds.Y+10
	tt.Press(ui.Point{X: x, Y: y}, 0)
	number, _ = tt.AccessByRole(ui.RoleTextField, label)
	if number.Value != "25" || number.Invalid || s.Sliders.Forms[5].Value.Peek() != 25 {
		t.Fatalf("real caller delayed slider intent: %+v value=%g", number, s.Sliders.Forms[5].Value.Peek())
	}
	tt.Release(ui.Point{X: x, Y: y})
	s.Sliders.Forms[5].Value.Set(80)
	tt.Frame()
	number, _ = tt.AccessByRole(ui.RoleTextField, label)
	if number.Value != "80" || s.Sliders.Previews[5].Value.Peek() != 60 || s.Sliders.Forms[0].Value.Peek() != 60 {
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
			tt := newGalleryTester(t, s.View, 390, 844)
			label := galleryText("zh-Hans", "sliderLabel")
			control, ok := tt.AccessByRole(ui.RoleSlider, label)
			if !ok {
				t.Fatal("missing live elastic slider")
			}
			r := control.Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: r.X + r.W + 25, Y: y})
			tt.Release(ui.Point{X: r.X + r.W + 25, Y: y})
			d := &s.Sliders.Forms[form]
			if d.Value.Peek() != 100 || !tt.HasText("100%") {
				t.Fatalf("endpoint pull did not update the real readout: %g", d.Value.Peek())
			}
			tt.Key(0, ui.KeyLeft)
			if d.Value.Peek() != 99 || !tt.HasText("99%") || !tt.Focused(label) {
				t.Fatalf("keyboard did not edit the focused preview after the drag: %g", d.Value.Peek())
			}
			s.RestoreBrowserLocation("#components/module/slider")
			tt.Frame()
			tt.Advance(time.Second)
			if choiceMotionPending(tt) || d.Value.Peek() != 99 || s.Sliders.Previews[form].Value.Peek() != 60 || s.Sliders.Forms[other].Value.Peek() != 60 {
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
	tt := newGalleryTester(t, s.View, 390, 844)
	label := galleryText("zh-Hans", "sliderRangeLabel")
	group, ok := tt.AccessByRole(ui.RoleGroup, label)
	if !ok {
		t.Fatal("missing range control")
	}
	r := group.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W*.35, Y: r.Y + r.H/2})
	d := &s.Sliders.Forms[4]
	minimum, _ := tt.AccessByRole(ui.RoleSlider, label+" minimum")
	if d.Low.Peek() != 35 || d.High.Peek() != 80 || !minimum.Focused || !tt.HasText("35 – 80") {
		t.Fatalf("track click failed to edit and focus the nearer thumb: %g–%g, focused=%t", d.Low.Peek(), d.High.Peek(), minimum.Focused)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if d.Low.Peek() != 35 || d.High.Peek() != 85 || !tt.HasText("35 – 85") {
		t.Fatalf("keyboard did not edit the other thumb: %g–%g", d.Low.Peek(), d.High.Peek())
	}
}

func TestSliderSettingsKeepFocusedDraftAndControl(t *testing.T) {
	d := newSliderDemo()
	tt := newGalleryTester(t, func() { renderSlider(5, &d) }, 480, 180)
	label := galleryText("zh-Hans", "sliderInputLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("059.0")
	before := tt.Stats()
	d.ReduceMotion.Set(true)
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || a.Value != "059.0" || !a.Focused || d.Value.Peek() != 60 || tt.Stats().Made != before.Made {
		t.Fatalf("settings replaced a focused draft: %+v, new nodes=%d", a, tt.Stats().Made-before.Made)
	}
	tt.Key(0, ui.KeyEnter)
	if d.Value.Peek() != 59 || !tt.HasExactText("59") {
		t.Fatal("draft did not reach the live readout")
	}
	d.HideBubble.Set(true)
	tt.Frame()
	if d.Value.Peek() != 59 || !tt.HasExactText("59") {
		t.Fatal("mount-time bubble toggle lost committed value")
	}
}

func TestSliderRangeIgnoresAnotherButtonOnSibling(t *testing.T) {
	for _, button := range []int{1, 2} {
		d, sibling := newSliderDemo(), newSliderDemo()
		tt := newGalleryTester(t, func() {
			ui.Column().Children(func() {
				renderSlider(4, &d)
				renderSlider(0, &sibling)
			})
		}, 480, 240)
		group, ok := tt.AccessByRole(ui.RoleGroup, galleryText("zh-Hans", "sliderRangeLabel"))
		other, found := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel"))
		if !ok || !found {
			t.Fatal("missing range or sibling")
		}
		track := func(f float32) ui.Point {
			r := group.Bounds
			return ui.Point{X: r.X + r.W*f, Y: r.Y + r.H/2}
		}
		b := ui.Point{X: other.Bounds.X + other.Bounds.W/4, Y: other.Bounds.Y + other.Bounds.H/2}
		tt.PressButton(track(.25), 0, 1)
		tt.MoveTo(b)
		low, high := d.Low.Peek(), d.High.Peek()
		if low != 25 || high != 80 {
			t.Fatalf("range did not take primary drag: %g-%g", low, high)
		}
		tt.PressButton(b, button, 1)
		tt.MoveTo(track(.65))
		tt.ReleaseButton(track(.65), 0)
		if d.Low.Peek() != low || d.High.Peek() != high || sibling.Value.Peek() != 60 {
			t.Fatalf("primary release edited a slider while button %d was held", button)
		}
		tt.ReleaseButton(b, button)
		tt.ClickAt(track(.35))
		if d.Low.Peek() != 35 || d.High.Peek() != 80 || sibling.Value.Peek() != 60 || !tt.HasExactText("35 – 80") {
			t.Fatalf("normal input did not recover after button %d", button)
		}
		tt.Close()
	}
}

func TestSliderInputGalleryKeepsDraftAcrossLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Slider-06")
	tt := newGalleryTester(t, s.View, 1280, 940)
	d := &s.Sliders.Forms[5]
	mustClick(t, tt, galleryText("zh-Hans", "sliderInputLabel"))
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("059.0")
	for _, lang := range []string{"en", "zh-Hans"} {
		tt.SetLocale(lang)
		field, ok := tt.AccessByRole(ui.RoleTextField, galleryText(lang, "sliderInputLabel"))
		if !ok || !field.Focused || field.Value != "059.0" || d.Value.Peek() != 60 {
			t.Fatalf("%s lost the uncommitted draft: field=%+v value=%g", lang, field, d.Value.Peek())
		}
		label := galleryText(lang, "sliderLabel")
		if _, ok := tt.AccessByRole(ui.RoleSlider, label); !ok || !tt.HasText(label) || !tt.HasText(galleryText(lang, "sliderHideBubble")) {
			t.Fatalf("%s did not reach the slider, caption and settings", lang)
		}
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	label := galleryText("zh-Hans", "sliderInputLabel")
	if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || !field.Focused || field.Value != "60" {
		t.Fatalf("native undo lost the pre-edit value: %+v", field)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || !field.Focused || field.Value != "059.0" {
		t.Fatalf("native redo lost the unformatted draft: %+v", field)
	}
	tt.Key(0, ui.KeyEnter)
	if d.Value.Peek() != 59 || !tt.HasExactText("59") {
		t.Fatal("translated editor did not commit its original draft")
	}
}
