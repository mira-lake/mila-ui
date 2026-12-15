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

func showcaseImportAllowed(path, self string, externalTest bool, std []string) bool {
	if externalTest && path == self {
		return true
	}
	if strings.Contains("/"+path+"/", "/internal/") || strings.Contains("/"+path+"/", "/vendor/") {
		return false
	}
	return slices.Contains(std, path) || path == sdkRuntimePath || strings.HasPrefix(path, sdkRuntimePath+"/") || isPublicImportPath(path)
}

// TestShowcaseBlackBoxImports verifies that standalone showcase packages under
// internal/showcase/ consume only Go standard library packages, MyGo, and
// public github.com/mira-lake/mila-ui/ui/* or x/* APIs. Production files may not
// import any internal/* package (including sibling showcase packages) or
// unapproved third-party dependencies; external *_test.go files may additionally
// import only the showcase package under test.
func TestShowcaseBlackBoxImports(t *testing.T) {
	root := repoRoot(t)
	showcaseRoot := filepath.Join(root, "internal", "showcase")
	if _, err := os.Stat(showcaseRoot); os.IsNotExist(err) {
		return
	}

	std := standardLibraryImports(t, root)
	std = append(std, standardLibraryImports(t, root, "GOOS=js", "GOARCH=wasm")...)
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
		externalTest := strings.HasSuffix(d.Name(), "_test.go") && strings.HasSuffix(file.Name.Name, "_test")

		for _, imp := range file.Imports {
			impPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				t.Errorf("%s: invalid import literal %s: %v", rel, imp.Path.Value, unquoteErr)
				continue
			}
			if !showcaseImportAllowed(impPath, selfPkg, externalTest, std) {
				t.Errorf("%s: black-box showcase must not import %s (only stdlib, MyGo, and public ui/* or x/* APIs are allowed)", rel, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", showcaseRoot, err)
	}
}

func TestShowcaseImportFixtures(t *testing.T) {
	const self = modulePath + "/internal/showcase/sample"
	for _, tc := range []struct {
		path           string
		external, want bool
	}{
		{"time", false, true},
		{"vendor/extra", false, false},
		{"example/module", false, false},
		{sdkRuntimePath + "/style", false, true},
		{mygoUIImportPath, true, true},
		{milaUIPrefix + "theme", false, true},
		{milaXPrefix + "session", false, true},
		{milaXPrefix + "session/internal/private", false, false},
		{milaXPrefix + "vendor", false, false},
		{modulePath + "/xfoo", false, false},
		{modulePath + "/x", false, false},
		{self, true, true},
		{self, false, false},
		{self + "/peer", true, false},
		{modulePath + "/internal/uishared", true, false},
		{milaUIPrefix + "sample/internal/private", false, false},
		{sdkRuntimePath + "/internal/reactive", false, false},
		{sdkRuntimePath + "extra", false, false},
		{"example.org/ui", true, false},
	} {
		if got := showcaseImportAllowed(tc.path, self, tc.external, []string{"time", "vendor/extra"}); got != tc.want {
			t.Errorf("allow %q (external test %t) = %t, want %t", tc.path, tc.external, got, tc.want)
		}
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
	imports := f.importNames()
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "New" && fn.Type.Params.NumFields() == 0 {
			// Only immediate Now calls can seed initial data. A callback, a
			// saved clock function or a timer outlives the constructor.
			remaining := wallClockUses(decl, f.info, imports)
			if remaining == 0 {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch v := n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					if count := wallClockUses(n, f.info, imports); count > 0 {
						problems = append(problems, "wall clock in constructor callback")
						remaining -= count
					}
					return false
				case *ast.CallExpr:
					if gateMember(f, v.Fun, "time") == "Now" {
						remaining--
					}
				}
				return true
			})
			if remaining > 0 {
				problems = append(problems, "non-seed wall clock in constructor")
			}
			continue
		}
		if wallClockUses(decl, f.info, imports) > 0 {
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
	const imports = `import (u "github.com/egoist/mygo/ui";s "github.com/egoist/mygo/style";"time")`
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"seed and binding", `func New()time.Time{return time.Now()};func draw(e u.Element,n float32){e.Style(s.Radius(n))}`, nil},
		{"style", `func draw(e u.Element,c s.Color){_=s.Color{A:255};_=c.Alpha(.5);e.Style(s.Radius(4));_="monospace";_=time.Now()}`, []string{"hardcoded color", "literal monospace font", "radius 4", "static alpha", "wall clock outside seed constructor"}},
		{"worker", `var _ u.Element;var _ s.Color;func New(){go func(){_=time.Now()}()}`, []string{"wall clock in constructor callback"}},
		{"saved clock", `var _ u.Element;var _ s.Color;func New()func()time.Time{return time.Now}`, []string{"non-seed wall clock in constructor"}},
		{"constructor timer", `var _ u.Element;var _ s.Color;func New(){_=time.After(time.Second)}`, []string{"non-seed wall clock in constructor"}},
		{"posted callback", `var _ s.Color;func New(){u.Current().Post(func(){_=time.Now()})}`, []string{"wall clock in constructor callback"}},
		{"window time", `func draw(c *u.Context){_=s.Color{};_=c.Now().Add(time.Second)}`, nil},
		{"method", `type view struct{el u.Element;ink s.Color};func(view) New(){_=time.Now()}`, []string{"wall clock outside seed constructor"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := appearanceFixture(t, imports+"\n"+tc.body)
			got := showcaseProblems(f)
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
