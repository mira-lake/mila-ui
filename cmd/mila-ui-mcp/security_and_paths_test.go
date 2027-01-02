package main

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func TestPackageExampleHandlesEmptySnapshotSources(t *testing.T) {
	snapshot := gallerySnapshot{
		Modules: []snapshotModule{{
			Group:  "Inputs",
			Module: "Sample",
			Slug:   "sample",
			Forms: []snapshotForm{{
				Code:        "Sample-01",
				EnglishName: "Sample",
				Name:        "Sample",
				Topic:       "sample",
				Guide:       "sample",
				SourcePath:  "ui/sample/sample.go",
				Sources:     nil,
			}},
		}},
	}
	snapBytes, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	exBytes, err := json.Marshal(map[string][]string{
		"Sample-01": {`sample.Run()`},
	})
	if err != nil {
		t.Fatal(err)
	}
	source := fstest.MapFS{
		"ui/sample/doc.go":  {Data: []byte("// Package sample provides sample controls.\npackage sample\n// Run does work.\nfunc Run() {}\n")},
		gallerySnapshotPath: {Data: snapBytes},
		galleryExamplesPath: {Data: exBytes},
	}

	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatalf("readCatalog: %v", err)
	}
	ex, err := catalog.example("ui/sample")
	if err != nil {
		t.Fatalf("catalog.example(ui/sample): %v", err)
	}
	if len(ex.Examples) != 1 || ex.Examples[0] != "sample.Run()" {
		t.Fatalf("unexpected examples: %+v", ex)
	}
}

func TestGetComponentAPIRejectsExcludedSubdirectories(t *testing.T) {
	source := fstest.MapFS{
		"ui/sample/doc.go":          {Data: []byte("package sample\nfunc Public() {}\n")},
		"ui/sample/internal/doc.go": {Data: []byte("package internal\nfunc Secret() {}\n")},
		"ui/sample/testdata/doc.go": {Data: []byte("package testdata\nfunc Fixture() {}\n")},
		"ui/sample/.hidden/doc.go":  {Data: []byte("package hidden\nfunc Hidden() {}\n")},
		"ui/sample/_skip/doc.go":    {Data: []byte("package skip\nfunc Ignored() {}\n")},
		"x/internal/doc.go":         {Data: []byte("package internal\nfunc SecretX() {}\n")},
	}
	srv := server{source: source, version: "test"}
	for _, pkg := range []string{
		"ui/sample/internal",
		"ui/sample/testdata",
		"ui/sample/.hidden",
		"ui/sample/_skip",
		"x/internal",
		"ui/sample/internal/doc.go",
	} {
		t.Run(pkg, func(t *testing.T) {
			res, rpcErr := srv.callTool("get_component_api", json.RawMessage(`{"pkg":`+mustQuote(t, pkg)+`}`))
			if rpcErr == nil {
				t.Fatalf("get_component_api(%q) succeeded with res=%+v, want invalid params error", pkg, res)
			}
		})
	}
}

func TestCrossToolDocAndGuidePathNormalization(t *testing.T) {
	source := checkout(t)

	// get_component_api must accept doc_path values returned by search_components/get_component_example.
	var api packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"ui/button/doc.go"}`, &api)
	if api.Package != "ui/button" {
		t.Fatalf("get_component_api(ui/button/doc.go) package = %q, want ui/button", api.Package)
	}

	// get_component_guide must accept guide_paths values and bare <slug>.md names.
	for _, target := range []string{"references/components/button.md", "button.md"} {
		t.Run(target, func(t *testing.T) {
			var res componentGuideResult
			readToolResult(t, source, "get_component_guide", `{"target":`+mustQuote(t, target)+`}`, &res)
			if len(res.Guides) != 1 || res.Guides[0].Slug != "button" {
				t.Fatalf("get_component_guide(%q) = %+v, want single button guide", target, res)
			}
		})
	}

	// Path traversal or arbitrary directories must remain rejected.
	srv := server{source: source, version: "test"}
	for _, bad := range []string{
		"../../README.md",
		"references/components/../button.md",
		"references/components/sub/button.md",
		"docs/components/button.md",
	} {
		res, rpcErr := srv.callTool("get_component_guide", json.RawMessage(`{"target":`+mustQuote(t, bad)+`}`))
		if rpcErr != nil {
			continue
		}
		tr, ok := res.(toolResult)
		if !ok || !tr.IsError {
			t.Fatalf("get_component_guide(%q) unexpectedly succeeded: %+v", bad, res)
		}
	}
}

func TestCatalogSearchWhitespaceQueryAndDecodeObjectTrailingTokens(t *testing.T) {
	catalog := sharedCheckoutCatalog(t)
	got := catalog.search(searchArguments{Query: "   \t\n  ", Limit: 10})
	if len(got) != 0 {
		t.Fatalf("whitespace search returned %d results, want 0", len(got))
	}

	var out struct {
		A int `json:"a"`
	}
	err := decodeObject(json.RawMessage(`{"a":1} {"b":2}`), &out, "")
	if err == nil {
		t.Fatal("decodeObject accepted trailing JSON object")
	}
	if !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("unexpected trailing-object error: %v", err)
	}
	if err := decodeObject(json.RawMessage(`{"a":1} extra`), &out, ""); err == nil {
		t.Fatal("decodeObject accepted trailing garbage token")
	}
}

func mustQuote(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
