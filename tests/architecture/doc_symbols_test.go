package architecture_test

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var documentMemberReference = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*(?:\.[A-Z][A-Za-z0-9_]*)+)(\*)?`)

var skillSymbolReference = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*)(\*)?`)

func TestPublicDocumentSymbols(t *testing.T) {
	root := repoRoot(t)
	exports := loadPublicUIExports(t)
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		for _, msg := range unknownDocumentSymbols(path, string(data), exports) {
			t.Error(msg)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGalleryExamplesSymbols(t *testing.T) {
	root := repoRoot(t)
	exports := loadPublicUIExports(t)
	idx, err := cachedPublicUITypeIndex()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "cmd", "mila-ui-mcp", "gallery-examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var examples map[string][]string
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	codes := make([]string, 0, len(examples))
	for code := range examples {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		for i, snippet := range examples[code] {
			fenced := "```go\n" + snippet + "\n```\n"
			loc := fmt.Sprintf("cmd/mila-ui-mcp/gallery-examples.json[%s#%d]", code, i)
			for _, msg := range unknownDocumentSymbolsWithIndex(loc, fenced, exports, idx) {
				t.Error(msg)
			}
		}
	}
}

// Only the exact previous spellings being explained in the migration
// guide can refer to removed APIs. Check the replacement like any other text.
var otherDocumentAPIs = map[string][]string{
	"docs/architecture/migration.md": {
		"`button.ButtonOptions{Style: button.ButtonStyle{}}`",
		"`notification.State.Close(c, id)`",
		"`menu.ActionMenuState.Armed`",
	},
}

func TestDocumentSymbolExceptionSpans(t *testing.T) {
	root := repoRoot(t)
	for file, spans := range otherDocumentAPIs {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Error(err)
			continue
		}
		prose, _ := documentExamples(string(data))
		for _, span := range spans {
			if !strings.Contains(prose, span) {
				t.Errorf("%s: remove the unused symbol exception for %s", file, span)
			}
		}
	}
}

func unknownDocumentSymbols(filename, text string, exports map[string]map[string]bool) []string {
	idx, err := cachedPublicUITypeIndex()
	if err != nil {
		return []string{err.Error()}
	}
	return unknownDocumentSymbolsWithIndex(filename, text, exports, idx)
}

func unknownDocumentSymbolsWithIndex(filename, text string, exports map[string]map[string]bool, idx *publicUITypeIndex) []string {
	prose, blocks := documentExamples(text)
	for _, span := range otherDocumentAPIs[filename] {
		prose = strings.ReplaceAll(prose, span, "")
	}
	var references strings.Builder
	references.WriteString(prose)
	var pageImports documentImports
	var hasImportBlock bool
	for _, file := range blocks {
		imports := pageImports
		explicit := len(file.Imports) > 0
		if explicit {
			imports = exampleImports(file)
			// Fragments inherit the page's import block, or the first example
			// that imports this library. Complete programs have their own scope.
			if isImportBlock(file) {
				pageImports, hasImportBlock = imports, true
			} else if !hasImportBlock && (pageImports.paths == nil || !pageImports.hasLibrary && imports.hasLibrary) {
				pageImports = imports
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || !sel.Sel.IsExported() {
				return true
			}
			id, chain := documentSelector(sel)
			if id == nil || id.Obj != nil {
				return true // A field or method on a value declared in the example.
			}
			pkg := id.Name
			if imported, ok := imports.paths[id.Name]; ok {
				if !isPublicImportPath(imported) {
					return true
				}
				pkg = path.Base(imported)
			} else if explicit || imports.hasLibrary {
				return true // A host binding outside the documented imports.
			}
			fmt.Fprintf(&references, "\n%s.%s", pkg, strings.Join(chain, "."))
			return true
		})
	}
	text = references.String()
	errs := unknownSkillSymbols(filename, text, exports)
	errs = append(errs, checkComponentDocGoTypes(filename, prose, pageImports, idx)...)
	seen := map[string]bool{}
	for _, m := range documentMemberReference.FindAllStringSubmatch(text, -1) {
		name, chain := m[1], strings.Split(m[2], ".")
		if m[3] != "" || !exports[name][chain[0]] {
			continue
		}
		if idx == nil {
			continue
		}
		var pkg *types.Package
		for _, relPath := range idx.byName[name] {
			if candidate := idx.byPath[relPath]; candidate != nil && candidate.Scope().Lookup(chain[0]) != nil {
				pkg = candidate
				break
			}
		}
		if pkg == nil {
			for _, prefix := range publicRootPrefixes {
				if candidate := idx.byPath[prefix+name]; candidate != nil && candidate.Scope().Lookup(chain[0]) != nil {
					pkg = candidate
					break
				}
			}
		}
		if pkg == nil {
			continue
		}
		obj := pkg.Scope().Lookup(chain[0])
		if obj == nil {
			continue
		}
		_, problem := walkTypeMemberChain(name+"."+chain[0], unwrapExportedType(obj.Type()), chain[1:])
		if problem != "" && !seen[problem] {
			seen[problem] = true
			errs = append(errs, filename+": "+problem)
		}
	}
	return errs
}

func checkComponentDocGoTypes(filename, prose string, pageImports documentImports, idx *publicUITypeIndex) []string {
	if idx == nil || !strings.HasPrefix(filename, "docs/components/") {
		return nil
	}
	sc := &symbolChecker{idx: idx, claimedByName: map[string][]*types.Package{}, seenErr: map[string]bool{}}
	for alias, impPath := range pageImports.paths {
		if rel, ok := strings.CutPrefix(impPath, modulePath+"/"); ok && idx.byPath[rel] != nil {
			sc.claimedByName[alias] = append(sc.claimedByName[alias], idx.byPath[rel])
		} else if ext := idx.externalPkgs[path.Base(impPath)]; ext != nil && alias != path.Base(impPath) {
			sc.claimedByName[alias] = append(sc.claimedByName[alias], ext)
		}
	}
	knownPkg := func(n string) bool {
		return len(sc.claimedByName[n]) > 0 || len(idx.byName[n]) == 1 || idx.externalPkgs[n] != nil
	}
	for _, sp := range extractInlineCodeSpanLocs(prose) {
		span := strings.TrimSpace(sp.text)
		if isNonGoCodeSpan(span) || strings.Contains(span, "*") {
			continue
		}
		expr, err := parser.ParseExpr(normalizePlaceholderDots(span))
		if err != nil {
			continue
		}
		switch e := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			if id, chain := documentSelector(e); id != nil && len(chain) > 0 && !ast.IsExported(id.Name) && knownPkg(id.Name) {
				sc.validateExpr(span, e)
			}
		case *ast.CompositeLit:
			if sel, ok := ast.Unparen(e.Type).(*ast.SelectorExpr); ok {
				if id, chain := documentSelector(sel); id != nil && id.Obj == nil && len(chain) == 1 && knownPkg(id.Name) {
					sc.validateExpr(span, e)
				}
			}
		}
	}
	for i, msg := range sc.errs {
		sc.errs[i] = filename + ": " + msg
	}
	return sc.errs
}

// Unwrap method expressions such as (*pkg.State).Close. A local receiver
// or a call result belongs to the example, outside the package namespace.
func documentSelector(expr ast.Expr) (*ast.Ident, []string) {
	var chain []string
	for {
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			slices.Reverse(chain)
			return x, chain
		case *ast.SelectorExpr:
			chain = append(chain, x.Sel.Name)
			expr = x.X
		case *ast.StarExpr:
			expr = x.X
		case *ast.IndexExpr:
			expr = x.X
		case *ast.IndexListExpr:
			expr = x.X
		default:
			return nil, nil
		}
	}
}

func isImportBlock(file *ast.File) bool {
	for _, decl := range file.Decls {
		if group, ok := decl.(*ast.GenDecl); !ok || group.Tok != token.IMPORT {
			return false
		}
	}
	return len(file.Imports) != 0
}

type documentImports struct {
	paths      map[string]string
	hasLibrary bool
}

func exampleImports(file *ast.File) documentImports {
	imports := documentImports{paths: make(map[string]string, len(file.Imports))}
	for name, importPath := range fileImports(file) {
		imports.paths[name] = importPath
		imports.hasLibrary = imports.hasLibrary || isPublicImportPath(importPath)
	}
	return imports
}

var documentFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// documentExamples separates prose from fenced content. Only Go blocks
// contribute selectors; strings, comments and non-Go samples are data.
func documentExamples(text string) (string, []*ast.File) {
	var prose, code strings.Builder
	var blocks []*ast.File
	var fence string
	var goBlock bool
	for line := range strings.Lines(text) {
		m := documentFence.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		switch {
		case fence == "" && (m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`"))):
			prose.WriteString(line)
		case fence == "":
			info := strings.Fields(m[2])
			fence, goBlock = m[1], len(info) > 0 && info[0] == "go"
		case m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
			if goBlock {
				blocks = append(blocks, parseDocumentExample(code.String()))
				code.Reset()
			}
			fence = ""
		case goBlock:
			code.WriteString(line)
		}
	}
	if fence != "" && goBlock {
		blocks = append(blocks, parseDocumentExample(code.String()))
	}
	return prose.String(), blocks
}

func parseDocumentExample(src string) *ast.File {
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "", src, parser.PackageClauseOnly); err == nil {
		file, _ := parser.ParseFile(fset, "", src, 0)
		return file
	}
	const header = "package example\n"
	decls, err := parser.ParseFile(fset, "", header+src, 0)
	if err == nil || len(decls.Imports) > 0 || slices.ContainsFunc(decls.Decls, func(decl ast.Decl) bool {
		_, function := decl.(*ast.FuncDecl)
		return function
	}) {
		// Imports and named functions can only occur at file scope. Preserve
		// their parsed selectors when the body contains a placeholder.
		return decls
	}
	// Contextual snippets may contain placeholders. Use the parsed part of
	// the function body even when the complete example cannot compile alone.
	file, _ := parser.ParseFile(fset, "", header+"func example() {\n"+src+"\n}", 0)
	return file
}

func loadPublicUIExports(t *testing.T) map[string]map[string]bool {
	t.Helper()
	exports := map[string]map[string]bool{}
	walkPublicUIPackages(t, func(name string, _ *token.FileSet, source uiSource) {
		if strings.HasSuffix(name, "_test.go") {
			return
		}
		pkg := path.Base(path.Dir(name))
		symbols := exports[pkg]
		if symbols == nil {
			symbols = map[string]bool{}
			exports[pkg] = symbols
		}
		for _, decl := range source.syntax.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					symbols[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							symbols[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name.IsExported() {
								symbols[name.Name] = true
							}
						}
					}
				}
			}
		}
	})
	return exports
}

func checkSkillSymbols(t *testing.T, path, text string, exports map[string]map[string]bool) {
	t.Helper()
	for _, msg := range unknownSkillSymbols(path, text, exports) {
		t.Error(msg)
	}
}

func unknownSkillSymbols(path, text string, exports map[string]map[string]bool) []string {
	seen := map[string]bool{}
	var errs []string
	for _, match := range skillSymbolReference.FindAllStringSubmatch(text, -1) {
		pkg, sym, wildcard := match[1], match[2], match[3] == "*"
		pkgExports, ok := exports[pkg]
		if !ok {
			continue
		}
		key := pkg + "." + sym
		if wildcard {
			key += "*"
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		if wildcard {
			matched := false
			for exported := range pkgExports {
				if strings.HasPrefix(exported, sym) {
					matched = true
					break
				}
			}
			if !matched {
				errs = append(errs, fmt.Sprintf("%s refers to unknown exported symbol prefix %q in package %s", path, key, pkg))
			}
			continue
		}
		if !pkgExports[sym] {
			errs = append(errs, fmt.Sprintf("%s refers to unknown exported symbol %q in package %s", path, key, pkg))
		}
	}
	return errs
}

func TestSkillSymbolCheckDetectsStaleExports(t *testing.T) {
	exports := loadPublicUIExports(t)
	valid := "Use `button.Options`, `codeblock.CodeStyle*`, and `theme.TokensFor`."
	if got := unknownSkillSymbols("sample.md", valid, exports); len(got) != 0 {
		t.Fatalf("unexpected errors for valid symbols: %v", got)
	}
	stale := "Use `button.DoesNotExist` and `theme.NoSuchPrefix*`."
	if got := unknownSkillSymbols("sample.md", stale, exports); len(got) != 2 {
		t.Fatalf("expected 2 stale symbol errors, got %d: %v", len(got), got)
	}
}

func TestDocumentSymbolScopes(t *testing.T) {
	exports := map[string]map[string]bool{
		"chart": {"Plot": true}, "button": {"Options": true}, "settings": {"Row": true},
	}
	const text = `Use chart.StaleProse and chart.Pl*.
~~~go
import action "github.com/mira-lake/mila-ui/ui/button"
~~~
~~~go
package view

import (
	"github.com/mira-lake/mila-ui/ui/button"
	action "github.com/egoist/mygo/ui/chart"
)

func view() {
	_ = button.StaleProgram
	_ = action.Native
	button := struct{ Local int }{}
	_ = button.Local
}
var label = "button.StringLiteral" // button.Comment
~~~
~~~go
_ = action.Options{}
_ = action.StaleFragment
_ = settings.Email
~~~
~~~sh
echo chart.ShellOutput
~~~
`
	got := unknownDocumentSymbols("sample.md", text, exports)
	want := []string{"chart.StaleProse", "button.StaleProgram", "button.StaleFragment"}
	if len(got) != len(want) {
		t.Fatalf("symbol errors = %v, want only %v", got, want)
	}
	for i, symbol := range want {
		if !strings.Contains(got[i], symbol) {
			t.Errorf("error %d = %q, want %s", i, got[i], symbol)
		}
	}
}

func TestDocumentSymbolFragments(t *testing.T) {
	exports := map[string]map[string]bool{"chart": {"Plot": true}}
	for _, tc := range []struct{ name, text string }{
		{"SDK program before fragment", `~~~go
package example
import ui "github.com/egoist/mygo/ui"
var _ ui.Element
~~~
~~~go
_ = chart.Missing
~~~
`},
		{"only external page imports", `~~~go
import "time"
~~~
~~~go
_ = time.Second
_ = chart.Missing
~~~
`},
		{"partial declaration with import", `~~~go
import plots "github.com/mira-lake/mila-ui/ui/chart"
func draw() {
	_ = plots.Missing
	...
}
~~~
`},
		{"partial function declaration", "~~~go\nfunc draw() { _ = chart.Missing; ... }\n~~~\n"},
		{"annotated Go fence", "```go no-run\n_ = chart.Missing\n```\n"},
		{"prose after a code span", "```sample```\nUse `chart.Missing` here.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := unknownDocumentSymbols("sample.md", tc.text, exports)
			if len(got) != 1 || !strings.Contains(got[0], "chart.Missing") {
				t.Errorf("symbol errors = %v, want only chart.Missing", got)
			}
		})
	}
}

func TestDocumentSymbolMembers(t *testing.T) {
	exports := loadPublicUIExports(t)
	for _, tc := range []struct{ name, text string }{
		{"prose", "Use `motion.FramePace.Cap` and `motion.FramePace.NoSuchMethod`."},
		{"alias", `~~~go
import pace "github.com/mira-lake/mila-ui/ui/motion"
~~~
~~~go
_ = pace.FramePace.NoSuchMethod
_ = pace.FramePace.EffectiveFPS
~~~
`},
		{"pointer expression", "~~~go\n_ = (*motion.FramePace).NoSuchMethod\n~~~\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := unknownDocumentSymbols("sample.md", tc.text, exports)
			if len(got) != 1 || !strings.Contains(got[0], "motion.FramePace") || !strings.Contains(got[0], "NoSuchMethod") {
				t.Fatalf("expected one missing method, got %v", got)
			}
		})
	}
}

func TestDocumentSymbolTypesAliasHandling(t *testing.T) {
	fset := token.NewFileSet()
	src := `package prop
type Text = func() string
type Bool = func() bool
type Options struct { Label Text; Active Bool }
type OptionsAlias = Options
type OptionsPtr = *Options
`
	file, err := parser.ParseFile(fset, "prop.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check(modulePath+"/ui/prop", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	exports := map[string]map[string]bool{
		"prop": {"Text": true, "Bool": true, "Options": true, "OptionsAlias": true, "OptionsPtr": true},
	}
	idx := &publicUITypeIndex{
		byPath: map[string]*types.Package{"ui/prop": pkg},
		byName: map[string][]string{"prop": {"ui/prop"}},
	}

	valid := "Use `prop.Text`, `prop.Bool`, `prop.OptionsAlias.Label`, and `prop.OptionsPtr.Active`."
	if got := unknownDocumentSymbolsWithIndex("sample.md", valid, exports, idx); len(got) != 0 {
		t.Fatalf("valid alias doc symbols rejected: %v", got)
	}
	bad := "Use `prop.OptionsAlias.Missing` and `prop.Text.NoField`."
	got := unknownDocumentSymbolsWithIndex("sample.md", bad, exports, idx)
	if len(got) != 2 {
		t.Fatalf("expected 2 bad alias member errors, got %d: %v", len(got), got)
	}

	// Verify x/<pkg> imports and member checks resolve alongside ui/<pkg>.
	xFile, err := parser.ParseFile(fset, "session.go", `package session
type Options struct { Label string }
func Dot(o Options) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	xPkg, err := (&types.Config{}).Check(modulePath+"/x/session", fset, []*ast.File{xFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xExports := map[string]map[string]bool{
		"session": {"Options": true, "Dot": true},
	}
	xIdx := &publicUITypeIndex{
		byPath: map[string]*types.Package{"x/session": xPkg},
		byName: map[string][]string{"session": {"x/session"}},
	}
	xValid := "```go\nimport sess \"github.com/mira-lake/mila-ui/x/session\"\nvar _ = sess.Options.Label\n```\n"
	if got := unknownDocumentSymbolsWithIndex("x.md", xValid, xExports, xIdx); len(got) != 0 {
		t.Fatalf("valid x/session doc symbols rejected: %v", got)
	}
	xBad := "```go\nimport sess \"github.com/mira-lake/mila-ui/x/session\"\nvar _ = sess.Options.Missing\nvar _ = sess.MissingFunc\n```\n"
	if got := unknownDocumentSymbolsWithIndex("x.md", xBad, xExports, xIdx); len(got) != 2 {
		t.Fatalf("expected 2 bad x/session doc errors, got %d: %v", len(got), got)
	}
}

func TestComponentDocGoTypesChecks(t *testing.T) {
	exports := loadPublicUIExports(t)
	idx := loadPublicUITypeIndex(t)

	valid := "For `ui/menu` (press `Escape` to close), do not pass `Footer: []menu.MenuFooterAction{}` directly.\n" +
		"A `ui.StringValue` cannot accept an arbitrary `ui.Reader[string]` directly.\n" +
		"Use `menu.Entry` and `menu.ActionItem.Icon`.\n" +
		"```go\nimport \"github.com/mira-lake/mila-ui/ui/menu\"\n```\n" +
		"```go\nvar entry menu.Entry\n_ = menu.ActionItem{ID: \"x\", Icon: nil}\n_ = entry\n```\n"
	if got := unknownDocumentSymbolsWithIndex("docs/components/menu.md", valid, exports, idx); len(got) != 0 {
		t.Fatalf("valid component doc rejected: %v", got)
	}

	fset := token.NewFileSet()
	src := "package sample\ntype (\n\tRowOptions struct{ Title string }\n)\n"
	file, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check(modulePath+"/ui/sample", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sampleExports := map[string]map[string]bool{"sample": {"RowOptions": true}}
	sampleIdx := &publicUITypeIndex{
		byPath: map[string]*types.Package{"ui/sample": pkg},
		byName: map[string][]string{"sample": {"ui/sample"}},
	}
	grouped := "Use `sample.RowOptions`, `sample.RowOptions.Title`, and `sample.RowOptions{Title: \"ok\"}`.\n"
	if got := unknownDocumentSymbolsWithIndex("docs/components/sample.md", grouped, sampleExports, sampleIdx); len(got) != 0 {
		t.Fatalf("grouped type declaration rejected: %v", got)
	}

	for _, tc := range []struct {
		name string
		doc  string
		want string
	}{
		{
			name: "stale struct field in inline code span",
			doc:  "Pass `menu.ActionItem{LeadingIcon: nil}`.\n",
			want: "LeadingIcon",
		},
		{
			name: "stale qualified type member in prose",
			doc:  "Use `menu.ActionItem.LeadingIcon`.\n",
			want: "LeadingIcon",
		},
		{
			name: "nonexistent symbol in external ui package",
			doc:  "Use `ui.NoSuchWidget`.\n",
			want: "NoSuchWidget",
		},
		{
			name: "nonexistent symbol in public package",
			doc:  "Use `markdown.MarkdownReader`.\n",
			want: "MarkdownReader",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := unknownDocumentSymbolsWithIndex("docs/components/menu.md", tc.doc, exports, idx)
			if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), tc.want) {
				t.Fatalf("expected error mentioning %q, got %v", tc.want, got)
			}
		})
	}
}
