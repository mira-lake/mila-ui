package table_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

func countTintedPixels(tt *ui.Tester, rect ui.Rect, bg ui.Color) int {
	img := tt.Image()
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

func mustAccessBounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.Access(name)
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("missing or empty accessible bounds for %q: ok=%v bounds=%+v", name, ok, info.Bounds)
	}
	return info.Bounds
}

func TestValueBarCellEntranceMotionSettlesAndRespectsReduceMotion(t *testing.T) {
	rows := []barTestRow{
		{"top", "Top Model", 100, true},
		{"mid", "Mid Model", 50, true},
		{"tiny", "Tiny Model", 0.3, true},
		{"zero", "Zero Model", 0, true},
		{"unk", "Unknown Model", math.NaN(), false},
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Model", Width: 180, Sortable: true},
		{ID: "val", Title: "Hours", Width: 200, Align: ui.End, Sortable: true},
	}
	var list ui.ListState
	list.Key = func(i int) any { return rows[i].id }
	reduced := false
	entranceKey := "v1"
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		scale := table.ValueBarScale(len(rows), func(i int) (float64, bool) { return rows[i].value, rows[i].known })
		table.Table(c, &list, columns, len(rows), func(row, col int) {
			r := rows[row]
			if columns[col].ID == "name" {
				ui.Text(c, r.name).SingleLine()
				return
			}
			table.ValueBarCell(c, table.ValueBarOptions{
				Value:        r.value,
				Scale:        scale,
				Text:         fmt.Sprintf("%.1f", r.value),
				Unit:         "h",
				Unknown:      !r.known,
				Tone:         table.ValueBarAccent,
				RowIndex:     row,
				EntranceKey:  entranceKey,
				ReduceMotion: reduced,
			}).Label("bar-" + r.id)
		}, table.Options{Label: "Usage", ReduceMotion: reduced}).Height(280)
	}, 440, 320)

	// On initial open (frame 0), rows and structure are in place, assistive tech
	// receives exact values, and bars start from zero width while animating.
	for _, label := range []string{"Top Model", "Mid Model", "Tiny Model", "Zero Model", "Unknown Model", "—"} {
		if !tt.HasText(label) {
			t.Fatalf("missing initial row text %q on first frame", label)
		}
	}
	if _, ok := tt.Access("100.0"); !ok {
		t.Fatal("expected exact target readout 100.0 in accessibility tree on frame 0")
	}
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas
	topBounds := mustAccessBounds(t, tt, "bar-top")
	frame0Top := countTintedPixels(tt, topBounds, canvas)
	frame0TopPixels := cloneRectPixels(tt.Image(), topBounds)

	// Unit anchor stays stationary throughout the entire entrance while bar and readout progress.
	unitBefore, ok := tt.Find("h")
	if !ok {
		t.Fatal("missing trailing unit text")
	}
	tt.Advance(200 * time.Millisecond)
	midwayTop := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	unitDuring, ok := tt.Find("h")
	if !ok || unitDuring != unitBefore {
		t.Fatalf("trailing unit layout shifted during entrance animation: before=%+v during=%+v", unitBefore, unitDuring)
	}
	if !tt.FramePending() {
		t.Fatal("entrance finished too early at 200ms; expected slower smooth count-up")
	}

	// Settled after entrance completes: bar reaches full width, exact readouts settle, and no frames remain pending.
	tt.Advance(3200 * time.Millisecond)
	for _, label := range []string{"100.0", "50.0", "0.3", "0.0", "—"} {
		if !tt.HasText(label) {
			t.Fatalf("missing settled readout %q after entrance", label)
		}
	}
	settledTop := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	settledMid := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-mid"), canvas)
	settledTiny := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-tiny"), canvas)
	settledZero := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-zero"), canvas)
	settledUnk := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-unk"), canvas)
	settledTopPixels := cloneRectPixels(tt.Image(), mustAccessBounds(t, tt, "bar-top"))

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

	// Settled table must stay idle with zero further frames.
	if tt.FramePending() {
		t.Fatal("settled bar table still has a frame pending")
	}
	buildsBeforeIdle := builds
	tt.Advance(600 * time.Millisecond)
	if builds != buildsBeforeIdle {
		t.Fatalf("settled bar table continued rebuilding: before=%d after=%d", buildsBeforeIdle, builds)
	}

	// Reordering keyed rows must NOT replay bar entrance or number count-up from 0.
	slices.Reverse(rows)
	tt.Frame()
	afterSortTop := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if afterSortTop < settledTop-4 {
		t.Fatalf("reordering replayed entrance animation: before=%d afterSort=%d", settledTop, afterSortTop)
	}

	// Changing EntranceKey replays entrance cleanly (even when top row now has stagger delay).
	entranceKey = "v2"
	tt.Frame()
	replayedFrame0 := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if replayedFrame0 != 0 {
		t.Fatalf("changing EntranceKey did not restart bar from 0: frame0=%d settled=%d", replayedFrame0, settledTop)
	}
	tt.Advance(1000 * time.Millisecond)
	replayedMidway := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if !(replayedMidway > 0 && replayedMidway < settledTop) {
		t.Fatalf("replayed entrance did not wake after stagger delay: midway=%d settled=%d", replayedMidway, settledTop)
	}
	// Turning ReduceMotion on mid-animation snaps immediately to target bar & exact readout.
	reduced = true
	tt.Frame()
	snapped := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if snapped < settledTop-4 || tt.FramePending() {
		t.Fatalf("enabling ReduceMotion mid-animation did not snap to target: got=%d want~%d pending=%v", snapped, settledTop, tt.FramePending())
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
		{ID: "val", Title: "Hours", Width: 180, Align: ui.End},
		{ID: "cost", Title: "Cost", Width: 90, Align: ui.End},
	}
	var list ui.ListState
	list.Key = func(i int) any { return rows[i].id }
	hidden := false
	mounted := true
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		if !mounted {
			return
		}
		scale := float64(n)
		ui.Column(c).Fill().Hidden(hidden).Children(func() {
			table.Table(c, &list, columns, len(rows), func(row, col int) {
				r := rows[row]
				switch columns[col].ID {
				case "name":
					ui.Text(c, r.name).SingleLine()
				case "val":
					table.ValueBarCell(c, table.ValueBarOptions{
						Value:       r.value,
						Scale:       scale,
						Text:        fmt.Sprintf("%.1f", r.value),
						Unit:        "h",
						Tone:        table.ValueBarAccent,
						RowIndex:    row,
						EntranceKey: "v1",
					}).Label("vbar-" + r.id)
				case "cost":
					cell := ui.Row(c).FillWidth().MinHeight(26).AlignItems(ui.Center).Justify(ui.End).Label("vcost-" + r.id)
					p := table.ValueBarEntranceProgress(c, cell, table.ValueBarEntranceOptions{
						RowIndex:    row,
						EntranceKey: "v1",
					})
					cell.Children(func() {
						exact := fmt.Sprintf("$%.2f", r.value)
						shown := exact
						if p < 1 {
							shown = fmt.Sprintf("$%.2f", r.value*float64(p))
						}
						el := ui.Text(c, shown).FontFeatures("tnum").SingleLine()
						if shown != exact {
							el.Label(exact)
						}
					})
				}
			}, table.Options{Label: "Virtualized"}).Height(240)
		})
	}, 460, 280)

	// Settle initial entrance and capture exact settled pixels of row 0 (both bar and cost).
	tt.Advance(4000 * time.Millisecond)
	row0BarBounds := mustAccessBounds(t, tt, "vbar-row-0000")
	row0CostBounds := mustAccessBounds(t, tt, "vcost-row-0000")
	settledRow0Px := countTintedPixels(tt, row0BarBounds, canvas)
	settledRow0BarImg := cloneRectPixels(tt.Image(), row0BarBounds)
	settledRow0CostImg := cloneRectPixels(tt.Image(), row0CostBounds)
	if settledRow0Px < 100 {
		t.Fatalf("row 0 settled bar too short: %d px", settledRow0Px)
	}

	// Scroll to row 500 and back to row 0: neither row 500 nor remounted row 0 may replay from 0.
	list.ScrollTo(500, ui.Start)
	tt.Frame()
	row500Px := countTintedPixels(tt, mustAccessBounds(t, tt, "vbar-row-0500"), canvas)
	if row500Px < 40 || tt.FramePending() {
		t.Fatalf("row 500 replayed instead of showing settled value after table entrance: px=%d pending=%v", row500Px, tt.FramePending())
	}
	list.ScrollTo(0, ui.Start)
	tt.Frame()
	returnedRow0BarImg := cloneRectPixels(tt.Image(), mustAccessBounds(t, tt, "vbar-row-0000"))
	returnedRow0CostImg := cloneRectPixels(tt.Image(), mustAccessBounds(t, tt, "vcost-row-0000"))
	if !slices.Equal(settledRow0BarImg, returnedRow0BarImg) {
		t.Fatal("returning to row 0 changed rendered bar/value pixels (replayed entrance)")
	}
	if !slices.Equal(settledRow0CostImg, returnedRow0CostImg) {
		t.Fatal("returning to row 0 changed rendered cost pixels (replayed entrance)")
	}
	if tt.FramePending() {
		t.Fatal("returning to settled row 0 unexpectedly scheduled animation frames")
	}

	// Unmounting and remounting starts a fresh entrance; inside Hidden(true) the table
	// stays mounted so elapsed entrance time advances while hidden.
	mounted = false
	tt.Frame()
	mounted = true
	hidden = true
	tt.Frame()
	tt.Advance(4000 * time.Millisecond)
	hidden = false
	tt.Frame()
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "vbar-row-0000"), canvas); px < settledRow0Px-4 || tt.FramePending() {
		t.Fatalf("table inside Hidden(true) did not settle after elapsed entrance time: px=%d want~%d pending=%v", px, settledRow0Px, tt.FramePending())
	}
}

func TestValueBarMidEntranceUpdateAndStateTransitions(t *testing.T) {
	rows := []barTestRow{
		{"r0", "Row 0", 100, true},
		{"r1", "Row 1", 100, true},
		{"r2", "Row 2", 100, true},
		{"r3", "Row 3", 100, true},
		{"r4", "Row 4", 100, true},
		{"r5", "Row 5", 100, true},
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Row", Width: 100},
		{ID: "val", Title: "Hours", Width: 240, Align: ui.End},
	}
	var list ui.ListState
	list.Key = func(i int) any { return rows[i].id }
	scaleOverride := float64(100)
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas
	var r5Formatted []string

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		table.Table(c, &list, columns, len(rows), func(row, col int) {
			r := rows[row]
			if col == 0 {
				ui.Text(c, r.name).SingleLine()
				return
			}
			var formatFn func(float64) string
			if r.id == "r5" {
				formatFn = func(v float64) string {
					s := fmt.Sprintf("%.1f", v)
					r5Formatted = append(r5Formatted, s)
					return s
				}
			}
			table.ValueBarCell(c, table.ValueBarOptions{
				Value:       r.value,
				Scale:       scaleOverride,
				Text:        fmt.Sprintf("%.1f", r.value),
				FormatValue: formatFn,
				Unit:        "h",
				Unknown:     !r.known,
				Tone:        table.ValueBarAccent,
				RowIndex:    row,
				EntranceKey: "v1",
			}).Label("cell-" + r.id)
		}, table.Options{Label: "Sync"}).Height(320)
	}, 380, 360)

	// Row 5 has a 1000ms stagger delay (5 * 200ms). Update its value from 100 to 80
	// while still inside its delay window (at 400ms), then advance to 700ms.
	tt.Advance(400 * time.Millisecond)
	rows[5].value = 80
	r5Formatted = nil
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas); px != 0 {
		t.Fatalf("row 5 bar drew %d px before its 1000ms stagger delay elapsed after mid-entrance data update", px)
	}
	for _, s := range r5Formatted {
		if s != "0.0" {
			t.Fatalf("row 5 readout advanced to %q before its 1000ms stagger delay elapsed", s)
		}
	}

	// Settle full entrance: row 5 reaches 80% bar width and 80.0 readout.
	tt.Advance(3200 * time.Millisecond)
	if !tt.HasText("80.0") {
		t.Fatalf("row 5 did not settle to updated value 80.0: texts=%v", tt.Texts())
	}
	settledR5 := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas)
	if settledR5 < 120 {
		t.Fatalf("row 5 settled bar too short: %d px", settledR5)
	}

	// Transition settled positive -> measured zero: positive bar must clear immediately on the next frame.
	rows[5].value = 0
	tt.Frame()
	if zeroPx := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas); zeroPx > 4 {
		t.Fatalf("positive -> zero transition left stale positive bar (%d px)", zeroPx)
	}

	// Restore positive, then transition -> unknown: zero pixels immediately.
	rows[5].value = 80
	tt.Advance(400 * time.Millisecond)
	rows[5].known = false
	tt.Frame()
	if unkPx := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas); unkPx != 0 {
		t.Fatalf("positive -> unknown transition left %d tinted px", unkPx)
	}

	// Restore positive, then transition -> invalid scale (0 and NaN): zero bar pixels immediately while keeping text.
	rows[5].known = true
	rows[5].value = 80
	tt.Advance(400 * time.Millisecond)
	scaleOverride = 0
	tt.Frame()
	if zeroScalePx := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas); zeroScalePx != 0 || !tt.HasText("80.0") {
		t.Fatalf("invalid scale 0 failed: px=%d has80=%v", zeroScalePx, tt.HasText("80.0"))
	}
	scaleOverride = math.NaN()
	tt.Frame()
	if nanScalePx := countTintedPixels(tt, mustAccessBounds(t, tt, "cell-r5"), canvas); nanScalePx != 0 || !tt.HasText("80.0") {
		t.Fatalf("invalid scale NaN failed: px=%d has80=%v", nanScalePx, tt.HasText("80.0"))
	}
}

func TestValueBarFormatValueAndAmbiguousTemplates(t *testing.T) {
	renderCellPixels := func(opts table.ValueBarOptions, advance time.Duration) []color.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			table.ValueBarCell(c, opts).Label("sample")
		}, 260, 48)
		if advance > 0 {
			tt.Advance(advance)
		}
		return cloneRectPixels(tt.Image(), mustAccessBounds(t, tt, "sample"))
	}

	// Static reference helper for exact rendered glyphs without bar fill (Scale: 0).
	staticRef := func(text string) []color.RGBA {
		return renderCellPixels(table.ValueBarOptions{
			Value: 1, Scale: 0, Text: text, ReduceMotion: true,
		}, 0)
	}

	// Ambiguous or rescaled templates without FormatValue must render verbatim on frame 0 and midway.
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
			want := staticRef(tc.text)
			gotFrame0 := renderCellPixels(table.ValueBarOptions{
				Value: tc.value, Scale: 0, Text: tc.text, EntranceKey: "k1",
			}, 0)
			if !slices.Equal(gotFrame0, want) {
				t.Fatalf("%s (%q) did not render verbatim on frame 0", tc.name, tc.text)
			}
			gotMid := renderCellPixels(table.ValueBarOptions{
				Value: tc.value, Scale: 0, Text: tc.text, EntranceKey: "k1",
			}, 500*time.Millisecond)
			if !slices.Equal(gotMid, want) {
				t.Fatalf("%s (%q) altered text during entrance", tc.name, tc.text)
			}
		})
	}

	// Unambiguous templates matching Value count up cleanly from 0 on frame 0 and settle verbatim.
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
			gotFrame0 := renderCellPixels(table.ValueBarOptions{
				Value: tc.value, Scale: 0, Text: tc.text, EntranceKey: "k1",
			}, 0)
			if !slices.Equal(gotFrame0, staticRef(tc.wantFrame0)) {
				t.Fatalf("%s did not render %q on frame 0", tc.name, tc.wantFrame0)
			}
			gotSettled := renderCellPixels(table.ValueBarOptions{
				Value: tc.value, Scale: 0, Text: tc.text, EntranceKey: "k1",
			}, 2500*time.Millisecond)
			if !slices.Equal(gotSettled, staticRef(tc.text)) {
				t.Fatalf("%s did not settle to %q", tc.name, tc.text)
			}
		})
	}

	t.Run("animated/multiple-groups-midway", func(t *testing.T) {
		opts := table.ValueBarOptions{Value: 1_234_567.89, Text: "$1,234,567.89 USD"}
		got := renderCellPixels(opts, time.Second)

		// Sample the public formatter at the same instant for the expected digits.
		var current float64
		opts.FormatValue = func(v float64) string {
			current = v
			return ""
		}
		renderCellPixels(opts, time.Second)
		if current < 1_000_000 || current >= opts.Value {
			t.Fatalf("expected a seven-digit intermediate value, got %v", current)
		}
		digits := fmt.Sprintf("%.2f", current)
		want := "$" + digits[:1] + "," + digits[1:4] + "," + digits[4:] + " USD"
		if !slices.Equal(got, staticRef(want)) {
			t.Fatalf("intermediate readout did not render %q", want)
		}
	})

	// Caller-supplied FormatValue animates rescaled percentages cleanly from 0.0% -> 12.3%.
	var seen []string
	opts := table.ValueBarOptions{
		Value:       0.123,
		Scale:       0,
		Text:        "12.3%",
		EntranceKey: "k1",
		FormatValue: func(v float64) string {
			s := fmt.Sprintf("%.1f%%", v*100)
			seen = append(seen, s)
			return s
		},
	}
	gotFrame0 := renderCellPixels(opts, 0)
	if !slices.Equal(gotFrame0, staticRef("0.0%")) {
		t.Fatal("FormatValue percentage did not render 0.0% on frame 0")
	}
	seen = nil
	gotSettled := renderCellPixels(opts, 2500*time.Millisecond)
	if !slices.Equal(gotSettled, staticRef("12.3%")) {
		t.Fatal("FormatValue percentage did not settle to 12.3%")
	}
	if len(seen) < 2 || seen[0] != "0.0%" {
		t.Fatalf("expected FormatValue to produce intermediate frames starting at 0.0%%, got %v", seen)
	}
}

func TestValueBarAccessibilityAndHighContrastFrame0(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	var list ui.ListState
	list.Key = func(i int) any { return "claude" }
	columns := []ui.TableColumn{
		{ID: "name", Title: "Model", Width: 140},
		{ID: "hours", Title: "Hours", Width: 180, Align: ui.End},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		table.Table(c, &list, columns, 1, func(row, col int) {
			if col == 0 {
				ui.Text(c, "Claude Sonnet 4").SingleLine()
				return
			}
			table.ValueBarCell(c, table.ValueBarOptions{
				Value: 142.6, Scale: 142.6, Text: "142.6", Unit: "h",
				Tone: table.ValueBarAccent, RowIndex: row, EntranceKey: "hc",
			})
		}, table.Options{Label: "Usage"}).Height(120)
	}, 360, 160)

	// On frame 0, assistive technology already sees exact 142.6 and h (no 0.0 in a11y tree).
	if _, ok := tt.Access("142.6"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact target reading 142.6")
	}
	if _, ok := tt.Access("0.0"); ok {
		t.Fatal("frame 0 accessibility tree leaked animated 0.0 reading")
	}
	if rowInfo, ok := tt.AccessByRole(ui.RoleRow, "Claude Sonnet 4 142.6 h"); !ok {
		t.Fatalf("frame 0 row accessible name missing exact 142.6 h: ok=%v info=%+v", ok, rowInfo)
	}

	// Verify High Contrast unit glyph ink on frame 0 matches settled frame (no opacity dimming).
	unitRect, ok := tt.Find("h")
	if !ok {
		t.Fatal("missing unit rect")
	}
	darkestChannel := func(r ui.Rect) uint8 {
		img := tt.Image()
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
	rowBounds := mustAccessBounds(t, tt, "Claude Sonnet 4 142.6 h")
	frame0Cell := cloneRectPixels(tt.Image(), rowBounds)
	frame0Darkest := darkestChannel(unitRect)
	tt.Advance(2500 * time.Millisecond)
	settledCell := cloneRectPixels(tt.Image(), rowBounds)
	settledDarkest := darkestChannel(unitRect)
	if slices.Equal(frame0Cell, settledCell) {
		t.Fatal("frame 0 cell painted identically to settled cell; expected visual count-up + bar sweep")
	}
	if int(frame0Darkest)-int(settledDarkest) > 8 {
		t.Fatalf("High Contrast readout was dimmed by opacity fade on frame 0: frame0Darkest=%d settledDarkest=%d", frame0Darkest, settledDarkest)
	}
}

func TestValueBarTinyPositiveAndUnderflowSliver(t *testing.T) {
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(8).Gap(6).Background(canvas).Children(func() {
			c.Key("tiny-1e-9")
			table.ValueBarCell(c, table.ValueBarOptions{
				Value: 1e-9, Scale: 1, Text: "0.000000001",
				Tone: table.ValueBarAccent, EntranceKey: "sliver",
			}).Label("tiny-1e-9")
			c.Key("underflow")
			table.ValueBarCell(c, table.ValueBarOptions{
				Value: 1e-300, Scale: 1e300, Text: "<0.001",
				Tone: table.ValueBarAccent, EntranceKey: "sliver",
			}).Label("underflow")
		})
	}, 300, 120)

	// Starts from 0 on frame 0.
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "tiny-1e-9"), canvas); px != 0 {
		t.Fatalf("tiny-1e-9 drew %d px on frame 0, want 0", px)
	}
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "underflow"), canvas); px != 0 {
		t.Fatalf("underflow drew %d px on frame 0, want 0", px)
	}

	// Settled: both retain visible min(width, 3 DIP) sliver.
	tt.Advance(2500 * time.Millisecond)
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "tiny-1e-9"), canvas); px < 2 {
		t.Fatalf("settled tiny-1e-9 drew only %d tinted px, want >= 2", px)
	}
	if px := countTintedPixels(tt, mustAccessBounds(t, tt, "underflow"), canvas); px < 2 {
		t.Fatalf("settled underflow positive value drew only %d tinted px, want >= 2", px)
	}
}

func TestValueBarExtremeStaggerDoesNotPanic(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		table.ValueBarCell(c, table.ValueBarOptions{
			Value:            42,
			Scale:            100,
			Text:             "42.0",
			RowIndex:         2,
			EntranceDuration: time.Duration(math.MaxInt64),
			EntranceStagger:  time.Duration(math.MaxInt64),
		}).Label("extreme")
	}, 260, 80)
	tt.Advance(50 * time.Millisecond)
	if _, ok := tt.Access("extreme"); !ok {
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
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := app.Tokens()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).FillWidth().Padding(8).Gap(6).Background(tok.Surface.Canvas).Children(func() {
					c.Key("pos-end")
					table.ValueBarCell(c, table.ValueBarOptions{
						Value: 80, Scale: 100, Text: "80.0", Unit: "h",
						Tone: table.ValueBarAccent, Anchor: table.ValueBarEnd, ReduceMotion: true,
					}).Label("pos-end")
					c.Key("pos-start")
					table.ValueBarCell(c, table.ValueBarOptions{
						Value: 80, Scale: 100, Text: "80.0", Unit: "h",
						Tone: table.ValueBarNeutral, Anchor: table.ValueBarStart, ReduceMotion: true,
					}).Label("pos-start")
					c.Key("zero")
					table.ValueBarCell(c, table.ValueBarOptions{
						Value: 0, Scale: 100, Text: "0.0", Unit: "h",
						Tone: table.ValueBarAccent, ReduceMotion: true,
					}).Label("zero")
					c.Key("unk")
					table.ValueBarCell(c, table.ValueBarOptions{
						Value: math.NaN(), Scale: 100, Unknown: true, UnknownText: "N/A",
						Tone: table.ValueBarAccent, ReduceMotion: true,
					}).Label("unk")
				})
			}, 300, 200)

			if !tt.HasText("N/A") {
				t.Fatal("custom UnknownText missing")
			}
			eb := mustAccessBounds(t, tt, "pos-end")
			sb := mustAccessBounds(t, tt, "pos-start")
			zb := mustAccessBounds(t, tt, "zero")
			ub := mustAccessBounds(t, tt, "unk")
			endPx := countTintedPixels(tt, eb, tok.Surface.Canvas)
			startPx := countTintedPixels(tt, sb, tok.Surface.Canvas)
			unkPx := countTintedPixels(tt, ub, tok.Surface.Canvas)
			if endPx < 150 || startPx < 150 {
				t.Fatalf("%s: expected visible bar pixels for accent/neutral bars: end=%d start=%d", tc.name, endPx, startPx)
			}
			if unkPx != 0 {
				t.Fatalf("%s: unknown cell drew %d pixels", tc.name, unkPx)
			}

			// Verify measured zero draws no stray trailing hairline artifact, while
			// still displaying its "0.0" readout distinct from unknown "N/A".
			img := tt.Image()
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
				tt.SetDirection(dir)
				for _, label := range []string{"pos-end", "pos-start"} {
					bounds := mustAccessBounds(t, tt, label)
					img := tt.Image()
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		table.ValueBarCell(c, table.ValueBarOptions{
			Value:     50,
			Scale:     math.NaN(),
			Text:      "50.0",
			MinHeight: float32(math.NaN()),
			Tone:      table.ValueBarBrand,
		}).Label("nonfinite")
	}, 260, 80)
	tt.Advance(2200 * time.Millisecond)
	if !tt.HasText("50.0") || mustAccessBounds(t, tt, "nonfinite").H < 24 {
		t.Fatalf("nonfinite Scale/MinHeight broke cell: bounds=%+v", mustAccessBounds(t, tt, "nonfinite"))
	}

	// System ReduceMotion snaps on first frame even when ValueBarOptions.ReduceMotion is false.
	sysTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		table.ValueBarCell(c, table.ValueBarOptions{
			Value: 100, Scale: 100, Text: "100.0", Unit: "h",
			Tone: table.ValueBarAccent,
		}).Label("sys-reduced")
	}, 260, 80)
	sysTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	sysTT.Frame()
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas
	if px := countTintedPixels(sysTT, mustAccessBounds(t, sysTT, "sys-reduced"), canvas); px < 180 || !sysTT.HasText("100.0") {
		t.Fatalf("system ReduceMotion did not snap bar/readout immediately: got %d tinted px has100=%v", px, sysTT.HasText("100.0"))
	}
}

func TestTableHideSortColumnSurfaceKeepsCanvasBackground(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	sort := ui.SortOrder{Column: "hours", Descending: true}
	var list ui.ListState
	list.Sort = &sort

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		table.Table(c, &list, []ui.TableColumn{
			{ID: "name", Title: "Model", Width: 160, Sortable: true},
			{ID: "hours", Title: "Hours", Width: 180, Align: ui.End, Sortable: true},
		}, 2, func(row, col int) {
			if col == 0 {
				ui.Text(c, fmt.Sprintf("Model %d", row)).Height(28)
				return
			}
			ui.Text(c, fmt.Sprintf("%d.0 h", row+1)).Height(28)
		}, table.Options{
			Label:                 "Ranking",
			ReduceMotion:          true,
			HideSortColumnSurface: true,
		}).Height(160)
	}, 380, 200)

	header, ok := tt.AccessByRole(ui.RoleColumnHeader, "Hours")
	row, rowOK := tt.Find("1.0 h")
	if !ok || !rowOK {
		t.Fatal("missing sorted column header or cell")
	}
	want := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: tok.Surface.Canvas.A}
	for _, y := range []float32{header.Bounds.Y + header.Bounds.H/2, row.Y + row.H/2} {
		got := tt.Image().RGBAAt(int(header.Bounds.X+4), int(y))
		if got != want {
			t.Fatalf("HideSortColumnSurface still painted sorted column tint at y=%v: got=%v want=%v", y, got, want)
		}
	}
}
