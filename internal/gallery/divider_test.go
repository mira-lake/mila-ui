package gallery

import (
	"fmt"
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
	for _, index := range []int{4} {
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
		})
	}
}

func TestDividerInsetSummaryPopover(t *testing.T) {
	for _, width := range []int{360, 640} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var family dividerFamily
			d := family.demo(5, false, false)
			tt := ui.NewTester(func(c *ui.Context) { renderDivider(c, 5, d, false) }, width, 360)
			tt.SetLocale("en")
			trigger, ok := tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.HasPopup != ui.PopupDialog || trigger.Expanded {
				t.Fatalf("closed summary trigger semantics: %+v", trigger)
			}
			before, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "EventAfter"))
			if !ok {
				t.Fatal("missing transcript after the divider")
			}
			mustClick(t, tt, "View summary")
			popup, ok := tt.AccessByRole(ui.RoleDialog, "Review summary")
			if !ok || !d.SummaryOpen || d.Expanded {
				t.Fatal("summary did not open in its anchored popup")
			}
			trigger, ok = tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.HasPopup != ui.PopupDialog || !trigger.Expanded {
				t.Fatalf("open summary trigger semantics: %+v", trigger)
			}
			if popup.Bounds.X < 0 || popup.Bounds.Y < 0 || popup.Bounds.X+popup.Bounds.W > float32(width) || popup.Bounds.Y+popup.Bounds.H > 360 {
				t.Fatalf("popup escaped the viewport: %+v", popup.Bounds)
			}
			after, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "EventAfter"))
			if !ok || before.Bounds != after.Bounds {
				t.Fatal("opening the popup moved the transcript")
			}
			if family.demo(5, true, false).SummaryOpen || family.demo(5, false, true).SummaryOpen {
				t.Fatal("opening the popup affected another presentation")
			}
			d.Align = "end"
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok {
				t.Fatal("alignment change replaced the popup anchor")
			}
			tt.Key(0, ui.KeyEscape)
			if d.SummaryOpen || !tt.Focused("View summary") {
				t.Fatal("Escape did not close the popup and return trigger focus")
			}
			trigger, ok = tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.Expanded {
				t.Fatal("dismissed summary trigger remained expanded")
			}
			mustClick(t, tt, "View summary")
			mustClick(t, tt, "Close summary")
			if d.SummaryOpen || !tt.Focused("View summary") {
				t.Fatal("close action did not return trigger focus")
			}
			mustClick(t, tt, "View summary")
			tt.ClickAt(1, 1)
			if d.SummaryOpen {
				t.Fatal("outside press left the popup open")
			}
			usage := dividerUsage(5, d, "en")
			if !strings.Contains(usage, "surface.Popover") || !strings.Contains(usage, "model.SummaryOpen") || strings.Contains(usage, "if model.Expanded") {
				t.Fatal("copied source still describes an inline summary")
			}
		})
	}
}
