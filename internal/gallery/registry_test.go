package gallery

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestRegistryIdentityAndCompatibility(t *testing.T) {
	ids := map[string]bool{}
	indices := map[int]bool{}
	topicSlug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	for _, entry := range Catalog() {
		if entry.ID == "" || ids[entry.ID] || indices[entry.Index] {
			t.Fatalf("duplicate/empty registration: %s %d", entry.ID, entry.Index)
		}
		ids[entry.ID] = true
		indices[entry.Index] = true
		if entry.Purpose == "" || entry.Topic == "" || entry.ShortName == "" || !entry.hasRenderer() {
			t.Fatalf("incomplete registration %s", entry.ID)
		}
		if !topicSlug.MatchString(entry.Topic) {
			t.Fatalf("invalid topic slug: %s -> %s", entry.ID, entry.Topic)
		}
		if entry.Guide == "" || !topicSlug.MatchString(entry.Guide) {
			t.Fatalf("missing or invalid guide slug: %s (%s) -> %q", entry.Code, entry.ID, entry.Guide)
		}
		if _, ok := agentGuideFallbackPackages[entry.Guide]; !ok {
			t.Fatalf("guide slug %q for %s (%s) is not in the canonical slug set", entry.Guide, entry.Code, entry.ID)
		}
		if entry.Measure > MeasureWide || entry.frame > insetFrame {
			t.Fatalf("invalid frame/measure %s", entry.ID)
		}
		isDesignFoundation := strings.HasPrefix(entry.Code, "DesignFoundation-")
		if isDesignFoundation {
			if entry.readingSections == nil || entry.sections != nil {
				t.Fatalf("reading page %s must set readingSections only", entry.Code)
			}
		} else {
			if entry.readingSections != nil {
				t.Fatalf("non-whitelisted form %s (%s) must not use readingSections", entry.Code, entry.ID)
			}
			if entry.sections == nil {
				t.Fatalf("ordinary form %s (%s) missing typed sections", entry.Code, entry.ID)
			}
		}
		s := New()
		if entry.readingSections != nil {
			seen := map[string]bool{}
			sections := entry.readingSections(s)
			if len(sections) == 0 {
				t.Fatalf("empty reading document: %s", entry.ID)
			}
			for _, section := range sections {
				if section.ID == "" || section.Title == "" || section.Body == nil || seen[section.ID] {
					t.Fatalf("invalid/duplicate reading section %s in %s", section.ID, entry.ID)
				}
				seen[section.ID] = true
			}
		}
		if entry.sections != nil {
			seen := map[string]bool{}
			detail := entry.sections(s)
			if len(detail.Stages) == 0 {
				t.Fatalf("empty stages in document: %s", entry.ID)
			}
			for _, stage := range detail.Stages {
				if stage.ID == "" || stage.Title == "" || stage.Preview == nil || seen[stage.ID] {
					t.Fatalf("invalid/duplicate stage %s in %s", stage.ID, entry.ID)
				}
				seen[stage.ID] = true
			}
		}
		s.RestoreBrowserLocation("#components/" + entry.ID)
		if s.Mode != "" || s.Page != entry.Index {
			t.Fatalf("stable ID route %s", entry.ID)
		}
		s.RestoreBrowserLocation(fmt.Sprintf("#components/%d", entry.Index))
		if s.Mode != "" || s.Page != entry.Index {
			t.Fatal("legacy route changed")
		}
		s.Close()
	}
	if len(indices) != PageCount() {
		t.Fatal("discoverable count lost entries")
	}
	if _, ok := indices[223]; ok {
		t.Fatal("retired page remains discoverable")
	}
	if _, ok := LookupCatalogPage(223); ok || !indices[227] {
		t.Fatal("sparse page lookup did not match the current numeric indices")
	}
	// Registration source order is not the public numeric identity or routing.
	original := append([]CatalogEntry(nil), catalogEntries...)
	expected := map[int]string{}
	for _, entry := range original {
		expected[entry.Index] = entry.ID
	}
	defer func() { catalogEntries = original }()
	for i, j := 0, len(catalogEntries)-1; i < j; i, j = i+1, j-1 {
		catalogEntries[i], catalogEntries[j] = catalogEntries[j], catalogEntries[i]
	}
	for _, e := range Catalog() {
		if catalogEntry(e.Index).ID != expected[e.Index] {
			t.Fatal("physical row order changed routing")
		}
	}
}

func (e CatalogEntry) hasRenderer() bool {
	return e.customRender != nil || e.sections != nil
}
