package main

import (
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

func sampleCatalog() fstest.MapFS {
	return fstest.MapFS{
		"ui/sample/doc.go": {Data: []byte("// Package sample renders a sample.\npackage sample\n")},
		"internal/gallery/catalog.go": {Data: []byte(`package gallery
import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Sample-01", EnglishName: "Sample", Name: "Sample", Topic: "sample", Guide: "sample",
		ID: "sample", Index: 4, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls"}
var navigationEnglishNames = map[string]string{"Controls": "Controls"}
var catalogModules = []catalogModule{{"Controls", "Samples", "samples", strings.Fields("Sample-01")}}
`)},
		"internal/gallery/locales/zh-Hans.json": {Data: []byte(`{"catalog_sample_name":"样本","catalog_sample_purpose":"示意用途"}`)},
		"internal/gallery/locales/en.json":      {Data: []byte(`{"catalog_sample_purpose":"First"}`)},
		galleryExamplesPath:                     {Data: []byte(`{"Sample-01":["one()"]}`)},
		componentGuidesDir + "/sample.md": {Data: []byte(
			"---\npackages: [\"ui/sample\"]\n---\n\n# Sample (`ui/sample`)\n\nInitial guide body.\n",
		)},
	}
}

func TestCatalogCacheRefreshesWhenSizeAndModTimeMatch(t *testing.T) {
	source := sampleCatalog()
	file := source["internal/gallery/locales/en.json"]
	file.ModTime = time.Unix(100, 0)
	var cache catalogCache
	first, err := cache.read(source)
	if err != nil {
		t.Fatal(err)
	}
	file.Data = []byte(`{"catalog_sample_purpose":"Other"}`)
	second, err := cache.read(source)
	if err != nil {
		t.Fatal(err)
	}
	if second == first || second.byCode["sample-01"].purpose != "Other" {
		t.Fatal("cache did not refresh after a same-size edit with unchanged modtime")
	}
}

type catalogTestFS struct {
	fstest.MapFS
	reads   map[string]int
	blocked string
}

func (f *catalogTestFS) ReadFile(name string) ([]byte, error) {
	f.reads[name]++
	if name == f.blocked {
		return nil, fs.ErrPermission
	}
	return f.MapFS.ReadFile(name)
}

func (f *catalogTestFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == f.blocked {
		return nil, fs.ErrPermission
	}
	return f.MapFS.ReadDir(name)
}

func TestCatalogCacheReusesOneBuildPerSession(t *testing.T) {
	source := &catalogTestFS{MapFS: sampleCatalog(), reads: map[string]int{}}
	var a, b catalogCache
	read := func(cache *catalogCache) *componentCatalog {
		t.Helper()
		catalog, err := cache.read(source)
		if err != nil {
			t.Fatal(err)
		}
		return catalog
	}
	first := read(&a)
	for path := range source.MapFS {
		if n := source.reads[path]; n != 1 {
			t.Errorf("cold reads of %s = %d, want 1", path, n)
		}
	}
	if read(&a) != first || read(&b) == first {
		t.Fatal("each session should reuse its own catalog")
	}

	source.MapFS["ui/sample/doc.go"].Data = []byte("// Package sample renders an input.\npackage sample\n")
	if got := read(&a).packages.byPath["ui/sample"].doc; got != "Package sample renders an input." {
		t.Fatalf("edited package documentation = %q", got)
	}
	first = read(&a)
	// A test file and a directory without a public package do not enter the catalog.
	source.MapFS["ui/sample/unused_test.go"] = &fstest.MapFile{Data: []byte("invalid")}
	source.MapFS["ui/nested/child/other.go"] = &fstest.MapFile{Data: []byte("package nested")}
	if read(&a) != first {
		t.Fatal("unrelated files invalidated the catalog")
	}
	source.MapFS["ui/nested/child/doc.go"] = &fstest.MapFile{Data: []byte("// Package nested contains examples.\npackage nested")}
	if pkg := read(&a).packages.byPath["ui/nested/child"]; pkg.summary != "Package nested contains examples." {
		t.Fatalf("new package summary = %q", pkg.summary)
	}
	delete(source.MapFS, "ui/nested/child/doc.go")
	if _, present := read(&a).packages.byPath["ui/nested/child"]; present {
		t.Fatal("removed package is still present")
	}

	// Moving identical source bytes changes the available Gallery source paths.
	source.MapFS["internal/gallery/moved.go"] = source.MapFS["internal/gallery/catalog.go"]
	delete(source.MapFS, "internal/gallery/catalog.go")
	if _, err := a.read(source); err == nil {
		t.Fatal("expected the missing Gallery source reference to fail")
	}
	source.MapFS["internal/gallery/catalog.go"] = source.MapFS["internal/gallery/moved.go"]
	delete(source.MapFS, "internal/gallery/moved.go")
	first = read(&a)

	// Editing only a Markdown guide file invalidates the cached catalog immediately.
	source.MapFS[componentGuidesDir+"/sample.md"].Data = []byte(
		"---\npackages: [\"ui/sample\"]\n---\n\n# Sample (`ui/sample`)\n\nUpdated guide body.\n",
	)
	updated := read(&a)
	if updated == first {
		t.Fatal("editing a guide markdown file did not invalidate the catalog cache")
	}
	doc, ok := updated.guides.valid("sample")
	if !ok || doc.Markdown != "# Sample (`ui/sample`)\n\nUpdated guide body." {
		t.Fatalf("updated guide = %+v (ok=%v)", doc, ok)
	}
}
