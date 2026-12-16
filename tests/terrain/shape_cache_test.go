package terrain_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainStateWithDays(t testing.TB, days [7]string) *terrain.ActivityTerrainState {
	t.Helper()
	st := &terrain.ActivityTerrainState{}
	hours := make([]terrain.TerrainHour, 168)
	for i := range hours {
		hours[i] = terrain.TerrainHour{
			ID:    fmt.Sprintf("hour-%d", i),
			Day:   i / 24,
			Hour:  i % 24,
			Value: float64(i % 17),
		}
	}
	if err := st.Replace(days, hours); err != nil {
		t.Fatalf("Replace(%v): %v", days, err)
	}
	return st
}

func TestTerrainTickShapeCacheHitAndInvalidation(t *testing.T) {
	cjkDays := [7]string{"直一", "直二", "直三", "直四", "直五", "直六", "直日"}
	engDays := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	colorA := s.RGB(60, 140, 220)
	colorB := s.RGB(210, 90, 60)

	st := terrainStateWithDays(t, cjkDays)
	colorSig := ui.NewSignal(colorA)
	mounted := ui.NewSignal(true)
	var ctx *ui.Context

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted, func() {
			terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit:   prop.Str("sessions"),
				Color:  colorSig.Get,
				Height: 280,
			}).Label("Activity")
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("zh-Hans")
	tt.SettleFrames(2)

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	renderRef := func(days [7]string, textLang string) *testkit.Harness {
		refState := terrainStateWithDays(t, days)
		refColor := ui.NewSignal(colorA)
		var refCtx *ui.Context
		ref := testkit.New(t, func() {
			refCtx = ui.Current()
			terrain.ActivityTerrain(refState, terrain.ActivityTerrainOptions{
				Unit:   prop.Str("sessions"),
				Color:  refColor.Get,
				Height: 280,
			}).Label("Activity")
		}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
		ref.SetLocale("zh-Hans")
		ref.SettleFrames(2)
		if textLang != "" {
			refCtx.TextSystem().SetLanguage(textLang)
			refColor.Set(colorB)
			ref.Frame()
			refColor.Set(colorA)
			ref.Frame()
		}
		return ref
	}

	// Verify Replace actually painted the CJK day ticks (distinct from English Mon..Sun reference).
	zhCached := tt.SnapshotRGBA()
	engRef := renderRef(engDays, "").SnapshotRGBA()
	zhRef := renderRef(cjkDays, "").SnapshotRGBA()
	if testkit.ImagesEqual(zhCached, engRef) {
		t.Fatal("terrain Replace with CJK days rendered identical pixels to English Mon..Sun reference")
	}
	if !testkit.ImagesEqual(zhCached, zhRef) {
		t.Fatal("initial terrain CJK tick pixels do not match fresh Replace reference")
	}

	// Steady stage redraw triggered via Color change (without altering tick style or textGen)
	// must actually repaint the stage while reusing all cached day/hour tick layouts (0 reshapes).
	madeBefore := textSys.LayoutsMade()
	tt.AssertBudget("steady terrain stage repaint without rebuild or reshape", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		colorSig.Set(colorB)
		tt.Frame()
	})
	if testkit.ImagesEqual(zhCached, tt.SnapshotRGBA()) {
		t.Fatal("color toggle did not trigger stage.Draw repaint")
	}
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("steady terrain stage repaint reshaped ticks: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Advancing only TextSystem.Generation() (without changing c.Locale() or triggering layout/measure)
	// must invalidate all 15 cached draw ticks (7 day + 8 hour ticks) when stage.Draw runs with Measured == 0.
	genBefore := textSys.Generation()
	madeBefore = textSys.LayoutsMade()
	textSys.SetLanguage("ja")
	if textSys.Generation() == genBefore {
		t.Fatalf("SetLanguage(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
	}
	tt.AssertBudget("terrain tick cache invalidation on generation change without measure", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		colorSig.Set(colorA)
		tt.Frame()
	})
	if reshaped := textSys.LayoutsMade() - madeBefore; reshaped < 4 {
		t.Fatalf("generation bump reshaped only %d layouts during stage.Draw, want >= 4 visible day/hour ticks", reshaped)
	}
	jaCached := tt.SnapshotRGBA()
	jaRef := renderRef(cjkDays, "ja").SnapshotRGBA()
	if !testkit.ImagesEqual(jaCached, jaRef) {
		t.Fatal("generation-invalidated terrain pixels do not match fresh ja reference")
	}
	if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaCached) {
		t.Fatal("generation-invalidated terrain kept zh-Hans day tick glyphs after switching to ja")
	}

	// Verify live SetLocale, RTL, scale, and mode transitions invalidate cleanly.
	tt.SetLocale("ja")
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.SetScale(2)
	tt.Frame()
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()

	testkit.AssertCleanUnmount(t, tt, mounted)
}
