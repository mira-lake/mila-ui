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
