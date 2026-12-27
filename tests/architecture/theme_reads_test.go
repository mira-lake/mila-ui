package architecture_test

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"path"
	"strings"
)

const recipePackage = "internal/uishared/themerecipe"

// themeRead keeps source coordinates for diagnostics only. Permissions bind to
// the exact expression and its use, including the enclosing control flow.
type themeRead struct {
	key          readKey
	node         ast.Node
	line, column int
}

type readKey struct {
	file, function, rule, kind, expression string
	use                                    string
}

func (r themeRead) String() string {
	k := r.key
	return fmt.Sprintf("%s:%d:%d %s %s %q (%s)", k.file, r.line, r.column, k.function, k.kind, k.expression, k.use)
}

// The ordinal in the declaration distinguishes equal expressions (including
// siblings in one statement or nested closures). Seal the enclosing syntax
// too, so a new use of a local, a changed branch body or a different sink
// cannot inherit the permission. A fresh file set ignores line positions.
func readSite(f productionFile, node ast.Node) (name, use string) {
	for _, decl := range f.file.Decls {
		if node.Pos() < decl.Pos() || node.End() > decl.End() {
			continue
		}
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			return "", ""
		}
		name = fn.Name.Name
		if fn.Recv != nil {
			name = types.ExprString(fn.Recv.List[0].Type) + "." + name
		}
		clean := *fn
		clean.Doc = nil
		hash := sha256.New()
		if err := printer.Fprint(hash, token.NewFileSet(), &clean); err != nil {
			panic(err)
		}
		ordinal, index := 0, 0
		for n := range ast.Preorder(&clean) {
			if n == node {
				ordinal = index
			}
			index++
			id, ok := n.(*ast.Ident)
			if !ok || f.info == nil {
				continue
			}
			switch obj := f.info.Uses[id].(type) {
			case *types.Const:
				fmt.Fprintln(hash, obj.Id(), obj.Val().ExactString())
			case *types.PkgName:
				fmt.Fprintln(hash, obj.Imported().Path())
			}
		}
		return name, fmt.Sprintf("%x/%d", hash.Sum(nil)[:12], ordinal)
	}
	return "", ""
}

func newThemeRead(f productionFile, fs *token.FileSet, file, rule, kind string, node ast.Node) themeRead {
	name, use := readSite(f, node)
	expr := node
	if sw, ok := node.(*ast.SwitchStmt); ok {
		expr = sw.Tag
	}
	var text strings.Builder
	if expr != nil {
		if err := printer.Fprint(&text, token.NewFileSet(), expr); err != nil {
			panic(err)
		}
	}
	pos := token.Position{}
	if fs != nil {
		pos = fs.Position(node.Pos())
	}
	return themeRead{readKey{file, name, rule, kind, text.String(), use}, node, pos.Line, pos.Column}
}

type readRegistry struct {
	identity, recipe, drawing map[readKey]int
}

func readCounts(keys []readKey) map[readKey]int {
	counts := make(map[readKey]int)
	for _, key := range keys {
		counts[key]++
	}
	return counts
}

func (reg readRegistry) consume(f productionFile, r themeRead) bool {
	k := r.key
	if f.info == nil || k.function == "" || reg.identity[k] > 0 && reg.drawing[k] > 0 {
		return false
	}
	var group map[readKey]int
	switch {
	case path.Dir(k.file) == recipePackage:
		group = reg.recipe
	case reg.identity[k] > 0 && k.rule == ruleComponentAppearanceBranch:
		group = reg.identity
	case reg.drawing[k] > 0:
		if k.rule == ruleComponentStaticColorMix && !directThemeMix(f, r.node) {
			return false
		}
		group = reg.drawing
	}
	if group[k] == 0 {
		return false
	}
	group[k]--
	return true
}

// Until a more complex source has an explicit proof, accept only direct
// token fields. A color parameter could be a caller's literal override.
func directThemeMix(f productionFile, node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) < 1 || f.info.Types[call.Args[len(call.Args)-1]].Value == nil {
		return false
	}
	role := func(e ast.Expr) bool {
		for {
			sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
			if !ok {
				return false
			}
			if runtimeNamed(f.info.TypeOf(sel.X), milaThemeImportPath, "Tokens") {
				return true
			}
			e = sel.X
		}
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !role(sel.X) {
		return false
	}
	for _, arg := range call.Args[:len(call.Args)-1] {
		if !role(arg) {
			return false
		}
	}
	return true
}

// Restrict recipe exports to final paint values, never an appearance flag
// under a different name. New result shapes require an explicit review.
func invalidRecipeExports(f productionFile) []string {
	var invalid []string
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			for _, spec := range decl.(*ast.GenDecl).Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						invalid = append(invalid, s.Name.Name)
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() {
							invalid = append(invalid, name.Name)
						}
					}
				}
			}
			continue
		}
		if !fn.Name.IsExported() {
			continue
		}
		if fn.Type.Results == nil {
			invalid = append(invalid, fn.Name.Name)
			continue
		}
		for _, out := range fn.Type.Results.List {
			switch gateMember(f, out.Type, tokenStylePath) {
			case "Color", "Attr":
				continue
			}
			if ptr, ok := out.Type.(*ast.StarExpr); ok && fn.Name.Name == "SymbolicSwatch" && fieldType(f, ptr.X, milaThemeImportPath, "Tokens") {
				continue
			}
			invalid = append(invalid, fn.Name.Name)
		}
	}
	return invalid
}

func (reg readRegistry) stale() []readKey {
	var stale []readKey
	for _, table := range []map[readKey]int{reg.identity, reg.recipe, reg.drawing} {
		for key, count := range table {
			for range count {
				stale = append(stale, key)
			}
		}
	}
	return stale
}
