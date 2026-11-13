package architecture_test

import (
	"go/ast"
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
	forbiddenFiles := map[string]bool{
		"panels.go":      true,
		"fields.go":      true,
		"collections.go": true,
		"misc.go":        true,
		"utils.go":       true,
		"helpers.go":     true,
		"common.go":      true,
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
		if forbiddenFiles[name] || strings.HasSuffix(name, "_parts.go") {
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
			parsed, err := parser.ParseFile(fset, filepath.Join(dir, fn), nil, parser.PackageClauseOnly)
			if err != nil {
				t.Errorf("parse tests/%s/%s: %v", name, fn, err)
				continue
			}
			if parsed.Name.Name != expectedPkg {
				t.Errorf("tests/%s/%s declares package %q; want black-box %q", name, fn, parsed.Name.Name, expectedPkg)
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

// TestStrictLayerDAG verifies that all library packages follow a strict acyclic
// topological layering and never import application/gallery or CLI packages.
func TestStrictLayerDAG(t *testing.T) {
	root := repoRoot(t)
	layerRank := map[string]int{
		// Layer 0: Leaf foundations & pure helpers
		"internal/uishared/i18n": 0,
		"internal/uishared/hold": 0,
		"ui/icons":               0,
		"ui/icons/brands":        0,
		"ui/motion":              0,
		"ui/split":               0,
		"ui/theme":               0,

		// Layer 1: Atomic visual & control primitives
		"ui/badge":                    1,
		"ui/button":                   1,
		"ui/card":                     1,
		"ui/checkbox":                 1,
		"ui/descriptions":             1,
		"ui/heatmap":                  1,
		"ui/link":                     1,
		"ui/radiocard":                1,
		"ui/tag":                      1,
		"internal/uikernel/gaugecore": 1,

		// Layer 2: Inputs, surfaces & base collections
		"ui/chart":                      2,
		"ui/gauge":                      2,
		"ui/input":                      2,
		"ui/segmented":                  2,
		"ui/surface":                    2,
		"ui/table":                      2,
		"ui/tabs":                       2,
		"internal/uikernel/terraincore": 2,

		// Layer 3: Stateful pickers, menus, status & shared chrome
		"ui/calendar":                   3,
		"ui/menu":                       3,
		"ui/notification":               3,
		"ui/picker":                     3,
		"ui/slider":                     3,
		"ui/status":                     3,
		"ui/terrain":                    3,
		"ui/textarea":                   3,
		"ui/treetable":                  3,
		"internal/uishared/codechrome":  3,
		"internal/uikernel/workingcore": 3,

		// Layer 4: Composite navigation, meters & explorer kernel
		"ui/breadcrumb":                  4,
		"ui/checklist":                   4,
		"ui/codeblock":                   4,
		"ui/menubar":                     4,
		"ui/meter":                       4,
		"ui/sidebar":                     4,
		"ui/stepper":                     4,
		"ui/toggle":                      4,
		"ui/working":                     4,
		"internal/uikernel/filetreecore": 4,

		// Layer 5: Rich document & explorer widgets
		"ui/diffviewer": 5,
		"ui/filetree":   5,
		"ui/markdown":   5,

		// Layer 6: Composite multi-surface code editor
		"ui/codeeditor": 6,
	}

	fset := token.NewFileSet()
	for _, tree := range []string{"ui", "internal/uikernel", "internal/uishared"} {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			pkgRel, _ := filepath.Rel(root, filepath.Dir(path))
			pkgRel = filepath.ToSlash(pkgRel)
			srcRank, ok := layerRank[pkgRel]
			if !ok {
				t.Errorf("unregistered library package %q; assign its explicit DAG rank in TestStrictLayerDAG", pkgRel)
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse %s: %v", path, err)
				return nil
			}
			for _, imp := range f.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				if !strings.HasPrefix(impPath, modulePath+"/") {
					continue
				}
				depRel := strings.TrimPrefix(impPath, modulePath+"/")
				if strings.HasPrefix(depRel, "internal/gallery") || strings.HasPrefix(depRel, "cmd/") || strings.HasPrefix(depRel, "tests/") {
					t.Errorf("library package %s must never import %s", pkgRel, depRel)
					continue
				}
				depRank, known := layerRank[depRel]
				if !known {
					t.Errorf("library package %s imports unknown internal package %s", pkgRel, depRel)
					continue
				}
				if depRank >= srcRank {
					t.Errorf("DAG layer violation: %s (rank %d) imports %s (rank %d); dependencies must point strictly downward", pkgRel, srcRank, depRel, depRank)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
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
			return nil
		}

		for _, decl := range f.Decls {
			switch gd := decl.(type) {
			case *ast.FuncDecl:
				if !gd.Name.IsExported() {
					continue
				}
				name := gd.Name.Name
				doc := ""
				if gd.Doc != nil {
					doc = strings.TrimSpace(gd.Doc.Text())
				}
				if doc == "" {
					t.Errorf("%s: exported func %s is missing a GoDoc comment", rel, name)
				} else if !hasSymbolPrefix(doc, name) {
					t.Errorf("%s: GoDoc on func %s must start with %q; got %q", rel, name, name, firstLine(doc))
				}
			case *ast.GenDecl:
				if gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					if !ts.Name.IsExported() {
						continue
					}
					name := ts.Name.Name
					doc := ""
					if ts.Doc != nil {
						doc = strings.TrimSpace(ts.Doc.Text())
					} else if len(gd.Specs) == 1 && gd.Doc != nil {
						doc = strings.TrimSpace(gd.Doc.Text())
					}
					if doc == "" {
						t.Errorf("%s: exported type %s is missing a GoDoc comment", rel, name)
					} else if !hasSymbolPrefix(doc, name) {
						t.Errorf("%s: GoDoc on type %s must start with %q; got %q", rel, name, name, firstLine(doc))
					}
				}
			}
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

	fencedBlock := regexp.MustCompile("(?s)```.*?```")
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
			stripped := fencedBlock.ReplaceAllString(text, "")
			dir := filepath.Dir(path)
			for _, match := range mdLink.FindAllStringSubmatch(stripped, -1) {
				target := strings.TrimSpace(match[2])
				if target == "" ||
					strings.HasPrefix(target, "http://") ||
					strings.HasPrefix(target, "https://") ||
					strings.HasPrefix(target, "mailto:") ||
					strings.HasPrefix(target, "#") {
					continue
				}
				filePart := strings.SplitN(target, "#", 2)[0]
				resolved := filepath.Clean(filepath.Join(dir, filePart))
				if _, err := os.Stat(resolved); err != nil {
					t.Errorf("%s has broken relative link %q", rel, target)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
