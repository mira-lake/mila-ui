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
		if !found || !strings.HasPrefix(row, f.EnglishName+" | [Usage](") {
			t.Errorf("%s: English name %q does not match the identity table row %q", f.Code, f.EnglishName, row)
			continue
		}
		hits := catalogReferences(*c, "#components/"+f.Code)
		if len(hits) != 1 || hits[0].Code != f.Code {
			t.Errorf("%s: cannot resolve canonical form route", f.Code)
		}
	}
	for _, retired := range []string{"#components/86", "#components/0", "#components/button", "#components/menubar-basic"} {
		if hits := catalogReferences(*c, retired); len(hits) != 0 {
			t.Errorf("retired route %q unexpectedly resolved to %+v", retired, hits)
		}
	}
	for _, slug := range []string{"shell-layout", "shell-layout-mac", "shell-layout-web", "file-tree-icons", "button-hold-archive", "86"} {
		if _, err := c.guide(slug); err == nil {
			t.Errorf("retired target %q unexpectedly resolved a guide", slug)
		}
	}
}

func TestSplitPackageExample(t *testing.T) {
	ex, err := sharedCheckoutCatalog(t).example("ui/split")
	if err != nil || len(ex.Examples) == 0 || !strings.Contains(ex.Examples[0], "split.Layout(") {
		t.Fatalf("expected split.Layout in first package example, got %d examples, err=%v", len(ex.Examples), err)
	}
}
