package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTableDetailsCacheHitCountsOnlyLookups(t *testing.T) {
	row := modelUsage{uncachedInput: 3, cacheRead: 1, cacheWrite: 2, output: 4}
	if row.metric("tokens") != 10 || row.metric("hit") != 25 {
		t.Fatal("writes and output count toward total usage only")
	}
	row.cacheRead = 0
	if row.metric("hit") != 0 {
		t.Fatal("a measured miss must be zero")
	}
	row.uncachedInput = 0
	if !math.IsNaN(row.metric("hit")) {
		t.Fatal("a model without lookups has no cache hit rate")
	}
}

func TestTableDetailsKeepUsagePairsTogether(t *testing.T) {
	d := (&tableFamily{}).details(0)
	d.open.Replace("aurora")
	tt := newGalleryTester(t, func() { renderDetailTable(d, false) }, 1080, 420, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasExactText("10.6 M") || !tt.HasExactText("42.9%") {
		t.Fatalf("summary disagrees with the breakdown: %v", tt.Texts())
	}
	bounds := func(role ui.AccessRole, name string) ui.Rect {
		t.Helper()
		n, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %q in %v", name, tt.Texts())
		}
		return n.Bounds
	}
	text := func(name string) ui.Rect { return bounds(ui.RoleText, name) }
	for _, width := range []float32{1080, 480, 1080} {
		tt.Resize(width, 420)
		tt.Advance(time.Second)
		name, next := bounds(ui.RoleButton, "Aurora"), bounds(ui.RoleButton, "Relay")
		first, last := text("未缓存输入"), text("3.20 M")
		sessions := text("102 个会话")
		if first.X <= name.X || first.X >= name.X+name.W || first.Y < name.Y+name.H || last.Y+last.H > next.Y {
			t.Fatalf("details detached from model: %v %v %v", name, first, last)
		}
		if (last.Y > first.Y+1) != (width == 480) || sessions.X+sessions.W > width {
			t.Fatalf("unexpected flow at %.0f: %v %v %v", width, first, last, sessions)
		}
		for _, pair := range [][2]string{{"未缓存输入", "4.10 M"}, {"缓存读取", "3.08 M"}, {"缓存写入", "0.22 M"}, {"输出", "3.20 M"}} {
			label, value := text(pair[0]), text(pair[1])
			gap := value.X - label.X - label.W
			if gap < 0 || gap > 10 || math.Abs(float64(label.Y-value.Y)) > 1 || value.X+value.W >= sessions.X {
				t.Fatalf("%s and %s lost their grouping: %v %v %v", pair[0], pair[1], label, value, sessions)
			}
		}
	}
}

func TestTableDetailsSortsMetricsAndRetainsIndependentPanels(t *testing.T) {
	d := (&tableFamily{}).details(0)
	tt := newGalleryTester(t, func() { renderDetailTable(d, false) }, 880, 420, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	top := func(label string) float32 {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q in %v", label, tt.Texts())
		}
		return r.Y
	}
	mustClick(t, tt, "Orbit")
	tt.Advance(time.Second)
	if d.open.PeekLen() != 2 || !tt.HasText("5.20 M") || !tt.HasText("1.90 M") || !tt.HasExactText("Uncached input") || !tt.HasExactText("179 sessions") {
		t.Fatalf("incomplete breakdown: %v", tt.Texts())
	}
	for _, descending := range []bool{false, true} {
		mustClick(t, tt, "Multiplier")
		tt.Advance(time.Second)
		if order := d.order.Peek(); order.Column != "multiplier" || order.Descending != descending {
			t.Fatalf("sort = %+v", order)
		}
		if (top("Atlas Pro") > top("Orbit")) != descending {
			t.Fatal("rows did not follow the sort")
		}
		if top("Atlas Pro") >= top("5.20 M") || top("Orbit") >= top("1.90 M") {
			t.Fatal("a breakdown moved above its record")
		}
		if top("Relay") <= max(top("Orbit"), top("Edge Mini")) || !tt.HasText("—") {
			t.Fatal("missing multiplier should sort last in both directions")
		}
	}
	d.open.Clear()
	tt.Advance(time.Second)
	if tt.HasText("5.20 M") || tt.HasText("1.90 M") {
		t.Fatal("collapse all left a panel open")
	}
	mustClick(t, tt, "Edge Mini")
	tt.Advance(time.Second)
	if !tt.HasExactText("0.00 M") {
		t.Fatal("known zero cache writes lost")
	}
}

func TestTableDetailsRowLookupAllocFree(t *testing.T) {
	var got modelUsage
	if n := testing.AllocsPerRun(50, func() {
		for _, id := range modelUsageIDs {
			got = usageByID(id)
			if got.id != id {
				t.Fatalf("lookup %q returned %q", id, got.id)
			}
		}
	}); n != 0 {
		t.Fatalf("row lookup allocated %v times", n)
	}
}
