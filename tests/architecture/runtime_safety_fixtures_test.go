package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type fixtureImports struct{ types.Importer }

func (i fixtureImports) Import(path string) (*types.Package, error) {
	var src string
	switch path {
	case "example.org/ui":
		// A matching name and signature exercise import identity.
		src = "package ui; func Overlay(func()){}"
	case sdkRuntimePath:
		// The native window package need not be a dependency of the UI library.
		src = `package mygo
 type Window struct{}
 func (*Window) Update(func()){}
 func RunOnMain(func()){}`
	default:
		return i.Importer.Import(path)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "other.go", src, 0)
	if err != nil {
		return nil, err
	}
	return new(types.Config).Check(path, fset, []*ast.File{f}, nil)
}

func runtimeFixture(t *testing.T, path, src string) (*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	_, exports := listGoPackages(t, repoRoot(t))
	file, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	conf := types.Config{Importer: fixtureImports{newExportImporter(fset, exports)}}
	if _, err := conf.Check(path, fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	return file, info
}

func TestRuntimeSafetyFixtures(t *testing.T) {
	const header = `package composer
import("time";"github.com/egoist/mygo/ui")
type trayState struct{lastEscapeStopAt time.Time}
type State struct{tray trayState}
func(*State)EscapeStopArmed(time.Time){}
type clock struct{}
func(clock) Now()time.Time{return time.Time{}}
func work(uint64){}
type contextAlias = ui.Context
func check(ctx *contextAlias,e, other ui.Element,p *ui.Painter,k ui.TextKey,input *ui.TextInputElement, area *ui.TextAreaElement,s *State,c clock,ev struct{Time time.Time},now time.Time){
`
	for _, tc := range []struct {
		name, body                       string
		handles, probes, latches, clocks int
	}{
		{"context method value", "fn:=ctx.Now;go fn()", 1, 0, 0, 0},
		{"context shadow and UI callback", "e.Children(func(){ctx.Now()});go func(){ctx:=ui.Context{};ctx.Now()}()", 0, 0, 0, 0},
		{"pointer and container receivers", "ep:=&e; box:=struct{editor ui.Element}{e};els:=[]ui.Element{e};go ep.Focus();go func(){box.editor.Focus();(*ep).Bounds();els[0].Focus()}()", 4, 0, 0, 0},
		{"local receiver aliases", "go func(){local:=e;local.Bounds();local=ui.Element{};local.Bounds()}()", 1, 0, 0, 0},
		{"method expressions and values", "fn:=e.Focus;go fn();go ui.Element.Focus(e);go func(){f:=p.Now;f();ui.Element.Bounds(e)}()", 4, 0, 0, 0},
		{"deferred worker callback", "go func(){defer func(){e.Bounds()}()}()", 1, 0, 0, 0},
		{"fresh local method value", "go func(){e:=ui.Element{};f:=e.Bounds;f()}()", 0, 0, 0, 0},
		{"outer built handle", "editor:=func()ui.Element{return e}();go func(){editor.Focus()}()", 1, 0, 0, 0},
		{"callback wall alias", "stamp:=time.Now();e.Children(func(){(s.EscapeStopArmed)(stamp)})", 0, 0, 0, 1},
		{"callback local clock", "stamp:=c.Now();e.Children(func(){stamp=time.Now();s.EscapeStopArmed(stamp)});s.EscapeStopArmed(stamp)", 0, 0, 0, 1},
		{"callback scoped alias", "stamp:=c.Now();e.Children(func(){stamp:=time.Now();_=stamp});s.EscapeStopArmed(stamp)", 0, 0, 0, 0},
		{"callback field latch", "owner:=struct{editor *ui.TextInputElement; marked bool}{editor:input};cur:=owner.editor.Composing();e.Children(func(){_=cur||owner.marked;owner.marked=cur})", 0, 0, 1, 0},
		{"distinct field roots", "type owner struct{editor *ui.TextInputElement; marked bool};a,b:=owner{editor:input},owner{};cur:=a.editor.Composing();e.Children(func(){_=cur||a.marked;b.marked=cur;_=b})", 0, 0, 0, 0},
		{"type-erased pointer", "var value any=&k; _,_=value.(interface{Composing()bool});value=e;_,_=value.(interface{Composing()bool})", 0, 1, 0, 0},
		{"key method values", "kp:=&k;_=any(kp).(interface{Composing()bool}).Composing;_=any(k).(interface{Composing()bool}).Composing;_=input.Composing", 0, 2, 0, 0},
		{"tuple assignment kills provenance", "stamp:=time.Now();stamp,_=func()(time.Time,bool){return c.Now(),true}();s.EscapeStopArmed(stamp)", 0, 0, 0, 0},
		{"switch fallback", "switch{case now.IsZero():now=time.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"type switch fallback", "switch any(e).(type){case ui.Element:now=time.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"select alternatives", "ch:=make(chan int);select{case <-ch:now=time.Now();default:now=c.Now()};s.EscapeStopArmed(now)", 0, 0, 0, 0},
		{"all branches supply wall clock", "switch{case now.IsZero():now=time.Now();default:now=time.Now().Add(time.Second)};s.EscapeStopArmed(now)", 0, 0, 0, 1},
		{"direct handle", "go e.Focus()", 1, 0, 0, 0},
		{"captured handles", "go func(){e.Bounds();p.Now()}()", 2, 0, 0, 0},
		{"parameter handle", "go func(el ui.Element){el.Focused()}(e)", 1, 0, 0, 0},
		{"safe worker", "id:=e.ID();go work(id);go work(e.ID());go func(){e:=ui.Element{};e.Bounds();ctx.Post(func(){other.Focus()}); _=other==(ui.Element{})}()", 0, 0, 0, 0},
		{"probe assertion", "_,_=any(k).(interface{Composing()bool})", 0, 1, 0, 0},
		{"probe switch", "switch interface{}(k).(type){case interface{Composing()bool}:}", 0, 1, 0, 0},
		{"probe method", "any(k).(interface{Composing()bool}).Composing();input.Composing()", 0, 1, 0, 0},
		{"two frames", "slot:=ui.NewSignal(false);cur:=input.Composing();previous:=slot.Peek();gate:=previous||cur;slot.Set(cur);_=gate", 0, 0, 1, 0},
		{"untracked latch", "slot:=ui.NewSignal(false);cur:=ui.Untrack(input.Composing);_=ui.Untrack(slot.Get)||cur;slot.Set(cur)", 0, 0, 1, 0},
		{"explicit latch", "slot:=ui.NewSignal[bool](false);cur:=area.Composing();gate:=cur||slot.Get();slot.Set(cur);_=gate", 0, 0, 1, 0},
		{"memo latch", "slot:=ui.NewMemo(func() bool{return false}); cur:=input.Composing(); _=slot.Get()||cur; slot.Set(cur)", 0, 0, 1, 0},
		{"memo unrelated", "slot:=ui.NewMemo(func() bool{return false}); _=slot.Peek()||input.Composing(); slot.Set(area.Composing())", 0, 0, 0, 0},
		{"memo immediate", "slot:=ui.NewMemo(func() bool{return false}); cur:=input.Composing(); slot.Set(cur); _=slot.Get()||cur", 0, 0, 0, 0},
		{"store latch", "slot:=ui.NewStore(false); cur:=input.Composing(); _=cur||slot.Peek(); slot.Set(cur)", 0, 0, 1, 0},
		{"store update", "slot:=ui.NewStore(false); cur:=input.Composing(); _=cur||slot.Get(); slot.Update(func(v *bool){*v=cur})", 0, 0, 1, 0},
		{"store unrelated", "slot:=ui.NewStore(false); _=slot.Get()||input.Composing(); slot.Set(area.Composing())", 0, 0, 0, 0},
		{"store immediate", "slot:=ui.NewStore(false); cur:=input.Composing(); slot.Set(cur); _=cur||slot.Get()", 0, 0, 0, 0},
		{"signal update", "slot:=ui.NewSignal(false); cur:=input.Composing(); _=cur||slot.Get(); slot.Update(func(bool)bool{return cur})", 0, 0, 1, 0},
		{"captured bool", "var marked bool;ui.Effect(func(){cur:=input.Composing();_=cur||marked;marked=cur})", 0, 0, 1, 0},
		{"write before sample", "slot:=ui.NewSignal(false);cur:=input.Composing();slot.Set(cur);_=cur||slot.Get()", 0, 0, 0, 0},
		{"separate paths", "slot:=ui.NewSignal(false);cur:=input.Composing();if e.Focused(){_=cur||slot.Peek()}else{slot.Set(cur)}", 0, 0, 0, 0},
		{"different editors", "slot:=ui.NewSignal(false);cur:=input.Composing();_=cur||slot.Get();slot.Set(area.Composing())", 0, 0, 0, 0},
		{"event driven", "marked:=input.Composing();hadPreedit:=marked;marked=false;_=hadPreedit||marked;tracker:=struct{marked bool}{};tracker.marked=input.Composing()", 0, 0, 0, 0},
		{"wall alias", "stamp:=time.Now();alias:=stamp;s.EscapeStopArmed(alias)", 0, 0, 0, 1},
		{"conditional source", "stamp:=time.Now();if any(k).(interface{Composing()bool}).Composing(){stamp=c.Now()};s.EscapeStopArmed(stamp)", 0, 1, 0, 0},
		{"UI callback", "go func(){_ = func(){e.Bounds()}}()", 1, 0, 0, 0},
		{"active editors", "go func(){input.Composing();area.Focus();k.Text()}()", 3, 0, 0, 0},
		{"context acquisition", "go func(){ui.Current().Now()}()", 1, 0, 0, 0},
		{"signal on worker", "sig:=ui.NewSignal(false);go func(){sig.Set(true);ctx.Post(func(){sig.Set(false)})}()", 1, 0, 0, 0},
		{"typed reader", "var r ui.Reader[int]=ui.NewSignal(0);go func(){r.Get()}()", 1, 0, 0, 0},
		{"timer worker", "time.AfterFunc(time.Second,func(){e.Focus();ctx.Post(func(){e.Focus()})})", 1, 0, 0, 0},
		{"captured flag initialized", "marked:=false;ui.Effect(func(){cur:=area.Composing();_=cur||marked;marked=cur})", 0, 0, 1, 0},
		{"worker key alias", "go func(){key:=k;key.Text()}()", 1, 0, 0, 0},
		{"nested named worker", "run:=func(){input.Focus()};go func(){go run()}()", 1, 0, 0, 0},
		{"named worker", "run:=func(){input.Focus()};go run()", 1, 0, 0, 0},
		{"deadline write", "wall:=time.Now;tray:=&s.tray;tray.lastEscapeStopAt=wall().Add(time.Second);s.tray.lastEscapeStopAt=ctx.Now()", 0, 0, 0, 1},
		{"window clock", "s.EscapeStopArmed(ctx.Now());s.EscapeStopArmed(p.Now());s.tray.lastEscapeStopAt=ctx.Now()", 0, 0, 0, 0},
		{"unrelated deadline", "x:=struct{lastEscapeStopAt time.Time}{};x.lastEscapeStopAt=time.Now();_=time.Since(x.lastEscapeStopAt)", 0, 0, 0, 0},
		{"wall offset", "stamp:=time.Now().Add(time.Second);s.EscapeStopArmed(stamp)", 0, 0, 0, 1},
		{"deadline compare", "s.tray.lastEscapeStopAt.Compare(time.Now())", 0, 0, 0, 1},
		{"deadline comparisons", "time.Now().Sub(s.tray.lastEscapeStopAt);v:=s.tray.lastEscapeStopAt;_=time.Until(v);_=time.Since(v);v.Equal(time.Now())", 0, 0, 0, 4},
		{"UI clocks", "s.EscapeStopArmed(c.Now());s.EscapeStopArmed(ev.Time);time.Now().After(now)", 0, 0, 0, 0},
		{"public fallback", "if now.IsZero(){now=time.Now()};_=now.Sub(s.tray.lastEscapeStopAt)", 0, 0, 0, 0},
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
func timers() { _=talias.After(time.Second); _=time.AfterFunc(time.Second,func(){}); _=time.NewTimer(time.Second);_=time.NewTicker(time.Second);_=time.Tick(time.Second);time.Sleep(time.Second) }
`
	file, info := runtimeFixture(t, milaUIPrefix+"fixture", src)
	expected := map[string]int{
		path + " allowed":        1,
		path + " forbiddenSince": 1,
		path + " forbiddenUntil": 1,
		path + " forbiddenAlias": 1,
		path + " timers":         6,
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
 v.ctx.Post(func(){v.ctx.Now();go v.ctx.Now()})
 post:=v.ctx.Post;post(func(){v.ctx.Now()})
 (*sdk.Context).Post(v.ctx,func(){v.ctx.Now()})
 go v.ctx.Post(func(){v.ctx.Now()})
 v.ctx.Now()
 }()}`)
	if got := len(scanRuntime(f, info).handles); got != 3 {
		t.Fatalf("%d background context uses, want 3", got)
	}
}

func TestNamedBackgroundCallbacks(t *testing.T) {
	const header = `package fixture
import ("context"; "time"; "github.com/egoist/mygo/ui")
var element ui.Element
func use(e ui.Element) { e.Focus() }
func after() { element.Focus() }
func post(c *ui.Context, e ui.Element) { c.Post(func() { e.Focus() }) }
func postLocal(c *ui.Context,e ui.Element) { apply := func(){ e.Focus() }; c.Post(apply) }
func postAndCall(c *ui.Context,e ui.Element) { apply := func(){ e.Focus() }; c.Post(apply); apply() }
func visit(e ui.Element) { use(e); visit(e) }
func fetch(context.Context, int) (int,error) { element.Focus(); return 0,nil }
func local(context.Context, int) (int,error) { return 1,nil }
func invoke(fn func() bool) { fn() }
type view struct { e ui.Element }
func (v view) start() { v.e.Focus() }
var _ = time.Second
func run(c *ui.Context, e ui.Element, v view) {
`
	for _, tc := range []struct {
		body string
		want int
	}{
		{"go use(e)", 1},
		{"go v.start()", 1},
		{"start := v.start; go start()", 1},
		{"go invoke(e.Focused)", 1},
		{"go invoke(func() bool { return e.Focused() })", 1},
		{"go func(){ use(e) }()", 1},
		{"go visit(e)", 1},
		{"go postLocal(c,e)", 0},
		{"go postAndCall(c,e)", 1},
		{"go func(){ apply := func(){ go e.Focus() }; c.Post(apply) }()", 1},
		{"go func(){ cb := func(){e.Focus()}; c.Post(cb) }()", 0},
		{"go func(){ invoke(func() bool {return e.Focused()}) }()", 1},
		{"go func(fn func()bool){ fn() }(e.Focused)", 1},
		{"go post(c,e)", 0},
		{"use(e); go invoke(func() bool { return true })", 0},
		{"time.AfterFunc(time.Second,after)", 1},
		{"ui.NewAsync(nil,fetch)", 1},
		{"ui.NewAsync(nil,local)", 0},
	} {
		t.Run(tc.body, func(t *testing.T) {
			file, info := runtimeFixture(t, "fixture", header+tc.body+"}")
			if got := len(scanRuntime(file, info).handles); got != tc.want {
				t.Errorf("background UI calls = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRuntimeAsyncDispatch(t *testing.T) {
	const header = `package fixture
 import("context";sdk "github.com/egoist/mygo/ui")
 type other struct{}
 func(other) Post(fn func()){fn()}
 func run(c *sdk.Context,e sdk.Element){
 `
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"source and fetch", `sdk.NewAsync(func()uint64{return e.ID()},func(context.Context,uint64)(int,error){e.Focus();return 0,nil})`, 1},
		{"explicit and equality", `sdk.NewAsyncFunc[int,int](nil,func(context.Context,int)(int,error){c.Now();return 0,nil},func(a,b int)bool{return e.Focused()})`, 1},
		{"local fetch", `fetch:=func(context.Context,int)(int,error){e.Bounds();return 0,nil};load:=sdk.NewAsync[int,int];load(nil,fetch)`, 1},
		{"posted result", `sdk.NewAsync(nil,func(context.Context,int)(int,error){c.Post(func(){e.Focus()});return 0,nil})`, 0},
		{"unrelated post", `sdk.NewAsync(nil,func(context.Context,int)(int,error){other{}.Post(func(){e.Focus()});return 0,nil})`, 1},
		{"nested worker", `sdk.NewAsync(nil,func(context.Context,int)(int,error){c.Post(func(){go e.Focus()});return 0,nil})`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, info := runtimeFixture(t, "fixture", header+tc.body+"}")
			if got := len(scanRuntime(file, info).handles); got != tc.want {
				t.Errorf("background UI calls = %d, want %d", got, tc.want)
			}
		})
	}
}
