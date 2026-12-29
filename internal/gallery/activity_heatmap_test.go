package gallery

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityHeatmapDayReadoutsFollowLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ActivityHeatmap-06")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	check := func(label string) {
		t.Helper()
		day, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing day button %q", label)
		}
		tt.ClickAt(day.Bounds.Center())
		if _, ok := tt.AccessByRole(ui.RoleTooltip, label); !ok {
			t.Fatalf("missing day readout %q", label)
		}
	}
	check("2025-01-18 · 1 次活动")
	tt.SetLocale("en")
	if !tt.HasExactText("Selected date: 2025-01-18") {
		t.Fatal("locale change lost the selected date")
	}
	check("2025-01-18 · 1 activity")
	check("2025-02-24 · 2 activities")
	tt.SetLocale("zh-Hans")
	if !tt.HasExactText("查看日期：2025-02-24") {
		t.Fatal("switching back lost the selected date")
	}
	check("2025-02-24 · 2 次活动")
	tt.SetLocale("en")
	mustClick(t, tt, heatmapCopy("en", "Empty"))
	check("2025-01-18 · 0 activities")

	s.RestoreBrowserLocation("#components/ActivityHeatmap-02")
	tt.Frame()
	check("2025-01-18 · 12,000 tokens")
	if got := galleryText("en", "heatmapDayTokens", map[string]any{"date": "2025-01-18", "count": 1}); got != "2025-01-18 · 1 token" {
		t.Fatalf("single token readout = %q", got)
	}
}

func TestActivityHeatmapExpandedAnnualPreview(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var family heatmapFamily
		d := family.form(1)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(uitheme.Theme(dark))
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(32), style.Gap(20), style.Background(browserStageSurface(*uitheme.TokensOf().Peek()))).Children(func() {
				ui.Text(galleryText(c.Locale(), "catalog_heatmap_tokens_name")).Style(style.FontSize(22), style.FontWeight(600))
				renderHeatmap(1, d)
			})
		}, 1660, 520)
		tt.Advance(time.Second)
		if d.Chart.Summary().ActiveDays != 365 || !strings.Contains(compiledExample("ActivityHeatmap-02"), "SetCellSize(9)") {
			t.Fatal("annual view omitted activity or compact geometry")
		}
		if dir := os.Getenv("MILA_HEATMAP_EVIDENCE"); dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			write := func(name string) {
				t.Helper()
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("annual-%s-dark-%t.png", name, dark)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			d.CellSize.Set(24)
			tt.Frame()
			write("large")
			// Saturday retains ordinary usage in the enlarged view.
			label := ""
			for _, text := range tt.Texts() {
				if strings.HasPrefix(text, "2025-01-11 · ") {
					label = text
					break
				}
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			write("selected")
			d.CellSize.Set(9)
			tt.Frame()
			write("compact")
		}
	}
}

func TestActivityHeatmapSizeSettingsAndSource(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ActivityHeatmap-02")
	tt := newGalleryTester(t, s.View, 1660, 1000)
	d := s.Heatmaps.form(1)
	want := compiledExample("ActivityHeatmap-02")
	for i, size := range []float32{9, 16, 24} {
		if err := tt.Click(heatmapCopy("zh-Hans", []string{"Compact", "Comfortable", "Large"}[i])); err != nil {
			t.Fatal(err)
		}
		detail := s.heatmapSections(1)
		if d.CellSize.Peek() != size || d.Chart.Summary().ActiveDays != 365 || detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("size %g failed to preserve data or static compiled example", size)
		}
	}
}

func TestActivityHeatmapGallerySizeKeepsYearEndVisible(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ActivityHeatmap-02")
	tt := newGalleryTester(t, s.View, 390, 1000)
	if err := tt.Click("2025-01-01 · 132,000 tokens"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	for _, key := range []string{"Compact", "Large"} {
		if err := tt.Click(heatmapCopy("zh-Hans", key)); err != nil {
			t.Fatal(err)
		}
		day, ok := tt.AccessByRole(ui.RoleButton, "2025-12-31 · 228,000 tokens")
		if !ok || day.Offscreen || day.Bounds.W == 0 || s.Heatmaps.form(1).Chart.Selected != "2025-12-31" {
			t.Fatalf("%s lost the selected year-end position: %+v", key, day)
		}
	}
}

func TestActivityHeatmapGalleryRoutesAndBounds(t *testing.T) {
	for index, id := range heatmapIDs {
		code := fmt.Sprintf("ActivityHeatmap-%02d", index+1)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.key != id || entry.NavigationModule != "活动热力图" {
			t.Fatalf("wrong registration: %+v", entry)
		}
		for _, width := range []int{390, 1280} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 900)
					tt.Advance(time.Second)
					if !tt.HasText(code) {
						t.Fatal("missing identity")
					}
					if detail := s.heatmapSections(index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
						t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
					}
					area, ok := tt.AccessByRole(ui.RoleGroup, heatmapCopy("zh-Hans", "ChartLabel"))
					if !ok || area.Bounds.W < 100 || area.Bounds.X < 0 || area.Bounds.X+area.Bounds.W > float32(width)+1 {
						t.Fatalf("chart outside viewport: %+v", area)
					}
					if dir := os.Getenv("MILA_HEATMAP_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-dark-%t.png", code, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}
func TestActivityHeatmapGalleryLeapYearAndSource(t *testing.T) {
	var family heatmapFamily
	detail := family.form(1)
	tt := newGalleryTester(t, func() { renderHeatmap(1, detail) }, 850, 360)
	if err := tt.Click("2024"); err != nil {
		t.Fatal(err)
	}
	if detail.Year.Peek() != 2024 || detail.Chart.Summary().Total == 0 {
		t.Fatal("year escaped its owner")
	}
	if !tt.HasText("2024-02-29 · ") {
		t.Fatal("leap day missing")
	}
	s := New()
	defer s.Close()
	want := compiledExample("ActivityHeatmap-02")
	if got := s.heatmapSections(1); got.BuildCode != nil || got.resolveCode() != want {
		t.Fatalf("ActivityHeatmap-02 expected static compiled example, dynamic=%v", got.BuildCode != nil)
	}
	s.Heatmaps.form(1).Reduced.Set(true)
	if got := s.heatmapSections(1); got.BuildCode != nil || got.resolveCode() != want {
		t.Fatalf("ActivityHeatmap-02 compiled example should remain static across settings")
	}
}

// Export only actual native components; ordinary tests validate the embedded
// thumbnails without rewriting them. Module/detail stages remain interactive.
func TestActivityHeatmapStaticCatalogImages(t *testing.T) {
	export := os.Getenv("MILA_HEATMAP_PREVIEW_EXPORT")
	for index := range heatmapIDs {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			name := fmt.Sprintf("%s-ActivityHeatmap-%02d.png", mode, index+1)
			if export != "" {
				d := newHeatmapDemo()
				d.Reduced.Set(true)
				theme := uitheme.Theme(dark)
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Background(browserStageSurface(*uitheme.TokensOf().Peek()))).Children(func() { renderHeatmap(index, d) })
				}, 820, 320)
				if err := os.MkdirAll(export, 0755); err != nil {
					t.Fatal(err)
				}
				f, err := os.Create(filepath.Join(export, name))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			} else {
				file, err := browserPreviewFiles.Open("preview-assets/" + name)
				if err != nil {
					t.Fatal(err)
				}
				config, err := png.DecodeConfig(file)
				file.Close()
				if err != nil || config.Width != 820 || config.Height != 320 {
					t.Fatalf("invalid native thumbnail %s: %+v %v", name, config, err)
				}
			}
			if catalogEntry(fmt.Sprintf("ActivityHeatmap-%02d", index+1)).LivePreview {
				t.Fatal("global catalog builds a full calendar")
			}
		}
	}
}

func TestActivityHeatmapCatalogDoesNotMaterializeAnnualModels(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1280, 900)
	for _, d := range s.Heatmaps.Forms {
		if d != nil {
			t.Fatal("catalog constructed an annual calendar")
		}
	}
	s.RestoreBrowserLocation("#components/ActivityHeatmap-02")
	tt.Frame()
	if s.Heatmaps.Forms[1] == nil || s.Heatmaps.Forms[1].Chart.Summary().Total == 0 {
		t.Fatal("detail failed to construct its original calendar")
	}
}

func TestActivityHeatmapGalleryRetainsKnownZeroDuringRefresh(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ActivityHeatmap-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	d := s.Heatmaps.form(5)
	loaded := d.Chart.Summary()
	if loaded.Total == 0 {
		t.Fatal("initial snapshot has no activity")
	}
	for _, key := range []string{"Empty", "Loading", "Error"} {
		if err := tt.Click(heatmapCopy("zh-Hans", key)); err != nil {
			t.Fatal(err)
		}
		summary := d.Chart.Summary()
		if summary.Total != 0 || summary.ActiveDays != 0 || summary.Peak.Date != "2025-01-01" {
			t.Fatalf("%s replaced the adopted zero snapshot: %+v", key, summary)
		}
	}
	if err := tt.Click(heatmapCopy("zh-Hans", "Loaded")); err != nil {
		t.Fatal(err)
	}
	if d.Chart.Summary() != loaded {
		t.Fatalf("loaded action did not restore the activity snapshot: %+v", d.Chart.Summary())
	}
}

func TestActivityHeatmapDetailAndModuleOwnersIsolated(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ActivityHeatmap-01")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.Frame()

	// Edit detail page state: switch year to 2024.
	mustClick(t, tt, "2024")
	tt.Frame()
	if s.Heatmaps.form(0).Year.Peek() != 2024 {
		t.Fatalf("detail heatmap year = %d, want 2024", s.Heatmaps.form(0).Year.Peek())
	}
	if s.Heatmaps.Modules[0] != nil {
		t.Fatal("editing detail heatmap unexpectedly materialized module slot")
	}

	// Switch to module page: must start on default year 2025, and editing module to 2023 must not change detail.
	s.RestoreBrowserLocation("#components/module/activity-heatmap")
	tt.Frame()
	if s.Heatmaps.module(0).Year.Peek() != 2025 {
		t.Fatalf("module heatmap inherited detail year %d, want 2025", s.Heatmaps.module(0).Year.Peek())
	}
	mustClick(t, tt, "2023")
	tt.Frame()
	if s.Heatmaps.module(0).Year.Peek() != 2023 {
		t.Fatalf("module heatmap year = %d, want 2023", s.Heatmaps.module(0).Year.Peek())
	}
	if s.Heatmaps.form(0).Year.Peek() != 2024 {
		t.Fatalf("module heatmap edit polluted detail year: got %d, want 2024", s.Heatmaps.form(0).Year.Peek())
	}
}

func TestActivityHeatmap05ShowsThreeMonthDateRange(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		for _, width := range []float32{390, 1280} {
			t.Run(fmt.Sprintf("%s/w=%.0f", lang, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.locale = lang
				s.RestoreBrowserLocation("#components/ActivityHeatmap-05")
				tt := newGalleryTester(t, s.View, width, 900, reducedMotionTesterOptions)
				tt.SetLocale(lang)
				tt.Frame()

				wantUnit := "activities · Sep 1 – Nov 30, 2025"
				if lang == "zh-Hans" {
					wantUnit = "次活动 · 2025-09-01 至 2025-11-30"
				}
				if !tt.HasExactText(wantUnit) || tt.HasText("2,025") {
					t.Fatalf("ActivityHeatmap-05 missing exact ungrouped three-month unit %q; texts=%v", wantUnit, tt.Texts())
				}
				if !tt.HasText(heatmapCopy(lang, "QuarterUsage")) {
					t.Fatalf("ActivityHeatmap-05 missing descriptive stage heading %q; texts=%v", heatmapCopy(lang, "QuarterUsage"), tt.Texts())
				}
			})
		}
	}
}

func TestActivityHeatmap06SelectedStateButtonsAndZeroActivityNotice(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = lang
			s.AdoptAppearance(uitheme.NewAppearance(uitheme.AppearanceOptions{Mode: uitheme.AppearanceBlack}))
			s.RestoreBrowserLocation("#components/ActivityHeatmap-06")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(lang)
			tt.Frame()

			keys := []string{"Loaded", "Loading", "Error", "Empty"}
			initialBounds := make([]ui.Rect, len(keys))
			for i, key := range keys {
				b, ok := tt.AccessByRole(ui.RoleButton, heatmapCopy(lang, key))
				if !ok {
					t.Fatalf("missing status button %q", key)
				}
				initialBounds[i] = b.Bounds
			}

			notice := "No activity recorded for 2025."
			if lang == "zh-Hans" {
				notice = "2025 年暂无活动记录。"
			}
			for idx, key := range keys {
				btn, ok := tt.AccessByRole(ui.RoleButton, heatmapCopy(lang, key))
				if !ok {
					t.Fatalf("missing button %q", key)
				}
				// Click near trailing edge to test full hit area.
				tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W - 4, Y: btn.Bounds.Center().Y})
				tt.Frame()

				for j, other := range keys {
					got, ok := tt.AccessByRole(ui.RoleButton, heatmapCopy(lang, other))
					if !ok {
						t.Fatalf("button %q disappeared after selecting %q", other, key)
					}
					if got.Checked != (j == idx) {
						t.Fatalf("after clicking %q: button %q checked=%t, want %t", key, other, got.Checked, j == idx)
					}
					if math.Abs(float64(got.Bounds.Y-initialBounds[j].Y)) > 0.5 {
						t.Fatalf("button %q shifted vertically after selecting %q: %.2f -> %.2f", other, key, initialBounds[j].Y, got.Bounds.Y)
					}
				}
				_, hasNotice := tt.AccessByRole(ui.RoleStatus, notice)
				if hasNotice != (idx == 3) {
					t.Fatalf("state %q: zero-activity status %q present=%t, want %t; texts=%v", key, notice, hasNotice, idx == 3, tt.Texts())
				}
			}
		})
	}
}
