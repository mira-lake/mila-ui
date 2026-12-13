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
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/radiocard"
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

func isKeyCall(f productionFile, call *ast.CallExpr, sel *ast.SelectorExpr) (ast.Expr, string) {
	switch sel.Sel.Name {
	case "Key":
		if f.info != nil && !sdkMethod(f, sel, "Element") {
			return nil, ""
		}
		index := 0
		if sdkMethodExpression(f, sel, "Element") {
			index++
		}
		if len(call.Args) == index+1 {
			return ast.Unparen(call.Args[index]), "Element.Key"
		}
	case "Owner":
		if len(call.Args) > 0 && gateMember(f, sel, modulePath+"/internal/uishared/overlay") == "Owner" {
			return ast.Unparen(call.Args[0]), "overlay.Owner"
		}
	}
	return nil, ""
}

// A collection may take a named function, a local alias, or a callback
// supplied by the caller. Its signature constrains every return path,
// including naked returns. Inspect a local body as well for unsafe strings.
func collectionKeyBody(expr ast.Expr) *ast.BlockStmt {
	for range 16 {
		switch fn := ast.Unparen(expr).(type) {
		case *ast.FuncLit:
			return fn.Body
		case *ast.Ident:
			if fn.Obj == nil {
				return nil
			}
			if decl, ok := fn.Obj.Decl.(*ast.FuncDecl); ok {
				return decl.Body
			}
			expr = syntaxBindingValue(fn)
		case *ast.IndexExpr:
			expr = fn.X
		case *ast.IndexListExpr:
			expr = fn.X
		default:
			return nil
		}
	}
	return nil
}

func keyTypeProblem(typ types.Type) string {
	if typ == nil {
		return ""
	}
	u := types.Unalias(typ)
	switch u.Underlying().(type) {
	case *types.Pointer:
		return fmt.Sprintf("pointer type %s passed as element key", types.TypeString(u, nil))
	case *types.Struct:
		if !types.Implements(u, goTypesStringer) {
			return fmt.Sprintf("struct type %s (missing fmt.Stringer) passed as element key", types.TypeString(u, nil))
		}
	}
	return ""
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
		if problem := keyTypeProblem(info.TypeOf(keyArg)); problem != "" {
			report(problem)
			typedRejected = true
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
	f := newProductionFile(file, info)
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		target := ast.Unparen(call.Fun)
		switch f := target.(type) {
		case *ast.IndexExpr:
			target = f.X
		case *ast.IndexListExpr:
			target = f.X
		}
		sel, _ := target.(*ast.SelectorExpr)
		if sel != nil {
			if keyArg, kind := isKeyCall(f, call, sel); keyArg != nil {
				checkKeyExpr(fset, rel, kind, keyArg, info, &violations)
				return true
			}
		}
		var key ast.Expr
		var kind string
		switch {
		case len(call.Args) == 2 && gateMember(f, target, modulePath+"/internal/uishared/mount") == "Session":
			key, kind = call.Args[0], "mount.Session"
		case len(call.Args) >= 3:
			name := gateMember(f, target, mygoUIImportPath)
			switch name {
			case "For", "ForStore", "List", "GridView", "Tree", "TreeBase":
			default:
				return true
			}
			if info != nil && !packageFunction(calledObject(target, info), mygoUIImportPath, name) {
				return true
			}
			key, kind = call.Args[1], "ui."+name
		default:
			return true
		}
		// Session reads (key, present). Only the first result is published.
		key = ast.Unparen(key)
		if sig, ok := gateUnderlying(f, key).(*types.Signature); ok && sig.Results().Len() > 0 {
			if reason := keyTypeProblem(sig.Results().At(0).Type()); reason != "" {
				violations = append(violations, fmt.Sprintf("%s:%d: %s: %s", rel, fset.Position(key.Pos()).Line, kind, reason))
				return true
			}
		}
		if body := collectionKeyBody(key); body != nil {
			ast.Inspect(body, func(inner ast.Node) bool {
				switch v := inner.(type) {
				case *ast.FuncLit:
					return false
				case *ast.ReturnStmt:
					if len(v.Results) > 0 {
						checkKeyExpr(fset, rel, kind, v.Results[0], info, &violations)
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

type keyFixtureImports map[string]*types.Package

func (imports keyFixtureImports) Import(path string) (*types.Package, error) {
	if pkg := imports[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unknown fixture package %q", path)
}

func TestUIKeyHygieneStaticCheckerCases(t *testing.T) {
	fset := token.NewFileSet()
	_, exports := listGoPackages(t, repoRoot(t))
	fmtPkg, err := newExportImporter(fset, exports).Import("fmt")
	if err != nil {
		t.Fatal(err)
	}
	imports := keyFixtureImports{"fmt": fmtPkg}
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
type Element struct{}
func (Element) Key(any) Element { return Element{} }
func For[T any, K comparable](items []T, key func(T) K, row func(T)) {}
`)
	_, _, imports[modulePath+"/internal/uishared/mount"] = checkPkg(modulePath+"/internal/uishared/mount", `package mount
func Session[K comparable](read func() (K,bool), build func(K)) {}
`)
	_, _, imports[modulePath+"/internal/uishared/overlay"] = checkPkg(modulePath+"/internal/uishared/overlay", `package overlay
import "github.com/egoist/mygo/ui"
func Owner(any, ...func(ui.Element)) ui.Element { return ui.Element{} }
`)

	cases := []struct {
		name      string
		body      string
		wantCount int
	}{
		{
			name:      "valid string, int, stringer, hex-in-string, and overlay string",
			body:      `var k goodKey; el.Key("bar:0x2a"); el.Key(idx); el.Key(k); el.Key(goodKey{id: "a"}); overlay.Owner("pop-1"); ui.For([]int{1}, func(i int) string { return "row-1" }, func(int){})`,
			wantCount: 0,
		},
		{
			name:      "rejects pointer variable to Element.Key",
			body:      `el.Key(s)`,
			wantCount: 1,
		},
		{
			name:      "rejects pointer variable to overlay.Owner",
			body:      `overlay.Owner(s)`,
			wantCount: 1,
		},
		{
			name:      "rejects pointer address literal",
			body:      `el.Key(&st)`,
			wantCount: 1,
		},
		{
			name:      "rejects non-Stringer struct variable",
			body:      `var b badKey; el.Key(b)`,
			wantCount: 1,
		},
		{
			name:      "rejects non-Stringer struct returned from a collection key function",
			body:      `ui.For[int, badKey]([]int{1}, func(i int) badKey { return badKey{id: i} }, func(int){})`,
			wantCount: 1,
		},
		{
			name:      "rejects unsafe session key types even without a return expression",
			body:      `var read func()(*State,bool); m.Session(read,func(*State){}); m.Session[badKey](func()(key badKey,ok bool){return},func(badKey){})`,
			wantCount: 2,
		},
		{
			name:      "checks session key strings but ignores the presence condition",
			body:      `m.Session(func()(string,bool){return fmt.Sprintf("%p",s),true},func(string){}); m.Session(func()(goodKey,bool){return goodKey{},fmt.Sprintf("%p",s)!=""},func(goodKey){})`,
			wantCount: 1,
		},
		{
			name:      "checks method expressions",
			body:      `ui.Element.Key(el, s); (*ui.Element).Key(&el, badKey{}); ui.Element.Key(el, goodKey{})`,
			wantCount: 2,
		},
		{
			name:      "checks local function results including naked returns",
			body:      `key := func(int) (out badKey) { return }; ui.For([]int{1}, key, func(int){})`,
			wantCount: 1,
		},
		{
			name:      "checks named functions and opaque callbacks",
			body:      `ui.For([]int{1}, stateKey, func(int){}); var key func(int)*State; ui.For([]int{1}, key, func(int){})`,
			wantCount: 2,
		},
		{
			name:      "checks strings in local and top level functions",
			body:      `key := func(i int) string {return fmt.Sprintf("k=%v",i)}; ui.For([]int{1}, key, func(int){}); ui.For([]int{1}, reserved, func(int){})`,
			wantCount: 2,
		},
		{
			name:      "accepts stringer callbacks",
			body:      `key := func(int) (out goodKey) { return }; ui.For([]int{1}, key, func(int){})`,
			wantCount: 0,
		},
		{
			name:      "rejects pointer-receiver Stringer passed by value",
			body:      `var p ptrStringerKey; el.Key(p)`,
			wantCount: 1,
		},
		{
			name:      "rejects bare editor, NUL byte, and fmt.Sprintf %v",
			body:      `el.Key("editor"); el.Key("a\x00b"); el.Key(fmt.Sprintf("k-%v", idx))`,
			wantCount: 3,
		},
	}

	const header = `package sample
import (
	"fmt"
	"github.com/egoist/mygo/ui"
	m "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)
type State struct{}
type goodKey struct{ id string }
func (g goodKey) String() string { return g.id }
type badKey struct{ id int }
type ptrStringerKey struct{ id string }
func (p *ptrStringerKey) String() string { return p.id }
func stateKey(int) *State { return nil }
func reserved(int) string { return "editor" }
func sample(el ui.Element, s *State, st State, idx int) {
	_, _, _, _ = el, s, st, idx
	_ = fmt.Sprint
	_ = m.Session[int]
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

func TestUIKeyHygieneSyntaxAliases(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", `package sample
import sdk "github.com/egoist/mygo/ui"
func render(el sdk.Element) {
	key := func(i int) *int { return &i }
	sdk.For([]int{1}, key, func(int){})
	sdk.Element.Key(el, "editor")
	(*sdk.Element).Key(&el, &el)
	sdk.Element.Key(el, "safe")
}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := scanKeyHygieneFile(fset, "sample.go", file, nil); len(got) != 3 {
		t.Fatalf("got %v, want three unsafe keys", got)
	}
}

var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

// Native editor rows are keyed by private SDK identities. These exact types
// cannot be constructed by the library. Count them separately so new native
// dumps and all application keys remain visible to the sweep.
func nativeEditorKey(typ reflect.Type) bool {
	if typ.Kind() == reflect.Pointer {
		row := typ.Elem()
		return row.PkgPath() == "github.com/egoist/mygo/ui/markdown" && row.Name() == "blockRow"
	}
	return typ.Kind() == reflect.Struct && typ.PkgPath() == "github.com/egoist/mygo/ui/richtext" && typ.Name() == "rowKey"
}

// Element.Key and collection row keys are stored in the window's node
// extensions. A Tester exposes the accessibility tree without those keys.
// Inspect the extensions after a frame so regular rows and overlays are
// both covered. Fail explicitly if the SDK moves this storage.
func contextKeys(t *testing.T, c *ui.Context) []reflect.Value {
	t.Helper()
	engine := reflect.ValueOf(c).Elem().FieldByName("e")
	if !engine.IsValid() || engine.Kind() != reflect.Pointer || engine.IsNil() {
		t.Fatal("cannot inspect window engine")
	}
	table := engine.Elem().FieldByName("ext")
	if !table.IsValid() || table.Kind() != reflect.Slice {
		t.Fatal("cannot inspect node extensions")
	}
	var keys []reflect.Value
	for i := 0; i < table.Len(); i++ {
		entry := table.Index(i)
		if entry.IsNil() {
			continue
		}
		key := entry.Elem().FieldByName("key")
		if !key.IsValid() || key.Kind() != reflect.Interface {
			t.Fatal("cannot inspect element key")
		}
		if !key.IsNil() {
			keys = append(keys, key.Elem())
		}
	}
	return keys
}

func sweepContextKeys(t *testing.T, c *ui.Context, route string) int {
	t.Helper()
	inspected, bareEditors, nativeRows := 0, 0, 0
	for _, value := range contextKeys(t, c) {
		if nativeEditorKey(value.Type()) && !value.Type().Implements(stringerType) {
			nativeRows++
			continue
		}
		inspected++
		switch value.Kind() {
		case reflect.Pointer:
			t.Errorf("%s: pointer element key %s", route, value.Type())
		case reflect.Struct:
			if !value.Type().Implements(stringerType) {
				t.Errorf("%s: raw struct element key %s (missing fmt.Stringer)", route, value.Type())
			}
		case reflect.String:
			rendered := value.String()
			if rendered == "editor" {
				bareEditors++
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
	if nativeRows != 0 {
		limit := map[string]int{
			"#components/DesignFoundation-01": 8,
			"#components/MarkdownReader-01":   6,
			"#components/MarkdownEditor-01":   7,
		}[route]
		if nativeRows > limit {
			t.Errorf("%s: %d private SDK editor keys without a string form, limit %d", route, nativeRows, limit)
		}
		t.Logf("%s: %d private SDK editor keys without a string form", route, nativeRows)
	}
	if bareEditors > 1 {
		t.Errorf("%s: duplicate bare \"editor\" key collision (%d occurrences)", route, bareEditors)
	}
	return inspected
}

func TestSessionAndChoiceKeys(t *testing.T) {
	ui.TakeTurn(t)
	var window *ui.Context
	state := ui.NewSignal("session-open")
	id := strings.Repeat("x", 180) + "\n%v"
	choices := ui.NewSignalFunc([]checkboxcard.Option{{ID: id, Label: "Email", Checked: ui.NewSignal(true)}}, nil)
	plans := ui.NewSignalFunc([]radiocard.Option{{ID: id, Label: "Local"}}, nil)
	tt := ui.NewTester(func() {
		window = ui.Current()
		mount.Session(func() (string, bool) { return state.Get(), true }, func(string) {
			ui.Text("Session")
		})
		checkboxcard.CheckboxCards(choices, checkboxcard.Options{})
		radiocard.RadioCards(ui.NewSignal(""), plans, radiocard.Options{})
	}, 600, 400)
	defer tt.Close()
	tt.Frame()
	if sweepContextKeys(t, window, "choice cards") < 3 {
		t.Fatal("expected a session and two live card keys")
	}
	for _, key := range contextKeys(t, window) {
		if key.Kind() == reflect.String && key.String() == state.Peek() {
			return
		}
	}
	t.Fatal("the original session key is missing")
}

// TestGalleryRuntimeKeyHygieneSweep renders representative gallery modules and
// verifies library-owned element keys contain zero pointer/struct dumps, control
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

	ui.TakeTurn(t)
	var window *ui.Context
	tt := ui.NewTesterWith(func() {
		window = ui.Current()
		s.View()
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer tt.Close()
	tt.SetLocale("en")
	totalInspected := 0
	inspect := func(route string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		want, _, _ := strings.Cut(route, "+")
		if got := s.BrowserLocation(); got != want {
			t.Fatalf("key sweep for %s opened %q, want %q", route, got, want)
		}
		totalInspected += sweepContextKeys(t, window, route)
	}
	for _, route := range routes {
		s.RestoreBrowserLocation(route)
		inspect(route)
	}
	const pickerRoute = "#components/IconPicker-01"
	s.RestoreBrowserLocation(pickerRoute)
	inspect(pickerRoute)
	picker, ok := tt.AccessByRole(ui.RolePopUpButton, "Project icon")
	if !ok || picker.Offscreen || picker.Bounds.Empty() {
		t.Fatal("icon picker trigger missing")
	}
	tt.ClickAt(picker.Bounds.Center())
	inspect(pickerRoute + "+grid")
	if tile, ok := tt.AccessByRole(ui.RoleButton, "folder"); !ok || tile.Offscreen || tile.Bounds.Empty() {
		t.Fatal("icon grid did not show the selected tile")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	button, ok := tt.AccessByRole(ui.RoleButton, "Appearance & Display")
	if !ok || button.Offscreen {
		t.Fatal("appearance drawer trigger missing")
	}
	tt.ClickAt(button.Bounds.Center())
	inspect("#components+appearance-drawer")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Appearance & Display"); !ok {
		t.Fatal("appearance drawer did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	inspect("#components+command-palette")
	if s.Browser.Palette.Open == nil || !s.Browser.Palette.Open.Peek() {
		t.Fatal("command palette did not open")
	}

	if totalInspected < 500 {
		t.Fatalf("runtime key sweep inspected too few keys (%d); check runtime tree traversal", totalInspected)
	}
}
