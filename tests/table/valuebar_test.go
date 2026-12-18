package table_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueBarScaleFiltersUnknownAndNonpositive(t *testing.T) {
	vals := []struct {
		v  float64
		ok bool
	}{
		{math.NaN(), true},
		{math.Inf(1), true},
		{math.Inf(-1), true},
		{-12, true},
		{0, true},
		{999, false},
		{42.5, true},
		{18.2, true},
	}
	got := table.ValueBarScale(len(vals), func(i int) (float64, bool) { return vals[i].v, vals[i].ok })
	if got != 42.5 {
		t.Fatalf("ValueBarScale = %v, want 42.5", got)
	}
	if z := table.ValueBarScale(0, func(int) (float64, bool) { return 10, true }); z != 0 {
		t.Fatalf("empty scale = %v, want 0", z)
	}
	if z := table.ValueBarScale(3, nil); z != 0 {
		t.Fatalf("nil callback scale = %v, want 0", z)
	}
	if z := table.ValueBarScale(2, func(int) (float64, bool) { return 0, true }); z != 0 {
		t.Fatalf("zero-only scale = %v, want 0", z)
	}
}

type barTestRow struct {
	id    string
	name  string
	value float64
	known bool
}

func pixelRGBDiff(a, b color.RGBA) int {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr + dg + db
}

func cloneRectPixels(img *image.RGBA, rect ui.Rect) []color.RGBA {
	b := img.Bounds()
	x0 := max(b.Min.X, int(math.Floor(float64(rect.X))))
	y0 := max(b.Min.Y, int(math.Floor(float64(rect.Y))))
	x1 := min(b.Max.X, int(math.Ceil(float64(rect.X+rect.W))))
	y1 := min(b.Max.Y, int(math.Ceil(float64(rect.Y+rect.H))))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]color.RGBA, 0, (x1-x0)*(y1-y0))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			out = append(out, img.RGBAAt(x, y))
		}
	}
	return out
}

func countTintedPixels(h *testkit.Harness, rect ui.Rect, bg s.Color) int {
	img := h.Image()
	b := img.Bounds()
	x0 := max(b.Min.X, int(math.Floor(float64(rect.X)))+1)
	x1 := min(b.Max.X, int(math.Ceil(float64(rect.X+rect.W)))-1)
	// Sample a clean horizontal band near the top of the bar (above glyph centers)
	// so text ink never gets miscounted as bar fill.
	y := min(b.Max.Y-1, max(b.Min.Y, int(math.Floor(float64(rect.Y)))+3))
	base := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
	count := 0
	for x := x0; x < x1; x++ {
		c := img.RGBAAt(x, y)
		if pixelRGBDiff(c, base) >= 8 {
			count++
		}
	}
	return count
}

func mustAccessBounds(t *testing.T, h *testkit.Harness, name string) ui.Rect {
	t.Helper()
	info, ok := h.AccessNamed(name)
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("missing or empty accessible bounds for %q: ok=%v bounds=%+v", name, ok, info.Bounds)
	}
	return info.Bounds
}

func TestValueBarCellEntranceMotionSettlesAndRespectsReduceMotion(t *testing.T) {
	rows := ui.NewSignalFunc([]barTestRow{
		{"top", "Top Model", 100, true},
		{"mid", "Mid Model", 50, true},
		{"tiny", "Tiny Model", 0.3, true},
		{"zero", "Zero Model", 0, true},
		{"unk", "Unknown Model", math.NaN(), false},
	}, nil)
	columns := []ui.TableColumn{
		{ID: "name", Title: "Model", Width: 180, Sortable: true},
		{ID: "val", Title: "Hours", Width: 200, Align: s.End, Sortable: true},
	}
	reduced := ui.NewSignal(false)
	entranceKey := ui.NewSignal("v1")

	h := testkit.New(t, func() {
		scale := ui.NewMemo(func() float64 {
			rs := rows.Get()
			return table.ValueBarScale(len(rs), func(i int) (float64, bool) { return rs[i].value, rs[i].known })
		})
		rowIndex := func(id string) int {
			for i, item := range rows.Peek() {
				if item.id == id {
					return i
				}
			}
			return 0
		}
		rowByID := func(id string, fallback barTestRow) barTestRow {
			for _, item := range rows.Get() {
				if item.id == id {
					return item
				}
			}
			return fallback
		}
		theme.WithReducedMotion(reduced, func() {
			table.Table(rows, func(r barTestRow) string { return r.id }, columns, func(r barTestRow, col int) {
				if columns[col].ID == "name" {
					ui.Text(r.name).Style(s.SingleLine(true))
					return
				}
				id := r.id
				idx := rowIndex(id)
				table.ValueBarCell(func() float64 { return rowByID(id, r).value }, table.ValueBarOptions{
					Scale:       scale.Get,
					Text:        func() string { return fmt.Sprintf("%.1f", rowByID(id, r).value) },
					Unit:        prop.Str("h"),
					Unknown:     func() bool { return !rowByID(id, r).known },
					Tone:        table.ValueBarAccent,
					RowIndex:    idx,
					EntranceKey: entranceKey.Get,
				}).Label("bar-" + r.id)
			}, table.Options{Label: prop.Str("Usage")}).Style(s.Height(280))
		}).Style(s.Width(s.Fill))
	}, testkit.WithSize(440, 320), testkit.WithMode(theme.AppearanceLight))

	for _, label := range []string{"Top Model", "Mid Model", "Tiny Model", "Zero Model", "Unknown Model", "—"} {
		if !h.HasText(label) {
			t.Fatalf("missing initial row text %q on first frame", label)
		}
	}
	if _, ok := h.AccessNamed("100.0"); !ok {
		t.Fatal("expected exact target readout 100.0 in accessibility tree on frame 0")
	}
	canvas := h.Tokens().Peek().Surface.Canvas
	topBounds := mustAccessBounds(t, h, "bar-top")
	frame0Top := countTintedPixels(h, topBounds, canvas)
	frame0TopPixels := cloneRectPixels(h.Image(), topBounds)

	unitBefore, ok := h.Find("h")
	if !ok {
		t.Fatal("missing trailing unit text")
	}
	// Step one frame past initial mount so inView settles, then verify steady entrance frames are pure paint.
	h.Frame()
	h.AssertBudget("valuebar-steady-entrance", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(184 * time.Millisecond)
	})
	midwayTop := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	unitDuring, ok := h.Find("h")
	if !ok || unitDuring != unitBefore {
		t.Fatalf("trailing unit layout shifted during entrance animation: before=%+v during=%+v", unitBefore, unitDuring)
	}
	if !tableFrameActive(h) {
		t.Fatal("entrance finished too early at 200ms; expected slower smooth count-up")
	}

	h.Advance(3200 * time.Millisecond)
	for _, label := range []string{"100.0", "50.0", "0.3", "0.0", "—"} {
		if !h.HasText(label) {
			t.Fatalf("missing settled readout %q after entrance", label)
		}
	}
	settledTop := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	settledMid := countTintedPixels(h, mustAccessBounds(t, h, "bar-mid"), canvas)
	settledTiny := countTintedPixels(h, mustAccessBounds(t, h, "bar-tiny"), canvas)
	settledZero := countTintedPixels(h, mustAccessBounds(t, h, "bar-zero"), canvas)
	settledUnk := countTintedPixels(h, mustAccessBounds(t, h, "bar-unk"), canvas)
	settledTopPixels := cloneRectPixels(h.Image(), mustAccessBounds(t, h, "bar-top"))

	if slices.Equal(frame0TopPixels, settledTopPixels) {
		t.Fatal("frame 0 top cell rendered identically to settled cell; expected visual entrance")
	}
	if !(frame0Top < midwayTop && midwayTop < settledTop && settledTop > 120) {
		t.Fatalf("expected smooth bar entrance growth 0 -> midway -> full: frame0=%d midway=%d settled=%d", frame0Top, midwayTop, settledTop)
	}
	if !(settledMid > 50 && settledMid < settledTop-40) {
		t.Fatalf("expected 50%% bar strictly shorter than 100%% bar: mid=%d top=%d", settledMid, settledTop)
	}
	if settledTiny < 2 {
		t.Fatalf("expected tiny positive value to retain visible sliver, got %d tinted px", settledTiny)
	}
	if settledUnk != 0 {
		t.Fatalf("unknown value must draw zero bar pixels, got %d", settledUnk)
	}
	if settledZero > 4 {
		t.Fatalf("zero value must not invent a wide bar, got %d tinted px", settledZero)
	}

	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("settled bar table still active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	framesBeforeIdle := h.Stats().Frames
	h.Advance(600 * time.Millisecond)
	if h.Stats().Frames != framesBeforeIdle {
		t.Fatalf("settled bar table continued running frames: before=%d after=%d", framesBeforeIdle, h.Stats().Frames)
	}

	// Reordering keyed rows must NOT replay bar entrance or number count-up from 0.
	rev := slices.Clone(rows.Peek())
	slices.Reverse(rev)
	rows.Set(rev)
	h.Frame()
	afterSortTop := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	if afterSortTop < settledTop-4 {
		t.Fatalf("reordering replayed entrance animation: before=%d afterSort=%d", settledTop, afterSortTop)
	}

	// Changing EntranceKey replays entrance cleanly (even when top row now has stagger delay).
	entranceKey.Set("v2")
	h.Frame()
	replayedFrame0 := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	if replayedFrame0 != 0 {
		t.Fatalf("changing EntranceKey did not restart bar from 0: frame0=%d settled=%d", replayedFrame0, settledTop)
	}
	h.Advance(1000 * time.Millisecond)
	replayedMidway := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	if !(replayedMidway > 0 && replayedMidway < settledTop) {
		t.Fatalf("replayed entrance did not wake after stagger delay: midway=%d settled=%d", replayedMidway, settledTop)
	}

	// Turning ReduceMotion on mid-animation snaps immediately to target bar & exact readout.
	reduced.Set(true)
	h.Frame()
	snapped := countTintedPixels(h, mustAccessBounds(t, h, "bar-top"), canvas)
	if snapped < settledTop-4 || tableFrameActive(h) {
		t.Fatalf("enabling ReduceMotion mid-animation did not snap to target: got=%d want~%d active=%v", snapped, settledTop, tableFrameActive(h))
	}
}

func TestValueBarVirtualizedScrollAndHiddenSemantics(t *testing.T) {
	const n = 1000
	rows := make([]barTestRow, n)
	for i := range n {
		rows[i] = barTestRow{
			id:    fmt.Sprintf("row-%04d", i),
			name:  fmt.Sprintf("Model %04d", i),
			value: float64(n - i),
			known: true,
		}
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Model", Width: 140},
		{ID: "val", Title: "Hours", Width: 180, Align: s.End},
		{ID: "cost", Title: "Cost", Width: 90, Align: s.End},
	}
	hidden := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var tbl *ui.TableElement[barTestRow, string]

	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			scale := float64(n)
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				tbl = table.Table(rows, func(r barTestRow) string { return r.id }, columns, func(r barTestRow, col int) {
					rowIdx := n - int(r.value)
					switch columns[col].ID {
					case "name":
						ui.Text(r.name).Style(s.SingleLine(true))
					case "val":
						table.ValueBarCell(r.value, table.ValueBarOptions{
							Scale:       func() float64 { return scale },
							Text:        prop.Str(fmt.Sprintf("%.1f", r.value)),
							Unit:        prop.Str("h"),
							Tone:        table.ValueBarAccent,
							RowIndex:    rowIdx,
							EntranceKey: prop.Str("v1"),
						}).Label("vbar-" + r.id)
					case "cost":
						cell := ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Align(s.Center), s.Justify(s.End)).Label("vcost-" + r.id)
						p := table.ValueBarEntranceProgress(cell, table.ValueBarEntranceOptions{
							RowIndex:    rowIdx,
							EntranceKey: prop.Str("v1"),
						})
						cell.Children(func() {
							exact := fmt.Sprintf("$%.2f", r.value)
							ui.Text(func() string {
								cur := p.Get()
								if cur < 1 {
									return fmt.Sprintf("$%.2f", r.value*float64(cur))
								}
								return exact
							}).Style(s.FontFeatures("tnum"), s.SingleLine(true)).Label(exact)
						})
					}
				}, table.Options{Label: prop.Str("Virtualized")}).Style(s.Height(240))
			})
		})
	}, testkit.WithSize(460, 280), testkit.WithMode(theme.AppearanceLight))

	canvas := h.Tokens().Peek().Surface.Canvas
	h.Advance(4000 * time.Millisecond)
	row0BarBounds := mustAccessBounds(t, h, "vbar-row-0000")
	row0CostBounds := mustAccessBounds(t, h, "vcost-row-0000")
	settledRow0Px := countTintedPixels(h, row0BarBounds, canvas)
	settledRow0BarImg := cloneRectPixels(h.Image(), row0BarBounds)
	settledRow0CostImg := cloneRectPixels(h.Image(), row0CostBounds)
	if settledRow0Px < 100 {
		t.Fatalf("row 0 settled bar too short: %d px", settledRow0Px)
	}

	tbl.Rows.ScrollTo(500, s.Start)
	h.Frame()
	row500Px := countTintedPixels(h, mustAccessBounds(t, h, "vbar-row-0500"), canvas)
	if row500Px < 40 || tableFrameActive(h) {
		t.Fatalf("row 500 replayed instead of showing settled value after table entrance: px=%d active=%v", row500Px, tableFrameActive(h))
	}
	tbl.Rows.ScrollTo(0, s.Start)
	h.Frame()
	returnedRow0BarImg := cloneRectPixels(h.Image(), mustAccessBounds(t, h, "vbar-row-0000"))
	returnedRow0CostImg := cloneRectPixels(h.Image(), mustAccessBounds(t, h, "vcost-row-0000"))
	if !slices.Equal(settledRow0BarImg, returnedRow0BarImg) {
		t.Fatal("returning to row 0 changed rendered bar/value pixels (replayed entrance)")
	}
	if !slices.Equal(settledRow0CostImg, returnedRow0CostImg) {
		t.Fatal("returning to row 0 changed rendered cost pixels (replayed entrance)")
	}
	if tableFrameActive(h) {
		t.Fatal("returning to settled row 0 unexpectedly scheduled animation frames")
	}

	// Unmounting and remounting starts a fresh entrance; inside Hidden(true) the table
	// stays mounted so elapsed entrance time advances while hidden.
	mounted.Set(false)
	h.Frame()
	mounted.Set(true)
	hidden.Set(true)
	h.Frame()
	h.Advance(4000 * time.Millisecond)
	hidden.Set(false)
	h.Frame()
	// Allow one layout pass for virtualized row-height calibration after unhiding.
	if h.FrameRequested() && !h.Animating() && h.Timers() == 0 {
		h.Frame()
	}
	if px := countTintedPixels(h, mustAccessBounds(t, h, "vbar-row-0000"), canvas); px < settledRow0Px-4 || tableFrameActive(h) {
		t.Fatalf("table inside Hidden(true) did not settle after elapsed entrance time: px=%d want~%d active=%v", px, settledRow0Px, tableFrameActive(h))
	}
}

func TestValueBarMidEntranceUpdateAndStateTransitions(t *testing.T) {
	rowVals := make([]*ui.Signal[float64], 6)
	rowKnown := make([]*ui.Signal[bool], 6)
	ids := []string{"r0", "r1", "r2", "r3", "r4", "r5"}
	for i := range 6 {
		rowVals[i] = ui.NewSignal(100.)
		rowKnown[i] = ui.NewSignal(true)
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Row", Width: 100},
		{ID: "val", Title: "Hours", Width: 240, Align: s.End},
	}
	scaleOverride := ui.NewSignal(100.)
	var r5Formatted []string

	h := testkit.New(t, func() {
		table.Table([]int{0, 1, 2, 3, 4, 5}, func(i int) string { return ids[i] }, columns, func(row, col int) {
			if col == 0 {
				ui.Text(fmt.Sprintf("Row %d", row)).Style(s.SingleLine(true))
				return
			}
			var formatFn func(float64) string
			if row == 5 {
				formatFn = func(v float64) string {
					out := fmt.Sprintf("%.1f", v)
					r5Formatted = append(r5Formatted, out)
					return out
				}
			}
			table.ValueBarCell(rowVals[row], table.ValueBarOptions{
				Scale:       scaleOverride.Get,
				Text:        func() string { return fmt.Sprintf("%.1f", rowVals[row].Get()) },
				FormatValue: formatFn,
				Unit:        prop.Str("h"),
				Unknown:     func() bool { return !rowKnown[row].Get() },
				Tone:        table.ValueBarAccent,
				RowIndex:    row,
				EntranceKey: prop.Str("v1"),
			}).Label("cell-" + ids[row])
		}, table.Options{Label: prop.Str("Sync")}).Style(s.Height(320))
	}, testkit.WithSize(380, 360), testkit.WithMode(theme.AppearanceLight))

	canvas := h.Tokens().Peek().Surface.Canvas

	h.Advance(400 * time.Millisecond)
	rowVals[5].Set(80)
	r5Formatted = nil
	h.Frame()
	h.Advance(300 * time.Millisecond)
	if px := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas); px != 0 {
		t.Fatalf("row 5 bar drew %d px before its 1000ms stagger delay elapsed after mid-entrance data update", px)
	}
	for _, formatted := range r5Formatted {
		if formatted != "0.0" {
			t.Fatalf("row 5 readout advanced to %q before its 1000ms stagger delay elapsed", formatted)
		}
	}

	h.Advance(3200 * time.Millisecond)
	if !h.HasText("80.0") {
		t.Fatalf("row 5 did not settle to updated value 80.0: texts=%v", h.Texts())
	}
	settledR5 := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas)
	if settledR5 < 120 {
		t.Fatalf("row 5 settled bar too short: %d px", settledR5)
	}

	// Steady ratio update must remain pure paint (Made==0, Measured==0).
	rowVals[5].Set(40)
	h.Frame()
	h.AssertBudget("valuebar-steady-ratio-update", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(100 * time.Millisecond)
	})
	h.Advance(300 * time.Millisecond)

	// Transition settled positive -> measured zero: positive bar clears immediately.
	rowVals[5].Set(0)
	h.Frame()
	if zeroPx := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas); zeroPx > 4 {
		t.Fatalf("positive -> zero transition left stale positive bar (%d px)", zeroPx)
	}

	// Restore positive, then transition -> unknown: zero pixels immediately.
	rowVals[5].Set(80)
	h.Advance(400 * time.Millisecond)
	rowKnown[5].Set(false)
	h.Frame()
	if unkPx := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas); unkPx != 0 {
		t.Fatalf("positive -> unknown transition left %d tinted px", unkPx)
	}

	// Restore positive, then transition -> invalid scale (0 and NaN): zero bar pixels immediately while keeping text.
	rowKnown[5].Set(true)
	rowVals[5].Set(80)
	h.Advance(400 * time.Millisecond)
	scaleOverride.Set(0)
	h.Frame()
	if zeroScalePx := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas); zeroScalePx != 0 || !h.HasText("80.0") {
		t.Fatalf("invalid scale 0 failed: px=%d has80=%v", zeroScalePx, h.HasText("80.0"))
	}
	scaleOverride.Set(math.NaN())
	h.Frame()
	if nanScalePx := countTintedPixels(h, mustAccessBounds(t, h, "cell-r5"), canvas); nanScalePx != 0 || !h.HasText("80.0") {
		t.Fatalf("invalid scale NaN failed: px=%d has80=%v", nanScalePx, h.HasText("80.0"))
	}
}

func TestValueBarFormatValueAndAmbiguousTemplates(t *testing.T) {
	renderCellPixels := func(t *testing.T, val float64, opts table.ValueBarOptions, reduced bool, advance time.Duration) []color.RGBA {
		t.Helper()
		h := testkit.New(t, func() {
			table.ValueBarCell(val, opts).Label("sample")
		}, testkit.WithSize(260, 48), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
		if advance > 0 {
			h.Advance(advance)
		}
		return cloneRectPixels(h.Image(), mustAccessBounds(t, h, "sample"))
	}

	staticRef := func(t *testing.T, text string) []color.RGBA {
		t.Helper()
		return renderCellPixels(t, 1, table.ValueBarOptions{
			Text: prop.Str(text),
		}, true, 0)
	}

	verbatimCases := []struct {
		name  string
		value float64
		text  string
	}{
		{"rescaled-percent", 0.123, "12.3%"},
		{"european-comma", 12.3, "12,3 h"},
		{"zero-padded", 12.3, "0012.3"},
		{"excessive-decimals", 1.0, "1.000000000000"},
		{"scientific", 1.2e5, "1.2e5"},
		{"multiple-spans", 12, "12 of 30"},
		{"short-group", 123456, "1,23,456"},
		{"long-first-group", 1234567, "1234,567"},
		{"group-leading-zero", 1234, "01,234"},
		{"group-in-fraction", 12.3456, "12.3,456"},
		{"outside-rounding-tolerance", 12.351, "12.3"},
	}
	for _, tc := range verbatimCases {
		t.Run("verbatim/"+tc.name, func(t *testing.T) {
			want := staticRef(t, tc.text)
			gotFrame0 := renderCellPixels(t, tc.value, table.ValueBarOptions{
				Text: prop.Str(tc.text), EntranceKey: prop.Str("k1"),
			}, false, 0)
			if !slices.Equal(gotFrame0, want) {
				t.Fatalf("%s (%q) did not render verbatim on frame 0", tc.name, tc.text)
			}
			gotMid := renderCellPixels(t, tc.value, table.ValueBarOptions{
				Text: prop.Str(tc.text), EntranceKey: prop.Str("k1"),
			}, false, 500*time.Millisecond)
			if !slices.Equal(gotMid, want) {
				t.Fatalf("%s (%q) altered text during entrance", tc.name, tc.text)
			}
		})
	}

	animatedCases := []struct {
		name       string
		value      float64
		text       string
		wantFrame0 string
	}{
		{"cny", 1234.50, "¥1,234.50 元", "¥0.00 元"},
		{"zh-wrap", 12.3, "约 12.3 小时", "约 0.0 小时"},
		{"multiple-groups", 1234567.89, "$1,234,567.89", "$0.00"},
		{"inside-rounding-tolerance", 12.349, "12.3", "0.0"},
	}
	for _, tc := range animatedCases {
		t.Run("animated/"+tc.name, func(t *testing.T) {
			gotFrame0 := renderCellPixels(t, tc.value, table.ValueBarOptions{
				Text: prop.Str(tc.text), EntranceKey: prop.Str("k1"),
			}, false, 0)
			if !slices.Equal(gotFrame0, staticRef(t, tc.wantFrame0)) {
				t.Fatalf("%s did not render %q on frame 0", tc.name, tc.wantFrame0)
			}
			gotSettled := renderCellPixels(t, tc.value, table.ValueBarOptions{
				Text: prop.Str(tc.text), EntranceKey: prop.Str("k1"),
			}, false, 2500*time.Millisecond)
			if !slices.Equal(gotSettled, staticRef(t, tc.text)) {
				t.Fatalf("%s did not settle to %q", tc.name, tc.text)
			}
		})
	}

	t.Run("animated/multiple-groups-midway", func(t *testing.T) {
		val := 1_234_567.89
		opts := table.ValueBarOptions{Text: prop.Str("$1,234,567.89 USD")}
		got := renderCellPixels(t, val, opts, false, time.Second)

		var current float64
		opts.FormatValue = func(v float64) string {
			current = v
			return ""
		}
		renderCellPixels(t, val, opts, false, time.Second)
		if current < 1_000_000 || current >= val {
			t.Fatalf("expected a seven-digit intermediate value, got %v", current)
		}
		digits := fmt.Sprintf("%.2f", current)
		want := "$" + digits[:1] + "," + digits[1:4] + "," + digits[4:] + " USD"
		if !slices.Equal(got, staticRef(t, want)) {
			t.Fatalf("intermediate readout did not render %q", want)
		}
	})

	var seen []string
	opts := table.ValueBarOptions{
		Text:        prop.Str("12.3%"),
		EntranceKey: prop.Str("k1"),
		FormatValue: func(v float64) string {
			out := fmt.Sprintf("%.1f%%", v*100)
			seen = append(seen, out)
			return out
		},
	}
	gotFrame0 := renderCellPixels(t, 0.123, opts, false, 0)
	if !slices.Equal(gotFrame0, staticRef(t, "0.0%")) {
		t.Fatal("FormatValue percentage did not render 0.0% on frame 0")
	}
	seen = nil
	gotSettled := renderCellPixels(t, 0.123, opts, false, 2500*time.Millisecond)
	if !slices.Equal(gotSettled, staticRef(t, "12.3%")) {
		t.Fatal("FormatValue percentage did not settle to 12.3%")
	}
	if len(seen) < 2 || seen[0] != "0.0%" {
		t.Fatalf("expected FormatValue to produce intermediate frames starting at 0.0%%, got %v", seen)
	}
}

func TestValueBarAccessibilityAndHighContrastFrame0(t *testing.T) {
	columns := []ui.TableColumn{
		{ID: "name", Title: "Model", Width: 140},
		{ID: "hours", Title: "Hours", Width: 180, Align: s.End},
	}

	h := testkit.New(t, func() {
		table.Table([]string{"alpha"}, func(id string) string { return id }, columns, func(_ string, col int) {
			if col == 0 {
				ui.Text("Model Alpha 4").Style(s.SingleLine(true))
				return
			}
			table.ValueBarCell(142.6, table.ValueBarOptions{
				Scale: func() float64 { return 142.6 }, Text: prop.Str("142.6"), Unit: prop.Str("h"),
				Tone: table.ValueBarAccent, RowIndex: 0, EntranceKey: prop.Str("hc"),
			})
		}, table.Options{Label: prop.Str("Usage")}).Style(s.Height(120))
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithHighContrast(true))

	if _, ok := h.AccessNamed("142.6"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact target reading 142.6")
	}
	if _, ok := h.AccessNamed("0.0"); ok {
		t.Fatal("frame 0 accessibility tree leaked animated 0.0 reading")
	}
	if rowInfo, ok := h.AccessByRole(ui.RoleRow, "Model Alpha 4 142.6 h"); !ok {
		t.Fatalf("frame 0 row accessible name missing exact 142.6 h: ok=%v info=%+v", ok, rowInfo)
	}

	unitRect, ok := h.Find("h")
	if !ok {
		t.Fatal("missing unit rect")
	}
	darkestChannel := func(r ui.Rect) uint8 {
		img := h.Image()
		best := uint8(255)
		for y := int(r.Y); y < int(math.Ceil(float64(r.Y+r.H))); y++ {
			for x := int(r.X); x < int(math.Ceil(float64(r.X+r.W))); x++ {
				px := img.RGBAAt(x, y)
				if px.R < best {
					best = px.R
				}
			}
		}
		return best
	}
	rowBounds := mustAccessBounds(t, h, "Model Alpha 4 142.6 h")
	frame0Cell := cloneRectPixels(h.Image(), rowBounds)
	frame0Darkest := darkestChannel(unitRect)
	h.Advance(2500 * time.Millisecond)
	settledCell := cloneRectPixels(h.Image(), rowBounds)
	settledDarkest := darkestChannel(unitRect)
	if slices.Equal(frame0Cell, settledCell) {
		t.Fatal("frame 0 cell painted identically to settled cell; expected visual count-up + bar sweep")
	}
	if int(frame0Darkest)-int(settledDarkest) > 8 {
		t.Fatalf("High Contrast readout was dimmed by opacity fade on frame 0: frame0Darkest=%d settledDarkest=%d", frame0Darkest, settledDarkest)
	}
}

func TestValueBarTinyPositiveAndUnderflowSliver(t *testing.T) {
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Dynamic(func() s.Attr {
			return s.Background(tok.Get().Surface.Canvas)
		})).Children(func() {
			table.ValueBarCell(1e-9, table.ValueBarOptions{
				Scale: func() float64 { return 1 }, Text: prop.Str("0.000000001"),
				Tone: table.ValueBarAccent, EntranceKey: prop.Str("sliver"),
			}).Label("tiny-1e-9")
			table.ValueBarCell(1e-300, table.ValueBarOptions{
				Scale: func() float64 { return 1e300 }, Text: prop.Str("<0.001"),
				Tone: table.ValueBarAccent, EntranceKey: prop.Str("sliver"),
			}).Label("underflow")
		})
	}, testkit.WithSize(300, 120), testkit.WithMode(theme.AppearanceLight))

	canvas := h.Tokens().Peek().Surface.Canvas
	if px := countTintedPixels(h, mustAccessBounds(t, h, "tiny-1e-9"), canvas); px != 0 {
		t.Fatalf("tiny-1e-9 drew %d px on frame 0, want 0", px)
	}
	if px := countTintedPixels(h, mustAccessBounds(t, h, "underflow"), canvas); px != 0 {
		t.Fatalf("underflow drew %d px on frame 0, want 0", px)
	}

	h.Advance(2500 * time.Millisecond)
	if px := countTintedPixels(h, mustAccessBounds(t, h, "tiny-1e-9"), canvas); px < 2 {
		t.Fatalf("settled tiny-1e-9 drew only %d tinted px, want >= 2", px)
	}
	if px := countTintedPixels(h, mustAccessBounds(t, h, "underflow"), canvas); px < 2 {
		t.Fatalf("settled underflow positive value drew only %d tinted px, want >= 2", px)
	}
}

func TestValueBarExtremeStaggerDoesNotPanic(t *testing.T) {
	h := testkit.New(t, func() {
		table.ValueBarCell(42, table.ValueBarOptions{
			Scale:            func() float64 { return 100 },
			Text:             prop.Str("42.0"),
			RowIndex:         2,
			EntranceDuration: time.Duration(math.MaxInt64),
			EntranceStagger:  time.Duration(math.MaxInt64),
		}).Label("extreme")
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))
	h.Advance(50 * time.Millisecond)
	if _, ok := h.AccessNamed("extreme"); !ok {
		t.Fatal("cell with extreme stagger failed to build")
	}
}

func TestValueBarCellThreeThemesZeroVsUnknownAndAnchors(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).Children(func() {
					table.ValueBarCell(80, table.ValueBarOptions{
						Scale: func() float64 { return 100 }, Text: prop.Str("80.0"), Unit: prop.Str("h"),
						Tone: table.ValueBarAccent, Anchor: table.ValueBarEnd,
					}).Label("pos-end")
					table.ValueBarCell(80, table.ValueBarOptions{
						Scale: func() float64 { return 100 }, Text: prop.Str("80.0"), Unit: prop.Str("h"),
						Tone: table.ValueBarNeutral, Anchor: table.ValueBarStart,
					}).Label("pos-start")
					table.ValueBarCell(0, table.ValueBarOptions{
						Scale: func() float64 { return 100 }, Text: prop.Str("0.0"), Unit: prop.Str("h"),
						Tone: table.ValueBarAccent,
					}).Label("zero")
					table.ValueBarCell(math.NaN(), table.ValueBarOptions{
						Scale: func() float64 { return 100 }, Unknown: prop.True, UnknownText: prop.Str("N/A"),
						Tone: table.ValueBarAccent,
					}).Label("unk")
				})
			}, testkit.WithSize(300, 200), testkit.WithMode(tc.mode), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			if !h.HasText("N/A") {
				t.Fatal("custom UnknownText missing")
			}
			eb := mustAccessBounds(t, h, "pos-end")
			sb := mustAccessBounds(t, h, "pos-start")
			zb := mustAccessBounds(t, h, "zero")
			ub := mustAccessBounds(t, h, "unk")
			endPx := countTintedPixels(h, eb, tok.Surface.Canvas)
			startPx := countTintedPixels(h, sb, tok.Surface.Canvas)
			unkPx := countTintedPixels(h, ub, tok.Surface.Canvas)
			if endPx < 150 || startPx < 150 {
				t.Fatalf("%s: expected visible bar pixels for accent/neutral bars: end=%d start=%d", tc.name, endPx, startPx)
			}
			if unkPx != 0 {
				t.Fatalf("%s: unknown cell drew %d pixels", tc.name, unkPx)
			}

			img := h.Image()
			base := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: tok.Surface.Canvas.A}
			zeroEdgeHit := false
			unkEdgeHit := false
			for dx := 1; dx <= 3; dx++ {
				zx := int(math.Ceil(float64(zb.X+zb.W))) - dx
				zy := int(math.Floor(float64(zb.Y + zb.H/2)))
				if pixelRGBDiff(img.RGBAAt(zx, zy), base) >= 8 {
					zeroEdgeHit = true
				}
				ux := int(math.Ceil(float64(ub.X+ub.W))) - dx
				uy := int(math.Floor(float64(ub.Y + ub.H/2)))
				if pixelRGBDiff(img.RGBAAt(ux, uy), base) >= 8 {
					unkEdgeHit = true
				}
			}
			if zeroEdgeHit || unkEdgeHit {
				t.Fatalf("%s: unexpected trailing hairline artifact: zeroEdgeHit=%v unkEdgeHit=%v", tc.name, zeroEdgeHit, unkEdgeHit)
			}

			for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				h.SetDirection(dir)
				for _, label := range []string{"pos-end", "pos-start"} {
					bounds := mustAccessBounds(t, h, label)
					img := h.Image()
					left := img.RGBAAt(int(bounds.X)+6, int(bounds.Y)+3)
					right := img.RGBAAt(int(bounds.X+bounds.W)-6, int(bounds.Y)+3)
					wantLeft := (label == "pos-start") == (dir == ui.LeftToRight)
					if (pixelRGBDiff(left, base) >= 8) != wantLeft || (pixelRGBDiff(right, base) >= 8) == wantLeft {
						t.Fatalf("direction %v, %s: left=%v right=%v bg=%v, want left filled=%v", dir, label, left, right, base, wantLeft)
					}
				}
			}
		})
	}
}

func TestValueBarCellSystemReduceMotionAndNonfiniteGuards(t *testing.T) {
	h := testkit.New(t, func() {
		table.ValueBarCell(50, table.ValueBarOptions{
			Scale:     func() float64 { return math.NaN() },
			Text:      prop.Str("50.0"),
			MinHeight: float32(math.NaN()),
			Tone:      table.ValueBarBrand,
		}).Label("nonfinite")
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))
	h.Advance(2200 * time.Millisecond)
	if !h.HasText("50.0") || mustAccessBounds(t, h, "nonfinite").H < 24 {
		t.Fatalf("nonfinite Scale/MinHeight broke cell: bounds=%+v", mustAccessBounds(t, h, "nonfinite"))
	}

	sysH := testkit.New(t, func() {
		table.ValueBarCell(100, table.ValueBarOptions{
			Scale: func() float64 { return 100 }, Text: prop.Str("100.0"), Unit: prop.Str("h"),
			Tone: table.ValueBarAccent,
		}).Label("sys-reduced")
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	canvas := sysH.Tokens().Peek().Surface.Canvas
	if px := countTintedPixels(sysH, mustAccessBounds(t, sysH, "sys-reduced"), canvas); px < 180 || !sysH.HasText("100.0") {
		t.Fatalf("system ReduceMotion did not snap bar/readout immediately: got %d tinted px has100=%v", px, sysH.HasText("100.0"))
	}

	// Dynamic ui.Themed(signal) updates bar fill cleanly without root Adopt.
	subTheme := ui.NewSignal(theme.Theme(false))
	dynH := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			table.ValueBarCell(80, table.ValueBarOptions{
				Scale: func() float64 { return 100 }, Text: prop.Str("80.0"), Tone: table.ValueBarAccent,
			}).Label("dyn-themed")
		})
	}, testkit.WithSize(260, 80), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	lightPix := cloneRectPixels(dynH.Image(), mustAccessBounds(t, dynH, "dyn-themed"))
	subTheme.Set(theme.Theme(true))
	dynH.Frame()
	darkPix := cloneRectPixels(dynH.Image(), mustAccessBounds(t, dynH, "dyn-themed"))
	if slices.Equal(lightPix, darkPix) {
		t.Fatal("ValueBarCell ignored dynamic ui.Themed(signal) switch")
	}
}

func TestTableHideSortColumnSurfaceKeepsCanvasBackground(t *testing.T) {
	sort := ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true})

	h := testkit.New(t, func() {
		table.Table([]int{0, 1}, func(i int) string { return strconv.Itoa(i) }, []ui.TableColumn{
			{ID: "name", Title: "Model", Width: 160, Sortable: true},
			{ID: "hours", Title: "Hours", Width: 180, Align: s.End, Sortable: true},
		}, func(row, col int) {
			if col == 0 {
				ui.Text(fmt.Sprintf("Model %d", row)).Style(s.Height(28))
				return
			}
			ui.Text(fmt.Sprintf("%d.0 h", row+1)).Style(s.Height(28))
		}, table.Options{
			Label:                 prop.Str("Ranking"),
			Sort:                  sort,
			HideSortColumnSurface: prop.True,
		}).Style(s.Height(160))
	}, testkit.WithSize(380, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	tok := h.Tokens().Peek()
	header, ok := h.AccessByRole(ui.RoleColumnHeader, "Hours")
	row, rowOK := h.Find("1.0 h")
	if !ok || !rowOK {
		t.Fatal("missing sorted column header or cell")
	}
	want := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: tok.Surface.Canvas.A}
	for _, y := range []float32{header.Bounds.Y + header.Bounds.H/2, row.Y + row.H/2} {
		got := h.Image().RGBAAt(int(header.Bounds.X+4), int(y))
		if got != want {
			t.Fatalf("HideSortColumnSurface still painted sorted column tint at y=%v: got=%v want=%v", y, got, want)
		}
	}
}

func TestValueBarCellRTLRenderAndAlignment(t *testing.T) {
	t.Run("alignment-and-entrance", func(t *testing.T) {
		var rtlFormatted []string
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().
				Direction(ui.RightToLeft).
				Style(s.Width(s.Fill), s.Padding(8), s.Gap(6), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).
				Children(func() {
					table.ValueBarCell(123456, table.ValueBarOptions{
						Scale: func() float64 { return 123456 },
						Text:  prop.Str("123,456.0"),
						FormatValue: func(v float64) string {
							out := fmt.Sprintf("%.1f", v)
							rtlFormatted = append(rtlFormatted, out)
							return out
						},
						Unit:        prop.Str("h"),
						Tone:        table.ValueBarAccent,
						Anchor:      table.ValueBarEnd,
						EntranceKey: prop.Str("rtl-1"),
					}).Label("rtl-end")
					table.ValueBarCell(61728, table.ValueBarOptions{
						Scale:       func() float64 { return 123456 },
						Text:        prop.Str("61,728.0"),
						Unit:        prop.Str("h"),
						Tone:        table.ValueBarAccent,
						Anchor:      table.ValueBarStart,
						EntranceKey: prop.Str("rtl-1"),
					}).Label("rtl-start")
				})
		}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))

		canvas := h.Tokens().Peek().Surface.Canvas
		base := color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: canvas.A}
		endBounds := mustAccessBounds(t, h, "rtl-end")
		startBounds := mustAccessBounds(t, h, "rtl-start")

		// Under RTL, Justify(End) places readout and unit at the physical left (trailing edge),
		// with the trailing unit to the left of the numeric readout.
		valRect, ok := h.Find("123,456.0")
		if !ok {
			t.Fatal("missing RTL readout text 123,456.0")
		}
		unitInfo, ok := h.AccessNamed("h")
		if !ok {
			t.Fatal("missing RTL unit text h")
		}
		if unitInfo.Bounds.X >= valRect.X {
			t.Fatalf("expected RTL unit to sit left of readout: unit=%+v readout=%+v", unitInfo.Bounds, valRect)
		}
		if valRect.X+valRect.W >= endBounds.X+endBounds.W/2 {
			t.Fatalf("expected RTL readout aligned toward left trailing edge: readout=%+v cell=%+v", valRect, endBounds)
		}
		if len(rtlFormatted) == 0 || rtlFormatted[0] != "0.0" {
			t.Fatalf("expected RTL frame-0 count-up overlay to format 0.0, got %v", rtlFormatted)
		}

		// Sample frame 0 before advancing so bar fill is 0 and only the count-up overlay text tints valRect.
		frame0Img := h.Image()
		frame0EndPixels := cloneRectPixels(frame0Img, endBounds)
		frame0BarPx := countTintedPixels(h, endBounds, canvas)
		leftInk, rightInk := 0, 0
		midX := int(math.Floor(float64(valRect.X + valRect.W/2)))
		for y := int(math.Floor(float64(valRect.Y))); y < int(math.Ceil(float64(valRect.Y+valRect.H))); y++ {
			for x := int(math.Floor(float64(valRect.X))); x < int(math.Ceil(float64(valRect.X+valRect.W))); x++ {
				if pixelRGBDiff(frame0Img.RGBAAt(x, y), base) >= 40 {
					if x < midX {
						leftInk++
					} else {
						rightInk++
					}
				}
			}
		}

		// Steady RTL entrance frames stay pure paint (Made==0, Measured==0) and grow ValueBarEnd from left.
		h.Frame()
		h.AssertBudget("valuebar-rtl-steady-entrance", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(200 * time.Millisecond)
		})
		midwayBounds := mustAccessBounds(t, h, "rtl-end")
		midwayBarPx := countTintedPixels(h, midwayBounds, canvas)
		midwayImg := h.Image()
		midwayPixels := cloneRectPixels(midwayImg, midwayBounds)
		if slices.Equal(frame0EndPixels, midwayPixels) || midwayBarPx <= frame0BarPx {
			t.Fatalf("RTL entrance did not paint visual progress midway through animation: frame0Bar=%d midwayBar=%d", frame0BarPx, midwayBarPx)
		}
		midwayLeft := midwayImg.RGBAAt(int(midwayBounds.X)+6, int(midwayBounds.Y)+3)
		midwayRight := midwayImg.RGBAAt(int(midwayBounds.X+midwayBounds.W)-6, int(midwayBounds.Y)+3)
		if pixelRGBDiff(midwayLeft, base) < 8 || pixelRGBDiff(midwayRight, base) >= 8 {
			t.Fatalf("RTL midway ValueBarEnd should fill only trailing (left) side: left=%v right=%v bg=%v", midwayLeft, midwayRight, base)
		}

		// After settling, RTL bar anchors match direction (End grows from left, Start grows from right)
		// and animation stops with zero pending timers/frames.
		h.Advance(2500 * time.Millisecond)
		settledEndBounds := mustAccessBounds(t, h, "rtl-end")
		settledBarPx := countTintedPixels(h, settledEndBounds, canvas)
		if settledBarPx <= midwayBarPx {
			t.Fatalf("RTL bar did not grow to full width on settle: midway=%d settled=%d", midwayBarPx, settledBarPx)
		}
		img := h.Image()
		endLeft := img.RGBAAt(int(settledEndBounds.X)+6, int(settledEndBounds.Y)+3)
		startLeft := img.RGBAAt(int(startBounds.X)+6, int(startBounds.Y)+3)
		startRight := img.RGBAAt(int(startBounds.X+startBounds.W)-6, int(startBounds.Y)+3)
		if pixelRGBDiff(endLeft, base) < 8 {
			t.Fatalf("RTL ValueBarEnd did not fill trailing (left) edge: px=%v bg=%v", endLeft, base)
		}
		if pixelRGBDiff(startLeft, base) >= 8 || pixelRGBDiff(startRight, base) < 8 {
			t.Fatalf("RTL ValueBarStart did not fill leading (right) edge only: left=%v right=%v bg=%v", startLeft, startRight, base)
		}
		if tableFrameActive(h) || h.Timers() != 0 {
			t.Fatalf("settled RTL ValueBarCell still active=%v timers=%d", tableFrameActive(h), h.Timers())
		}

		// Require real rasterized glyph ink aligned to the physical left (trailing) side in RTL.
		if leftInk == 0 || leftInk <= rightInk {
			t.Fatalf("expected RTL frame-0 count-up text aligned at left edge of text slot: leftInk=%d rightInk=%d", leftInk, rightInk)
		}
	})

	t.Run("narrow-slot-single-line", func(t *testing.T) {
		const wideText = "123,456,789.0"
		const wideVal = 123456789.0

		countInk := func(img *image.RGBA, rect ui.Rect, bg color.RGBA) int {
			n := 0
			for y := int(math.Floor(float64(rect.Y))); y < int(math.Ceil(float64(rect.Y+rect.H))); y++ {
				for x := int(math.Floor(float64(rect.X))); x < int(math.Ceil(float64(rect.X+rect.W))); x++ {
					if pixelRGBDiff(img.RGBAAt(x, y), bg) >= 40 {
						n++
					}
				}
			}
			return n
		}

		renderNarrow := func(dir ui.Direction, scale float64, reduced bool, formatFn func(float64) string) *testkit.Harness {
			return testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().
					Direction(dir).
					Style(s.Width(s.Fill), s.Padding(16, 8), s.Dynamic(func() s.Attr {
						return s.Background(tok.Get().Surface.Canvas)
					})).
					Children(func() {
						ui.Box().Style(s.Width(68)).Children(func() {
							table.ValueBarCell(wideVal, table.ValueBarOptions{
								Scale:       func() float64 { return scale },
								Text:        prop.Str(wideText),
								FormatValue: formatFn,
								Unit:        prop.Str("h"),
								Tone:        table.ValueBarAccent,
								Anchor:      table.ValueBarEnd,
								EntranceKey: prop.Str("rtl-narrow"),
								MinHeight:   26,
							}).Label("rtl-narrow")
						})
					})
			}, testkit.WithSize(100, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
		}

		formatCalls := 0
		h := renderNarrow(ui.RightToLeft, wideVal, false, func(float64) string {
			formatCalls++
			return wideText
		})

		canvas := h.Tokens().Peek().Surface.Canvas
		base := color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: canvas.A}
		assertSingleLineAndNoVerticalBleed := func(stage string) (ui.Rect, ui.Rect) {
			t.Helper()
			bounds := mustAccessBounds(t, h, "rtl-narrow")
			if bounds.H > 32 {
				t.Fatalf("%s: narrow RTL cell wrapped vertically: bounds=%+v", stage, bounds)
			}
			valRect, ok := h.Find(wideText)
			if !ok {
				t.Fatalf("%s: missing narrow RTL readout", stage)
			}
			if valRect.H > bounds.H+1 || valRect.W > bounds.W+1 {
				t.Fatalf("%s: narrow RTL readout overflowed cell bounds: readout=%+v cell=%+v", stage, valRect, bounds)
			}
			img := h.Image()
			b := img.Bounds()
			for _, probeY := range []int{int(math.Floor(float64(bounds.Y))) - 3, int(math.Ceil(float64(bounds.Y+bounds.H))) + 3} {
				if probeY < b.Min.Y || probeY >= b.Max.Y {
					continue
				}
				for x := max(b.Min.X, int(math.Floor(float64(bounds.X)))); x < min(b.Max.X, int(math.Ceil(float64(bounds.X+bounds.W)))); x++ {
					if pixelRGBDiff(img.RGBAAt(x, probeY), base) >= 8 {
						t.Fatalf("%s: narrow RTL overlay bled vertically outside cell at (%d,%d): px=%v bg=%v", stage, x, probeY, img.RGBAAt(x, probeY), base)
					}
				}
			}
			return bounds, valRect
		}

		if formatCalls == 0 {
			t.Fatal("expected narrow RTL frame-0 count-up overlay to invoke FormatValue")
		}
		_, frame0ValRect := assertSingleLineAndNoVerticalBleed("frame0")
		frame0Img := h.Image()
		frame0TextPixels := cloneRectPixels(frame0Img, frame0ValRect)
		frame0Ink := countInk(frame0Img, frame0ValRect, base)

		h.Advance(600 * time.Millisecond)
		midBounds, _ := assertSingleLineAndNoVerticalBleed("midway")
		midImg := h.Image()
		midLeft := midImg.RGBAAt(int(midBounds.X)+3, int(midBounds.Y)+3)
		if pixelRGBDiff(midLeft, base) < 8 {
			t.Fatalf("narrow RTL midway ValueBarEnd did not fill trailing (left) edge: px=%v bg=%v", midLeft, base)
		}

		h.Advance(2500 * time.Millisecond)
		settledBounds, _ := assertSingleLineAndNoVerticalBleed("settled")
		settledImg := h.Image()
		settledLeft := settledImg.RGBAAt(int(settledBounds.X)+3, int(settledBounds.Y)+3)
		if pixelRGBDiff(settledLeft, base) < 8 {
			t.Fatalf("narrow RTL settled ValueBarEnd did not fill trailing (left) edge: px=%v bg=%v", settledLeft, base)
		}
		if tableFrameActive(h) || h.Timers() != 0 {
			t.Fatalf("narrow RTL ValueBarCell did not settle: active=%v timers=%d", tableFrameActive(h), h.Timers())
		}

		// Compare frame-0 animated RTL overlay (zero bar fill) against a static native RTL
		// reference (zero bar fill) and an LTR reference to verify pixel-identical RTL
		// ellipsis placement and alignment across handoff.
		staticRTL := renderNarrow(ui.RightToLeft, 0, true, nil)
		staticRTLRect, ok := staticRTL.Find(wideText)
		if !ok {
			t.Fatal("missing static narrow RTL readout")
		}
		if staticRTLRect != frame0ValRect {
			t.Fatalf("narrow RTL readout bounds drifted between overlay and native text: overlay=%+v static=%+v", frame0ValRect, staticRTLRect)
		}
		staticRTLImg := staticRTL.Image()
		staticRTLPixels := cloneRectPixels(staticRTLImg, staticRTLRect)
		staticRTLInk := countInk(staticRTLImg, staticRTLRect, base)

		staticLTR := renderNarrow(ui.LeftToRight, 0, true, nil)
		staticLTRRect, ok := staticLTR.Find(wideText)
		if !ok {
			t.Fatal("missing static narrow LTR readout")
		}
		staticLTRPixels := cloneRectPixels(staticLTR.Image(), staticLTRRect)

		if frame0Ink == 0 || staticRTLInk == 0 {
			t.Fatalf("expected non-empty rasterized ink in narrow RTL text slot: overlayInk=%d staticRTLInk=%d", frame0Ink, staticRTLInk)
		}
		if !slices.Equal(frame0TextPixels, staticRTLPixels) {
			t.Fatal("narrow RTL frame-0 overlay pixels diverged from static native RTL text (ellipsis or alignment mismatch)")
		}
		if slices.Equal(frame0TextPixels, staticLTRPixels) {
			t.Fatal("narrow RTL frame-0 overlay matched LTR ellipsis layout instead of RTL")
		}
	})
}

func TestValueBarCellEntranceInvalidatesTextCacheOnGenerationChange(t *testing.T) {
	// Include a CJK Han glyph ("直") whose regional form varies between zh-Hans
	// and ja across text engines, while keeping the string wide enough to fill
	// the narrow fixed slot so layout width stays constant across font swaps.
	const readout = "直123,456,789.0"

	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{name: "ltr", dir: ui.LeftToRight},
		{name: "rtl", dir: ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mountCell := func(reduced bool, formatFn func(float64) string) (*testkit.Harness, *ui.Context, *int) {
				var ctx *ui.Context
				mounts := 0
				h := testkit.New(t, func() {
					ctx = ui.Current()
					tok := theme.TokensOf()
					ui.Column().
						Direction(tc.dir).
						Style(s.Width(s.Fill), s.Padding(16, 8), s.Dynamic(func() s.Attr {
							return s.Background(tok.Get().Surface.Canvas)
						})).
						Children(func() {
							ui.Box().Style(s.Width(72)).Children(func() {
								mounts++
								table.ValueBarCell(123456789.0, table.ValueBarOptions{
									Scale:       func() float64 { return 0 },
									Text:        prop.Str(readout),
									FormatValue: formatFn,
									Tone:        table.ValueBarAccent,
									Anchor:      table.ValueBarEnd,
									EntranceKey: prop.Str("gen-cache"),
									MinHeight:   26,
								}).Label("gen-cell")
							})
						})
				}, testkit.WithSize(110, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
				return h, ctx, &mounts
			}

			renderStaticRef := func(uiFamily, locale string) (ui.Rect, ui.Rect, []color.RGBA) {
				ref, refCtx, _ := mountCell(true, nil)
				refCtx.TextSystem().SetUIFamily(uiFamily)
				ref.SetLocale(locale)
				ref.Frame()
				refCell := mustAccessBounds(t, ref, "gen-cell")
				refRect, ok := ref.Find(readout)
				if !ok {
					t.Fatalf("missing static reference readout for %s/%s", uiFamily, locale)
				}
				return refCell, refRect, cloneRectPixels(ref.Image(), refCell)
			}

			// Constant FormatValue keeps displayText identical across frames so
			// only TextSystem().Generation() invalidates the cached layout.
			h, ctx, mounts := mountCell(false, func(float64) string { return readout })
			sys := ctx.TextSystem()
			if sys == nil {
				t.Fatal("expected non-nil TextSystem on software test harness")
			}
			sys.SetUIFamily("sans-serif")
			h.SetLocale("zh-Hans")
			h.Frame()

			beforeCell := mustAccessBounds(t, h, "gen-cell")
			beforeRect, ok := h.Find(readout)
			if !ok {
				t.Fatal("missing animated readout before generation bump")
			}
			beforePixels := cloneRectPixels(h.Image(), beforeCell)
			genBefore := sys.Generation()

			// Swap UI font family and locale while entrance animation is still active.
			sys.SetUIFamily("monospace")
			h.SetLocale("ja")
			if sys.Generation() <= genBefore {
				t.Fatalf("TextSystem generation did not advance: before=%d after=%d", genBefore, sys.Generation())
			}
			h.Frame()
			if *mounts != 1 {
				t.Fatalf("ValueBarCell unexpectedly remounted across generation change: mounts=%d", *mounts)
			}

			afterCell := mustAccessBounds(t, h, "gen-cell")
			afterRect, ok := h.Find(readout)
			if !ok {
				t.Fatal("missing animated readout after generation bump")
			}
			if afterRect.W != beforeRect.W {
				t.Fatalf("expected fixed narrow slot width across font swap so only generation changes: before=%+v after=%+v", beforeRect, afterRect)
			}
			afterPixels := cloneRectPixels(h.Image(), afterCell)

			// Compare against fresh static native references before and after the switch.
			_, _, beforeRefPixels := renderStaticRef("sans-serif", "zh-Hans")
			afterRefCell, afterRefRect, afterRefPixels := renderStaticRef("monospace", "ja")
			if afterRefRect != afterRect || afterRefCell != afterCell {
				t.Fatalf("overlay and static reference bounds diverged: overlay=%+v/%+v ref=%+v/%+v", afterRect, afterCell, afterRefRect, afterRefCell)
			}
			if !slices.Equal(afterPixels, afterRefPixels) {
				t.Fatal("invalidated ValueBarCell overlay did not match fresh native text layout for the updated generation")
			}
			if !slices.Equal(beforeRefPixels, afterRefPixels) && slices.Equal(beforePixels, afterPixels) {
				t.Fatal("ValueBarCell reused stale cached text layout after TextSystem generation change")
			}
		})
	}
}

func TestTableSkipEntrance(t *testing.T) {
	for _, tc := range []struct {
		name          string
		skip, reduced bool
	}{
		{"default", false, false},
		{"restored", true, false},
		{"reduced", false, true},
		{"restored-reduced", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := ui.NewSignal("initial")
			var progress ui.Reader[float32]
			h := testkit.New(t, func() {
				table.Table([]string{"row"}, func(id string) string { return id }, []ui.TableColumn{
					{Title: "Readout", Width: 120}, {ID: "amount", Title: "Amount", Width: 200, Align: s.End},
				}, func(_ string, col int) {
					if col == 1 {
						table.ValueBarCell(100.0, table.ValueBarOptions{
							Scale: func() float64 { return 100 }, Text: prop.Str("100"),
							Tone: table.ValueBarAccent, EntranceKey: key.Get,
						}).Label("usage-bar")
						return
					}
					progress = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(50, 26)),
						table.ValueBarEntranceOptions{EntranceKey: key.Get, RowIndex: 1})
				}, table.Options{SkipEntrance: tc.skip}).RowLabel(func(id string) string { return id }).Style(s.Height(120))
			}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(tc.reduced))

			bar := mustAccessBounds(t, h, "usage-bar")
			canvas := h.Tokens().Peek().Surface.Canvas
			check := func(settled bool) {
				t.Helper()
				want := float32(0)
				if settled {
					want = 1
				}
				width := countTintedPixels(h, bar, canvas)
				if progress.Peek() != want || tableFrameActive(h) == settled || (width > 120) != settled {
					t.Fatalf("want settled=%t, progress=%g active=%t width=%d bounds=%v", settled, progress.Peek(), tableFrameActive(h), width, bar)
				}
			}
			check(tc.skip || tc.reduced)
			initial := cloneRectPixels(h.Image(), bar)
			frames := h.Stats().Frames
			h.Advance(3 * time.Second)
			if extra := h.Stats().Frames - frames; (tc.skip || tc.reduced) && extra != 0 {
				t.Fatalf("settled entrance produced %d extra frames", extra)
			}
			check(true)
			if slices.Equal(initial, cloneRectPixels(h.Image(), bar)) != (tc.skip || tc.reduced) {
				t.Fatal("unexpected change in bar or readout between mount and settlement")
			}
			key.Set("replay")
			h.Frame()
			check(tc.reduced)
			if !tc.reduced {
				h.Advance(500 * time.Millisecond)
				if p := progress.Peek(); p <= 0 || p >= 1 {
					t.Fatalf("replay progress = %g, want a partial entrance", p)
				}
			}
			h.Advance(3 * time.Second)
			check(true)
		})
	}
}
