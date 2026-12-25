package table_test

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueBarEntranceClockFollowsTableState(t *testing.T) {
	for _, tc := range []struct {
		name      string
		withTable bool
		want      float32
	}{
		{"shared", true, 1},
		{"cell-local", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := ui.NewSignalFunc([]string{"r0"}, nil)
			host := ui.NewSignal(0)
			var progress ui.Reader[float32]
			h := testkit.New(t, func() {
				if tc.withTable {
					table.Table(rows, func(r string) string { return r }, []ui.TableColumn{{Title: "Metric", Width: 200}}, func(_ string, _ int) {
						progress = table.ValueBarEntranceProgress(
							ui.Box().Style(s.Size(50, 26)),
							table.ValueBarEntranceOptions{EntranceKey: prop.Str("open"), Duration: 100 * time.Millisecond},
						)
					}, table.Options{}).Style(s.Height(120))
					return
				}
				ui.DynamicOn(host.Get, func(_ int) {
					progress = table.ValueBarEntranceProgress(
						ui.Box().Style(s.Size(50, 26)),
						table.ValueBarEntranceOptions{EntranceKey: prop.Str("open"), Duration: 100 * time.Millisecond},
					)
				})
			}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

			h.Advance(time.Second)
			if progress.Peek() != 1 || tableFrameActive(h) {
				t.Fatalf("initial entrance did not settle: progress=%g active=%v", progress.Peek(), tableFrameActive(h))
			}
			if tc.withTable {
				rows.Set([]string{"r1"})
			} else {
				host.Set(1)
			}
			h.Frame()
			if progress.Peek() != tc.want || tableFrameActive(h) != (tc.want == 0) {
				t.Fatalf("new cell progress=%g active=%t, want progress=%g", progress.Peek(), tableFrameActive(h), tc.want)
			}
		})
	}
}

func TestValueBarLocalReduceMotionInTable(t *testing.T) {
	keys := [2]*ui.Signal[string]{ui.NewSignal("open"), ui.NewSignal("open")}
	reduced := [2]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false)}
	var progress [2]ui.Reader[float32]
	h := testkit.New(t, func() {
		table.Table([]int{0, 1}, func(r int) string { return strconv.Itoa(r) }, []ui.TableColumn{{Title: "Metric", Width: 200}}, func(row, _ int) {
			theme.WithReducedMotion(reduced[row], func() {
				progress[row] = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{
					RowIndex:    row,
					EntranceKey: keys[row].Get,
					Stagger:     -1,
				})
			})
		}, table.Options{Label: prop.Str("Metrics")}).Style(s.Height(160))
	}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceLight))

	// Frame 1 marks inView=true; step once for the entrance loop to initialize if needed.
	if progress[0].Peek() != 1 || progress[1].Peek() != 0 || !tableFrameActive(h) {
		t.Fatalf("initial progress = [%v %v], active = %v", progress[0].Peek(), progress[1].Peek(), tableFrameActive(h))
	}
	h.Advance(100 * time.Millisecond)
	before := progress[1].Peek()
	keys[0].Set("local")
	h.Advance(100 * time.Millisecond)
	if progress[0].Peek() != 1 || !(0 < before && before < progress[1].Peek() && progress[1].Peek() < 1) {
		t.Fatalf("changing the reduced cell's key interrupted its sibling: %v -> [%v %v]", before, progress[0].Peek(), progress[1].Peek())
	}

	reduced[1].Set(true)
	h.Frame()
	if progress[0].Peek() != 1 || progress[1].Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("all reduced: progress = [%v %v], active = %v", progress[0].Peek(), progress[1].Peek(), tableFrameActive(h))
	}
	reduced[1].Set(false)
	h.Frame()
	if progress[1].Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("settled cell resumed in the same generation: progress = [%v %v], active = %v", progress[0].Peek(), progress[1].Peek(), tableFrameActive(h))
	}
	keys[1].Set("replay")
	h.Frame()
	if progress[0].Peek() != 1 || progress[1].Peek() != 0 || !tableFrameActive(h) {
		t.Fatalf("replay progress = [%v %v], active = %v", progress[0].Peek(), progress[1].Peek(), tableFrameActive(h))
	}
}

func TestValueBarLocalReduceMotionOutsideTable(t *testing.T) {
	key := ui.NewSignal("open")
	reduced := ui.NewSignal(true)
	var progress ui.Reader[float32]
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			progress = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{
				EntranceKey: key.Get,
			})
		})
	}, testkit.WithSize(80, 40), testkit.WithMode(theme.AppearanceLight))

	if progress.Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("reduced host: progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
	}
	reduced.Set(false)
	h.Frame()
	if progress.Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("same generation: progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
	}
	key.Set("replay")
	h.Frame()
	if progress.Peek() != 0 || !tableFrameActive(h) {
		t.Fatalf("new generation: progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
	}
	h.Advance(200 * time.Millisecond)
	reduced.Set(true)
	key.Set("skip")
	h.Frame()
	reduced.Set(false)
	key.Set("replay")
	h.Frame()
	if progress.Peek() != 0 || !tableFrameActive(h) {
		t.Fatalf("return to an earlier key after a skipped generation: progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
	}
}

func TestValueBarStaticCellsDoNotScheduleFrames(t *testing.T) {
	var progress ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			for _, row := range []int{0, 2} {
				progress = table.ValueBarEntranceProgress(ui.Box(), table.ValueBarEntranceOptions{
					RowIndex: row, Static: true,
				})
				scale10 := func() float64 { return 10 }
				table.ValueBarCell(0, table.ValueBarOptions{Scale: scale10, Text: prop.Str("0"), RowIndex: row})
				table.ValueBarCell(10, table.ValueBarOptions{Scale: scale10, Unknown: prop.True, RowIndex: row})
				table.ValueBarCell(1, table.ValueBarOptions{Text: prop.Str("1 of 2"), RowIndex: row})
				reduced := ui.NewSignal(true)
				theme.WithReducedMotion(reduced, func() {
					table.ValueBarCell(1, table.ValueBarOptions{Scale: scale10, Text: prop.Str("1"), RowIndex: row})
				})
			}
		})
	}, testkit.WithSize(240, 320), testkit.WithMode(theme.AppearanceLight))

	if progress.Peek() != 0 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("initial static progress = %v, active = %v, timers = %d", progress.Peek(), tableFrameActive(h), h.Timers())
	}
	beforeFrames := h.Stats().Frames
	h.Advance(time.Second)
	if h.Stats().Frames != beforeFrames {
		t.Fatalf("static cells caused %d extra frames across their stagger delays", h.Stats().Frames-beforeFrames)
	}
	h.Frame()
	if progress.Peek() <= 0 || progress.Peek() >= 1 || tableFrameActive(h) {
		t.Fatalf("sampled static progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
	}
}

func TestValueBarTableClockForNewHosts(t *testing.T) {
	for _, mode := range []string{"preference", "hidden", "instant"} {
		t.Run(mode, func(t *testing.T) {
			rows := ui.NewSignalFunc([]int{0}, nil)
			key := ui.NewSignal("open")
			reduced := ui.NewSignal(true)
			var ctx *ui.Context
			var progress ui.Reader[float32]
			h := testkit.New(t, func() {
				ctx = ui.Current()
				table.Table(rows, func(r int) string { return strconv.Itoa(r) }, []ui.TableColumn{{Title: "Metric", Width: 200}}, func(_, _ int) {
					theme.WithReducedMotion(reduced, func() {
						progress = table.ValueBarEntranceProgress(ui.Box().Style(s.Height(26)), table.ValueBarEntranceOptions{
							EntranceKey: key.Get,
						})
					})
				}, table.Options{Label: prop.Str("Metrics")}).Style(s.Height(120))
			}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

			h.Advance(200 * time.Millisecond)
			reduced.Set(false)
			rows.Set([]int{1})
			h.Frame()
			if progress.Peek() <= 0 || progress.Peek() >= 1 {
				t.Fatalf("new host did not join the clock started by a reduced cell: progress = %v", progress.Peek())
			}

			switch mode {
			case "preference":
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "hidden":
				h.SetWindowHidden(true)
			case "instant":
				ctx.DisableAnimations()
			}
			key.Set("next")
			reduced.Set(true)
			h.Frame()
			reduced.Set(false)
			rows.Set([]int{2})
			h.SetPreferences(ui.Preferences{})
			h.SetWindowHidden(false)
			h.Frame()
			if progress.Peek() != 1 || tableFrameActive(h) {
				t.Fatalf("new host replayed a globally settled generation: progress = %v, active = %v", progress.Peek(), tableFrameActive(h))
			}
		})
	}
}

func TestValueBarReplayOneCellWithUnchangedSiblingKey(t *testing.T) {
	keys := [2]*ui.Signal[string]{ui.NewSignal("open"), ui.NewSignal("open")}
	var progress [2]ui.Reader[float32]
	h := testkit.New(t, func() {
		table.Table([]int{0, 1}, func(r int) string { return strconv.Itoa(r) }, []ui.TableColumn{{Title: "Metric", Width: 200}}, func(row, _ int) {
			progress[row] = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{
				EntranceKey: keys[row].Get,
			})
		}, table.Options{Label: prop.Str("Metrics")}).Style(s.Height(160))
	}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceLight))

	h.Advance(200 * time.Millisecond)
	sibling := progress[1].Peek()
	keys[0].Set("replay")
	h.Frame()
	if progress[0].Peek() != 0 || progress[1].Peek() < sibling {
		t.Fatalf("replay start = [%v %v]; sibling was %v", progress[0].Peek(), progress[1].Peek(), sibling)
	}
	h.Advance(400 * time.Millisecond)
	if progress[0].Peek() <= 0 || progress[1].Peek() <= sibling {
		t.Fatalf("unchanged sibling key interrupted replay: progress = [%v %v], sibling was %v", progress[0].Peek(), progress[1].Peek(), sibling)
	}
}

func TestValueBarMotionFollowsAvailability(t *testing.T) {
	for _, cause := range []string{"inactive window", "scroll", "disabled", "late disabled"} {
		t.Run(cause, func(t *testing.T) {
			paused := ui.NewSignal(false)
			value := ui.NewSignal(50.)
			text := ui.NewSignal("50")
			var scrollEl ui.Element
			var progress ui.Reader[float32]
			var dupProgress ui.Reader[float32]
			h := testkit.New(t, func() {
				scrollEl = ui.ScrollView().Style(s.Size(s.Fill)).Scrollbars(false)
				scrollEl.Children(func() {
					col := ui.Column().Style(s.Width(s.Fill), s.Shrink(0))
					if cause == "disabled" {
						col.Disabled(paused)
					}
					col.Children(func() {
						table.ValueBarCell(value, table.ValueBarOptions{
							Text:  text.Get,
							Scale: func() float64 { return 100 },
						}).DrawOver(func(*ui.Painter, ui.Rect) {})
						host := ui.Box().Style(s.Size(60, 24))
						progress = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{})
						dupProgress = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{})
					})
					if cause == "disabled" || cause == "late disabled" {
						col.Disabled(paused)
					}
					ui.Box().Style(s.Height(600), s.Shrink(0))
				})
			}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

			h.Advance(80 * time.Millisecond)
			if progress.Peek() != dupProgress.Peek() {
				t.Fatalf("same host returned two samples: %v, %v", progress.Peek(), dupProgress.Peek())
			}
			if progress.Peek() <= 0 || progress.Peek() >= 1 || !tableFrameActive(h) {
				t.Fatalf("visible entrance: progress=%v active=%v", progress.Peek(), tableFrameActive(h))
			}
			pause := func() {
				paused.Set(true)
				switch cause {
				case "scroll":
					scrollEl.ScrollTo(0, 600)
				case "inactive window":
					h.SetWindowActive(false)
				}
			}
			pause()
			h.Frame()
			if progress.Peek() != 1 || tableFrameActive(h) {
				t.Fatalf("interrupted entrance: progress=%v active=%v", progress.Peek(), tableFrameActive(h))
			}
			value.Set(100)
			text.Set("100")
			h.Frame()
			beforeFrames := h.Stats().Frames
			h.Advance(3 * time.Second)
			if tableFrameActive(h) || h.Stats().Frames != beforeFrames {
				t.Fatalf("unavailable update scheduled %d frames", h.Stats().Frames-beforeFrames)
			}
			paused.Set(false)
			scrollEl.ScrollTo(0, 0)
			h.SetWindowActive(true)
			h.Frame()
			if !h.HasText("100") || progress.Peek() != 1 || tableFrameActive(h) {
				t.Fatalf("return replayed motion: progress=%v, text=%v", progress.Peek(), h.Texts())
			}
			value.Set(25)
			text.Set("25")
			h.Frame()
			if !tableFrameActive(h) {
				t.Fatal("next visible value change did not animate")
			}
			h.Advance(48 * time.Millisecond)
			pause()
			h.Frame()
			if tableFrameActive(h) {
				t.Fatal("interrupting a running value change left an animation pending")
			}
		})
	}
}

func TestValueBarCollapsedColumnSettles(t *testing.T) {
	width := ui.NewSignal[float32](60)
	var progress ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Width(width), s.Height(26), s.Shrink(0))
			progress = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{})
		})
	}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceLight))

	h.Advance(80 * time.Millisecond)
	width.Set(0)
	h.Frame()
	if progress.Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("collapsed column: progress=%v active=%v", progress.Peek(), tableFrameActive(h))
	}
	width.Set(60)
	h.Frame()
	if progress.Peek() != 1 || tableFrameActive(h) {
		t.Fatal("restoring the column replayed the entrance")
	}
}

func TestValueBarInitiallyOffscreenAndHiddenZeroIdleWork(t *testing.T) {
	for _, tc := range []string{"offscreen", "hidden-ancestor"} {
		t.Run(tc, func(t *testing.T) {
			h := testkit.New(t, func() {
				if tc == "offscreen" {
					ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
						ui.Box().Style(s.Height(600), s.Shrink(0))
						table.ValueBarCell(80, table.ValueBarOptions{
							Scale: func() float64 { return 100 }, Text: prop.Str("80.0"), Unit: prop.Str("h"), RowIndex: 2,
						})
					})
					return
				}
				ui.Column().Style(s.Size(s.Fill)).Hidden(true).Children(func() {
					table.ValueBarCell(80, table.ValueBarOptions{
						Scale: func() float64 { return 100 }, Text: prop.Str("80.0"), Unit: prop.Str("h"), RowIndex: 2,
					})
				})
			}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

			if tableFrameActive(h) || h.Timers() != 0 {
				t.Fatalf("%s scheduled idle work on mount: active=%v timers=%d", tc, tableFrameActive(h), h.Timers())
			}
			beforeFrames := h.Stats().Frames
			h.Advance(2 * time.Second)
			if h.Stats().Frames != beforeFrames || tableFrameActive(h) || h.Timers() != 0 {
				t.Fatalf("%s woke while invisible: frames=%d active=%v timers=%d",
					tc, h.Stats().Frames-beforeFrames, tableFrameActive(h), h.Timers())
			}
		})
	}
}

func callStackHasPaintDraw() bool {
	var pcs [32]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		fr, more := frames.Next()
		if strings.Contains(fr.Function, "(*engine).paint") || strings.Contains(fr.Function, "paintNode") {
			return true
		}
		if !more {
			break
		}
	}
	return false
}

func TestValueBarEntranceGetPeekAgreeAndNoDrawSyncPublish(t *testing.T) {
	for _, cause := range []string{"ancestor-disabled", "disable-animations"} {
		t.Run(cause, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			var progress ui.Reader[float32]
			var ctx *ui.Context
			cleanupCount := 0
			cleanupInDraw := false
			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
					host := ui.Box().Style(s.Size(60, 24))
					progress = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
						Duration: 400 * time.Millisecond,
					})
					ui.Text(func() string {
						return fmt.Sprintf("prog=%.2f", progress.Get())
					})
					ui.Show(func() bool { return progress.Get() < 1 }, func() {
						ui.OnCleanup(func() {
							cleanupCount++
							if callStackHasPaintDraw() {
								cleanupInDraw = true
							}
						})
						ui.Text("animating-branch")
					})
				})
			}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

			h.Advance(80 * time.Millisecond)
			if p := progress.Peek(); p <= 0 || p >= 1 {
				t.Fatalf("expected mid-flight progress, got %v", p)
			}
			if !h.HasText("animating-branch") {
				t.Fatal("expected animating branch mounted while progress < 1")
			}

			switch cause {
			case "ancestor-disabled":
				disabled.Set(true)
			case "disable-animations":
				ctx.DisableAnimations()
			}
			h.Frame()
			if h.FrameRequested() {
				h.Frame()
			}

			if cleanupInDraw {
				t.Fatalf("%s: Show branch OnCleanup ran synchronously inside Draw stack", cause)
			}
			if cleanupCount == 0 || h.HasText("animating-branch") {
				t.Fatalf("%s: Show branch did not settle (cleanupCount=%d texts=%v)", cause, cleanupCount, h.Texts())
			}
			if progress.Peek() != 1 || !h.HasText("prog=1.00") {
				t.Fatalf("%s: Get/Peek split after settle: peek=%v texts=%v", cause, progress.Peek(), h.Texts())
			}
			if tableFrameActive(h) || h.Timers() != 0 {
				t.Fatalf("%s: pending work after settle: active=%v timers=%d", cause, tableFrameActive(h), h.Timers())
			}
			beforeFrames := h.Stats().Frames
			h.Advance(time.Second)
			if h.Stats().Frames != beforeFrames {
				t.Fatalf("%s: scheduled %d frames after settle", cause, h.Stats().Frames-beforeFrames)
			}
		})
	}
}

func TestTableSkipEntranceForNewHosts(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"first"}, nil)
	var progress, static ui.Reader[float32]
	h := testkit.New(t, func() {
		table.Table(rows, func(id string) string { return id }, []ui.TableColumn{{Title: "Value"}}, func(_ string, _ int) {
			static = table.ValueBarEntranceProgress(ui.Box(), table.ValueBarEntranceOptions{Static: true})
			progress = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{RowIndex: 4})
		}, table.Options{SkipEntrance: true}).Style(s.Height(120))
	}, testkit.WithSize(320, 160))
	for _, id := range []string{"first", "second"} {
		if id == "second" {
			rows.Set([]string{id})
			h.Frame()
		}
		if static.Peek() != 1 || progress.Peek() != 1 || tableFrameActive(h) {
			t.Fatalf("%s host: static=%g progress=%g active=%v", id, static.Peek(), progress.Peek(), tableFrameActive(h))
		}
	}
}

func TestValueBarChainedDisabledStopsEntranceAndRatioUpdate(t *testing.T) {
	disabled := ui.NewSignal(false)
	value := ui.NewSignal(50.0)
	text := ui.NewSignal("50")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(200), s.Padding(8)).Children(func() {
			table.ValueBarCell(value, table.ValueBarOptions{
				Scale: func() float64 { return 100 },
				Text:  text.Get,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

	h.Advance(60 * time.Millisecond)
	if !tableFrameActive(h) {
		t.Fatal("expected initial entrance to animate")
	}

	disabled.Set(true)
	h.SettleFrames(2)
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("chained Disabled(true) did not halt entrance: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	before := h.Stats().Frames
	h.Advance(time.Second)
	if h.Stats().Frames != before {
		t.Fatalf("disabled cell scheduled %d idle frames", h.Stats().Frames-before)
	}

	disabled.Set(false)
	h.Frame()
	value.Set(90)
	text.Set("90")
	h.Frame()
	if !tableFrameActive(h) {
		t.Fatal("re-enabled value update did not animate")
	}
	h.Advance(48 * time.Millisecond)
	disabled.Set(true)
	h.SettleFrames(2)
	if tableFrameActive(h) || h.Timers() != 0 || !h.HasText("90") {
		t.Fatalf("mid-update chained Disabled(true) failed to settle: active=%v timers=%d texts=%v",
			tableFrameActive(h), h.Timers(), h.Texts())
	}
}
