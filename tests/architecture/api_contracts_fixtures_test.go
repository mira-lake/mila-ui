package architecture_test

import (
	"go/ast"
	"go/constant"
	"slices"
	"testing"
)

func TestPublicAPIContractFixtures(t *testing.T) {
	if !documentsNilState(stateContract{param: "s", doc: "A nil state uses local storage."}) ||
		!documentsNilState(stateContract{param: "s", doc: "Pass nil for a local state."}) ||
		documentsNilState(stateContract{param: "s", doc: "Supply a non-nil state."}) ||
		documentsNilState(stateContract{param: "s", doc: "A nil reader disables editing."}) {
		t.Error("nil state documentation was misclassified")
	}
	fixtureTracks(t, `import (
 sdk "github.com/egoist/mygo/ui"
 m "github.com/mira-lake/mila-ui/internal/uishared/mount"
 readers "github.com/mira-lake/mila-ui/internal/uishared/readers"
 b "github.com/mira-lake/mila-ui/ui/button"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type State struct{}
 type localContext struct{}
 type aliasState = State
 type callback func(*sdk.Context)
 type labelReader func() string
 type element = sdk.Element
 type internal[T any] struct{}
 func (*internal[T]) Render(state *State, cb callback, size b.Size) sdk.Element {return sdk.Element{}}
 type Public[T any] struct{}
 func (*Public[T]) Render(state *State, cb callback) sdk.Element {return sdk.Element{}}
 type Options struct{
  AnchorSet bool
  IndentSet *int
  unexportedSet bool
  Legacy b.Size
  Size th.ControlSize
  Action func()
  OnSubmit func()
  Onvisible func()
  Body func()
  CanMove func()bool
  StateFunc func() *State
  LabelFunc labelReader
  Snapshot func() (string, int)
  Active func() bool
  Selected sdk.Reader[bool]
  Enabled *sdk.Signal[bool]
  TargetFunc func() sdk.Element
  ActionFunc func()
  ClickFunc func(int)bool
  SaveFunc func() error
  Make func() element
  MakeInput func() *sdk.TextInputElement
  TargetInputFunc func() *sdk.TextInputElement
  Capture callback
  Accept func(*localContext)
 }
 func WithCallback(cb func(*sdk.Context)){}
 func Required(state *State) sdk.Element {
  if nil==state {panic("state is required")}
  return sdk.Element{}
 }
 // Optional returns an empty element for nil state.
 func Optional(state *aliasState) sdk.Element {
  if state==nil{return sdk.Element{}}
  return sdk.Element{}
 }
 func BadLiteral(state *State) sdk.Element{
  if state==nil{state=&State{}}
  return sdk.Element{}
 }
 func BadNew(state *State) sdk.Element{
  if state==nil{state=new(State)}
  return sdk.Element{}
 }
 func BadAddress(s *State) sdk.Element{
  if s==nil{var local State;s=&local}
  return sdk.Element{}
 }
 func BadConstructor(s *State) sdk.Element{
  if s==nil{s=NewState()}
  return sdk.Element{}
 }
 func BadPrivateConstructor(s *State) sdk.Element{
  if s==nil{s=newState()}
  return sdk.Element{}
 }
 func NewState()*State{return &State{}}
 func newState()*State{return &State{}}
 var retained State
 func Local(s *State) sdk.Element {
  if s==nil{s=sdk.NewSignal(&State{}).Get()}
  if s==nil{s=&retained}
  return sdk.Box().Hidden(func()bool{return s==nil})
 }
 func Mounted(s *State) sdk.Element {
  if s==nil {s=&State{}}
  return sdk.Column().Children(func(){sdk.Box().Hidden(func()bool{return s==nil})})
 }
 func MountedSession(s *State) sdk.Element {
  if s==nil{s=&State{}}
  m.Session[int](func()(int,bool){return 1,true},func(int){_=s})
  return sdk.Row()
 }
 func BoundAccess(s *State) sdk.Element {
  if s==nil{s=&State{}}
  return sdk.Box().AccessHidden(func()bool{return s==nil})
 }
 func DragValue(s *State) sdk.Element {
  if s==nil{s=&State{}}
  return sdk.Box().DragFrom(func()any{return s})
 }
 func MenuBuilder(s *State) sdk.Element {
  if s==nil{s=&State{}}
  return sdk.Box().PopoverMenuButton(func(*sdk.Menu){_=s})
 }
 func NestedForm(s *State) sdk.Element {
  if s==nil{s=&State{}}
  return sdk.Form(func(){alias:=s;sdk.Box().OnClick(func(){_=alias})})
 }
 func NestedRich(s *State) sdk.Element {
  if s==nil{s=&State{}}
  contents:=func(){sdk.Box().OnClick(func(){_=s})}
  return sdk.RichText(contents)
 }
 func JustBuilt(s *State) sdk.Element {
  if s==nil{s=&State{}}
  return sdk.Form(func(){_=s})
 }
 func DeadAlias(s *State) sdk.Element {
  if s==nil{s=&State{}}
  var alias *State
  _=func(){alias=s}
  return sdk.Box().OnClick(func(){_=alias})
 }
 func ParallelAlias(s *State) sdk.Element {
  if s==nil{s=&State{}}
  var alias *State
  s,alias=nil,s
  return sdk.Box().OnClick(func(){_=alias})
 }
 func ReplacedAlias(s *State) sdk.Element {
  if s==nil{s=&State{}}
  alias:=s
  alias=nil
  return sdk.Box().OnClick(func(){_=alias})
 }
 func Immediate(s *State) sdk.Element {
  if s==nil{s=&State{}}
  func(){sdk.Box().OnClick(func(){_=s})}()
  return sdk.Box()
 }
 func ChildrenOnly(s *State) sdk.Element {
  if s==nil {s=&State{}}
  return sdk.Column().Children(func(){_ = s})
 }
 func StaticChild(s *State) sdk.Element {
  if s==nil {s=&State{}}
  return sdk.Column().Children(func(){sdk.Box().Hidden(s==nil)})
 }
 type slot struct { primary, other *State }
 func attach(x slot) { s:=x.primary; sdk.Box().OnClick(func(){_ = s}) }
 func build(fn func()) sdk.Element { fn(); return sdk.Box() }
 func Forwarded(s *State) sdk.Element {
  mount := func(args slot){attach(slot{primary: args.primary})}
  if s==nil {s=&State{}}
  return build(func(){mount(slot{primary: s})})
 }
 func OtherField(s *State) sdk.Element {
  if s==nil {s=&State{}}
  return sdk.Column().Children(func(){attach(slot{other: s})})
 }
 func UnusedClosure(s *State) sdk.Element {
  if s==nil {s=&State{}}
  _ = func(){sdk.Box().OnClick(func(){_ = s})}
  return sdk.Box()
 }
 func NotMounted(s *State) sdk.Element {
  if s==nil {s=&State{}}
  return sdk.Box().Hidden(sdk.Untrack(func()bool{return s==nil}))
 }
 func BadBinding(s *State) sdk.Element {
  return sdk.Box().Hidden(func()bool{
   st := s
   if st==nil{st=NewState()}
   return st==nil
  })
 }
 func ReadState(s *State, o Options) sdk.Element {
  owner:=func()*State{if o.StateFunc!=nil{return o.StateFunc()};return s}
  current:=sdk.Untrack(owner)
  if current==nil{return sdk.Element{}}
  return sdk.Row()
 }
 func Signal(s *State) element {
  var owner sdk.Reader[*State] = sdk.NewSignal[*State](s)
  memo:=sdk.NewMemo(owner.Get)
  st:=memo.Peek()
  if st==nil{return sdk.Element{}}
  return sdk.Row()
 }
 func Dynamic(s *State) sdk.Element {
  owner:=sdk.NewSignal(s)
  return sdk.Row().Children(func(){
   sdk.DynamicOn(owner.Get,func(st *State){if st==nil{panic("late guard")}})
  })
 }
 func BadReaderBox(s *State) sdk.Element {
  owner:=sdk.NewSignal(s)
  if owner.Get()==nil{return sdk.Box()}
  return sdk.Row()
 }
 func BadSignalBinding(s *State) sdk.Element {
  return sdk.Box().Hidden(func()bool{
   st:=s
   if st==nil{st=sdk.NewSignal(new(State)).Get()}
   return st==nil
  })
 }
 func StateValue(s *State, o Options) sdk.Element {
  read:=readers.Value(s, o.StateFunc)
  if st:=read();st==nil{return sdk.Element{}}
  return sdk.Row()
 }
 func Overridden(s *State) sdk.Element {
  read:=readers.Value(s, func()*State{return &retained})
  if read()==nil{return sdk.Element{}}
  return sdk.Row()
 }
 func ReaderOnly(s *State) sdk.Element {
  read:=readers.Value(s, nil)
  if read==nil{return sdk.Element{}}
  return sdk.Row()
 }
 func UnrelatedReader(s *State) sdk.Element {
  read:=func()*State{return &retained}
  st:=read()
  if st==nil{return sdk.Box()}
  return sdk.Row()
 }
 func Bound(s *State, o Options) sdk.Element {
  if s==nil && o.StateFunc==nil {panic("state is required")}
  return sdk.Box()
 }
 func Unrelated(s *State, o Options) sdk.Element {
  if s==nil && o.LabelFunc==nil {panic("state is required")}
  return sdk.Box()
 }
 func Late(s *State) sdk.Element{
  _ = *s
  if s==nil{panic("too late")}
  return sdk.Box()
 }
 func Blank(_ *State) sdk.Element{
  var other struct{ref *State}
  if other.ref==nil {return sdk.Element{}}
  return sdk.Element{}
 }
 func Unnamed(*State) sdk.Element{return sdk.Element{}}
 func BadImplicit(state *State) sdk.Element{return sdk.Element{}}
 func Delegates(s *State) sdk.Element{return required(s)}
 func required(s *State) sdk.Element{
  if s==nil {panic("state is required")}
  return sdk.Element{}
 }
 func DelegatesToNilBranch(s *State) sdk.Element{return gap(s)}
 func gap(s *State) sdk.Element{
  if s == nil {return sdk.Box()}
  return sdk.Element{}
 }
 func Reactive(s *State) sdk.Reader[sdk.Element]{
  if s==nil{panic("required")}
  return sdk.NewSignal(sdk.Row())
 }
 func Input(s *State) *sdk.TextInputElement{
  if s==nil{return nil}
  return sdk.TextInput(sdk.NewSignal(""))
 }
 func Data(s *State) sdk.Reader[bool]{return sdk.NewSignal(s!=nil)}
 type OtherElement struct{}
 func Other(s *State) OtherElement{return OtherElement{}}
 func SDKState(scroll *sdk.ScrollState) sdk.Element{return sdk.Element{}}
 func NoState(s *localContext) sdk.Element{return sdk.Element{}}
 func fixture(){}
 func Fixture(label string) sdk.Element{return FixtureFunc(func()string{return label})}
 func FixtureFunc(read func()string) sdk.Element{return sdk.Text(read)}
 func FixtureActionFunc(read func()string) sdk.Element{return sdk.Text(read)}
 func NewFixture(){}
 func FixtureStatus(){}
 func MultifacetedFixture(){}
 const FixtureLimit=1
 `, func(t *testing.T, f productionFile) {
		var contexts, sizes []string
		for _, field := range publicAPIFields(f) {
			if callbackContext(f, field) {
				contexts = append(contexts, field.key)
			}
			if buttonSizeField(f, field) {
				sizes = append(sizes, field.key)
			}
		}
		slices.Sort(contexts)
		if !slices.Equal(contexts, []string{"fixture.(*Public[T]).Render.cb", "fixture.Options.Capture", "fixture.WithCallback.cb"}) {
			t.Errorf("Context callbacks = %v", contexts)
		}
		if !slices.Equal(sizes, []string{"fixture.Options.Legacy"}) {
			t.Errorf("button size fields = %v", sizes)
		}
		if set := shadowSetFields(f); !slices.Equal(set, []string{"Options.AnchorSet"}) {
			t.Errorf("presence flags = %v", set)
		}
		checkGateBudget(t, structCallbackNames(f), map[string]bool{
			"Action": true, "Onvisible": true, "Body": true, "CanMove": true, "Capture": true, "Accept": true,
			"ActionFunc": true, "ClickFunc": true, "SaveFunc": true, "Make": true, "MakeInput": true,
		})
		checkGateBudget(t, stutteringIdentifiers(f), map[string]bool{"fixture.FixtureActionFunc": true, "fixture.FixtureStatus": true, "fixture.FixtureLimit": true, "fixture.NewFixture": true})
		got := map[string][4]int{}
		for _, c := range rendererStateContracts(f, indexStatePackage([]productionFile{f})) {
			flags := [4]int{c.allocations, 0, 0, c.boxes}
			if c.guarded {
				flags[1] = 1
			}
			if c.panics {
				flags[2] = 1
			}
			got[c.key] = flags
			if c.guarded && !c.observesNil {
				t.Errorf("%s lost its nil check", c.key)
			}
			if (c.key == "fixture.UnrelatedReader" || c.key == "fixture.ReaderOnly" || c.key == "fixture.Overridden") && c.observesNil {
				t.Errorf("%s satisfied the nil contract without checking the state", c.key)
			}
		}
		checkGateBudget(t, got, map[string][4]int{
			"fixture.Required": {0, 1, 1, 0}, "fixture.Optional": {0, 1, 0, 0}, "fixture.BadLiteral": {1, 1, 0, 0}, "fixture.BadNew": {1, 1, 0, 0},
			"fixture.BadAddress": {1, 1, 0, 0}, "fixture.BadConstructor": {1, 1, 0, 0}, "fixture.BadPrivateConstructor": {1, 1, 0, 0}, "fixture.Local": {0, 1, 0, 0},
			"fixture.(*Public[T]).Render": {0, 0, 0, 0}, "fixture.Mounted": {0, 1, 0, 0}, "fixture.MountedSession": {0, 1, 0, 0}, "fixture.NotMounted": {1, 1, 0, 0}, "fixture.BadBinding": {1, 1, 0, 0},
			"fixture.Forwarded": {0, 1, 0, 0}, "fixture.OtherField": {1, 1, 0, 0}, "fixture.UnusedClosure": {1, 1, 0, 0},
			"fixture.BoundAccess": {0, 1, 0, 0}, "fixture.DragValue": {0, 1, 0, 0}, "fixture.MenuBuilder": {0, 1, 0, 0},
			"fixture.NestedForm": {0, 1, 0, 0}, "fixture.NestedRich": {0, 1, 0, 0}, "fixture.JustBuilt": {1, 1, 0, 0},
			"fixture.DeadAlias": {1, 1, 0, 0}, "fixture.ReplacedAlias": {1, 1, 0, 0}, "fixture.ParallelAlias": {0, 1, 0, 0}, "fixture.Immediate": {0, 1, 0, 0},
			"fixture.ChildrenOnly": {1, 1, 0, 0}, "fixture.StaticChild": {1, 1, 0, 0},
			"fixture.Bound": {0, 1, 1, 0}, "fixture.Unrelated": {0, 1, 0, 0}, "fixture.Late": {0, 1, 0, 0}, "fixture.ReadState": {0, 1, 0, 0},
			"fixture.Signal": {0, 1, 0, 0}, "fixture.Dynamic": {0, 1, 0, 0}, "fixture.BadReaderBox": {0, 1, 0, 1},
			"fixture.StateValue": {0, 1, 0, 0}, "fixture.ReaderOnly": {0, 0, 0, 0}, "fixture.Overridden": {0, 0, 0, 0},
			"fixture.BadSignalBinding": {1, 1, 0, 0}, "fixture.UnrelatedReader": {0, 0, 0, 0},
			"fixture.Reactive": {0, 1, 1, 0}, "fixture.Input": {0, 1, 0, 0},
			"fixture.Blank": {0, 0, 0, 0}, "fixture.Unnamed": {0, 0, 0, 0},
			"fixture.BadImplicit": {0, 0, 0, 0}, "fixture.Delegates": {0, 1, 1, 0}, "fixture.DelegatesToNilBranch": {0, 1, 0, 1},
		})
	})
}

func TestPlacementVocabularyFixtures(t *testing.T) {
	fixtureTracks(t, `type Placement int
 const (
  PlacementAuto Placement = iota
  PlacementAbove
 )
 type BadgePlacement int
 const (
  BadgePlacementLeft BadgePlacement = iota
  BadgePlacementRight
 )
 type LayoutPlacement int
 const LayoutPlacementBegin LayoutPlacement = 0
 type CornerPlacement int
 const TopEnd CornerPlacement = 0
 `, func(t *testing.T, f productionFile) {
		layouts := map[string]bool{"fixture.LayoutPlacement": true}
		defaults := map[string]string{"fixture.CornerPlacement": "TopEnd"}
		problems, got, directional := placementProblems([]productionFile{f}, layouts, defaults)
		checkGateBudget(t, directional, defaults)
		checkGateBudget(t, got, layouts)
		if !slices.Equal(problems, []string{"fixture.BadgePlacementLeft must end in Auto"}) {
			t.Errorf("placement diagnostics = %v", problems)
		}
	})
}

func TestCrossFilePlacementFixtures(t *testing.T) {
	files := packageFixture(t,
		"type Placement int",
		`const (
    PlacementAuto Placement = iota
    placementAbove
    PlacementBad = PlacementAuto
    PlacementAboveAlias = placementAbove
  )`,
		"const PlacementOtherBad = PlacementAuto",
	)
	for _, track := range []string{"typed", "syntax"} {
		t.Run(track, func(t *testing.T) {
			if track == "syntax" {
				for i := range files {
					files[i].info = nil
				}
			}
			problems, _, _ := placementProblems(files, nil, nil)
			if !slices.Equal(problems, []string{"fixture.PlacementBad must end in Auto", "fixture.PlacementOtherBad must end in Auto"}) {
				t.Errorf("placement diagnostics = %v", problems)
			}
			if track == "syntax" {
				c := files[1].file.Decls[0].(*ast.GenDecl).Specs[2].(*ast.ValueSpec)
				v := syntaxGateConstant(c.Values[0], nil, 2, 0)
				if v == nil || constant.Sign(v) != 0 {
					t.Errorf("referenced constant = %v, want 0", v)
				}
			}
		})
	}
}

func TestComponentMotionFixtures(t *testing.T) {
	fixtureTracks(t, `import . "github.com/mira-lake/mila-ui/ui/motion"
 type Options struct{ReduceMotion bool}
 type IgnoredOptions struct{ReduceMotion bool}
 func consume(o Options)bool{return o.ReduceMotion}
 func f(o Options,other IgnoredOptions){
  _=Reduced(false)
  _=Reduced(o.ReduceMotion)
  _=Reduced(true)
  other.ReduceMotion=true
  _=other
 }
 `, func(t *testing.T, f productionFile) {
		if got := motionDefaults(f); got != 1 {
			t.Errorf("hardcoded defaults = %d, want 1", got)
		}
		checkGateBudget(t, packageMotionOverrides([]productionFile{f}), map[string]bool{"Options": true, "IgnoredOptions": false})
	})
}

func TestCrossFileMotionOverridesFixtures(t *testing.T) {
	files := packageFixture(t,
		`type Style struct{ReduceMotion bool}
    type Options struct{Style Style}
    type Unused struct{ReduceMotion bool}`,
		"func f(o Options,u Unused)bool{u.ReduceMotion=true;return o.Style.ReduceMotion}",
	)
	want := map[string]bool{"Style": true, "Unused": false}
	t.Run("typed", func(t *testing.T) { checkGateBudget(t, packageMotionOverrides(files), want) })
	t.Run("mixed", func(t *testing.T) {
		variant := slices.Clone(files)
		variant[1].info = nil
		checkGateBudget(t, packageMotionOverrides(variant), want)
	})
	t.Run("syntax", func(t *testing.T) {
		variant := slices.Clone(files)
		for i := range variant {
			variant[i].info = nil
		}
		checkGateBudget(t, packageMotionOverrides(variant), want)
	})
}

func TestFrameOwnershipFixtures(t *testing.T) {
	fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"
 type other struct{}
 func(other) AnimationFrame(){}
 func(other) AnimationFrameRate(float32){}
 func f(p *sdk.Painter,x other){
  p.AnimationFrame()
  p.AnimationFrameRate(60)
  p.RepaintNext()
  alias:=p
  alias.AnimationFrame()
  (*sdk.Painter).RepaintAfter(p,1)
  (*sdk.Painter).AnimationFrameRate(p,60)
  x.AnimationFrame()
  x.AnimationFrameRate(60)
 }
 `, func(t *testing.T, f productionFile) {
		declarationNodes(f.file, func(name string, d ast.Decl) {
			frames, reduced := motionUses(d, f)
			if name == "f" {
				if frames != 6 || reduced != 0 {
					t.Errorf("frame and policy reads = %d and %d, want 6 and 0", frames, reduced)
				}
			} else if frames != 0 {
				t.Errorf("%s: custom declaration counted as frame ownership", name)
			}
		})
	})
}
