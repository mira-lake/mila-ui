package terrain_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityTerrainClearResetsSnapshotAndPreservesTopView(t *testing.T) {
	var nilState *terrain.ActivityTerrainState
	nilState.Clear()

	s := terrainFixture(t)
	s.SetTopView(true)
	s.SetSelected("hour-16")
	revBefore := s.Revision

	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit:        prop.Str("sessions"),
			ShowSummary: true,
		}).Label("Activity")
	}, 960, 600)
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleGroup, "Activity terrain stage"); !ok {
		t.Fatal("expected mounted stage before Clear")
	}

	s.Clear()
	tt.Frame()
	tt.Frame()

	if !s.TopView {
		t.Fatal("Clear reset TopView preset")
	}
	if s.Selected != "" {
		t.Fatalf("Clear retained Selected = %q", s.Selected)
	}
	if s.Revision != revBefore {
		t.Fatalf("Clear changed Replace Revision from %d to %d", revBefore, s.Revision)
	}
	if got := s.Summary(); got != (terrain.TerrainSummary{}) {
		t.Fatalf("Clear left non-zero Summary = %+v", got)
	}
	if _, known := s.Hour(0, 16); known {
		t.Fatal("Clear left known hours")
	}
	if s.Days != [7]string{} {
		t.Fatalf("Clear left visible Days = %v", s.Days)
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Activity terrain stage"); ok {
		t.Fatal("stage remained mounted after Clear")
	}
	if !tt.HasText("No hourly data") {
		t.Fatalf("empty state copy missing after Clear: texts=%v", tt.Texts())
	}

	// Repeating Clear on an already-empty state is an idempotent no-op.
	s.Clear()
	tt.Frame()
	if !tt.HasText("No hourly data") {
		t.Fatal("repeated Clear disrupted empty state")
	}

	// Re-adopting data after Clear (including an identical week) must restore
	// the stage and preserve TopView.
	fresh := terrainFixture(t)
	if err := s.Replace(fresh.Days, fresh.Hours[:]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	if !s.TopView {
		t.Fatal("re-adopting after Clear lost TopView")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Activity terrain stage"); !ok {
		t.Fatal("stage did not remount after Replace following Clear")
	}
	if got := s.Summary(); got != fresh.Summary() {
		t.Fatalf("re-adopted Summary = %+v, want %+v", got, fresh.Summary())
	}
	if radio, ok := tt.AccessByRole(ui.RoleRadio, "Top view"); !ok || !radio.Checked {
		t.Fatalf("Top view radio not checked after Clear+Replace: ok=%t node=%+v", ok, radio)
	}
}

func TestActivityTerrainEmptyUnitOmitsTrailingSpace(t *testing.T) {
	var st terrain.ActivityTerrainState
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	if err := st.Replace(days, []terrain.TerrainHour{
		{ID: "h0", Day: 0, Hour: 0, Value: 12},
		{ID: "h1", Day: 0, Hour: 1, Value: 5},
	}); err != nil {
		t.Fatal(err)
	}
	unitSig := ui.NewSignal("")
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(&st, terrain.ActivityTerrainOptions{
			Unit:        unitSig.Get,
			ShowSummary: true,
		}).Label("Activity")
	}, 1100, 640)
	tt.SetLocale("en")
	tt.Frame()

	for range 12 {
		if tt.Focused("Activity terrain stage") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()

	checkNoTrailingSpace := func(wantReadout, wantBusiest string) {
		t.Helper()
		status, ok := tt.AccessByRole(ui.RoleStatus, wantReadout)
		if !ok {
			t.Fatalf("missing stage readout %q; nodes=%+v", wantReadout, tt.AccessAll())
		}
		if strings.HasSuffix(status.Name, " ") {
			t.Fatalf("stage readout has trailing space: %q", status.Name)
		}
		peak, ok := tt.AccessByRole(ui.RoleToggleButton, wantReadout)
		if !ok {
			t.Fatalf("missing peak button %q", wantReadout)
		}
		if strings.HasSuffix(peak.Name, " ") {
			t.Fatalf("peak button label has trailing space: %q", peak.Name)
		}
		foundBusiest := false
		for _, text := range tt.Texts() {
			if text == wantBusiest {
				foundBusiest = true
			}
			if strings.HasPrefix(text, wantBusiest+" ") && strings.TrimSpace(text) == wantBusiest {
				t.Fatalf("busiest day summary has trailing space: %q", text)
			}
		}
		if !foundBusiest {
			t.Fatalf("missing busiest day summary %q in %v", wantBusiest, tt.Texts())
		}
	}

	checkNoTrailingSpace("Mon 00:00 · 12", "17")

	unitSig.Set("   ")
	tt.Frame()
	tt.Frame()
	checkNoTrailingSpace("Mon 00:00 · 12", "17")

	unitSig.Set("ms")
	tt.Frame()
	tt.Frame()
	checkNoTrailingSpace("Mon 00:00 · 12 ms", "17 ms")

	unitSig.Set("")
	tt.Frame()
	tt.Frame()
	checkNoTrailingSpace("Mon 00:00 · 12", "17")
}

func TestActivityTerrainColorCallbackCachedAcrossDrawsAndOverrides(t *testing.T) {
	s := terrainFixture(t)
	colorSig := ui.NewSignal(style.RGB(60, 140, 220))
	calls := 0

	first, second := ui.LightTheme(), ui.LightTheme()
	first.Accent = style.RGB(191, 41, 54)
	second.Accent = style.RGB(30, 89, 227)
	palette := ui.NewSignal(first)

	h := testkit.New(t, func() {
		ui.Themed(palette).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
				Color: func() style.Color {
					calls++
					return colorSig.Get()
				},
				Height: 280,
			}).Label("Activity")
		})
	}, testkit.WithSize(680, 480), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	callsAfterMount := calls
	if callsAfterMount == 0 {
		t.Fatal("expected Color callback to be sampled on mount")
	}

	// Hovering, keyboard navigation, and data updates must not re-invoke Color.
	stage, ok := h.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing terrain stage")
	}
	h.MoveTo(stage.Bounds.Center())
	h.Frame()
	h.MoveTo(ui.Point{X: stage.Bounds.X + 20, Y: stage.Bounds.Y + 20})
	h.Frame()
	hours := s.Hours
	hours[0].Value = 8 - hours[0].Value
	if err := s.Replace(s.Days, hours[:]); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if calls != callsAfterMount {
		t.Fatalf("Color callback ran during draw/hover/data updates: calls %d -> %d", callsAfterMount, calls)
	}

	// Changing the Color signal updates the cached style once and repaints.
	beforeColor := bytes.Clone(h.Image().Pix)
	colorSig.Set(style.Palette.Accent)
	h.Frame()
	if calls != callsAfterMount+1 {
		t.Fatalf("Color signal change invoked callback %d times, want 1", calls-callsAfterMount)
	}
	afterAccent := bytes.Clone(h.Image().Pix)
	if bytes.Equal(beforeColor, afterAccent) {
		t.Fatal("Color signal change did not repaint terrain")
	}

	// Painter theme override switch resolves the cached raw symbolic color
	// without re-invoking the host Color callback.
	callsBeforeOverride := calls
	palette.Set(second)
	h.Frame()
	if calls != callsBeforeOverride {
		t.Fatalf("Painter theme override re-invoked Color callback: %d -> %d", callsBeforeOverride, calls)
	}
	afterOverride := h.Image().Pix
	if bytes.Equal(afterAccent, afterOverride) {
		t.Fatal("Painter theme override did not update symbolic terrain accent")
	}
}

func TestActivityTerrainHourlyUpdatePreservesTickShapeCache(t *testing.T) {
	s := terrainFixture(t)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit:   prop.Str("sessions"),
			Height: 280,
		}).Label("Activity")
	}, testkit.WithSize(680, 460), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	// Updating an hour value with no active inspector must not reshape any ticks.
	hours := s.Hours
	madeBefore := textSys.LayoutsMade()
	hours[0].Value = 8 - hours[0].Value
	if err := s.Replace(s.Days, hours[:]); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("hourly value update reshaped ticks with no active readout: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Select cell 0 via keyboard so the active readout stays pinned across
	// snapshot replacements, then update an unrelated cell (cell 50).
	for range 12 {
		if h.Focused("活动地形舞台") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("活动地形舞台") {
		t.Fatal("stage did not receive keyboard focus")
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "Mon 00:00 · 8 sessions"); !ok {
		t.Fatalf("expected initial selected readout; nodes=%+v", h.AccessAll())
	}

	madeBefore = textSys.LayoutsMade()
	hours[50].Value++
	if err := s.Replace(s.Days, hours[:]); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("updating unrelated hour reshaped active/tick annotations: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Updating the active cell's value updates the readout text while keeping
	// the tick layouts cached.
	madeBefore = textSys.LayoutsMade()
	hours[0].Value += 3
	if err := s.Replace(s.Days, hours[:]); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "Mon 00:00 · 11 sessions"); !ok {
		t.Fatalf("updated active readout missing; nodes=%+v", h.AccessAll())
	}
	if delta := textSys.LayoutsMade() - madeBefore; delta == 0 || delta >= 10 {
		t.Fatalf("updating active hour created %d text layouts, want in [1, 9] (readout only, ticks cached)", delta)
	}
}

func TestActivityTerrainCustomDarkThemeWithLightSurfacesKeepsDarkPolarity(t *testing.T) {
	custom := *ui.DarkTheme()
	custom.Dark = true
	custom.Background = style.RGB(232, 232, 226)
	custom.Surface = style.RGB(242, 242, 236)
	custom.Border = style.RGB(40, 120, 200)
	tok := theme.TokensPtrFor(&custom)
	if tok.Mode != theme.AppearanceDark {
		t.Fatalf("expected AppearanceDark for Dark=true custom theme, got %q", tok.Mode)
	}

	var st terrain.ActivityTerrainState
	hours := make([]terrain.TerrainHour, 0, 168)
	for day := 0; day < 7; day++ {
		for hour := 0; hour < 24; hour++ {
			val := 5.0
			if day == 0 && hour == 10 {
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
	if err := st.Replace([7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, hours); err != nil {
		t.Fatal(err)
	}
	st.TopView = true

	thSig := ui.NewSignal(&custom)
	accent := style.RGB(20, 40, 180)
	tt := newReducedPlotTester(t, func() {
		ui.Themed(thSig).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(custom.Background)).Children(func() {
				terrain.ActivityTerrain(&st, terrain.ActivityTerrainOptions{
					Color:  func() style.Color { return accent },
					Height: 320,
				}).Label("Activity")
			})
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
	cellCenter := func(day, hour int) (int, int) {
		return int(b.X + b.W/2 + (float32(hour)-11.5)*fit), int(b.Y + b.H/2 + (float32(day)-3)*fit)
	}

	// Low-value cell (5,18) has normalized value 0.05; dark polarity uses floor 0.18
	// rather than flipping to light floor 0.24 due to bright surface luminance.
	lx, ly := cellCenter(5, 18)
	gotLow := img.RGBAAt(lx, ly)
	wantDark := tok.Surface.Subtle.Mix(accent, 0.18+0.05*0.82)
	wrongLight := tok.Surface.Subtle.Mix(accent, 0.24+0.05*0.76)
	if absDiff(gotLow.R, wantDark.R) > 3 || absDiff(gotLow.G, wantDark.G) > 3 || absDiff(gotLow.B, wantDark.B) > 3 {
		t.Fatalf("dark custom theme low-value pixel = %v, want dark polarity %v (light would be %v)", gotLow, wantDark, wrongLight)
	}

	// Known zero-value cell (0,10) must use dark EmptyFacet (Border.Subtle composited
	// over Subtle floor) rather than light Border.Base.
	zx, zy := cellCenter(0, 10)
	gotZero := img.RGBAAt(zx, zy)
	wantZero := theme.Composite(tok.Border.Subtle, tok.Surface.Subtle)
	wrongZero := theme.Composite(tok.Border.Base, tok.Surface.Subtle)
	if absDiff(gotZero.R, wantZero.R) > 3 || absDiff(gotZero.G, wantZero.G) > 3 || absDiff(gotZero.B, wantZero.B) > 3 {
		t.Fatalf("dark custom theme zero-value pixel = %v, want Border.Subtle %v (Border.Base would be %v)", gotZero, wantZero, wrongZero)
	}
}
