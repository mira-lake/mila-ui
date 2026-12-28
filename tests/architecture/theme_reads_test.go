package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"
	"testing"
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

// A recipe can export a value plan, but never an isolated appearance switch.
func invalidRecipeExports(f productionFile) []string {
	var invalid []string
	for _, decl := range f.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			for _, spec := range decl.(*ast.GenDecl).Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() && !validRecipePlan(f, s) {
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
		obj := f.info.Defs[fn.Name].(*types.Func)
		results := obj.Signature().Results()
		for i := range results.Len() {
			out := results.At(i).Type()
			if ptr, ok := types.Unalias(out).(*types.Pointer); ok && fn.Name.Name == "SymbolicSwatch" && namedType(ptr.Elem(), milaThemeImportPath, "Tokens") {
				continue
			}
			if !paintValue(out, obj.Pkg()) || results.Len() == 1 && recipeBool(out) {
				invalid = append(invalid, fn.Name.Name)
				break
			}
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

func validRecipePlan(f productionFile, spec *ast.TypeSpec) bool {
	if f.info == nil || spec.Assign.IsValid() {
		return false
	}
	if _, ok := spec.Type.(*ast.StructType); !ok {
		return false
	}
	obj := f.info.Defs[spec.Name]
	return paintValue(obj.Type(), obj.Pkg())
}

func recipeBool(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Bool
}

func recipeValue(t types.Type) bool { return paintValue(t, nil) }

// Color and Attr are opaque SDK values. All other aggregates must own
// their storage. Only results may contain attributes or local plans.
func paintValue(t types.Type, plans *types.Package) bool {
	if namedType(t, tokenStylePath, "Color") {
		return true
	}
	if namedType(t, sdkRuntimePath+"/internal/styleattr", "Attr") {
		return plans != nil
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Array:
		return paintValue(u.Elem(), plans)
	case *types.Struct:
		n, ok := types.Unalias(t).(*types.Named)
		if !ok || n.Obj().Pkg() == nil {
			return false
		}
		pkg := n.Obj().Pkg()
		core := path.Dir(pkg.Path()) == modulePath+"/internal/uikernel" && strings.HasSuffix(pkg.Path(), "core")
		if pkg != plans && pkg.Path() != milaThemeImportPath && !core {
			return false
		}
		for i := range u.NumFields() {
			field := u.Field(i)
			if pkg == plans && recipeBool(field.Type()) && !strings.HasPrefix(field.Name(), "Draw") && field.Name() != "NativeRing" {
				return false
			}
			if !paintValue(field.Type(), plans) {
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

// Track the whole plan until a field is selected. Passing it through an
// alias, interface or callback could expose the decision as a palette bit.
func hasRecipeDecision(t types.Type) bool {
	if namedType(t, tokenStylePath, "Color") || namedType(t, sdkRuntimePath+"/internal/styleattr", "Attr") {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Array:
		return hasRecipeDecision(u.Elem())
	case *types.Struct:
		for i := range u.NumFields() {
			if hasRecipeDecision(u.Field(i).Type()) {
				return true
			}
		}
	}
	return recipeBool(t)
}

func TestRecipeDecisionConsumers(t *testing.T) {
	for file, f := range libraryFiles(t) {
		if path.Dir(file) == recipePackage {
			continue
		}
		for _, dep := range f.importNames() {
			if dep == modulePath+"/"+recipePackage && !validRecipeConsumers(f, dep) {
				t.Errorf("%s: recipe decisions must guard drawing or set the native focus ring directly", file)
			}
		}
	}
}

func validRecipeConsumers(f productionFile, pkg string) bool {
	if f.info == nil {
		return false
	}
	parent := map[ast.Node]ast.Node{}
	uses := map[types.Object][]*ast.Ident{}
	ast.PreorderStack(f.file, nil, func(n ast.Node, stack []ast.Node) bool {
		if len(stack) > 0 {
			parent[n] = stack[len(stack)-1]
		}
		if id, ok := n.(*ast.Ident); ok {
			if obj := f.info.Uses[id]; obj != nil {
				uses[obj] = append(uses[obj], id)
			}
		}
		return true
	})
	for obj, ids := range uses {
		fn, ok := obj.(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != pkg || !fn.Exported() {
			continue
		}
		results := fn.Signature().Results()
		for i := range results.Len() {
			if !hasRecipeDecision(results.At(i).Type()) {
				continue
			}
			for _, id := range ids {
				var ref ast.Expr = id
				if sel, ok := parent[id].(*ast.SelectorExpr); ok && sel.Sel == id {
					ref = sel
				}
				call, ok := parent[ref].(*ast.CallExpr)
				if !ok || call.Fun != ref {
					return false
				}
				if assign, ok := parent[call].(*ast.AssignStmt); ok && len(assign.Rhs) == 1 && assign.Tok == token.DEFINE {
					dst, ok := assign.Lhs[i].(*ast.Ident)
					if !ok {
						return false
					}
					if dst.Name == "_" {
						continue
					}
					binding := f.info.Defs[dst]
					if binding == nil {
						return false
					}
					for _, use := range uses[binding] {
						if !decisionSink(f.info, parent, use) {
							return false
						}
					}
				} else if results.Len() != 1 || !decisionSink(f.info, parent, call) {
					return false
				}
			}
		}
	}
	return true
}

func decisionSink(info *types.Info, parent map[ast.Node]ast.Node, expr ast.Expr) bool {
	for !recipeBool(info.TypeOf(expr)) {
		switch next := parent[expr].(type) {
		case *ast.SelectorExpr:
			if next.X != expr || info.Selections[next] == nil || info.Selections[next].Kind() != types.FieldVal {
				return false
			}
			expr = next
		case *ast.IndexExpr:
			if next.X != expr {
				return false
			}
			expr = next
		default:
			return false
		}
		if !hasRecipeDecision(info.TypeOf(expr)) {
			return true
		}
	}
	if call, ok := parent[expr].(*ast.CallExpr); ok {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "FocusRing" && methodOn(info, sel, mygoUIImportPath, "Element") && len(call.Args) == 1 && call.Args[0] == expr
	}
	if visibilityDecisionSink(info, parent, expr) {
		return true
	}
	if renderPathDecisionSink(info, parent, expr) {
		return true
	}
	neg, negative := parent[expr].(*ast.UnaryExpr)
	if negative && neg.Op == token.NOT {
		expr = neg
	}
	guard, ok := parent[expr].(*ast.IfStmt)
	if !ok || guard.Cond != expr || guard.Else != nil {
		return false
	}
	body := guard.Body.List
	if negative {
		block, ok := parent[guard].(*ast.BlockStmt)
		if !ok || len(body) != 1 {
			return false
		}
		if ret, ok := body[0].(*ast.ReturnStmt); !ok || len(ret.Results) != 0 {
			return false
		}
		body = block.List[slices.Index(block.List, ast.Stmt(guard))+1:]
	}
	for _, stmt := range body {
		line, ok := stmt.(*ast.ExprStmt)
		if !ok {
			return false
		}
		call, ok := line.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !methodOn(info, sel, mygoUIImportPath, "Painter") || info.Selections[sel].Obj().(*types.Func).Signature().Results().Len() != 0 {
			return false
		}
	}
	return len(body) > 0
}

func visibilityDecisionSink(info *types.Info, parent map[ast.Node]ast.Node, expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || !strings.HasPrefix(sel.Sel.Name, "Draw") {
		return false
	}
	returned := expr
	if neg, ok := parent[returned].(*ast.UnaryExpr); ok && neg.Op == token.NOT {
		returned = neg
	}
	ret, ok := parent[returned].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || ret.Results[0] != returned {
		return false
	}
	block, ok := parent[ret].(*ast.BlockStmt)
	if !ok {
		return false
	}
	lit, ok := parent[block].(*ast.FuncLit)
	if !ok || lit.Body != block {
		return false
	}
	call, ok := parent[lit].(*ast.CallExpr)
	if !ok || len(call.Args) == 0 || call.Args[0] != lit {
		return false
	}
	fn, ok := calledObject(call.Fun, info).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != mygoUIImportPath {
		return false
	}
	if fn.Signature().Recv() == nil {
		return fn.Name() == "Show" && len(call.Args) >= 2
	}
	typ := fn.Signature().Recv().Type()
	if p, ok := types.Unalias(typ).(*types.Pointer); ok {
		typ = p.Elem()
	}
	return fn.Name() == "Hidden" && len(call.Args) == 1 && namedType(typ, mygoUIImportPath, "Element")
}

// renderPathDecisionSink allows a Draw* plan bool to select between two
// render-configuration paths (such as populating gutter marks vs line washes
// on a view) when the bool is the sole condition of an if/else and neither
// branch escapes a decision bool or derives/selects colors outside the plan.
func renderPathDecisionSink(info *types.Info, parent map[ast.Node]ast.Node, expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || !strings.HasPrefix(sel.Sel.Name, "Draw") {
		return false
	}
	guard, ok := parent[expr].(*ast.IfStmt)
	if !ok || guard.Init != nil || guard.Cond != expr || guard.Else == nil {
		return false
	}
	elseBlock, ok := guard.Else.(*ast.BlockStmt)
	if !ok {
		return false
	}
	var planObj types.Object
	if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
		planObj = info.Uses[id]
	}
	return validRenderPathBlock(info, planObj, guard.Body) && validRenderPathBlock(info, planObj, elseBlock)
}

func validRenderPathBlock(info *types.Info, planObj types.Object, block *ast.BlockStmt) bool {
	if block == nil || len(block.List) == 0 {
		return false
	}
	for _, stmt := range block.List {
		if !validRenderPathStmt(info, planObj, stmt) {
			return false
		}
	}
	return true
}

func validRenderPathStmt(info *types.Info, planObj types.Object, stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		fn, ok := calledObject(call.Fun, info).(*types.Func)
		if !ok || fn.Signature().Results().Len() != 0 {
			return false
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			if !validRenderBranchExpr(info, planObj, sel.X) {
				return false
			}
		}
		for _, arg := range call.Args {
			if !validRenderBranchExpr(info, planObj, arg) {
				return false
			}
		}
		return true
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE {
			for _, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == "_" {
					continue
				}
				if forbiddenRenderTargetType(info.TypeOf(lhs)) {
					return false
				}
			}
		} else {
			for _, lhs := range s.Lhs {
				switch ast.Unparen(lhs).(type) {
				case *ast.SelectorExpr, *ast.IndexExpr:
				default:
					return false
				}
				if forbiddenRenderTargetType(info.TypeOf(lhs)) || !validRenderBranchExpr(info, planObj, lhs) {
					return false
				}
			}
		}
		for _, rhs := range s.Rhs {
			if !validRenderBranchExpr(info, planObj, rhs) {
				return false
			}
		}
		return true
	case *ast.RangeStmt:
		for _, iterVar := range []ast.Expr{s.Key, s.Value} {
			if iterVar == nil {
				continue
			}
			if id, ok := iterVar.(*ast.Ident); ok && id.Name == "_" {
				continue
			}
			if forbiddenRenderTargetType(info.TypeOf(iterVar)) {
				return false
			}
		}
		return validRenderBranchExpr(info, planObj, s.X) && validRenderPathBlock(info, planObj, s.Body)
	case *ast.ForStmt:
		if s.Init != nil && !validRenderPathStmt(info, planObj, s.Init) {
			return false
		}
		if s.Cond != nil && !validRenderBranchExpr(info, planObj, s.Cond) {
			return false
		}
		if s.Post != nil {
			if inc, ok := s.Post.(*ast.IncDecStmt); ok {
				if forbiddenRenderTargetType(info.TypeOf(inc.X)) || !validRenderBranchExpr(info, planObj, inc.X) {
					return false
				}
			} else if !validRenderPathStmt(info, planObj, s.Post) {
				return false
			}
		}
		return validRenderPathBlock(info, planObj, s.Body)
	case *ast.IfStmt:
		if s.Init != nil && !validRenderPathStmt(info, planObj, s.Init) {
			return false
		}
		if !validRenderBranchExpr(info, planObj, s.Cond) || !validRenderPathBlock(info, planObj, s.Body) {
			return false
		}
		if s.Else != nil {
			switch e := s.Else.(type) {
			case *ast.BlockStmt:
				return validRenderPathBlock(info, planObj, e)
			case *ast.IfStmt:
				return validRenderPathStmt(info, planObj, e)
			default:
				return false
			}
		}
		return true
	default:
		return false
	}
}

func forbiddenRenderTargetType(t types.Type) bool {
	return t == nil || recipeBool(t) || namedType(t, tokenStylePath, "Color") || isThemeType(t)
}

func isThemeType(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == milaThemeImportPath
}

func isPlanField(info *types.Info, planObj types.Object, expr ast.Expr) bool {
	if planObj == nil {
		return false
	}
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || info.Selections[sel] == nil || info.Selections[sel].Kind() != types.FieldVal {
		return false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	return ok && info.Uses[id] == planObj
}

func validRenderBranchExpr(info *types.Info, planObj types.Object, expr ast.Expr) bool {
	if expr == nil {
		return true
	}
	ok := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if !ok || n == nil {
			return false
		}
		if kv, isKV := n.(*ast.KeyValueExpr); isKV {
			if id, okID := kv.Key.(*ast.Ident); okID {
				if v, isVar := info.Uses[id].(*types.Var); isVar && v.IsField() {
					ok = ok && validRenderBranchExpr(info, planObj, kv.Value)
					return false
				}
			}
			return true
		}
		if _, lit := n.(*ast.FuncLit); lit {
			ok = false
			return false
		}
		e, isExpr := n.(ast.Expr)
		if !isExpr {
			return true
		}
		typ := info.TypeOf(e)
		if typ == nil {
			return true
		}
		if isPlanField(info, planObj, e) {
			if hasRecipeDecision(typ) {
				ok = false
			}
			return false
		}
		if id, isID := e.(*ast.Ident); isID && planObj != nil && info.Uses[id] == planObj {
			ok = false
			return false
		}
		if isThemeType(typ) || namedType(typ, tokenStylePath, "Color") {
			ok = false
			return false
		}
		return true
	})
	return ok
}
