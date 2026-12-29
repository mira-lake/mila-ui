package table_test

import (
	"fmt"
	"runtime"
	"slices"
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
			if tc.withTable {
				h.Frame()
			}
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

	h.Frame()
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

	h.Frame()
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
			h.SettleFrames(2)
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
			h.SettleFrames(2)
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
			h.SettleFrames(2)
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
			h.SettleFrames(2)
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

			h.Frame()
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

	// Re-enabling after mid-update disable must render the full target bar width,
	// matching a non-animated reference cell at the same value/scale.
	disabled.Set(false)
	h.Frame()
	h.Advance(time.Second)
	h.Frame()

	tok := theme.Resolve(theme.AppearanceLight, false)
	cellRect := ui.Rect{X: 8, Y: 8, W: 200, H: 26}
	gotPx := countTintedPixels(h, cellRect, tok.Surface.Canvas)

	ref := testkit.New(t, func() {
		ui.Box().Style(s.Width(200), s.Padding(8)).Children(func() {
			table.ValueBarCell(90.0, table.ValueBarOptions{
				Scale: func() float64 { return 100 },
				Text:  prop.Str("90"),
			})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	refPx := countTintedPixels(ref, cellRect, tok.Surface.Canvas)
	if refPx <= 0 || gotPx != refPx {
		t.Fatalf("re-enabled bar width mismatch: got=%d px, want reference=%d px", gotPx, refPx)
	}
}

func TestValueBarCountUpHandoffNoBlankFrame(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	bg := tok.Surface.Canvas
	keySig := ui.NewSignal("k1")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(160), s.Padding(8)).Children(func() {
			table.ValueBarCell(888.0, table.ValueBarOptions{
				Text:             prop.Str("888"),
				EntranceDuration: 100 * time.Millisecond,
				EntranceKey:      keySig.Get,
			})
		})
	}, testkit.WithSize(200, 60), testkit.WithMode(theme.AppearanceLight))

	ref := testkit.New(t, func() {
		ui.Box().Style(s.Width(160), s.Padding(8)).Children(func() {
			table.ValueBarCell(888.0, table.ValueBarOptions{
				Text: prop.Str("888"),
			})
		})
	}, testkit.WithSize(200, 60), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	countInk := func(tt *testkit.Harness) int {
		img := tt.Image()
		b := img.Bounds()
		n := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				px := img.RGBAAt(x, y)
				dr := int(px.R) - int(bg.R)
				dg := int(px.G) - int(bg.G)
				db := int(px.B) - int(bg.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if dr+dg+db > 20 {
					n++
				}
			}
		}
		return n
	}

	diffPixels := func(a, b *testkit.Harness) int {
		ia, ib := a.Image(), b.Image()
		bounds := ia.Bounds()
		diff := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if ia.RGBAAt(x, y) != ib.RGBAAt(x, y) {
					diff++
				}
			}
		}
		return diff
	}

	refInk := countInk(ref)
	if refInk == 0 {
		t.Fatal("reference 888 rendered zero ink pixels")
	}
	if px := countInk(h); px == 0 {
		t.Fatal("frame 0 rendered blank readout")
	}
	for step := 1; step <= 14; step++ {
		h.Advance(16 * time.Millisecond)
		if px := countInk(h); px == 0 {
			t.Fatalf("step %d rendered blank readout frame during count-up handoff", step)
		}
	}
	if d := diffPixels(h, ref); d != 0 {
		t.Fatalf("settled handoff differed from static reference by %d pixels (double-draw or stale overlay)", d)
	}

	// Trigger immediate replay right after handoff: frame 0 paints "0" while
	// native "888" must remain hidden (strictly fewer ink pixels than "888",
	// proving no ghosting of native text behind the overlay).
	keySig.Set("k2")
	h.Frame()
	replayStartInk := countInk(h)
	if replayStartInk == 0 {
		t.Fatal("replay frame 0 rendered blank readout")
	}
	if replayStartInk >= refInk {
		t.Fatalf("replay frame 0 ink=%d >= static 888 ink=%d (native text ghosted behind overlay)", replayStartInk, refInk)
	}
	for step := 1; step <= 14; step++ {
		h.Advance(16 * time.Millisecond)
		if px := countInk(h); px == 0 {
			t.Fatalf("replay step %d rendered blank readout frame during handoff", step)
		}
	}
	if d := diffPixels(h, ref); d != 0 {
		t.Fatalf("replay settled handoff differed from static reference by %d pixels", d)
	}
}

func TestValueBarHiddenScaleUpdateStaysIdle(t *testing.T) {
	hidden := ui.NewSignal(true)
	scale := ui.NewSignal(0.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
			table.ValueBarCell(20.0, table.ValueBarOptions{
				Scale:    scale.Get,
				Text:     prop.Str("val"),
				RowIndex: 5,
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	scale.Set(100)
	h.Frame()
	if h.Timers() != 0 || tableFrameActive(h) {
		t.Fatalf("hidden Scale 0->100 scheduled work: timers=%d active=%v", h.Timers(), tableFrameActive(h))
	}
	h.Advance(3 * time.Second)
	scale.Set(50)
	h.Frame()
	h.Advance(time.Second)
	scale.Set(25)
	h.Frame()
	beforeFrames := h.Stats().Frames
	h.Advance(time.Second)
	if h.Stats().Frames != beforeFrames || h.Timers() != 0 || tableFrameActive(h) {
		t.Fatalf("hidden Scale updates ran %d extra frames (timers=%d active=%v)",
			h.Stats().Frames-beforeFrames, h.Timers(), tableFrameActive(h))
	}

	// Revealing stays settled, then subsequent visible Scale change animates.
	hidden.Set(false)
	h.SettleFrames(2)
	if tableFrameActive(h) {
		t.Fatal("revealing hidden cell replayed obsolete motion")
	}
	scale.Set(80)
	h.Frame()
	if !tableFrameActive(h) {
		t.Fatal("visible Scale update after reveal did not animate")
	}
}

func TestValueBarLongUnitPreservesValueAndClipsBoundary(t *testing.T) {
	const longUnit = "very long unit suffix 1234567890123456789"
	for _, rtl := range []bool{false, true} {
		name := "LTR"
		if rtl {
			name = "RTL"
		}
		t.Run(name, func(t *testing.T) {
			tok := theme.Resolve(theme.AppearanceLight, false)
			bg := tok.Surface.Canvas
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(100), s.NoShrink(true)).Children(func() {
						table.ValueBarCell(123.0, table.ValueBarOptions{
							Text: prop.Str("123"),
							Unit: prop.Str(longUnit),
						})
					})
				})
			}, testkit.WithSize(340, 60), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			if rtl {
				h.SetDirection(ui.RightToLeft)
				h.Frame()
			}

			valInfo, ok := h.AccessNamed("123")
			if !ok || valInfo.Bounds.W <= 0 || valInfo.Bounds.H <= 0 {
				t.Fatalf("numeric value squeezed to empty bounds: ok=%v bounds=%+v", ok, valInfo.Bounds)
			}
			if _, ok := h.AccessNamed(longUnit); !ok {
				t.Fatalf("full accessible unit text lost: texts=%v", h.Texts())
			}

			// Verify zero ink leaks outside the 100-DIP cell box.
			img := h.Image()
			b := img.Bounds()
			leak := 0
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if !rtl && x <= 101 {
						continue
					}
					if rtl && x >= 239 {
						continue
					}
					px := img.RGBAAt(x, y)
					dr := int(px.R) - int(bg.R)
					dg := int(px.G) - int(bg.G)
					db := int(px.B) - int(bg.B)
					if dr < 0 {
						dr = -dr
					}
					if dg < 0 {
						dg = -dg
					}
					if db < 0 {
						db = -db
					}
					if dr+dg+db > 20 {
						leak++
					}
				}
			}
			if leak > 0 {
				t.Fatalf("%s long unit leaked %d ink pixels outside cell bounds", name, leak)
			}
		})
	}
}

func TestValueBarEntranceStaticWithEntranceKeySamplesOnDemand(t *testing.T) {
	keySig := ui.NewSignal("A")
	var progNil, progConst, progDyn ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			progNil = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(40, 20)), table.ValueBarEntranceOptions{
				Duration: time.Second,
				Static:   true,
			})
			progConst = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(40, 20)), table.ValueBarEntranceOptions{
				Duration:    time.Second,
				Static:      true,
				EntranceKey: func() string { return "const" },
			})
			progDyn = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(40, 20)), table.ValueBarEntranceOptions{
				Duration:    time.Second,
				Static:      true,
				EntranceKey: keySig.Get,
			})
		})
	}, testkit.WithSize(160, 120), testkit.WithMode(theme.AppearanceLight))

	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("static readers scheduled frames/timers: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	if progNil.Peek() != 0 || progConst.Peek() != 0 || progDyn.Peek() != 0 {
		t.Fatalf("initial static progress = [%v %v %v], want [0 0 0]", progNil.Peek(), progConst.Peek(), progDyn.Peek())
	}

	beforeFrames := h.Stats().Frames
	h.Advance(200 * time.Millisecond)
	if h.Stats().Frames != beforeFrames {
		t.Fatalf("static readers caused %d unsolicited frames", h.Stats().Frames-beforeFrames)
	}
	h.Frame()
	if p := progConst.Peek(); !(p > 0 && p < 1) {
		t.Fatalf("static const-key mid progress = %v, want in (0, 1)", p)
	}
	if p := progDyn.Peek(); !(p > 0 && p < 1) {
		t.Fatalf("static dyn-key mid progress = %v, want in (0, 1)", p)
	}

	h.Advance(time.Second)
	h.Frame()
	if progNil.Peek() != 1 || progConst.Peek() != 1 || progDyn.Peek() != 1 {
		t.Fatalf("settled static progress = [%v %v %v], want [1 1 1]", progNil.Peek(), progConst.Peek(), progDyn.Peek())
	}

	// Changing EntranceKey resets the static generation origin and advances on demand.
	keySig.Set("B")
	h.Frame()
	if progDyn.Peek() != 0 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("after key switch: prog=%v active=%v timers=%d", progDyn.Peek(), tableFrameActive(h), h.Timers())
	}
	h.Advance(200 * time.Millisecond)
	h.Frame()
	if p := progDyn.Peek(); !(p > 0 && p < 1) {
		t.Fatalf("after key switch mid progress = %v, want in (0, 1)", p)
	}
	h.Advance(time.Second)
	h.Frame()
	if progDyn.Peek() != 1 || tableFrameActive(h) {
		t.Fatalf("after key switch settled: prog=%v active=%v", progDyn.Peek(), tableFrameActive(h))
	}
}

func TestValueBarEntranceSameHostDistinctOptionsIndependent(t *testing.T) {
	t.Run("long-then-short-and-static", func(t *testing.T) {
		var rLong, rShort, rStatic, rSame ui.Reader[float32]
		h := testkit.New(t, func() {
			host := ui.Box().Style(s.Size(60, 24))
			rLong = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: time.Second,
				Stagger:  -1,
			})
			rSame = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: time.Second,
				Stagger:  -1,
			})
			rShort = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: 20 * time.Millisecond,
				Stagger:  -1,
			})
			rStatic = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: time.Second,
				RowIndex: 6,
				Static:   true,
			})
		}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

		h.Advance(100 * time.Millisecond)
		if rLong.Peek() != rSame.Peek() {
			t.Fatalf("equivalent options diverged: %v vs %v", rLong.Peek(), rSame.Peek())
		}
		if rShort.Peek() != 1 {
			t.Fatalf("20ms reader at 100ms = %v, want 1", rShort.Peek())
		}
		if !(rLong.Peek() > 0 && rLong.Peek() < 1) {
			t.Fatalf("1s reader at 100ms = %v, want in (0, 1)", rLong.Peek())
		}
		// RowIndex 6 with default 200ms stagger waits 1200ms before advancing.
		if rStatic.Peek() != 0 {
			t.Fatalf("RowIndex 6 static reader at 100ms = %v, want 0", rStatic.Peek())
		}
	})

	t.Run("static-then-animated-order-independent", func(t *testing.T) {
		var rStatic, rAnim ui.Reader[float32]
		h := testkit.New(t, func() {
			host := ui.Box().Style(s.Size(60, 24))
			rStatic = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: time.Second,
				RowIndex: 6,
				Static:   true,
			})
			rAnim = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: 20 * time.Millisecond,
				Stagger:  -1,
			})
		}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

		h.Advance(100 * time.Millisecond)
		if rAnim.Peek() != 1 || rStatic.Peek() != 0 {
			t.Fatalf("order-reversed readers: anim=%v (want 1) static=%v (want 0)", rAnim.Peek(), rStatic.Peek())
		}
	})
}

func TestValueBarEntranceBatchEnableAndKeyOrder(t *testing.T) {
	for _, keyFirst := range []bool{true, false} {
		name := "enable-then-key"
		if keyFirst {
			name = "key-then-enable"
		}
		t.Run(name, func(t *testing.T) {
			disabled := ui.NewSignal(true)
			key := ui.NewSignal("k1")
			var prog ui.Reader[float32]
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Box().Style(s.Size(40, 20)).OnClick(func() {
						if keyFirst {
							key.Set("k2")
							disabled.Set(false)
						} else {
							disabled.Set(false)
							key.Set("k2")
						}
					}).Label("trigger")
					ui.Column().Disabled(disabled).Children(func() {
						host := ui.Box().Style(s.Size(60, 24))
						prog = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
							EntranceKey: key.Get,
							Duration:    time.Second,
							Stagger:     -1,
						})
					})
				})
			}, testkit.WithSize(160, 100), testkit.WithMode(theme.AppearanceLight))

			if prog.Peek() != 1 {
				t.Fatalf("disabled initial progress = %v, want 1", prog.Peek())
			}
			h.ClickAt(h.MustAccessNamed("trigger").Bounds.Center())
			h.Advance(100 * time.Millisecond)
			if p := prog.Peek(); !(p > 0 && p < 1) {
				t.Fatalf("%s batched enable+key did not replay: progress=%v", name, p)
			}
		})
	}
}

func TestValueBarFormatValueNotCalledBeforeDraw(t *testing.T) {
	calls := 0
	hidden := ui.NewSignal(true)
	val := ui.NewSignal(42.0)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(200)).Hidden(hidden).Children(func() {
			table.ValueBarCell(val, table.ValueBarOptions{
				Scale: func() float64 { return 100 },
				Text:  prop.Str("42.0"),
				FormatValue: func(v float64) string {
					calls++
					return fmt.Sprintf("%.1f", v)
				},
			})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

	if calls != 0 {
		t.Fatalf("hidden animated cell called FormatValue %d times on mount, want 0", calls)
	}
	val.Set(84)
	h.Frame()
	if calls != 0 {
		t.Fatalf("hidden animated cell called FormatValue %d times on value update, want 0", calls)
	}
	hidden.Set(false)
	h.Frame()
	if calls == 0 {
		t.Fatal("revealed animated cell did not call FormatValue during entrance draw")
	}
}

func TestValueBarColumnWidthRescansAfterRemovingMaxScaleOrWidestUnscaled(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	bg := tok.Surface.Canvas

	t.Run("unique-max-scale-removed", func(t *testing.T) {
		type row struct {
			id    string
			val   float64
			scale float64
			text  string
		}
		rows := ui.NewSignalFunc([]row{
			{id: "a", val: 100000, scale: 100000, text: "100,000"},
			{id: "b", val: 5, scale: 10, text: "5"},
		}, slices.Equal)
		cols := []ui.TableColumn{{ID: "m", Title: "Metric", Width: 220}}
		var bCell ui.Element
		h := testkit.New(t, func() {
			table.Table(rows, func(r row) string { return r.id }, cols, func(r row, _ int) {
				el := table.ValueBarCell(r.val, table.ValueBarOptions{
					Scale: func() float64 { return r.scale },
					Text:  prop.Str(r.text),
				})
				if r.id == "b" {
					bCell = el
				}
			}, table.Options{}).Style(s.Size(s.Fill))
		}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		wideBarPx := countTintedPixels(h, bCell.LayoutBounds(), bg)
		// Remove the unique row carrying scale=100000 and add a smaller-scale row:
		// rescan must drop stale high-water so row b's bar lane widens.
		rows.Set([]row{
			{id: "b", val: 5, scale: 10, text: "5"},
			{id: "c", val: 8, scale: 10, text: "8"},
		})
		h.Frame()
		h.Frame()
		narrowBarPx := countTintedPixels(h, bCell.LayoutBounds(), bg)
		if !(narrowBarPx > wideBarPx) {
			t.Fatalf("readout column kept stale high-water after unique max-scale slot removed: bar px before=%d after=%d", wideBarPx, narrowBarPx)
		}
	})

	t.Run("same-scale-high-water-preserved", func(t *testing.T) {
		type row struct {
			id    string
			val   float64
			scale float64
			text  string
		}
		rows := ui.NewSignalFunc([]row{
			{id: "a", val: 100000, scale: 100000, text: "100,000"},
			{id: "b", val: 50000, scale: 100000, text: "50"},
		}, slices.Equal)
		cols := []ui.TableColumn{{ID: "m", Title: "Metric", Width: 220}}
		var bCell ui.Element
		h := testkit.New(t, func() {
			table.Table(rows, func(r row) string { return r.id }, cols, func(r row, _ int) {
				el := table.ValueBarCell(r.val, table.ValueBarOptions{
					Scale: func() float64 { return r.scale },
					Text:  prop.Str(r.text),
				})
				if r.id == "b" {
					bCell = el
				}
			}, table.Options{}).Style(s.Size(s.Fill))
		}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		wideBarPx := countTintedPixels(h, bCell.LayoutBounds(), bg)
		// Removing one row while another mounted row keeps scale=100000 must
		// preserve the column high-water width (bar width unchanged).
		rows.Set([]row{
			{id: "b", val: 50000, scale: 100000, text: "50"},
			{id: "c", val: 80000, scale: 100000, text: "80"},
		})
		h.Frame()
		afterBarPx := countTintedPixels(h, bCell.LayoutBounds(), bg)
		if afterBarPx != wideBarPx {
			t.Fatalf("same-scale high-water did not hold: bar px before=%d after=%d", wideBarPx, afterBarPx)
		}
	})

	t.Run("widest-unscaled-removed", func(t *testing.T) {
		type row struct {
			id   string
			val  float64
			text string
		}
		rows := ui.NewSignalFunc([]row{
			{id: "a", val: 100000000, text: "100,000,000"},
			{id: "b", val: 5, text: "5"},
		}, slices.Equal)
		cols := []ui.TableColumn{
			{ID: "m", Title: "M", Width: 220},
			{ID: "pad", Title: "Pad", Width: 80},
		}
		h := testkit.New(t, func() {
			table.Table(rows, func(r row) string { return r.id }, cols, func(r row, col int) {
				if col == 0 {
					table.ValueBarCell(r.val, table.ValueBarOptions{
						Text: prop.Str(r.text),
					})
				}
			}, table.Options{}).Style(s.Size(s.Fill))
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		fitWidth := func() float32 {
			hb := h.MustAccessByRole(ui.RoleColumnHeader, "M").Bounds
			edge := ui.Point{X: hb.X + hb.W - 1, Y: hb.Y + hb.H/2}
			h.ClickCount(edge, 2)
			return h.MustAccessByRole(ui.RoleColumnHeader, "M").Bounds.W
		}

		wideFitW := fitWidth()
		rows.Set([]row{
			{id: "b", val: 5, text: "5"},
			{id: "c", val: 8, text: "8"},
		})
		h.Frame()
		h.Frame()
		narrowFitW := fitWidth()
		if !(narrowFitW < wideFitW) {
			t.Fatalf("unscaled readout column kept stale width after widest slot removed: fit W before=%v after=%v", wideFitW, narrowFitW)
		}
	})
}

func TestTableMixedEntranceKeysRemount(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"a"}, nil)
	var progress [2]ui.Reader[float32]
	h := testkit.New(t, func() {
		table.Table(rows, func(r string) string { return r }, []ui.TableColumn{{Title: "A", Width: 120}, {Title: "B", Width: 120}}, func(_ string, col int) {
			progress[col] = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{EntranceKey: prop.Str([]string{"", "version"}[col]), Duration: 100 * time.Millisecond})
		}, table.Options{}).Style(s.Height(120))
	}, testkit.WithSize(320, 160))
	h.Advance(time.Second)
	rows.Set([]string{"b"})
	h.Frame()
	for i, p := range progress {
		if p.Peek() != 1 {
			t.Errorf("column %d replayed at %g", i, p.Peek())
		}
	}
}

func TestValueBarUnchangedRatioThenDisable(t *testing.T) {
	text := ui.NewSignal("50")
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		table.ValueBarCell(50, table.ValueBarOptions{Scale: func() float64 { return 100 }, Text: text.Get}).Disabled(disabled)
	}, testkit.WithSize(240, 80))
	h.Advance(4 * time.Second)
	text.Set("50.0")
	h.Frame()
	disabled.Set(true)
	h.SettleFrames(2)
	if tableFrameActive(h) {
		t.Fatal("unchanged ratio left work on disable")
	}
}

func TestTableEntranceAfterManyVirtualRows(t *testing.T) {
	rows := ui.NewSignalFunc([]int{0}, nil)
	var progress ui.Reader[float32]
	h := testkit.New(t, func() {
		table.Table(rows, strconv.Itoa, []ui.TableColumn{{Title: "Metric", Width: 120}}, func(row, _ int) {
			progress = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)), table.ValueBarEntranceOptions{
				EntranceKey: prop.Str(strconv.Itoa(row)), Duration: time.Second,
			})
		}, table.Options{}).Style(s.Height(120))
	}, testkit.WithSize(320, 160))
	h.Advance(2 * time.Second)
	for row := 1; row <= 100; row++ {
		rows.Set([]int{row})
		h.Frame()
	}
	rows.Set([]int{0})
	h.Frame()
	if progress.Peek() != 1 {
		t.Fatalf("first row replayed at %g", progress.Peek())
	}
}

func TestValueBarRecoversFromUnknownReadout(t *testing.T) {
	unknown := ui.NewSignal(false)
	var cell ui.Element
	h := testkit.New(t, func() {
		table.Table([]string{"a", "b"}, func(id string) string { return id }, []ui.TableColumn{{ID: "m", Title: "Metric", Width: 142}}, func(id string, _ int) {
			el := table.ValueBarCell(5.0, table.ValueBarOptions{Scale: func() float64 { return 10 }, Unknown: func() bool { return id == "b" && unknown.Get() }, UnknownText: prop.Str("Awaiting measurement")})
			if id == "a" {
				cell = el
			}
		}, table.Options{}).Style(s.Size(s.Fill))
	}, testkit.WithSize(160, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	pixels := func() int {
		return countTintedPixels(h, cell.LayoutBounds(), theme.Resolve(theme.AppearanceLight, false).Surface.Canvas)
	}
	before := pixels()
	unknown.Set(true)
	h.Frame()
	unknown.Set(false)
	h.Frame()
	h.Frame()
	if after := pixels(); before == 0 || before != after {
		t.Fatalf("bar pixels %d -> %d", before, after)
	}
}
