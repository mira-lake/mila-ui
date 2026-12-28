package architecture_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

func TestThemeReadPermissions(t *testing.T) {
	const file = "ui/sample/identity.go"
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
 type a struct{}
 type b struct{}
 func paint(bool){}
 func another(){}
 func (*a) flags(tok *theme.Tokens) int {
  n:=0
  apply:=func(){
   if tok.HighContrast { another();n++ }
  }
  apply()
  return n
 }`
	scan := func(src string) (productionFile, []themeRead) {
		f := appearanceFixture(t, src)
		return f, scanAppearanceBranches(f, nil, file)
	}
	f, hits := scan(src)
	if len(hits) != 1 {
		t.Fatal(hits)
	}
	key := hits[0].key
	allow := func() readRegistry { return readRegistry{identity: readCounts([]readKey{key})} }
	reg := allow()
	if !reg.consume(f, hits[0]) || reg.consume(f, hits[0]) || len(reg.stale()) != 0 {
		t.Fatal("permission must match exactly once")
	}
	overlap := allow()
	overlap.drawing = readCounts([]readKey{key.statement()})
	if overlap.consume(f, hits[0]) {
		t.Fatal("identity and drawing permissions must be disjoint")
	}
	if len(allow().stale()) != 1 {
		t.Fatal("missing stale permission")
	}
	inactive := newProductionFile(f.file, nil)
	raw := scanAppearanceBranches(inactive, nil, file)
	if len(raw) != 1 || (readRegistry{identity: readCounts([]readKey{raw[0].key})}).consume(inactive, raw[0]) {
		t.Fatal("untyped permission")
	}
	for _, tc := range []struct {
		before, after string
		accepted      bool
	}{
		{"n:=0", "// note\n n := 0", true},
		{"*a", "*b", false},
		{"flags(", "changed(", false},
		// Shadowing a function used by the branch changes its binding.
		{"apply:=", "another:=func(){};another();apply:=", false},
		{"apply:=", "other:=func(){};other();apply:=", true},
		{"if tok.HighContrast { another();n++ }", "inner:=func(){if tok.HighContrast { another();n++ }};inner()", false},
		{"n:=0", "n:=0;println(17)", true},
		{"n:=0", "n:=0;const width=176", true},
		{"n++", "n++;paint(true)", false},
		{"apply()", "apply();paint(n>0)", false},
		{"apply()", "apply();next:=n;paint(next>0)", false},
		{"apply()", "apply();_=&n", false},
		{"return n", "return n };func extra(tok *theme.Tokens) int{if tok.HighContrast{return 1};return 0", false},
		{"if tok.HighContrast", "hc:=tok.HighContrast;paint(hc);if hc", false},
		{"n++ }", "n++ };if tok.HighContrast { n++ }", false},
	} {
		other, reads := scan(strings.Replace(src, tc.before, tc.after, 1))
		if len(reads) == 0 {
			t.Fatalf("no read after %q", tc.after)
		}
		reg := allow()
		accepted := true
		for _, r := range reads {
			if !reg.consume(other, r) {
				accepted = false
			}
		}
		if (accepted && len(reg.stale()) == 0) != tc.accepted {
			t.Errorf("wrong permission after %q: %v", tc.after, reads)
		}
	}
	for _, renamed := range []string{
		strings.ReplaceAll(src, "tok", "snapshot"),
		strings.NewReplacer("n:=", "count:=", "n++", "count++", "return n", "return count").Replace(src),
	} {
		other, reads := scan(renamed)
		if len(reads) != 1 || !allow().consume(other, reads[0]) {
			t.Errorf("local rename broke permission: %v", reads)
		}
	}
	for _, tables := range []readRegistry{
		{identity: readCounts([]readKey{key}), recipe: readCounts([]readKey{key.statement()})},
		{drawing: readCounts([]readKey{key.statement()}), recipe: readCounts([]readKey{key.statement()})},
	} {
		if tables.disjoint() || tables.consume(f, hits[0]) {
			t.Error("overlapping recipe permission")
		}
	}
}

func TestThemeReadCoincidentUses(t *testing.T) {
	const file = "ui/sample/sample.go"
	f := appearanceFixture(t, `import "github.com/mira-lake/mila-ui/ui/theme"
 func lock(m theme.AppearanceMode)string{
 if theme.TraitsFor(m,false).OpaqueFloating{return "locked"}
 return ""
 }`)
	hits := scanAppearanceBranches(f, nil, file)
	if len(hits) != 2 || hits[0].node.Pos() != hits[1].node.Pos() || hits[0].key == hits[1].key {
		t.Fatal(hits)
	}
	reg := readRegistry{identity: readCounts([]readKey{hits[0].key, hits[0].key})}
	if !reg.consume(f, hits[0]) || reg.consume(f, hits[1]) || !reg.consume(f, hits[0]) || reg.consume(f, hits[0]) {
		t.Fatal("incorrect multiset")
	}
}

func TestRecipeAndDrawingPermissions(t *testing.T) {
	const src = `import (
 s "github.com/egoist/mygo/style"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 const fade=.4
 func Pane() s.Attr{return s.Attr{}}
 func Ink(tok *theme.Tokens) s.Color{
 return tok.Text.Primary.Mix(tok.Surface.Base,fade)
 }`
	one := func(source, file string) (productionFile, themeRead) {
		f := appearanceFixture(t, source)
		hits := scanStaticColorMixes(f, nil, file)
		if len(hits) != 1 {
			t.Fatal(hits)
		}
		return f, hits[0]
	}
	for _, file := range []string{recipePackage + "/ink.go", "ui/sample/ink.go"} {
		f, r := one(src, file)
		if len(invalidRecipeExports(f)) != 0 {
			t.Fatal("color recipe rejected")
		}
		allow := func() readRegistry {
			counts := readCounts([]readKey{r.key})
			if strings.HasPrefix(file, recipePackage+"/") {
				return readRegistry{recipe: counts}
			}
			return readRegistry{drawing: counts}
		}
		if !allow().consume(f, r) {
			t.Fatalf("approved recipe rejected %v", r)
		}
		for _, change := range [][2]string{{"Ink(", "Other("}, {".4", ".5"}, {"fade)", ".2)"}} {
			other, read := one(strings.Replace(src, change[0], change[1], 1), file)
			if allow().consume(other, read) {
				t.Fatalf("approved changed recipe %v", read)
			}
		}
	}
	raw, r := one(`import s "github.com/egoist/mygo/style"
 func shade(c s.Color)s.Color{return c.Mix(c,.4)}
 var ink=shade(s.RGB(1,2,3))`, "ui/sample/ink.go")
	if (readRegistry{drawing: readCounts([]readKey{r.key})}).consume(raw, r) {
		t.Fatal("allowed unverified color parameter")
	}
	leak := appearanceFixture(t, `import "github.com/mira-lake/mila-ui/ui/theme"
 type state = bool
 func Active(tok *theme.Tokens) state{return tok.HighContrast}
 type Info struct{Active bool}
 var Ready bool`)
	if len(invalidRecipeExports(leak)) != 3 {
		t.Fatal("appearance flag leaked")
	}
}

func TestRecipeDependencyDirection(t *testing.T) {
	if layer, ok := responsibilityLayer[recipePackage]; !ok || layer != 0 {
		t.Fatal("shared paint recipes must be a foundation package")
	}
	for _, dep := range []string{milaThemeImportPath, tokenStylePath, mygoUIImportPath} {
		if problem := libraryImportProblem(recipePackage, dep); problem != "" {
			t.Error(problem)
		}
	}
	if libraryImportProblem("ui/theme", modulePath+"/"+recipePackage) == "" || libraryImportProblem(recipePackage, modulePath+"/internal/uishared/paintutil") == "" {
		t.Fatal("shared recipes have a reverse dependency")
	}
	if libraryImportProblem(recipePackage, modulePath+"/internal/uikernel/unlistedcore") == "" {
		t.Fatal("undeclared kernel dependency allowed")
	}
	peers := maps.Clone(peerComposition)
	peers[recipePackage] = maps.Clone(peerComposition[recipePackage])
	peers[recipePackage]["internal/uikernel/unlistedcore"] = true
	peers[recipePackage]["internal/uikernel/kernelbase"] = true
	peers[recipePackage]["internal/uishared/paintutil"] = true
	if problem := libraryImportProblemWith(recipePackage, modulePath+"/internal/uikernel/unlistedcore", responsibilityLayer, peers); problem != "" {
		t.Errorf("declared kernel dependency rejected: %s", problem)
	}
	for _, rejected := range []string{
		modulePath + "/internal/uikernel/kernelbase",
		modulePath + "/internal/uishared/paintutil",
	} {
		if libraryImportProblemWith(recipePackage, rejected, responsibilityLayer, peers) == "" {
			t.Errorf("forbidden recipe dependency allowed: %s", rejected)
		}
	}
}

func TestThemeReadStatementScope(t *testing.T) {
	const header = `import (
 s "github.com/egoist/mygo/style"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 func Ink(tok, other *theme.Tokens) s.Color{
    const width=168
    return tok.Text.Primary.Mix(tok.Surface.Base,fade)
 }`
	for _, file := range []string{"ui/sample/ink.go", recipePackage + "/ink.go"} {
		read := func(src, decl string) readKey {
			f := appearanceFixture(t, src+"\n"+decl)
			hits := scanStaticColorMixes(f, nil, file)
			if len(hits) != 1 {
				t.Fatalf("got %v", hits)
			}
			return hits[0].key
		}
		for _, decl := range []string{"const fade=.4", "var fade float32=.4"} {
			key := read(header, decl)
			if read(header, strings.ReplaceAll(decl, ".4", ".5")) == key {
				t.Errorf("ignored %s initializer", decl)
			}
			if read(strings.ReplaceAll(header, "tok", "tokens"), decl) != key ||
				read(strings.ReplaceAll(header, "168", "176;println(width)"), decl) != key {
				t.Errorf("unrelated statement or local spelling changed %s", file)
			}
			if read(strings.ReplaceAll(header, "tok.Text", "other.Text"), decl) == key {
				t.Error("changed color source inherited permission")
			}
		}
	}
}

func identityFixtureKey(t *testing.T, src string) readKey {
	t.Helper()
	f := appearanceFixture(t, src)
	hits := scanAppearanceBranches(f, nil, "ui/sample/identity.go")
	if len(hits) != 1 {
		t.Fatal(hits)
	}
	return hits[0].key
}

func TestThemeIdentityUses(t *testing.T) {
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
 func paint(bool){}
 func use(tok *theme.Tokens) bool {
    hc:=tok.HighContrast
    opts:=theme.AppearanceOptions{HighContrast:hc}
    value:=opts.HighContrast
    return value
 }`

	direct := strings.Replace(src, "hc:=tok.HighContrast\n    opts:=theme.AppearanceOptions{HighContrast:hc}", "opts:=theme.AppearanceOptions{HighContrast:tok.HighContrast}", 1)
	for _, source := range []string{src, direct} {
		key := identityFixtureKey(t, source)
		for _, use := range []string{"paint(value)", "if value { paint(true) }", "go func(){paint(opts.HighContrast)}()", "_=&opts"} {
			if identityFixtureKey(t, strings.Replace(source, "return value", use+";return value", 1)) == key {
				t.Errorf("ignored use %s", use)
			}
		}
	}
}

func TestThemeMixPackageFunction(t *testing.T) {
	const src = `import (
 s "github.com/egoist/mygo/style"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 func Ink(tok *theme.Tokens, c s.Color) s.Color{
    return theme.WithAlpha8(tok.Text.Primary,64)
 }`
	for _, arg := range []string{"tok.Text.Primary", "c", "s.RGB(1,2,3)"} {
		f := appearanceFixture(t, strings.Replace(src, "tok.Text.Primary", arg, 1))
		hits := scanStaticColorMixes(f, nil, "ui/sample/ink.go")
		if len(hits) != 1 {
			t.Fatal(hits)
		}
		reg := readRegistry{drawing: readCounts([]readKey{hits[0].key})}
		if reg.consume(f, hits[0]) != (arg == "tok.Text.Primary") {
			t.Errorf("incorrect alpha source check for %s", arg)
		}
	}
}

func TestRecipeInputBoundary(t *testing.T) {
	const header = `import (
 s "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 type callback func(bool)
 func Ink(tok *theme.Tokens, native *ui.Theme, out %s) s.Color {
 %s
 return tok.Text.Primary
 }`
	for _, tc := range []struct {
		typ, body string
		valid     bool
	}{
		{"theme.AppearanceOptions", "_=native.Resolve(out.Accent)", true},
		{"*bool", "*out=tok.HighContrast", false},
		{"func(bool)", "out(tok.HighContrast)", false},
		{"callback", "out(tok.HighContrast)", false},
		{"[]bool", "out[0]=tok.HighContrast", false},
		{"map[int]bool", "out[0]=tok.HighContrast", false},
		{"any", "*out.(*bool)=tok.HighContrast", false},
		{"chan bool", "out<-tok.HighContrast", false},
		{"struct{flag *bool}", "*out.flag=tok.HighContrast", false},
		{"bool", "tok.HighContrast=out", false},
		{"bool", "dst:=native;dst.Dark=out", false},
	} {
		f := appearanceFixture(t, fmt.Sprintf(header, tc.typ, tc.body))
		if (len(invalidRecipeExports(f)) == 0) != tc.valid {
			t.Errorf("wrong input policy for %s %s", tc.typ, tc.body)
		}
	}
}

func TestThemeIdentitySinks(t *testing.T) {
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
 func settings(o theme.AppearanceOptions) theme.AppearanceOptions{return o}
 func paint(o theme.AppearanceOptions) theme.AppearanceOptions{return o}
 func use(tok *theme.Tokens) bool {
    opts:=settings(theme.AppearanceOptions{HighContrast:tok.HighContrast})
    return opts.HighContrast
 }`

	if identityFixtureKey(t, src) == identityFixtureKey(t, strings.Replace(src, "opts:=settings", "opts:=paint", 1)) {
		t.Error("paint sink inherited permission for a settings field")
	}
}

func TestThemeReadRepeatedExpressions(t *testing.T) {
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
    func same(tok *theme.Tokens) {
        _=tok.HighContrast
        _=tok.HighContrast
        _=tok.HighContrast==tok.HighContrast
    }`
	f := appearanceFixture(t, src)
	hits := scanAppearanceBranches(f, nil, "ui/sample/sample.go")
	if len(hits) != 4 || hits[0].key != hits[1].key || hits[2].key == hits[3].key {
		t.Fatal(hits)
	}
	reg := readRegistry{identity: readCounts([]readKey{hits[0].key})}
	if !reg.consume(f, hits[0]) || reg.consume(f, hits[1]) {
		t.Error("duplicate statement reused permission")
	}
}

func TestThemeReadImportsAndBindings(t *testing.T) {
	const src = `import (
        p "path"
        "github.com/mira-lake/mila-ui/ui/theme"
    )
    func clean(tok *theme.Tokens)string{
        if tok.HighContrast{return p.Clean("p")}
        return ""
    }`

	if identityFixtureKey(t, src) == identityFixtureKey(t, strings.Replace(src, `"path"`, `"path/filepath"`, 1)) {
		t.Fatal("import change ignored")
	}
	if identityFixtureKey(t, src) != identityFixtureKey(t, strings.NewReplacer("p \"path\"", "paths \"path\"", "p.Clean", "paths.Clean").Replace(src)) {
		t.Fatal("alias rename changed permission")
	}
}

func TestThemeIdentityCapturedValue(t *testing.T) {
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
    func paint(bool){}
    func use(tok *theme.Tokens) bool{
        hc:=tok.HighContrast
        saved:=func()bool{return hc}
        return saved()
    }`

	if identityFixtureKey(t, src) == identityFixtureKey(t, strings.Replace(src, "return saved()", "paint(saved());return saved()", 1)) {
		t.Error("captured value reached paint")
	}
	if identityFixtureKey(t, src) != identityFixtureKey(t, strings.Replace(src, "return hc", "println(7);return hc", 1)) {
		t.Error("unrelated statement in closure changed permission")
	}
}

func TestThemeReadAssignedWeight(t *testing.T) {
	const src = `import (
 s "github.com/egoist/mygo/style"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 var fade float32
 func init(){fade=.4}
 func Ink(tok *theme.Tokens)s.Color{
   return tok.Text.Primary.Mix(tok.Surface.Base,fade)
 }`
	read := func(src string) readKey {
		f := appearanceFixture(t, src)
		hits := scanStaticColorMixes(f, nil, recipePackage+"/ink.go")
		if len(hits) != 1 {
			t.Fatal(hits)
		}
		return hits[0].key
	}
	if read(src) == read(strings.Replace(src, ".4", ".5", 1)) {
		t.Error("ignored assigned package weight")
	}
}

func TestRecipeValueShapes(t *testing.T) {
	f := appearanceFixture(t, `import (
 s "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/theme"
 "github.com/mira-lake/mila-ui/internal/uikernel/menucore"
 )
 type Plan struct { Ink s.Color; Width float32; Draw bool; Style s.Attr }
 func Face(t *theme.Tokens, n *ui.Theme, c s.Color, v theme.ValueScaleSpec, tone theme.Tone, active bool, size int, x float32, a [2]s.Color, p menucore.ItemStylePalette) (Plan, s.Attr, menucore.ItemStylePalette, [2]s.Color, theme.Tone, theme.ValueScaleSpec) {
 return Plan{}, s.Attr{}, p, a, tone, v
 }
 func Outline() (s.Color,float32,bool) { return s.Color{},0,false }`)
	if bad := invalidRecipeExports(f); len(bad) != 0 {
		t.Errorf("rejected paint values: %v", bad)
	}
	for _, typ := range []string{"func()", "chan bool", "any", "map[int]int", "[]int", "*bool", "[2]*bool", "struct{P *bool}"} {
		f := appearanceFixture(t, fmt.Sprintf(`type Plan struct{ Bad %[1]s }
 func Leak() %[1]s {panic(0)}
 func Wrapped() Plan {panic(0)}`, typ))
		if bad := invalidRecipeExports(f); len(bad) != 3 {
			t.Errorf("unsafe result %s: %v", typ, bad)
		}
	}
}

func TestRecipeDecisionFlow(t *testing.T) {
	const src = `import (
 s "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 )
 type Plan struct { NativeRing bool; DrawPlain bool; Ink s.Color }
 func Ring() Plan{return Plan{}}
 func Outline()(s.Color,float32,bool){return s.Color{},0,true}
 func paint(e ui.Element,p *ui.Painter,r ui.Rect){
 %s
 }`
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{"c,w,draw:=Outline();if !draw{return};p.Border(r,c,w,0)", true},
		{"c,w,draw:=Outline();if draw{p.Border(r,c,w,0)}", true},
		{"e.FocusRing(Ring().NativeRing)", true},
		{"v:=Ring();e.FocusRing(v.NativeRing);p.Fill(r,v.Ink,0)", true},
		{"ui.Show(func()bool{return Ring().DrawPlain},func(){})", true},
		{"ui.Show(func()bool{plan:=Ring();return plan.DrawPlain},func(){})", true},
		{"ui.Show(func()bool{plan:=Ring();return !plan.DrawPlain},func(){})", true},
		{"e.Hidden(func()bool{plan:=Ring();return plan.DrawPlain})", true},
		{"e.Hidden(func()bool{return !Ring().DrawPlain})", true},
		{"c,w,draw:=Outline();if draw{c=s.Transparent};p.Border(r,c,w,0)", false},
		{"c,w,draw:=Outline();if !draw{return};c=s.Transparent;p.Border(r,c,w,0)", false},
		{"v:=Ring();if v.NativeRing{v.Ink=s.Transparent}", false},
		{"v:=Ring();other:=v;e.FocusRing(other.NativeRing)", false},
		{"f:=Outline;_,_,_=f()", false},
		{"_,_,draw:=Outline();_=&draw", false},
		{"_,_,draw:=Outline();if draw{e.FocusRing(false)}", false},
		{"ui.Show(func()bool{plan:=Ring();if plan.DrawPlain{return false};return true},func(){})", false},
		{"ui.Show(func()bool{return Ring().DrawPlain&&e.Valid()},func(){})", false},
		{"ui.Show(func()bool{saved:=Ring().DrawPlain;_=saved;return saved},func(){})", false},
		{"plan:=Ring();saved:=plan.DrawPlain;ui.Show(func()bool{return saved},func(){})", false},
		{"plan:=Ring();ui.Show(func()bool{return plan.DrawPlain},func(){});_=plan.DrawPlain", false},
		{"ui.Show(func()bool{return Ring().NativeRing},func(){})", false},
	} {
		f := appearanceFixture(t, fmt.Sprintf(src, tc.body))
		if validRecipeConsumers(f, "fixture") != tc.valid {
			t.Errorf("unexpected decision flow: %s", tc.body)
		}
	}
}

func TestRecipeRenderPathDecisionFlow(t *testing.T) {
	const src = `import (
 s "github.com/egoist/mygo/style"
 "github.com/mira-lake/mila-ui/ui/theme"
 )
 type Mark struct { Line int; Color s.Color }
 type Fill struct { First, Last int; Color s.Color }
 type View struct {
   GutterMarks []Mark
   LineBackgrounds []Fill
   Marks bool
   Color s.Color
 }
 func (v *View) SetMarks(c s.Color) { v.GutterMarks = append(v.GutterMarks[:0], Mark{Color: c}) }
 func (v *View) SetWash(c s.Color) { v.LineBackgrounds = append(v.LineBackgrounds[:0], Fill{Color: c}) }
 func (v *View) ApplyMode(bool) {}
 func (v *View) Reset() {}
 type Plan struct { DrawGutterMarks bool; NativeRing bool; GutterMark s.Color; LineWash s.Color }
 func Highlight() Plan { return Plan{} }
 func apply(view *View, spans [][2]int, tok *theme.Tokens) {
   _, _, _ = view, spans, tok
   %s
 }`
	for _, tc := range []struct {
		name  string
		body  string
		valid bool
	}{
		{
			name: "inline view field if-else",
			body: `plan:=Highlight()
if plan.DrawGutterMarks {
  view.LineBackgrounds = view.LineBackgrounds[:0]
  view.GutterMarks = view.GutterMarks[:0]
  for _, sp := range spans {
    for line := sp[0]; line <= sp[1]; line++ {
      view.GutterMarks = append(view.GutterMarks, Mark{Line: line, Color: plan.GutterMark})
    }
  }
} else {
  view.GutterMarks = view.GutterMarks[:0]
  view.LineBackgrounds = view.LineBackgrounds[:0]
  for _, sp := range spans {
    view.LineBackgrounds = append(view.LineBackgrounds, Fill{First: sp[0], Last: sp[1], Color: plan.LineWash})
  }
}`,
			valid: true,
		},
		{
			name:  "method call if-else",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(plan.GutterMark) } else { view.SetWash(plan.LineWash) }`,
			valid: true,
		},
		{
			name:  "stored in state field directly",
			body:  `plan:=Highlight(); view.Marks = plan.DrawGutterMarks`,
			valid: false,
		},
		{
			name:  "stored in state field via if-else",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.Marks = true } else { view.Marks = false }`,
			valid: false,
		},
		{
			name:  "passed out as parameter directly",
			body:  `plan:=Highlight(); view.ApplyMode(plan.DrawGutterMarks)`,
			valid: false,
		},
		{
			name:  "passed out as parameter inside branch",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.ApplyMode(plan.DrawGutterMarks) } else { view.Reset() }`,
			valid: false,
		},
		{
			name:  "selects local color inside branch",
			body:  `plan:=Highlight(); var c s.Color; if plan.DrawGutterMarks { c = plan.GutterMark } else { c = plan.LineWash }; view.SetMarks(c)`,
			valid: false,
		},
		{
			name:  "selects struct color field inside branch",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.Color = plan.GutterMark } else { view.Color = plan.LineWash }`,
			valid: false,
		},
		{
			name:  "reads theme token color inside branch",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(tok.Focus.Ring) } else { view.SetWash(tok.Selection.TextSurface) }`,
			valid: false,
		},
		{
			name:  "derives color inside branch",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(plan.GutterMark.Alpha(.5)) } else { view.SetWash(plan.LineWash) }`,
			valid: false,
		},
		{
			name:  "uses style package color inside branch",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(s.Transparent) } else { view.SetWash(plan.LineWash) }`,
			valid: false,
		},
		{
			name:  "compound condition rejected",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks && len(spans) > 0 { view.SetMarks(plan.GutterMark) } else { view.SetWash(plan.LineWash) }`,
			valid: false,
		},
		{
			name:  "non-Draw field rejected",
			body:  `plan:=Highlight(); if plan.NativeRing { view.SetMarks(plan.GutterMark) } else { view.SetWash(plan.LineWash) }`,
			valid: false,
		},
		{
			name:  "else-if rejected",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(plan.GutterMark) } else if len(spans) > 0 { view.SetWash(plan.LineWash) }`,
			valid: false,
		},
		{
			name:  "returned from closure rejected",
			body:  `_ = func() bool { plan := Highlight(); return plan.DrawGutterMarks }`,
			valid: false,
		},
		{
			name:  "referenced outside condition rejected",
			body:  `plan:=Highlight(); if plan.DrawGutterMarks { view.SetMarks(plan.GutterMark) } else { view.SetWash(plan.LineWash) }; _ = plan.DrawGutterMarks`,
			valid: false,
		},
	} {
		f := appearanceFixture(t, fmt.Sprintf(src, tc.body))
		if got := validRecipeConsumers(f, "fixture"); got != tc.valid {
			t.Errorf("%s: validRecipeConsumers = %t, want %t", tc.name, got, tc.valid)
		}
	}
}
