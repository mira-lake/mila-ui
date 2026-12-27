package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
)

const recipePackage = "internal/uishared/themerecipe"

// themeRead keeps source coordinates for diagnostics only. Permissions bind to
// the exact expression and its use, including the enclosing control flow.
type themeRead struct {
	key          readKey
	node         ast.Node
	line, column int
}

// Expressions use pN for parameters, cN_pM for closure parameters and vN
// for local bindings in encounter order. The use identifies a statement
// and position within it. Only identity reads pin the downstream flow.
type readKey struct {
	file, function, rule, kind, expression string
	use, flow                              string
}

func (r themeRead) String() string {
	k := r.key
	if k.flow != "" {
		k.use += " flow " + k.flow
	}
	return fmt.Sprintf("%s:%d:%d %s %s %q (%s)", k.file, r.line, r.column, k.function, k.kind, k.expression, k.use)
}

func (k readKey) statement() readKey {
	k.flow = ""
	return k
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

// Check ownership at statement granularity before consuming any counts.
// Identity permissions additionally pin the destinations of local values.
func (reg readRegistry) disjoint() bool {
	for k := range reg.identity {
		if _, ok := reg.drawing[k.statement()]; ok {
			return false
		}
		if _, ok := reg.recipe[k.statement()]; ok {
			return false
		}
	}
	for k := range reg.recipe {
		if _, ok := reg.drawing[k]; ok || k.flow != "" {
			return false
		}
	}
	for k := range reg.drawing {
		if k.flow != "" {
			return false
		}
	}
	return true
}

func (reg readRegistry) consume(f productionFile, r themeRead) bool {
	k := r.key
	if f.info == nil || k.function == "" || !reg.disjoint() {
		return false
	}
	var group map[readKey]int
	switch {
	case path.Dir(k.file) == recipePackage:
		group = reg.recipe
	case k.rule == ruleComponentAppearanceBranch && reg.identity[k] > 0:
		group = reg.identity
	case reg.drawing[k.statement()] > 0:
		k = k.statement()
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
	fn, ok := calledObject(call.Fun, f.info).(*types.Func)
	if !ok {
		return false
	}
	if fn.Signature().Recv() == nil {
		name := gateMember(f, call.Fun, milaThemeImportPath)
		mix := isStaticColorMixName(name) || isStaticColorMixName(gateMember(f, call.Fun, tokenStylePath))
		if len(call.Args) < 2 || (name != "WithAlpha8" && !mix) {
			return false
		}
	} else if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); !ok || !role(sel.X) {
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
		if fn.Type.Results == nil || !validRecipeInputs(f, fn) {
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

// Even a value struct can hide a callback or writable storage.
func recipeValue(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Array:
		return recipeValue(u.Elem())
	case *types.Struct:
		for i := range u.NumFields() {
			if !recipeValue(u.Field(i).Type()) {
				return false
			}
		}
		return true
	}
	return false
}

// Only resolved snapshots may cross the boundary by reference. They can
// supply values, but must not be written through or passed on as aliases.
func validRecipeInputs(f productionFile, fn *ast.FuncDecl) bool {
	if f.info == nil || fn.Body == nil {
		return false
	}
	sig := f.info.Defs[fn.Name].(*types.Func).Signature()
	if sig.Recv() != nil && !recipeValue(sig.Recv().Type()) {
		return false
	}
	snapshots := map[types.Object]bool{}
	for i := range sig.Params().Len() {
		p := sig.Params().At(i)
		if recipeValue(p.Type()) {
			continue
		}
		ptr, ok := types.Unalias(p.Type()).(*types.Pointer)
		if !ok || !namedType(ptr.Elem(), milaThemeImportPath, "Tokens") && !namedType(ptr.Elem(), mygoUIImportPath, "Theme") {
			return false
		}
		snapshots[p] = true
	}
	valid := true
	ast.PreorderStack(fn.Body, nil, func(n ast.Node, parents []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if ok && snapshots[f.info.Uses[id]] {
			valid = valid && snapshotRead(f.info, id, parents)
		}
		return valid
	})
	return valid
}

func snapshotRead(info *types.Info, id *ast.Ident, parents []ast.Node) bool {
	var expr ast.Expr = id
	for i := len(parents) - 1; i >= 0; i-- {
		switch x := parents[i].(type) {
		case *ast.ParenExpr:
			expr = x
		case *ast.StarExpr:
			expr = x
		case *ast.SelectorExpr:
			if _, ok := info.Uses[x.Sel].(*types.Func); ok {
				return true
			}
			expr = x
		case *ast.IndexExpr:
			if x.Index == expr {
				return true
			}
			expr = x
		case *ast.AssignStmt:
			for _, dst := range x.Lhs {
				if dst == expr {
					return ast.Unparen(expr) == id
				}
			}
			return recipeValue(info.TypeOf(expr))
		case *ast.BinaryExpr:
			return x.Op == token.EQL || x.Op == token.NEQ || recipeValue(info.TypeOf(expr))
		case *ast.IncDecStmt:
			return false
		case *ast.UnaryExpr:
			return x.Op != token.AND && recipeValue(info.TypeOf(expr))
		default:
			return recipeValue(info.TypeOf(expr))
		}
	}
	return false
}
