package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openBenchCheckout(b *testing.B) fs.FS {
	b.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	dir, _, err := findRoot("", cwd, "")
	if err != nil {
		b.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		if err := root.Close(); err != nil {
			b.Errorf("close root: %v", err)
		}
	})
	return openRootSource(root)
}

// Stage only catalog inputs. Invalidation benchmarks edit this private copy.
func copyBenchCheckout(b *testing.B) string {
	b.Helper()
	in, err := readCatalogInputs(openBenchCheckout(b))
	if err != nil {
		b.Fatal(err)
	}
	dir := b.TempDir()
	write := func(name string, data []byte) {
		b.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	for _, pkg := range append(in.packages, in.gallery) {
		for _, file := range pkg.files {
			write(file.name, file.data)
		}
	}
	write("internal/gallery/locales/zh-Hans.json", in.zh)
	write("internal/gallery/locales/en.json", in.en)
	write(galleryExamplesPath, in.examples.data)
	for _, guide := range in.guides {
		write(componentGuidesDir+"/"+guide.name, guide.data)
	}
	return dir
}

func verifyBenchCatalog(b *testing.B, catalog *componentCatalog) {
	b.Helper()
	if catalog == nil || catalog.byCode["button-01"].Package != "ui/button" || !catalog.guides.exists("button") {
		b.Fatalf("unexpected catalog state: %v", catalog != nil)
	}
}

func BenchmarkCatalogColdBuild(b *testing.B) {
	source := openBenchCheckout(b)
	var last *componentCatalog
	b.ReportAllocs()
	for b.Loop() {
		var cache catalogCache
		got, err := cache.read(source)
		if err != nil {
			b.Fatal(err)
		}
		last = got
	}
	verifyBenchCatalog(b, last)
}

func BenchmarkCatalogHotHit(b *testing.B) {
	source := openBenchCheckout(b)
	var cache catalogCache
	first, err := cache.read(source)
	if err != nil {
		b.Fatal(err)
	}
	verifyBenchCatalog(b, first)

	b.ReportAllocs()
	for b.Loop() {
		got, err := cache.read(source)
		if err != nil {
			b.Fatal(err)
		}
		if got != first {
			b.Fatal("catalog cache missed on unchanged checkout")
		}
	}
}

func BenchmarkServerHotThreeTools(b *testing.B) {
	source := openBenchCheckout(b)
	searchArgs := json.RawMessage(`{"query":"Button-01","limit":5}`)
	guideArgs := json.RawMessage(`{"target":"Button-01"}`)
	exampleArgs := json.RawMessage(`{"target":"Button-01"}`)

	s := server{source: source}
	if _, rpcErr := s.callTool("search_components", searchArgs); rpcErr != nil {
		b.Fatalf("warmup: %+v", rpcErr)
	}
	first := s.catalog.catalog
	verifyBenchCatalog(b, first)

	var res1, res2, res3 any
	b.ReportAllocs()
	for b.Loop() {
		var rpcErr *rpcError
		if res1, rpcErr = s.callTool("search_components", searchArgs); rpcErr != nil {
			b.Fatalf("search_components: %+v", rpcErr)
		}
		if res2, rpcErr = s.callTool("get_component_guide", guideArgs); rpcErr != nil {
			b.Fatalf("get_component_guide: %+v", rpcErr)
		}
		if res3, rpcErr = s.callTool("get_component_example", exampleArgs); rpcErr != nil {
			b.Fatalf("get_component_example: %+v", rpcErr)
		}
	}

	if s.catalog.catalog != first {
		b.Fatal("server catalog cache rebuilt during hot three-tool loop")
	}
	var hits []form
	var guide componentGuideResult
	var ex componentExample
	for _, check := range []struct {
		raw  any
		into any
	}{{res1, &hits}, {res2, &guide}, {res3, &ex}} {
		tr := check.raw.(toolResult)
		if tr.IsError || len(tr.Content) != 1 || json.Unmarshal([]byte(tr.Content[0].Text), check.into) != nil {
			b.Fatalf("unexpected tool result: %+v", tr)
		}
	}
	if len(hits) == 0 || hits[0].Code != "Button-01" || len(guide.Guides) != 1 || guide.Guides[0].Slug != "button" ||
		ex.Code != "Button-01" || len(ex.Examples) == 0 || len(ex.GuidePaths) == 0 {
		b.Fatalf("invalid three-tool payloads: hits=%d guides=%d ex=%s", len(hits), len(guide.Guides), ex.Code)
	}
}

func BenchmarkCatalogInvalidationRebuild(b *testing.B) {
	tmpDir := copyBenchCheckout(b)

	for _, tc := range []struct {
		name, path string
		text       func(*componentCatalog) string
	}{
		{"GuideEdit", componentGuidesDir + "/button.md", func(c *componentCatalog) string {
			doc, _ := c.guides.valid("button")
			return doc.Markdown
		}},
		{"PackageDocEdit", "ui/button/doc.go", func(c *componentCatalog) string {
			return c.packages.byPath["ui/button"].doc
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			root, err := os.OpenRoot(tmpDir)
			if err != nil {
				b.Fatal(err)
			}
			defer root.Close()
			source := openRootSource(root)
			targetPath := filepath.Join(tmpDir, filepath.FromSlash(tc.path))
			info, err := os.Stat(targetPath)
			if err != nil {
				b.Fatal(err)
			}
			modTime := info.ModTime()
			orig, err := os.ReadFile(targetPath)
			if err != nil {
				b.Fatal(err)
			}
			// Include the marker in the rendered guide or package documentation.
			initial := append(orig, "\n\nCatalog revision A.\n"...)
			if strings.HasSuffix(tc.path, ".go") {
				initial = append([]byte("// Catalog revision A.\n"), orig...)
			}
			versions := [2][]byte{initial, bytes.Replace(initial, []byte("revision A."), []byte("revision B."), 1)}
			writeVersion := func(data []byte) {
				if err := os.WriteFile(targetPath, data, 0o600); err != nil {
					b.Fatal(err)
				}
				if err := os.Chtimes(targetPath, modTime, modTime); err != nil {
					b.Fatal(err)
				}
			}
			b.Cleanup(func() { writeVersion(orig) })

			var cache catalogCache
			read := func() *componentCatalog {
				b.Helper()
				got, err := cache.read(source)
				if err != nil {
					b.Fatal(err)
				}
				return got
			}
			writeVersion(versions[0])
			prev := read()
			if !strings.Contains(tc.text(prev), "Catalog revision A.") {
				b.Fatal("initial catalog marker missing")
			}
			version := 0
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				version ^= 1
				writeVersion(versions[version])
				b.StartTimer()
				got := read()
				if got == prev {
					b.Fatal("equal-length same-mtime edit did not invalidate the catalog")
				}
				prev = got
			}
			if !strings.Contains(tc.text(prev), [2]string{"Catalog revision A.", "Catalog revision B."}[version]) {
				b.Fatal("catalog marker does not match the final edit")
			}
		})
	}
}

// Compare the original full content check with a metadata hit on the same tree.
func BenchmarkCatalogValidation(b *testing.B) {
	cwd, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	dir, _, err := findRoot("", cwd, "")
	if err != nil {
		b.Fatal(err)
	}
	b.Run("DirFS", func(b *testing.B) { benchmarkCatalogValidation(b, os.DirFS(dir)) })
	b.Run("OpenRoot", func(b *testing.B) { benchmarkCatalogValidation(b, openBenchCheckout(b)) })
}

func benchmarkCatalogValidation(b *testing.B, source fs.FS) {
	var cache catalogCache
	first, err := cache.read(source)
	if err != nil {
		b.Fatal(err)
	}
	verifyBenchCatalog(b, first)
	b.Run("SHA256", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, version, err := scanCatalogInputs(source, false)
			if err != nil || version != cache.version {
				b.Fatal("checkout changed", err)
			}
		}
	})
	b.Run("Metadata", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got, err := cache.read(source)
			if err != nil || got != first {
				b.Fatal("cache missed", err)
			}
		}
	})
}
