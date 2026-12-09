package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type fixtureImports map[string]*types.Package

func (i fixtureImports) Import(path string) (*types.Package, error) {
	if pkg := i[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unknown fixture import %q", path)
}

func runtimeFixture(t *testing.T, path, src string) (*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	_, exports := listGoPackages(t, repoRoot(t))
	timePkg, err := newExportImporter(fset, exports).Import("time")
	if err != nil {
		t.Fatal(err)
	}
	imports := fixtureImports{"time": timePkg}
	check := func(path, src string) (*ast.File, *types.Info, *types.Package) {
		t.Helper()
		file, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := newTypeInfo()
		conf := types.Config{Importer: imports}
		pkg, err := conf.Check(path, fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		return file, info, pkg
	}
	_, _, imports[mygoUIImportPath] = check(mygoUIImportPath, `package ui
type Color struct{A uint8}
func(Color) Alpha(float32)Color{return Color{}}
type Context struct{}
func(*Context) Now(){}
type Element struct{}
func(Element) Children(func()){}
func(Element) Focus(){}
func(Element) Focused()bool{return false}
func(Element) ID()int{return 0}
func(Element) Bounds(){}
func(Element) Composing()bool{return false}
type Painter struct{}
func(*Painter) Fill(int){}
type Services struct{}
func(Services) Invalidate(){}
func Local[T any](Element,string,func()T)*T{return nil}
type TextKey struct{}
func(TextKey) Composing()bool{return false}
func Overlay(int,func()){}
`)
	_, _, imports["github.com/egoist/mygo"] = check("github.com/egoist/mygo", `package mygo
type Window struct{}
func (*Window) Update(func()){}
func RunOnMain(func()){}`)
	_, _, imports["example.org/ui"] = check("example.org/ui", `package ui
func Overlay(int,func()){}
`)
	file, info, _ := check(path, src)
	return file, info
}

func TestRuntimeSafetyFixtures(t *testing.T) {
	const header = `package composer
import("time";"github.com/egoist/mygo/ui")
type State struct{lastEscapeStopAt time.Time}
func(*State)EscapeStopArmed(time.Time){}
type clock struct{}
func(clock) Now()time.Time{return time.Time{}}
func work(int){}
type contextAlias = ui.Context
func check(ctx *contextAlias,e, other ui.Element,p *ui.Painter,k ui.TextKey,service ui.Services,s *State,c clock,ev struct{Time time.Time},now time.Time){
`
	for _, tc := range []struct {
		name, body                       string
		handles, probes, latches, clocks int
	}{
		{"context method value", "fn:=ctx.Now;go fn()", 1, 0, 0, 0},
		{"context shadow and UI callback", "e.Children(func(){ctx.Now()});go func(){ctx:=ui.Context{};ctx.Now()}()", 0, 0, 0, 0},
		{"pointer and container receivers", "ep:=&e; box:=struct{editor ui.Element}{e};els:=[]ui.Element{e};go ep.Focus();go func(){box.editor.Focus();(*ep).Bounds();els[0].Focus()}()", 4, 0, 0, 0},
		{"local receiver aliases", "go func(){local:=e;local.Bounds();local=ui.Element{};local.Bounds()}()", 1, 0, 0, 0},
		{"method expressions and values", "fn:=e.Focus;go fn();go ui.Element.Focus(e);go func(){f:=p.Fill;f(1);ui.Element.Bounds(e)}()", 4, 0, 0, 0},
		{"deferred worker callback", "go func(){defer func(){e.Bounds()}()}()", 1, 0, 0, 0},
		{"fresh local method value", "go func(){e:=ui.Element{};f:=e.Bounds;f()}()", 0, 0, 0, 0},
		{"outer built handle", "editor:=func()ui.Element{return e}();go func(){editor.Focus()}()", 1, 0, 0, 0},
		{"callback wall alias", "stamp:=time.Now();e.Children(func(){(s.EscapeStopArmed)(stamp)})", 0, 0, 0, 1},
		{"callback local clock", "stamp:=c.Now();e.Children(func(){stamp=time.Now();s.EscapeStopArmed(stamp)});s.EscapeStopArmed(stamp)", 0, 0, 0, 1},
		{"callback scoped alias", "stamp:=c.Now();e.Children(func(){stamp:=time.Now();_=stamp});s.EscapeStopArmed(stamp)", 0, 0, 0, 0},
		{"callback field latch", "owner:=struct{editor ui.Element}{e};slot:=ui.Local(owner.editor,\"mark\",func()bool{return false});cur:=owner.editor.Composing();e.Children(func(){_=cur||*slot;*slot=cur})", 0, 0, 1, 0},
		{"distinct field roots", "type owner struct{editor ui.Element};a,b:=owner{e},owner{other};slot:=ui.Local(a.editor,\"mark\",func()bool{return false});cur:=b.editor.Composing();e.Children(func(){_=cur||*slot;*slot=cur})", 0, 0, 0, 0},
		{"type-erased pointer", "var value any=&k; _,_=value.(interface{Composing()bool});value=e;_,_=value.(interface{Composing()bool})", 0, 1, 0, 0},
		{"key method values", "kp:=&k;_=kp.Composing;_=(*ui.TextKey).Composing;_=e.Composing", 0, 2, 0, 0},
		{"tuple assignment kills provenance", "stamp:=time.Now();stamp,_=func()(time.Time,bool){return c.Now(),true}();s.EscapeStopArmed(stamp)", 0, 0, 0, 0},
		{"switch fallback", "switch{case now.IsZero():now=time.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"type switch fallback", "switch any(e).(type){case ui.Element:now=time.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"select alternatives", "ch:=make(chan int);select{case <-ch:now=time.Now();default:now=c.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"all branches supply wall clock", "switch{case now.IsZero():now=time.Now();default:now=time.Now().Add(time.Second)};s.EscapeStopArmed(now)", 0, 0, 0, 1},
		{"direct handle", "go e.Focus()", 1, 0, 0, 0},
		{"captured handles", "go func(){e.Bounds();p.Fill(1)}()", 2, 0, 0, 0},
		{"parameter handle", "go func(el ui.Element){el.Focused()}(e)", 1, 0, 0, 0},
		{"safe worker", "id:=e.ID();go work(id);go work(e.ID());go func(){e:=ui.Element{};e.Bounds();service.Invalidate(); _=other==(ui.Element{})}()", 0, 0, 0, 0},
		{"probe assertion", "_,_=any(k).(interface{Composing()bool})", 0, 1, 0, 0},
		{"probe switch", "switch interface{}(k).(type){case interface{Composing()bool}:}", 0, 1, 0, 0},
		{"probe method", "k.Composing();e.Composing()", 0, 1, 0, 0},
		{"two frames", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();previous:=*slot; gate:=previous||cur;*slot=cur;_=gate", 0, 0, 1, 0},
		{"explicit latch", "slot:=ui.Local[bool](e,\"mark\",func()bool{return false});cur:=e.Composing(); gate:=cur||*slot;*slot=cur;_=gate", 0, 0, 1, 0},
		{"write before sample", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();*slot=cur;_=cur||*slot", 0, 0, 0, 0},
		{"separate paths", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();if e.Focused(){_=cur||*slot}else{*slot=cur}", 0, 0, 0, 0},
		{"different editors", "slot:=ui.Local(other,\"mark\",func()bool{return false});cur:=e.Composing();_=cur||*slot;*slot=cur", 0, 0, 0, 0},
		{"event driven", "marked:=e.Composing();hadPreedit:=marked;marked=false;_=hadPreedit||marked;tracker:=struct{marked bool}{};tracker.marked=e.Composing()", 0, 0, 0, 0},
		{"wall alias", "stamp:=time.Now();alias:=stamp;s.EscapeStopArmed(alias)", 0, 0, 0, 1},
		{"conditional source", "stamp:=time.Now();if k.Composing(){stamp=c.Now()};s.EscapeStopArmed(stamp)", 0, 1, 0, 0},
		{"UI callback", "go func(){_ = func(){e.Bounds()}}()", 1, 0, 0, 0},
		{"wall offset", "stamp:=time.Now().Add(time.Second);s.EscapeStopArmed(stamp)", 0, 0, 0, 1},
		{"deadline comparisons", "time.Now().Sub(s.lastEscapeStopAt);v:=s.lastEscapeStopAt;_=time.Until(v);_=time.Since(v);v.Equal(time.Now())", 0, 0, 0, 4},
		{"UI clocks", "s.EscapeStopArmed(c.Now());s.EscapeStopArmed(ev.Time);time.Now().After(now)", 0, 0, 0, 0},
		{"public fallback", "if now.IsZero(){now=time.Now()};_=now.Sub(s.lastEscapeStopAt)", 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, info := runtimeFixture(t, milaUIPrefix+"composer", header+tc.body+"}")
			issues := scanRuntime(f, info)
			l, c := issues.latches, issues.clocks
			if h, p := len(issues.handles), issues.probes; h != tc.handles || p != tc.probes || l != tc.latches || len(c) != tc.clocks {
				t.Fatalf("got handles/probes/latches/clocks %d/%d/%d/%d, want %d/%d/%d/%d", h, p, l, len(c), tc.handles, tc.probes, tc.latches, tc.clocks)
			}
		})
	}
}

func TestRuntimePackageInitializerCallback(t *testing.T) {
	const src = `package composer
 import "time"
 type State struct{}
 func(State) EscapeStopArmed(time.Time){}
 var callback=func(){
 stamp:=time.Now()
 nested:=func(){State{}.EscapeStopArmed(stamp)}
 nested()
 }`
	file, info := runtimeFixture(t, milaUIPrefix+"composer", src)
	if n := len(scanRuntime(file, info).clocks); n != 1 {
		t.Fatalf("got %d wall-clock uses, want 1", n)
	}
}

func TestWallClockGateFixtures(t *testing.T) {
	const path = "ui/fixture/clock.go"
	const src = `package fixture
import (
	"time"
	talias "time"
)
type uiClock struct{}
func (uiClock) Now() time.Time { return time.Time{} }
func safe(c uiClock, t time.Time) time.Time { return c.Now().Add(time.Second) }
func allowed() time.Time { return time.Now() }
func forbiddenSince(t time.Time) time.Duration { return time.Since(t) }
func forbiddenUntil(t time.Time) time.Duration { return talias.Until(t) }
var forbiddenAlias = time.Now
`
	file, info := runtimeFixture(t, milaUIPrefix+"fixture", src)
	expected := map[string]int{
		path + " allowed":        1,
		path + " forbiddenSince": 1,
		path + " forbiddenUntil": 1,
		path + " forbiddenAlias": 1,
	}
	// Verify typed mode: exact match passes; extra call, missing allowlist, and stale allowlist all fail.
	typedFiles := map[string]productionFile{path: newProductionFile(file, info)}
	checkSymbolFixtures(t, expected, path+" allowed", 2, func(allowed map[string]int) []string {
		return wallClockProblems(typedFiles, allowed)
	})
	// Verify syntax-only fallback (inactive build-variant files with info == nil).
	syntaxFiles := map[string]productionFile{path: {file: file}}
	checkSymbolFixtures(t, expected, path+" allowed", 2, func(allowed map[string]int) []string {
		return wallClockProblems(syntaxFiles, allowed)
	})
}

func TestBackgroundContextDispatch(t *testing.T) {
	f, info := runtimeFixture(t, "fixture", `package fixture
 import(app "github.com/egoist/mygo";sdk "github.com/egoist/mygo/ui")
 type View struct{ctx *sdk.Context}
 func(v View)start(w *app.Window){go func(){
 app.RunOnMain(func(){v.ctx.Now()})
 w.Update(func(){v.ctx.Now();go v.ctx.Now()})
 v.ctx.Now()
 }()}`)
	if got := len(scanRuntime(f, info).handles); got != 2 {
		t.Fatalf("%d background context uses, want 2", got)
	}
}
