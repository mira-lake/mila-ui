package mila

import (
	"strings"
	"testing"
)

func TestSelectFilteringPreservesAllFields(t *testing.T) {
	choice := SelectOption{ID: "Provider-X", Label: "中文 Kimi", Group: "Models", Description: "Long context"}
	for _, query := range []string{"", "   ", "PROVIDER-X", "  KIMI ", "中文", "models", "CONTEXT", "x 中文"} {
		if !selectMatch(choice, strings.ToLower(strings.TrimSpace(query))) {
			t.Fatalf("query %q no longer matches its supplied option", query)
		}
	}
	if selectMatch(choice, "absent") {
		t.Fatal("unrelated option matched")
	}
	if allocs := testing.AllocsPerRun(100, func() { selectMatch(choice, "") }); allocs != 0 {
		t.Fatalf("unfiltered choice creates search text: %g allocations", allocs)
	}
}
