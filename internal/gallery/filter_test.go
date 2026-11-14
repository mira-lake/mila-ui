package gallery

import "testing"

func TestFilterCatalogLocalizesByStableSlug(t *testing.T) {
	for code, want := range map[string]string{"Filter-01": "Edit a flat set of field conditions.", "Filter-02": "Edit conditions in a narrow sidebar."} {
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
