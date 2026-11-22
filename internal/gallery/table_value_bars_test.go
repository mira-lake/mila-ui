package gallery

import (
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

	// Let entrance finish cleanly.
	tt.Advance(1200 * time.Millisecond)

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
	for _, want := range []string{"table.ValueBarScale", "table.ValueBarCell", "table.ValueBarOptions", "table.ValueBarAccent"} {
		if !strings.Contains(code, want) {
			t.Fatalf("copyable usage missing %q:\n%s", want, code)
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
	compactTT.Advance(1200 * time.Millisecond)
	if !compactTT.HasText("Claude Sonnet 4") || !compactTT.HasText("142.6") {
		t.Fatal("compact preview missing expected rows")
	}
}
