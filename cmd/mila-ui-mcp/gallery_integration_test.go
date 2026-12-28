package main

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

func TestExplicitGalleryPurposesAreSearchable(t *testing.T) {
	source := checkout(t)
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct {
		code, key string
		queries   []string
	}{
		{"TurnChanges-01", "turnChangesPurpose", []string{"caller-ordered", "原位展开精简 Diff"}},
		{"FloatInput-01", "floatInputPurpose", []string{"top-border notch", "顶边真缺口"}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			got := catalog.byCode[strings.ToLower(tc.code)]
			for locale, purpose := range map[string]string{"en": got.purpose, "zh-Hans": got.purposeLocal} {
				data, err := fs.ReadFile(source, "internal/gallery/locales/"+locale+".json")
				if err != nil {
					t.Fatal(err)
				}
				messages, err := decodeMessages(data, locale)
				if err != nil {
					t.Fatal(err)
				}
				if want := messages[tc.key]; want == "" || purpose != want {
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
	examples := readTestExampleAsset(checkout(t)).decode()
	if examples.status != "" {
		t.Fatalf("%s: %s", galleryExamplesPath, examples.status)
	}
	if len(c.byCode) != len(examples.forms) {
		t.Errorf("indexed %d codes, want %d", len(c.byCode), len(examples.forms))
	}
	// The compiled Gallery checks the same identity table in its own module.
	data, err := fs.ReadFile(checkout(t), "docs/architecture/catalog-identities.md")
	if err != nil {
		t.Fatal(err)
	}
	identities := string(data)
	for code := range examples.forms {
		f, ok := c.byCode[strings.ToLower(code)]
		if !ok || f.Code != code {
			t.Errorf("MCP lookup for %q returned %q (found %t)", code, f.Code, ok)
			continue
		}
		_, rest, found := strings.Cut(identities, "| `"+f.Code+"` | ")
		row, _, _ := strings.Cut(rest, "\n")
		if !found || !f.hasPage || !strings.Contains(row, fmt.Sprintf("| `%s` | %d |", f.id, f.page)) {
			t.Errorf("%s: ID %q and page %d (present %t) do not match the identity table", f.Code, f.id, f.page, f.hasPage)
			continue
		}
		for _, route := range []string{f.id, fmt.Sprint(f.page)} {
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
