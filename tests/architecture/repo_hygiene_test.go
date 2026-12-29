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
		case "README.md", "README.zh-CN.md", "CHANGELOG.md", "LICENSE", "CONTRIBUTING.md", ".gitignore", "go.mod", "go.sum", "go.work", "go.work.sum", "mygo.json",
			".github/", ".agents/", "ui/", "x/", "examples/", "tests/", "cmd/", "internal/", "docs/", "scripts/", "licenses/":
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
// filenames, matching package clauses, absence of *_test.go and internal/ inside
// public ui/ and x/ trees, optional x/README.md at x/ root, and mandatory doc.go.
func TestComponentPackageLayout(t *testing.T) {
	problems, err := componentPackageLayoutProblems(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range problems {
		t.Error(problem)
	}
}

func componentPackageLayoutProblems(root string) ([]string, error) {
	validPkgName := regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	goKeywords := map[string]bool{
		"break": true, "case": true, "chan": true, "const": true, "continue": true,
		"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
		"func": true, "go": true, "goto": true, "if": true, "import": true,
		"interface": true, "map": true, "package": true, "range": true, "return": true,
		"select": true, "struct": true, "switch": true, "type": true, "var": true,
	}

	var problems []string
	fset := token.NewFileSet()
	for _, rootDir := range publicRootDirs {
		nsRoot := filepath.Join(root, rootDir)
		if _, err := os.Stat(nsRoot); os.IsNotExist(err) {
			if rootDir == "ui" {
				return nil, err
			}
			continue
		}
		testTarget := "tests/"
		if rootDir != "ui" {
			testTarget = "tests/" + rootDir + "/"
		}
		err := filepath.WalkDir(nsRoot, func(filePath string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(nsRoot, filePath)
			relSlash := filepath.ToSlash(rel)
			if relSlash == "." {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if rootDir == "ui" && name == "svg" {
					return filepath.SkipDir
				}
				if name == "internal" {
					problems = append(problems, fmt.Sprintf("forbidden internal/ directory inside public %s/: %s/%s", rootDir, rootDir, relSlash))
					return filepath.SkipDir
				}
				if !validPkgName.MatchString(name) {
					problems = append(problems, fmt.Sprintf("package directory %s/%s must be lowercase alphanumeric without underscores or hyphens", rootDir, relSlash))
				}
				if goKeywords[name] {
					problems = append(problems, fmt.Sprintf("package directory %s/%s must not use a Go keyword", rootDir, relSlash))
				}
				entries, err := os.ReadDir(filePath)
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
					problems = append(problems, fmt.Sprintf("public package %s/%s is missing doc.go", rootDir, relSlash))
				}
				return nil
			}

			if path.Dir(relSlash) == "." {
				if rootDir == "x" && name == "README.md" {
					return nil
				}
				if strings.HasSuffix(name, ".go") {
					problems = append(problems, fmt.Sprintf("Go file %s/%s must live inside a package subdirectory", rootDir, relSlash))
				} else {
					problems = append(problems, fmt.Sprintf("unexpected root file %s/%s", rootDir, relSlash))
				}
				return nil
			}

			if !strings.HasSuffix(name, ".go") {
				return nil
			}
			if strings.HasSuffix(name, "_test.go") {
				problems = append(problems, fmt.Sprintf("test file %s/%s is forbidden inside %s/; move it to %s", rootDir, relSlash, rootDir, testTarget))
				return nil
			}
			if forbiddenComponentFilename(name) {
				problems = append(problems, fmt.Sprintf("ambiguous grab-bag filename %s/%s is forbidden", rootDir, relSlash))
			}
			pkgDir := filepath.Base(filepath.Dir(filePath))
			if name != pkgDir+".go" && strings.HasPrefix(name, pkgDir+"_") {
				problems = append(problems, fmt.Sprintf("stuttering filename %s/%s repeats package prefix %q", rootDir, relSlash, pkgDir+"_"))
			}
			parsed, parseErr := parser.ParseFile(fset, filePath, nil, parser.PackageClauseOnly)
			if parseErr != nil {
				problems = append(problems, fmt.Sprintf("parse %s/%s: %v", rootDir, relSlash, parseErr))
			} else if parsed.Name.Name != pkgDir {
				problems = append(problems, fmt.Sprintf("%s/%s declares package %q; want %q matching directory", rootDir, relSlash, parsed.Name.Name, pkgDir))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return problems, nil
}

// TestMirrorTestsAndNoTestsInUI verifies the 1-to-1 correspondence between
// public ui/<component> <-> tests/<component> and x/<component> <-> tests/x/<component>.
func TestMirrorTestsAndNoTestsInUI(t *testing.T) {
	root := repoRoot(t)
	uiPkgs := readNamespacePackageDirs(t, filepath.Join(root, "ui"), true)
	xPkgs := readNamespacePackageDirs(t, filepath.Join(root, "x"), false)

	testEntries, err := os.ReadDir(filepath.Join(root, "tests"))
	if err != nil {
		t.Fatal(err)
	}
	testPkgs := make(map[string]bool)
	fset := token.NewFileSet()
	sawTestsX := false
	sawVisual := false
	for _, e := range testEntries {
		if !e.IsDir() {
			if e.Type().IsRegular() && (e.Name() == "go.mod" || e.Name() == "go.sum") {
				continue
			}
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
		if name == "visual" {
			sawVisual = true
			checkVisualSuite(t, fset, filepath.Join(root, "tests", name))
			continue
		}
		if name == "x" {
			sawTestsX = true
			continue
		}
		testPkgs[name] = true
		if !uiPkgs[name] {
			t.Errorf("orphan test directory tests/%s has no matching ui/%s package", name, name)
			continue
		}
		checkMirroredTestDir(t, fset, filepath.Join(root, "tests", name), "tests/"+name, name, "ui/"+name)
	}
	if !sawVisual {
		t.Errorf("missing cross-component visual regression test directory %s", visualSuiteDir)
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

	xTestPkgs := make(map[string]bool)
	if sawTestsX {
		xTestEntries, err := os.ReadDir(filepath.Join(root, "tests", "x"))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range xTestEntries {
			if !e.IsDir() {
				t.Errorf("unexpected file directly under tests/x/: %s", e.Name())
				continue
			}
			name := e.Name()
			xTestPkgs[name] = true
			if !xPkgs[name] {
				t.Errorf("orphan test directory tests/x/%s has no matching x/%s package", name, name)
				continue
			}
			checkMirroredTestDir(t, fset, filepath.Join(root, "tests", "x", name), "tests/x/"+name, name, "x/"+name)
		}
	}

	var missingX []string
	for pkg := range xPkgs {
		if !xTestPkgs[pkg] {
			missingX = append(missingX, pkg)
		}
	}
	sort.Strings(missingX)
	for _, pkg := range missingX {
		t.Errorf("public package x/%s is missing mirrored tests/x/%s directory", pkg, pkg)
	}
}

func readNamespacePackageDirs(t *testing.T, dir string, required bool) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !required && os.IsNotExist(err) {
			return map[string]bool{}
		}
		t.Fatal(err)
	}
	pkgs := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			pkgs[e.Name()] = true
		}
	}
	return pkgs
}

func checkMirroredTestDir(t *testing.T, fset *token.FileSet, dir, relDir, name, target string) {
	t.Helper()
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
			t.Errorf("non-test Go file inside %s/%s", relDir, fn)
			continue
		}
		testCount++
		if fn != name+"_test.go" && strings.HasPrefix(fn, name+"_") {
			t.Errorf("stuttering test filename %s/%s repeats package prefix %q", relDir, fn, name+"_")
		}
		parsed, err := parser.ParseFile(fset, filepath.Join(dir, fn), nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s/%s: %v", relDir, fn, err)
			continue
		}
		if parsed.Name.Name != expectedPkg {
			t.Errorf("%s/%s declares package %q; want black-box %q", relDir, fn, parsed.Name.Name, expectedPkg)
		}
		for _, problem := range mirrorImportProblems(parsed, target) {
			t.Errorf("%s/%s: %s", relDir, fn, problem)
		}
	}
	if testCount == 0 {
		t.Errorf("%s contains zero *_test.go files", relDir)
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

const visualSuiteDir = "tests/visual"

func checkVisualSuite(t *testing.T, fset *token.FileSet, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	testCount := 0
	sawTestdata := false
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type()&os.ModeSymlink != 0 {
			t.Errorf("unexpected symlink under %s/: %s", visualSuiteDir, name)
			continue
		}
		if entry.IsDir() {
			if name != "testdata" {
				t.Errorf("unexpected directory under %s/: %s", visualSuiteDir, name)
				continue
			}
			sawTestdata = true
			for _, problem := range visualTestdataProblems(filepath.Join(dir, name)) {
				t.Error(problem)
			}
			continue
		}
		if !entry.Type().IsRegular() {
			t.Errorf("unexpected non-regular file under %s/: %s", visualSuiteDir, name)
			continue
		}
		if !strings.HasSuffix(name, "_test.go") {
			t.Errorf("unexpected file under %s/: %s", visualSuiteDir, name)
			continue
		}
		testCount++
		parsed, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s/%s: %v", visualSuiteDir, name, err)
			continue
		}
		if parsed.Name.Name != "visual_test" {
			t.Errorf("%s/%s declares package %q; want black-box %q", visualSuiteDir, name, parsed.Name.Name, "visual_test")
		}
		for _, dep := range fileImports(parsed) {
			if problem := visualSuiteImportProblem(dep); problem != "" {
				t.Errorf("%s/%s: %s", visualSuiteDir, name, problem)
			}
		}
	}
	if testCount == 0 {
		t.Errorf("%s contains zero *_test.go files", visualSuiteDir)
	}
	if !sawTestdata {
		t.Errorf("%s is missing required testdata/ directory", visualSuiteDir)
	}
}

func visualTestdataProblems(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{fmt.Sprintf("read %s/testdata: %v", visualSuiteDir, err)}
	}
	var problems []string
	pngCount := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type()&os.ModeSymlink != 0 {
			problems = append(problems, fmt.Sprintf("unexpected symlink under %s/testdata/: %s", visualSuiteDir, name))
			continue
		}
		if entry.IsDir() {
			problems = append(problems, fmt.Sprintf("unexpected directory under %s/testdata/: %s", visualSuiteDir, name))
			continue
		}
		if !entry.Type().IsRegular() {
			problems = append(problems, fmt.Sprintf("unexpected non-regular file under %s/testdata/: %s", visualSuiteDir, name))
			continue
		}
		if !strings.HasSuffix(name, ".png") {
			problems = append(problems, fmt.Sprintf("unexpected non-PNG file under %s/testdata/: %s", visualSuiteDir, name))
			continue
		}
		pngCount++
	}
	if pngCount == 0 {
		problems = append(problems, fmt.Sprintf("%s/testdata contains zero .png baseline files", visualSuiteDir))
	}
	return problems
}

func visualSuiteImportProblem(dep string) string {
	if dep != modulePath && !strings.HasPrefix(dep, modulePath+"/") {
		return ""
	}
	if dep == modulePath+"/"+testkitDir || dep == modulePath+"/internal/galleryfont" {
		return ""
	}
	if strings.HasPrefix(dep, modulePath+"/ui/") || strings.HasPrefix(dep, modulePath+"/x/") {
		return ""
	}
	return "visual regression tests must not import " + dep
}

func TestVisualSuiteImportBoundaries(t *testing.T) {
	for dep, allowed := range map[string]bool{
		"testing":                                   true,
		"image/png":                                 true,
		"github.com/egoist/mygo/ui":                 true,
		"github.com/egoist/mygo/style":              true,
		modulePath + "/ui/button":                   true,
		modulePath + "/x/composer":                  true,
		modulePath + "/" + testkitDir:               true,
		modulePath + "/internal/galleryfont":        true,
		modulePath + "/internal/gallery":            false,
		modulePath + "/internal/uishared/paintutil": false,
		modulePath + "/internal/uikernel/tablecore": false,
		modulePath + "/examples/button":             false,
		modulePath + "/tests/button":                false,
		modulePath + "/tests/internal/other":        false,
	} {
		problem := visualSuiteImportProblem(dep)
		if allowed && problem != "" {
			t.Errorf("expected %q to be allowed in %s, got: %s", dep, visualSuiteDir, problem)
		}
		if !allowed && problem == "" {
			t.Errorf("expected %q to be rejected in %s", dep, visualSuiteDir)
		}
	}

	t.Run("TestdataValidation", func(t *testing.T) {
		emptyDir := t.TempDir()
		if problems := visualTestdataProblems(emptyDir); len(problems) == 0 {
			t.Fatal("expected empty visual testdata directory to fail")
		}

		mixedDir := t.TempDir()
		realPNG := filepath.Join(mixedDir, "sample-light.png")
		if err := os.WriteFile(realPNG, []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
		if problems := visualTestdataProblems(mixedDir); len(problems) != 0 {
			t.Fatalf("expected valid regular PNG directory to pass, got: %v", problems)
		}
		if err := os.WriteFile(filepath.Join(mixedDir, "stray.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if problems := visualTestdataProblems(mixedDir); !strings.Contains(strings.Join(problems, "\n"), "unexpected non-PNG") {
			t.Fatalf("expected non-PNG rejection, got: %v", problems)
		}
		t.Run("Symlink", func(t *testing.T) {
			linkDir := t.TempDir()
			target := filepath.Join(linkDir, "sample-light.png")
			if err := os.WriteFile(target, []byte("png"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(linkDir, "link-light.png")); err != nil {
				t.Skipf("symlink creation unavailable on this platform: %v", err)
			}
			if problems := visualTestdataProblems(linkDir); !strings.Contains(strings.Join(problems, "\n"), "unexpected symlink") {
				t.Fatalf("expected symlink rejection, got: %v", problems)
			}
		})
	})
}

// TestStrictLayerDAG checks responsibility boundaries separately from graph order.
// Every build-tag branch is included; library code never depends on its consumers.
func TestStrictLayerDAG(t *testing.T) {
	for _, problem := range xDependenciesProblems(xDependencies) {
		t.Errorf("xDependencies: %s", problem)
	}
	graph := map[string][]string{}
	walkLibrarySources(t, func(name string, f *ast.File) {
		pkg := path.Dir(name)
		if xPkg, isX := strings.CutPrefix(pkg, "x/"); isX {
			if _, ok := xDependencies[xPkg]; !ok {
				t.Errorf("unregistered experimental x package: %s", pkg)
			}
		} else if _, ok := layerOf(responsibilityLayer, pkg); !ok {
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
