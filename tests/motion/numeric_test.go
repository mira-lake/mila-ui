package motion_test

import (
	"bytes"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNumericTextDirectionAndSettling(t *testing.T) {
	value := 12
	var builds int
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(20).Children(func() {
			motion.NumericText(c, strconv.Itoa(value), float64(value), motion.NumericOptions{
				Tempo: motion.NumericCompact,
			}).FontSize(14).FontWeight(600)
		})
	}, 200, 80)

	if tt.FramePending() {
		t.Fatal("initial numeric mount should not schedule animation frames")
	}

	// Increment triggers a paint-only rolling transition and settles cleanly.
	value = 13
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("incrementing numeric value did not start a transition")
	}
	buildsBefore := builds
	tt.Advance(64 * time.Millisecond)
	midUp := slices.Clone(tt.Image().Pix)
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("numeric increment transition did not settle")
	}
	if builds != buildsBefore {
		t.Fatalf("numeric transition rebuilt the view %d times; expected paint-only frames", builds-buildsBefore)
	}
	settledUp := slices.Clone(tt.Image().Pix)
	if bytes.Equal(midUp, settledUp) {
		t.Fatal("midpoint increment frame matched settled frame; digits did not animate")
	}

	// Unchanged value schedules zero frames.
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("unchanged numeric value scheduled animation frames")
	}

	// Decrement rolls in the opposite direction and settles cleanly.
	value = 12
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("decrementing numeric value did not start a transition")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("numeric decrement transition did not settle")
	}
}

func TestNumericTextMotionGuardsAndNoStaleReplay(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		optReduce, sysReduce, disable, hide bool
	}{
		{name: "instance-reduce", optReduce: true},
		{name: "system-reduce", sysReduce: true},
		{name: "disabled-ancestor", disable: true},
		{name: "window-hidden", hide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := 4
			optReduce := tc.optReduce
			disabled := tc.disable
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Row(c).Padding(20).Disabled(disabled).Children(func() {
					motion.NumericText(c, strconv.Itoa(value), float64(value), motion.NumericOptions{
						Tempo:        motion.NumericDefault,
						ReduceMotion: optReduce,
					}).FontSize(14)
				})
			}, 200, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.sysReduce}})

			if tc.hide {
				tt.SetWindowHidden(true)
			}
			value = 9
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s: changing value under guard scheduled animation frames", tc.name)
			}

			// Re-enabling motion without a new value change must not replay a stale transition.
			optReduce = false
			disabled = false
			if tc.sysReduce {
				tt.SetPreferences(ui.Preferences{})
			}
			if tc.hide {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s: restoring motion replayed a stale transition", tc.name)
			}
		})
	}
}

func TestNumericTextNonFiniteResetsBaseline(t *testing.T) {
	text := "42%"
	value := 42.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(20).Children(func() {
			motion.ApplyNumeric(c, ui.Text(c, text).FontSize(14), value, motion.NumericOptions{
				Tempo: motion.NumericMetric,
			})
		})
	}, 200, 80)

	// Switching to a non-finite unknown placeholder does not roll.
	text = "—"
	value = math.NaN()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("non-finite value should not trigger numeric rolling")
	}

	// Returning to a finite reading after an unknown gap does not replay from 42.
	text = "18%"
	value = 18.0
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("first finite value after non-finite gap should not replay stale transition")
	}
}

func TestNumericTextFormatOnlyChangeSkipsRollWithoutBreakingNextChange(t *testing.T) {
	text := "10"
	value := 10.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(20).Children(func() {
			motion.NumericText(c, text, value, motion.NumericOptions{Tempo: motion.NumericCompact}).FontSize(14)
		})
	}, 200, 80)

	// Formatting-only change with equal numeric value must not roll.
	text = "10.0"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("same-value formatting change should not animate")
	}
	if !tt.HasText("10.0") {
		t.Fatal("formatted text 10.0 missing")
	}

	// Next genuine value change must still roll cleanly from "10.0" -> "11.0".
	text = "11.0"
	value = 11.0
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("subsequent numeric value change after format-only sync did not animate")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("subsequent roll did not settle")
	}
}

func TestNumericTextSettlesOnLateParentDisabled(t *testing.T) {
	value := 1
	lateDisabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		row := ui.Row(c).Padding(20)
		row.Children(func() {
			motion.NumericText(c, strconv.Itoa(value), float64(value), motion.NumericOptions{Tempo: motion.NumericCompact}).FontSize(14)
		})
		// Deliberately apply Disabled AFTER Children to verify late-disabled settlement.
		row.Disabled(lateDisabled)
	}, 200, 80)

	value = 2
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("numeric increment did not start transition")
	}
	lateDisabled = true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late parent Disabled after Children did not settle numeric transition")
	}
}

func TestNumericTextCanPreserveExistingNumericTransition(t *testing.T) {
	render := func(shared bool) [][]byte {
		text, value := "42", 42.0
		animation := ui.Animation{Duration: 350 * time.Millisecond}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Padding(20).FontFeatures("pnum").Children(func() {
				if shared {
					motion.NumericText(c, text, value, motion.NumericOptions{
						Animation:            &animation,
						InheritFontFeatures:  true,
						RollUpOnly:           true,
						AnimateFormatChanges: true,
					})
				} else {
					ui.Text(c, text).ContentTransition(ui.ContentTransition{Numeric: true, Animation: &animation})
				}
			})
		}, 200, 80)
		frames := [][]byte{bytes.Clone(tt.Image().Pix)}
		text, value = "31", 31
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		frames = append(frames, bytes.Clone(tt.Image().Pix))
		tt.Advance(600 * time.Millisecond)
		text = "31.0"
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		return append(frames, bytes.Clone(tt.Image().Pix))
	}
	native, shared := render(false), render(true)
	for i := range native {
		if !bytes.Equal(native[i], shared[i]) {
			t.Errorf("shared numeric transition differs from native at frame %d", i)
		}
	}
}
