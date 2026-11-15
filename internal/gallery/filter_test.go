package gallery

import "testing"

func TestFilterCatalogLocalizesByStableSlug(t *testing.T) {
	for code, want := range map[string]string{
		"Filter-01": "Click a field, then select a finite value to apply an AND filter.",
		"Filter-02": "Wrap readable filter chips and use the same two-step menu in a narrow sidebar.",
		"Filter-03": "Keep fields visible while hovering into an adjacent value submenu.",
	} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatal(code)
		}
		if got := catalogText("en", entry, "purpose"); got != want {
			t.Fatalf("%s English purpose = %q", code, got)
		}
		if got := catalogText("zh-Hans", entry, "purpose"); got == want || got == "" {
			t.Fatalf("%s missing Chinese purpose", code)
		}
	}
}
