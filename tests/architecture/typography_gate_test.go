package architecture_test

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func monoLiteral(n ast.Node) bool {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(lit.Value)
	return err == nil && strings.EqualFold(s, "monospace")
}

func typographyProblems(file *ast.File, inTheme bool, report func(token.Pos, string)) {
	if !inTheme {
		// A family may be assigned to a local fallback before it reaches a
		// style attribute or a text measurement helper.
		for n := range ast.Preorder(file) {
			if monoLiteral(n) {
				report(n.Pos(), "use the scoped monospace family")
			}
		}
		return
	}
	for _, d := range file.Decls {
		group, ok := d.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST && group.Tok != token.VAR {
			continue
		}
		for _, spec := range group.Specs {
			for _, id := range spec.(*ast.ValueSpec).Names {
				if group.Tok == token.CONST && strings.HasPrefix(id.Name, "Font") || group.Tok == token.VAR && strings.HasPrefix(id.Name, "Type") {
					report(id.Pos(), "static typography "+id.Name)
				}
			}
		}
	}
}

func TestTypographyOwnership(t *testing.T) {
	src, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	for path, f := range libraryFiles(t) {
		typographyProblems(f.file, strings.HasPrefix(path, "ui/theme/"), func(pos token.Pos, problem string) {
			t.Errorf("%s:%d: %s", path, src.fset.Position(pos).Line, problem)
		})
	}
}

func TestTypographyFixtures(t *testing.T) {
	fixtureTracks(t, `import (
 s "github.com/egoist/mygo/style"
 sdk "github.com/egoist/mygo/ui"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 const (FontBody = 14; other = "monospaced")
 var _, TypeLabel = pair()
 func pair()(int,int){return 1,2}
 func render(){
  reader:=th.TokensOf()
  sdk.Text("example").Style(s.Font(func()string{return reader.Get().Typography.MonoFont}))
  fallback:="mono\x73pace"
  span:=sdk.Span{Text:"x",Style:s.Font("MoNoSpace")}
  _=sdk.ShapeText(span.Text,s.Font(fallback),0)
 }`, func(t *testing.T, f productionFile) {
		var issues []string
		collect := func(_ token.Pos, problem string) { issues = append(issues, problem) }
		typographyProblems(f.file, false, collect)
		if len(issues) != 2 {
			t.Errorf("component typography problems = %v, want two family literals", issues)
		}
		issues = nil
		typographyProblems(f.file, true, collect)
		if got, want := strings.Join(issues, ","), "static typography FontBody,static typography TypeLabel"; got != want {
			t.Errorf("theme typography problems = %q, want %q", got, want)
		}
	})
}
