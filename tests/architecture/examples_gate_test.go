package architecture_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/tools/genexamples/extract"
)

func examplesImportAllowed(impPath, selfPkg string, externalTest bool, std []string) bool {
	if externalTest && impPath == selfPkg {
		return true
	}
	if strings.Contains("/"+impPath+"/", "/internal/") || strings.Contains("/"+impPath+"/", "/vendor/") {
		return false
	}
	if impPath == modulePath+"/tests" || strings.HasPrefix(impPath, modulePath+"/tests/") {
		return false
	}
	return slices.Contains(std, impPath) ||
		impPath == sdkRuntimePath ||
		strings.HasPrefix(impPath, sdkRuntimePath+"/") ||
		strings.HasPrefix(impPath, milaUIPrefix)
}

// TestExamplesBlackBoxImports enforces external-consumer purity across examples/:
// production example files may import only Go stdlib, MyGo, and public ui/* packages;
// external *_test.go files may additionally import their own examples/<pkg> package.
func TestExamplesBlackBoxImports(t *testing.T) {
	root := repoRoot(t)
	examplesRoot := filepath.Join(root, "examples")
	std := standardLibraryImports(t, root)
	std = append(std, standardLibraryImports(t, root, "GOOS=js", "GOARCH=wasm")...)

	fset := token.NewFileSet()
	checkedFiles := 0
	err := filepath.WalkDir(examplesRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		checkedFiles++
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", path, parseErr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		selfPkg := modulePath + "/" + filepath.ToSlash(filepath.Dir(rel))
		externalTest := strings.HasSuffix(d.Name(), "_test.go") && strings.HasSuffix(file.Name.Name, "_test")

		for _, imp := range file.Imports {
			impPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				t.Errorf("%s: invalid import literal %s: %v", rel, imp.Path.Value, unquoteErr)
				continue
			}
			if !examplesImportAllowed(impPath, selfPkg, externalTest, std) {
				t.Errorf("%s: canonical example must not import %s (only stdlib, MyGo, and public ui/* APIs are allowed)", rel, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", examplesRoot, err)
	}
	if checkedFiles == 0 {
		t.Fatalf("expected at least one Go file under %s", examplesRoot)
	}
}

func TestExamplesImportPolicyFixtures(t *testing.T) {
	const self = modulePath + "/examples/button"
	for _, tc := range []struct {
		path           string
		external, want bool
	}{
		{"fmt", false, true},
		{"vendor/extra", false, false},
		{sdkRuntimePath + "/ui", false, true},
		{sdkRuntimePath + "/style", true, true},
		{milaUIPrefix + "button", false, true},
		{self, true, true},
		{self, false, false},
		{modulePath + "/examples/slider", true, false},
		{modulePath + "/internal/gallery", false, false},
		{modulePath + "/internal/uishared/paintutil", true, false},
		{modulePath + "/tests/internal/testkit", true, false},
		{modulePath + "/tests/button", true, false},
		{sdkRuntimePath + "/internal/reactive", false, false},
		{"example.org/other", false, false},
	} {
		if got := examplesImportAllowed(tc.path, self, tc.external, []string{"fmt", "vendor/extra"}); got != tc.want {
			t.Errorf("examplesImportAllowed(%q, external=%t) = %t, want %t", tc.path, tc.external, got, tc.want)
		}
	}
}

func listCompiledExampleFiles(root string) (map[string]bool, error) {
	cmd := exec.Command("go", "list", "-json", "./examples/...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list -json ./examples/...: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	type listPkg struct {
		Dir     string
		GoFiles []string
	}
	compiled := make(map[string]bool)
	dec := json.NewDecoder(&stdout)
	for {
		var pkg listPkg
		if err := dec.Decode(&pkg); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		for _, f := range pkg.GoFiles {
			compiled[filepath.Clean(filepath.Join(pkg.Dir, f))] = true
		}
	}
	return compiled, nil
}

func checkExampleSourcesCompiled(examplesDir string, examples []extract.Example, compiledFiles map[string]bool) []string {
	var problems []string
	for _, ex := range examples {
		abs := filepath.Clean(filepath.Join(examplesDir, filepath.FromSlash(ex.SourceFile)))
		if !compiledFiles[abs] {
			problems = append(problems, fmt.Sprintf("%s (%s): //mila:example source file is not part of compiled go list ./examples/...", ex.Code, ex.SourcePath))
		}
	}
	return problems
}

func TestCheckCompiledExampleSourcesFixtures(t *testing.T) {
	tmp := t.TempDir()
	examplesDir := filepath.Join(tmp, "examples")
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(examplesDir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("button/button.go", "package buttonexamples\n//mila:example Button-01\nfunc Button01() { _ = 1 }\n")
	write("button/_draft.go", "package buttonexamples\n//mila:example Button-02\nfunc Draft() { _ = 2 }\n")
	write("button/ignored.go", "//go:build ignore\n\npackage buttonexamples\n//mila:example Button-03\nfunc Ignored() { _ = 3 }\n")

	examples, err := extract.DiscoverExamples(examplesDir)
	if err != nil {
		t.Fatalf("DiscoverExamples: %v", err)
	}
	compiled := map[string]bool{
		filepath.Clean(filepath.Join(examplesDir, "button/button.go")): true,
	}
	problems := checkExampleSourcesCompiled(examplesDir, examples, compiled)
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2 (_draft.go and ignored.go): %v", len(problems), problems)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{"_draft.go", "ignored.go"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected problem naming %s, got:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "button/button.go") {
		t.Fatalf("compiled file should not be reported: %s", joined)
	}
}

func loadPendingExampleMigrations(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool)
	for _, line := range strings.Split(string(data), "\n") {
		code := strings.TrimSpace(line)
		if code == "" || strings.HasPrefix(code, "#") {
			continue
		}
		out[code] = true
	}
	return out, nil
}

func checkExampleMigrationPartition(inspected map[string]gallery.FormCodeInspection, discovered, pending map[string]bool) []string {
	var problems []string
	ordinaryCode := make(map[string]bool)
	for code, insp := range inspected {
		if insp.IsReading || (!insp.HasStatic && !insp.HasDynamic) {
			continue
		}
		ordinaryCode[code] = true
	}
	for code := range discovered {
		if pending[code] {
			problems = append(problems, fmt.Sprintf("%s: migrated example is still listed in pending_example_migrations.txt", code))
		}
		if !ordinaryCode[code] {
			problems = append(problems, fmt.Sprintf("%s: //mila:example targets a reading or zero-code form", code))
		}
	}
	for code := range pending {
		if !ordinaryCode[code] {
			problems = append(problems, fmt.Sprintf("%s: pending_example_migrations.txt lists a non-ordinary or unknown form", code))
		}
	}
	for code := range ordinaryCode {
		if !discovered[code] && !pending[code] {
			problems = append(problems, fmt.Sprintf("%s: ordinary code-bearing form has no //mila:example directive and is not in pending_example_migrations.txt (silent regression or missing migration)", code))
		}
	}
	slices.Sort(problems)
	return problems
}

func TestExampleMigrationPartitionFixtures(t *testing.T) {
	inspected := map[string]gallery.FormCodeInspection{
		"Button-01":           {Code: "button.Button(...)", HasStatic: true},
		"Button-02":           {Code: "", HasDynamic: true},
		"FileTree-01":         {},
		"DesignFoundation-01": {IsReading: true},
	}
	// Clean partition: Button-01 migrated, Button-02 pending.
	if probs := checkExampleMigrationPartition(inspected, map[string]bool{"Button-01": true}, map[string]bool{"Button-02": true}); len(probs) != 0 {
		t.Fatalf("clean partition reported problems: %v", probs)
	}
	// Silent regression: Button-01 directive removed while identical static Code remains.
	probs := checkExampleMigrationPartition(inspected, map[string]bool{}, map[string]bool{"Button-02": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "Button-01") {
		t.Fatalf("expected silent regression error for Button-01, got: %v", probs)
	}
	// Overlap: migrated Button-01 still left in pending.
	probs = checkExampleMigrationPartition(inspected, map[string]bool{"Button-01": true}, map[string]bool{"Button-01": true, "Button-02": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "still listed") {
		t.Fatalf("expected overlap error, got: %v", probs)
	}
}

// TestExamplesDirectivesAndGalleryParity enforces:
//  1. Static LoadCatalogCodes matches runtime gallery.Catalog() exactly.
//  2. Every //mila:example source file participates in compiled `go list ./examples/...`.
//  3. Generated lookup files match disk cleanly.
//  4. Ordinary code-bearing Gallery forms are partitioned cleanly between
//     compiled //mila:example sources and the temporary pending migration list
//     (preventing silent migration regressions).
//  5. Migrated Gallery forms use static compiled Code (BuildCode == nil) and
//     match cmd/mila-ui-mcp/gallery-examples.json verbatim.
func TestExamplesDirectivesAndGalleryParity(t *testing.T) {
	root := repoRoot(t)
	examplesDir := filepath.Join(root, "examples")
	galleryDir := filepath.Join(root, "internal", "gallery")

	staticCatalog, err := extract.LoadCatalogCodes(galleryDir)
	if err != nil {
		t.Fatalf("LoadCatalogCodes: %v", err)
	}
	runtimeCatalog := make(map[string]bool)
	for _, entry := range gallery.Catalog() {
		runtimeCatalog[entry.Code] = true
	}
	for code := range runtimeCatalog {
		if !staticCatalog[code] {
			t.Errorf("LoadCatalogCodes missed runtime catalog code %q", code)
		}
	}
	for code := range staticCatalog {
		if !runtimeCatalog[code] {
			t.Errorf("LoadCatalogCodes returned extra code %q not in gallery.Catalog()", code)
		}
	}

	examples, err := extract.DiscoverExamples(examplesDir)
	if err != nil {
		t.Fatalf("discover canonical examples: %v", err)
	}
	if len(examples) == 0 {
		t.Fatal("expected at least one //mila:example canonical example under examples/")
	}
	if err := extract.ValidateCodes(examples, runtimeCatalog); err != nil {
		t.Fatal(err)
	}

	compiledFiles, err := listCompiledExampleFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range checkExampleSourcesCompiled(examplesDir, examples, compiledFiles) {
		t.Error(problem)
	}

	outPath := filepath.Join(galleryDir, "examples_gen.go")
	if err := extract.SyncDir(outPath, "gallery", examples, 900, true); err != nil {
		t.Errorf("generated lookup drift: %v", err)
	}

	inspected := gallery.InspectAllFormCodes()
	discoveredSet := make(map[string]bool, len(examples))
	for _, ex := range examples {
		discoveredSet[ex.Code] = true
	}
	pendingPath := filepath.Join(root, "tests", "architecture", "testdata", "pending_example_migrations.txt")
	pendingSet, err := loadPendingExampleMigrations(pendingPath)
	if err != nil {
		t.Fatalf("load pending migrations: %v", err)
	}
	for _, problem := range checkExampleMigrationPartition(inspected, discoveredSet, pendingSet) {
		t.Error(problem)
	}

	assetPath := filepath.Join(root, "cmd", "mila-ui-mcp", "gallery-examples.json")
	rawJSON, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatalf("read %s: %v", assetPath, err)
	}
	var exported map[string][]string
	if err := json.Unmarshal(rawJSON, &exported); err != nil {
		t.Fatalf("decode %s: %v", assetPath, err)
	}

	for _, ex := range examples {
		insp := inspected[ex.Code]
		if insp.HasDynamic {
			t.Errorf("%s (%s): migrated gallery form must not use dynamic BuildCode", ex.Code, ex.SourceFile)
		}
		if !insp.HasStatic {
			t.Errorf("%s (%s): migrated gallery form has empty static Code", ex.Code, ex.SourceFile)
		} else if insp.Code != ex.Snippet {
			t.Errorf("%s (%s): gallery static Code differs from AST-extracted example\ngot:\n%s\nwant:\n%s", ex.Code, ex.SourceFile, insp.Code, ex.Snippet)
		}
		if insp.SourcePath != ex.SourcePath {
			t.Errorf("%s (%s): generated sourcePath = %q, want %q", ex.Code, ex.SourceFile, insp.SourcePath, ex.SourcePath)
		}

		snippets, ok := exported[ex.Code]
		if !ok {
			t.Errorf("%s: missing from cmd/mila-ui-mcp/gallery-examples.json", ex.Code)
			continue
		}
		if len(snippets) != 1 {
			t.Errorf("%s: gallery-examples.json has %d snippet(s), want 1", ex.Code, len(snippets))
			continue
		}
		if snippets[0] != ex.Snippet {
			t.Errorf("%s: gallery-examples.json differs from AST-extracted example\ngot:\n%s\nwant:\n%s", ex.Code, snippets[0], ex.Snippet)
		}
	}
}
