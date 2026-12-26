package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/gallery/locales"
)

func TestExplicitGalleryPurposesAreSearchable(t *testing.T) {
	source := checkout(t)
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct {
		code, key string
		queries   []string
	}{
		{"TurnChanges-01", "turnChangesPurpose", []string{"caller-ordered", "原位展开精简 Diff"}},
		{"Input-10", "floatInputPurpose", []string{"top-border notch", "顶边真缺口"}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			entry, ok := gallery.LookupCatalogCode(tc.code)
			if !ok || entry.PurposeKey != tc.key {
				t.Fatalf("Gallery purpose key = %q, want %q", entry.PurposeKey, tc.key)
			}
			got := catalog.byCode[strings.ToLower(tc.code)]
			for locale, purpose := range map[string]string{"en": got.purpose, "zh-Hans": got.purposeLocal} {
				if want := locales.Catalog.Format(locale, entry.PurposeKey, nil); purpose != want {
					t.Errorf("%s purpose = %q, want %q", locale, purpose, want)
				}
			}
			for _, query := range tc.queries {
				var hits []form
				readToolResult(t, source, "search_components", fmt.Sprintf(`{"query":%q,"limit":20}`, query), &hits)
				if !slices.ContainsFunc(hits, func(hit form) bool { return hit.Code == tc.code }) {
					t.Errorf("search_components(%q) did not find %s", query, tc.code)
				}
			}
		})
	}
}

func TestGalleryRoutes(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, f := range c.byCode {
		entry, ok := gallery.LookupCatalogCode(f.Code)
		if !ok || f.id != entry.ID || !f.hasPage || f.page != entry.Index {
			t.Errorf("%s: got %q/%d (page present %t), want %q/%d", f.Code, f.id, f.page, f.hasPage, entry.ID, entry.Index)
			continue
		}
		for _, route := range []string{entry.ID, fmt.Sprint(entry.Index)} {
			hits := catalogReferences(*c, "#components/"+route)
			if len(hits) != 1 || hits[0].Code != f.Code {
				t.Errorf("%s: cannot resolve %q", f.Code, route)
			}
		}
	}
	for _, id := range []string{"shell-layout", "shell-layout-mac", "shell-layout-web", "file-tree-icons"} {
		if _, err := c.guide(id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestSplitPackageExample(t *testing.T) {
	ex, err := sharedCheckoutCatalog(t).example("ui/split")
	if err != nil || len(ex.Examples) == 0 || !strings.Contains(ex.Examples[0], "split.Layout(") {
		t.Fatalf("expected split.Layout in first package example, got %d examples, err=%v", len(ex.Examples), err)
	}
}
