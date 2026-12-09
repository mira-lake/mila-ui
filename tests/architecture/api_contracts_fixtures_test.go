package architecture_test

import (
	"go/ast"
	"go/constant"
	"slices"
	"testing"
)

func TestPublicAPIContractFixtures(t *testing.T) {
	fixtureTracks(t, `import (
 sdk "github.com/egoist/mygo/ui"
 b "github.com/mira-lake/mila-ui/ui/button"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type State struct{}
 type localContext struct{}
 type aliasState = State
 type callback func(*sdk.Context)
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
 func Local(c *sdk.Context, s *State) sdk.Element {
  if s==nil{s=sdk.Local(sdk.Box(c),"fixture",func()State{return State{}})}
  if s==nil{s=&retained}
  return sdk.Element{}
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
 func DelegatesToNilBranch(c *sdk.Context,s *State) sdk.Element{return gap(c,s)}
 func gap(c *sdk.Context,s *State) sdk.Element{
  if s == nil {return sdk.Box(c)}
  return sdk.Element{}
 }
 func SDKState(scroll *sdk.ScrollState) sdk.Element{return sdk.Element{}}
 func NoState(s *localContext) sdk.Element{return sdk.Element{}}
 func fixture(){}
 func Fixture(){}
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
		if !slices.Equal(contexts, []string{"fixture.Options.Capture", "fixture.WithCallback.cb"}) {
			t.Errorf("Context callbacks = %v", contexts)
		}
		if !slices.Equal(sizes, []string{"fixture.Options.Legacy"}) {
			t.Errorf("button size fields = %v", sizes)
		}
		if set := shadowSetFields(f); !slices.Equal(set, []string{"Options.AnchorSet"}) {
			t.Errorf("presence flags = %v", set)
		}
		checkGateBudget(t, structCallbackNames(f), map[string]bool{"Action": true, "Onvisible": true, "Body": true, "CanMove": true, "Capture": true, "Accept": true})
		checkGateBudget(t, stutteringIdentifiers(f), map[string]bool{"fixture.FixtureStatus": true, "fixture.FixtureLimit": true, "fixture.NewFixture": true})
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
		}
		checkGateBudget(t, got, map[string][4]int{
			"fixture.Required": {0, 1, 1, 0}, "fixture.Optional": {0, 1, 0, 0}, "fixture.BadLiteral": {1, 1, 0, 0}, "fixture.BadNew": {1, 1, 0, 0},
			"fixture.BadAddress": {1, 1, 0, 0}, "fixture.BadConstructor": {1, 1, 0, 0}, "fixture.BadPrivateConstructor": {1, 1, 0, 0}, "fixture.Local": {0, 1, 0, 0},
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
	fixtureTracks(t, `import (
 sdk "github.com/egoist/mygo/ui"
 . "github.com/mira-lake/mila-ui/ui/motion"
 )
 type Options struct{ReduceMotion bool}
 type IgnoredOptions struct{ReduceMotion bool}
 func consume(o Options)bool{return o.ReduceMotion}
 func f(c *sdk.Context,o Options,other IgnoredOptions){
  _=Reduced(c,false)
  _=Reduced(c,o.ReduceMotion)
  _=Reduced(c,true)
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
 func f(p *sdk.Painter,c *sdk.Context,x other){
  p.AnimationFrame()
  p.AnimationFrameRate(60)
  c.AnimationFrame()
  alias:=c
  alias.AnimationFrame()
  (*sdk.Context).AnimationFrame(c)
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
