package terrain_test

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func focusTerrainStage(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for range 12 {
		if tt.Focused("活动地形舞台") {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatal("stage did not receive keyboard focus")
}

func replaceWeek(t *testing.T, s *terrain.ActivityTerrainState, hours []terrain.TerrainHour) {
	t.Helper()
	revision := s.Revision
	if err := s.Replace(s.Days, hours); err != nil || s.Revision != revision+1 {
		t.Fatalf("Replace: %v, revision %d, want %d", err, s.Revision, revision+1)
	}
}

func TestActivityTerrainRepeatRetainsFlight(t *testing.T) {
	for _, entry := range []string{"stage", "peak"} {
		t.Run(entry, func(t *testing.T) {
			s := terrainFixture(t)
			hours := slices.Clone(s.Hours[:])
			var calls, current []terrain.TerrainHour
			o := terrain.ActivityTerrainOptions{Unit: prop.Str("sessions"), Height: 160, ShowSummary: true,
				OnSelect: func(h terrain.TerrainHour) { calls = append(calls, h) }}
			tt := newReducedPlotTester(t, func() {
				opts := o
				opts.OnSelect = func(h terrain.TerrainHour) {
					if o.OnSelect != nil {
						o.OnSelect(h)
					}
				}
				terrain.ActivityTerrain(s, opts)
			}, 1000, 540)
			tt.Frame()
			want := hours[16]
			activate := func() {
				row, ok := tt.AccessByRole(ui.RoleToggleButton, "Mon 16:00 · 16 sessions")
				if !ok {
					t.Fatal("missing peak")
				}
				r := row.Bounds
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			if entry == "stage" {
				want = hours[0]
				focusTerrainStage(t, tt)
				tt.Key(0, ui.KeyHome)
				activate = func() { tt.Key(0, ui.KeyEnter) }
			}
			activate()
			if len(calls) != 1 || calls[0] != want {
				t.Fatalf("initial callback = %+v, want %+v", calls, want)
			}
			o.OnSelect = func(h terrain.TerrainHour) { current = append(current, h) }
			tt.Frame()
			flying := sha256.Sum256(tt.Image().Pix)
			for range 4 {
				slices.Reverse(hours)
				replaceWeek(t, s, hours)
				tt.Frame()
				if sha256.Sum256(tt.Image().Pix) != flying || s.Selected != want.ID {
					t.Fatal("resending the week changed the displayed flight or selection")
				}
			}
			activate()
			if len(current) != 0 || s.Selected != want.ID {
				t.Fatal("returning to the week dispatched or cleared the hour")
			}
			activate()
			if len(calls) != 1 || len(current) != 1 || current[0] != want {
				t.Fatalf("next flight used stale callback or hour: %v, %v", calls, current)
			}
			replaceWeek(t, s, hours)
			tt.Frame()
			tt.Key(0, ui.KeyEscape)
			if s.Selected != want.ID {
				t.Fatal("first Escape cleared the selected hour")
			}
			tt.Key(0, ui.KeyEscape)
			if s.Selected != "" {
				t.Fatal("second Escape retained selection")
			}
		})
	}
}

func TestActivityTerrainHostChoicesDuringPolling(t *testing.T) {
	s := terrainFixture(t)
	hours := slices.Clone(s.Hours[:])
	o := terrain.ActivityTerrainOptions{ShowSummary: true, Unit: prop.Str("sessions")}
	config := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(config.Get, func(bool) {
			opts := o
			opts.OnSelect = func(h terrain.TerrainHour) {
				if o.OnSelect != nil {
					o.OnSelect(h)
				}
			}
			terrain.ActivityTerrain(s, opts)
		})
	}, 1000, 680)
	focusTerrainStage(t, tt)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	s.Selected = hours[2].ID
	replaceWeek(t, s, hours)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Mon 02:00 · 2 sessions"); !ok {
		t.Fatal("external selection did not move the keyboard readout")
	}
	var selected terrain.TerrainHour
	o.OnSelect = func(h terrain.TerrainHour) {
		selected = h
		s.Selected = hours[7].ID
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected != hours[2] || s.Selected != hours[7].ID {
		t.Fatal("activation lost the current hour or the host's callback selection")
	}
	s.TopView = true
	o.ShowSummary, o.Height, o.Unit = false, 180, prop.Str("units")
	o.FormatValue = func(x float64) string { return fmt.Sprintf("%.1f", x) }
	replaceWeek(t, s, hours)
	config.Set(true)
	tt.Frame()
	tt.Frame()
	stage, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	top, _ := tt.AccessNamed("俯视")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Mon 07:00 · 7.0 units"); !ok || stage.Bounds.H != 180 || !top.Checked && !top.Selected {
		t.Fatalf("host changes did not reach the stage, height=%v, top=%+v", stage.Bounds.H, top)
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Mon 16:00 · 16.0 units"); ok {
		t.Fatal("hidden summary still has peak actions")
	}
	s.SetSelected("")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.Selected != "" {
		t.Fatal("clearing external selection left an active target")
	}
}

type terrainFrame struct {
	image   [32]byte
	pending bool
}

func sampleTerrain(tt *ui.Tester) terrainFrame {
	return terrainFrame{image: sha256.Sum256(tt.Image().Pix), pending: pending(tt)}
}

func TestActivityTerrainPollDuringHeightTransition(t *testing.T) {
	run := func(poll bool) []terrainFrame {
		s := terrainFixture(t)
		hours := slices.Clone(s.Hours[:])
		reduced := ui.NewSignal(true)
		tt := newPlotTester(t, func() {
			motion.Adopt(func() motion.Policy { return motion.Policy{ReduceMotion: reduced.Get()} })
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Height: 200})
		}, 420, 330)
		tt.Advance(time.Second)
		reduced.Set(false)
		hours[16].Value, hours[0].Value = 0, 16
		replaceWeek(t, s, hours)
		tt.Frame()
		frames := []terrainFrame{sampleTerrain(tt)}
		for _, ms := range []int{120, 120, 240, 230, 200, 200} {
			tt.Advance(time.Duration(ms) * time.Millisecond)
			if poll {
				slices.Reverse(hours)
				replaceWeek(t, s, hours)
			}
			tt.Frame()
			frames = append(frames, sampleTerrain(tt))
		}
		return frames
	}
	want := run(false)
	if want[1].image == want[2].image || want[len(want)-1].pending {
		t.Fatal("control did not animate and settle")
	}
	if got := run(true); !slices.Equal(got, want) {
		t.Fatal("repeated week changed height transition pixels or pending frames")
	}
}

func TestActivityTerrainPollDuringPointerGesture(t *testing.T) {
	for _, drag := range []bool{false, true} {
		t.Run(fmt.Sprintf("drag=%t", drag), func(t *testing.T) {
			run := func(poll bool) ([]terrainFrame, []terrain.TerrainHour) {
				s := terrainFixture(t)
				s.TopView = true
				hours := slices.Clone(s.Hours[:])
				var calls []terrain.TerrainHour
				tt := newReducedPlotTester(t, func() {
					terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{Height: 240,
						OnSelect: func(h terrain.TerrainHour) { calls = append(calls, h) }})
				}, 560, 400)
				tt.Frame()
				stage, _ := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
				r := stage.Bounds
				x, y := r.X+r.W/2+(r.W-72)/48, r.Y+r.H/2
				tt.Press(ui.Point{X: x, Y: y}, 0)
				var frames []terrainFrame
				for range 3 {
					if poll {
						slices.Reverse(hours)
						replaceWeek(t, s, hours)
					}
					tt.Frame()
					if drag {
						x += 18
						tt.MoveTo(ui.Point{X: x, Y: y})
					}
					frames = append(frames, sampleTerrain(tt))
				}
				tt.Release(ui.Point{X: x, Y: y})
				return append(frames, sampleTerrain(tt)), calls
			}
			want, selected := run(false)
			if !drag && (len(selected) != 1 || selected[0].ID != "hour-84") || drag && (len(selected) != 0 || want[0].image == want[1].image) {
				t.Fatalf("unexpected gesture control, delivered %+v", selected)
			}
			got, calls := run(true)
			if !slices.Equal(got, want) || !slices.Equal(calls, selected) {
				t.Fatalf("resending the week changed the gesture, delivered %+v", calls)
			}
		})
	}
}
