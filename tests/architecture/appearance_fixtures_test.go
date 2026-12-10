package architecture_test

import (
	"go/ast"
	"testing"
)

func appearanceFixture(t *testing.T, src string) productionFile {
	t.Helper()
	return packageFixture(t, src)[0]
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
	if frames, reduced := motionUses(raw.file, raw); frames != 3 || reduced != 1 {
		t.Errorf("inactive motion diagnostics %d, %d", frames, reduced)
	}
	if got := len(radiusViolations(raw)); got != 9 {
		t.Errorf("inactive radius diagnostics %d", got)
	}
	frames, reduced := motionUses(f.file, f)
	if frames != 3 || reduced != 1 {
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

func TestNoRawBlackModeBranchingFixtures(t *testing.T) {
	// Positive cases shared by both typed and syntax-only (inactive build-tag) tracks.
	fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 type modeAlias = th.AppearanceMode
 type localStruct struct{ AppearanceBlack int }
 func sample(tok th.Tokens, id string) {
  _ = tok.Mode == th.AppearanceBlack
  switch tok.Mode {
  case th.AppearanceBlack:
  case th.AppearanceDark, th.AppearanceLight:
  }
  _ = map[th.AppearanceMode]int{th.AppearanceBlack: 1}
  _ = th.AppearanceOptions{Mode: (th.AppearanceBlack)}
  _ = th.AppearanceMode("black")
  _ = modeAlias("bla" + "ck")
  _ = th.AppearanceMode(id)
  _ = localStruct{AppearanceBlack: 1}
  _ = tok.Traits.FlatRestingSurfaces
  _, _ = tok.CheckFill()
  _ = tok.ControlInsetBorder()
  _, _ = tok.PaintedFocusColors(false)
  _ = "black"
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 6 {
			t.Errorf("raw black mode refs = %d, want 6", got)
		}
	})

	// Dot-import positive and shadowing negative cases across both tracks.
	fixtureTracks(t, `import . "github.com/mira-lake/mila-ui/ui/theme"
 type holder struct{ AppearanceBlack int }
 func dotSample(tok Tokens) {
  _ = tok.Mode == AppearanceBlack
  _ = map[AppearanceMode]int{AppearanceBlack: 1}
  _ = holder{AppearanceBlack: 2}
  _ = tok.Mode == AppearanceLight
 }
 func shadowed(AppearanceBlack string) {
  _ = AppearanceBlack
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 2 {
			t.Errorf("dot-import raw black mode refs = %d, want 2", got)
		}
	})

	// Typed-only string-literal bypasses targeting theme.AppearanceMode.
	typedBypass := appearanceFixture(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 func bypass(tok th.Tokens) {
  const raw = "black"
  _ = tok.Mode == "black"
  _ = tok.Mode == raw
  switch tok.Mode {
  case "black":
  }
  _ = th.AppearanceOptions{Mode: "black"}
  _ = string(tok.Mode) == "black"
  _ = string(tok.Mode) == string(th.AppearanceBlack)
  switch string(tok.Mode) {
  case "black":
  }
  switch string(tok.Mode) {
  case string(th.AppearanceBlack):
  }
  const plain = "black"
  _ = plain == "black"
 }`)
	if got := rawBlackModeRefs(typedBypass, typedBypass.file); got != 8 {
		t.Errorf("typed bypass refs = %d, want 8", got)
	}

	// Both typed and syntax tracks must detect direct mode string comparisons,
	// switch cases, local string(tok.Mode) variables, and dot-imported named maps.
	fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 func f(tok th.Tokens, plain string) {
  _ = tok.Mode == "black"
  switch tok.Mode {
  case "black":
  }
  s := string(tok.Mode)
  _ = s == "black"
  switch s {
  case "black":
  }
  _ = plain == "black"
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 4 {
			t.Errorf("mode string comparison bypass refs = %d, want 4", got)
		}
	})

	fixtureTracks(t, `import . "github.com/mira-lake/mila-ui/ui/theme"
 type weights map[AppearanceMode]int
 type shadow struct{ AppearanceBlack int }
 func f() {
  _ = weights{AppearanceBlack: 1}
  _ = shadow{AppearanceBlack: 2}
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 1 {
			t.Errorf("dot-imported named map vs struct field refs = %d, want 1", got)
		}
	})

	// Clean component using only traits, recipes, and non-black modes has zero refs.
	fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 func clean(tok th.Tokens, name string) {
  if tok.Mode == th.AppearanceLight || tok.Mode == th.AppearanceDark {
   _ = tok.RestingSurface(tok.Surface.Base)
   _, _ = tok.CheckFill()
   _ = tok.ControlInsetBorder()
   _, _ = tok.PaintedFocusColors(true)
  }
  if name == "black" {
   _ = tok.Traits.StrokeElevation
  }
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 0 {
			t.Errorf("clean component refs = %d, want 0", got)
		}
	})

	// Scope exclusion (ui/theme/*) and ratchet monotonicity (over-budget, under-budget, unexpected, stale).
	blackFile := appearanceFixture(t, `import "github.com/mira-lake/mila-ui/ui/theme"
 func f(tok theme.Tokens) bool { return tok.Mode == theme.AppearanceBlack }`)
	files := map[string]productionFile{
		"ui/theme/internal.go":        blackFile,
		"ui/allowed/mode.go":          blackFile,
		"internal/uishared/x/leak.go": blackFile,
	}
	got := rawBlackModeCounts(files)
	if _, leaked := got["ui/theme/internal.go"]; leaked {
		t.Fatal("ui/theme/* must be excluded from rawBlackModeCounts")
	}
	if got["ui/allowed/mode.go"] != 1 || got["internal/uishared/x/leak.go"] != 1 {
		t.Fatalf("unexpected rawBlackModeCounts: %v", got)
	}
	checkSymbolFixtures(t,
		map[string]int{"ui/allowed/mode.go": 1, "internal/uishared/x/leak.go": 1},
		"ui/allowed/mode.go",
		2,
		func(allowed map[string]int) []string { return symbolDifferences(got, allowed) },
	)
}
