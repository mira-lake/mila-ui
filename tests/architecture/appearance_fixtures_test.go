package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func appearanceFixture(t *testing.T, src string) productionFile {
	t.Helper()
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "fixture.go", "package fixture\n"+src, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, exports := listGoPackages(t, repoRoot(t))
	conf := types.Config{Importer: newExportImporter(set, exports)}
	info := newTypeInfo()
	if _, err := conf.Check("fixture", set, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	return productionFile{f, info}
}

func TestRadiusAndFrameBypasses(t *testing.T) {
	f := appearanceFixture(t, `import (
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type other struct{}
 func(other) Radius(float32){}
 func check(e sdk.Element, c *sdk.Context, p *sdk.Painter, tok th.Tokens, n float32) {
 const bad=2+2
 e.Radius(0,bad,n,0);e.Radius(999);e.Radius(th.RadiusPill);e.Radius(0,0,n,n)
 tok.ApplyPanel(e).Radius(n);tok.ApplyFloating(e).Radius(n)
 tok.ApplyFloatingMaterial(e).Radius(n);other{}.Radius(4)
 el:=tok.ApplyPanel(e);el.Radius(n)
 el=tok.ApplyFloatingMaterial(e);el.Radius(n)
 el=tok.ApplyFloating(el);el.Radius(n)
 _ = func(){el=e;el.Radius(n)};el.Radius(n)
 var view=tok.ApplyPanel(e);view.Radius(n)
 _=p.AnimationFrameRate;_=(*sdk.Painter).AnimationFrame; c.AnimationFrame()
 prefs:=c.Preferences();_=prefs.ReduceMotion
 }`)
	if got := len(radiusViolations(f)); got != 8 {
		t.Errorf("radius diagnostics %d", got)
	}
	raw := productionFile{file: f.file}
	if frames, reduced := motionUses(raw.file, raw); frames != 2 || reduced != 1 {
		t.Errorf("inactive motion diagnostics %d, %d", frames, reduced)
	}
	if got := len(radiusViolations(raw)); got != 9 {
		t.Errorf("inactive radius diagnostics %d", got)
	}
	frames, reduced := motionUses(f.file, f)
	if frames != 2 || reduced != 1 {
		t.Errorf("motion diagnostics %d, %d", frames, reduced)
	}
}

func TestAppearanceContractFixtures(t *testing.T) {
	f := appearanceFixture(t, `import (
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type App=th.Appearance
 type Options struct{ Appearance *App; BorderTint sdk.Color; IconTint th.Tint; Saturation uint8; Monochrome bool }
 func F()*th.Appearance{return nil}
func SetTint(float32){}
func SetMonochrome(bool){}
func UpdateTint(amount float32,app *App){}
 func draw(c *sdk.Context){func(){_=th.TokensFor}()}
 func pure(){_=th.TokensFor}
 var _="MoNoSpace"
 var _="monospaced"
 `)
	for _, variant := range []productionFile{f, {file: f.file}} {
		declarationNodes(variant.file, func(symbol string, d ast.Decl) {
			switch symbol {
			case "F", "SetTint", "SetMonochrome":
				if got := appearanceAPI(variant, d); len(got) != 1 {
					t.Errorf("%s: got %v, want one diagnostic", symbol, got)
				}
			}
		})
	}
	api, scoped, mono := 0, 0, 0
	declarationNodes(f.file, func(_ string, d ast.Decl) { api += len(appearanceAPI(f, d)) })
	for n := range ast.Preorder(f.file) {
		if monoLiteral(n) {
			mono++
		}
		if id, ok := n.(*ast.Ident); ok && packageFunction(f.info.Uses[id], milaThemeImportPath, "TokensFor") && hasContextInScope(f, id.Pos()) {
			scoped++
		}
	}
	if api != 8 || scoped != 1 || mono != 1 {
		t.Errorf("API, scope and font diagnostics: %d, %d, %d", api, scoped, mono)
	}
}

func TestPalettePurityFixtures(t *testing.T) {
	for _, tc := range []struct {
		src string
		ok  bool
	}{
		{`import u "github.com/egoist/mygo/ui";var color=u.RGB(1,2,3)`, true},
		{`import _ "time"`, false}, {`func init(){}`, false}, {`var ink=func()int{return 1}()`, false},
		{`import "time";var when=time.Now()`, false},
		{`import "time";var clock=time.Now`, false},
	} {
		if purePalette(appearanceFixture(t, tc.src)) != tc.ok {
			t.Error(tc.src)
		}
	}
}

func TestColorChannelUpdates(t *testing.T) {
	f := appearanceFixture(t, `import sdk "github.com/egoist/mygo/ui"
 func update(c sdk.Color,n uint8){
 c.R++;c.G--;c.B++;c.A++;c.R=uint8(1);c.G=byte(255);c.B=n
 }`)
	for _, variant := range []productionFile{f, {file: f.file}} {
		if got := tokenCounter(variant)(f.file); got.colorLit != 5 {
			t.Errorf("channel writes = %d, want 5", got.colorLit)
		}
	}
}
