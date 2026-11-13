package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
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

// TestRootCleanliness guarantees zero Go source files in the repository root
// and restricts root entries to an explicit open-source whitelist.
func TestRootCleanliness(t *testing.T) {
	root := repoRoot(t)
	allowedFiles := map[string]bool{
		"README.md":       true,
		"LICENSE":         true,
		"CONTRIBUTING.md": true,
		"AGENTS.md":       true,
		".gitignore":      true,
		"go.mod":          true,
		"go.sum":          true,
		"mygo.json":       true,
	}
	allowedDirs := map[string]bool{
		".git":         true,
		".github":      true,
		".agents":      true,
		"ui":           true,
		"tests":        true,
		"cmd":          true,
		"internal":     true,
		"docs":         true,
		"scripts":      true,
		"enhancements": true,
		"licenses":     true,
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if name == ".git" && !e.IsDir() {
			data, err := os.ReadFile(filepath.Join(root, name))
			if err != nil || !validGitFile(string(data)) {
				t.Errorf("invalid .git metadata file")
			}
			continue
		}
		if strings.HasSuffix(name, ".go") {
			t.Errorf("forbidden Go file in repository root: %s", name)
			continue
		}
		if e.IsDir() {
			if !allowedDirs[name] {
				t.Errorf("unexpected directory in repository root: %s", name)
			}
		} else {
			if !allowedFiles[name] {
				t.Errorf("unexpected file in repository root: %s", name)
			}
		}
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

// TestStrictLayerDAG checks responsibility boundaries separately from graph order.
// Every build-tag branch is included; library code never depends on its consumers.
func TestStrictLayerDAG(t *testing.T) {
	root := repoRoot(t)
	graph := map[string][]string{}
	for _, tree := range []string{"ui", "internal/uikernel", "internal/uishared"} {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			pkg, _ := filepath.Rel(root, filepath.Dir(path))
			pkg = filepath.ToSlash(pkg)
			if _, ok := responsibilityLayer[pkg]; !ok {
				t.Errorf("unregistered library responsibility: %s", pkg)
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				dependency := strings.Trim(imp.Path.Value, `"`)
				if problem := libraryImportProblem(pkg, dependency); problem != "" {
					t.Errorf("%s: %s", path, problem)
				}
				if strings.HasPrefix(dependency, modulePath+"/") {
					graph[pkg] = append(graph[pkg], strings.TrimPrefix(dependency, modulePath+"/"))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if cycle := dependencyCycle(graph); cycle != "" {
		t.Errorf("library dependency cycle: %s", cycle)
	}
}

// TestGoDocCommentConventions verifies that every ui/... package has a standard
// "// Package <pkg> ..." overview in doc.go and that every exported type, func,
// and method begins its GoDoc comment with its exact exported identifier.
func TestGoDocCommentConventions(t *testing.T) {
	root := repoRoot(t)
	uiRoot := filepath.Join(root, "ui")
	fset := token.NewFileSet()

	err := filepath.WalkDir(uiRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			return nil
		}
		if filepath.Base(path) == "doc.go" {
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

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func hasSymbolPrefix(doc, name string) bool {
	return doc == name || strings.HasPrefix(doc, name+" ") || strings.HasPrefix(doc, name+"\n")
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// TestOpenSourceSanitizationAndDocLinks checks that no private/internal terms or
// retired identifiers leak into public files and that every relative Markdown link resolves.
func TestOpenSourceSanitizationAndDocLinks(t *testing.T) {
	root := repoRoot(t)
	privatePatterns := []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	}
	retiredPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Mila v0\.2|integration-integration`),
		regexp.MustCompile(`(?i)\bmira (?:你|can you|do you)`),
		regexp.MustCompile(`Mira\s*·|助手`),
		regexp.MustCompile(`MilaCodeLayout`),
		regexp.MustCompile(`mila_code_layout`),
		regexp.MustCompile(`ObjectMenu`),
		regexp.MustCompile(`object_menu`),
		regexp.MustCompile(`workbench-scenes\.md`),
		regexp.MustCompile(`settings-pages\.md`),
	}
	historicalDocs := map[string]bool{
		"docs/architecture/design-rationale.md": true,
		"docs/architecture/migration.md":        true,
	}

	mdLink := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "enhancements" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if rel == "tests/architecture/repo_hygiene_test.go" {
			return nil
		}

		ext := filepath.Ext(path)
		switch ext {
		case ".go", ".md", ".json", ".sh", ".py", ".html", ".js", ".css":
		default:
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		for _, rx := range privatePatterns {
			if m := rx.FindString(text); m != "" {
				t.Errorf("%s contains non-public/stale reference %q", rel, m)
			}
		}
		if !historicalDocs[rel] {
			for _, rx := range retiredPatterns {
				if m := rx.FindString(text); m != "" {
					t.Errorf("%s contains retired symbol/file reference %q", rel, m)
				}
			}
		}

		if ext == ".md" {
			stripped := markdownWithoutFences(text)
			for _, match := range mdLink.FindAllStringSubmatch(stripped, -1) {
				if err := relativeMarkdownLink(path, strings.TrimSpace(match[2])); err != nil {
					t.Errorf("%s has broken link %q: %v", rel, match[2], err)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
