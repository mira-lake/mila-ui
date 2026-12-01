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

func TestTypographyOwnership(t *testing.T) {
	for path, f := range productionFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			declarationNodes(f.file, func(name string, d ast.Decl) {
				group, ok := d.(*ast.GenDecl)
				if !ok {
					return
				}
				if group.Tok == token.CONST && strings.HasPrefix(name, "Font") || group.Tok == token.VAR && strings.HasPrefix(name, "Type") {
					t.Errorf("%s: static typography %s", path, name)
				}
			})
			continue
		}
		for n := range ast.Preorder(f.file) {
			if monoLiteral(n) {
				t.Errorf("%s: use the scoped monospace family", path)
			}
		}
	}
}
