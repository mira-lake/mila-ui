package gallery

import (
	"github.com/mira-lake/mila-ui/ui/status"
	"strings"
	"testing"
)

func TestEarlierFamilySourceSnippetsDoNotAllocateWhenUnchanged(t *testing.T) {
	sel := newSelectDemo(1, false)
	sel.Query.Set("open")
	beforeSelect := selectCode(1, &sel, "zh-Hans")
	sel.Query.Set("claude")
	sel.Single.Set("claude")
	if allocs := testing.AllocsPerRun(50, func() { selectCode(1, &sel, "zh-Hans") }); allocs != 0 {
		t.Fatalf("selectCode allocated on interactive query/selection change: %g", allocs)
	}
	sel.Disabled.Set(true)
	if after := selectCode(1, &sel, "zh-Hans"); after == beforeSelect || !strings.Contains(after, ".Disabled(true)") {
		t.Fatal("selectCode did not invalidate on setting change")
	}

	sw := newSwitchDemo(9, "cache")
	beforeSwitch := switchCode(9, &sw, "zh-Hans")
	sw.Values[0].Set(!sw.Values[0].Peek())
	if allocs := testing.AllocsPerRun(50, func() { switchCode(9, &sw, "zh-Hans") }); allocs != 0 {
		t.Fatalf("switchCode allocated on interactive value toggle: %g", allocs)
	}
	sw.Reduced.Set(true)
	if after := switchCode(9, &sw, "zh-Hans"); after == beforeSwitch || !strings.Contains(after, "theme.WithReducedMotion(") {
		t.Fatal("switchCode did not invalidate on setting change")
	}

	cb := newCheckboxFamily().Forms[4]
	beforeCheck := checkboxCode(4, &cb, "zh-Hans")
	cb.Values[0].Set(!cb.Values[0].Peek())
	if allocs := testing.AllocsPerRun(50, func() { checkboxCode(4, &cb, "zh-Hans") }); allocs != 0 {
		t.Fatalf("checkboxCode allocated on interactive value toggle: %g", allocs)
	}
	cb.Reversed.Set(true)
	if after := checkboxCode(4, &cb, "zh-Hans"); after == beforeCheck {
		t.Fatal("checkboxCode did not invalidate on reversed setting change")
	}

	tc := newTaskChecklists().Standard
	beforeChecklist := checklistDemoCode(&tc, "zh-Hans", false)
	tc.LastID.Set("copy")
	if allocs := testing.AllocsPerRun(50, func() { checklistDemoCode(&tc, "zh-Hans", false) }); allocs != 0 {
		t.Fatalf("checklistDemoCode allocated on action feedback update: %g", allocs)
	}
	tc.setCurrent(status.StatusDone)
	if after := checklistDemoCode(&tc, "zh-Hans", false); after == beforeChecklist {
		t.Fatal("checklistDemoCode did not invalidate on task state change")
	}
}
