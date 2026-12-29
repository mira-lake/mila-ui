package terrain_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func pending(t *ui.Tester) bool { return t.FrameRequested() || t.Animating() || t.Timers() != 0 }

// Allow both the stage and its anchored readout to receive their sizes.
func newPlotTester(t testing.TB, view func(), w, h float32, opts ...testkit.Option) *ui.Tester {
	t.Helper()
	all := append([]testkit.Option{testkit.WithSize(w, h), testkit.WithoutTheme()}, opts...)
	tt := testkit.New(t, view, all...).Tester
	tt.Frame()
	tt.Frame()
	return tt
}

func newReducedPlotTester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return newPlotTester(t, view, w, h, testkit.WithReduceMotion(true))
}

func TestTerrainCaptureReplacementAndPause(t *testing.T) {
	s := terrainFixture(t)
	s.SetTopView(true)
	calls := 0
	shown := ui.NewSignal(true)
	tester := newPlotTester(t, func() {
		ui.Show(shown.Get, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{OnSelect: func(terrain.TerrainHour) { calls++ }})
		})
	}, 800, 600)
	stage, ok := tester.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing stage")
	}
	tester.SetWindowActive(false)
	if n := tester.Timers(); n != 0 {
		t.Fatalf("inactive terrain kept %d timers", n)
	}
	tester.Frame()
	tester.Frame()
	if pending(tester) {
		t.Fatal("inactive terrain kept animating")
	}
	tester.SetWindowActive(true)
	tester.Frame()
	button, ok := tester.Find("放大地形")
	if !ok {
		t.Fatal("missing zoom")
	}
	a := stage.Bounds.Center()
	a.X += (stage.Bounds.W - 72) / 48
	for _, other := range []int{1, 2} {
		for _, release := range []ui.Point{button.Center(), a} {
			tester.PressButton(a, 0, 1)
			tester.PressButton(button.Center(), other, 1)
			tester.ReleaseButton(release, 0)
			tester.ReleaseButton(button.Center(), other)
			if calls != 0 {
				t.Fatalf("button %d did not cancel capture", other)
			}
		}
	}
	tester.ClickAt(a)
	if calls != 1 {
		t.Fatal("fresh click failed")
	}
	shown.Set(false)
	if n := tester.Timers(); n != 0 {
		t.Fatalf("detached terrain kept %d timers", n)
	}
	tester.Frame()
	tester.Frame()
	if pending(tester) {
		t.Fatal("detached terrain kept animating")
	}
}

// Keep the camera fixed so each run measures the same mounted scene.
func BenchmarkTerrainStream(b *testing.B) {
	for _, work := range []string{"idle", "repeat", "change"} {
		b.Run(work, func(b *testing.B) {
			state := terrainFixture(b)
			view := newReducedPlotTester(b, func() {
				terrain.ActivityTerrain(state, terrain.ActivityTerrainOptions{Height: 280})
			}, 640, 460)
			hours := state.Hours
			b.ReportAllocs()
			for b.Loop() {
				if work == "change" {
					hours[0].Value = 8 - hours[0].Value
				}
				if work != "idle" {
					if err := state.Replace(state.Days, hours[:]); err != nil {
						b.Fatal(err)
					}
				}
				view.Frame()
			}
		})
	}
}

func TestTerrainScopedPalette(t *testing.T) {
	first, second := ui.LightTheme(), ui.LightTheme()
	first.Accent = style.RGB(191, 41, 54)
	second.Accent = style.RGB(30, 89, 227)
	palette := ui.NewSignal(first)
	build := func(color style.Color) *ui.Tester {
		s := terrainFixture(t)
		return newReducedPlotTester(t, func() {
			ui.Themed(palette).Children(func() {
				terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Color: func() style.Color { return color }})
			})
		}, 650, 590)
	}
	live := build(style.Palette.Accent)
	for _, p := range []*ui.Theme{first, second, first} {
		palette.Set(p)
		live.Frame()
		if !bytes.Equal(live.Image().Pix, build(p.Accent).Image().Pix) {
			t.Fatal("scoped accent differed from explicit terrain and key colors")
		}
	}
}

func TestActivityTerrainZoomButtonKeyboard(t *testing.T) {
	s := terrainFixture(t)
	tt := newReducedPlotTester(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{})
	}, 800, 600)
	tt.SetLocale("en")
	tt.Frame()
	for _, tc := range []struct {
		label string
		key   ui.Key
	}{{"Zoom in", ui.KeyEnter}, {"Zoom out", ui.KeySpace}} {
		if err := tt.Focus(tc.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		before := bytes.Clone(tt.Image().Pix)
		tt.Key(0, tc.key)
		if bytes.Equal(before, tt.Image().Pix) {
			t.Errorf("%q did not change the terrain", tc.label)
		}
	}
}
