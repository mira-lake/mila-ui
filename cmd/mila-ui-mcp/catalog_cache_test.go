package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
		key: "sample", sourceFile: "catalog.go"},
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

func openFixtureRoot(t *testing.T, fixture fstest.MapFS) (fs.FS, string) {
	t.Helper()
	dir := t.TempDir()
	for name, file := range fixture {
		dst := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, file.Data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return openRootSource(root), dir
}

func TestCatalogCacheOpenRootSessionAndInvalidation(t *testing.T) {
	source, dir := openFixtureRoot(t, sampleCatalog())
	var cache catalogCache
	first, err := cache.read(source)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := cache.read(source); err != nil || second != first {
		t.Fatalf("warm hit = %p, %v; want %p", second, err, first)
	}

	call := startCatalogClient(t, source)
	readExample := func() componentExample {
		t.Helper()
		res := call("get_component_example", `{"target":"Sample-01"}`)
		var ex componentExample
		if res.IsError || json.Unmarshal([]byte(res.Content[0].Text), &ex) != nil {
			t.Fatalf("get_component_example: %+v", res)
		}
		return ex
	}
	writeSameMtime := func(rel string, data []byte) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		if int64(len(data)) != info.Size() {
			t.Fatalf("fixture changed the length of %s", rel)
		}
	}

	if ex := readExample(); ex.Overview != "First" {
		t.Fatalf("initial example = %+v", ex)
	}
	writeSameMtime("internal/gallery/locales/en.json", []byte(`{"catalog_sample_purpose":"Other"}`))
	if ex := readExample(); ex.Overview != "Other" {
		t.Fatalf("same-size same-mtime locale edit missed: %+v", ex)
	}

	prev, err := cache.read(source)
	if err != nil {
		t.Fatal(err)
	}
	writeSameMtime(componentGuidesDir+"/sample.md", []byte("---\npackages: [\"ui/sample\"]\n---\n\n# Sample (`ui/sample`)\n\nRevised guide body.\n"))
	if updated, err := cache.read(source); err != nil || updated == prev {
		t.Fatalf("guide-only edit did not refresh catalog: %p vs %p, err=%v", updated, prev, err)
	}
	if res := call("get_component_guide", `{"target":"Sample-01"}`); res.IsError || !strings.Contains(res.Content[0].Text, "Revised guide body.") {
		t.Fatalf("updated guide = %+v", res)
	}

	// Removing guides clears GuidePaths; adding/removing x/ updates dual namespaces.
	if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(componentGuidesDir))); err != nil {
		t.Fatal(err)
	}
	if res := call("get_component_guide", `{"target":"Sample-01"}`); !res.IsError {
		t.Fatalf("expected missing guide error: %+v", res)
	}
	if ex := readExample(); len(ex.GuidePaths) != 0 {
		t.Fatalf("guide_paths after removal = %v", ex.GuidePaths)
	}

	xDoc := filepath.Join(dir, "x", "extra", "doc.go")
	if err := os.MkdirAll(filepath.Dir(xDoc), 0o700); err != nil ||
		os.WriteFile(xDoc, []byte("// Package extra adds an experimental control.\npackage extra\n"), 0o600) != nil {
		t.Fatal("failed to create x/extra")
	}
	if withX, err := cache.read(source); err != nil || !withX.packages.exists("x/extra") {
		t.Fatalf("x/extra missing after adding x/: err=%v", err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "x")); err != nil {
		t.Fatal(err)
	}
	if withoutX, err := cache.read(source); err != nil || withoutX.packages.exists("x/extra") {
		t.Fatalf("x/extra remained after removing x/: err=%v", err)
	}

	// Replacing gallery-examples.json with a directory reports unreadable and recovers.
	assetPath := filepath.Join(dir, filepath.FromSlash(galleryExamplesPath))
	origAsset, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatal(err)
	}
	if os.Remove(assetPath) != nil || os.Mkdir(assetPath, 0o700) != nil {
		t.Fatal("failed to replace example asset with directory")
	}
	if ex := readExample(); ex.AssetStatus != "unreadable" || len(ex.Examples) != 0 {
		t.Fatalf("directory asset = %+v, want unreadable", ex)
	}
	if os.Remove(assetPath) != nil || os.WriteFile(assetPath, origAsset, 0o600) != nil {
		t.Fatal("failed to restore example asset")
	}
	if ex := readExample(); ex.AssetStatus != "" || !slices.Equal(ex.Examples, []string{"one()"}) {
		t.Fatalf("restored asset = %+v", ex)
	}
}

type shortReadOpenOnlyFS struct {
	base   fstest.MapFS
	failAt string
}

func (f *shortReadOpenOnlyFS) Open(name string) (fs.File, error) {
	file, err := f.base.Open(name)
	if err != nil {
		return nil, err
	}
	if dir, ok := file.(fs.ReadDirFile); ok {
		return dir, nil
	}
	return &shortReadFile{File: file, fail: name == f.failAt}, nil
}

type shortReadFile struct {
	fs.File
	fail bool
}

func (f *shortReadFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p[:min(len(p), 7)])
	if f.fail {
		return n, io.ErrUnexpectedEOF
	}
	return n, err
}

type faultReadFileWrapper struct {
	fs.FS
	blocked string
}

func (f *faultReadFileWrapper) ReadFile(name string) ([]byte, error) {
	if name == f.blocked {
		return nil, fs.ErrPermission
	}
	return fs.ReadFile(f.FS, name)
}

type unsortedGuidesFS struct {
	fstest.MapFS
	readDirs map[string]int
}

func (f *unsortedGuidesFS) ReadDir(name string) ([]fs.DirEntry, error) {
	f.readDirs[name]++
	entries, err := f.MapFS.ReadDir(name)
	if err != nil || name != componentGuidesDir {
		return entries, err
	}
	rev := slices.Clone(entries)
	slices.Reverse(rev)
	return rev, nil
}

func TestCatalogCacheStreamParityAndWrapperRespect(t *testing.T) {
	// Open-only FS with 7-byte reads matches cold SHA-256 and recovers from mid-read errors.
	shortFS := &shortReadOpenOnlyFS{base: dualNamespaceFixture()}
	var sc catalogCache
	first, err := sc.read(shortFS)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := sc.read(shortFS); err != nil || second != first {
		t.Fatalf("short-read warm hit = %p, %v; want %p", second, err, first)
	}
	shortFS.failAt = "x/session/doc.go"
	if _, err := sc.read(shortFS); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("mid-read error = %v, want io.ErrUnexpectedEOF", err)
	}
	shortFS.failAt = ""
	if recovered, err := sc.read(shortFS); err != nil || recovered != first {
		t.Fatalf("recovery = %p, %v; want %p", recovered, err, first)
	}

	// Custom ReadFileFS wrapping openRootSource(root) is never bypassed on warm hits.
	rootSrc, _ := openFixtureRoot(t, sampleCatalog())
	wrapped := &faultReadFileWrapper{FS: rootSrc}
	var wc catalogCache
	wFirst, err := wc.read(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	wrapped.blocked = "ui/sample/doc.go"
	if _, err := wc.read(wrapped); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("blocked ReadFileFS error = %v, want fs.ErrPermission", err)
	}
	wrapped.blocked = ""
	if recovered, err := wc.read(wrapped); err != nil || recovered != wFirst {
		t.Fatalf("recovered wrapper = %p, %v; want %p", recovered, err, wFirst)
	}

	// Single-pass walk reads each package dir once and tolerates unsorted guide entries.
	unsorted := &unsortedGuidesFS{MapFS: dualNamespaceFixture(), readDirs: map[string]int{}}
	var uc catalogCache
	uFirst, err := uc.read(unsorted)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkgDir := range []string{"ui/button", "x/session", "x/composer"} {
		if unsorted.readDirs[pkgDir] != 1 {
			t.Errorf("cold ReadDir(%s) = %d, want 1", pkgDir, unsorted.readDirs[pkgDir])
		}
	}
	clear(unsorted.readDirs)
	if uSecond, err := uc.read(unsorted); err != nil || uSecond != uFirst {
		t.Fatalf("unsorted guides warm hit = %p, %v; want %p", uSecond, err, uFirst)
	}
	for _, pkgDir := range []string{"ui/button", "x/session", "x/composer"} {
		if unsorted.readDirs[pkgDir] != 1 {
			t.Errorf("warm ReadDir(%s) = %d, want 1", pkgDir, unsorted.readDirs[pkgDir])
		}
	}
}

func TestCatalogCacheDiskStamps(t *testing.T) {
	_, dir := openFixtureRoot(t, sampleCatalog())
	source := os.DirFS(dir)
	var cache catalogCache
	// Advance only the validation cutoff, keeping filesystem times intact.
	now := time.Now().Add(time.Minute)
	read := func() *componentCatalog {
		t.Helper()
		got, err := cache.readAt(source, now)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := read()
	if read() != first {
		t.Fatal("miss on unchanged files")
	}
	if !cache.verified.code.valid || !cache.verified.guides.valid {
		t.Skip("filesystem lacks a reliable change time")
	}
	if !cache.scratch.code.matches(cache.verified.code) || !cache.scratch.guides.matches(cache.verified.guides) {
		t.Fatal("unchanged checkout did not take the metadata path")
	}
	doc := filepath.Join(dir, "ui/sample/doc.go")
	if err := os.Chtimes(doc, time.Unix(100, 0), time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	if read() != first || cache.verified.code.matches(cache.scratch.code) {
		t.Fatal("touch should update only the stamp")
	}
	if read() != first || !cache.verified.code.matches(cache.scratch.code) {
		t.Fatal("touch did not settle")
	}
	guide := filepath.Join(dir, componentGuidesDir, "sample.md")
	if err := os.WriteFile(guide, append(sampleCatalog()[componentGuidesDir+"/sample.md"].Data, "More detail."...), 0600); err != nil {
		t.Fatal(err)
	}
	updated := read()
	if updated == first || &updated.modules[0] != &first.modules[0] || !cache.verified.code.matches(cache.scratch.code) {
		t.Fatal("guide change should reuse code")
	}
	extra := filepath.Join(dir, "ui/sample/extra.go")
	if err := os.WriteFile(extra, []byte("package sample\nfunc Extra() {}"), 0600); err != nil {
		t.Fatal(err)
	}
	added := read()
	if _, ok := added.packages.byPath["ui/sample"].functions["Extra"]; !ok {
		t.Fatal("new file missed")
	}
	moved := filepath.Join(dir, "ui/sample/moved.go")
	if err := os.Rename(extra, moved); err != nil {
		t.Fatal(err)
	}
	if read() == added {
		t.Fatal("rename missed")
	}
	if err := os.Remove(moved); err != nil {
		t.Fatal(err)
	}
	if _, ok := read().packages.byPath["ui/sample"].functions["Extra"]; ok {
		t.Fatal("deleted file retained")
	}
	if err := os.WriteFile(doc, []byte("// Package sample changed.\npackage sample\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if read().packages.byPath["ui/sample"].doc != "Package sample changed." {
		t.Fatal("package edit missed")
	}
}

func TestCatalogCacheZeroTimeInPlace(t *testing.T) {
	source := sampleCatalog()
	var cache catalogCache
	first, err := cache.read(source)
	if err != nil {
		t.Fatal(err)
	}
	data := source["internal/gallery/locales/en.json"].Data
	copy(data[strings.Index(string(data), "First"):], "Other")
	got, err := cache.read(source)
	if err != nil || got == first || got.byCode["sample-01"].purpose != "Other" {
		t.Fatalf("in-place edit missed: %v", err)
	}
}

type countingScanFS struct {
	fs.FS
	readDirPaths []string
	readFiles    map[string]int
}

func (c *countingScanFS) ReadDir(name string) ([]fs.DirEntry, error) {
	c.readDirPaths = append(c.readDirPaths, name)
	return fs.ReadDir(c.FS, name)
}

func (c *countingScanFS) ReadFile(name string) ([]byte, error) {
	if c.readFiles != nil {
		c.readFiles[name]++
	}
	return fs.ReadFile(c.FS, name)
}

func TestCatalogScanSkipsIconSVGDirectoriesAndSingleCodeScanOnMiss(t *testing.T) {
	t.Run("stamp scan skips nested svg asset directories", func(t *testing.T) {
		cfs := &countingScanFS{FS: checkout(t)}
		stamp := catalogStamp{cutoff: time.Now().Add(-time.Second).UnixNano()}
		scanner := inputScanner{source: cfs, stamp: &stamp}
		if _, _, err := scanner.scanCode(); err != nil {
			t.Fatalf("scanCode: %v", err)
		}
		for _, dir := range cfs.readDirPaths {
			if dir == "ui/icons/svg" || dir == "ui/icons/brands/svg" {
				t.Fatalf("scanCode visited SVG asset directory %q", dir)
			}
		}
	})

	t.Run("code change reads each Go file once during refresh", func(t *testing.T) {
		base := sampleCatalog()
		cfs := &countingScanFS{FS: base, readFiles: map[string]int{}}
		var cache catalogCache
		if _, err := cache.read(cfs); err != nil {
			t.Fatal(err)
		}
		clear(cfs.readFiles)
		base["ui/sample/doc.go"].Data = []byte("// Package sample updated.\npackage sample\n")
		if _, err := cache.read(cfs); err != nil {
			t.Fatal(err)
		}
		if got := cfs.readFiles["ui/sample/doc.go"]; got != 1 {
			t.Fatalf("code invalidation read ui/sample/doc.go %d times, want 1", got)
		}
	})
}

type transientGuideFS struct {
	fs.StatFS
	blocked bool
}

func (f *transientGuideFS) Open(name string) (fs.File, error) {
	if f.blocked && name == componentGuidesDir+"/sample.md" {
		return nil, fs.ErrPermission
	}
	return f.StatFS.Open(name)
}

func TestGuideDiskStampRetry(t *testing.T) {
	disk, _ := openFixtureRoot(t, sampleCatalog())
	fault := &transientGuideFS{StatFS: disk.(fs.StatFS), blocked: true}
	source := rootSource{fault}
	now := time.Now().Add(time.Minute)
	var snapshot catalogSnapshot
	snapshot.scan(source, now)
	if !snapshot.guides.valid {
		t.Skip("filesystem lacks a reliable change time")
	}
	var cache catalogCache
	first, err := cache.readAt(source, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.guide("sample"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("guide error %v", err)
	}
	if cache.verified.guides.valid {
		t.Error("cached a read failure as a valid disk stamp")
	}
	fault.blocked = false
	next, err := cache.readAt(source, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := next.guide("sample"); err != nil {
		t.Errorf("retry failed: %v", err)
	}
}
