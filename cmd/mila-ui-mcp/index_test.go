package main

import "testing"

func TestIndexSummaryOmitsEmptyText(t *testing.T) {
	for _, summary := range []string{"", "Package sample "} {
		if got := indexSummary("ui/sample", summary); got != "" {
			t.Errorf("indexSummary(%q) = %q, want empty text", summary, got)
		}
	}
}
