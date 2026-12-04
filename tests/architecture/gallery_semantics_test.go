package architecture_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func retiredCatalogGroup(text string) string {
	for _, old := range []string{
		"视觉标准", "基础控件", "专业组件", "工作台与场景", "AI 组件",
		"Visual Standards", "Basic Controls", "Professional Components", "Workbench & Scenarios", "AI Components",
	} {
		if strings.Contains(text, old) {
			return old
		}
	}
	return ""
}

// Resolve the same package constants and literal tables used by the browser.
func supportedCatalogGroups(files map[string]productionFile) (map[string]bool, error) {
	groups := map[string]bool{}
	for path, f := range files {
		if !strings.HasPrefix(path, "internal/gallery/") || f.info == nil {
			continue
		}
		for n := range ast.Preorder(f.file) {
			v, ok := n.(*ast.ValueSpec)
			if !ok || len(v.Names) != 1 || len(v.Values) != 1 {
				continue
			}
			obj := f.info.Defs[v.Names[0]]
			if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
				continue
			}
			name := obj.Name()
			if name != "browserGroups" && name != "catalogCategories" && name != "catalogPartitions" {
				continue
			}
			table, ok := ast.Unparen(v.Values[0]).(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("%s: %s requires a literal table", path, name)
			}
			for _, item := range table.Elts {
				value := item
				if name == "catalogPartitions" {
					value = nil
					if part, ok := item.(*ast.CompositeLit); ok {
						for _, field := range part.Elts {
							kv, ok := field.(*ast.KeyValueExpr)
							if !ok {
								continue
							}
							if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "name" {
								value = kv.Value
								break
							}
						}
					}
				}
				c := f.info.Types[value].Value
				if c == nil || c.Kind() != constant.String {
					return nil, fmt.Errorf("%s: %s requires constant string group names", path, name)
				}
				groups[constant.StringVal(c)] = true
			}
		}
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("no supported catalog groups found")
	}
	return groups, nil
}

var catalogQuery = regexp.MustCompile(`#components(?:/[^?#[:space:]()]*)?\?([^#[:space:]()]*)`)

const historicalReferenceFile = "internal/gallery/catalog_reference_test.go"
const historicalReference = "[Button-01](https://commit.preview.example.test/#components/Context-02?group=AI+Components)"

func invalidCatalogRoute(path, literal string, groups map[string]bool) bool {
	if path == historicalReferenceFile && literal == historicalReference {
		return false
	}
	for _, match := range catalogQuery.FindAllStringSubmatch(literal, -1) {
		query, err := url.ParseQuery(match[1])
		if err != nil {
			return true
		}
		for _, group := range query["group"] {
			if group != "" && !groups[group] {
				return true
			}
		}
	}
	return false
}

func TestNoRetiredCatalogTaxonomyReferences(t *testing.T) {
	root := repoRoot(t)
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := supportedCatalogGroups(productionFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		switch {
		case (strings.HasPrefix(path, "docs/") || strings.HasPrefix(path, ".agents/skills/mila-ui/")) &&
			strings.HasSuffix(path, ".md") && path != "docs/architecture/migration.md":
			data, err := os.ReadFile(filepath.Join(root, path))
			if err != nil {
				t.Fatal(err)
			}
			for i, line := range strings.Split(string(data), "\n") {
				if g := retiredCatalogGroup(line); g != "" {
					t.Errorf("%s:%d: retired group %s", path, i+1, g)
				}
			}
		case strings.HasPrefix(path, "internal/gallery/") && strings.HasSuffix(path, "_test.go"):
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, filepath.Join(root, path), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for n := range ast.Preorder(file) {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				s, _ := strconv.Unquote(lit.Value)
				if invalidCatalogRoute(path, s, groups) {
					t.Errorf("%s:%d: unsupported catalog route %s", path, set.Position(lit.Pos()).Line, s)
				}
			}
		}
	}
}

func TestCatalogReferenceFixtures(t *testing.T) {
	groups := map[string]bool{"内容与集合": true}
	if retiredCatalogGroup("基础控件 / 标签") == "" ||
		retiredCatalogGroup("Basic Controls → Input") == "" ||
		retiredCatalogGroup("内容与集合 / 标签") != "" {
		t.Fatal("document taxonomy")
	}
	for _, tc := range []struct {
		path, route string
		invalid     bool
	}{
		{"", "#components?group=unknown", true},
		{"", "#components?group=" + url.QueryEscape("内容与集合"), false},
		{"", "#components/button?group=unknown", true},
		{"", "#components/module/button?group=" + url.QueryEscape("内容与集合"), false},
		{historicalReferenceFile, historicalReference, false},
		{"internal/gallery/new_test.go", historicalReference, true},
		{historicalReferenceFile, "#components/Context-02?group=AI+Components", true},
	} {
		if got := invalidCatalogRoute(tc.path, tc.route, groups); got != tc.invalid {
			t.Errorf("%s %q: invalid=%t, want %t", tc.path, tc.route, got, tc.invalid)
		}
	}
}

func TestCatalogTableDiagnostics(t *testing.T) {
	for _, src := range []string{
		"var browserGroups=[]int{1}",
		"var g string;var browserGroups=[]string{g}",
		"func groups()[]string{return nil};var browserGroups=groups()",
		"var catalogCategories=[]string{}",
	} {
		f := appearanceFixture(t, src)
		if _, err := supportedCatalogGroups(map[string]productionFile{"internal/gallery/groups.go": f}); err == nil {
			t.Errorf("expected table diagnostic for %q", src)
		}
	}
}

// sectionStateAccess approximates state selection by looking for an if condition
// that reads ModuleStageOnly. It does not trace assignments, aliases, or switch guards.
func sectionStateAccess(fn *ast.FuncDecl) ast.Node {
	if fn.Recv == nil || !strings.HasSuffix(fn.Name.Name, "Sections") || fn.Type.Params.NumFields() == 0 {
		return nil
	}
	var forms ast.Node
	for n := range ast.Preorder(fn.Body) {
		idx, ok := n.(*ast.IndexExpr)
		if !ok {
			continue
		}
		if sel, ok := idx.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Forms" {
			forms = idx
			break
		}
	}
	if forms == nil {
		return nil
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			for node := range ast.Preorder(x.Cond) {
				if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Name == "ModuleStageOnly" {
					forms = nil
					return false
				}
			}
		}
		return forms != nil
	})
	return forms
}

func TestGalleryModuleAndDetailStateIsolation(t *testing.T) {
	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	for path, f := range productionFiles(t) {
		if !strings.HasPrefix(path, "internal/gallery/") {
			continue
		}
		for _, d := range f.file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				if bad := sectionStateAccess(fn); bad != nil {
					t.Errorf("%s:%d: %s selects detail state without branching on ModuleStageOnly", path, sources.fset.Position(bad.Pos()).Line, fn.Name)
				}
			}
		}
	}
}

func TestSectionStateFixtures(t *testing.T) {
	for _, guard := range []string{"", "if s.Browser.ModuleStageOnly {d=s.Previews[i]}"} {
		f := parseFixture(t, "package fixture;func(s *State) panelSections(i int){d:=s.Forms[i];"+guard+";_=d}")
		if (sectionStateAccess(f.Decls[0].(*ast.FuncDecl)) == nil) != (guard != "") {
			t.Fatal(guard)
		}
	}
}
