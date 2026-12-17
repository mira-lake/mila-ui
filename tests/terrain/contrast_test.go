package terrain_test

import (
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTerrainInteractionUsesSelectionWashAndInverseEdges(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []style.Color{style.Transparent, style.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					s := terrainFixture(t)
					s.TopView = true
					tt := newReducedPlotTester(t, func() {
						theme.AdoptAppearance(a)
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas)).Children(func() {
							terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), Height: 280}).Label("Activity")
						})
					}, 640, 370)
					stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
					if !ok {
						t.Fatal("missing terrain stage")
					}
					wash := theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Subtle)
					countWash := func(img *image.RGBA) int {
						count := 0
						b := stage.Bounds
						for y := int(b.Y) + 16; y < int(b.Y+b.H)-16; y++ {
							for x := int(b.X) + 16; x < int(b.X+b.W)-16; x++ {
								p := img.RGBAAt(x, y)
								if p.R == wash.R && p.G == wash.G && p.B == wash.B {
									count++
								}
							}
						}
						return count
					}
					before := countWash(tt.Image())
					b := stage.Bounds
					fit := min((b.W-72)/24, (b.H-54)/7)
					tt.MoveTo(ui.Point{X: b.X + b.W/2 - 11.5*fit, Y: b.Y + b.H/2 - 3*fit})
					if after := countWash(tt.Image()); after <= before {
						t.Errorf("pointer hover did not paint the selection wash: %d -> %d pixels", before, after)
					}
					tt.MoveTo(ui.Point{X: 2, Y: 355})
					for attempts := 0; attempts < 8 && !tt.Focused("活动地形舞台"); attempts++ {
						tt.Key(0, ui.KeyTab)
					}
					tt.Key(0, ui.KeyHome)
					img := tt.Image()
					if after := countWash(img); after <= before {
						t.Errorf("active row/column did not paint the selection wash: %d -> %d pixels", before, after)
					}
					for _, label := range []string{s.Days[0], "00:00"} {
						a, ok := tt.AccessByRole(ui.RoleText, label)
						if !ok {
							t.Fatalf("missing terrain annotation %q", label)
						}
						b := a.Bounds
						x, y := int(b.X+b.W/2), int(b.Y)
						want := tok.Surface.Inverse
						px := img.RGBAAt(x, y+1)
						if px.R != want.R || px.G != want.G || px.B != want.B || theme.ContrastRatio(want, tok.Surface.Canvas) < theme.ContrastNonText {
							t.Errorf("annotation %q at %v: edge = %v, want contrasting inverse face %v", label, b, px, want)
						}
					}
				})
			}
		}
	}
}

func TestTerrainLightLowValueAndMissingSlashContrast(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	var s terrain.ActivityTerrainState
	hours := make([]terrain.TerrainHour, 0, 160)
	for day := 0; day < 7; day++ {
		for hour := 0; hour < 24; hour++ {
			// Leave the first day's early hours missing so diagonal slashes render clearly.
			if day == 0 && hour < 8 {
				continue
			}
			val := 5.0
			if day == 0 && hour == 10 {
				// Known zero-value cell used as an unslashed control beside missing cells.
				val = 0
			} else if day == 3 && hour == 12 {
				val = 100.0
			}
			hours = append(hours, terrain.TerrainHour{
				ID:    fmt.Sprintf("d%d-h%02d", day, hour),
				Day:   day,
				Hour:  hour,
				Value: val,
			})
		}
	}
	if err := s.Replace([7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, hours); err != nil {
		t.Fatal(err)
	}
	s.TopView = true
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas)).Children(func() {
			terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{
				Unit:   prop.Str("events"),
				Height: 320,
			}).Label("Activity")
		})
	}, 680, 420)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing terrain stage")
	}
	img := tt.Image()
	b := stage.Bounds
	fit := min((b.W-72)/24, (b.H-54)/7)
	cellCenter := func(day, hour int) (float32, float32) {
		return b.X + b.W/2 + (float32(hour)-11.5)*fit, b.Y + b.H/2 + (float32(day)-3)*fit
	}

	// 1. Sample a known missing cell (day=0, hour=2) inside its own interior only,
	// completely disjoint from axis labels and populated low-value cells, and compare
	// against the known zero-value unslashed control cell (day=0, hour=10).
	baseLum := theme.RelativeLuminance(tok.Border.Base)
	countDarkerThanBase := func(day, hour int) (int, float64) {
		cx, cy := cellCenter(day, hour)
		half := fit * 0.40
		count := 0
		minLum := 1.0
		for y := int(cy - half); y <= int(cy+half); y++ {
			for x := int(cx - half); x <= int(cx+half); x++ {
				px := img.RGBAAt(x, y)
				lum := theme.RelativeLuminance(style.RGB(px.R, px.G, px.B))
				if lum < minLum {
					minLum = lum
				}
				if lum < baseLum-0.08 {
					count++
				}
			}
		}
		return count, minLum
	}
	ctrlDark, _ := countDarkerThanBase(0, 10)
	if ctrlDark != 0 {
		t.Fatalf("known zero-value control cell (0,10) unexpectedly had %d dark slash pixels", ctrlDark)
	}
	slashPixels, slashMinLum := countDarkerThanBase(0, 2)
	if slashPixels < 8 || slashMinLum > baseLum-0.18 {
		t.Fatalf("missing cell (0,2) diagonal slash too faint: count=%d minLum=%.3f (baseLum=%.3f)", slashPixels, slashMinLum, baseLum)
	}

	// 2. Sample the pure interior of a known low-value, non-missing cell (day=5, hour=18,
	// value=5/100=0.05), far from both axis labels and missing cells, and assert it
	// matches the deepened light-mode fill rather than the pale floor or old 0.16 ramp.
	lx, ly := cellCenter(5, 18)
	gotLow := img.RGBAAt(int(lx), int(ly))
	wantLow := tok.Surface.Subtle.Mix(tok.Status.Neutral.Mark, .24+0.05*.76)
	oldLow := tok.Surface.Subtle.Mix(tok.Status.Neutral.Mark, .16+0.05*.84)
	if absDiff(gotLow.R, wantLow.R) > 3 || absDiff(gotLow.G, wantLow.G) > 3 || absDiff(gotLow.B, wantLow.B) > 3 {
		t.Fatalf("low-value cell (5,18) center pixel = %v, want %v (floor=%v, old=%v)", gotLow, wantLow, tok.Surface.Subtle, oldLow)
	}
	if theme.RelativeLuminance(style.RGB(gotLow.R, gotLow.G, gotLow.B)) >= theme.RelativeLuminance(oldLow) {
		t.Fatalf("low-value cell (5,18) pixel %v was not deepened beyond pre-fix ramp %v", gotLow, oldLow)
	}

	// 3. In perspective view, verify shaded side facets of low-value columns darken
	// below the top face (toward Border.Strong) instead of washing lighter toward floor.
	s.SetTopView(false)
	tt.Frame()
	perspImg := tt.Image()
	topLum := theme.RelativeLuminance(wantLow)
	darkerFacetPixels := 0
	// Restrict scan to the lower-left low-value column cluster away from peak (day=3, hour=12) and axis labels.
	for y := int(b.Y + b.H*0.52); y < int(b.Y+b.H*0.78); y++ {
		for x := int(b.X + b.W*0.30); x < int(b.X+b.W*0.44); x++ {
			px := perspImg.RGBAAt(x, y)
			c := style.RGB(px.R, px.G, px.B)
			if c == tok.Surface.Canvas || c == tok.Surface.Subtle {
				continue
			}
			lum := theme.RelativeLuminance(c)
			if lum < topLum-0.01 && lum > theme.RelativeLuminance(tok.Status.Neutral.Mark)+0.05 {
				darkerFacetPixels++
			}
		}
	}
	if darkerFacetPixels < 20 {
		t.Fatalf("light perspective view lacks darkened low-value side facets below top luminance %.3f: got %d pixels", topLum, darkerFacetPixels)
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestMissingHoursLegendSample(t *testing.T) {
	var st terrain.ActivityTerrainState
	var hours []terrain.TerrainHour
	for i := 0; i < 168; i++ {
		hours = append(hours, terrain.TerrainHour{ID: fmt.Sprint(i), Day: i / 24, Hour: i % 24})
	}
	replace := func(n int) {
		if err := st.Replace([7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, hours[:n]); err != nil {
			t.Fatal(err)
		}
	}
	replace(152)
	app := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := newReducedPlotTester(t, func() {
		theme.AdoptOptions(app)
		terrain.ActivityTerrain(&st, terrain.ActivityTerrainOptions{Height: 240})
	}, 680, 420)
	tt.SetLocale("en")
	const label = "152/168 known hours · hatching means missing"
	checkSample := func() {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatal("missing coverage")
		}
		img := tt.Image()
		// The hatch follows the top face from the upper left to the lower right.
		x, y := int(r.X-theme.SpaceMicro-4.5), int(r.Y+r.H/2)
		for _, delta := range []int{-2, 2} {
			if img.RGBAAt(x+delta, y+delta) == img.RGBAAt(x-delta, y+delta) {
				t.Fatalf("missing diagonal beside coverage at %v, offset %d", r, delta)
			}
		}
	}
	checkSample()
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		app.Set(theme.AppearanceOptions{Mode: mode})
		tt.Frame()
		tt.Frame()
		checkSample()
	}
	replace(168)
	tt.Frame()
	if tt.HasText("known hours") {
		t.Fatal("complete zero-valued week showed missing hours")
	}
	tt.Resize(420, 420)
	replace(152)
	tt.Frame()
	checkSample()
}
