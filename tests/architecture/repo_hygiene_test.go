package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
)

const modulePath = "github.com/mira-lake/mila-ui"

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("cannot locate go.mod at %s: %v", root, err)
	}
	return root
}

// repositoryFiles returns paths as Git presents them in a checkout. In a source
// archive, the files actually shipped constitute its inventory.
func repositoryFiles(root string) ([]string, error) {
	checkout, err := filepath.Abs("../..")
	if err == nil && root == checkout {
		files, err := checkoutInventory()
		return slices.Clone(files), err
	}
	return readRepositoryFiles(root)
}

var checkoutInventory = sync.OnceValues(func() ([]string, error) { return readRepositoryFiles("../..") })

func readRepositoryFiles(root string) ([]string, error) {
	metadata := filepath.Join(root, ".git")
	info, err := os.Lstat(metadata)
	if os.IsNotExist(err) {
		var files []string
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err == nil {
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		return files, err
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		data, err := os.ReadFile(metadata)
		if err != nil {
			return nil, err
		}
		if !validGitFile(string(data)) {
			return nil, fmt.Errorf("invalid .git metadata file in %s", root)
		}
	}
	out, err := exec.Command("git", "-C", root, "ls-files", "--cached", "--others", "--exclude-standard", "-z").Output()
	if err != nil {
		return nil, fmt.Errorf("list repository files in %s: %w", root, err)
	}
	paths := strings.TrimSuffix(string(out), "\x00")
	if paths == "" {
		return nil, nil
	}
	return strings.Split(paths, "\x00"), nil
}

func unexpectedRootEntries(files []string) []string {
	unexpected := make(map[string]bool)
	for _, path := range files {
		name, _, directory := strings.Cut(path, "/")
		if directory {
			name += "/"
		}
		switch name {
		case "README.md", "LICENSE", "CONTRIBUTING.md", ".gitignore", "go.mod", "go.sum", "mygo.json",
			".github/", ".agents/", "ui/", "tests/", "cmd/", "internal/", "docs/", "scripts/", "enhancements/", "licenses/":
		default:
			unexpected[name] = true
		}
	}
	return slices.Sorted(maps.Keys(unexpected))
}

func TestRootCleanliness(t *testing.T) {
	files, err := repositoryFiles(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range unexpectedRootEntries(files) {
		t.Errorf("unexpected repository root entry: %s", name)
	}
}

// TestComponentPackageLayout enforces clean package directory names, non-stuttering
// filenames, absence of *_test.go and internal/ inside ui/, and mandatory doc.go.
func TestComponentPackageLayout(t *testing.T) {
	root := repoRoot(t)
	uiRoot := filepath.Join(root, "ui")
	validPkgName := regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	goKeywords := map[string]bool{
		"break": true, "case": true, "chan": true, "const": true, "continue": true,
		"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
		"func": true, "go": true, "goto": true, "if": true, "import": true,
		"interface": true, "map": true, "package": true, "range": true, "return": true,
		"select": true, "struct": true, "switch": true, "type": true, "var": true,
	}

	err := filepath.WalkDir(uiRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(uiRoot, path)
		if rel == "." {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == "svg" {
				return filepath.SkipDir
			}
			if name == "internal" {
				t.Errorf("forbidden internal/ directory inside public ui/: ui/%s", rel)
				return filepath.SkipDir
			}
			if !validPkgName.MatchString(name) {
				t.Errorf("package directory ui/%s must be lowercase alphanumeric without underscores or hyphens", rel)
			}
			if goKeywords[name] {
				t.Errorf("package directory ui/%s must not use a Go keyword", rel)
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}
			hasGo := false
			hasDoc := false
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
					hasGo = true
					if e.Name() == "doc.go" {
						hasDoc = true
					}
				}
			}
			if hasGo && !hasDoc {
				t.Errorf("public package ui/%s is missing doc.go", rel)
			}
			return nil
		}

		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		if strings.HasSuffix(name, "_test.go") {
			t.Errorf("test file ui/%s is forbidden inside ui/; move it to tests/", rel)
		}
		if forbiddenComponentFilename(name) {
			t.Errorf("ambiguous grab-bag filename ui/%s is forbidden", rel)
		}
		pkgDir := filepath.Base(filepath.Dir(path))
		if name != pkgDir+".go" && strings.HasPrefix(name, pkgDir+"_") {
			t.Errorf("stuttering filename ui/%s repeats package prefix %q", rel, pkgDir+"_")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestMirrorTestsAndNoTestsInUI verifies the 1-to-1 correspondence between
// ui/<component> and external black-box tests/<component> packages.
func TestMirrorTestsAndNoTestsInUI(t *testing.T) {
	root := repoRoot(t)
	uiEntries, err := os.ReadDir(filepath.Join(root, "ui"))
	if err != nil {
		t.Fatal(err)
	}
	uiPkgs := make(map[string]bool)
	for _, e := range uiEntries {
		if e.IsDir() {
			uiPkgs[e.Name()] = true
		}
	}

	testEntries, err := os.ReadDir(filepath.Join(root, "tests"))
	if err != nil {
		t.Fatal(err)
	}
	testPkgs := make(map[string]bool)
	fset := token.NewFileSet()
	for _, e := range testEntries {
		if !e.IsDir() {
			t.Errorf("unexpected file directly under tests/: %s", e.Name())
			continue
		}
		name := e.Name()
		if name == "architecture" {
			continue
		}
		if name == "internal" {
			checkTestkit(t, root)
			continue
		}
		testPkgs[name] = true
		if !uiPkgs[name] {
			t.Errorf("orphan test directory tests/%s has no matching ui/%s package", name, name)
			continue
		}
		dir := filepath.Join(root, "tests", name)
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		testCount := 0
		expectedPkg := name + "_test"
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".go") {
				continue
			}
			fn := f.Name()
			if !strings.HasSuffix(fn, "_test.go") {
				t.Errorf("non-test Go file inside tests/%s/%s", name, fn)
				continue
			}
			testCount++
			if fn != name+"_test.go" && strings.HasPrefix(fn, name+"_") {
				t.Errorf("stuttering test filename tests/%s/%s repeats package prefix %q", name, fn, name+"_")
			}
			parsed, err := parser.ParseFile(fset, filepath.Join(dir, fn), nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse tests/%s/%s: %v", name, fn, err)
				continue
			}
			if parsed.Name.Name != expectedPkg {
				t.Errorf("tests/%s/%s declares package %q; want black-box %q", name, fn, parsed.Name.Name, expectedPkg)
			}
			for _, problem := range mirrorImportProblems(parsed, name) {
				t.Errorf("tests/%s/%s: %s", name, fn, problem)
			}

		}
		if testCount == 0 {
			t.Errorf("tests/%s contains zero *_test.go files", name)
		}
	}

	var missing []string
	for pkg := range uiPkgs {
		if !testPkgs[pkg] {
			missing = append(missing, pkg)
		}
	}
	sort.Strings(missing)
	for _, pkg := range missing {
		t.Errorf("public package ui/%s is missing mirrored tests/%s directory", pkg, pkg)
	}
}

const testkitDir = "tests/internal/testkit"

func standardLibraryImports(t *testing.T, root string, env ...string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "std")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("list standard library for %v: %v", env, err)
	}
	return strings.Fields(string(out))
}

func checkTestkit(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, testkitDir)
	entries, err := os.ReadDir(filepath.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != filepath.Base(dir) || !entry.IsDir() {
			t.Errorf("unexpected entry under tests/internal/: %s", entry.Name())
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	std := standardLibraryImports(t, root, "GOOS=js", "GOARCH=wasm")
	fset := token.NewFileSet()
	for _, file := range files {
		if file.IsDir() {
			t.Errorf("unexpected directory under %s: %s", testkitDir, file.Name())
			continue
		}
		if !strings.HasSuffix(file.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, file.Name())
		parsed, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, dependency := range fileImports(parsed) {
			if !allowedTestkitImport(dependency, parsed.Name.Name == "testkit_test" && strings.HasSuffix(file.Name(), "_test.go"), std) {
				t.Errorf("%s: testkit cannot import %q", path, dependency)
			}
		}
	}
}

// The harness installs the public theme and provides shared contrast, pixel,
// and interaction helpers. Only its external tests import testkit itself.
func allowedTestkitImport(dep string, externalTest bool, std []string) bool {
	switch dep {
	case "github.com/egoist/mygo/ui", "github.com/egoist/mygo/style", modulePath + "/ui/theme":
		return true
	case modulePath + "/" + testkitDir:
		return externalTest
	}
	return !strings.HasPrefix(dep, "vendor/") && slices.Contains(std, dep)
}

func TestTestkitImportBoundaries(t *testing.T) {
	for dep, want := range map[string][2]bool{
		"testing":                                   {true, true},
		"vendor/extra":                              {},
		"github.com/egoist/mygo/ui":                 {true, true},
		"github.com/egoist/mygo/style":              {true, true},
		modulePath + "/ui/theme":                    {true, true},
		modulePath + "/" + testkitDir:               {false, true},
		modulePath + "/ui/button":                   {},
		modulePath + "/internal/uishared/paintutil": {},
	} {
		for i, external := range []bool{false, true} {
			if allowedTestkitImport(dep, external, []string{"testing", "vendor/extra"}) != want[i] {
				t.Errorf("unexpected import policy for %q (external test %t)", dep, external)
			}
		}
	}
}

// TestStrictLayerDAG checks responsibility boundaries separately from graph order.
// Every build-tag branch is included; library code never depends on its consumers.
func TestStrictLayerDAG(t *testing.T) {
	graph := map[string][]string{}
	walkLibrarySources(t, func(name string, f *ast.File) {
		pkg := path.Dir(name)
		if _, ok := responsibilityLayer[pkg]; !ok {
			t.Errorf("unregistered library responsibility: %s", pkg)
		}
		for _, dependency := range fileImports(f) {
			if problem := libraryImportProblem(pkg, dependency); problem != "" {
				t.Errorf("%s: %s", name, problem)
			}
			if strings.HasPrefix(dependency, modulePath+"/") {
				graph[pkg] = append(graph[pkg], strings.TrimPrefix(dependency, modulePath+"/"))
			}
		}
	})
	for _, edge := range unusedPeerCompositionEdges(graph, peerComposition) {
		t.Errorf("unused peer composition: %s", edge)
	}
	if cycle := dependencyCycle(graph); cycle != "" {
		t.Errorf("library dependency cycle: %s", cycle)
	}
}

// TestGoDocCommentConventions verifies that every ui/... package has a standard
// "// Package <pkg> ..." overview in doc.go and that every exported type, func,
// and method begins its GoDoc comment with its exact exported identifier.
func TestGoDocCommentConventions(t *testing.T) {
	walkPublicUIPackages(t, func(rel string, _ *token.FileSet, src uiSource) {
		f := src.syntax
		if path.Base(rel) == "doc.go" {
			pkg := f.Name.Name
			doc := ""
			if f.Doc != nil {
				doc = strings.TrimSpace(f.Doc.Text())
			}
			want := "Package " + pkg + " "
			if !strings.HasPrefix(doc, want) {
				t.Errorf("%s package comment must start with %q; got %q", rel, "// "+want, doc)
			}
		}
		for _, problem := range declarationDocProblems(f) {
			t.Errorf("%s: %s", rel, problem)
		}

	})
}

func hasSymbolPrefix(doc, name string) bool {
	return doc == name || strings.HasPrefix(doc, name+" ") || strings.HasPrefix(doc, name+"\n")
}

// TestPublicMarkdownLinks checks the files and anchors distributed with the repository.
func TestPublicMarkdownLinks(t *testing.T) {
	root := repoRoot(t)
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	published := map[string]bool{root: true}
	for _, rel := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		for !published[path] {
			published[path] = true
			path = filepath.Dir(path)
		}
	}
	for _, rel := range files {
		if filepath.Ext(rel) != ".md" {
			continue
		}
		// Skip verbatim generated embed copies; canonical sources under
		// .agents/skills/mila-ui/references/components/ are checked directly.
		if strings.HasPrefix(rel, "internal/gallery/agent_guides_gen/") {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue // A tracked file may have been removed from the working tree.
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range markdownLinkTargets(string(data)) {
			if err := relativeMarkdownLink(path, target, published); err != nil {
				t.Errorf("%s has broken link %q: %v", rel, target, err)
			}
		}
	}
}

func unusedPeerCompositionEdges(graph map[string][]string, allowed map[string]map[string]bool) []string {
	var unused []string
	for src, deps := range allowed {
		for dep, enabled := range deps {
			if enabled && !slices.Contains(graph[src], dep) {
				unused = append(unused, src+" -> "+dep)
			}
		}
	}
	slices.Sort(unused)
	return unused
}
