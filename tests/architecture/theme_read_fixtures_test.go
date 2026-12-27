package architecture_test

import (
	"strings"
	"testing"
)

func TestThemeReadPermissions(t *testing.T) {
	const file = "ui/sample/identity.go"
	const src = `import "github.com/mira-lake/mila-ui/ui/theme"
 type a struct{}
 type b struct{}
 func paint(bool){}
 func (*a) flags(tok *theme.Tokens) int {
  n:=0
  apply:=func(){
   if tok.HighContrast { n++ }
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
	overlap.drawing = readCounts([]readKey{key})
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
		{"apply:=", "another:=func(){};another();apply:=", false},
		{"n++", "n++;paint(true)", false},
		{"apply()", "apply();paint(n>0)", false},
		{"if tok.HighContrast", "hc:=tok.HighContrast;paint(hc);if hc", false},
		{"n++ }", "n++ };if tok.HighContrast { n++ }", false},
	} {
		other, reads := scan(strings.Replace(src, tc.before, tc.after, 1))
		if len(reads) == 0 {
			t.Fatalf("no read after %q", tc.after)
		}
		for _, r := range reads {
			if allow().consume(other, r) != tc.accepted {
				t.Errorf("wrong permission after %q: %v", tc.after, r)
			}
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
}
