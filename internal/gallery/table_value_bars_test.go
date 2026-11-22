package gallery

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableValueBarsSortingReplayAndEmptyStates(t *testing.T) {
	d := (&tableFamily{}).valueBarsDemo(false, false)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(12).Children(func() { renderValueBarTable(c, d, false) })
	}, 960, 520)

	// Default order: descending by active hours, measured zero before unknown.
	if d.Sort != defaultValueBarSort {
		t.Fatalf("initial sort = %+v, want %+v", d.Sort, defaultValueBarSort)
	}
	if d.Rows[0].ID != "claude-sonnet" || d.Rows[len(d.Rows)-2].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("unexpected default ranking: first=%s secondLast=%s last=%s", d.Rows[0].ID, d.Rows[len(d.Rows)-2].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Frame 0 exposes exact values (including cost) to assistive technology while animating visually.
	if _, ok := tt.Access("142.6"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact hours 142.6")
	}
	if _, ok := tt.Access("$64.20"); !ok {
		t.Fatal("frame 0 accessibility tree missing exact cost $64.20")
	}

	// Let entrance finish cleanly.
	tt.Advance(4000 * time.Millisecond)

	// Display-only ranking table does not select rows or add row-selection shading on click.
	if d.List.Selection != nil || d.List.Selected != nil {
		t.Fatalf("display-only Table-03 should not enable row selection: selection=%v selected=%v", d.List.Selection, d.List.Selected)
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
	if d.Sort.Column != "hours" || d.Sort.Descending {
		t.Fatalf("expected ascending hours sort, got %+v", d.Sort)
	}
	if d.Rows[0].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("ascending sort failed to keep measured zero first and unknown last: first=%s last=%s", d.Rows[0].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Sorting by Cost uses real numeric values while keeping unknown last.
	mustClick(t, tt, "估算费用")
	if d.Sort.Column != "cost" || d.Rows[0].ID != "codex-mini" || d.Rows[len(d.Rows)-1].ID != "local-llama" {
		t.Fatalf("cost sort unexpected: sort=%+v first=%s last=%s", d.Sort, d.Rows[0].ID, d.Rows[len(d.Rows)-1].ID)
	}

	// Replay entrance increments generation without disturbing sort.
	beforeGen := d.EntranceGen
	mustClick(t, tt, "重播入场")
	if d.EntranceGen != beforeGen+1 {
		t.Fatalf("replay did not advance entrance generation: before=%d after=%d", beforeGen, d.EntranceGen)
	}

	// Default ranking button restores default descending hours order.
	mustClick(t, tt, "默认排行")
	if d.Sort != defaultValueBarSort || d.Rows[0].ID != "claude-sonnet" {
		t.Fatalf("reset ranking failed: sort=%+v first=%s", d.Sort, d.Rows[0].ID)
	}

	// Empty state retains headers and disables replay.
	d.Empty = true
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
	d := &valueBarTableDemo{
		Rows:       slices.Clone(rows),
		source:     slices.Clone(rows),
		Sort:       ui.SortOrder{Column: "cost", Descending: false},
		sorted:     ui.SortOrder{},
		Reduced:    true,
		DurationMs: defaultValueBarDurationMs,
		StaggerMs:  defaultValueBarStaggerMs,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderValueBarTable(c, d, false)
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
	d.Sort = ui.SortOrder{Column: "hours", Descending: true}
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
	if !ok || entry.ID != "table-value-bars" || entry.Index != 782 {
		t.Fatalf("Table-03 registration mismatch: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-03")
	tt := ui.NewTester(s.View, 1100, 820)
	if s.Tables.ValueBarsForm == nil || !tt.HasText("模型消耗排行") {
		t.Fatal("Table-03 route did not render")
	}

	d := s.Tables.ValueBarsForm
	code := valueBarTableCode(d)
	for _, want := range []string{
		"table.ValueBarScale",
		"table.ValueBarCell",
		"table.ValueBarOptions",
		"table.ValueBarAccent",
		"table.ValueBarEntranceProgress",
		"EntranceKey: entranceKey",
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
	if allocs := testing.AllocsPerRun(10, func() { valueBarTableCode(d) }); allocs != 0 {
		t.Fatalf("cached usage code allocates %v", allocs)
	}

	// Compact preview and English locale render cleanly.
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Model usage ranking") || !tt.HasText("Active hours") {
		t.Fatal("English locale labels missing on Table-03")
	}

	compactTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		renderValueBarTable(c, s.Tables.valueBarsDemo(true, false), true)
	}, 420, 260)
	compactTT.Advance(4000 * time.Millisecond)
	if !compactTT.HasText("Claude Sonnet 4") || !compactTT.HasText("142.6") {
		t.Fatal("compact preview missing expected rows")
	}
}
