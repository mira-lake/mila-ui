package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableValueBarsSortingReplayAndEmptyStates(t *testing.T) {
	d := (&tableFamily{}).valueBarsDemo(false, false)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderValueBarTable(d, false) })
	}, 960, 520)

	// Default order: descending by active hours, measured zero before unknown.
	if d.Sort.Peek() != defaultValueBarSort {
		t.Fatalf("initial sort = %+v, want %+v", d.Sort.Peek(), defaultValueBarSort)
	}
	if d.Rows[0].ID != "claude-sonnet" || d.Rows[len(d.Rows)-2].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("unexpected default ranking: first=%s secondLast=%s last=%s", d.Rows[0].ID, d.Rows[len(d.Rows)-2].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Frame 0 exposes exact values (including cost) to assistive technology while animating visually.
	if _, ok := tt.AccessNamed("142.6"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact hours 142.6")
	}
	if _, ok := tt.AccessNamed("$64.20"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact cost $64.20")
	}

	// Let entrance finish cleanly.
	tt.Advance(4000 * time.Millisecond)

	// Display-only ranking table does not select rows or add row-selection shading on click.
	for _, a := range tt.AccessAll() {
		if a.Selectable || a.Selected || a.Multiselectable {
			t.Fatalf("unexpected selected row: %+v", a)
		}
	}
	rowRect, ok := tt.Find("Claude Sonnet 4")
	if !ok {
		t.Fatal("missing first row label")
	}
	beforeRowPx := tt.Image().RGBAAt(int(rowRect.X)-10, int(rowRect.Y+rowRect.H/2))
	mustClick(t, tt, "Claude Sonnet 4")
	afterRowPx := tt.Image().RGBAAt(int(rowRect.X)-10, int(rowRect.Y+rowRect.H/2))
	if afterRowPx != beforeRowPx {
		t.Fatalf("clicking a display-only row added selection shading: before=%v after=%v", beforeRowPx, afterRowPx)
	}

	// Clicking Active hours toggles to ascending: measured 0.0 h first, unknown still last!
	mustClick(t, tt, "活跃时长")
	if d.Sort.Peek().Column != "hours" || d.Sort.Peek().Descending {
		t.Fatalf("expected ascending hours sort, got %+v", d.Sort)
	}
	if d.Rows[0].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("ascending sort failed to keep measured zero first and unknown last: first=%s last=%s", d.Rows[0].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Sorting by Cost uses real numeric values while keeping unknown last.
	mustClick(t, tt, "估算费用")
	if d.Sort.Peek().Column != "cost" || d.Rows[0].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("cost sort unexpected: sort=%+v first=%s last=%s", d.Sort.Peek(), d.Rows[0].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Replay entrance increments generation without disturbing sort.
	beforeGen := d.EntranceGen.Peek()
	mustClick(t, tt, "重播入场")
	if d.EntranceGen.Peek() != beforeGen+1 {
		t.Fatalf("replay did not advance entrance generation: before=%d after=%d", beforeGen, d.EntranceGen.Peek())
	}

	// Default ranking button restores default descending hours order.
	mustClick(t, tt, "默认排行")
	if d.Sort.Peek() != defaultValueBarSort || d.Rows[0].ID != "claude-sonnet" {
		t.Fatalf("reset ranking failed: sort=%+v first=%s", d.Sort.Peek(), d.Rows[0].ID)
	}

	// Empty state retains headers and disables replay.
	d.Empty.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "活跃时长"); !ok {
		t.Fatal("empty state dropped column headers")
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "重播入场"); !ok || !a.Disabled {
		t.Fatalf("replay button should be disabled when empty: %+v ok=%v", a, ok)
	}
}

func TestTableValueBarsNegativeAndNonfiniteConsistency(t *testing.T) {
	rows := []valueBarRow{
		{ID: "neg", Name: "Negative", Hours: -5, HoursKnown: true, TokensM: -1, TokensKnown: true, CostUSD: -1.0, CostKnown: true},
		{ID: "pos", Name: "Positive", Hours: 10, HoursKnown: true, TokensM: 2, TokensKnown: true, CostUSD: 5.0, CostKnown: true},
		{ID: "inf", Name: "Infinite", Hours: math.Inf(1), HoursKnown: true, TokensM: math.Inf(-1), TokensKnown: true, CostUSD: math.Inf(1), CostKnown: true},
		{ID: "zero", Name: "Zero", Hours: 0, HoursKnown: true, TokensM: 0, TokensKnown: true, CostUSD: 0, CostKnown: true},
	}
	d := newValueBarTableDemo()
	d.source = slices.Clone(rows)
	d.Sort.Set(ui.SortOrder{Column: "cost"})
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		renderValueBarTable(d, false)
	}, 960, 420)

	// Ascending cost: zero (0), positive (5), then negative & infinite last in stable source order.
	wantAsc := []string{"zero", "pos", "neg", "inf"}
	for i, id := range wantAsc {
		if d.Rows[i].ID != id {
			t.Fatalf("asc row[%d] = %s, want %s (all=%v)", i, d.Rows[i].ID, id, []string{d.Rows[0].ID, d.Rows[1].ID, d.Rows[2].ID, d.Rows[3].ID})
		}
	}
	// Rendered cells must never print negative or infinite currency/metric values.
	for _, bad := range []string{"$-1.00", "$+Inf", "+Inf", "-5.0", "-1.0"} {
		if tt.HasText(bad) {
			t.Fatalf("invalid observation leaked into rendered cells: found %q in %v", bad, tt.Texts())
		}
	}

	// Descending hours: positive (10), zero (0), then negative & infinite still last in stable source order.
	d.Sort.Set(ui.SortOrder{Column: "hours", Descending: true})
	tt.Frame()
	wantDesc := []string{"pos", "zero", "neg", "inf"}
	for i, id := range wantDesc {
		if d.Rows[i].ID != id {
			t.Fatalf("desc row[%d] = %s, want %s", i, d.Rows[i].ID, id)
		}
	}
}

func TestTableValueBarsRouteCatalogLocaleAndUsageCode(t *testing.T) {
	entry, ok := LookupCatalogCode("Table-03")
	if !ok || entry.ID != "table-value-bars" || entry.Index != 784 {
		t.Fatalf("Table-03 registration mismatch: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-03")
	tt := newGalleryTester(t, s.View, 1100, 820)
	if s.Tables.ValueBarsForm == nil || !tt.HasText("模型消耗排行") {
		t.Fatal("Table-03 route did not render")
	}

	detail := s.tableValueBarsSections()
	code := detail.resolveCode()
	if detail.BuildCode != nil || code != compiledExample("Table-03") {
		t.Fatal("Table-03 expected static compiled example")
	}
	for _, want := range []string{
		"table.ValueBarScale",
		"table.ValueBarCell",
		"table.ValueBarOptions",
		"table.ValueBarAccent",
		"table.ValueBarEntranceProgress",
		"EntranceKey: model.EntranceKey.Get",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("copyable usage missing %q:\n%s", want, code)
		}
	}
	for _, forbidden := range []string{"renderModelCell", "renderOptionalCostCell"} {
		if strings.Contains(code, forbidden) {
			t.Fatalf("copyable usage still references undefined helper %q:\n%s", forbidden, code)
		}
	}
	if n := strings.Count(code, "RowIndex:    positions.Peek()[row.ID]"); n != 3 {
		t.Fatalf("expected three metrics sharing one row index, got %d", n)
	}

	// Compact preview and English locale render cleanly.
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Model usage ranking") || !tt.HasText("Active hours") {
		t.Fatal("English locale labels missing on Table-03")
	}

	compactTT := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		renderValueBarTable(s.Tables.valueBarsDemo(true, false), true)
	}, 420, 260)
	compactTT.Advance(4000 * time.Millisecond)
	if !compactTT.HasText("Claude Sonnet 4") || !compactTT.HasText("142.6") {
		t.Fatal("compact preview missing expected rows")
	}
}

func TestTableValueBarReplayOnlyPaintsAndStops(t *testing.T) {
	d := newValueBarTableDemo()
	tt := newGalleryTester(t, func() { renderValueBarTable(d, false) }, 960, 520)
	tt.Advance(4 * time.Second)
	mustClick(t, tt, "重播入场")
	tt.Advance(100 * time.Millisecond)
	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured || after.Painted == before.Painted {
		t.Fatalf("replay made %d, measured %d, painted %d", after.Made-before.Made, after.Measured-before.Measured, after.Painted-before.Painted)
	}
	d.Reduced.Set(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("reduced motion retained %d stagger timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || !tt.HasText("142.6") {
		t.Fatal("reduced ranking did not settle to the exact readout")
	}
}

func TestTableValueBarReplayUsesVisibleSortOrder(t *testing.T) {
	d := newValueBarTableDemo()
	d.source = make([]valueBarRow, 700)
	for i := range d.source {
		id := fmt.Sprintf("item-%03d", i)
		value := float64(1000 - i)
		d.source[i] = valueBarRow{ID: id, Name: id, Hours: value, HoursKnown: true, TokensM: value, TokensKnown: true, CostUSD: value, CostKnown: true}
	}
	d.Rows = slices.Clone(d.source)
	d.DurationMs.Set(100)
	d.StaggerMs.Set(300)
	tt := newGalleryTester(t, func() { renderValueBarTable(d, false) }, 960, 520)
	tt.Advance(3 * time.Second)
	mustClick(t, tt, "活跃时长")
	tt.Advance(time.Second)
	if d.Rows[0].ID != "item-699" || d.Rows[1].ID != "item-698" {
		t.Fatal("expected the reversed order")
	}
	d.Empty.Set(true)
	tt.Frame()
	if tt.HasText("item-699") {
		t.Fatal("empty ranking retained data rows")
	}
	d.Empty.Set(false)
	tt.Frame()
	tt.Advance(3 * time.Second)
	first := d.Rows[0].ID
	second := d.Rows[1].ID
	requireGalleryRowInView(t, tt, ui.RoleTable, first)
	requireGalleryRowInView(t, tt, ui.RoleTable, second)
	// During a replay only the first row has finished before the second
	// row's stagger. Sample all animated columns at their real cell bounds.
	pixels := func(name string) []byte {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleRow, name)
		head, found := tt.AccessByRole(ui.RoleColumnHeader, "活跃时长")
		end, right := tt.AccessByRole(ui.RoleColumnHeader, "估算费用")
		if !ok || !found || !right {
			t.Fatalf("missing metric bounds for %q", name)
		}
		return galleryRegionPixels(tt, int(head.Bounds.X), int(row.Bounds.Y)+1, int(end.Bounds.X+end.Bounds.W), int(row.Bounds.Y+row.Bounds.H)-1)
	}
	settledFirst, settledSecond := pixels(first), pixels(second)
	before := tt.Stats()
	d.replay()
	tt.Frame()
	tt.Advance(160 * time.Millisecond)
	if !slices.Equal(pixels(first), settledFirst) || slices.Equal(pixels(second), settledSecond) {
		t.Fatal("replay did not stagger the two leading rows in the current order")
	}
	tt.Advance(3 * time.Second)
	if !slices.Equal(pixels(second), settledSecond) || tt.Stats().Made != before.Made || tt.Timers() != 0 {
		t.Fatal("ranking replay did not settle on the same mounted rows")
	}
}

func TestTableValueBarCostCellRTLAlignmentAndZeroDrawWork(t *testing.T) {
	inkSpanX := func(tt *ui.Tester) (minX, maxX int) {
		img := tt.Image()
		bg := img.RGBAAt(img.Bounds().Dx()/2, 0)
		minX, maxX = img.Bounds().Max.X, -1
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if img.RGBAAt(x, y) != bg {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		return minX, maxX
	}

	measureSpan := func(cost float64, hasOverride bool, dirOverride ui.Direction, windowRTL bool) (int, int) {
		gen := ui.NewSignal("g0")
		tt := newGalleryTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			box := ui.Box().Style(style.Width(200), style.Height(30))
			if hasOverride {
				box.Direction(dirOverride)
			}
			box.Children(func() {
				renderValueBarCostCell(cost, true, table.ValueBarEntranceOptions{EntranceKey: gen.Get})
			})
		}, 200, 30, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		if windowRTL {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Frame()
		return inkSpanX(tt)
	}

	cases := []struct {
		name        string
		hasOverride bool
		dirOverride ui.Direction
		windowRTL   bool
		expectLeft  bool
	}{
		{name: "ltr", expectLeft: false},
		{name: "window-rtl", windowRTL: true, expectLeft: true},
		{name: "subtree-rtl", hasOverride: true, dirOverride: ui.RightToLeft, expectLeft: true},
		{name: "subtree-ltr-in-rtl", hasOverride: true, dirOverride: ui.LeftToRight, windowRTL: true, expectLeft: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			zMin, zMax := measureSpan(0, tc.hasOverride, tc.dirOverride, tc.windowRTL)
			cMin, cMax := measureSpan(4.82, tc.hasOverride, tc.dirOverride, tc.windowRTL)
			if cMax < cMin || zMax < zMin {
				t.Fatalf("missing painted ink: zero=[%d..%d] cost=[%d..%d]", zMin, zMax, cMin, cMax)
			}
			if tc.expectLeft {
				if cMax >= 100 {
					t.Errorf("RTL cost cell painted on right half [%d..%d], want aligned near left edge like zero [%d..%d]", cMin, cMax, zMin, zMax)
				}
			} else if cMin <= 100 {
				t.Errorf("LTR cost cell painted on left half [%d..%d], want aligned near right edge like zero [%d..%d]", cMin, cMax, zMin, zMax)
			}
			if math.Abs(float64(cMin-zMin)) > 2 || math.Abs(float64(cMax-zMax)) > 2 {
				t.Errorf("cost cell span [%d..%d] drifted from zero cell span [%d..%d]", cMin, cMax, zMin, zMax)
			}
		})
	}

	t.Run("dynamic-direction-and-zero-draw-work", func(t *testing.T) {
		var bareCell ui.Element
		bareTT := newGalleryTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(style.Width(200), style.Height(30)).Children(func() {
				bareCell = ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(26), style.Align(style.Center), style.Justify(style.End))
			})
		}, 200, 30, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		bareTT.SetDirection(ui.RightToLeft)
		bareTT.Frame()
		baseAllocs := testing.AllocsPerRun(20, func() {
			bareCell.Repaint()
			bareTT.Frame()
		})

		gen := ui.NewSignal("g0")
		var cell ui.Element
		tt := newGalleryTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(style.Width(200), style.Height(30)).Children(func() {
				cell = renderValueBarCostCell(64.20, true, table.ValueBarEntranceOptions{EntranceKey: gen.Get})
			})
		}, 200, 30, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		ltrMin, ltrMax := inkSpanX(tt)
		if ltrMin <= 100 {
			t.Fatalf("initial LTR span = [%d..%d], want right half", ltrMin, ltrMax)
		}
		beforeLTR := tt.Stats()
		ltrAllocs := testing.AllocsPerRun(20, func() {
			cell.Repaint()
			tt.Frame()
		})
		afterLTR := tt.Stats()
		if afterLTR.Painted <= beforeLTR.Painted {
			t.Fatal("LTR cell.Repaint did not repaint cost cell")
		}
		if afterLTR.Made != beforeLTR.Made || afterLTR.Measured != beforeLTR.Measured || afterLTR.Arranged != beforeLTR.Arranged ||
			afterLTR.Shaped != beforeLTR.Shaped || afterLTR.Bindings != beforeLTR.Bindings {
			t.Fatalf("LTR cost cell repaint did extra work: made=%d measured=%d arranged=%d shaped=%d bindings=%d",
				afterLTR.Made-beforeLTR.Made, afterLTR.Measured-beforeLTR.Measured, afterLTR.Arranged-beforeLTR.Arranged,
				afterLTR.Shaped-beforeLTR.Shaped, afterLTR.Bindings-beforeLTR.Bindings)
		}
		if ltrAllocs > baseAllocs {
			t.Errorf("LTR cost cell repaint allocated %.1f allocs/run, bare baseline %.1f (Draw must not shape or allocate)", ltrAllocs, baseAllocs)
		}

		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		rtlMin, rtlMax := inkSpanX(tt)
		if rtlMax >= 100 {
			t.Errorf("after switching to RTL span = [%d..%d], want left half", rtlMin, rtlMax)
		}

		// Warm RTL repaints must shape zero times, run zero bindings, and avoid Draw-time allocations.
		before := tt.Stats()
		costAllocs := testing.AllocsPerRun(20, func() {
			cell.Repaint()
			tt.Frame()
		})
		after := tt.Stats()
		if after.Painted <= before.Painted {
			t.Fatal("RTL cell.Repaint did not repaint cost cell")
		}
		if after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged ||
			after.Shaped != before.Shaped || after.Bindings != before.Bindings {
			t.Fatalf("cost cell repaint did extra work: made=%d measured=%d arranged=%d shaped=%d bindings=%d",
				after.Made-before.Made, after.Measured-before.Measured, after.Arranged-before.Arranged,
				after.Shaped-before.Shaped, after.Bindings-before.Bindings)
		}
		if costAllocs > baseAllocs {
			t.Errorf("RTL cost cell repaint allocated %.1f allocs/run, bare baseline %.1f (Draw must not shape or allocate)", costAllocs, baseAllocs)
		}

		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		backMin, backMax := inkSpanX(tt)
		if backMin <= 100 {
			t.Fatalf("after switching back to LTR span = [%d..%d], want right half", backMin, backMax)
		}
	})
}

func TestTableValueBarCostCellReshapesOnLocaleAndUIFamilyChange(t *testing.T) {
	inkSpanX := func(tt *ui.Tester) (minX, maxX int) {
		img := tt.Image()
		bg := img.RGBAAt(img.Bounds().Dx()/2, 0)
		minX, maxX = img.Bounds().Max.X, -1
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if img.RGBAAt(x, y) != bg {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		return minX, maxX
	}

	renderRefSpan := func(uiFamily, locale string) (int, int) {
		gen := ui.NewSignal("g0")
		mounted := ui.NewSignal(false)
		var ctx *ui.Context
		tt := newGalleryTester(t, func() {
			ctx = ui.Current()
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Show(mounted, func() {
				ui.Box().Style(style.Width(200), style.Height(30)).Children(func() {
					renderValueBarCostCell(64.20, true, table.ValueBarEntranceOptions{EntranceKey: gen.Get})
				})
			})
		}, 200, 30, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		sys := ctx.TextSystem()
		sys.SetUIFamily(uiFamily)
		t.Cleanup(func() { sys.SetUIFamily("") })
		tt.SetLocale(locale)
		mounted.Set(true)
		tt.Frame()
		return inkSpanX(tt)
	}

	gen := ui.NewSignal("g0")
	mounted := ui.NewSignal(false)
	var ctx *ui.Context
	var cell ui.Element
	builds := 0
	tt := newGalleryTester(t, func() {
		ctx = ui.Current()
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Show(mounted, func() {
			builds++
			ui.Box().Style(style.Width(200), style.Height(30)).Children(func() {
				cell = renderValueBarCostCell(64.20, true, table.ValueBarEntranceOptions{EntranceKey: gen.Get})
			})
		})
	}, 200, 30, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	sys := ctx.TextSystem()
	if sys == nil {
		t.Fatal("expected non-nil TextSystem")
	}
	sys.SetUIFamily("sans-serif")
	t.Cleanup(func() { sys.SetUIFamily("") })
	tt.SetLocale("zh-Hans")
	mounted.Set(true)
	tt.Frame()

	// 1. Same-direction locale change with identical text and font must reshape outside Draw
	// without triggering a full view rebuild.
	buildsBefore := builds
	genBefore := sys.Generation()
	madeBefore := sys.LayoutsMade()
	tt.SetLocale("ja")
	tt.Frame()
	if sys.Generation() <= genBefore {
		t.Fatalf("SetLocale did not advance TextSystem generation: %d -> %d", genBefore, sys.Generation())
	}
	if builds != buildsBefore {
		t.Fatalf("locale switch rebuilt view %d -> %d", buildsBefore, builds)
	}
	if got := sys.LayoutsMade() - madeBefore; got != 1 {
		t.Fatalf("same-direction locale switch reshaped %d layouts, want 1", got)
	}

	// 2. Combining SetUIFamily with a same-direction SetLocale must reshape outside Draw
	// and match a freshly mounted layout for the new family/locale.
	beforeMin, beforeMax := inkSpanX(tt)
	beforeW := beforeMax - beforeMin
	buildsBefore = builds
	genBefore = sys.Generation()
	madeBefore = sys.LayoutsMade()
	sys.SetUIFamily("monospace")
	tt.SetLocale("en")
	tt.Frame()
	if sys.Generation() <= genBefore {
		t.Fatalf("SetUIFamily+SetLocale did not advance TextSystem generation: %d -> %d", genBefore, sys.Generation())
	}
	if builds != buildsBefore {
		t.Fatalf("SetUIFamily+SetLocale rebuilt view %d -> %d", buildsBefore, builds)
	}
	if got := sys.LayoutsMade() - madeBefore; got != 1 {
		t.Fatalf("SetUIFamily+SetLocale reshaped %d layouts, want 1", got)
	}
	afterMin, afterMax := inkSpanX(tt)
	afterW := afterMax - afterMin
	refMin, refMax := renderRefSpan("monospace", "en")
	refW := refMax - refMin
	if math.Abs(float64(afterW-refW)) > 1 {
		t.Fatalf("SetUIFamily+SetLocale(monospace, en) ink width = %d [%d..%d], want reference %d [%d..%d] (sans-serif was %d)",
			afterW, afterMin, afterMax, refW, refMin, refMax, beforeW)
	}
	if refW != beforeW && afterW == beforeW {
		t.Fatalf("SetUIFamily+SetLocale(monospace, en) kept stale sans-serif width %d (want %d)", afterW, refW)
	}

	// Subsequent steady repaints must not reshape again.
	madeSteady := sys.LayoutsMade()
	cell.Repaint()
	tt.Frame()
	if got := sys.LayoutsMade() - madeSteady; got != 0 {
		t.Fatalf("steady repaint after SetUIFamily+SetLocale reshaped %d layouts, want 0", got)
	}
}
