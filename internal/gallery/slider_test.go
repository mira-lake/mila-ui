package gallery

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"image"
	"math"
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
		e, ok := lookupCatalogKeyForTest(id)
		if !ok || e.Legacy || e.Code != fmt.Sprintf("Slider-%02d", i+1) || navigationGroup(e) != "选择与日期" {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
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
			want := compiledExample(fmt.Sprintf("Slider-%02d", i+1))
			sliderName := func(lang string) string {
				if i == 4 {
					if lang == "en" {
						return galleryText(lang, "sliderRangeLabel") + " minimum"
					}
					return galleryText(lang, "sliderRangeLabel") + " 最小值"
				}
				return galleryText(lang, "sliderLabel")
			}
			if sl, ok := tt.AccessByRole(ui.RoleSlider, sliderName("zh-Hans")); !ok || !sl.Disabled {
				t.Fatalf("Slider-%02d live preview did not respond to Disabled setting: ok=%v acc=%+v", i+1, ok, sl)
			}
			if detail.BuildCode != nil || code != want {
				t.Fatalf("Slider-%02d expected exact compiled example, dynamic=%v\ngot:\n%s\nwant:\n%s", i+1, detail.BuildCode != nil, code, want)
			}
			s.locale = "en"
			tt.SetLocale("en")
			tt.Frame()
			if sl, ok := tt.AccessByRole(ui.RoleSlider, sliderName("en")); !ok || !sl.Disabled {
				t.Fatalf("Slider-%02d English preview did not reflect Disabled setting: ok=%v acc=%+v", i+1, ok, sl)
			}
			if got := s.sliderSections(i).resolveCode(); got != want {
				t.Fatalf("Slider-%02d snippet changed under English locale:\ngot:\n%s\nwant:\n%s", i+1, got, want)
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
				detail := s.sliderSections(form)
				code := detail.resolveCode()
				want := compiledExample(fmt.Sprintf("Slider-%02d", form+1))
				if detail.BuildCode != nil || code != want {
					t.Fatalf("Slider-%02d expected static compiled example, dynamic=%v", form+1, detail.BuildCode != nil)
				}
				if strings.Contains(code, "Slim:") != (form == 7) {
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
	tt.Key(ui.Cmd, ui.KeyA)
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
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(sliderIDs[form]))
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
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(sliderIDs[form]))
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
	minimum, _ := tt.AccessByRole(ui.RoleSlider, label+" 最小值")
	if d.Low.Peek() != 35 || d.High.Peek() != 80 || !minimum.Focused || !tt.HasText("35 – 80") {
		t.Fatalf("track click failed to edit and focus the nearer thumb: %g–%g, focused=%t", d.Low.Peek(), d.High.Peek(), minimum.Focused)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if d.Low.Peek() != 35 || d.High.Peek() != 85 || !tt.HasText("35 – 85") {
		t.Fatalf("keyboard did not edit the other thumb: %g–%g", d.Low.Peek(), d.High.Peek())
	}
}

// Find matches text nodes (including the access-hidden bubble) and labels,
// excluding the numeric editor's current value.
func sliderReadoutVisible(tt *ui.Tester, value string) bool {
	bounds, ok := tt.Find(value)
	return ok && !bounds.Empty()
}

func TestSliderSettingsKeepFocusedDraftAndControl(t *testing.T) {
	d := newSliderDemo()
	tt := newGalleryTester(t, func() { renderSlider(5, &d) }, 480, 180)
	label := galleryText("zh-Hans", "sliderInputLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("059.0")
	before := tt.Stats()
	d.ReduceMotion.Set(true)
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || a.Value != "059.0" || !a.Focused || d.Value.Peek() != 60 || tt.Stats().Made != before.Made {
		t.Fatalf("settings replaced a focused draft: %+v, new nodes=%d", a, tt.Stats().Made-before.Made)
	}
	tt.Key(0, ui.KeyEnter)
	a, ok = tt.AccessByRole(ui.RoleTextField, label)
	if !ok || d.Value.Peek() != 59 || a.Value != "59" || sliderReadoutVisible(tt, "59") {
		t.Fatalf("draft did not commit cleanly into the numeric input: val=%g field=%+v", d.Value.Peek(), a)
	}
	d.HideBubble.Set(true)
	tt.Frame()
	a, ok = tt.AccessByRole(ui.RoleTextField, label)
	if !ok || d.Value.Peek() != 59 || a.Value != "59" {
		t.Fatalf("mount-time bubble toggle lost committed value: val=%g field=%+v", d.Value.Peek(), a)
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
	tt.Key(ui.Cmd, ui.KeyA)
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
	if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || d.Value.Peek() != 59 || field.Value != "59" || sliderReadoutVisible(tt, "59") {
		t.Fatalf("translated editor did not commit its original draft: val=%g field=%+v", d.Value.Peek(), field)
	}
}

func TestSlider06OmitsRedundantHeaderReadoutAndPreservesSiblings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.locale = true, "en"
	s.RestoreBrowserLocation("#components/Slider-06")
	d := &s.Sliders.ensure().Forms[5]
	d.ReduceMotion.Set(true)
	tt := newGalleryTester(t, s.View, 1280, 900)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	inputLabel := galleryText("en", "sliderInputLabel")
	field, ok := tt.AccessByRole(ui.RoleTextField, inputLabel)
	if !ok || field.Value != "60" {
		t.Fatalf("Slider-06 missing precision input box at initial value: ok=%v field=%+v", ok, field)
	}
	if !tt.HasExactText(galleryText("en", "sliderLabel")) {
		t.Fatal("Slider-06 missing title label")
	}
	if sliderReadoutVisible(tt, "60") {
		t.Fatalf("Slider-06 still renders redundant header readout 60; texts=%v", tt.Texts())
	}

	mustClick(t, tt, inputLabel)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("37")
	tt.Key(0, ui.KeyEnter)
	field, _ = tt.AccessByRole(ui.RoleTextField, inputLabel)
	if d.Value.Peek() != 37 || field.Value != "37" || sliderReadoutVisible(tt, "37") {
		t.Fatalf("Slider-06 typed commit regressed: val=%g field=%q hasText=%v", d.Value.Peek(), field.Value, sliderReadoutVisible(tt, "37"))
	}

	sl, ok := tt.AccessByRole(ui.RoleSlider, galleryText("en", "sliderLabel"))
	if !ok {
		t.Fatal("Slider-06 missing slider track")
	}
	r := sl.Bounds
	pt := ui.Point{X: r.X + 10 + (r.W-20)*0.81, Y: r.Y + r.H/2}
	bubbleBand := image.Rect(int(r.X)-12, int(r.Y)-40, int(math.Ceil(float64(r.X+r.W)))+12, int(r.Y)+4)

	d.HideBubble.Set(true)
	tt.Frame()
	tt.Press(pt, 0)
	tt.Frame()
	hiddenVal := fmt.Sprintf("%.0f", d.Value.Peek())
	field, _ = tt.AccessByRole(ui.RoleTextField, inputLabel)
	if hiddenVal != "81" || field.Value != hiddenVal || sliderReadoutVisible(tt, hiddenVal) {
		t.Fatalf("Slider-06 hidden-bubble press regressed: val=%s field=%q hasText=%v", hiddenVal, field.Value, sliderReadoutVisible(tt, hiddenVal))
	}
	hiddenPixels := copyRectPixels(tt.Image(), bubbleBand)
	tt.Release(pt)
	tt.Frame()

	d.Value.Set(37)
	d.HideBubble.Set(false)
	tt.Frame()
	tt.Press(pt, 0)
	tt.Frame()
	shownPixels := copyRectPixels(tt.Image(), bubbleBand)
	gotVal := fmt.Sprintf("%.0f", d.Value.Peek())
	field, _ = tt.AccessByRole(ui.RoleTextField, inputLabel)
	if gotVal != "81" || field.Value != gotVal || !sliderReadoutVisible(tt, gotVal) {
		t.Fatalf("Slider-06 track press lost input sync or bubble readout: val=%s field=%q hasBubbleText=%v", gotVal, field.Value, sliderReadoutVisible(tt, gotVal))
	}
	if bytes.Equal(shownPixels, hiddenPixels) {
		t.Fatalf("Slider-06 press bubble did not render in %v", bubbleBand)
	}
	tt.Release(pt)
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, inputLabel)
	if field.Value != gotVal || sliderReadoutVisible(tt, gotVal) {
		t.Fatalf("Slider-06 left redundant header readout after release: val=%s field=%q hasText=%v", gotVal, field.Value, sliderReadoutVisible(tt, gotVal))
	}

	for _, tc := range []struct {
		index int
		want  string
	}{
		{0, "60"},
		{1, "60%"},
		{2, "60"},
		{3, "60"},
		{4, "20 – 80"},
		{6, "60%"},
		{7, "60%"},
	} {
		other := newSliderDemo()
		ot := newGalleryTester(t, func() { renderSlider(tc.index, &other) }, 480, 180)
		ot.SetLocale("en")
		ot.Frame()
		if !ot.HasExactText(tc.want) {
			t.Fatalf("Slider-%02d lost header readout %q; texts=%v", tc.index+1, tc.want, ot.Texts())
		}
		ot.Close()
	}
}

func copyRectPixels(img *image.RGBA, r image.Rectangle) []byte {
	r = r.Intersect(img.Bounds())
	out := make([]byte, 0, r.Dx()*r.Dy()*4)
	for py := r.Min.Y; py < r.Max.Y; py++ {
		off := img.PixOffset(r.Min.X, py)
		out = append(out, img.Pix[off:off+r.Dx()*4]...)
	}
	return out
}

func TestSliderGalleryBubbleClearsHeaderAndReadout(t *testing.T) {
	openSliderForm := func(t *testing.T, code string, index int) (*State, *ui.Tester, *sliderDemo) {
		t.Helper()
		s := New()
		s.ComponentsOnly, s.locale = true, "en"
		s.RestoreBrowserLocation("#components/" + code)
		d := &s.Sliders.ensure().Forms[index]
		d.ReduceMotion.Set(true)
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()
		return s, tt, d
	}
	assertPressClearsHeader := func(t *testing.T, tt *ui.Tester, d *sliderDemo, headerBand, headroomBand image.Rectangle, pt ui.Point, label string) {
		t.Helper()
		d.HideBubble.Set(true)
		tt.Frame()
		tt.Press(pt, 0)
		tt.Frame()
		hiddenImg := tt.Image()
		hiddenHeader, hiddenHeadroom := copyRectPixels(hiddenImg, headerBand), copyRectPixels(hiddenImg, headroomBand)
		tt.Release(pt)
		tt.Frame()

		d.HideBubble.Set(false)
		tt.Frame()
		tt.Press(pt, 0)
		tt.Frame()
		shownImg := tt.Image()
		if !bytes.Equal(copyRectPixels(shownImg, headerBand), hiddenHeader) {
			t.Fatalf("%s: floating bubble overlapped header strip %v", label, headerBand)
		}
		if headroomBand.Empty() || bytes.Equal(copyRectPixels(shownImg, headroomBand), hiddenHeadroom) {
			t.Fatalf("%s: expected visible floating bubble inside headroom strip %v", label, headroomBand)
		}
		tt.Release(pt)
		tt.Frame()
	}

	t.Run("slider-01-drag-keys-and-hide-bubble", func(t *testing.T) {
		s, tt, d := openSliderForm(t, "Slider-01", 0)
		defer s.Close()
		titleBase, ok := tt.Find("Volume")
		if !ok {
			t.Fatal("missing Volume title")
		}
		sl, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
		if !ok {
			t.Fatal("missing Slider-01 control")
		}
		r := sl.Bounds
		headerBand := image.Rect(int(r.X)-2, int(titleBase.Y)-2, int(math.Ceil(float64(r.X+r.W)))+2, int(math.Ceil(float64(titleBase.Y+titleBase.H)))+1)
		headroomBand := image.Rect(int(r.X)-12, headerBand.Max.Y+1, int(math.Ceil(float64(r.X+r.W)))+12, int(r.Y)+4)
		cy := r.Y + r.H/2

		for _, target := range []float32{5, 50, 95, 99} {
			pt := ui.Point{X: r.X + 10 + (r.W-20)*target/100, Y: cy}
			assertPressClearsHeader(t, tt, d, headerBand, headroomBand, pt, fmt.Sprintf("Slider-01@%.0f", target))
			want := fmt.Sprintf("%.0f", target)
			if math.Abs(d.Value.Peek()-float64(target)) > 0.6 || !tt.HasExactText(want) {
				t.Fatalf("target=%g: value=%g missing readout %q", target, d.Value.Peek(), want)
			}
			if titleNow, ok := tt.Find("Volume"); !ok || math.Abs(float64(titleNow.Y-titleBase.Y)) > 0.5 {
				t.Fatalf("target=%g: Volume shifted from %+v to %+v", target, titleBase, titleNow)
			}
		}
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		if math.Abs(d.Value.Peek()-98) > 0.6 || !tt.HasExactText("98") {
			t.Fatalf("KeyLeft from 99 gave value=%g texts=%v", d.Value.Peek(), tt.Texts())
		}
		keyImg := tt.Image()
		keyHeader, keyHeadroom := copyRectPixels(keyImg, headerBand), copyRectPixels(keyImg, headroomBand)
		mustClick(t, tt, galleryText("en", "sliderHideBubble"))
		tt.Frame()
		afterHide := tt.Image()
		if !d.HideBubble.Peek() || !bytes.Equal(keyHeader, copyRectPixels(afterHide, headerBand)) || bytes.Equal(keyHeadroom, copyRectPixels(afterHide, headroomBand)) {
			t.Fatalf("keyboard bubble overlapped header or failed to clear on HideBubble (hide=%v)", d.HideBubble.Peek())
		}
		if titleAfter, ok := tt.Find("Volume"); !ok || math.Abs(float64(titleAfter.Y-titleBase.Y)) > 0.5 {
			t.Fatalf("toggling HideBubble shifted Volume from %+v to %+v", titleBase, titleAfter)
		}
	})

	t.Run("adjacent-forms-and-elastic-rhythm", func(t *testing.T) {
		for _, tc := range []struct {
			index int
			code  string
			title string
			role  ui.AccessRole
		}{
			{1, "Slider-02", "Volume", ui.RoleSlider},
			{2, "Slider-03", "Volume", ui.RoleSlider},
			{3, "Slider-04", "Volume", ui.RoleSlider},
			{4, "Slider-05", "Usage range", ui.RoleGroup},
			{5, "Slider-06", "Volume", ui.RoleSlider},
		} {
			s, tt, d := openSliderForm(t, tc.code, tc.index)
			titleRect, ok := tt.Find(tc.title)
			acc, found := tt.AccessByRole(tc.role, tc.title)
			if !ok || !found {
				t.Fatalf("%s: missing title or control", tc.code)
			}
			r := acc.Bounds
			headerBand := image.Rect(int(titleRect.X)-2, int(titleRect.Y)-2, int(math.Ceil(float64(r.X+r.W)))+2, int(math.Ceil(float64(titleRect.Y+titleRect.H)))+1)
			headroomBand := image.Rect(int(r.X)-12, headerBand.Max.Y+1, int(math.Ceil(float64(r.X+r.W)))+12, int(r.Y)+4)
			var markBand image.Rectangle
			var marksBefore []byte
			if tc.index == 3 {
				// Find returns the first match. Locate the marks before the
				// header readout can also say "100", then check the same pixels.
				bottom := r.Y + r.H
				for _, mark := range []string{"0", "50", "100"} {
					mr, ok := tt.Find(mark)
					if !ok || mr.Y < bottom-1 || mr.Y+mr.H > bottom+24 || mr.X < r.X || mr.X+mr.W > r.X+r.W {
						t.Fatalf("Slider-04 mark %q outside mark row: mark=%+v slider=%+v", mark, mr, r)
					}
					markBand = markBand.Union(image.Rect(int(mr.X), int(mr.Y), int(math.Ceil(float64(mr.X+mr.W))), int(math.Ceil(float64(mr.Y+mr.H)))))
				}
				marksBefore = copyRectPixels(tt.Image(), markBand)
			}
			for _, frac := range []float32{0.05, 0.95} {
				pt := ui.Point{X: r.X + 10 + (r.W-20)*frac, Y: r.Y + r.H/2}
				assertPressClearsHeader(t, tt, d, headerBand, headroomBand, pt, fmt.Sprintf("%s@%.2f", tc.code, frac))
			}
			if tc.index == 3 {
				if got := d.Value.Peek(); got != 100 {
					t.Fatalf("Slider-04 at 95%% snapped to %g, want 100", got)
				}
				if !bytes.Equal(marksBefore, copyRectPixels(tt.Image(), markBand)) {
					t.Fatalf("Slider-04 marks moved or changed inside %v", markBand)
				}
			}
			tt.Close()
			s.Close()
		}
		for _, tc := range []struct {
			index int
			code  string
		}{{6, "Slider-07"}, {7, "Slider-08"}} {
			s, tt, _ := openSliderForm(t, tc.code, tc.index)
			titleRect, ok := tt.Find("Volume")
			sl, found := tt.AccessByRole(ui.RoleSlider, "Volume")
			if !ok || !found || sl.Bounds.Y-(titleRect.Y+titleRect.H) > 12 {
				t.Fatalf("%s: elastic header gap regressed: title=%+v slider=%+v", tc.code, titleRect, sl.Bounds)
			}
			tt.Close()
			s.Close()
		}
	})
}
