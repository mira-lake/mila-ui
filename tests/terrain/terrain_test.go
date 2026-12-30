package terrain_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainFixture(t testing.TB) *terrain.ActivityTerrainState {
	t.Helper()
	s := &terrain.ActivityTerrainState{}
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	hours := make([]terrain.TerrainHour, 168)
	for i := range hours {
		hours[i] = terrain.TerrainHour{ID: fmt.Sprintf("hour-%d", i), Day: i / 24, Hour: i % 24, Value: float64(i % 17)}
	}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	return s
}

// Unlike a settled-frame benchmark, each move changes the actual camera and
// renders the resulting polygons. This includes the interactive paint path.
func BenchmarkActivityTerrainOrbitRender(b *testing.B) {
	s := terrainFixture(b)
	tt := newReducedPlotTester(b, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	x, y := area.Bounds.X+200, area.Bounds.Y+200
	tt.Press(ui.Point{X: x, Y: y}, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		tt.MoveTo(ui.Point{X: x + float32(i%80), Y: y})
		_ = tt.Image()
	}
}

func TestActivityTerrainSnapshotIdentityUnknownAndAtomicRejection(t *testing.T) {
	s := terrainFixture(t)
	s.Selected = "hour-37"
	before := s.Summary()
	days := [7]string{"M", "T", "W", "T", "F", "S", "S"}
	for _, hours := range [][]terrain.TerrainHour{
		{{ID: "bad", Day: -1}}, {{ID: "bad", Hour: 24}}, {{ID: ""}},
		{{ID: "bad", Value: -1}}, {{ID: "bad", Value: math.NaN()}}, {{ID: "bad", Value: math.Inf(1)}},
		{{ID: "a"}, {ID: "b"}}, {{ID: "a"}, {ID: "a", Hour: 1}},
		{{ID: "a", Value: math.MaxFloat64}, {ID: "b", Hour: 1, Value: math.MaxFloat64}},
	} {
		if err := s.Replace(days, hours); err == nil {
			t.Fatal("accepted invalid snapshot")
		}
		if s.Summary() != before || s.Selected != "hour-37" {
			t.Fatal("rejected update changed original state")
		}
	}
	if err := s.Replace([7]string{}, nil); err == nil {
		t.Fatal("accepted missing day labels")
	}
	hours := []terrain.TerrainHour{{ID: "hour-37", Day: 3, Hour: 2, Value: 0}, {ID: "new", Day: 4, Hour: 2, Value: 5}}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	hours[0].Value = 999
	zero, known := s.Hour(3, 2)
	if !known || zero.Value != 0 || s.Selected != "hour-37" {
		t.Fatal("snapshot alias or original-ID selection lost")
	}
	if _, known := s.Hour(3, 1); known {
		t.Fatal("missing became a known zero")
	}
	if s.Summary().KnownHours != 2 || s.Summary().ActiveHours != 1 || s.Summary().Total != 5 {
		t.Fatal(s.Summary())
	}
	if err := s.Replace(days, nil); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "" || s.Summary().KnownHours != 0 {
		t.Fatal("removed selection or unknown snapshot not reconciled")
	}
}

func TestActivityTerrainNativeKeyboardViewAndOriginalHour(t *testing.T) {
	s := terrainFixture(t)
	var selected terrain.TerrainHour
	status := ui.NewSignal("")
	o := terrain.ActivityTerrainOptions{
		Unit:        prop.Str("sessions"),
		ShowSummary: true,
		Loading:     func() bool { return status.Get() == "loading" },
		Error: func() string {
			if status.Get() == "error" {
				return "Could not refresh"
			}
			return ""
		},
		OnSelect: func(h terrain.TerrainHour) { selected = h },
	}
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, o).Label("Weekly activity").Disabled(func() bool { return status.Get() == "disabled" })
	}, 800, 900)
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("活动地形舞台") {
		t.Fatal("native Tab did not enter the stage")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected.ID != "hour-47" || s.Selected != selected.ID {
		t.Fatalf("wrong original hour: %+v / %s", selected, s.Selected)
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != selected.ID {
		t.Fatal("first Escape cleared selection before returning to the week")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != "" {
		t.Fatal("second Escape did not clear selection")
	}
	if err := tt.Click("俯视"); err != nil {
		t.Fatal(err)
	}
	if !s.TopView {
		t.Fatal("native segment did not adopt top view")
	}
	if err := tt.Click("透视"); err != nil {
		t.Fatal(err)
	}
	if s.TopView {
		t.Fatal("native segment did not restore perspective")
	}
	for _, st := range []string{"loading", "error", "disabled"} {
		status.Set(st)
		tt.Frame()
		tt.Frame()
		selected = terrain.TerrainHour{}
		_ = tt.Click("活动地形舞台")
		tt.Key(0, ui.KeyEnter)
		if selected.ID != "" {
			t.Fatal("unavailable chart dispatched an hour")
		}
	}
}

func TestActivityTerrainPaintRiseAndCameraSettle(t *testing.T) {
	s := terrainFixture(t)
	builds := 0
	reduced, hidden := ui.NewSignal(false), ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		builds++
		motion.Adopt(func() motion.Policy { return motion.Policy{ReduceMotion: reduced.Get()} })
		ui.Column().Hidden(hidden).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		})
	}, 800, 500)
	tt.Frame()
	_ = tt.Image()
	before := builds
	tt.Advance(160 * time.Millisecond)
	_ = tt.Image()
	if builds != before {
		t.Fatal("column painting rebuilt the UI")
	}
	tt.Advance(2 * time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("idle terrain did not settle")
	}
	_ = tt.Click("放大地形")
	tt.Advance(3 * time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("camera spring did not settle")
	}
	reduced.Set(true)
	tt.Frame()
	_ = tt.Click("俯视")
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("reduced camera kept rebuilding")
	}
	hidden.Set(true)
	tt.Frame()
	_ = tt.Image()
	before = builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("hidden terrain rebuilt")
	}
}

func TestActivityTerrainStationaryHoverDoesNotStealKeyboard(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions")}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	area, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("stage missing")
	}
	fit := (area.Bounds.W - 72) / 24
	x, y := area.Bounds.X+area.Bounds.W/2-11.5*fit, area.Bounds.Y+area.Bounds.H/2-3*fit
	tt.MoveTo(ui.Point{X: x, Y: y})
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Mon 00:00 · 0 sessions"); !ok {
		t.Fatal("hover did not identify original hour")
	}
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyEnd)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Mon 23:00 · 6 sessions"); !ok {
		t.Fatal("stationary hover overrode keyboard")
	}
	if s.Selected != "" {
		t.Fatal("browsing adopted selection")
	}
	tt.MoveTo(ui.Point{X: x + 1, Y: y})
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Mon 00:00 · 0 sessions"); !ok {
		t.Fatal("real pointer movement did not recover hover")
	}
}

func TestActivityTerrainHoverEmphasizesCrossWithoutSelecting(t *testing.T) {
	s := terrainFixture(t)
	hours := make([]terrain.TerrainHour, 168)
	for i := range hours {
		hours[i], _ = s.Hour(i/24, i%24)
		hours[i].Value = 10
	}
	if err := s.Replace([7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, hours); err != nil {
		t.Fatal(err)
	}
	s.TopView = true
	beforeData := s.Summary()
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	fit := (area.Bounds.W - 72) / 24
	x := area.Bounds.X + area.Bounds.W/2 - 11.5*fit
	y := area.Bounds.Y + area.Bounds.H/2
	before := tt.Image()
	tt.MoveTo(ui.Point{X: x + 2*fit, Y: y})
	after := tt.Image()
	for hour := range 24 {
		px := int(x + float32(hour)*fit)
		if before.At(px, int(y)) == after.At(px, int(y)) {
			t.Fatalf("hover left hour %d of the active day unemphasized", hour)
		}
		otherY := int(y + 3*fit)
		changed := before.At(px, otherY) != after.At(px, otherY)
		if changed != (hour == 2) {
			t.Fatalf("other day hour %d: changed=%t, want only the active hour column", hour, changed)
		}
	}
	for day := range 7 {
		py := int(y + float32(day-3)*fit)
		px := int(x + 2*fit)
		if before.At(px, py) == after.At(px, py) {
			t.Fatalf("active hour left day %d unemphasized", day)
		}
	}
	ar, ag, ab, _ := after.At(int(x+2*fit), int(y)).RGBA()
	br, bg, bb, _ := after.At(int(x+23*fit), int(y)).RGBA()
	// Projected caps have different fractional pixel coverage over the tinted floor.
	// Allow three 8-bit steps; a second cross tint would change these by much more.
	if max(math.Abs(float64(ar)-float64(br)), math.Abs(float64(ag)-float64(bg)), math.Abs(float64(ab)-float64(bb))) > 3*257 {
		t.Fatal("intersection was tinted more than the rest of the cross")
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "Thu"); !ok {
		t.Fatal("active day pill is missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "02:00"); !ok {
		t.Fatal("non-tick active hour pill is missing")
	}
	tt.MoveTo(ui.Point{X: x + 5*fit, Y: y + fit})
	moved := tt.Image()
	if moved.At(int(x+2*fit), int(y+3*fit)) != before.At(int(x+2*fit), int(y+3*fit)) {
		t.Fatal("old hour column stayed highlighted after a real pointer move")
	}
	if s.Selected != "" || s.Summary() != beforeData {
		t.Fatal("hover changed selection or activity facts")
	}
}

func TestActivityTerrainCanceledDragAndUnknownActivation(t *testing.T) {
	var s terrain.ActivityTerrainState
	if err := s.Replace([7]string{"M", "T", "W", "T", "F", "S", "S"}, []terrain.TerrainHour{{ID: "known", Hour: 1, Value: 10}}); err != nil {
		t.Fatal(err)
	}
	s.TopView = true
	selected := 0
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(&s, terrain.ActivityTerrainOptions{OnSelect: func(h terrain.TerrainHour) { selected++ }}).Label("Activity")
	}, 800, 600)
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if selected != 0 {
		t.Fatal("unknown hour dispatched an invented value")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if selected != 1 || s.Selected != "known" {
		t.Fatal("known hour lost original identity")
	}
	_ = tt.Click("重置视角")
	_ = tt.Click("俯视")
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	x, y := area.Bounds.X+area.Bounds.W/2, area.Bounds.Y+area.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 60, Y: y + 20})
	tt.CancelPress()
	tt.Release(ui.Point{X: x + 60, Y: y + 20})
	if selected != 1 || s.Selected != "" {
		t.Fatal("canceled drag activated a cell")
	}
	if s.TopView {
		t.Fatal("manual orbit still claimed the top preset")
	}
}

func TestActivityTerrainPreciseVerticalScrollBelongsToPage(t *testing.T) {
	s := terrainFixture(t)
	page := ui.NewScrollState()
	tt := newReducedPlotTester(t, func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(page).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
			ui.Box().Style(style.Height(800), style.NoShrink(true))
		})
	}, 800, 400)
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	tt.Scroll(ui.Point{X: area.Bounds.X + 100, Y: area.Bounds.Y + 100}, 0, 90)
	tt.Advance(time.Second)
	if page.Y() <= 0 {
		t.Fatal("terrain consumed precise vertical page scrolling")
	}
}

func TestActivityTerrainEscapeFromPeakButtonReturnsThenClears(t *testing.T) {
	s := terrainFixture(t)
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), ShowSummary: true}).Label("Activity")
	}, 960, 900)
	tt.Frame()
	if err := tt.Click("Mon 16:00 · 16 sessions"); err != nil {
		t.Fatal(err)
	}
	if s.Selected != "hour-16" {
		t.Fatalf("peak button lost original hour: %q", s.Selected)
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if s.Selected != "hour-16" {
		t.Fatal("first Escape from peak button cleared prematurely")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != "" {
		t.Fatal("second Escape from peak button did not clear")
	}
}

func TestActivityTerrainFlyReadoutStaysWithOriginalHourAfterPointerLeaves(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions")}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	fit := (area.Bounds.W - 72) / 24
	x, y := area.Bounds.X+area.Bounds.W/2-8.5*fit, area.Bounds.Y+area.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
	tt.MoveTo(ui.Point{X: 790, Y: 590})
	for range 3 {
		tt.Frame()
	}
	if s.Selected != "hour-75" {
		t.Fatalf("selected wrong original hour: %s", s.Selected)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Thu 03:00 · 7 sessions"); !ok {
		t.Fatal("pointer leave erased the fly readout")
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "03:00"); !ok {
		t.Fatal("pointer leave erased the fly hour capsule")
	}
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Thu 04:00 · 8 sessions"); !ok || s.Selected != "hour-75" {
		t.Fatal("keyboard browsing did not continue from the pinned original hour")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != "hour-75" {
		t.Fatal("returning to the week erased the selection")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Selected != "" {
		t.Fatal("second Escape did not clear selection")
	}
}

func TestActivityTerrainEnterReturnsFromPinnedHourAfterPointerLeaves(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	calls := 0
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit:     prop.Str("sessions"),
			OnSelect: func(terrain.TerrainHour) { calls++ },
		}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing native stage")
	}
	fit := (stage.Bounds.W - 72) / 24
	tt.ClickAt(ui.Point{X: stage.Bounds.X + stage.Bounds.W/2 - 8.5*fit, Y: stage.Bounds.Y + stage.Bounds.H/2})
	tt.MoveTo(ui.Point{X: 790, Y: 590})
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Thu 03:00 · 7 sessions"); !ok || s.Selected != "hour-75" || calls != 1 {
		t.Fatalf("expected the pinned hour, got %q with %d callbacks", s.Selected, calls)
	}
	tt.Key(0, ui.KeyEnter)
	// Returning from the pinned hour leaves the selection available for Escape.
	tt.Key(0, ui.KeyEscape)
	if s.Selected != "" || calls != 1 {
		t.Fatalf("Enter did not return to the week: selection=%q callbacks=%d", s.Selected, calls)
	}
}

func TestActivityTerrainStageUsesNativeKeyboardFocusRing(t *testing.T) {
	s := terrainFixture(t)
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Background(style.Palette.Background)).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		})
	}, 800, 600)
	tt.Frame()
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	before := tt.Image()
	x, y := area.Bounds.X+2, area.Bounds.Y+100
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
	clicked := tt.Image()
	px, py := int(area.Bounds.X+1), int(area.Bounds.Y+area.Bounds.H/2)
	if clicked.At(px, py) != before.At(px, py) {
		t.Fatal("pointer focus painted an extra inner ring")
	}
	tt.Key(0, ui.KeyTab)
	for i := 0; i < 15 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	keyboard := tt.Image()
	if keyboard.At(px, py) != before.At(px, py) {
		t.Fatal("keyboard focus painted a duplicate inner ring")
	}
	ring := false
	for offset := 1; offset <= 5; offset++ {
		px := int(area.Bounds.X) - offset
		ring = ring || keyboard.At(px, py) != before.At(px, py)
	}
	if !ring {
		t.Fatal("native keyboard focus ring is missing")
	}
}

func TestActivityTerrainFlyPaintStaysInsideStage(t *testing.T) {
	s := terrainFixture(t)
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		})
	}, 800, 650)
	tt.Frame()
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyEnd)
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	before := tt.Image()
	tt.Key(0, ui.KeyEnter)
	after := tt.Image()
	for y := int(area.Bounds.Y+area.Bounds.H) + 2; y < 650; y++ {
		for x := 0; x < 800; x++ {
			if before.At(x, y) != after.At(x, y) {
				t.Fatalf("fly paint escaped into the legend/footer at %d,%d", x, y)
			}
		}
	}
}

func TestActivityTerrainReadoutFollowsFiniteHeightRise(t *testing.T) {
	s := terrainFixture(t)
	builds := 0
	tt := newPlotTester(t, func() {
		builds++
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Unit: prop.Str("sessions")}).Label("Activity")
	}, 800, 600)
	tt.Frame()
	for i := 0; i < 12 && !tt.Focused("活动地形舞台"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	for range 16 {
		tt.Key(0, ui.KeyRight)
	}
	before, ok := tt.AccessByRole(ui.RoleStatus, "Mon 16:00 · 16 sessions")
	if !ok {
		t.Fatal("wave readout missing")
	}
	tt.Advance(400 * time.Millisecond)
	after, ok := tt.AccessByRole(ui.RoleStatus, "Mon 16:00 · 16 sessions")
	if !ok || after.Bounds.Y >= before.Bounds.Y-20 {
		t.Fatalf("readout did not follow the rising cap: before=%+v after=%+v", before.Bounds, after.Bounds)
	}
	tt.Advance(2 * time.Second)
	count := builds
	tt.Advance(time.Second)
	if builds != count || pending(tt) {
		t.Fatal("readout wave did not stop")
	}
}

func TestActivityTerrainHiddenHoveredRiseStopsRequestingBuilds(t *testing.T) {
	s := terrainFixture(t)
	s.TopView = true
	hidden, builds := ui.NewSignal(false), 0
	tt := newPlotTester(t, func() {
		builds++
		ui.Column().Hidden(hidden).Children(func() { terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity") })
	}, 800, 600)
	tt.Frame()
	area, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	fit := (area.Bounds.W - 72) / 24
	tt.MoveTo(ui.Point{X: area.Bounds.X + area.Bounds.W/2 - 11.5*fit, Y: area.Bounds.Y + area.Bounds.H/2 - 3*fit})
	hidden.Set(true)
	tt.Frame()
	before := builds
	tt.Advance(200 * time.Millisecond)
	// InView reads committed visibility, so one final commit may settle it.
	if builds > before+1 || pending(tt) {
		t.Fatal("hidden hovered wave kept rebuilding")
	}
}

func TestActivityTerrainPaletteAcrossAppearances(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			a := theme.NewAppearance(opts)
			tok := a.Tokens()
			s := terrainFixture(t)
			tt := newReducedPlotTester(t, func() {
				c := ui.Current()
				c.SetTheme(a.Theme)
				terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
			}, 800, 600)
			stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
			if !ok {
				t.Fatal("terrain stage is missing")
			}
			img := tt.Image()
			edge := int(stage.Bounds.Y + stage.Bounds.H)
			peak := tok.Status.Neutral.Mark
			found := false
			for y := edge; y < min(edge+35, img.Bounds().Max.Y); y++ {
				for x := 0; x < img.Bounds().Max.X; x++ {
					p := img.RGBAAt(x, y)
					found = found || p.R == peak.R && p.G == peak.G && p.B == peak.B && p.A == 255
				}
			}
			if !found {
				t.Fatalf("terrain legend did not paint peak token %v", peak)
			}
			if opts.Mode == theme.AppearanceBlack {
				x, y := int(stage.Bounds.X+4), int(stage.Bounds.Y+4)
				p := img.RGBAAt(x, y)
				if p.R != 0 || p.G != 0 || p.B != 0 || p.A != 255 {
					t.Fatalf("OLED stage background at (%d, %d) = %v", x, y, p)
				}
			}
		})
	}
}

func TestActivityTerrainResetButtonKeyboard(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		s := terrainFixture(t)
		tt := newReducedPlotTester(t, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{})
		}, 800, 600)
		tt.SetLocale("en")
		s.SetSelected("hour-37")
		tt.Frame()
		for i := 0; i < 12 && !tt.Focused("Reset view"); i++ {
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused("Reset view") || s.Selected == "" {
			t.Fatal("expected a focused reset button with an active selection")
		}
		tt.Key(0, key)
		if s.Selected != "" {
			t.Errorf("reset with %v retained selection %q", key, s.Selected)
		}
	}
}
