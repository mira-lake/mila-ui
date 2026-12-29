package gallery

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
		if !ok || entry.key != id || entry.NavigationModule != "活动地形" {
			t.Fatalf("registration: %+v", entry)
		}
		for _, width := range []int{390, 1440, 1920} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 1100)
					tt.Advance(2 * time.Second)
					area, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
					if !ok || area.Bounds.W < 200 || area.Bounds.X < 0 || area.Bounds.X+area.Bounds.W > float32(width)+1 {
						t.Fatalf("stage bounds: %+v", area)
					}
					if !tt.HasText(code) {
						t.Fatal("missing original form")
					}
					if detail := s.terrainSections(index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
						t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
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
	tt := newGalleryTester(t, func() { renderTerrain(0, d) }, 900, 900)
	before := d.Chart.Summary().Total
	if err := tt.Click("部署"); err != nil {
		t.Fatal(err)
	}
	if d.Metric.Peek() != "Deploys" || d.Chart.Summary().Total >= before {
		t.Fatal("metric did not replace its own snapshot")
	}
	if family.form(1).initialized {
		t.Fatal("metric initialized another form")
	}
	s := New()
	defer s.Close()
	want := compiledExample("ActivityTerrain-01")
	if detail := s.terrainSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("ActivityTerrain-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	s.Terrains.form(0).Reduced.Set(true)
	if detail := s.terrainSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("ActivityTerrain-01 compiled example should remain static across settings")
	}
	states := family.form(3)
	states.adopt(3, "zh-Hans")
	if states.Chart.Summary().KnownHours >= 168 {
		t.Fatal("missing example lost missing hours")
	}
	states.Status.Set(3)
	states.adopt(3, "zh-Hans")
	if states.Chart.Summary().Total != 0 || states.Chart.Summary().KnownHours == 0 {
		t.Fatal("known zero became unknown")
	}
}

func TestActivityTerrainStatusButtonsStayInPlace(t *testing.T) {
	for _, width := range []float32{800, 1048} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			d := s.Terrains.form(3)
			stage := s.terrainSections(3).Stages[0]
			tt := newGalleryTester(t, func() { s.renderDocumentStage(stage, width) }, width+2*documentExampleInset, 1200)
			tt.Advance(time.Second)
			keys := []string{"Loaded", "Loading", "Error", "Zero"}
			buttons := make([]ui.AccessInfo, len(keys))
			for i, key := range keys {
				b, ok := tt.AccessByRole(ui.RoleButton, terrainCopy("zh-Hans", key))
				if !ok {
					t.Fatalf("missing %s button", key)
				}
				buttons[i] = b
			}
			initial := d.Chart.Summary()
			want := initial
			for _, status := range []int{
				terrainFailed, terrainZero, terrainFailed, terrainZero,
				terrainLoading, terrainFailed, terrainLoaded, terrainLoading, terrainLoaded,
			} {
				rev := d.Chart.Revision
				button := buttons[status]
				tt.ClickAt(button.Bounds.Center())
				tt.Frame()
				if d.Status.Peek() != status {
					t.Fatalf("click on %s left status %d", keys[status], d.Status.Peek())
				}
				for _, b := range buttons {
					if got, ok := tt.AccessByRole(ui.RoleButton, b.Name); !ok || got.Bounds != b.Bounds {
						t.Fatalf("%q moved after %s: %+v -> %+v", b.Name, keys[status], b.Bounds, got.Bounds)
					}
				}
				switch status {
				case terrainLoaded:
					want = initial
				case terrainZero:
					want = terrain.TerrainSummary{KnownHours: initial.KnownHours}
				default:
					if d.Chart.Revision != rev {
						t.Fatalf("%s replaced the last successful snapshot", keys[status])
					}
				}
				if got := d.Chart.Summary(); got != want {
					t.Fatalf("%s: got %+v, want %+v", keys[status], got, want)
				}
				if tt.HasExactText(terrainCopy("zh-Hans", "Failed")) != (status == terrainFailed) {
					t.Fatalf("unexpected error visibility after %s", keys[status])
				}
				chart, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
				if !ok || chart.Disabled != (status == terrainLoading || status == terrainFailed) {
					t.Fatalf("unexpected stage availability after %s", keys[status])
				}
				root, ok := tt.AccessByRole(ui.RoleGroup, terrainCopy("zh-Hans", "ChartLabel"))
				if !ok || root.Busy != (status == terrainLoading) {
					t.Fatalf("unexpected busy state after %s", keys[status])
				}
			}
		})
	}
}

func TestActivityTerrainMetricKeepsCamera(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%v", reduced), func(t *testing.T) {
			checkTerrainCamera(t, reduced)
		})
	}
}

func checkTerrainCamera(t *testing.T, reduced bool) {
	d := newTerrainDemo()
	d.Reduced.Set(reduced)
	tt := newGalleryTester(t, func() { renderTerrain(0, d) }, 900, 960)
	tt.Advance(time.Second)
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok || stage.Bounds.W < 300 || stage.Bounds.H < 200 {
		t.Fatalf("missing stage: %+v", stage)
	}
	center := stage.Bounds.Center()
	// Sample the surface away from the controls and pointer feedback.
	pixels := func() []byte {
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(time.Second)
		crop := image.NewRGBA(image.Rect(0, 0, 250, 170))
		draw.Draw(crop, crop.Bounds(), tt.Image(), image.Pt(int(center.X)-125, int(center.Y)-85), draw.Src)
		return crop.Pix
	}
	initial := pixels()
	end := ui.Point{X: center.X + 94, Y: center.Y + 18}
	tt.PressButton(center, 0, 1)
	tt.MoveTo(end)
	tt.ReleaseButton(end, 0)
	rotated := pixels()
	if bytes.Equal(initial, rotated) {
		t.Fatal("drag did not rotate the terrain")
	}
	roundTrip := func(pose string, want []byte) {
		t.Helper()
		for _, metric := range []string{"Deploys", "Sessions"} {
			if err := tt.Click(terrainCopy("zh-Hans", metric)); err != nil {
				t.Fatal(err)
			}
			if d.Metric.Peek() != metric {
				t.Fatalf("metric did not change to %s", metric)
			}
			tt.Advance(time.Second)
		}
		if !bytes.Equal(want, pixels()) {
			t.Errorf("changing the metric moved the %s camera", pose)
		}
	}
	roundTrip("rotated", rotated)
	tt.Wheel(center, 0, -100, false, 0)
	zoomed := pixels()
	if bytes.Equal(rotated, zoomed) {
		t.Fatal("wheel input did not zoom the terrain")
	}
	roundTrip("zoomed", zoomed)
	for i := 0; i < 18 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("stage did not take focus")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	selected := d.Chart.Selected
	pinned := pixels()
	if selected == "" || bytes.Equal(pinned, zoomed) {
		t.Fatal("keyboard activation did not fly to an hour")
	}
	roundTrip("pinned", pinned)
	if d.Chart.Selected != selected {
		t.Fatalf("pinned hour changed from %q to %q", selected, d.Chart.Selected)
	}
}

func TestActivityTerrainMetricKeyboardAndReadout(t *testing.T) {
	d := newTerrainDemo()
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderTerrain(0, d) }, 900, 960)
	for i := 0; i < 10 && !tt.Focused("会话"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("会话") {
		t.Fatal("first metric did not take focus")
	}
	for _, metric := range []string{"Deploys", "Errors"} {
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		unit := terrainCopy("zh-Hans", metric)
		if d.Metric.Peek() != metric || !tt.Focused(unit) {
			t.Fatalf("keyboard lost the metric control at %s", metric)
		}
		summary := d.Chart.Summary()
		peak := summary.Peak
		name := fmt.Sprintf("%s %02d:00 · %s %s", d.Chart.Days[peak.Day], peak.Hour, terrainQuantity(peak.Value), unit)
		if _, ok := tt.AccessByRole(ui.RoleToggleButton, name); !ok {
			t.Fatalf("peak label did not adopt %q", name)
		}
		if !tt.HasExactText(terrainQuantity(summary.Total)) || !tt.HasExactText(terrainQuantity(slices.Max(summary.DayTotals[:]))+" "+unit) {
			t.Fatalf("stale summary for %s: %v", unit, tt.Texts())
		}
		if source := compiledExample("ActivityTerrain-01"); !strings.Contains(source, "Unit:") {
			t.Fatalf("compiled ActivityTerrain-01 missing Unit binding")
		}
	}
}

func TestActivityTerrainNarrowFullTokenTotalDoesNotOverlapDay(t *testing.T) {
	d := newTerrainDemo()
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderTerrain(1, d) }, 300, 1200)
	// The first measured width switches the summary to a stacked layout.
	tt.Frame()
	tt.Frame()
	total, ok := tt.AccessByRole(ui.RoleText, terrainQuantity(d.Chart.Summary().Total))
	if !ok || total.Bounds.W <= 0 || total.Bounds.H <= 0 {
		t.Fatal("complete token total missing")
	}
	day, ok := tt.AccessByRole(ui.RoleText, "周三")
	if !ok || day.Bounds.W <= 0 || day.Bounds.H <= 0 {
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
			name := fmt.Sprintf("%s-ActivityTerrain-%02d.png", mode, index+1)
			if export != "" {
				d := newTerrainDemo()
				d.Reduced.Set(true)
				d.adopt(index, "zh-Hans")
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Background(browserStageSurface(*theme.TokensOf().Peek()))).Children(func() {
						o := d.options(index)
						o.ShowSummary = false
						o.Height = 190
						terrain.ActivityTerrain(&d.Chart, o)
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
	d := newTerrainDemo()
	d.Reduced.Set(true)
	d.adopt(0, "zh-Hans")
	tt := newGalleryTester(b, func() { renderTerrain(0, d) }, 900, 850)
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestActivityTerrainSelectionFeedback(t *testing.T) {
	d := newTerrainDemo()
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() {
		renderTerrain(0, d)
		chartSelectionFeedback(d.selected, liveText(terrainCopy, "Selected"))
	}, 900, 960)
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("stage did not take focus")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	id := d.Chart.Selected
	if id == "" || !tt.HasText(terrainCopy("zh-Hans", "Selected")+id) {
		t.Fatalf("missing selected hour: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText(terrainCopy("zh-Hans", "Selected") + id) {
		t.Fatal("returning to week lost selection")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.Chart.Selected != "" || tt.HasText(id) {
		t.Fatal("clearing selection left feedback")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if d.Chart.Selected != id {
		t.Fatal("could not inspect hour again")
	}
	if err := tt.Click("重置视角"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.Chart.Selected != "" || tt.HasText(id) {
		t.Fatal("reset left stale feedback")
	}
}

func TestActivityTerrain02ExplainsCameraFocusAndSelectedReading(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = lang
			s.RestoreBrowserLocation("#components/ActivityTerrain-02")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(lang)
			tt.Frame()

			note := terrainCopy(lang, "FocusReadingNote")
			if note == "" || !tt.HasText(note) {
				t.Fatalf("ActivityTerrain-02 missing focus/reading explanation %q; texts=%v", note, tt.Texts())
			}
		})
	}
}

func (f *terrainFamily) form(index int) *terrainDemo {
	return terrainSlot(&f.Forms, index)
}
