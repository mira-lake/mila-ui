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
