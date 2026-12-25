package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"
	"testing"
)

func drawCallbacks(f productionFile) []*ast.FuncLit {
	imports := f.importNames()
	var out []*ast.FuncLit
	for n := range ast.Preorder(f.file) {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "Draw", "DrawOver", "DrawUnder":
		default:
			continue
		}
		for _, arg := range c.Args {
			arg = ast.Unparen(arg)
			if id, ok := arg.(*ast.Ident); ok {
				arg = syntaxBindingValue(id)
			}
			lit, ok := arg.(*ast.FuncLit)
			if !ok {
				continue
			}
			if f.info != nil {
				if !sdkMethod(f, sel, "Element") {
					continue
				}
			} else {
				fields := lit.Type.Params.List
				if len(fields) < 2 || !syntaxSDKType(fields[0].Type, imports, "Painter", 0) || !syntaxSDKType(fields[len(fields)-1].Type, imports, "Rect", 0) {
					continue
				}
				// Known custom receivers may use the same callback signature.
				if !sdkMethod(f, sel, "Element") && knownSyntaxReceiver(sel.X) {
					continue
				}
			}
			out = append(out, lit)
		}
	}
	return out
}

// Distinguish fields of the same owner and locals shadowing an outer binding.
type drawTarget struct {
	root   any
	fields string
}

func drawReceiver(f productionFile, call *ast.CallExpr, sel *ast.SelectorExpr) ast.Expr {
	if sdkMethodExpression(f, sel, "Element") && len(call.Args) > 0 {
		return call.Args[0]
	}
	return sel.X
}

func drawBinding(f productionFile, expr ast.Expr) drawTarget {
	var key drawTarget
	for {
		sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
		if !ok {
			key.root = gateBinding(f, expr)
			return key
		}
		key.fields = "." + sel.Sel.Name + key.fields
		expr = sel.X
	}
}

func guardedReceiver(f productionFile, expr ast.Expr, method string, key drawTarget, positive bool) bool {
	switch cond := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		return cond.Op == token.NOT && guardedReceiver(f, cond.X, method, key, !positive)
	case *ast.BinaryExpr:
		if positive && cond.Op == token.LAND || !positive && cond.Op == token.LOR {
			return guardedReceiver(f, cond.X, method, key, positive) || guardedReceiver(f, cond.Y, method, key, positive)
		}
	case *ast.CallExpr:
		if sel := gateSelector(cond.Fun, method); sel != nil {
			return positive && drawBinding(f, drawReceiver(f, cond, sel)) == key && sdkMethod(f, sel, "Element")
		}
	}
	return false
}

func blockReturns(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	_, ok := body.List[len(body.List)-1].(*ast.ReturnStmt)
	return ok
}

func validityGuard(f productionFile, node ast.Node, parents []ast.Node, key drawTarget) bool {
	child := node
	for i := len(parents) - 1; i >= 0; i-- {
		parent := parents[i]
		switch p := parent.(type) {
		case *ast.IfStmt:
			if child == p.Body && guardedReceiver(f, p.Cond, "Valid", key, true) ||
				child == p.Else && guardedReceiver(f, p.Cond, "Valid", key, false) {
				return true
			}
		case *ast.BinaryExpr:
			if child == p.Y && (p.Op == token.LAND && guardedReceiver(f, p.X, "Valid", key, true) ||
				p.Op == token.LOR && guardedReceiver(f, p.X, "Valid", key, false)) {
				return true
			}
		case *ast.BlockStmt:
			for _, s := range p.List {
				if s == child {
					break
				}
				if guard, ok := s.(*ast.IfStmt); ok && blockReturns(guard.Body) && guardedReceiver(f, guard.Cond, "Valid", key, false) {
					return true
				}
			}
		case *ast.FuncLit:
			return false
		}
		child = parent
	}
	return false
}

func enclosingBindingPos(key any) token.Pos {
	switch v := key.(type) {
	case types.Object:
		return v.Pos()
	case *ast.Object:
		return v.Pos()
	}
	return token.NoPos
}

// In inactive files, follow inferred receivers made by SDK constructors.
func drawConstructor(f productionFile, expr ast.Expr) string {
	for range 16 {
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			expr = syntaxBindingValue(x)
		case *ast.CallExpr:
			if owned := gateSelector(x.Fun, "OwnedWrite"); owned != nil {
				expr = owned.X
				continue
			}
			fn := x.Fun
			if idx, ok := ast.Unparen(fn).(*ast.IndexExpr); ok {
				fn = idx.X
			}
			return gateMember(f, fn, mygoUIImportPath)
		default:
			return ""
		}
	}
	return ""
}

func drawContext(f productionFile, sel *ast.SelectorExpr) bool {
	return sdkMethod(f, sel, "Context") || f.info == nil && drawConstructor(f, sel.X) == "Current"
}

// Signal and Memo are public aliases of the reactive package's types.
func drawReactiveWrite(f productionFile, sel *ast.SelectorExpr) bool {
	switch sel.Sel.Name {
	case "Set", "Update", "Notify":
	default:
		return false
	}
	if f.info != nil {
		const reactive = "github.com/egoist/mygo/internal/reactive"
		return methodOn(f.info, sel, reactive, "Signal") || methodOn(f.info, sel, reactive, "Memo")
	}
	switch drawConstructor(f, sel.X) {
	case "NewSignal", "NewSignalFunc", "NewMemo", "NewMemoFunc":
		return true
	}
	typ := syntaxDeclType(syntaxReceiverType(sel.X, 0))
	if ptr, ok := typ.(*ast.StarExpr); ok {
		typ = syntaxDeclType(ptr.X)
	}
	if idx, ok := typ.(*ast.IndexExpr); ok {
		name := gateMember(f, idx.X, mygoUIImportPath)
		return name == "Signal" || name == "Memo"
	}
	return false
}

func drawAnimationWrite(f productionFile, sel *ast.SelectorExpr) bool {
	switch sel.Sel.Name {
	case "Set", "Stop", "Jump", "Animate", "Play":
		if sdkMethod(f, sel, "Animated") || sdkMethod(f, sel, "AnimatedColor") {
			return true
		}
		if f.info == nil {
			name := drawConstructor(f, sel.X)
			return name == "NewAnimated" || name == "NewAnimatedColor"
		}
	}
	return false
}

// A posted callback executes after painting. Its arguments are still evaluated
// here, as are immediately invoked closures.
func deferredDrawBody(f productionFile, lit *ast.FuncLit, parents []ast.Node) bool {
	return deferredDrawBodyWith(f, lit, parents, nil, nil)
}

func isContextPostExpr(f productionFile, expr ast.Expr) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Post" && drawContext(f, sel)
}

func deferredDrawBodyWith(
	f productionFile,
	lit *ast.FuncLit,
	parents []ast.Node,
	postParams map[any]bool,
	postFields map[*types.Var]bool,
) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		switch x := parents[i].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			if len(x.Args) == 0 || ast.Unparen(x.Args[len(x.Args)-1]) != lit {
				return false
			}
			fun := ast.Unparen(x.Fun)
			if sel, ok := fun.(*ast.SelectorExpr); ok {
				if (sel.Sel.Name == "Post" || sel.Sel.Name == "After") && drawContext(f, sel) {
					return true
				}
				if f.info != nil && len(postFields) > 0 {
					if s := f.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
						if fld, ok := s.Obj().(*types.Var); ok && postFields[fld] {
							return true
						}
					}
				}
			}
			if id, ok := fun.(*ast.Ident); ok && len(postParams) > 0 {
				if key := gateBinding(f, id); key != nil && postParams[key] {
					return true
				}
			}
			return false
		}
		break
	}
	return false
}

func isDefiningIdent(f productionFile, id *ast.Ident) bool {
	if id == nil {
		return false
	}
	if f.info != nil {
		return f.info.Defs[id] != nil
	}
	return id.Obj != nil && id.Obj.Pos() == id.Pos()
}

func collectMutatedBindings(f productionFile, root ast.Node) map[any]bool {
	if root == nil {
		return nil
	}
	mutated := map[any]bool{}
	mark := func(expr ast.Expr, onlyNonDef bool) {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok || id.Name == "_" {
			return
		}
		if onlyNonDef && isDefiningIdent(f, id) {
			return
		}
		if key := gateBinding(f, id); key != nil {
			mutated[key] = true
		}
	}
	for n := range ast.Preorder(root) {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			onlyNonDef := stmt.Tok == token.DEFINE
			for _, lhs := range stmt.Lhs {
				mark(lhs, onlyNonDef)
			}
		case *ast.IncDecStmt:
			mark(stmt.X, false)
		case *ast.RangeStmt:
			if stmt.Tok == token.ASSIGN {
				mark(stmt.Key, false)
				mark(stmt.Value, false)
			}
		case *ast.UnaryExpr:
			if stmt.Op == token.AND {
				mark(stmt.X, false)
			}
		}
	}
	return mutated
}

func unwrapGenericExpr(expr ast.Expr) ast.Expr {
	for expr != nil {
		expr = ast.Unparen(expr)
		switch x := expr.(type) {
		case *ast.IndexExpr:
			expr = x.X
		case *ast.IndexListExpr:
			expr = x.X
		default:
			return expr
		}
	}
	return nil
}

func resolveUnmodifiedAlias(f productionFile, expr ast.Expr, mutated map[any]bool) ast.Expr {
	for range 8 {
		cur := unwrapGenericExpr(expr)
		id, ok := cur.(*ast.Ident)
		if !ok {
			return cur
		}
		if key := gateBinding(f, id); key != nil && mutated[key] {
			return cur
		}
		val := syntaxBindingValue(id)
		if val == nil {
			return cur
		}
		expr = val
	}
	return unwrapGenericExpr(expr)
}

// collectContextPostFields returns unexported struct fields in pkgFiles whose
// non-nil assignments in the package are exclusively Context.Post method values.
func collectContextPostFields(pkgFiles map[string]productionFile) map[*types.Var]bool {
	assignedPost := map[*types.Var]bool{}
	assignedOther := map[*types.Var]bool{}
	record := func(f productionFile, fld *types.Var, rhs ast.Expr) {
		if fld == nil || !fld.IsField() {
			return
		}
		if fld.Exported() {
			assignedOther[fld] = true
			return
		}
		rhs = ast.Unparen(rhs)
		if id, ok := rhs.(*ast.Ident); ok && id.Name == "nil" {
			return
		}
		if isContextPostExpr(f, rhs) {
			assignedPost[fld] = true
		} else {
			assignedOther[fld] = true
		}
	}
	fieldFromExpr := func(f productionFile, expr ast.Expr) *types.Var {
		sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		if s := f.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
			fld, _ := s.Obj().(*types.Var)
			return fld
		}
		return nil
	}
	for _, f := range pkgFiles {
		if f.file == nil || f.info == nil {
			continue
		}
		for n := range ast.Preorder(f.file) {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				if len(stmt.Lhs) != len(stmt.Rhs) {
					for _, lhs := range stmt.Lhs {
						if fld := fieldFromExpr(f, lhs); fld != nil {
							assignedOther[fld] = true
						}
					}
					continue
				}
				for i, lhs := range stmt.Lhs {
					if fld := fieldFromExpr(f, lhs); fld != nil {
						record(f, fld, stmt.Rhs[i])
					}
				}
			case *ast.RangeStmt:
				if fld := fieldFromExpr(f, stmt.Key); fld != nil {
					assignedOther[fld] = true
				}
				if fld := fieldFromExpr(f, stmt.Value); fld != nil {
					assignedOther[fld] = true
				}
			case *ast.UnaryExpr:
				if stmt.Op == token.AND {
					if fld := fieldFromExpr(f, stmt.X); fld != nil {
						assignedOther[fld] = true
					}
				}
			case *ast.CompositeLit:
				hasKeyed := false
				for _, elt := range stmt.Elts {
					if _, ok := elt.(*ast.KeyValueExpr); ok {
						hasKeyed = true
						break
					}
				}
				if hasKeyed {
					for _, elt := range stmt.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						id, ok := ast.Unparen(kv.Key).(*ast.Ident)
						if !ok {
							continue
						}
						if fld, ok := f.info.Uses[id].(*types.Var); ok && fld.IsField() {
							record(f, fld, kv.Value)
						}
					}
					continue
				}
				if len(stmt.Elts) > 0 {
					if t := f.info.TypeOf(stmt); t != nil {
						u := types.Unalias(t)
						if ptr, ok := u.(*types.Pointer); ok {
							u = types.Unalias(ptr.Elem())
						}
						if st, ok := u.Underlying().(*types.Struct); ok {
							for i, elt := range stmt.Elts {
								if i < st.NumFields() {
									record(f, st.Field(i), elt)
								}
							}
						}
					}
				}
			}
		}
	}
	out := map[*types.Var]bool{}
	for fld := range assignedPost {
		if !assignedOther[fld] {
			out[fld] = true
		}
	}
	return out
}

func forwardedPostParams(
	callerFile productionFile,
	call *ast.CallExpr,
	callerPostParams map[any]bool,
	callerMutated map[any]bool,
	callee *pkgDrawHelper,
	calleeMutated map[any]bool,
) map[any]bool {
	if call == nil || callee == nil || callee.decl == nil || callee.decl.Type == nil || callee.decl.Type.Params == nil {
		return nil
	}
	var paramIdents []*ast.Ident
	for _, field := range callee.decl.Type.Params.List {
		_, isVariadic := field.Type.(*ast.Ellipsis)
		if len(field.Names) == 0 {
			paramIdents = append(paramIdents, nil)
			continue
		}
		for _, id := range field.Names {
			if isVariadic {
				paramIdents = append(paramIdents, nil)
			} else {
				paramIdents = append(paramIdents, id)
			}
		}
	}
	var out map[any]bool
	for i, arg := range call.Args {
		if i >= len(paramIdents) || paramIdents[i] == nil {
			break
		}
		resolvedArg := resolveUnmodifiedAlias(callerFile, arg, callerMutated)
		forwarded := isContextPostExpr(callerFile, resolvedArg)
		if !forwarded && len(callerPostParams) > 0 {
			if id, ok := ast.Unparen(resolvedArg).(*ast.Ident); ok {
				if key := gateBinding(callerFile, id); key != nil && callerPostParams[key] && !callerMutated[key] {
					forwarded = true
				}
			}
		}
		if forwarded {
			if key := gateBinding(callee.file, paramIdents[i]); key != nil && !calleeMutated[key] {
				if out == nil {
					out = map[any]bool{}
				}
				out[key] = true
			}
		}
	}
	return out
}

type drawProblem struct {
	relPath string
	pos     token.Pos
	message string
}

func drawCallProblems(f productionFile, lit *ast.FuncLit, call *ast.CallExpr, parents []ast.Node, checkCapturedValid bool) []string {
	var out []string
	switch gateMember(f, call.Fun, mygoUIImportPath) {
	case "OnFrame":
		return []string{"draw callback starts a frame loop"}
	case "Flush":
		return []string{"draw callback calls ui.Flush"}
	}
	if gateMember(f, call.Fun, paintutilImportPath) == "DisabledNow" {
		return []string{"draw callback calls paintutil.DisabledNow"}
	}
	if gateMember(f, call.Fun, modulePath+"/internal/uishared/mount") == "DisabledSync" {
		return []string{"draw callback calls mount.DisabledSync"}
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	name := sel.Sel.Name
	switch {
	case (name == "WriteClipboard" || name == "OpenURL" || name == "SetTheme") && drawContext(f, sel):
		out = append(out, "draw callback calls Context."+name)
	case drawReactiveWrite(f, sel):
		out = append(out, "draw callback writes reactive state via "+name)
	case drawAnimationWrite(f, sel):
		out = append(out, "draw callback changes animation via "+name)
	case name != "Valid" && sdkMethod(f, sel, "Element"):
		if name == "Focus" || name == "Repaint" {
			out = append(out, "draw callback calls Element."+name)
		}
		if checkCapturedValid && lit != nil {
			recv := drawReceiver(f, call, sel)
			key := drawBinding(f, recv)
			if pos := enclosingBindingPos(key.root); pos.IsValid() && pos < lit.Pos() && !validityGuard(f, call, parents, key) {
				out = append(out, "draw callback uses captured "+types.ExprString(recv)+"."+name+" without Valid")
			}
		}
	case eventField(name):
		if f.info != nil {
			if s := f.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
				if _, ok := s.Obj().Type().Underlying().(*types.Signature); ok {
					out = append(out, "draw callback calls option "+name)
				}
			}
		} else if field := syntaxStructField(sel); field != nil {
			if _, ok := syntaxDeclType(field.Type).(*ast.FuncType); ok {
				out = append(out, "draw callback calls option "+name)
			}
		}
	}
	return out
}

func drawCallbackHelpers(f productionFile, idx *pkgDrawFuncIndex, mutated map[any]bool) []*pkgDrawHelper {
	if idx == nil || f.file == nil {
		return nil
	}
	imports := f.importNames()
	var out []*pkgDrawHelper
	for n := range ast.Preorder(f.file) {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "Draw", "DrawOver", "DrawUnder":
		default:
			continue
		}
		for _, arg := range c.Args {
			resolved := resolveUnmodifiedAlias(f, arg, mutated)
			if _, isLit := resolved.(*ast.FuncLit); isLit {
				continue
			}
			h := idx.resolveExpr(f, resolved, mutated)
			if h == nil || h.decl == nil {
				continue
			}
			if f.info != nil {
				if !sdkMethod(f, sel, "Element") {
					continue
				}
			} else {
				fields := h.decl.Type.Params.List
				if len(fields) < 2 || !syntaxSDKType(fields[0].Type, imports, "Painter", 0) || !syntaxSDKType(fields[len(fields)-1].Type, imports, "Rect", 0) {
					continue
				}
				if !sdkMethod(f, sel, "Element") && knownSyntaxReceiver(sel.X) {
					continue
				}
			}
			out = append(out, h)
		}
	}
	return out
}

func packageDrawProblems(pkgFiles map[string]productionFile) []drawProblem {
	idx := buildPkgDrawFuncIndex(pkgFiles)
	postFields := collectContextPostFields(pkgFiles)
	relPaths := make([]string, 0, len(pkgFiles))
	pkgMutated := map[any]bool{}
	for rel, f := range pkgFiles {
		relPaths = append(relPaths, rel)
		if f.file != nil {
			for k := range collectMutatedBindings(f, f.file) {
				pkgMutated[k] = true
			}
		}
	}
	slices.Sort(relPaths)

	var out []drawProblem
	seenCall := map[*ast.CallExpr]bool{}
	bestDepth := map[*ast.FuncDecl]int{}
	inStack := map[*ast.FuncDecl]bool{}
	inLitStack := map[*ast.FuncLit]bool{}

	var scanBody func(curFile productionFile, relPath string, body *ast.BlockStmt, lit *ast.FuncLit, checkCapturedValid bool, depth int, via string, postParams map[any]bool)
	var scanHelper func(h *pkgDrawHelper, depth int, postParams map[any]bool)

	scanHelper = func(h *pkgDrawHelper, depth int, postParams map[any]bool) {
		if h == nil || h.decl == nil || h.decl.Body == nil || depth > maxDrawHelperDepth || inStack[h.decl] {
			return
		}
		if len(postParams) == 0 {
			if prev, ok := bestDepth[h.decl]; ok && prev <= depth {
				return
			}
			bestDepth[h.decl] = depth
		}
		inStack[h.decl] = true
		defer delete(inStack, h.decl)
		scanBody(h.file, h.relPath, h.decl.Body, nil, false, depth, h.displayName, postParams)
	}

	scanBody = func(curFile productionFile, relPath string, body *ast.BlockStmt, lit *ast.FuncLit, checkCapturedValid bool, depth int, via string, postParams map[any]bool) {
		if body == nil {
			return
		}
		ast.PreorderStack(body, nil, func(n ast.Node, parents []ast.Node) bool {
			if nested, ok := n.(*ast.FuncLit); ok && deferredDrawBodyWith(curFile, nested, parents, postParams, postFields) {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if !seenCall[call] {
				seenCall[call] = true
				for _, msg := range drawCallProblems(curFile, lit, call, parents, checkCapturedValid) {
					if via != "" {
						msg += " (via " + via + ")"
					}
					out = append(out, drawProblem{relPath: relPath, pos: call.Pos(), message: msg})
				}
			}
			if depth < maxDrawHelperDepth {
				if callee := idx.resolveCall(curFile, call, pkgMutated); callee != nil {
					nextPost := forwardedPostParams(curFile, call, postParams, pkgMutated, callee, pkgMutated)
					scanHelper(callee, depth+1, nextPost)
				} else if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
					if localLit, ok := resolveUnmodifiedAlias(curFile, id, pkgMutated).(*ast.FuncLit); ok && localLit != lit && !inLitStack[localLit] {
						inLitStack[localLit] = true
						scanBody(curFile, relPath, localLit.Body, localLit, false, depth+1, id.Name, nil)
						delete(inLitStack, localLit)
					}
				}
			}
			return true
		})
	}

	for _, relPath := range relPaths {
		f := pkgFiles[relPath]
		for _, lit := range drawCallbacks(f) {
			inLitStack[lit] = true
			scanBody(f, relPath, lit.Body, lit, true, 0, "", nil)
			delete(inLitStack, lit)
		}
		for _, helper := range drawCallbackHelpers(f, idx, pkgMutated) {
			scanHelper(helper, 0, nil)
		}
	}
	return out
}

func drawProblems(f productionFile) []string {
	problems := packageDrawProblems(map[string]productionFile{"fixture.go": f})
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = p.message
	}
	return out
}

func TestNoDrawBoundaryViolations(t *testing.T) {
	fset := productionFileSet(t)
	byPkg := map[string]map[string]productionFile{}
	for name, f := range libraryFiles(t) {
		if !isPublicRelPath(name) && !strings.HasPrefix(name, "internal/uishared/") {
			continue
		}
		pkg := path.Dir(name)
		if byPkg[pkg] == nil {
			byPkg[pkg] = map[string]productionFile{}
		}
		byPkg[pkg][name] = f
	}
	pkgs := make([]string, 0, len(byPkg))
	for pkg := range byPkg {
		pkgs = append(pkgs, pkg)
	}
	slices.Sort(pkgs)

	counts := map[string]int{}
	details := map[string][]string{}
	for _, pkg := range pkgs {
		for _, bad := range packageDrawProblems(byPkg[pkg]) {
			counts[pkg]++
			details[pkg] = append(details[pkg], fmt.Sprintf("%s %s", posLabel(fset, bad.relPath, bad.pos), bad.message))
		}
	}
	checkCountRatchet(t, ruleDrawBoundaryViolations, counts, details)
}

func TestDrawBoundaryFixtures(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
 type opts struct {OnPaint func()}
 type other struct{}
 func (other) Draw(func(*Painter,Rect)){}
 func f(c *Context, output, child Element, o opts, state *Signal[int], anim *Animated){
  other{}.Draw(func(*Painter,Rect){c.WriteClipboard("copy")})
  output.Draw(func(p *Painter, _ Rect){
   func(){c.WriteClipboard("copy")}()
   o.OnPaint()
   child.Bounds()
   if child.Valid(){child.Bounds()}
   if !child.Valid(){return}
   child.Bounds()
   child:=Element{}
   child.Bounds()
   p.RepaintNext()
   c.Post(func(){state.Set(1); anim.Stop(); o.OnPaint()})
  })
  paint := func(*Painter,Rect){
   state.Set(1)
   anim.Stop()
   if output.Valid(){output.Focus(); output.Repaint()}
  }
  output.DrawOver(paint)
  RichText(func(){Box().Draw(func(*Painter,Rect){OnFrame(func(Frame)bool{return false})})})
 }`, func(t *testing.T, f productionFile) {
		want := []string{
			"draw callback calls Context.WriteClipboard",
			"draw callback calls option OnPaint",
			"draw callback uses captured child.Bounds without Valid",
			"draw callback writes reactive state via Set",
			"draw callback changes animation via Stop",
			"draw callback calls Element.Focus",
			"draw callback calls Element.Repaint",
			"draw callback starts a frame loop",
		}
		if got := drawProblems(f); !slices.Equal(got, want) {
			t.Errorf("draw diagnostics = %v, want %v", got, want)
		}
	})
}

func TestDrawBoundaryHelpersAndSyncProbes(t *testing.T) {
	fixtureTracks(t, `import (
		sdk "github.com/egoist/mygo/ui"
		"github.com/mira-lake/mila-ui/internal/uishared/mount"
		"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	)
	func writeDeep(s *sdk.Signal[int]) {
		s.Set(2)
	}
	func paintHelper(s *sdk.Signal[int]) {
		writeDeep(s)
	}
	func paintDirect(p *sdk.Painter, _ sdk.Rect) {
		sdk.Flush()
	}
	func scheduleDeferred(s *sdk.Signal[int], enqueue func(func())) {
		enqueue(func() { s.Set(3) })
	}
	func build(c *sdk.Context, el sdk.Element, state *sdk.Signal[int]) {
		el.Draw(func(p *sdk.Painter, r sdk.Rect) {
			sdk.Flush()
			_ = paintutil.DisabledNow(el, el)
			_ = mount.DisabledSync(el, el)
			paintHelper(state)
			scheduleDeferred(state, c.Post)
			c.Post(func() {
				sdk.Flush()
				paintHelper(state)
			})
		})
		el.DrawOver(paintDirect)
	}`, func(t *testing.T, f productionFile) {
		got := drawProblems(f)
		joined := strings.Join(got, "\n")
		for _, want := range []string{
			"draw callback calls ui.Flush",
			"draw callback calls paintutil.DisabledNow",
			"draw callback calls mount.DisabledSync",
			"draw callback writes reactive state via Set",
		} {
			if !strings.Contains(joined, want) {
				t.Errorf("missing %q in diagnostics:\n%s", want, joined)
			}
		}
		if len(got) != 5 {
			t.Errorf("got %d diagnostics, want 5 (direct Flush + DisabledNow + DisabledSync + 2-hop Set + direct func-value Flush):\n%s", len(got), joined)
		}
	})
}

func TestDrawBoundaryNamedEntryAliasesGenericsAndMutatedPost(t *testing.T) {
	fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"

	func deepFlush() { sdk.Flush() }
	func hopOne() { deepFlush() }
	func paintTwoHops(_ *sdk.Painter, _ sdk.Rect) { hopOne() }

	func paintAliased(_ *sdk.Painter, _ sdk.Rect) { sdk.Flush() }

	func genericFlush[T any](_ T) { sdk.Flush() }

	type genPainter[T any] struct{}
	func (genPainter[T]) emit() { sdk.Flush() }

	func runSync(fn func()) { fn() }

	func mutatedParam(s *sdk.Signal[int], enqueue func(func())) {
		enqueue = runSync
		enqueue(func() { s.Set(1) })
	}

	func build(c *sdk.Context, el sdk.Element, state *sdk.Signal[int]) {
		el.Draw(paintTwoHops)
		alias := paintAliased
		el.DrawOver(alias)
		el.Draw(func(_ *sdk.Painter, _ sdk.Rect) {
			genericFlush[int](1)
			var gp genPainter[int]
			gp.emit()
			mutatedParam(state, c.Post)
		})
	}`, func(t *testing.T, f productionFile) {
		got := drawProblems(f)
		joined := strings.Join(got, "\n")
		for _, want := range []string{
			"(via deepFlush)",
			"(via paintAliased)",
			"(via genericFlush)",
			"(via genPainter.emit)",
			"(via mutatedParam)",
		} {
			if !strings.Contains(joined, want) {
				t.Errorf("missing %q in diagnostics:\n%s", want, joined)
			}
		}
		if len(got) != 5 {
			t.Errorf("got %d diagnostics, want 5:\n%s", len(got), joined)
		}
	})

	// Typed track also checks unkeyed struct literal and multi-return assignment
	// revoking Context.Post field exemptions.
	f := appearanceFixture(t, `import sdk "github.com/egoist/mygo/ui"
	type postBox struct { run func(func()) }
	type multiBox struct { run func(func()) }
	func syncRunner(fn func()) { fn() }
	func getRunner() (func(func()), bool) { return syncRunner, true }
	func (b *postBox) fire(s *sdk.Signal[int]) { b.run(func() { s.Set(2) }) }
	func (b *multiBox) fire(s *sdk.Signal[int]) { b.run(func() { s.Set(3) }) }
	func build(c *sdk.Context, el sdk.Element, state *sdk.Signal[int]) {
		okBox := postBox{run: c.Post}
		badUnkeyed := postBox{syncRunner}
		badMulti := multiBox{run: c.Post}
		badMulti.run, _ = getRunner()
		el.Draw(func(_ *sdk.Painter, _ sdk.Rect) {
			okBox.fire(state)
			badUnkeyed.fire(state)
			badMulti.fire(state)
		})
	}`)
	got := drawProblems(f)
	joined := strings.Join(got, "\n")
	for _, want := range []string{"(via postBox.fire)", "(via multiBox.fire)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in field-revocation diagnostics:\n%s", want, joined)
		}
	}
}

func TestDrawBoundaryValidity(t *testing.T) {
	fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"
	type pair struct { left, right sdk.Element }
	func build(out sdk.Element, items pair, other sdk.Element, enabled bool) {
		out.DrawOver(func(*sdk.Painter, sdk.Rect) {
			if items.left.Valid() && items.left.FocusVisible() {
				items.right.LayoutBounds()
			}
			if !other.Valid() || !other.FocusVisible() { return }
			sdk.Element.Bounds(other)
			if enabled || items.left.Valid() { items.left.Bounds() }
			if !sdk.Element.Valid(items.right) { return }
			sdk.Element.LayoutBounds(items.right)
		})
	}`, func(t *testing.T, f productionFile) {
		want := []string{
			"draw callback uses captured items.right.LayoutBounds without Valid",
			"draw callback uses captured items.left.Bounds without Valid",
		}
		if got := drawProblems(f); !slices.Equal(got, want) {
			t.Errorf("draw diagnostics = %v, want %v", got, want)
		}
	})
}

func TestDrawBoundaryReactiveBindings(t *testing.T) {
	fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"
	type local struct{}
	func(local) Set(int){}
	func(local) Post(run func()){run()}
	func render() {
		c := sdk.Current()
		s := sdk.NewSignal[int](0).OwnedWrite()
		a := sdk.NewAnimated(0, sdk.Animation{})
		sdk.Box().Draw(func(*sdk.Painter, sdk.Rect) {
			c.Post(func(){s.Set(1); a.Stop()})
			sdk.Current().After(0, func(){s.Notify()})
			local{}.Set(2)
			local{}.Post(func(){s.Update(func(n int) int {return n+1})})
			a.Jump(1)
		})
	}`, func(t *testing.T, f productionFile) {
		want := []string{
			"draw callback writes reactive state via Update",
			"draw callback changes animation via Jump",
		}
		if got := drawProblems(f); !slices.Equal(got, want) {
			t.Errorf("draw diagnostics = %v, want %v", got, want)
		}
	})
}

const (
	ruleDrawBoundaryViolations = "draw_boundary_violations"
	ruleDrawCallbackHotAlloc   = "draw_callback_hot_alloc"
	maxDrawHelperDepth         = 2
)

type selectorAccessPath struct {
	root   any
	fields []string
}

func extractAccessPath(f productionFile, expr ast.Expr) (selectorAccessPath, bool) {
	var fields []string
	cur := expr
	for cur != nil {
		cur = ast.Unparen(cur)
		switch e := cur.(type) {
		case *ast.SelectorExpr:
			fields = append(fields, e.Sel.Name)
			cur = e.X
		case *ast.StarExpr:
			cur = e.X
		case *ast.IndexExpr:
			fields = append(fields, "[]")
			cur = e.X
		default:
			root := gateBinding(f, cur)
			if root == nil {
				return selectorAccessPath{}, false
			}
			slices.Reverse(fields)
			return selectorAccessPath{root: root, fields: fields}, true
		}
	}
	return selectorAccessPath{}, false
}

func isAccessPathPrefix(assign, tested selectorAccessPath) bool {
	if assign.root == nil || assign.root != tested.root {
		return false
	}
	if len(assign.fields) > len(tested.fields) {
		return false
	}
	for i := range assign.fields {
		if assign.fields[i] != tested.fields[i] {
			return false
		}
	}
	return true
}

func isPersistentHelperRoot(f productionFile, fn *ast.FuncDecl, root any) bool {
	pos := enclosingBindingPos(root)
	if !pos.IsValid() {
		return false
	}
	if pos < fn.Pos() {
		return true
	}
	if fn.Body == nil || pos >= fn.Body.Pos() {
		return false
	}
	if v, ok := root.(*types.Var); ok && v.Type() != nil {
		switch types.Unalias(v.Type()).Underlying().(type) {
		case *types.Pointer, *types.Map, *types.Slice:
			return true
		}
		return false
	}
	// Syntax-only fallback: inspect receiver / pointer parameters of fn.
	checkList := func(list *ast.FieldList) bool {
		if list == nil {
			return false
		}
		for _, field := range list.List {
			isPtr := false
			switch ast.Unparen(field.Type).(type) {
			case *ast.StarExpr, *ast.MapType, *ast.ArrayType:
				isPtr = true
			}
			if !isPtr {
				continue
			}
			for _, id := range field.Names {
				if gateBinding(f, id) == root {
					return true
				}
			}
		}
		return false
	}
	return checkList(fn.Recv) || (fn.Type != nil && checkList(fn.Type.Params))
}

func collectTestedOuterPaths(f productionFile, isOuter func(any) bool, cond ast.Expr) []selectorAccessPath {
	var tested []selectorAccessPath
	recordIfOuter := func(expr ast.Expr) {
		p, ok := extractAccessPath(f, expr)
		if ok && isOuter(p.root) {
			tested = append(tested, p)
		}
	}
	var walkCond func(ast.Expr)
	walkCond = func(expr ast.Expr) {
		if expr == nil {
			return
		}
		switch x := ast.Unparen(expr).(type) {
		case *ast.BinaryExpr:
			switch x.Op {
			case token.LAND, token.LOR:
				walkCond(x.X)
				walkCond(x.Y)
			case token.NEQ, token.EQL:
				recordIfOuter(x.X)
				recordIfOuter(x.Y)
			}
		case *ast.UnaryExpr:
			if x.Op == token.NOT {
				recordIfOuter(x.X)
			}
		case *ast.SelectorExpr, *ast.Ident:
			recordIfOuter(x)
		}
	}
	walkCond(cond)
	return tested
}

func nodeUpdatesAnyTestedPath(f productionFile, root ast.Node, tested []selectorAccessPath) bool {
	if root == nil || len(tested) == 0 {
		return false
	}
	updated := false
	ast.Inspect(root, func(n ast.Node) bool {
		if updated {
			return false
		}
		// Do not let assignments inside nested closures turn an enclosing if into a cache guard.
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Tok != token.ASSIGN {
			return true
		}
		for _, lhs := range assign.Lhs {
			if lhsPath, ok := extractAccessPath(f, lhs); ok {
				for _, tp := range tested {
					if isAccessPathPrefix(lhsPath, tp) {
						updated = true
						return false
					}
				}
			}
		}
		return true
	})
	return updated
}

func isCacheGuardIf(f productionFile, isOuter func(any) bool, stmt *ast.IfStmt) bool {
	if stmt == nil || stmt.Cond == nil || stmt.Body == nil {
		return false
	}
	tested := collectTestedOuterPaths(f, isOuter, stmt.Cond)
	return nodeUpdatesAnyTestedPath(f, stmt.Body, tested)
}

func blockEndsWithReturn(block *ast.BlockStmt) bool {
	if block == nil || len(block.List) == 0 {
		return false
	}
	_, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)
	return ok
}

func isEarlyReturnCacheGuard(f productionFile, isOuter func(any) bool, block *ast.BlockStmt, stmtIdx int) bool {
	if block == nil || stmtIdx <= 0 {
		return false
	}
	for i := 0; i < stmtIdx; i++ {
		ifStmt, ok := block.List[i].(*ast.IfStmt)
		if !ok || ifStmt.Cond == nil || ifStmt.Else != nil || !blockEndsWithReturn(ifStmt.Body) {
			continue
		}
		tested := collectTestedOuterPaths(f, isOuter, ifStmt.Cond)
		if len(tested) == 0 {
			continue
		}
		for j := i + 1; j < len(block.List); j++ {
			if nodeUpdatesAnyTestedPath(f, block.List[j], tested) {
				return true
			}
		}
	}
	return false
}

func inCachedDrawGuard(f productionFile, stopNode ast.Node, isOuter func(any) bool, parents []ast.Node) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		if stmt, ok := parents[i].(*ast.IfStmt); ok {
			if i+1 < len(parents) && parents[i+1] == stmt.Body && isCacheGuardIf(f, isOuter, stmt) {
				return true
			}
		}
		if block, ok := parents[i].(*ast.BlockStmt); ok && i+1 < len(parents) {
			child := parents[i+1]
			for idx, s := range block.List {
				if s == child {
					if isEarlyReturnCacheGuard(f, isOuter, block, idx) {
						return true
					}
					break
				}
			}
		}
		if parents[i] == stopNode {
			break
		}
	}
	return false
}

func drawHotAllocKind(f productionFile, call *ast.CallExpr) string {
	if name := gateMember(f, call.Fun, "fmt"); strings.HasPrefix(name, "Sprint") {
		return "fmt." + name
	}
	if name := gateMember(f, call.Fun, "sort"); name != "" {
		return "sort." + name
	}
	switch name := gateMember(f, call.Fun, mygoUIImportPath); name {
	case "ShapeText", "ShapeRichText", "ShapeRichTextWith":
		return "ui." + name
	}
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		switch sel.Sel.Name {
		case "ShapeText", "ShapeRichText", "ShapeRichTextWith":
			if sdkMethod(f, sel, "Painter") || sdkMethod(f, sel, "Context") || drawContext(f, sel) {
				return sel.Sel.Name
			}
			if f.info == nil {
				return sel.Sel.Name
			}
		}
	}
	return ""
}

type pkgDrawHelper struct {
	file        productionFile
	relPath     string
	decl        *ast.FuncDecl
	displayName string
}

type pkgDrawFuncIndex struct {
	byObj    map[*types.Func]*pkgDrawHelper
	byName   map[string]*pkgDrawHelper
	byMethod map[string][]*pkgDrawHelper
}

func buildPkgDrawFuncIndex(pkgFiles map[string]productionFile) *pkgDrawFuncIndex {
	idx := &pkgDrawFuncIndex{
		byObj:    map[*types.Func]*pkgDrawHelper{},
		byName:   map[string]*pkgDrawHelper{},
		byMethod: map[string][]*pkgDrawHelper{},
	}
	relPaths := make([]string, 0, len(pkgFiles))
	for rel := range pkgFiles {
		relPaths = append(relPaths, rel)
	}
	slices.Sort(relPaths)
	for _, rel := range relPaths {
		f := pkgFiles[rel]
		if f.file == nil {
			continue
		}
		for _, decl := range f.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Name == nil || fn.Name.Name == "_" {
				continue
			}
			display := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				if rn := embeddedTypeName(fn.Recv.List[0].Type); rn != "" {
					display = rn + "." + fn.Name.Name
				}
			}
			h := &pkgDrawHelper{file: f, relPath: rel, decl: fn, displayName: display}
			if f.info != nil {
				if obj, ok := f.info.Defs[fn.Name].(*types.Func); ok {
					idx.byObj[obj] = h
				}
			}
			if fn.Recv == nil {
				idx.byName[fn.Name.Name] = h
			} else {
				idx.byMethod[fn.Name.Name] = append(idx.byMethod[fn.Name.Name], h)
			}
		}
	}
	return idx
}

func (idx *pkgDrawFuncIndex) resolveCall(f productionFile, call *ast.CallExpr, mutated map[any]bool) *pkgDrawHelper {
	if idx == nil || call == nil {
		return nil
	}
	return idx.resolveExpr(f, call.Fun, mutated)
}

func (idx *pkgDrawFuncIndex) resolveExpr(f productionFile, expr ast.Expr, mutated map[any]bool) *pkgDrawHelper {
	if idx == nil || expr == nil {
		return nil
	}
	fun := resolveUnmodifiedAlias(f, expr, mutated)
	if fun == nil {
		return nil
	}
	if f.info != nil {
		var target *types.Func
		switch fn := fun.(type) {
		case *ast.Ident:
			target, _ = f.info.Uses[fn].(*types.Func)
		case *ast.SelectorExpr:
			if sel := f.info.Selections[fn]; sel != nil {
				target, _ = sel.Obj().(*types.Func)
			} else {
				target, _ = f.info.Uses[fn.Sel].(*types.Func)
			}
		}
		if target != nil {
			return idx.byObj[target.Origin()]
		}
		return nil
	}
	switch fn := fun.(type) {
	case *ast.Ident:
		if fn.Obj != nil && fn.Obj.Kind != ast.Fun {
			return nil
		}
		return idx.byName[fn.Name]
	case *ast.SelectorExpr:
		if candidates := idx.byMethod[fn.Sel.Name]; len(candidates) == 1 {
			return candidates[0]
		}
	}
	return nil
}

func scanPackageDrawHotAllocs(pkgFiles map[string]productionFile, fset *token.FileSet) []string {
	idx := buildPkgDrawFuncIndex(pkgFiles)
	relPaths := make([]string, 0, len(pkgFiles))
	for rel := range pkgFiles {
		relPaths = append(relPaths, rel)
	}
	slices.Sort(relPaths)

	var hits []string
	seenCall := map[*ast.CallExpr]bool{}
	bestDepth := map[*ast.FuncDecl]int{}
	inStack := map[*ast.FuncDecl]bool{}

	var scanHelper func(h *pkgDrawHelper, depth int)
	scanHelper = func(h *pkgDrawHelper, depth int) {
		if h == nil || h.decl == nil || h.decl.Body == nil || depth > maxDrawHelperDepth || inStack[h.decl] {
			return
		}
		if prev, ok := bestDepth[h.decl]; ok && prev <= depth {
			return
		}
		bestDepth[h.decl] = depth
		inStack[h.decl] = true
		defer delete(inStack, h.decl)

		isOuter := func(root any) bool {
			return isPersistentHelperRoot(h.file, h.decl, root)
		}
		ast.PreorderStack(h.decl.Body, nil, func(n ast.Node, parents []ast.Node) bool {
			if nested, ok := n.(*ast.FuncLit); ok && deferredDrawBody(h.file, nested, parents) {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if kind := drawHotAllocKind(h.file, call); kind != "" {
				if !seenCall[call] && !inCachedDrawGuard(h.file, h.decl.Body, isOuter, parents) {
					seenCall[call] = true
					hits = append(hits, fmt.Sprintf("%s %s (via %s)", posLabel(fset, h.relPath, call.Pos()), kind, h.displayName))
				}
				return true
			}
			if depth < maxDrawHelperDepth {
				if callee := idx.resolveCall(h.file, call, nil); callee != nil && !inCachedDrawGuard(h.file, h.decl.Body, isOuter, parents) {
					scanHelper(callee, depth+1)
				}
			}
			return true
		})
	}

	for _, relPath := range relPaths {
		f := pkgFiles[relPath]
		for _, lit := range drawCallbacks(f) {
			isOuter := func(root any) bool {
				pos := enclosingBindingPos(root)
				return pos.IsValid() && pos < lit.Pos()
			}
			ast.PreorderStack(lit.Body, nil, func(n ast.Node, parents []ast.Node) bool {
				if nested, ok := n.(*ast.FuncLit); ok && deferredDrawBody(f, nested, parents) {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if kind := drawHotAllocKind(f, call); kind != "" {
					if !seenCall[call] && !inCachedDrawGuard(f, lit, isOuter, parents) {
						seenCall[call] = true
						hits = append(hits, fmt.Sprintf("%s %s", posLabel(fset, relPath, call.Pos()), kind))
					}
					return true
				}
				if callee := idx.resolveCall(f, call, nil); callee != nil && !inCachedDrawGuard(f, lit, isOuter, parents) {
					scanHelper(callee, 1)
				}
				return true
			})
		}
	}
	return hits
}

func scanDrawHotAllocs(f productionFile, fset *token.FileSet, relPath string) []string {
	return scanPackageDrawHotAllocs(map[string]productionFile{relPath: f}, fset)
}

// TestDrawCallbackHotAlloc ratchets uncached ShapeText / ShapeRichText*,
// fmt.Sprint*, and sort.* calls inside .Draw / .DrawOver / .DrawUnder callbacks
// (including 1-2 hops of direct same-package draw helpers) while permitting
// exact-path cache-miss refill guards (such as cached path measurement).
func TestDrawCallbackHotAlloc(t *testing.T) {
	fset := productionFileSet(t)
	files := libraryFiles(t)
	byPkg := map[string]map[string]productionFile{}
	for rel, f := range files {
		if isPublicRelPath(rel) || strings.HasPrefix(rel, "internal/uishared/") {
			pkg := path.Dir(rel)
			if byPkg[pkg] == nil {
				byPkg[pkg] = map[string]productionFile{}
			}
			byPkg[pkg][rel] = f
		}
	}
	pkgs := make([]string, 0, len(byPkg))
	for pkg := range byPkg {
		pkgs = append(pkgs, pkg)
	}
	slices.Sort(pkgs)

	counts := map[string]int{}
	details := map[string][]string{}
	for _, pkg := range pkgs {
		for _, detail := range scanPackageDrawHotAllocs(byPkg[pkg], fset) {
			counts[pkg]++
			details[pkg] = append(details[pkg], detail)
		}
	}
	checkCountRatchet(t, ruleDrawCallbackHotAlloc, counts, details)
}

func TestDrawCallbackHotAllocFixtures(t *testing.T) {
	fixtureTracks(t, `import (
	"fmt"
	"sort"
	s "github.com/egoist/mygo/style"
	sdk "github.com/egoist/mygo/ui"
)
type pathCache struct { text string; width float32; unrelated int }
func paintLeaf(p *sdk.Painter, text string) {
	_ = p.ShapeText(text, s.FontSize(12), 0)
}
func paintMid(p *sdk.Painter, text string) {
	paintLeaf(p, text)
}
func ensureCachedLayout(p *sdk.Painter, cache *pathCache, text string) {
	if cache.text == text {
		return
	}
	_ = p.ShapeText(text, s.FontSize(12), 0)
	cache.text = text
}
func falseEarlyReturnLayout(p *sdk.Painter, cache *pathCache, text string) {
	if cache.text == text {
		return
	}
	cache.unrelated = 1
	_ = p.ShapeText(text, s.FontSize(12), 0)
}
func cycleA(p *sdk.Painter, n int) {
	if n > 0 {
		cycleB(p, n-1)
	}
}
func cycleB(p *sdk.Painter, n int) {
	cycleA(p, n)
}
func render(c *sdk.Context, el sdk.Element, text string, xs []int) {
	var cache pathCache
	var frame int
	el.Draw(func(p *sdk.Painter, r sdk.Rect) {
		// Uncached direct & package-level shaping calls must be caught.
		_ = p.ShapeText(text, s.FontSize(12), r.W)
		_ = c.ShapeText(text, s.FontSize(12), r.W)
		_ = sdk.ShapeText(text, s.FontSize(12), r.W)
		_ = sdk.ShapeRichText([]sdk.Span{{Text: text}}, s.FontSize(12), r.W)
		_ = sdk.ShapeRichTextWith([]sdk.Span{{Text: text}}, s.FontSize(12), sdk.TextShape{Width: r.W})
		_ = fmt.Sprintf("%s", text)
		sort.Ints(xs)

		// False guard (tests cache.text but only writes unrelated field cache.unrelated) MUST be caught.
		if cache.text != text {
			cache.unrelated = 1
			_ = p.ShapeText(text, s.FontSize(12), 0)
		}

		// Monotonic frame counter (< 60 with frame++) is NOT a cache guard and MUST be caught.
		if frame < 60 {
			frame++
			_ = fmt.Sprint(frame)
		}

		// Two-hop direct draw helper calling uncached ShapeText MUST be caught.
		paintMid(p, text)
		// Early-return cache guard updating tested field is allowed; unrelated-field write MUST be caught.
		ensureCachedLayout(p, &cache, text)
		falseEarlyReturnLayout(p, &cache, text)
		// Mutually recursive helpers without hot allocs must terminate safely.
		cycleA(p, 1)

		// True cache-miss guard replacing the whole outer cache struct (descriptions/path.go pattern) is allowed.
		if cache.text != text || cache.width != r.W {
			measure := func(v string) float32 {
				return p.ShapeText(v, s.FontSize(12), 0).Width
			}
			_ = measure(text)
			_ = p.ShapeText(text, s.FontSize(12), 0)
			cache = pathCache{text: text, width: r.W}
		}

		// True cache-miss guard updating exact tested field is allowed.
		if cache.text != text {
			cache.text = text
			_ = sdk.ShapeText(text, s.FontSize(12), 0)
		}

		// Deferred callbacks posted out of paint are allowed.
		c.Post(func() {
			_ = fmt.Sprint(len(xs))
		})
	})
	el.DrawOver(func(p *sdk.Painter, r sdk.Rect) {
		_ = fmt.Sprint(r.W)
	})
}`, func(t *testing.T, f productionFile) {
		got := scanDrawHotAllocs(f, nil, "ui/sample/sample.go")
		// Expected 12 hits:
		// 1. p.ShapeText, 2. c.ShapeText, 3. ui.ShapeText, 4. ui.ShapeRichText,
		// 5. ui.ShapeRichTextWith, 6. fmt.Sprintf, 7. sort.Ints,
		// 8. false-guard p.ShapeText, 9. frame<60 fmt.Sprint,
		// 10. paintLeaf p.ShapeText (via 2-hop paintMid),
		// 11. falseEarlyReturnLayout p.ShapeText, 12. DrawOver fmt.Sprint.
		if len(got) != 12 {
			t.Errorf("draw hot allocs = %d (%v), want 12", len(got), got)
		}
	})

	// Multi-file package fixture: stage.go Draw callback calls paintLabels in paint.go.
	fset := token.NewFileSet()
	stageFile, err := parser.ParseFile(fset, "stage.go", `package sample
import sdk "github.com/egoist/mygo/ui"
func build(el sdk.Element) {
	el.Draw(func(p *sdk.Painter, r sdk.Rect) {
		p.Clip(r, 0, func() { paintLabels(p, "hi") })
	})
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	paintFile, err := parser.ParseFile(fset, "paint.go", `package sample
import (
	s "github.com/egoist/mygo/style"
	sdk "github.com/egoist/mygo/ui"
)
func paintLabels(p *sdk.Painter, text string) {
	_ = p.ShapeText(text, s.FontSize(12), 0)
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkgHits := scanPackageDrawHotAllocs(map[string]productionFile{
		"ui/sample/stage.go": newProductionFile(stageFile, nil),
		"ui/sample/paint.go": newProductionFile(paintFile, nil),
	}, fset)
	if len(pkgHits) != 1 || !strings.Contains(pkgHits[0], "ui/sample/paint.go") {
		t.Errorf("cross-file draw helper hits = %v, want 1 hit in ui/sample/paint.go", pkgHits)
	}

	// Syntax track also covers DrawUnder callbacks.
	underFile, err := parser.ParseFile(fset, "under.go", `package sample
import (
	"fmt"
	sdk "github.com/egoist/mygo/ui"
)
func drawUnder(el sdk.Element) {
	el.DrawUnder(func(p *sdk.Painter, r sdk.Rect) {
		_ = fmt.Sprint(r.W)
	})
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := scanDrawHotAllocs(newProductionFile(underFile, nil), fset, "ui/sample/under.go"); len(got) != 1 {
		t.Errorf("DrawUnder hot allocs = %d (%v), want 1", len(got), got)
	}
}
