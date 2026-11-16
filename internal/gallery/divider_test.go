package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDividerConsumerActionsAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.Dividers.demo(3, false, false)
	tt := ui.NewTester(func(c *ui.Context) { renderDivider(c, 3, d, false) }, 400, 300)
	tt.SetLocale("en")
	mustClick(t, tt, "Show earlier activity")
	if !d.Expanded {
		t.Fatal("history did not expand")
	}
	if s.Dividers.demo(3, true, false).Expanded || s.Dividers.demo(3, false, true).Expanded {
		t.Fatal("action escaped its instance")
	}
	mustClick(t, tt, "Hide earlier activity")
	if d.Expanded {
		t.Fatal("history did not collapse")
	}
	d.Align = "end"
	if !strings.Contains(dividerUsage(3, d, "en"), "Align: divider.End") {
		t.Fatal("usage lost alignment")
	}
	for i := range dividerIDs {
		entry, ok := LookupCatalogID(dividerIDs[i])
		if !ok || entry.Index != 722+i || entry.NavigationModule != "分隔线" || browserUsage[entry.Doc] == "" {
			t.Fatalf("missing form %d", i)
		}
	}
}

func TestDividerEventsExpandTheirOwnSummary(t *testing.T) {
	for _, index := range []int{4, 5} {
		t.Run(dividerIDs[index], func(t *testing.T) {
			var family dividerFamily
			d := family.demo(index, false, false)
			tt := ui.NewTester(func(c *ui.Context) { renderDivider(c, index, d, false) }, 360, 360)
			tt.SetLocale("en")
			mustClick(t, tt, "View summary")
			if !d.Expanded || family.demo(index, true, false).Expanded || family.demo(index, false, true).Expanded {
				t.Fatal("summary action did not stay in its own example")
			}
			if _, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "Summary")); !ok {
				t.Fatal("expanded summary is missing")
			}
			mustClick(t, tt, "Hide summary")
			if d.Expanded {
				t.Fatal("summary did not collapse")
			}
			d.Align = "end"
			usage := dividerUsage(index, d, "en")
			if !strings.Contains(usage, "Align: divider.End") || !strings.Contains(usage, "Variant: button.Quiet") {
				t.Fatal("source does not match the quiet aligned action")
			}
			if index == 5 && (!strings.Contains(usage, "Inset: true") || !strings.Contains(usage, "Action: renderSummaryAction")) {
				t.Fatal("source lost the inset action layout")
			}
		})
	}
}
