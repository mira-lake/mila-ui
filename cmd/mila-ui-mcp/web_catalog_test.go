package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteWebCatalogMatchesCatalogAndSkillIndex(t *testing.T) {
	source := checkout(t)
	catalog := sharedCheckoutCatalog(t)

	var out bytes.Buffer
	if err := writeWebCatalog(&out, source); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	for _, leaked := range []string{"/home/", "/Users/", "file://"} {
		if strings.Contains(raw, leaked) {
			t.Errorf("web catalog export leaked host path %q", leaked)
		}
	}

	var got webCatalogExport
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Modules) != len(catalog.modules) {
		t.Fatalf("modules = %d, want %d", len(got.Modules), len(catalog.modules))
	}
	if len(got.Packages) != len(catalog.packages.byPath) {
		t.Fatalf("packages = %d, want %d", len(got.Packages), len(catalog.packages.byPath))
	}

	seenCodes := make(map[string]bool, len(catalog.byCode))
	seenSlugs := make(map[string]bool, len(got.Modules))
	for i, mod := range got.Modules {
		wantMod := catalog.modules[i]
		if mod.Group != wantMod.group || mod.Name != wantMod.name {
			t.Errorf("module %d = (%q, %q), want (%q, %q)", i, mod.Group, mod.Name, wantMod.group, wantMod.name)
		}
		if mod.Slug == "" || seenSlugs[mod.Slug] {
			t.Errorf("invalid or duplicate module slug %q", mod.Slug)
		}
		seenSlugs[mod.Slug] = true
		if len(mod.Forms) != len(wantMod.forms) {
			t.Fatalf("module %s forms = %d, want %d", mod.Slug, len(mod.Forms), len(wantMod.forms))
		}
		for j, f := range mod.Forms {
			want := wantMod.forms[j]
			if f.Code != want.Code || f.Name != want.EnglishName {
				t.Errorf("form %s = %q, want (%s, %q)", f.Code, f.Name, want.Code, want.EnglishName)
			}
			if seenCodes[f.Code] {
				t.Errorf("duplicate form code %q", f.Code)
			}
			seenCodes[f.Code] = true
			if len(f.Packages) == 0 || (want.Package != "" && (len(f.Packages) != 1 || f.Packages[0] != want.Package)) {
				t.Errorf("form %s packages = %v, want [%s]", f.Code, f.Packages, want.Package)
			}
		}
	}
	if len(seenCodes) != len(catalog.byCode) {
		t.Errorf("exported %d unique forms, want %d", len(seenCodes), len(catalog.byCode))
	}

	for _, pkg := range got.Packages {
		wantSummary := indexSummary(pkg.Path, catalog.packages.byPath[pkg.Path].summary)
		if pkg.Summary != wantSummary {
			t.Errorf("package %s summary = %q, want %q", pkg.Path, pkg.Summary, wantSummary)
		}
	}
}

func TestWebCatalogFlagLeavesPublicMCPToolsUnchanged(t *testing.T) {
	want := []string{
		"search_components",
		"get_component_guide",
		"get_component_api",
		"get_component_example",
		"list_theme_tokens",
	}
	if len(toolDefinitions) != len(want) {
		t.Fatalf("MCP tool count = %d, want %d", len(toolDefinitions), len(want))
	}
	for i, name := range want {
		if toolDefinitions[i].Name != name {
			t.Errorf("tool[%d] = %q, want %q", i, toolDefinitions[i].Name, name)
		}
	}
}
