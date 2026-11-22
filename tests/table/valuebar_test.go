package table_test

import (
	"fmt"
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

	// On initial open (frame 0), rows and structure are already in place while
	// bars start from zero width and numbers start counting up smoothly.
	for _, label := range []string{"Top Model", "Mid Model", "Tiny Model", "Zero Model", "Unknown Model", "—"} {
		if !tt.HasText(label) {
			t.Fatalf("missing initial row text %q on first frame", label)
		}
	}
	if tt.HasText("100.0") {
		t.Fatal("expected top readout to count up from 0.0 during entrance rather than starting settled")
	}
	canvas := theme.TokensFor(theme.Theme(false)).Surface.Canvas
	topBounds := mustAccessBounds(t, tt, "bar-top")
	frame0Top := countTintedPixels(tt, topBounds, canvas)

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
	if tt.HasText("100.0") {
		t.Fatal("entrance finished too early at 200ms; expected slower smooth count-up")
	}

	// Settled after entrance completes: bar reaches full width, exact readouts settle, and no frames remain pending.
	tt.Advance(3000 * time.Millisecond)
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
	if afterSortTop < settledTop-4 || !tt.HasText("100.0") {
		t.Fatalf("reordering replayed entrance animation: before=%d afterSort=%d has100=%v", settledTop, afterSortTop, tt.HasText("100.0"))
	}

	// Changing EntranceKey replays entrance cleanly.
	entranceKey = "v2"
	tt.Frame()
	replayedFrame0 := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if replayedFrame0 >= settledTop/2 {
		t.Fatalf("changing EntranceKey did not restart bar from 0: frame0=%d settled=%d", replayedFrame0, settledTop)
	}
	// Turning ReduceMotion on mid-animation snaps immediately to target bar & exact readout.
	reduced = true
	tt.Frame()
	snapped := countTintedPixels(tt, mustAccessBounds(t, tt, "bar-top"), canvas)
	if snapped < settledTop-4 || !tt.HasText("100.0") {
		t.Fatalf("enabling ReduceMotion mid-animation did not snap to target: got=%d want~%d has100=%v", snapped, settledTop, tt.HasText("100.0"))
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
			tok := theme.TokensForAppearance(app)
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

			// Verify zero baseline hairline is distinct from unknown cell on the trailing edge.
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
			if !zeroEdgeHit || unkEdgeHit {
				t.Fatalf("%s: zero vs unknown trailing hairline mismatch: zeroEdgeHit=%v unkEdgeHit=%v", tc.name, zeroEdgeHit, unkEdgeHit)
			}

			// Verify ValueBarEnd anchors on right half and ValueBarStart anchors on left half.
			endLeftPx := img.RGBAAt(int(eb.X)+4, int(eb.Y)+3)
			endRightPx := img.RGBAAt(int(eb.X+eb.W)-6, int(eb.Y)+3)
			startLeftPx := img.RGBAAt(int(sb.X)+6, int(sb.Y)+3)
			startRightPx := img.RGBAAt(int(sb.X+sb.W)-4, int(sb.Y)+3)
			if pixelRGBDiff(endLeftPx, base) >= 8 || pixelRGBDiff(endRightPx, base) < 8 {
				t.Fatalf("%s: ValueBarEnd did not anchor to trailing edge: left=%v right=%v bg=%v", tc.name, endLeftPx, endRightPx, base)
			}
			if pixelRGBDiff(startLeftPx, base) < 8 || pixelRGBDiff(startRightPx, base) >= 8 {
				t.Fatalf("%s: ValueBarStart did not anchor to leading edge: left=%v right=%v bg=%v", tc.name, startLeftPx, startRightPx, base)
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
	tok := theme.TokensForAppearance(app)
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
