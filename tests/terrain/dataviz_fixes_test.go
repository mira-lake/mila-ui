package terrain_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityTerrainUsesSharedSegmentedControl(t *testing.T) {
	s := terrainFixture(t)
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Label:        "Activity",
			Unit:         "sessions",
			ReduceMotion: true,
		})
	}, 800, 600)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "查看方式")
	if !ok {
		t.Fatalf("expected shared ui/segmented RadioGroup for view switch; nodes=%+v", tt.AccessAll())
	}
	if group.Bounds.W <= 0 || group.Bounds.H <= 0 {
		t.Fatalf("segmented view group has empty bounds: %+v", group)
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "透视"); !ok {
		t.Fatal("missing Perspective radio segment")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "俯视"); !ok {
		t.Fatal("missing Top view radio segment")
	}
	if err := tt.Click("俯视"); err != nil {
		t.Fatal(err)
	}
	if !s.TopView {
		t.Fatal("clicking Top view segment did not switch to TopView")
	}
}

func TestActivityTerrainWeekdayBadgeDoesNotTruncateAndFocusStaysClear(t *testing.T) {
	var s terrain.ActivityTerrainState
	days := [7]string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	hours := make([]terrain.TerrainHour, 0, 168)
	for day := 0; day < 7; day++ {
		for hour := 0; hour < 24; hour++ {
			v := 100.0
			if day == 6 && hour == 15 {
				v = 4000
			}
			hours = append(hours, terrain.TerrainHour{
				ID:    fmt.Sprintf("d%d-h%02d", day, hour),
				Day:   day,
				Hour:  hour,
				Value: v,
			})
		}
	}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{
			Label:        "Activity",
			Unit:         "次",
			Height:       320,
			ReduceMotion: true,
		})
	}, 800, 520)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	for attempts := 0; attempts < 10 && !tt.Focused("活动地形舞台"); attempts++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("failed to focus terrain stage")
	}
	// Navigate to Sunday (row 6) hour 15 (the peak), then press Enter to focus/fly.
	tt.Key(0, ui.KeyHome)
	for range 6 {
		tt.Key(0, ui.KeyDown)
	}
	for range 15 {
		tt.Key(0, ui.KeyRight)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing terrain stage")
	}
	dayBadge, ok := tt.AccessByRole(ui.RoleText, "周日")
	if !ok {
		t.Fatalf("active Sunday badge missing: texts=%v", tt.Texts())
	}
	// Badge width must provide comfortable padding beyond text width (no truncation to 周…).
	if dayBadge.Bounds.W < 36 {
		t.Fatalf("active weekday badge 周日 too narrow (%.1f DIPs), risks truncation", dayBadge.Bounds.W)
	}
	readout, ok := tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing focused-cell readout")
	}
	if readout.Bounds.Y < stage.Bounds.Y+7.5 || readout.Bounds.Y+readout.Bounds.H > stage.Bounds.Y+stage.Bounds.H-7.5 {
		t.Fatalf("focused readout clipped vertically: readout=%+v stage=%+v", readout.Bounds, stage.Bounds)
	}
	// Verify focused readout does not overlap camera control buttons.
	for _, btnName := range []string{"缩小地形", "放大地形", "重置视角"} {
		btn, ok := tt.AccessByRole(ui.RoleButton, btnName)
		if !ok {
			t.Fatalf("missing camera control button %q", btnName)
		}
		if rectOverlap(readout.Bounds, btn.Bounds) {
			t.Fatalf("focused readout %+v overlaps camera button %q %+v", readout.Bounds, btnName, btn.Bounds)
		}
	}
}

func TestActivityTerrainDarkAndOLEDLevel0LegendSwatchHasBorder(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := app.Tokens()
			s := terrainFixture(t)
			tt := newPlotTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas), style.Padding(16)).Children(func() {
					terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
						Label:        "Activity",
						Height:       260,
						ReduceMotion: true,
					})
				})
			}, 720, 460)
			tt.SetLocale("en")
			tt.Frame()

			less, okL := tt.Find("Less")
			more, okM := tt.Find("More")
			if !okL || !okM {
				t.Fatalf("missing legend labels Less/More: %v", tt.Texts())
			}
			// Level-0 swatch sits immediately to the right of "Less" (gap=SpaceInline=4, size=9x9).
			img := tt.Image()
			x0 := int(math.Round(float64(less.X + less.W + 2)))
			x1 := min(int(more.X), x0+15)
			y0 := int(less.Y) - 2
			y1 := int(less.Y+less.H) + 2
			canvas := tok.Surface.Canvas
			bg := tok.Surface.Subtle
			distinctPixels := 0
			for y := y0; y <= y1; y++ {
				for x := x0; x <= x1; x++ {
					px := img.RGBAAt(x, y)
					c := style.RGB(px.R, px.G, px.B)
					if c != canvas && c != bg && theme.RelativeLuminance(c) > theme.RelativeLuminance(bg)+0.015 {
						distinctPixels++
					}
				}
			}
			if distinctPixels < 8 {
				t.Fatalf("%s: level-0 legend swatch lacks visible border stroke in [%d..%d, %d..%d]: only %d distinct pixels", tc.name, x0, x1, y0, y1, distinctPixels)
			}
		})
	}
}
