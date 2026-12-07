package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
)

var (
	forbiddenKeyFormatVerb = regexp.MustCompile(`%([+#])?[vp]`)
	goTypesStringer        = types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(
			nil, nil, nil,
			nil,
			types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])),
			false,
		)),
	}, nil).Complete()
)

func isKeyCall(call *ast.CallExpr, sel *ast.SelectorExpr, info *types.Info) (keyArg ast.Expr, kind string) {
	switch sel.Sel.Name {
	case "Key":
		if len(call.Args) != 1 {
			return nil, ""
		}
		if info != nil {
			if selection := info.Selections[sel]; selection != nil {
				if !sdkType(selection.Recv(), "Context") {
					return nil, ""
				}
			} else if fn, ok := calledObject(call.Fun, info).(*types.Func); ok {
				sig, _ := fn.Type().(*types.Signature)
				if sig == nil || sig.Recv() == nil || !sdkType(sig.Recv().Type(), "Context") {
					return nil, ""
				}
			} else {
				return nil, ""
			}
		}
		return ast.Unparen(call.Args[0]), "c.Key"
	case "Owner":
		if len(call.Args) != 2 {
			return nil, ""
		}
		if info != nil {
			if !packageFunction(calledObject(call.Fun, info), modulePath+"/internal/uishared/overlay", "Owner") {
				return nil, ""
			}
		} else {
			id, ok := ast.Unparen(sel.X).(*ast.Ident)
			if !ok || id.Name != "overlay" {
				return nil, ""
			}
		}
		return ast.Unparen(call.Args[1]), "overlay.Owner"
	}
	return nil, ""
}

func isItemKeyCall(call *ast.CallExpr, sel *ast.SelectorExpr, info *types.Info) (*ast.FuncLit, bool) {
	if sel.Sel.Name != "ItemKey" || len(call.Args) != 1 {
		return nil, false
	}
	if info != nil {
		if selection := info.Selections[sel]; selection == nil || !sdkType(selection.Recv(), "Element") {
			return nil, false
		}
	}
	fn, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	return fn, ok
}

func checkKeyExpr(fset *token.FileSet, rel, kind string, keyArg ast.Expr, info *types.Info, violations *[]string) {
	if keyArg == nil {
		return
	}
	keyArg = ast.Unparen(keyArg)
	pos := fset.Position(keyArg.Pos())
	report := func(reason string) {
		*violations = append(*violations, fmt.Sprintf("%s:%d: %s: %s", rel, pos.Line, kind, reason))
	}

	// Type-checked structural check catches pointer variables, field selectors,
	// helper returns, and non-fmt.Stringer structs behind identifiers.
	typedRejected := false
	if info != nil {
		if typ := info.TypeOf(keyArg); typ != nil {
			u := types.Unalias(typ)
			switch u.Underlying().(type) {
			case *types.Pointer:
				report(fmt.Sprintf("pointer type %s passed as element key", types.TypeString(u, nil)))
				typedRejected = true
			case *types.Struct:
				if !types.Implements(u, goTypesStringer) {
					report(fmt.Sprintf("struct type %s (missing fmt.Stringer) passed as element key", types.TypeString(u, nil)))
					typedRejected = true
				}
			}
		}
	}

	switch expr := keyArg.(type) {
	case *ast.BasicLit:
		if expr.Kind == token.STRING {
			if s, err := strconv.Unquote(expr.Value); err == nil && s == "editor" {
				report(`bare "editor" key collides across components`)
			}
		}
	case *ast.UnaryExpr:
		if expr.Op == token.AND && !typedRejected {
			report("pointer address (&...) passed directly as element key")
		}
	case *ast.CompositeLit:
		if !typedRejected {
			// When type info is available, a struct literal implementing fmt.Stringer is allowed.
			allowedStringer := false
			if info != nil {
				if typ := info.TypeOf(expr); typ != nil {
					u := types.Unalias(typ)
					if _, isStruct := u.Underlying().(*types.Struct); isStruct && types.Implements(u, goTypesStringer) {
						allowedStringer = true
					}
				}
			}
			if !allowedStringer {
				report("raw struct/composite literal passed as element key")
			}
		}
	}

	// Inspect sub-expressions for fmt.Sprintf with %v/%+v/%#v/%p or NUL bytes.
	ast.Inspect(keyArg, func(sub ast.Node) bool {
		switch s := sub.(type) {
		case *ast.BasicLit:
			if s.Kind == token.STRING {
				if unq, err := strconv.Unquote(s.Value); err == nil && strings.ContainsRune(unq, '\x00') {
					report(`NUL byte (\x00) in element key expression`)
				}
			}
		case *ast.CallExpr:
			if csel, ok := s.Fun.(*ast.SelectorExpr); ok && csel.Sel.Name == "Sprintf" && len(s.Args) >= 1 {
				isFmtSprintf := false
				if info != nil {
					isFmtSprintf = packageFunction(calledObject(s.Fun, info), "fmt", "Sprintf")
				} else if id, ok := ast.Unparen(csel.X).(*ast.Ident); ok && id.Name == "fmt" {
					isFmtSprintf = true
				}
				if isFmtSprintf {
					if lit, ok := ast.Unparen(s.Args[0]).(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if unq, err := strconv.Unquote(lit.Value); err == nil && forbiddenKeyFormatVerb.MatchString(unq) {
							report(fmt.Sprintf("fmt.Sprintf uses forbidden verb in format %q", unq))
						}
					}
				}
			}
		}
		return true
	})
}

func scanKeyHygieneFile(fset *token.FileSet, rel string, file *ast.File, info *types.Info) []string {
	var violations []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if keyArg, kind := isKeyCall(call, sel, info); keyArg != nil {
			checkKeyExpr(fset, rel, kind, keyArg, info, &violations)
			return true
		}
		if fn, ok := isItemKeyCall(call, sel, info); ok {
			ast.Inspect(fn.Body, func(inner ast.Node) bool {
				if _, nested := inner.(*ast.FuncLit); nested {
					return false
				}
				if ret, ok := inner.(*ast.ReturnStmt); ok {
					for _, res := range ret.Results {
						checkKeyExpr(fset, rel, "ItemKey", res, info, &violations)
					}
				}
				return true
			})
		}
		return true
	})
	return violations
}

// TestUIKeyHygieneStaticAST enforces type-checked automation/accessibility key
// hygiene across all ui/ and internal/uishared/ packages.
func TestUIKeyHygieneStaticAST(t *testing.T) {
	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	files := libraryFiles(t)
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	slices.Sort(paths)

	var violations []string
	typedCount := 0
	for _, p := range paths {
		f := files[p]
		if f.info != nil {
			typedCount++
		}
		violations = append(violations, scanKeyHygieneFile(sources.fset, p, f.file, f.info)...)
	}
	if typedCount == 0 {
		t.Fatal("expected typed library files from loadLibrary")
	}
	for _, v := range violations {
		t.Error(v)
	}
}

func TestUIKeyHygieneStaticCheckerCases(t *testing.T) {
	fset := token.NewFileSet()
	_, exports := listGoPackages(t, repoRoot(t))
	fmtPkg, err := newExportImporter(fset, exports).Import("fmt")
	if err != nil {
		t.Fatal(err)
	}
	imports := fixtureImports{"fmt": fmtPkg}
	checkPkg := func(pkgPath, src string) (*ast.File, *types.Info, *types.Package) {
		t.Helper()
		file, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := newTypeInfo()
		conf := types.Config{Importer: imports}
		pkg, err := conf.Check(pkgPath, fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		return file, info, pkg
	}
	_, _, imports[mygoUIImportPath] = checkPkg(mygoUIImportPath, `package ui
type Context struct{}
func (*Context) Key(any) *Context { return nil }
type Element struct{}
func (Element) ItemKey(func(int) any) Element { return Element{} }
`)
	_, _, imports[modulePath+"/internal/uishared/overlay"] = checkPkg(modulePath+"/internal/uishared/overlay", `package overlay
import "github.com/egoist/mygo/ui"
func Owner(*ui.Context, any) ui.Element { return ui.Element{} }
`)

	cases := []struct {
		name      string
		body      string
		wantCount int
	}{
		{
			name:      "valid string, int, stringer, hex-in-string, and overlay string",
			body:      `var k goodKey; c.Key("bar:0x2a"); c.Key(idx); c.Key(k); c.Key(goodKey{id: "a"}); overlay.Owner(c, "pop-1"); el.ItemKey(func(i int) any { return "row-1" })`,
			wantCount: 0,
		},
		{
			name:      "rejects pointer variable to Context.Key",
			body:      `c.Key(s)`,
			wantCount: 1,
		},
		{
			name:      "rejects pointer variable to overlay.Owner",
			body:      `overlay.Owner(c, s)`,
			wantCount: 1,
		},
		{
			name:      "rejects pointer address literal",
			body:      `c.Key(&st)`,
			wantCount: 1,
		},
		{
			name:      "rejects non-Stringer struct variable",
			body:      `var b badKey; c.Key(b)`,
			wantCount: 1,
		},
		{
			name:      "rejects non-Stringer struct returned from ItemKey",
			body:      `el.ItemKey(func(i int) any { return badKey{id: i} })`,
			wantCount: 1,
		},
		{
			name:      "rejects pointer-receiver Stringer passed by value",
			body:      `var p ptrStringerKey; c.Key(p)`,
			wantCount: 1,
		},
		{
			name:      "rejects bare editor, NUL byte, and fmt.Sprintf %v",
			body:      `c.Key("editor"); c.Key("a\x00b"); c.Key(fmt.Sprintf("k-%v", idx))`,
			wantCount: 3,
		},
	}

	const header = `package sample
import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)
type State struct{}
type goodKey struct{ id string }
func (g goodKey) String() string { return g.id }
type badKey struct{ id int }
type ptrStringerKey struct{ id string }
func (p *ptrStringerKey) String() string { return p.id }
func sample(c *ui.Context, el ui.Element, s *State, st State, idx int) {
	_, _, _, _, _ = c, el, s, st, idx
	_ = fmt.Sprint
	_ = overlay.Owner
`
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file, info, _ := checkPkg("example.org/sample", header+tc.body+"\n}\n")
			got := scanKeyHygieneFile(fset, "ui/sample/sample.go", file, info)
			if len(got) != tc.wantCount {
				t.Fatalf("got %d violations %v, want %d", len(got), got, tc.wantCount)
			}
		})
	}
}

var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

func inspectElementTreeKeys(t *testing.T, root reflect.Value, route string, bareEditors *int, inspected *int) {
	t.Helper()
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		for v.IsValid() {
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return
				}
				v = v.Elem()
			}
			if v.Kind() != reflect.Struct {
				return
			}
			if kf := v.FieldByName("key"); kf.IsValid() && !kf.IsZero() {
				*inspected++
				var rendered string
				if kf.Kind() == reflect.Interface && !kf.IsNil() {
					elem := kf.Elem()
					switch elem.Kind() {
					case reflect.Pointer:
						// MyGo SDK primitives (e.g. ui.Checkbox/Switch/Collapsible/MenuBase)
						// default to *bool when the caller leaves key implicit; flag any
						// non-bool pointer key passed by library/gallery code.
						if elem.Type().Elem().Kind() != reflect.Bool {
							t.Errorf("%s: pointer element key %s", route, elem.Type().String())
						}
					case reflect.Struct:
						if !elem.Type().Implements(stringerType) {
							t.Errorf("%s: raw struct element key %s (missing fmt.Stringer)", route, elem.Type().String())
						}
					case reflect.String:
						rendered = elem.String()
					}
				}
				if rendered != "" {
					if rendered == "editor" {
						*bareEditors++
					}
					for _, bad := range []string{"%v", "\x00", "\n", "\r"} {
						if strings.Contains(rendered, bad) {
							t.Errorf("%s: forbidden substring %q in element key %q", route, bad, rendered)
						}
					}
					if len(rendered) > 160 {
						t.Errorf("%s: oversized element key (%d bytes > 160): %q", route, len(rendered), rendered)
					}
				}
			}
			if first := v.FieldByName("first"); first.IsValid() && first.Kind() == reflect.Pointer && !first.IsNil() {
				walk(first)
			}
			next := v.FieldByName("next")
			if !next.IsValid() || next.Kind() != reflect.Pointer || next.IsNil() {
				return
			}
			v = next
		}
	}
	walk(root)
}

func sweepContextKeys(t *testing.T, c *ui.Context, route string) int {
	t.Helper()
	rt := reflect.ValueOf(c).Elem().FieldByName("rt")
	if !rt.IsValid() || rt.IsNil() {
		return 0
	}
	ctx := rt.Elem().FieldByName("c")
	if !ctx.IsValid() {
		return 0
	}
	bareEditors := 0
	inspected := 0
	for _, field := range []string{"root", "overlay"} {
		f := ctx.FieldByName(field)
		if !f.IsValid() || f.IsNil() {
			continue
		}
		inspectElementTreeKeys(t, f, route, &bareEditors, &inspected)
	}
	if bareEditors > 1 {
		t.Errorf("%s: duplicate bare \"editor\" key collision (%d occurrences)", route, bareEditors)
	}
	return inspected
}

// TestGalleryRuntimeKeyHygieneSweep renders representative gallery modules and
// verifies rendered element keys contain zero pointer/struct dumps, control
// characters, oversized values, or duplicate bare "editor" collisions.
func TestGalleryRuntimeKeyHygieneSweep(t *testing.T) {
	routes := []string{
		"#components",
		"#components/DesignFoundation-01",
		"#components/DesignFoundation-02",
		"#components/ActionCluster-03",
		"#components/Button-01",
		"#components/Menu-01",
		"#components/SessionMenu-01",
		"#components/Tabs-01",
		"#components/Sidebar-01",
		"#components/Input-01",
		"#components/Select-01",
		"#components/Slider-01",
		"#components/Calendar-01",
		"#components/Table-01",
		"#components/TreeTable-01",
		"#components/Dialog-01",
		"#components/Drawer-01",
		"#components/FloatingPanel-01",
		"#components/HoverCard-01",
		"#components/Settings-03",
		"#components/LineChart-01",
		"#components/AreaChart-02",
		"#components/BarChart-01",
		"#components/PieChart-01",
		"#components/ActivityHeatmap-01",
		"#components/ActivityTerrain-01",
		"#components/FileTree-02",
		"#components/CodeBlock-01",
		"#components/CodeEditor-01",
		"#components/DiffViewer-04",
		"#components/MarkdownReader-01",
		"#components/MarkdownEditor-01",
		"#components/SearchResults-01",
		"#components/Composer-01",
		"#components/Composer-04",
		"#components/ModelSelector-01",
		"#components/SpeechBubble-01",
		"#components/ToolCall-01",
		"#components/Working-02",
		"#components/TaskCard-01",
		"#components/TaskMonitor-01",
		"#components/ThreadInfo-01",
		"#components/QuotaPool-01",
		"#components/module/tabs",
		"#components/module/working-state",
	}

	s := gallery.New()
	defer s.Close()
	s.ComponentsOnly = true

	var activeRoute string
	totalInspected := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		s.View(c)
		if activeRoute != "" {
			totalInspected += sweepContextKeys(t, c, activeRoute)
		}
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, route := range routes {
		activeRoute = route
		s.RestoreBrowserLocation(route)
		tt.Frame()
		tt.Frame()
	}

	// Also sweep with the top-bar Appearance Drawer open.
	activeRoute = "#components+appearance-drawer"
	s.RestoreBrowserLocation("#components")
	s.Browser.AppearanceDrawerOpen = true
	tt.Frame()
	tt.Frame()
	s.Browser.AppearanceDrawerOpen = false

	// Also sweep with the gallery Command Palette open.
	activeRoute = "#components+command-palette"
	s.Browser.Palette.Open = true
	tt.Frame()
	tt.Frame()
	s.Browser.Palette.Open = false

	if totalInspected < 500 {
		t.Fatalf("runtime key sweep inspected too few keys (%d); check runtime tree traversal", totalInspected)
	}
}
