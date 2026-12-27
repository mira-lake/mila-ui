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
 s "github.com/egoist/mygo/style"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type other struct{}
 func(other) Radius(float32){}
 func check(e sdk.Element, c *sdk.Context, p *sdk.Painter, tok th.Tokens, n float32) {
 const bad=2+2
 e.Style(s.Radius(0,bad,n,0),s.Radius(999),s.Radius(th.RadiusPill),s.Radius(0,0,n,n))
 sdk.Box().Style(tok.PanelStyle()).Style(s.Radius(n))
 sdk.Box().Style(tok.FloatingStyle(),s.Radius(n))
 e.Style(tok.FloatingElevationStyle(),s.Radius(n));other{}.Radius(4)
 el:=sdk.Box().Style(tok.PanelStyle());el.Style(s.Radius(n))
 el=e.Style(tok.FloatingElevationStyle());el.Style(s.Radius(n))
 el=el.Style(tok.FloatingStyle());el.Style(s.Radius(n))
 _ = func(){el=e;el.Style(s.Radius(n))};el.Style(s.Radius(n))
 var view=sdk.Box().Style(tok.PanelStyle());view.Style(s.Radius(n))
 _=p.AnimationFrameRate;_=(*sdk.Painter).AnimationFrame; p.AnimationFrame()
 prefs:=c.Preferences();_=prefs.ReduceMotion
 }`)
	if got := len(radiusViolations(f)); got != 8 {
		t.Errorf("radius diagnostics %d", got)
	}
	raw := productionFile{file: f.file}
	if frames, reduced := motionUses(raw.file, raw); frames != 3 || reduced != 1 {
		t.Errorf("inactive motion diagnostics %d, %d", frames, reduced)
	}
	if got := len(radiusViolations(raw)); got != 8 {
		t.Errorf("inactive radius diagnostics %d", got)
	}
	frames, reduced := motionUses(f.file, f)
	if frames != 3 || reduced != 1 {
		t.Errorf("motion diagnostics %d, %d", frames, reduced)
	}
}

func TestRadiusStyleBindings(t *testing.T) {
	fixtureTracks(t, `import (
 . "github.com/egoist/mygo/style"
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type corners = Corners
 func f(tok *th.Tokens, e sdk.Element, n float32) {
 const bad = 1 << 2
 r := Radius[float32]
 alias := r
 _ = alias(bad)
 _ = Radius(bad-bad)
 _ = Radius(func() float32 { return bad })
 _ = Radius(func() float32 { return n })
 _ = Radius(th.RadiusPill, 0)
 _ = Round(0, bad)
 _ = corners{TopLeft: bad, BottomRight: n}
 fixed := float32(4)
 _ = Radius(fixed)
 panel := tok.PanelStyle
 attr := panel()
 _ = Of(attr, alias(n))
 e.Style(tok.FloatingStyle())
 e.Style(Radius(n))
 _ = Of(Dynamic(func() Attr { return tok.PanelStyle() }), Radius(0))
 }`, func(t *testing.T, f productionFile) {
		if bad := radiusViolations(f); len(bad) != 9 {
			t.Errorf("radius diagnostics = %v, want 9", bad)
		}
	})
}

func TestAppearanceContractFixtures(t *testing.T) {
	f := appearanceFixture(t, `import (
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 s "github.com/egoist/mygo/style"
 )
 type App=th.Appearance
 type Options struct{ Appearance *App; BorderTint s.Color; IconTint th.Tint; Saturation uint8; Monochrome bool }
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

func TestAppearanceSnapshotSources(t *testing.T) {
	fixtureTracks(t, `import (
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 var lookup = th.TokensPtrFor
 func draw(c *sdk.Context,p *sdk.Painter) {
  _ = th.TokensPtrFor(p.Theme())
  _ = th.TokensFor(p.Theme())
  _ = th.TokensPtrFor(sdk.Untrack(p.Theme))
  _ = th.TokensOf().Peek()
  _ = th.TokensFor(c.Theme())
  native := c.Theme()
  other := native
  _ = lookup(other)
  _ = lookup(sdk.Untrack(c.Theme))
  _ = lookup(sdk.Untrack(func() *sdk.Theme {return c.Theme()}))
  _ = th.TokensPtrFor(nil)
  func(){_ = th.TokensFor}()
 }
 func mount() {
  _ = th.TokensPtrFor(sdk.Current().Theme())
  ctx := sdk.Current()
  get := ctx.Theme
  _ = lookup(get())
 }
 func pure(t *sdk.Theme) { _ = th.TokensFor(t); _ = th.TokensPtrFor(t) }
 `, func(t *testing.T, f productionFile) {
		check := scopedSnapshots(f)
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			want := map[string]int{"draw": 6, "mount": 2}[symbol]
			if got := check(d); len(got) != want {
				t.Errorf("%s: scoped lookups = %v, want %d", symbol, got, want)
			}
		})
	})
}

func TestAppearanceReactiveFields(t *testing.T) {
	fixtureTracks(t, `import (
 s "github.com/egoist/mygo/style"
 session "github.com/mira-lake/mila-ui/x/session"
 )
 type ink = s.Color
 type Options struct {
   BorderTint ink
   SaturationFunc func() session.DotSaturation
   InvalidSaturationFunc func() byte
   BadTint float32
 }
 `, func(t *testing.T, f productionFile) {
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if got := appearanceAPI(f, d); symbol == "Options" && (len(got) != 2 || got[0] != "InvalidSaturationFunc" || got[1] != "BadTint") {
				t.Errorf("unexpected tint diagnostics: %v", got)
			}
		})
	})
}

func TestAppearancePresetFixtures(t *testing.T) {
	fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 type tokens = th.Tokens
 type local struct { Preset string }
 func check(tok *tokens, value local) {
  const paper = "paper-" + "ink"
  _ = tok.Preset == paper
  _ = th.PresetMoon != tok.Preset
  alias := tok.Preset
  again := alias
  name := string(again)
  _ = name == paper
  switch again { case th.PresetMistSlate: }
  reader := th.TokensOf()
  key := string(reader.Get().Preset)
  _ = key == paper
  _ = string(th.TokensOf().Peek().Preset) == paper
  read := th.TokensPtrFor
  snapshot := read(nil)
  _ = snapshot.Preset != th.PresetMoon
  _ = value.Preset == paper
  _ = th.DefaultAccent(tok.Mode, tok.Preset, tok.HighContrast)
 }`, func(t *testing.T, f productionFile) {
		if got := presetBranches(f); len(got) != 7 {
			t.Errorf("preset branches = %v, want 7", got)
		}
	})

	fixtureTracks(t, `import . "github.com/mira-lake/mila-ui/ui/theme"
 func read() {
  const dark = "bl" + "ack"
  lookup := TokensPtrFor
  snap := lookup(nil)
  _ = snap.Mode == dark
  _ = TokensOf().Get().Mode == dark
  reader := TokensOf()
  mode := string(reader.Peek().Mode)
  again := mode
  switch again { case dark: }
  _ = TokensPtrFor(nil).Mode == dark
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 4 {
			t.Errorf("snapshot black mode references = %d, want 4", got)
		}
	})
}

func TestPalettePurityFixtures(t *testing.T) {
	for _, tc := range []struct {
		src string
		ok  bool
	}{
		{`import u "github.com/egoist/mygo/style";const v=1;var color=u.RGB(v,2,3)`, true},
		{`import . "github.com/egoist/mygo/style";var inks=[]Color{Hex("#333"),RGBA(1,2,3,.5),Transparent}`, true},
		{`import s "github.com/egoist/mygo/style";var ctor=s.RGB`, false},
		{`import s "github.com/egoist/mygo/style";var ink=s.Color{A:255}`, false},
		{`import s "github.com/egoist/mygo/style";var v byte;var ink=s.RGB(v,1,2)`, false},
		{`import s "github.com/egoist/mygo/style";var ink=s.Palette.Text.Alpha(.5)`, false},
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
	f := appearanceFixture(t, `import sdk "github.com/egoist/mygo/style"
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

	// Excluding Light and Dark via switch default or != / !(== || ==) is equivalent to branching on Black.
	fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
 func exclusionBypass(tok th.Tokens) bool {
  switch tok.Mode {
  case "", th.AppearanceLight, th.AppearanceDark:
   return false
  default:
   return true
  }
 }
 func neqBypass(tok th.Tokens) bool {
  return tok.Mode != th.AppearanceLight && tok.Mode != th.AppearanceDark
 }
 func notOrBypass(tok th.Tokens) bool {
  return !(tok.Mode == th.AppearanceLight || tok.Mode == th.AppearanceDark)
 }`, func(t *testing.T, f productionFile) {
		if got := rawBlackModeRefs(f, f.file); got != 3 {
			t.Errorf("light/dark exclusion bypass refs = %d, want 3", got)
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

func TestThemeGovernanceRatchetFixtures(t *testing.T) {
	t.Run(ruleNoComponentAccessibilityPrefs, func(t *testing.T) {
		fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"
type customPrefs struct { HighContrast bool; ReduceTransparency bool }
func check(c *sdk.Context, p *sdk.Painter, other customPrefs) {
	_ = c.Preferences().HighContrast
	_ = p.Preferences().ReduceTransparency
	prefs := c.Preferences()
	_ = prefs.HighContrast
	_ = prefs.ReduceMotion
	_ = prefs.Hover()
	_ = prefs.Pointer
	_ = other.HighContrast
	_ = other.ReduceTransparency
}`, func(t *testing.T, f productionFile) {
			if got := scanAccessibilityPrefReads(f, nil, "ui/sample/sample.go", "ui/sample"); len(got) != 4 {
				t.Errorf("ui/sample prefs reads = %d (%v), want 4", len(got), got)
			}
			if got := scanAccessibilityPrefReads(f, nil, "ui/motion/policy.go", "ui/motion"); len(got) != 3 {
				t.Errorf("ui/motion prefs reads = %d (%v), want 3 (ReduceMotion allowed)", len(got), got)
			}
			if got := scanAccessibilityPrefReads(f, nil, "ui/theme/scope.go", "ui/theme"); len(got) != 0 {
				t.Errorf("ui/theme prefs reads = %d (%v), want 0", len(got), got)
			}
		})
	})

	t.Run(ruleComponentAppearanceBranch, func(t *testing.T) {
		fixtureTracks(t, `import th "github.com/mira-lake/mila-ui/ui/theme"
func check(tok *th.Tokens, opts th.AppearanceOptions, mode th.AppearanceMode) {
	_ = tok.Traits.StrokeElevation
	_ = tok.HighContrast
	_ = th.TraitsFor(tok.Mode, false)
	if tok.Mode == th.AppearanceDark {
	}
	if opts.Mode != th.AppearanceLight {
	}
	if mode == th.AppearanceDark {
	}
	if mode == "dark" {
	}
	aliased := tok.Mode
	if aliased != "light" {
	}
	switch tok.Mode {
	case th.AppearanceBlack:
	}
	// Pure option construction (not branching) and non-Tokens HighContrast are allowed.
	_ = th.AppearanceOptions{Mode: th.AppearanceLight, HighContrast: opts.HighContrast}
	_ = tok.Surface.Canvas
}`, func(t *testing.T, f productionFile) {
			if got := scanAppearanceBranches(f, nil, "ui/sample/sample.go"); len(got) != 9 {
				t.Errorf("appearance branches = %d (%v), want 9", len(got), got)
			}
			if got := scanAppearanceBranches(f, nil, "ui/theme/recipes.go"); len(got) != 0 {
				t.Errorf("ui/theme should be exempt, got %v", got)
			}
			if got := scanAppearanceBranches(f, nil, "ui/colorpicker/spectrum_data.go"); len(got) != 0 {
				t.Errorf("exemptPaletteDataFiles should be exempt, got %v", got)
			}
		})
	})

	t.Run(ruleComponentStaticColorMix, func(t *testing.T) {
		fixtureTracks(t, `import (
	s "github.com/egoist/mygo/style"
	th "github.com/mira-lake/mila-ui/ui/theme"
)
const fixedWeight = 0.25
func check(a, b s.Color, progress float32, dynAlpha uint8, dark bool) {
	// Static-weight mixes and translucent WithAlpha8 must be flagged.
	_ = a.Mix(b, 0.35)
	_ = a.MixOklab(b, fixedWeight)
	mixFn := a.Mix
	_ = mixFn(b, 0.5)
	staticVar := float32(0.2)
	if dark {
		staticVar = 0.4
	}
	_ = a.Mix(b, staticVar)
	_ = th.WithAlpha8(a, 64)

	// Dynamic interpolation and opaque/clear WithAlpha8 endpoints must pass.
	_ = a.Mix(b, progress)
	_ = a.MixOklab(b, progress*0.5)
	_ = th.WithAlpha8(a, dynAlpha)
	_ = th.WithAlpha8(a, 255)
	_ = th.WithAlpha8(a, 0)
}`, func(t *testing.T, f productionFile) {
			if got := scanStaticColorMixes(f, nil, "ui/sample/sample.go"); len(got) != 5 {
				t.Errorf("static color mixes = %d (%v), want 5", len(got), got)
			}
			if got := scanStaticColorMixes(f, nil, "ui/theme/colors.go"); len(got) != 0 {
				t.Errorf("ui/theme should be exempt, got %v", got)
			}
		})
	})
}
