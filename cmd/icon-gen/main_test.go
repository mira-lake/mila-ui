package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func iconFixture(t *testing.T, metadata string, glyphs ...string) string {
	t.Helper()
	dir := t.TempDir()
	svg := filepath.Join(dir, "svg")
	if err := os.Mkdir(svg, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range glyphs {
		if err := os.WriteFile(filepath.Join(svg, name+".svg"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(metadata), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGeneratePackageUsesEscapedSVGConstantsDeterministically(t *testing.T) {
	dir := iconFixture(t, `{"aliases":{"tick":"check"}}`, "check")
	source := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 1 1\"><!-- \\ \"quoted\"\nline --><path d=\"M0 0\"/></svg>"
	if err := os.WriteFile(filepath.Join(dir, "svg", "check.svg"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generatePackage("icons", dir, "", nil); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(dir, "icons.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := generatePackage("icons", dir, "", nil); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(dir, "icons.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical inputs produced different Go source")
	}
	generated := string(first)
	for _, want := range []string{
		"const svgCheck = " + strconv.Quote(source),
		`func Check() *ui.SVG { return loadRaw("check", svgCheck) }`,
		`func Tick() *ui.SVG { return loadRaw("check", svgCheck) }`,
		"var allNames = [...]string{\n\t\"check\",\n}",
		"var allRaw = [...]string{\n\tsvgCheck,\n}",
		"var iconAliases = [...]struct{ from, to string }{\n\t{\"tick\", \"check\"},\n}",
		"if lo < len(allNames) && allNames[lo] == name {\n\t\treturn allRaw[lo], true\n\t}",
		"if lo < len(iconAliases) && iconAliases[lo].from == name {\n\t\treturn iconAliases[lo].to\n\t}",
	} {
		if !strings.Contains(generated, want) {
			t.Errorf("generated source missing %q", want)
		}
	}
	for _, unwanted := range []string{"//go:embed", "var aliases", "var byName", `"slices"`, "slices.Clone", "slices.BinarySearch", "sort.Search", "switch name", "range cache"} {
		if strings.Contains(generated, unwanted) {
			t.Errorf("generated source contains %q", unwanted)
		}
	}
	for _, want := range []string{
		"byGlyph = make(map[*ui.SVG]string, 64)",
		"byGlyph[svg] = name",
		"name, ok := byGlyph[glyph]",
		"out := make([]string, len(allNames))",
		"copy(out, allNames[:])",
	} {
		if !strings.Contains(generated, want) {
			t.Errorf("generated source missing %q", want)
		}
	}
}

func TestGeneratePackageWithoutAliasesUsesIdentityCanonicalAlias(t *testing.T) {
	dir := iconFixture(t, `{}`, "zeta", "alpha")
	if err := generatePackage("brands", dir, "", nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "brands.go"))
	if err != nil {
		t.Fatal(err)
	}
	generated := string(raw)
	for _, want := range []string{
		"var allNames = [...]string{\n\t\"alpha\",\n\t\"zeta\",\n}",
		"var allRaw = [...]string{\n\tsvgAlpha,\n\tsvgZeta,\n}",
		"func canonicalAlias(name string) string {\n\treturn name\n}",
	} {
		if !strings.Contains(generated, want) {
			t.Errorf("generated source missing %q", want)
		}
	}
	if strings.Contains(generated, "iconAliases") {
		t.Errorf("generated source without aliases should not emit iconAliases")
	}
}

func TestGeneratePackageRejectsAccessorCollisions(t *testing.T) {
	for _, tc := range []struct {
		name, metadata string
		glyphs         []string
	}{
		{"glyphs", `{}`, []string{"arrow-up-0-1", "arrow-up-01"}},
		{"different alias target", `{"aliases":{"arrow-up-01":"arrow-right"}}`, []string{"arrow-up-0-1", "arrow-right"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := iconFixture(t, tc.metadata, tc.glyphs...)
			err := generatePackage("icons", dir, "", nil)
			if err == nil || !strings.Contains(err.Error(), `ArrowUp01 collides for "arrow-up-0-1" and "arrow-up-01"`) {
				t.Fatalf("generatePackage error = %v, want both spellings in the collision", err)
			}
		})
	}
}

func TestGeneratePackageUsesAccessorNamesForAliases(t *testing.T) {
	dir := iconFixture(t, `{"aliases":{"arrow-up-01":"arrow-up-0-1","up-order":"arrow-up-0-1"}}`, "arrow-up-0-1")
	names := map[string]string{"up-order": "UpOrderAlt", "arrow-up-0-1": "UpOrder", "arrow-up-01": "UpOrder"}
	if err := generatePackage("icons", dir, "", names); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "icons.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(generated)
	if strings.Count(source, "func UpOrder()") != 1 ||
		!strings.Contains(source, "// UpOrderAlt is an alias for [UpOrder].") ||
		!strings.Contains(source, `func UpOrderAlt() *ui.SVG { return loadRaw("arrow-up-0-1", svgUpOrder) }`) ||
		!strings.Contains(source, `{"arrow-up-01", "arrow-up-0-1"},`) {
		t.Errorf("expected canonical accessor, documented alias accessor and lookup alias")
	}
}

func assertGeneratedHeader(t *testing.T, filename string, raw []byte, pkgName, wantHeader string) {
	t.Helper()
	wantPrefix := []byte(wantHeader + "\n\npackage " + pkgName + "\n")
	if !bytes.HasPrefix(raw, wantPrefix) {
		head := raw
		if len(head) > 200 {
			head = head[:200]
		}
		t.Fatalf("%s header mismatch:\ngot:\n%s\nwant prefix:\n%s", filename, head, wantPrefix)
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, filename, raw, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	if !ast.IsGenerated(parsed) {
		t.Fatalf("%s is not recognized as generated by ast.IsGenerated", filename)
	}
	if parsed.Doc != nil {
		t.Fatalf("%s attached generated header as package doc comment: %q", filename, parsed.Doc.Text())
	}
}

func TestGeneratePackageHeaderSeparatesCodeGeneratedFromPackageClause(t *testing.T) {
	for _, tc := range []struct {
		pkg    string
		header string
	}{
		{"icons", iconsHeader},
		{"brands", brandsHeader},
	} {
		t.Run(tc.pkg, func(t *testing.T) {
			dir := iconFixture(t, `{}`, "check")
			if err := generatePackage(tc.pkg, dir, tc.header, nil); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, tc.pkg+".go")
			raw, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			assertGeneratedHeader(t, out, raw, tc.pkg, tc.header)
		})
	}
}

func TestCheckedInGeneratedIconFilesHaveCleanHeader(t *testing.T) {
	for _, tc := range []struct {
		rel    string
		pkg    string
		header string
	}{
		{filepath.Join("..", "..", "ui", "icons", "icons.go"), "icons", iconsHeader},
		{filepath.Join("..", "..", "ui", "icons", "brands", "brands.go"), "brands", brandsHeader},
	} {
		t.Run(tc.pkg, func(t *testing.T) {
			raw, err := os.ReadFile(tc.rel)
			if err != nil {
				t.Fatal(err)
			}
			assertGeneratedHeader(t, tc.rel, raw, tc.pkg, tc.header)
		})
	}
}
