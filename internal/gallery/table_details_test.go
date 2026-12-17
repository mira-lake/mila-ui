package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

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
	if d.open.PeekLen() != 2 || !tt.HasText("5.20 M") || !tt.HasText("1.90 M") {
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
