package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func isStdlibImport(impPath string) bool {
	first, _, _ := strings.Cut(impPath, "/")
	return first != "" && !strings.Contains(first, ".")
}

// TestShowcaseBlackBoxImports verifies that standalone showcase packages under
// internal/showcase/ consume only Go standard library packages, MyGo, and
// public github.com/mira-lake/mila-ui/ui/* APIs. Production files may not
// import any internal/* package (including sibling showcase packages) or
// unapproved third-party dependencies; external *_test.go files may additionally
// import only the showcase package under test.
func TestShowcaseBlackBoxImports(t *testing.T) {
	root := repoRoot(t)
	showcaseRoot := filepath.Join(root, "internal", "showcase")
	if _, err := os.Stat(showcaseRoot); os.IsNotExist(err) {
		return
	}

	fset := token.NewFileSet()
	err := filepath.WalkDir(showcaseRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", path, parseErr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		pkgRelDir := filepath.ToSlash(filepath.Dir(rel))
		selfPkg := modulePath + "/" + pkgRelDir
		isTestFile := strings.HasSuffix(d.Name(), "_test.go")

		for _, imp := range file.Imports {
			impPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				t.Errorf("%s: invalid import literal %s: %v", rel, imp.Path.Value, unquoteErr)
				continue
			}
			switch {
			case isStdlibImport(impPath):
			case impPath == "github.com/egoist/mygo" || strings.HasPrefix(impPath, "github.com/egoist/mygo/"):
			case strings.HasPrefix(impPath, modulePath+"/ui/"):
			case isTestFile && impPath == selfPkg:
			default:
				t.Errorf("%s: black-box showcase must not import %s (only stdlib, MyGo, and public ui/* APIs are allowed)", rel, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", showcaseRoot, err)
	}
}

func showcaseProblems(f productionFile) []string {
	var problems []string
	debt := tokenCounter(f)(f.file)
	if debt.colorLit > 0 {
		problems = append(problems, "hardcoded color")
	}
	if debt.staticAlpha > 0 {
		problems = append(problems, "static alpha")
	}
	for _, expr := range radiusViolations(f) {
		problems = append(problems, "radius "+types.ExprString(expr))
	}
	for n := range ast.Preorder(f.file) {
		if monoLiteral(n) {
			problems = append(problems, "literal monospace font")
		}
	}
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "New" && fn.Type.Params.NumFields() == 0 {
			// Callbacks installed by a constructor still run after initialization.
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.FuncLit); ok {
					if wallClockUses(lit, f.info, nil) > 0 {
						problems = append(problems, "wall clock in constructor callback")
					}
					return false
				}
				return true
			})
			continue
		}
		if wallClockUses(decl, f.info, nil) > 0 {
			problems = append(problems, "wall clock outside seed constructor")
		}
	}
	return problems
}

func TestShowcaseConsumerContracts(t *testing.T) {
	for name, f := range productionFiles(t) {
		if strings.HasPrefix(name, "internal/showcase/") {
			for _, p := range showcaseProblems(f) {
				t.Errorf("%s: %s", name, p)
			}
		}
	}
}

func TestShowcaseConsumerFixtures(t *testing.T) {
	const imports = `import (u "github.com/egoist/mygo/ui";"time")`
	for _, tc := range []struct {
		body string
		want []string
	}{
		{`func New()time.Time{return time.Now()};func draw(e u.Element,n float32){e.Radius(n)}`, nil},
		{`func draw(e u.Element,c u.Color){_=u.Color{A:255};_=c.Alpha(.5);e.Radius(4);_="monospace";_=time.Now()}`, []string{"hardcoded color", "literal monospace font", "radius 4", "static alpha", "wall clock outside seed constructor"}},
		{`var _ u.Element;func New(){go func(){_=time.Now()}()}`, []string{"wall clock in constructor callback"}},
	} {
		f := appearanceFixture(t, imports+"\n"+tc.body)
		p := showcaseProblems(f)
		slices.Sort(p)
		if !slices.Equal(p, tc.want) {
			t.Fatalf("got %v, want %v", p, tc.want)
		}
	}
}
