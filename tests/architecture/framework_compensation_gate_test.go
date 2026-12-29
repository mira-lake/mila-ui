package architecture_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"
	"testing"
)

const (
	ruleManualWatchDiffBoilerplate = "manual_watch_diff_boilerplate"
	ruleEventHandlerFlush          = "event_handler_flush"
	ruleAtomicIdentityCounter      = "atomic_identity_counter"
	ruleDisabledProbeNow           = "disabled_probe_now"

	readersImportPath   = modulePath + "/internal/uishared/readers"
	paintutilImportPath = modulePath + "/internal/uishared/paintutil"
)

// TestFrameworkCompensationGates enforces ratchets on temporary framework
// compensation patterns across ui/*, x/*, internal/uishared/*, and (for
// package-level atomic identity counters) internal/uikernel/*:
//   - manual_watch_diff_boilerplate: hand-rolled WatchUint64 rev++ / Effect outer-state diffing instead of readers.WatchSnapshot / paintutil.RepaintOn.
//   - event_handler_flush: explicit ui.Flush() calls.
//   - atomic_identity_counter: package-level atomic.Uint64 / atomic.Int64 identity/sequence counters in ui/*, x/*, internal/uishared/*, and internal/uikernel/* (per-instance struct fields and function-local atomics are excluded).
//   - disabled_probe_now: paintutil.DisabledNow() calls.
func TestFrameworkCompensationGates(t *testing.T) {
	fset := productionFileSet(t)
	files := productionFiles(t)
	paths := make([]string, 0, len(files))
	for rel := range files {
		if isPublicRelPath(rel) || strings.HasPrefix(rel, "internal/uishared/") || strings.HasPrefix(rel, "internal/uikernel/") {
			paths = append(paths, rel)
		}
	}
	slices.Sort(paths)

	watchCounts, watchDetails := map[string]int{}, map[string][]string{}
	flushCounts, flushDetails := map[string]int{}, map[string][]string{}
	atomicCounts, atomicDetails := map[string]int{}, map[string][]string{}
	disabledCounts, disabledDetails := map[string]int{}, map[string][]string{}

	for _, rel := range paths {
		f := files[rel]
		pkg := path.Dir(rel)
		if isPublicRelPath(rel) || strings.HasPrefix(rel, "internal/uishared/") {
			for _, d := range scanManualWatchDiffBoilerplate(f, fset, rel) {
				watchCounts[pkg]++
				watchDetails[pkg] = append(watchDetails[pkg], d)
			}
			for _, d := range scanEventHandlerFlush(f, fset, rel) {
				flushCounts[pkg]++
				flushDetails[pkg] = append(flushDetails[pkg], d)
			}
			for _, d := range scanDisabledProbeNow(f, fset, rel) {
				disabledCounts[pkg]++
				disabledDetails[pkg] = append(disabledDetails[pkg], d)
			}
		}
		for _, d := range scanAtomicIdentityCounters(f, fset, rel) {
			atomicCounts[pkg]++
			atomicDetails[pkg] = append(atomicDetails[pkg], d)
		}
	}

	t.Run(ruleManualWatchDiffBoilerplate, func(t *testing.T) {
		checkCountRatchet(t, ruleManualWatchDiffBoilerplate, watchCounts, watchDetails)
	})
	t.Run(ruleEventHandlerFlush, func(t *testing.T) {
		// Mount must settle nested release batches before checking the
		// target and settle writes from a successful check before dispatch.
		// Send button target callbacks can queue an action change. Its
		// keyboard path bypasses native clicks, so the captured generation
		// needs one flush before committing either action.
		checkCountRatchet(t, ruleEventHandlerFlush, flushCounts, flushDetails)
	})
	t.Run(ruleAtomicIdentityCounter, func(t *testing.T) {
		checkCountRatchet(t, ruleAtomicIdentityCounter, atomicCounts, atomicDetails)
	})
	t.Run(ruleDisabledProbeNow, func(t *testing.T) {
		checkCountRatchet(t, ruleDisabledProbeNow, disabledCounts, disabledDetails)
	})
}

type outerStateSlot struct {
	root   any
	fields string
}

func isOuterStateExpr(f productionFile, lit *ast.FuncLit, expr ast.Expr) (outerStateSlot, bool) {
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
		default:
			id, ok := cur.(*ast.Ident)
			if !ok || id.Name == "_" {
				return outerStateSlot{}, false
			}
			key := gateBinding(f, id)
			if key == nil {
				return outerStateSlot{}, false
			}
			pos := enclosingBindingPos(key)
			if !pos.IsValid() || pos >= lit.Pos() {
				return outerStateSlot{}, false
			}
			if f.info != nil {
				if _, isVar := key.(*types.Var); !isVar {
					return outerStateSlot{}, false
				}
			} else if obj, ok := key.(*ast.Object); ok && obj.Kind != ast.Var {
				return outerStateSlot{}, false
			}
			slices.Reverse(fields)
			return outerStateSlot{root: key, fields: strings.Join(fields, ".")}, true
		}
	}
	return outerStateSlot{}, false
}

func outerSlotAssigned(assigned map[outerStateSlot]bool, slot outerStateSlot) bool {
	if assigned[slot] {
		return true
	}
	if slot.fields != "" && assigned[outerStateSlot{root: slot.root}] {
		return true
	}
	return false
}

func isConstantLikeExpr(f productionFile, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if f.info != nil {
		if tv, ok := f.info.Types[expr]; ok && (tv.Value != nil || tv.IsNil()) {
			return true
		}
	}
	switch x := expr.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		if x.Name == "nil" || x.Name == "true" || x.Name == "false" {
			return true
		}
		if x.Obj != nil && x.Obj.Kind == ast.Con {
			return true
		}
	case *ast.UnaryExpr:
		return isConstantLikeExpr(f, x.X)
	}
	return false
}

func isWatchUint64ManualDiff(f productionFile, lit *ast.FuncLit) bool {
	if lit == nil || lit.Body == nil {
		return false
	}
	// Collect outer variables/struct fields incremented (rev++, st.rev += 1) and assigned.
	incOuter := map[outerStateSlot]bool{}
	assignedOuter := map[outerStateSlot]bool{}
	for n := range ast.Preorder(lit.Body) {
		switch s := n.(type) {
		case *ast.IncDecStmt:
			if s.Tok == token.INC {
				if key, ok := isOuterStateExpr(f, lit, s.X); ok {
					incOuter[key] = true
				}
			}
		case *ast.AssignStmt:
			if s.Tok == token.ADD_ASSIGN && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
				if key, ok := isOuterStateExpr(f, lit, s.Lhs[0]); ok {
					if v := gateValue(f, s.Rhs[0]); v != nil && v.Kind() == constant.Int {
						incOuter[key] = true
					} else if bl, ok := ast.Unparen(s.Rhs[0]).(*ast.BasicLit); ok && bl.Kind == token.INT {
						incOuter[key] = true
					}
				}
			}
			if s.Tok == token.ASSIGN {
				for _, lhs := range s.Lhs {
					if key, ok := isOuterStateExpr(f, lit, lhs); ok {
						assignedOuter[key] = true
					}
				}
			}
		}
	}
	if len(incOuter) == 0 || len(assignedOuter) == 0 {
		return false
	}
	// Look for a comparison against an outer-assigned state slot (not just the counter).
	for n := range ast.Preorder(lit.Body) {
		bin, ok := n.(*ast.BinaryExpr)
		if !ok || (bin.Op != token.EQL && bin.Op != token.NEQ) {
			continue
		}
		for _, side := range [2]ast.Expr{bin.X, bin.Y} {
			if key, ok := isOuterStateExpr(f, lit, side); ok && outerSlotAssigned(assignedOuter, key) && !incOuter[key] {
				return true
			}
		}
	}
	return false
}

func isEffectManualDiff(f productionFile, lit *ast.FuncLit) bool {
	if lit == nil || lit.Body == nil {
		return false
	}
	assignedOuter := map[outerStateSlot]bool{}
	initFlagOuter := map[outerStateSlot]bool{}
	for n := range ast.Preorder(lit.Body) {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Tok != token.ASSIGN {
			continue
		}
		for i, lhs := range assign.Lhs {
			key, ok := isOuterStateExpr(f, lit, lhs)
			if !ok {
				continue
			}
			assignedOuter[key] = true
			if i < len(assign.Rhs) {
				if id, ok := ast.Unparen(assign.Rhs[i]).(*ast.Ident); ok && id.Name == "true" {
					initFlagOuter[key] = true
				}
			}
		}
	}
	if len(assignedOuter) == 0 {
		return false
	}

	// Inspect each top-level or nested if statement inside the Effect callback
	// (skipping nested closures) for manual diffing against outer variables/struct fields.
	matched := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if matched {
			return false
		}
		if nested, ok := n.(*ast.FuncLit); ok && nested != lit {
			return false
		}
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || ifStmt.Cond == nil {
			return true
		}
		diffedOuter := map[outerStateSlot]bool{}
		hasInitGuard := false
		for cn := range ast.Preorder(ifStmt.Cond) {
			switch x := cn.(type) {
			case *ast.BinaryExpr:
				if x.Op != token.EQL && x.Op != token.NEQ {
					continue
				}
				if key, ok := isOuterStateExpr(f, lit, x.X); ok && outerSlotAssigned(assignedOuter, key) && !isConstantLikeExpr(f, x.Y) {
					diffedOuter[key] = true
				}
				if key, ok := isOuterStateExpr(f, lit, x.Y); ok && outerSlotAssigned(assignedOuter, key) && !isConstantLikeExpr(f, x.X) {
					diffedOuter[key] = true
				}
			case *ast.Ident, *ast.SelectorExpr:
				if key, ok := isOuterStateExpr(f, lit, x.(ast.Expr)); ok && initFlagOuter[key] {
					hasInitGuard = true
				}
			}
		}
		if len(diffedOuter) >= 2 || (len(diffedOuter) >= 1 && hasInitGuard) {
			matched = true
			return false
		}
		return true
	})
	return matched
}

func resolveFuncLitArg(expr ast.Expr) *ast.FuncLit {
	expr = ast.Unparen(expr)
	if lit, ok := expr.(*ast.FuncLit); ok {
		return lit
	}
	if id, ok := expr.(*ast.Ident); ok {
		if lit, ok := ast.Unparen(syntaxBindingValue(id)).(*ast.FuncLit); ok {
			return lit
		}
	}
	return nil
}

func fileImportsPath(f productionFile, target string) bool {
	for _, imp := range f.importNames() {
		if imp == target {
			return true
		}
	}
	return false
}

func scanManualWatchDiffBoilerplate(f productionFile, fset *token.FileSet, relPath string) []string {
	if f.file == nil || relPath == "internal/uishared/readers/readers.go" {
		return nil
	}
	hasReaders := fileImportsPath(f, readersImportPath)
	hasUI := fileImportsPath(f, mygoUIImportPath)
	if !hasReaders && !hasUI {
		return nil
	}
	var hits []string
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			continue
		}
		if hasReaders && gateMember(f, call.Fun, readersImportPath) == "WatchUint64" {
			if lit := resolveFuncLitArg(call.Args[0]); isWatchUint64ManualDiff(f, lit) {
				hits = append(hits, fmt.Sprintf("%s WatchUint64(manual diff)", posLabel(fset, relPath, call.Pos())))
			}
			continue
		}
		if hasUI && gateMember(f, call.Fun, mygoUIImportPath) == "Effect" {
			if lit := resolveFuncLitArg(call.Args[0]); isEffectManualDiff(f, lit) {
				hits = append(hits, fmt.Sprintf("%s Effect(manual diff)", posLabel(fset, relPath, call.Pos())))
			}
		}
	}
	return hits
}

func scanEventHandlerFlush(f productionFile, fset *token.FileSet, relPath string) []string {
	if f.file == nil || !fileImportsPath(f, mygoUIImportPath) {
		return nil
	}
	flushFn := appearanceAliases(f, func(e ast.Expr) bool {
		return gateMember(f, e, mygoUIImportPath) == "Flush"
	})
	var hits []string
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		if flushFn(call.Fun) {
			hits = append(hits, fmt.Sprintf("%s ui.Flush", posLabel(fset, relPath, call.Pos())))
		}
	}
	return hits
}

func isAtomicCounterType(f productionFile, expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	if f.info != nil {
		typ := f.info.TypeOf(expr)
		if typ != nil {
			if ptr, ok := types.Unalias(typ).(*types.Pointer); ok {
				typ = ptr.Elem()
			}
			if namedType(typ, "sync/atomic", "Uint64") {
				return "atomic.Uint64"
			}
			if namedType(typ, "sync/atomic", "Int64") {
				return "atomic.Int64"
			}
		}
		return ""
	}
	unwrapped := ast.Unparen(expr)
	if ptr, ok := unwrapped.(*ast.StarExpr); ok {
		unwrapped = ast.Unparen(ptr.X)
	}
	if unary, ok := unwrapped.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		unwrapped = ast.Unparen(unary.X)
	}
	if cl, ok := unwrapped.(*ast.CompositeLit); ok {
		unwrapped = ast.Unparen(cl.Type)
	}
	if call, ok := unwrapped.(*ast.CallExpr); ok && len(call.Args) == 1 {
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && id.Name == "new" && id.Obj == nil {
			unwrapped = ast.Unparen(call.Args[0])
		}
	}
	switch gateMember(f, unwrapped, "sync/atomic") {
	case "Uint64":
		return "atomic.Uint64"
	case "Int64":
		return "atomic.Int64"
	}
	return ""
}

// scanAtomicIdentityCounters flags package-level atomic.Uint64 and atomic.Int64
// variables used to mint process-global IDs/tokens/sequences. Per-instance
// struct fields and function-local atomics are intentionally excluded.
func scanAtomicIdentityCounters(f productionFile, fset *token.FileSet, relPath string) []string {
	if f.file == nil || !fileImportsPath(f, "sync/atomic") {
		return nil
	}
	var hits []string
	for _, decl := range f.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if vs.Type != nil {
				if kind := isAtomicCounterType(f, vs.Type); kind != "" {
					for _, id := range vs.Names {
						hits = append(hits, fmt.Sprintf("%s var %s %s", posLabel(fset, relPath, id.Pos()), id.Name, kind))
					}
				}
				continue
			}
			for i, rhs := range vs.Values {
				if kind := isAtomicCounterType(f, rhs); kind != "" {
					name := "_"
					if i < len(vs.Names) {
						name = vs.Names[i].Name
					}
					hits = append(hits, fmt.Sprintf("%s var %s %s", posLabel(fset, relPath, rhs.Pos()), name, kind))
				}
			}
		}
	}
	return hits
}

func scanDisabledProbeNow(f productionFile, fset *token.FileSet, relPath string) []string {
	if f.file == nil || !fileImportsPath(f, paintutilImportPath) {
		return nil
	}
	probeFn := appearanceAliases(f, func(e ast.Expr) bool {
		return gateMember(f, e, paintutilImportPath) == "DisabledNow"
	})
	var hits []string
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		if probeFn(call.Fun) {
			hits = append(hits, fmt.Sprintf("%s paintutil.DisabledNow", posLabel(fset, relPath, call.Pos())))
		}
	}
	return hits
}
