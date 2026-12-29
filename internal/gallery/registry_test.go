package gallery

import (
	"regexp"
	"strings"
	"testing"
)

func TestRegistryIdentityAndCompatibility(t *testing.T) {
	keys := map[string]bool{}
	codes := map[string]bool{}
	topicSlug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	for _, entry := range Catalog() {
		if entry.key == "" || keys[entry.key] || entry.Code == "" || codes[entry.Code] {
			t.Fatalf("duplicate/empty registration: %s %s", entry.Code, entry.key)
		}
		keys[entry.key] = true
		codes[entry.Code] = true
		if entry.Purpose == "" || entry.Topic == "" || entry.ShortName == "" || !entry.hasRenderer() {
			t.Fatalf("incomplete registration %s", entry.Code)
		}
		if !topicSlug.MatchString(entry.Topic) {
			t.Fatalf("invalid topic slug: %s -> %s", entry.Code, entry.Topic)
		}
		if entry.Guide == "" || !topicSlug.MatchString(entry.Guide) {
			t.Fatalf("missing or invalid guide slug: %s (%s) -> %q", entry.Code, entry.key, entry.Guide)
		}
		if _, ok := agentGuideFallbackPackages[entry.Guide]; !ok {
			t.Fatalf("guide slug %q for %s (%s) is not in the canonical slug set", entry.Guide, entry.Code, entry.key)
		}
		if entry.Measure > MeasureWide || entry.frame > insetFrame {
			t.Fatalf("invalid frame/measure %s", entry.Code)
		}
		isDesignFoundation := strings.HasPrefix(entry.Code, "DesignFoundation-")
		if isDesignFoundation {
			if entry.readingSections == nil || entry.sections != nil {
				t.Fatalf("reading page %s must set readingSections only", entry.Code)
			}
		} else {
			if entry.readingSections != nil {
				t.Fatalf("non-whitelisted form %s (%s) must not use readingSections", entry.Code, entry.key)
			}
			if entry.sections == nil {
				t.Fatalf("ordinary form %s (%s) missing typed sections", entry.Code, entry.key)
			}
		}
		s := New()
		if entry.readingSections != nil {
			seen := map[string]bool{}
			sections := entry.readingSections(s)
			if len(sections) == 0 {
				t.Fatalf("empty reading document: %s", entry.Code)
			}
			for _, section := range sections {
				if section.ID == "" || section.Title == "" || section.Body == nil || seen[section.ID] {
					t.Fatalf("invalid/duplicate reading section %s in %s", section.ID, entry.Code)
				}
				seen[section.ID] = true
			}
		}
		if entry.sections != nil {
			seen := map[string]bool{}
			detail := entry.sections(s)
			if len(detail.Stages) == 0 {
				t.Fatalf("empty stages in document: %s", entry.Code)
			}
			for _, stage := range detail.Stages {
				if stage.ID == "" || stage.Title == "" || stage.Preview == nil || seen[stage.ID] {
					t.Fatalf("invalid/duplicate stage %s in %s", stage.ID, entry.Code)
				}
				seen[stage.ID] = true
			}
		}
		s.RestoreBrowserLocation("#components/" + entry.Code)
		if s.Mode != "" || s.Code != entry.Code {
			t.Fatalf("canonical code route %s", entry.Code)
		}
		s.Close()
	}
	if len(codes) != PageCount() {
		t.Fatal("discoverable count lost entries")
	}
	// Retired numeric pages and entry slugs are not resolved.
	for _, retired := range []string{"0", "86", "223", "227", "button", "foundation"} {
		if _, ok := LookupCatalogCode(retired); ok {
			t.Fatalf("retired locator %q remained resolvable", retired)
		}
	}
	// Registration source order does not alter canonical order, slots, or identities.
	reversed := make([]*CatalogEntry, len(catalogEntries))
	for i := range catalogEntries {
		entry := catalogEntries[len(catalogEntries)-1-i]
		entry.slot = -1
		entry.NavigationGroup = ""
		entry.NavigationModule = ""
		entry.NavigationOrder = 0
		reversed[i] = &entry
	}
	reorganized := organizeCatalog(reversed)
	if len(reorganized) != len(catalogEntries) {
		t.Fatalf("reorganized len = %d, want %d", len(reorganized), len(catalogEntries))
	}
	for i, want := range catalogEntries {
		got := reorganized[i]
		if got.Code != want.Code || got.key != want.key || got.slot != want.slot ||
			got.NavigationGroup != want.NavigationGroup || got.NavigationModule != want.NavigationModule ||
			got.NavigationOrder != want.NavigationOrder {
			t.Fatalf("reorganized[%d] = (%s, %s, slot=%d, %s/%s #%d), want (%s, %s, slot=%d, %s/%s #%d)",
				i, got.Code, got.key, got.slot, got.NavigationGroup, got.NavigationModule, got.NavigationOrder,
				want.Code, want.key, want.slot, want.NavigationGroup, want.NavigationModule, want.NavigationOrder)
		}
	}
}

func (e CatalogEntry) hasRenderer() bool {
	return e.customRender != nil || e.sections != nil
}
