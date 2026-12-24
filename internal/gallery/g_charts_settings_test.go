package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartControl(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	item, ok := tt.AccessNamed(name)
	if !ok || item.Offscreen || !item.Focusable {
		t.Fatalf("chart control %q unavailable: %+v", name, item)
	}
	return item
}

func TestChartSettingsModeTargets(t *testing.T) {
	for _, code := range []string{"LineChart-01", "LineChart-02", "BarChart-01", "BarChart-06", "AreaChart-05", "PieChart-01", "PieChart-03", "PieChart-04"} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(code+"/"+lang, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, 1440, 1200, reducedMotionTesterOptions)
				tt.SetLocale(lang)
				tt.Frame()

				plotName := lineCopy(lang, "ChartLabel")
				switch code {
				case "PieChart-01", "PieChart-03", "PieChart-04":
					plotName = pieCopy(lang, "ChartLabel")
				case "AreaChart-05":
					plotName = areaCopy(lang, "ChartLabel")
				case "BarChart-01":
					plotName = barCopy(lang, "ChartLabel")
				case "BarChart-06":
					plotName = barCopy(lang, "DeltaLabel")
				}
				for _, width := range []float32{1440, 960} {
					tt.Resize(width, 1200)
					tt.Frame()
					var modes [4]ui.AccessInfo
					for i := range modes {
						modes[i] = chartControl(t, tt, lineCopy(lang, fmt.Sprintf("Mode%d", i)))
					}
					check := func(selected int) {
						t.Helper()
						for i, before := range modes {
							after := chartControl(t, tt, before.Name)
							if after.Bounds != before.Bounds || after.Checked != (i == selected) {
								t.Fatalf("width %v, mode %d: %q was at %v, now at %v, checked=%t", width, selected, before.Name, before.Bounds, after.Bounds, after.Checked)
							}
						}
						plot, present := tt.AccessByRole(ui.RoleGroup, plotName)
						if present != (selected != 3) || present && (plot.Offscreen || !plot.Focusable || plot.Bounds.H == 0) {
							t.Fatalf("mode %d: unexpected plot availability: %+v", selected, plot)
						}
						if chartControl(t, tt, lineCopy(lang, "Missing")).Checked {
							t.Fatal("mode selection toggled missing readings")
						}
						for i, message := range []string{"", i18n.TextFor(lang, "lineLoading", nil), lineCopy(lang, "Failure"), i18n.TextFor(lang, "lineEmpty", nil)} {
							if i != 0 && tt.HasExactText(message) != (i == selected) {
								t.Fatalf("mode %d: unexpected visibility of %q", selected, message)
							}
						}
					}
					for _, mode := range []int{2, 2, 0, 1, 2, 3, 0} {
						tt.ClickAt(modes[mode].Bounds.Center())
						tt.Frame()
						check(mode)
					}
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					check(1)
					if !chartControl(t, tt, modes[1].Name).Focused {
						t.Fatal("selecting loading lost keyboard focus")
					}
					tt.ClickAt(modes[0].Bounds.Center())
					tt.Frame()
				}
			})
		}
	}
}

func checkChartTargets(t *testing.T, tt *ui.Tester, lang string, sequence ...int) {
	t.Helper()
	var targets [4]ui.AccessInfo
	for i := range targets {
		targets[i] = chartControl(t, tt, lineCopy(lang, fmt.Sprintf("Mode%d", i)))
	}
	for _, mode := range sequence {
		before := targets[mode]
		tt.ClickAt(before.Bounds.Center())
		tt.Frame()
		after := chartControl(t, tt, before.Name)
		if after.Bounds != before.Bounds || !after.Checked || chartControl(t, tt, lineCopy(lang, "Disabled")).Checked {
			t.Fatalf("mode %d: expected %q at %v, got %+v", mode, before.Name, before.Bounds, after)
		}
	}
}

func TestChartSettingsRemountWhileEmpty(t *testing.T) {
	for _, code := range []string{"PieChart-01", "PieChart-04"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 1130, reducedMotionTesterOptions)
			tt.Frame()
			lang := "zh-Hans"
			for _, next := range []string{"en", "zh-Hans"} {
				tt.ClickAt(chartControl(t, tt, lineCopy(lang, "Mode3")).Bounds.Center())
				tt.SetLocale(next)
				tt.Frame()
				if !tt.HasExactText(i18n.TextFor(next, "lineEmpty", nil)) {
					t.Fatal("lost empty state during language switch")
				}
				checkChartTargets(t, tt, next, 0, 2, 2)
				lang = next
			}
		})
	}
}

func TestChartSettingsResizeWhileShortened(t *testing.T) {
	for _, tc := range []struct{ code, toggle string }{
		{"PieChart-03", pieCopy("en", "HideReadout")},
		{"BarChart-01", lineCopy("en", "Disabled")},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 1130, reducedMotionTesterOptions)
			tt.SetLocale("en")
			tt.Frame()
			tt.ClickAt(chartControl(t, tt, tc.toggle).Bounds.Center())
			tt.Frame()
			tt.Resize(912, 1130)
			tt.Frame()
			target := chartControl(t, tt, tc.toggle)
			if !target.Checked {
				t.Fatal("resize lost the shorter state")
			}
			tt.ClickAt(target.Bounds.Center())
			tt.Frame()
			if after := chartControl(t, tt, tc.toggle); after.Checked || after.Bounds != target.Bounds {
				t.Fatalf("toggle moved on restore: %v -> %+v", target.Bounds, after)
			}
			checkChartTargets(t, tt, "en", 2, 2, 0)
		})
	}
}

func TestChartSettingsReflowDuringFeedback(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PieChart-04")
	tt := newGalleryTester(t, s.View, 1440, 1130, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	fail := lineCopy("en", "Mode2")
	wide := chartControl(t, tt, fail).Bounds
	for _, tc := range []struct{ base, width float32 }{{14, 650}, {16, 592}} {
		s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = tc.base })
		tt.Frame()
		checkChartTargets(t, tt, "en", 2)
		tt.Resize(tc.width, 1130)
		tt.Frame()
		checkChartTargets(t, tt, "en", 3, 2, 0, 1)
		tt.Resize(1440, 1130)
		tt.Frame()
		checkChartTargets(t, tt, "en", 0, 2, 0)
	}
	s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = 14 })
	tt.Frame()
	if got := chartControl(t, tt, fail).Bounds; got != wide {
		t.Fatalf("wide layout kept extra height: %v -> %v", wide, got)
	}
}
