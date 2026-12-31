package architecture_test

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/catalogref"
	"github.com/mira-lake/mila-ui/internal/gallery"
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
const historicalReference = "[Button-01](https://commit.preview.example.test/#components/ContextMeter-02?group=AI+Components)"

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
		{historicalReferenceFile, "#components/ContextMeter-02?group=AI+Components", true},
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

var catalogFormCodePattern = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*)-([0-9]+)$`)

type publicControlCatalog struct {
	families *catalogref.FamilyPackageIndex
	byName   map[string]string
	controls map[string]map[string]bool
}

func loadPublicControlCatalog(t *testing.T) *publicControlCatalog {
	t.Helper()
	cat := &publicControlCatalog{
		families: catalogref.NewFamilyPackageIndex(),
		byName:   make(map[string]string),
		controls: make(map[string]map[string]bool),
	}
	pkgNames := make(map[string]string)
	for relPath, f := range productionFiles(t) {
		pkgDir := path.Dir(relPath)
		if !isPublicRelPath(pkgDir) || f.file == nil {
			continue
		}
		pkgName := f.file.Name.Name
		if prev, seen := pkgNames[pkgDir]; !seen {
			pkgNames[pkgDir] = pkgName
			cat.families.AddPackage(pkgDir, pkgName)
			if _, exists := cat.byName[pkgName]; exists {
				cat.byName[pkgName] = ""
			} else {
				cat.byName[pkgName] = pkgDir
			}
		} else if prev != "" {
			pkgName = prev
		}
		imports := f.importNames()
		for _, decl := range f.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !catalogref.RendersControl(fn, imports) {
				continue
			}
			cat.families.AddControl(pkgDir, pkgName, fn.Name.Name)
			if cat.controls[pkgDir] == nil {
				cat.controls[pkgDir] = make(map[string]bool)
			}
			cat.controls[pkgDir][fn.Name.Name] = true
		}
	}
	return cat
}

func (cat *publicControlCatalog) snippetPackages(snippets []string) (used, rendered []string) {
	usedSet, renderedSet := map[string]bool{}, map[string]bool{}
	for _, code := range snippets {
		parse := func(src string) (*ast.File, error) {
			return parser.ParseFile(token.NewFileSet(), "", src, 0)
		}
		file, err := parse(code)
		fragment := err != nil
		if fragment {
			file, err = parse("package example\nfunc view() {\n" + code + "\n}")
			if err != nil {
				file, err = parse("package example\n" + code)
			}
		}
		if err != nil {
			continue
		}
		imports := make(map[string]string, len(file.Imports))
		for name, full := range fileImports(file) {
			imports[name] = full
		}
		resolvePkg := func(ident *ast.Ident) string {
			if ident == nil || ident.Obj != nil {
				return ""
			}
			if full, imported := imports[ident.Name]; imported {
				if pkg, local := strings.CutPrefix(full, modulePath+"/"); local && isPublicRelPath(pkg) {
					return pkg
				}
				return ""
			}
			if fragment {
				return cat.byName[ident.Name]
			}
			return ""
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok {
					if pkg := resolvePkg(id); pkg != "" {
						usedSet[pkg] = true
					}
				}
			case *ast.CallExpr:
				if sel, ok := catalogref.GenericBase(x.Fun).(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok {
						if pkg := resolvePkg(id); pkg != "" && cat.controls[pkg][sel.Sel.Name] {
							renderedSet[pkg] = true
						}
					}
				}
			}
			return true
		})
	}
	for pkg := range usedSet {
		used = append(used, pkg)
	}
	for pkg := range renderedSet {
		rendered = append(rendered, pkg)
	}
	slices.Sort(used)
	slices.Sort(rendered)
	return used, rendered
}

type catalogFormClaim struct {
	Code         string
	Guide        string
	SnippetPkgs  []string
	RenderedPkgs []string
}

func catalogCodeNameProblems(claims []catalogFormClaim, cat *publicControlCatalog) []string {
	var problems []string
	spelling := make(map[string]string)
	nums := make(map[string][]int)
	familyOwner := make(map[string]string)

	for _, claim := range claims {
		m := catalogFormCodePattern.FindStringSubmatch(claim.Code)
		if m == nil {
			problems = append(problems, fmt.Sprintf("invalid catalog code format %q", claim.Code))
			continue
		}
		family, suffix := m[1], m[2]
		n, err := strconv.Atoi(suffix)
		if err != nil || n < 1 || suffix != fmt.Sprintf("%02d", n) {
			problems = append(problems, fmt.Sprintf("invalid two-digit suffix in %q", claim.Code))
			continue
		}
		key := strings.ToLower(family)
		if prev, ok := spelling[key]; ok && prev != family {
			problems = append(problems, fmt.Sprintf("inconsistent catalog code casing %q vs %q", prev, family))
		} else {
			spelling[key] = family
		}
		nums[key] = append(nums[key], n)

		if family == "DesignFoundation" {
			continue
		}
		// Status Bar Entries is a composition. Keep the plan as its
		// primary guide and require the example to render all three entries.
		if claim.Code == "StatusEntry-01" {
			for _, pkg := range []string{"x/todo", "x/goal", "x/taskmonitor"} {
				if !slices.Contains(claim.RenderedPkgs, pkg) {
					problems = append(problems, fmt.Sprintf("%s must render %s", claim.Code, pkg))
				}
			}
			family = "Todo"
		}
		pkg, cands := cat.families.Resolve(family)
		if pkg == "" {
			if len(cands) > 1 {
				problems = append(problems, fmt.Sprintf("catalog code family %q is ambiguous across packages %v", family, cands))
			} else {
				problems = append(problems, fmt.Sprintf("catalog code family %q does not match any public package or exported control", family))
			}
			continue
		}
		if prev, ok := familyOwner[key]; ok && prev != pkg {
			problems = append(problems, fmt.Sprintf("catalog code family %q maps to multiple packages %q and %q", family, prev, pkg))
		} else {
			familyOwner[key] = pkg
		}

		guidePkgs := catalogref.CanonicalPackagesFor(claim.Guide)
		if len(claim.SnippetPkgs) > 0 {
			if !slices.Contains(claim.SnippetPkgs, pkg) {
				problems = append(problems, fmt.Sprintf("%s belongs to %s, but its example uses %v", claim.Code, pkg, claim.SnippetPkgs))
				continue
			}
			guideRendered := slices.ContainsFunc(claim.RenderedPkgs, func(p string) bool {
				return slices.Contains(guidePkgs, p)
			})
			if guideRendered && !slices.Contains(guidePkgs, pkg) {
				problems = append(problems, fmt.Sprintf("%s belongs to %s, which conflicts with guide %q packages %v", claim.Code, pkg, claim.Guide, guidePkgs))
			}
		} else if len(guidePkgs) > 0 && !slices.Contains(guidePkgs, pkg) {
			problems = append(problems, fmt.Sprintf("%s belongs to %s, which is not in guide %q packages %v", claim.Code, pkg, claim.Guide, guidePkgs))
		}
	}

	for key, seq := range nums {
		slices.Sort(seq)
		for i, n := range seq {
			if want := i + 1; n != want {
				problems = append(problems, fmt.Sprintf("catalog code family %q has non-consecutive suffix %02d, want %02d", spelling[key], n, want))
				break
			}
		}
	}
	return problems
}

func TestCatalogFormCodesMatchPublicCodeNames(t *testing.T) {
	cat := loadPublicControlCatalog(t)
	rawExamples, err := os.ReadFile(filepath.Join(repoRoot(t), "cmd", "mila-ui-mcp", "gallery-examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var examples map[string][]string
	if err := json.Unmarshal(rawExamples, &examples); err != nil {
		t.Fatal(err)
	}

	entries := gallery.Catalog()
	claims := make([]catalogFormClaim, 0, len(entries))
	for _, entry := range entries {
		used, rendered := cat.snippetPackages(examples[entry.Code])
		claims = append(claims, catalogFormClaim{
			Code:         entry.Code,
			Guide:        entry.Guide,
			SnippetPkgs:  used,
			RenderedPkgs: rendered,
		})
	}
	for _, problem := range catalogCodeNameProblems(claims, cat) {
		t.Error(problem)
	}

	t.Run("fixtures", func(t *testing.T) {
		valid := []catalogFormClaim{
			{Code: "DesignFoundation-01", Guide: "design-foundation"},
			{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}, RenderedPkgs: []string{"ui/button"}},
			{Code: "Button-02", Guide: "button", SnippetPkgs: []string{"ui/button"}, RenderedPkgs: []string{"ui/button"}},
			{Code: "HoldButton-01", Guide: "button", SnippetPkgs: []string{"ui/holdbutton"}, RenderedPkgs: []string{"ui/holdbutton"}},
			{Code: "WorktreeActionMenu-01", Guide: "menu", SnippetPkgs: []string{"x/sidebar"}, RenderedPkgs: []string{"x/sidebar"}},
		}
		if problems := catalogCodeNameProblems(valid, cat); len(problems) != 0 {
			t.Fatalf("unexpected fixture problems: %v", problems)
		}
		for _, tc := range []struct {
			name   string
			claims []catalogFormClaim
			want   string
		}{
			{"unknown-family", []catalogFormClaim{{Code: "InventedWidget-01", Guide: "button"}}, "does not match any public package or exported control"},
			{"option-type", []catalogFormClaim{{Code: "Options-01", Guide: "button", SnippetPkgs: []string{"ui/button"}}}, "does not match any public package or exported control"},
			{"constructor-state", []catalogFormClaim{{Code: "NewState-01", Guide: "button", SnippetPkgs: []string{"ui/button"}}}, "does not match any public package or exported control"},
			{"constructor-controller", []catalogFormClaim{{Code: "NewPanelReveal-01", Guide: "panel-reveal", SnippetPkgs: []string{"ui/motion"}}}, "does not match any public package or exported control"},
			{"style-helper", []catalogFormClaim{{Code: "StyleButton-01", Guide: "button", SnippetPkgs: []string{"ui/button"}}}, "does not match any public package or exported control"},
			{"ambiguous-bare-control", []catalogFormClaim{{Code: "Panel-01", Guide: "changes-panel", SnippetPkgs: []string{"x/changespanel"}}}, "ambiguous across packages"},
			{"three-digit-suffix", []catalogFormClaim{{Code: "Button-001", Guide: "button", SnippetPkgs: []string{"ui/button"}}}, "invalid two-digit suffix"},
			{"one-digit-suffix", []catalogFormClaim{{Code: "Button-1", Guide: "button", SnippetPkgs: []string{"ui/button"}}}, "invalid two-digit suffix"},
			{"non-consecutive", []catalogFormClaim{
				{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}},
				{Code: "Button-03", Guide: "button", SnippetPkgs: []string{"ui/button"}},
			}, "want 02"},
			{"duplicate", []catalogFormClaim{
				{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}},
				{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}},
			}, "want 02"},
			{"foreign-control-in-button", []catalogFormClaim{
				{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}, RenderedPkgs: []string{"ui/button"}},
				{Code: "Button-02", Guide: "button", SnippetPkgs: []string{"ui/holdbutton"}, RenderedPkgs: []string{"ui/holdbutton"}},
			}, "belongs to ui/button, but its example uses [ui/holdbutton]"},
			{"foreign-guide-with-helper-button", []catalogFormClaim{
				{Code: "Button-01", Guide: "button", SnippetPkgs: []string{"ui/button"}, RenderedPkgs: []string{"ui/button"}},
				{Code: "Button-02", Guide: "slider", SnippetPkgs: []string{"ui/button", "ui/slider"}, RenderedPkgs: []string{"ui/button", "ui/slider"}},
			}, "conflicts with guide \"slider\""},
			{"foreign-guide-without-snippet", []catalogFormClaim{
				{Code: "Button-01", Guide: "button"},
				{Code: "Button-02", Guide: "slider"},
			}, "not in guide \"slider\""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				problems := catalogCodeNameProblems(tc.claims, cat)
				if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), tc.want) {
					t.Fatalf("problems = %v, want substring %q", problems, tc.want)
				}
			})
		}
	})
}
