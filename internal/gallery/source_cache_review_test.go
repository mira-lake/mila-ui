package gallery

import (
	"github.com/mira-lake/mila-ui/ui/status"
	"strings"
	"testing"
)

func TestEarlierFamilySourceSnippetsDoNotAllocateWhenUnchanged(t *testing.T) {
	var sel selectDemo
	sel.Query = "open"
	beforeSelect := selectCode(1, &sel, "zh-Hans")
	sel.Query = "claude"
	sel.Single = "claude"
	if allocs := testing.AllocsPerRun(50, func() { selectCode(1, &sel, "zh-Hans") }); allocs != 0 {
		t.Fatalf("selectCode allocated on interactive query/selection change: %g", allocs)
	}
	sel.Disabled = true
	if after := selectCode(1, &sel, "zh-Hans"); after == beforeSelect || !strings.Contains(after, "Disabled: true") {
		t.Fatal("selectCode did not invalidate on setting change")
	}

	var sw switchDemo
	beforeSwitch := switchCode(9, &sw, "zh-Hans")
	sw.Values[0] = !sw.Values[0]
	if allocs := testing.AllocsPerRun(50, func() { switchCode(9, &sw, "zh-Hans") }); allocs != 0 {
		t.Fatalf("switchCode allocated on interactive value toggle: %g", allocs)
	}
	sw.Reduced = true
	if after := switchCode(9, &sw, "zh-Hans"); after == beforeSwitch || !strings.Contains(after, "ReduceMotion: true") {
		t.Fatal("switchCode did not invalidate on setting change")
	}

	var cb checkboxDemo
	beforeCheck := checkboxCode(4, &cb, "zh-Hans")
	cb.Values[0] = !cb.Values[0]
	if allocs := testing.AllocsPerRun(50, func() { checkboxCode(4, &cb, "zh-Hans") }); allocs != 0 {
		t.Fatalf("checkboxCode allocated on interactive value toggle: %g", allocs)
	}
	cb.Reversed = true
	if after := checkboxCode(4, &cb, "zh-Hans"); after == beforeCheck {
		t.Fatal("checkboxCode did not invalidate on reversed setting change")
	}

	tc := newTaskChecklists().Standard
	beforeChecklist := checklistDemoCode(&tc, "zh-Hans", false)
	tc.LastID = "copy"
	if allocs := testing.AllocsPerRun(50, func() { checklistDemoCode(&tc, "zh-Hans", false) }); allocs != 0 {
		t.Fatalf("checklistDemoCode allocated on action feedback update: %g", allocs)
	}
	tc.States[1] = status.StatusDone
	if after := checklistDemoCode(&tc, "zh-Hans", false); after == beforeChecklist {
		t.Fatal("checklistDemoCode did not invalidate on task state change")
	}
}
