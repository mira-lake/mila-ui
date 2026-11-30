package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func saveTerrainImage(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestActivityTerrainGalleryRoutesAndNativeImages(t *testing.T) {
	for index, id := range terrainIDs {
		code := fmt.Sprintf("ActivityTerrain-%02d", index+1)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != id || entry.NavigationModule != "活动地形" {
			t.Fatalf("registration: %+v", entry)
		}
		for _, width := range []int{390, 1440, 1920} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := ui.NewTester(s.View, width, 1100)
					tt.Advance(2 * time.Second)
					area, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
					if !ok || area.Bounds.W < 200 || area.Bounds.X < 0 || area.Bounds.X+area.Bounds.W > float32(width)+1 {
						t.Fatalf("stage bounds: %+v", area)
					}
					if !tt.HasText(code) {
						t.Fatal("missing original form")
					}
					if dir := os.Getenv("MILA_TERRAIN_EVIDENCE"); dir != "" {
						saveTerrainImage(t, tt, filepath.Join(dir, fmt.Sprintf("%s-%d-dark-%t.png", code, width, dark)))
					}
				})
			}
		}
	}
}

func TestActivityTerrainGalleryMetricAndStatusOwnership(t *testing.T) {
	var family terrainFamily
	d := family.form(0)
	tt := ui.NewTester(func(c *ui.Context) { renderTerrain(c, 0, d) }, 900, 900)
	before := d.Chart.Summary().Total
	if err := tt.Click("部署"); err != nil {
		t.Fatal(err)
	}
	if d.Metric != 1 || d.Chart.Summary().Total >= before {
		t.Fatal("metric did not replace its own snapshot")
	}
	if family.form(1).initialized {
		t.Fatal("metric initialized another form")
	}
	if source := d.source(0, "zh-Hans"); !strings.Contains(source, "部署") {
		t.Fatal("source mismatches adopted metric")
	}
	d.Reduced = true
	if source := d.source(0, "zh-Hans"); !strings.Contains(source, "ReduceMotion: true") {
		t.Fatal("source omitted reduced motion")
	}
	states := family.form(3)
	states.adopt(3, "zh-Hans")
	if states.Chart.Summary().KnownHours >= 168 {
		t.Fatal("missing example lost missing hours")
	}
	states.Status = 3
	states.adopt(3, "zh-Hans")
	if states.Chart.Summary().Total != 0 || states.Chart.Summary().KnownHours == 0 {
		t.Fatal("known zero became unknown")
	}
}

func TestActivityTerrainNarrowFullTokenTotalDoesNotOverlapDay(t *testing.T) {
	d := &terrainDemo{Reduced: true}
	tt := ui.NewTester(func(c *ui.Context) { renderTerrain(c, 1, d) }, 300, 1200)
	tt.Frame()
	total, ok := tt.AccessByRole(ui.RoleText, terrainQuantity(d.Chart.Summary().Total))
	if !ok {
		t.Fatal("complete token total missing")
	}
	day, ok := tt.AccessByRole(ui.RoleText, "周三")
	if !ok {
		t.Fatal("busiest day missing")
	}
	if day.Bounds.Y < total.Bounds.Y+total.Bounds.H+6 {
		t.Fatalf("narrow day overlaps long total: total=%+v day=%+v", total.Bounds, day.Bounds)
	}
}

func TestActivityTerrainStaticCatalogImages(t *testing.T) {
	export := os.Getenv("MILA_TERRAIN_PREVIEW_EXPORT")
	for index := range terrainIDs {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			name := fmt.Sprintf("%s-%02d.png", mode, 384+index)
			if export != "" {
				d := &terrainDemo{Reduced: true}
				d.adopt(index, "zh-Hans")
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(12).Background(browserStageSurface(theme.TokensOf(c))).Children(func() {
						o := d.options(index, c)
						o.ShowSummary = false
						o.Height = 190
						terrain.ActivityTerrain(c, &d.Chart, o)
					})
				}, 520, 300)
				tt.Advance(time.Second)
				saveTerrainImage(t, tt, filepath.Join(export, name))
			}
			if export == "" {
				if _, err := browserPreviewFiles.ReadFile("preview-assets/" + name); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func BenchmarkActivityTerrain168Hours(b *testing.B) {
	d := &terrainDemo{Reduced: true}
	d.adopt(0, "zh-Hans")
	tt := ui.NewTester(func(c *ui.Context) { renderTerrain(c, 0, d) }, 900, 850)
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
