package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"strconv"
	"strings"
	"testing"
)

// Only native bridges and scope resolution may sample the window theme at
// construction. Live bindings read the theme when the SDK invokes them.
var mountThemeReads = map[string]int{
	"internal/uishared/paintutil/native_theme.go InitialThemeOverride": 1,
	// Root resolution tracks unadopted windows and restores the host theme
	// when the last adoption is cleared.
	"ui/theme/scope.go (*rootTokensReader).Get":                       1,
	"ui/theme/scope.go (*rootTokensReader).Peek":                      1,
	"ui/theme/scope.go adoptTokens":                                   1,
	"internal/uishared/overlay/timing.go HoverDelayIn":                1,
	"internal/uishared/textmeasure/textmeasure.go resolveMeasurement": 1,
	"ui/theme/scope.go enclosingRegisteredReader":                     2,
}

func themeColorReceiver(f productionFile, expr ast.Expr) bool {
	if f.info != nil {
		typ := types.Unalias(f.info.TypeOf(expr))
		if p, ok := typ.(*types.Pointer); ok {
			typ = p.Elem()
		}
		return namedType(typ, themeStylePath, "Color")
	}
	imports := f.importNames()
	for range 16 {
		expr = themeBinding(expr)
		// ParseHex returns (Color, error). A short declaration with two
		// names has no one-to-one binding for syntaxBindingValue.
		if id, ok := expr.(*ast.Ident); ok && id.Obj != nil {
			decl, pair := id.Obj.Decl.(*ast.AssignStmt)
			if pair && len(decl.Lhs) == 2 && len(decl.Rhs) == 1 && gateBinding(f, decl.Lhs[0]) == id.Obj {
				call, ok := ast.Unparen(decl.Rhs[0]).(*ast.CallExpr)
				return ok && syntaxImportMember(themeBinding(call.Fun), imports, themeStylePath) == "ParseHex"
			}
		}
		switch x := expr.(type) {
		case *ast.StarExpr:
			expr = x.X
		case *ast.UnaryExpr:
			expr = x.X
		case *ast.CallExpr:
			name := syntaxImportMember(themeBinding(x.Fun), imports, themeStylePath)
			if colorConstructor(name) || name == "LightDark" {
				return true
			}
			expr = x.Fun
		default:
			typ := syntaxReceiverType(expr, 0)
			if typ == nil {
				typ = expr
			}
			if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
				typ = ptr.X
			}
			return syntaxImportMember(syntaxAliasTarget(typ), imports, themeStylePath) == "Color"
		}
	}
	return false
}

func directAlphaWrites(f productionFile, root ast.Node) int {
	total := 0
	check := func(expr ast.Expr) {
		if s := gateSelector(expr, "A"); s != nil && themeColorReceiver(f, s.X) {
			total++
		}
	}
	for n := range ast.Preorder(root) {
		switch s := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range s.Lhs {
				check(lhs)
			}
		case *ast.IncDecStmt:
			check(s.X)
		}
	}
	return total
}

func contextThemeReads(f productionFile, root ast.Node) int {
	return contextThemeReadsInPackage(f, nil, root)
}

func themeContextMethod(f productionFile, indexes []*syntaxPackageIndex, sel *ast.SelectorExpr) bool {
	if f.info == nil {
		if call, ok := themeBinding(sel.X).(*ast.CallExpr); ok && gateMember(f, themeBinding(call.Fun), mygoUIImportPath) == "Current" {
			return true
		}
	}
	return sdkMethodInPackage(f, indexes, sel, "Context")
}

// Only an actual callback argument defers a read. In particular, a call
// producing an argument (e.g. Themed(c.Theme())) runs in the caller.
func liveThemeRead(f productionFile, child ast.Node, parents []ast.Node, live map[ast.Expr]bool) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		switch parent := parents[i].(type) {
		case *ast.CallExpr:
			for j, arg := range parent.Args {
				if ast.Unparen(arg) == child {
					switch themeCallback(f, parent, j) {
					case liveThemeCallback:
						return true
					case deferredThemeBuild:
						return false
					}
				}
			}
		case *ast.FuncLit:
			if live[parent] {
				return true
			}
			child = parent
		}
	}
	return false
}

// A local closure can serve both a binding and a synchronous initializer.
// Treat it as live only when every use runs inside a known callback.
func liveThemeLocals(f productionFile, root ast.Node) map[ast.Expr]bool {
	locals, defs := themeCallbackBindings(f, root)
	live := map[ast.Expr]bool{}
	ast.PreorderStack(root, nil, func(n ast.Node, parents []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || defs[id] || id.Obj != nil && id.Obj.Pos() == id.Pos() {
			return true
		}
		if values := locals[id]; len(values) != 0 {
			ok := liveThemeRead(f, id, parents, nil)
			for _, v := range values {
				previous, seen := live[v]
				live[v] = ok && (!seen || previous)
			}
		}
		return true
	})
	return live
}

func contextThemeReadsInPackage(f productionFile, indexes []*syntaxPackageIndex, root ast.Node) int {
	count := 0
	var live map[ast.Expr]bool
	ast.PreorderStack(root, nil, func(n ast.Node, parents []ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Theme" || !themeContextMethod(f, indexes, sel) {
			return true
		}
		if live == nil {
			live = liveThemeLocals(f, root)
		}
		if !live[sel] && !liveThemeRead(f, sel, parents, live) {
			count++
		}
		return true
	})
	return count
}

func contextSetThemeCalls(f productionFile, root ast.Node) int {
	return contextSetThemeCallsInPackage(f, nil, root)
}

func contextSetThemeCallsInPackage(f productionFile, indexes []*syntaxPackageIndex, root ast.Node) int {
	count := 0
	for n := range ast.Preorder(root) {
		if sel, ok := n.(*ast.SelectorExpr); ok && (sel.Sel.Name == "SetTheme" || sel.Sel.Name == "SetThemes") && themeContextMethod(f, indexes, sel) {
			count++
		}
	}
	return count
}

func TestThemeColorAndNativeThemeBoundaries(t *testing.T) {
	files := libraryFiles(t)
	packages := map[string][]productionFile{}
	for name, f := range files {
		dir := path.Dir(name)
		packages[dir] = append(packages[dir], f)
	}

	alpha, mount, setTheme := map[string]int{}, map[string]int{}, map[string]int{}
	for name, f := range files {
		var indexes []*syntaxPackageIndex
		if f.info == nil {
			indexes = syntaxPackageIndexesForFile(f, packages[path.Dir(name)])
		}
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			key := name + " " + symbol
			if !strings.HasPrefix(name, "ui/theme/") {
				if n := directAlphaWrites(f, d); n > 0 {
					alpha[key] += n
				}
			}
			if name != "ui/theme/scope.go" {
				if n := contextSetThemeCallsInPackage(f, indexes, d); n > 0 {
					setTheme[key] += n
				}
			}
			if n := contextThemeReadsInPackage(f, indexes, d); n > 0 {
				mount[key] += n
			}
		})
	}
	t.Run("alpha", func(t *testing.T) { checkGateBudget(t, alpha, map[string]int{}) })
	t.Run("theme", func(t *testing.T) { checkGateBudget(t, mount, mountThemeReads) })
	t.Run("setTheme", func(t *testing.T) { checkGateBudget(t, setTheme, map[string]int{}) })
}

func alphaByteConstant(v constant.Value) bool {
	if v == nil {
		return false
	}
	i, ok := constant.Int64Val(constant.ToInt(v))
	return ok && i > 0 && i < 255
}

func alphaByteReferences(f productionFile) map[any]bool {
	refs := map[any]bool{}
	gatePairs(f.file, func(lhs, rhs ast.Expr) {
		if gateMember(f, rhs, milaThemeImportPath) == "WithAlpha8" {
			if key := gateBinding(f, lhs); key != nil {
				refs[key] = true
			}
		}
	})
	return refs
}

func withStaticAlphaByte(f productionFile, call *ast.CallExpr, refs, constVars map[any]bool) bool {
	if len(call.Args) != 2 || gateMember(f, call.Fun, milaThemeImportPath) != "WithAlpha8" && !refs[gateBinding(f, call.Fun)] {
		return false
	}
	arg := call.Args[1]
	return alphaByteConstant(gateValue(f, arg)) || constVars[gateBinding(f, arg)]
}

func TestThemeBoundaryFixtures(t *testing.T) {
	fixtureTracks(t, `import (sdk "github.com/egoist/mygo/ui"; s "github.com/egoist/mygo/style"; th "github.com/mira-lake/mila-ui/ui/theme")
 type ink = s.Color
 type other struct{A uint8}
 func (other) Theme(){}
 func (other) SetTheme(*sdk.Theme){}
 func (o other) Current() other {return o}
 func f(c *sdk.Context, col *ink, custom other, dynamic uint8, dark bool){
  (*col).A += 1
  col.A--
  _,col.A = 0,200
  _=col.A==0
  makeInk:=s.RGB
  local:=makeInk(0,1,2)
  local.A=dynamic
  parsed,_:=s.ParseHex("#123")
  parsed.A=dynamic
  var named,_=s.ParseHex("#456")
  named.A++
  _,problem:=s.ParseHex("#789")
  _=problem
  custom.A++
  custom.Theme()
  custom.SetTheme(nil)
  custom.Current().SetTheme(nil)
  shadow:=c
  _=shadow.Theme
  _=(*sdk.Context).Theme(c)
  shadow.SetTheme(nil)
  (*sdk.Context).SetTheme(c,nil)
  sdk.Current().SetTheme(nil)
  current:=sdk.Current
  root:=current()
  alias:=root
  alias.SetTheme(nil)
  const half=127
  _=th.WithAlpha8(*col,half)
  bytes:=th.WithAlpha8
  _=bytes(*col,254)
  _=th.WithAlpha8(*col,0)
  _=th.WithAlpha8(*col,255)
  _=th.WithAlpha8(*col,dynamic)
  a:=uint8(128)
  if dark {a=180}
  _=th.WithAlpha8(*col,a)
  mixed:=uint8(42)
  if dark {mixed=dynamic}
  _=th.WithAlpha8(*col,mixed)
  endpoint:=uint8(42)
  if dark {endpoint=255}
  _=th.WithAlpha8(*col,endpoint)
  mutated:=uint8(42)
  mutated++
  _=th.WithAlpha8(*col,mutated)
 }`, func(t *testing.T, f productionFile) {
		if got := directAlphaWrites(f, f.file); got != 6 {
			t.Errorf("direct alpha writes = %d, want 6", got)
		}
		if got := contextThemeReads(f, f.file); got != 2 {
			t.Errorf("theme reads = %d, want 2", got)
		}
		if got := contextSetThemeCalls(f, f.file); got != 4 {
			t.Errorf("SetTheme calls = %d, want 4", got)
		}
		if got := tokenCounter(f)(f.file).staticAlpha; got != 3 {
			t.Errorf("static alpha bytes = %d, want 3", got)
		}
	})
}

func TestPromotedContextThemeFixture(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
 type wrapper struct {*Context}
 func f(w wrapper){_=w.Theme;_=wrapper.Theme;w.SetTheme(nil);_=wrapper.SetTheme;Current().SetTheme(nil)}
 `, func(t *testing.T, f productionFile) {
		if got := contextThemeReads(f, f.file); got != 2 {
			t.Errorf("promoted theme reads = %d, want 2", got)
		}
		if got := contextSetThemeCalls(f, f.file); got != 3 {
			t.Errorf("promoted SetTheme calls = %d, want 3", got)
		}
	})
}

func TestCrossFileWrapperSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import sdk "github.com/egoist/mygo/ui"
 type shadowed struct {*sdk.Context}
 type exposed struct {*sdk.Context}`,
		`import sdk "github.com/egoist/mygo/ui"
 func (shadowed) SetTheme(*sdk.Theme) {}
 func f(s shadowed, e exposed) {
  s.SetTheme(nil)
  shadowed.SetTheme(s, nil)
  e.SetTheme(nil)
  exposed.SetTheme(e, nil)
  sdk.Current().SetTheme(nil)
  alias:=e
  alias.SetTheme(nil)
 }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 4 {
				t.Errorf("cross-file SetTheme calls = %d, want 4", got)
			}
		})
	}
}

func parseSyntaxPackageFixtures(t *testing.T, sources ...string) []productionFile {
	t.Helper()
	fset := token.NewFileSet()
	out := make([]productionFile, 0, len(sources))
	for i, src := range sources {
		f, err := parser.ParseFile(fset, "track"+strconv.Itoa(i)+".go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, newProductionFile(f, nil))
	}
	return out
}

func TestMutuallyExclusiveBuildSetThemeFixture(t *testing.T) {
	files := parseSyntaxPackageFixtures(t,
		`package fixture
import sdk "github.com/egoist/mygo/ui"
type W struct { *sdk.Context }`,
		`//go:build !js

package fixture
import sdk "github.com/egoist/mygo/ui"
func (W) SetTheme(*sdk.Theme) {}
func nativeCall(w W) { w.SetTheme(nil) }`,
		`//go:build js

package fixture
func webCall(w W) { w.SetTheme(nil) }`,
	)
	native := files[1]
	web := files[2]

	// On the !js build, W.SetTheme shadows (*ui.Context).SetTheme.
	if got := contextSetThemeCallsInPackage(native, syntaxPackageIndexesForFile(native, files), native.file); got != 0 {
		t.Errorf("!js build SetTheme calls = %d, want 0", got)
	}
	// On the mutually exclusive js build, the !js method
	// does not exist, so w.SetTheme(nil) invokes (*ui.Context).SetTheme.
	if got := contextSetThemeCallsInPackage(web, syntaxPackageIndexesForFile(web, files), web.file); got != 1 {
		t.Errorf("js build SetTheme calls = %d, want 1", got)
	}
}

func TestCrossFileTypeAliasImportSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import native "github.com/egoist/mygo/ui"
 type C = native.Context`,
		`type W struct { *C }
 func f(w W) { alias:=w;alias.SetTheme(nil) }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 1 {
				t.Errorf("cross-file type alias SetTheme calls = %d, want 1", got)
			}
		})
	}
}

func TestCrossFileShallowEmbeddingShadowSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import sdk "github.com/egoist/mygo/ui"
 type S struct{}
 func (S) SetTheme(*sdk.Theme) {}
 type Plain struct{}
 type Wrapper struct { *sdk.Context }
 type OuterShadowed struct { S; Wrapper }
 type OuterPromoted struct { Plain; Wrapper }`,
		`func f(shadowed OuterShadowed, promoted OuterPromoted) {
  shadowed.SetTheme(nil)
  promoted.SetTheme(nil)
 }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 1 {
				t.Errorf("shallow embedding shadow SetTheme calls = %d, want 1", got)
			}
		})
	}

	// Same-depth conflict between a local method and an embedded SDK type must
	// not be reported as an SDK promotion on the syntax track.
	conflictFiles := parseSyntaxPackageFixtures(t,
		`package fixture
import sdk "github.com/egoist/mygo/ui"
type S struct{}
func (S) SetTheme(*sdk.Theme) {}
type Conflict struct { S; *sdk.Context }
func f(c Conflict) { c.SetTheme(nil) }`,
	)
	if got := contextSetThemeCallsInPackage(conflictFiles[0], syntaxPackageIndexesForFile(conflictFiles[0], conflictFiles), conflictFiles[0].file); got != 0 {
		t.Errorf("same-depth conflict SetTheme calls = %d, want 0", got)
	}
}

func TestThemeCallbackBoundaries(t *testing.T) {
	fixtureTracks(t, `import (
 sdk "github.com/egoist/mygo/ui"
 s "github.com/egoist/mygo/style"
 )
 type other struct{}
 func (other) Draw(fn func(*sdk.Painter, sdk.Rect)) {fn(nil,sdk.Rect{})}
 func mount(e sdk.Element){
  c:=sdk.Current()
  _=c.Theme()
  _=sdk.Untrack(c.Theme)
  _=sdk.Untrack(func()*sdk.Theme{return c.Theme()})
  sdk.Themed(c.Theme())
  e.Children(func(){_=sdk.Current().Theme()})
  func(){_=c.Theme()}()
  other{}.Draw(func(*sdk.Painter,sdk.Rect){_=c.Theme()})
  sdk.Show(sdk.NewSignal(true),func(){_=c.Theme()})
  mixed:=func(){_=c.Theme()}
  c.Post(mixed)
  mixed()
 }
 func chained(c *sdk.Context){
  method:=c.Theme
  alias:=method
  copy:=alias
  sdk.NewMemo(copy)
  read:=func()*sdk.Theme{return c.Theme()}
  indirect:=read
  sdk.NewMemo(indirect)
 }
 func alsoSync(c *sdk.Context){
  method:=c.Theme
  alias:=method
  _=sdk.Untrack(method)
  sdk.NewMemo(alias)
  read:=func()*sdk.Theme{return c.Theme()}
  indirect:=read
  sdk.NewMemo(read)
  _=sdk.Untrack(indirect)
 }
 func live(e sdk.Element){
  c:=sdk.Current()
  var posted func()
  posted=func(){e.Children(func(){_=sdk.Untrack(c.Theme)})}
  c.Post(posted)
  onHover:=func(){_=c.Theme()}
  e.OnHover(func(bool){onHover()})
  read:=c.Theme
  sdk.NewMemo(read)
  sdk.NewMemo(c.Theme)
  sdk.NewMemo[*sdk.Theme](func()*sdk.Theme{return c.Theme()})
  sdk.Watch(func()*sdk.Theme{return c.Theme()},func(_, _ *sdk.Theme){_=c.Theme()})
  sdk.Effect(func(){_=c.Theme()})
  e.Style(s.Dynamic(func()s.Attr{return s.Font(c.Theme().Font)}))
  e.Draw(func(p *sdk.Painter,r sdk.Rect){
   _=p.Theme()
   e.Children(func(){_=sdk.Untrack(c.Theme)})
  })
  e.OnClick(func(){_=c.Theme(); c.SetTheme(nil); c.SetThemes(nil,nil)})
 }`, func(t *testing.T, f productionFile) {
		declarationNodes(f.file, func(name string, d ast.Decl) {
			want := 0
			if name == "mount" {
				want = 9
			} else if name == "alsoSync" {
				want = 2
			}
			if got := contextThemeReads(f, d); got != want {
				t.Errorf("%s: mount reads = %d, want %d", name, got, want)
			}
		})
		if got := contextSetThemeCalls(f, f.file); got != 2 {
			t.Errorf("window theme writes in callback = %d, want 2", got)
		}
	})
}
