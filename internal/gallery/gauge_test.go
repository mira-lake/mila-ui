package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeGalleryRegistrationUsageAndRenders(t *testing.T) {
	for i, id := range gaugeIDs {
		code := fmt.Sprintf("Gauge-%02d", i+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.key != id || e.NavigationGroup != "数据可视化" {
			t.Fatalf("bad registration: %+v", e)
		}
		for _, width := range []int{390, 1280} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 900)
					tt.Advance(time.Second)
					if !tt.HasText(code) {
						t.Fatal("missing identity")
					}
					sp := gaugeSpecFor(i, "zh-Hans")
					d := &s.Gauges.Forms[i]
					d.ensure(i)
					role := ui.RoleMeter
					if d.Unknown.Peek() {
						role = ui.RoleGroup
					}
					a, ok := tt.AccessByRole(role, sp.Label)
					if !ok || a.Bounds.W <= 0 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("gauge outside viewport: %+v", a)
					}
					detail := s.gaugeSections(i)
					want := compiledExample(code)
					if detail.BuildCode != nil || detail.resolveCode() != want || !strings.Contains(want, fmt.Sprintf("gauge.Gauge(%g, gauge.Options{", d.Value.Peek())) {
						t.Fatalf("%s expected static compiled example matching initial reading, dynamic=%v", code, detail.BuildCode != nil)
					}
					if dir := os.Getenv("MILA_GAUGE_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-dark-%t.png", code, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						_ = f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}
func TestGaugeGalleryControlsAndHiddenState(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Gauge-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	if err := tt.Click("85%"); err != nil {
		t.Fatal(err)
	}
	if s.Gauges.Forms[1].Value.Peek() != 85 || s.Gauges.Forms[0].Value != nil {
		t.Fatal("settings leaked across variants")
	}
	if a, ok := tt.AccessByRole(ui.RoleSlider, "演示读数（量程百分比）"); !ok || a.Now != 85 || a.Min != 0 || a.Max != 100 {
		t.Fatalf("percentage slider = %+v, found %t", a, ok)
	}
	tt.Advance(time.Second)
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	s.RestoreBrowserLocation("#components/Gauge-02")
	tt.Frame()
	if s.Gauges.Forms[1].Value.Peek() != 85 {
		t.Fatal("hidden reading lost")
	}
	if detail := s.gaugeSections(1); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Gauge-02") {
		t.Fatal("Gauge-02 expected static compiled example")
	}
}

func TestGaugeGalleryUnavailableRevealsMeasuredZero(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Gauge-05")
	tt := newGalleryTester(t, s.View, 1280, 1800)
	label := gaugeCopy("zh-Hans", "Label")
	if _, ok := tt.AccessByRole(ui.RoleGroup, label); !ok {
		t.Fatal("initial reading should be unavailable")
	}
	toggle, ok := tt.AccessByRole(ui.RoleCheckBox, gaugeCopy("zh-Hans", "Unknown"))
	if !ok || !toggle.Checked || toggle.Offscreen {
		t.Fatalf("unavailable checkbox = %+v, found %t", toggle, ok)
	}
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + 9, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	if s.Gauges.Forms[4].Unknown.Peek() {
		t.Fatal("unavailable checkbox did not toggle")
	}
	fact, ok := tt.AccessByRole(ui.RoleMeter, label)
	if !ok || fact.Value != "0%" || fact.Now != 0 {
		t.Fatalf("revealed reading = %+v, found %t; want measured zero", fact, ok)
	}
}

func TestGaugeCompactIntegerFormatAndContract(t *testing.T) {
	for _, tc := range []struct {
		code string
		want string
	}{
		{"Gauge-01", "67%"},
		{"Gauge-04", "67% · " + gaugeCopy("en", "Healthy")},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = "en"
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			fact, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy("en", "Label"))
			if !ok || fact.Value != tc.want {
				t.Fatalf("%s reading = %+v (ok=%t), want %q", tc.code, fact, ok, tc.want)
			}
		})
	}
	if strings.Contains(gaugeCopy("en", "Contract"), "threshold indicator change together") {
		t.Fatal("Gauge-01 contract still claims a mandatory threshold indicator")
	}
}

func TestGauge03CustomRangeTemperaturePresets(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Gauge-03")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	tt.Advance(time.Second)

	for _, want := range []string{"-20°C", "36°C", "99°C", "120°C"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
			t.Fatalf("Gauge-03 missing temperature preset button %q", want)
		}
	}
	for _, unexpected := range []string{"0%", "67%", "85%", "100%"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, unexpected); ok {
			t.Fatalf("Gauge-03 unexpectedly rendered percentage preset button %q", unexpected)
		}
	}
	for _, tc := range []struct{ locale, slider, meter string }{
		{"zh-Hans", "传感器温度（°C）", "传感器温度"},
		{"en", "Sensor temperature (°C)", "Sensor temperature"},
	} {
		tt.SetLocale(tc.locale)
		check := func(want float64) {
			t.Helper()
			a, ok := tt.AccessByRole(ui.RoleSlider, tc.slider)
			if !ok || a.Min != -20 || a.Max != 120 || a.Step != 1 || a.Now != want {
				t.Fatalf("want %q at %g, got %+v (found %t)", tc.slider, want, a, ok)
			}
			fact, ok := tt.AccessByRole(ui.RoleMeter, tc.meter)
			if !ok || fact.Now != want || fact.Value != fmt.Sprintf("%g°C", want) {
				t.Fatalf("want %q at %g°C, got %+v (found %t)", tc.meter, want, fact, ok)
			}
		}
		for _, value := range []float64{-20, 36, 99, 120} {
			mustClick(t, tt, fmt.Sprintf("%g°C", value))
			tt.Advance(time.Second)
			check(value)
		}
		if err := tt.Focus(tc.slider); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		check(120)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyLeft)
		check(-20)
		tt.Key(0, ui.KeyRight)
		check(-19)
	}
}

func TestGaugeDetailModuleAndPreviewOwnersIsolated(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Gauge-01")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.Frame()

	// Edit detail page state: click 85% preset.
	mustClick(t, tt, "85%")
	tt.Frame()
	if s.Gauges.Forms[0].Value.Peek() != 85 {
		t.Fatalf("detail gauge value = %g, want 85", s.Gauges.Forms[0].Value.Peek())
	}
	if s.Gauges.Modules[0].Value != nil || s.Gauges.Previews[0].Value != nil {
		t.Fatal("detail gauge edit polluted module or preview state")
	}

	// Open module page: must start at default 67, independent of detail's 85.
	s.RestoreBrowserLocation("#components/module/gauge")
	tt.Frame()
	if s.Gauges.Modules[0].Value.Peek() != 67 {
		t.Fatalf("module gauge inherited detail value %g, want 67", s.Gauges.Modules[0].Value.Peek())
	}
	if fact, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy("zh-Hans", "Label")); !ok || fact.Now != 67 {
		t.Fatalf("module gauge meter = %+v (ok=%t), want 67", fact, ok)
	}
	// Editing the module owner does not pollute detail or preview.
	s.Gauges.Modules[0].Value.Set(100)
	tt.Frame()
	if fact, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy("zh-Hans", "Label")); !ok || fact.Now != 100 {
		t.Fatalf("module gauge meter after module edit = %+v (ok=%t), want 100", fact, ok)
	}
	if s.Gauges.Forms[0].Value.Peek() != 85 {
		t.Fatalf("module gauge edit crossed detail owner: form=%g, want 85", s.Gauges.Forms[0].Value.Peek())
	}

	// Returning to detail preserves 85.
	s.RestoreBrowserLocation("#components/Gauge-01")
	tt.Frame()
	if fact, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy("zh-Hans", "Label")); !ok || fact.Now != 85 {
		t.Fatalf("detail gauge meter after module edit = %+v (ok=%t), want 85", fact, ok)
	}

	// Catalog preview starts at default 67 independently.
	s.RestoreBrowserLocation("#components?q=Gauge-01")
	tt.Frame()
	if s.Gauges.Previews[0].Value.Peek() != 67 {
		t.Fatalf("preview gauge value = %g, want 67", s.Gauges.Previews[0].Value.Peek())
	}
}

func TestGaugeContinuousReadingsAndReplay(t *testing.T) {
	var d gaugeDemo
	tt := newGalleryTester(t, func() { renderGauge(4, &d) }, 480, 340)
	tt.SetLocale("en")
	label := gaugeCopy("en", "Label")
	d.Reduced.Set(true)
	d.Unknown.Set(false)
	tt.Frame()
	for _, want := range []float64{0, 12, 67, 92, 0} {
		d.Value.Set(want)
		tt.Frame()
		reading, ok := tt.AccessByRole(ui.RoleMeter, label)
		if !ok || reading.Now != want {
			t.Fatalf("want %g, got %+v", want, reading)
		}
	}
	d.Replay.Set(1)
	tt.Frame()
	if reading, ok := tt.AccessByRole(ui.RoleMeter, label); !ok || reading.Value != "0%" || tt.Timers() != 0 {
		t.Fatalf("replay lost known zero or kept animating: %+v, timers=%d", reading, tt.Timers())
	}
	d.Reduced.Set(false)
	d.Value.Set(92)
	tt.Frame()
	first := slices.Clone(tt.Image().Pix)
	tt.Advance(80 * time.Millisecond)
	if slices.Equal(first, tt.Image().Pix) || strings.Contains(compiledExample("Gauge-05"), "WithReducedMotion") {
		t.Fatal("replay made reduced motion permanent")
	}
	tt.Advance(3 * time.Second)
	if galleryPending(tt) {
		t.Fatal("gauge did not settle after replay")
	}
}

func TestGauge04CompactPlacedInStorageRow(t *testing.T) {
	for _, tc := range []struct {
		locale string
		mode   theme.AppearanceMode
		width  int
	}{
		{"zh-Hans", theme.AppearanceLight, 1280},
		{"en", theme.AppearanceDark, 1280},
		{"en", theme.AppearanceBlack, 1280},
		{"en", theme.AppearanceDark, 390},
	} {
		t.Run(fmt.Sprintf("%s/%s/%d", tc.locale, tc.mode, tc.width), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.selectAppearance(tc.mode)
			s.RestoreBrowserLocation("#components/Gauge-04")
			tt := newGalleryTester(t, s.View, float32(tc.width), 900, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			tt.Frame()

			rowName := usageCopy(tc.locale, "Storage")
			row, ok := tt.AccessByRole(ui.RoleGroup, rowName)
			if !ok || row.Bounds.W <= 0 || row.Bounds.H <= 0 || row.Bounds.X < 0 || row.Bounds.X+row.Bounds.W > float32(tc.width)+1 {
				t.Fatalf("storage row missing or out of viewport: %+v (ok=%t)", row, ok)
			}
			titleNode, ok := tt.AccessByRole(ui.RoleText, rowName)
			if !ok || titleNode.Bounds.W <= 0 {
				t.Fatalf("missing storage title %q in %v", rowName, tt.Texts())
			}
			capNode, ok := tt.AccessByRole(ui.RoleText, "335 / 500 GB")
			if !ok || capNode.Bounds.W < 70 {
				t.Fatalf("missing or squeezed storage capacity 335 / 500 GB: %+v (ok=%t)", capNode, ok)
			}
			titleRect, capRect := titleNode.Bounds, capNode.Bounds
			meter, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy(tc.locale, "Label"))
			if !ok {
				t.Fatalf("missing compact gauge meter")
			}
			if meter.Bounds.X < row.Bounds.X-1 || meter.Bounds.Y < row.Bounds.Y-1 ||
				meter.Bounds.X+meter.Bounds.W > row.Bounds.X+row.Bounds.W+1 ||
				meter.Bounds.Y+meter.Bounds.H > row.Bounds.Y+row.Bounds.H+1 {
				t.Fatalf("compact gauge %+v outside storage row %+v", meter.Bounds, row.Bounds)
			}
			if !meter.Bounds.Intersect(titleRect).Empty() || !meter.Bounds.Intersect(capRect).Empty() {
				t.Fatalf("compact gauge %+v overlaps title %+v or capacity %+v", meter.Bounds, titleRect, capRect)
			}
			if tc.width >= 1280 && meter.Bounds.X < max(titleRect.X+titleRect.W, capRect.X+capRect.W) {
				t.Fatalf("wide storage row should place gauge %+v beside disk name %+v and capacity %+v", meter.Bounds, titleRect, capRect)
			}

			mustClick(t, tt, "85%")
			tt.Frame()
			if !tt.HasExactText("425 / 500 GB") {
				t.Fatalf("storage capacity did not update to 425 / 500 GB: %v", tt.Texts())
			}
			fact, ok := tt.AccessByRole(ui.RoleMeter, gaugeCopy(tc.locale, "Label"))
			want := "85% · " + gaugeCopy(tc.locale, "Warning")
			if !ok || fact.Value != want {
				t.Fatalf("compact gauge after 85%% = %+v (ok=%t), want %q", fact, ok, want)
			}
		})
	}
}

func TestGaugeFullStorageThreshold(t *testing.T) {
	for _, index := range []int{1, 3} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%d/%s", index, locale), func(t *testing.T) {
				var d gaugeDemo
				d.ensure(index)
				d.Reduced.Set(true)
				tt := newGalleryTester(t, func() { renderGauge(index, &d) }, 760, 480, reducedMotionTesterOptions)
				tt.SetLocale(locale)
				for _, test := range []struct {
					value float64
					key   string
				}{{99, "Critical"}, {100, "Full"}, {90, "Critical"}} {
					d.Value.Set(test.value)
					tt.Frame()
					meter, ok := tt.AccessByRole(ui.RoleMeter, gaugeSpecFor(index, locale).Label)
					want := fmt.Sprintf("%.0f%% · %s", test.value, gaugeCopy(locale, test.key))
					if !ok || meter.Value != want {
						t.Fatalf("meter at %v: got %q, want %q", test.value, meter.Value, want)
					}
				}
			})
		}
	}
}

func TestGaugeReadingAvailability(t *testing.T) {
	for _, tc := range []struct{ locale, title, unknown, label string }{
		{"en", "Reading availability", "Reading unavailable", "Usage percentage"},
		{"zh-Hans", "读数状态", "暂无读数", "使用比例"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Gauge-05")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(tc.locale)
			validationTarget(t, tt, ui.RoleHeading, tc.title)
			mustClick(t, tt, "67%")
			toggle := validationTarget(t, tt, ui.RoleCheckBox, tc.unknown)
			if !toggle.Checked {
				t.Fatal("preset cleared the unavailable state")
			}
			validationTarget(t, tt, ui.RoleGroup, tc.label)
			tt.ClickAt(toggle.Bounds.Center())
			validationTarget(t, tt, ui.RoleHeading, tc.title)
			meter := validationTarget(t, tt, ui.RoleMeter, tc.label)
			if meter.Value != "67%" || meter.Now != 67 || validationTarget(t, tt, ui.RoleCheckBox, tc.unknown).Checked {
				t.Fatalf("restored reading = %+v", meter)
			}
		})
	}
}

func TestGaugeUnavailableCatalogSearch(t *testing.T) {
	for _, tc := range []struct{ locale, name string }{
		{"en", "Unavailable Gauge"},
		{"zh-Hans", "暂无读数"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(tc.locale)
			mustClick(t, tt, galleryText(tc.locale, "shellSearchLabel"))
			tt.Type(tc.name)
			validationTarget(t, tt, ui.RoleTreeItem, tc.name+" · 05")
			card := validationTarget(t, tt, ui.RoleButton, tc.name)
			tt.ClickAt(card.Bounds.Center())
			if s.Mode != "" || catalogEntry(s.Code).Code != "Gauge-05" {
				t.Fatalf("search for %q opened %s, want Gauge-05", tc.name, s.BrowserLocation())
			}
		})
	}
}
