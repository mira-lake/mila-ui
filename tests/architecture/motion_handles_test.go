package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Within a method family, the receiver denotes the same owner. Locals and
// arguments keep their identity even when they have identical field types.
type motionSlot struct {
	root any
	path string
}

type motionCall struct {
	method *types.Func
	pos    token.Pos
}

type motionReferences map[motionSlot][]token.Pos

func (index motionIndex) receiver(f productionFile, decl *ast.FuncDecl) {
	if decl.Recv == nil || len(decl.Recv.List[0].Names) != 1 {
		return
	}
	field := decl.Recv.List[0]
	key := gateBinding(f, field.Names[0])
	if f.info != nil {
		typ := f.info.TypeOf(field.Type)
		if ptr, ok := typ.(*types.Pointer); ok {
			typ = ptr.Elem()
		}
		if named, ok := typ.(*types.Named); ok {
			index.receivers[key] = named.Obj()
		}
		return
	}
	typ := field.Type
	if ptr, ok := typ.(*ast.StarExpr); ok {
		typ = ptr.X
	}
	if owner := gateBinding(f, typ); owner != nil {
		index.receivers[key] = owner
	}
}

func (index motionIndex) slot(f productionFile, expr ast.Expr) motionSlot {
	path := ""
	for range 32 {
		switch x := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			path = "." + x.Sel.Name + path
			expr = x.X
		case *ast.StarExpr:
			expr = x.X
		case *ast.Ident:
			// A local pointer to the receiver's nested state shares its fields.
			source := syntaxBindingValue(x)
			if addr, ok := source.(*ast.UnaryExpr); ok && addr.Op == token.AND {
				if _, ok := addr.X.(*ast.SelectorExpr); ok {
					expr = addr.X
					continue
				}
			}
			if field, ok := source.(*ast.SelectorExpr); ok && f.info != nil {
				if _, ptr := f.info.TypeOf(field).(*types.Pointer); ptr {
					expr = field
					continue
				}
			}
			key := gateBinding(f, x)
			if owner := index.receivers[key]; owner != nil {
				key = owner
			}
			if key != nil && x.Name != "_" {
				return motionSlot{key, path}
			}
			return motionSlot{}
		default:
			return motionSlot{}
		}
	}
	return motionSlot{}
}

// A helper can stop a field of its own receiver. Attribute that stop to
// the instance on which the helper is actually called, not to every local
// variable of the receiver type.
func (index motionIndex) helperUses(f productionFile, target ast.Expr, refs motionReferences) []token.Pos {
	sel, ok := ast.Unparen(target).(*ast.SelectorExpr)
	if !ok || f.info == nil {
		return nil
	}
	var uses []token.Pos
	for _, call := range index.calls[index.slot(f, sel.X)] {
		body := index.bodies[call.method]
		if body == nil {
			continue
		}
		receiver := call.method.Signature().Recv()
		field := motionSlot{index.receivers[receiver], "." + sel.Sel.Name}
		for _, pos := range refs[field] {
			if pos >= body.Pos() && pos < body.End() {
				uses = append(uses, call.pos)
				break
			}
		}
	}
	return uses
}

// If a request is stored by pointer, ranging over that same collection
// and cancelling every request releases the handle on the stored object.
func (index motionIndex) collectionCleanup(f productionFile, block *ast.BlockStmt, target ast.Expr, refs motionReferences) bool {
	sel, ok := ast.Unparen(target).(*ast.SelectorExpr)
	if !ok || f.info == nil {
		return false
	}
	if _, ptr := f.info.TypeOf(sel.X).(*types.Pointer); !ptr {
		return false
	}
	for _, stmt := range block.List {
		as, ok := stmt.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 || as.Pos() > target.Pos() || index.slot(f, as.Rhs[0]) != index.slot(f, sel.X) {
			continue
		}
		dst, ok := as.Lhs[0].(*ast.IndexExpr)
		if !ok {
			continue
		}
		for _, item := range index.ranges[index.slot(f, dst.X)] {
			if len(refs[motionSlot{item, "." + sel.Sel.Name}]) != 0 {
				return true
			}
		}
	}
	return false
}

// Start on a disposed FrameLoop is a no-op. The fallback after this
// guard only replaces a stopped loop.
func (index motionIndex) returnsIfRunning(f productionFile, stmt ast.Stmt, key motionSlot) bool {
	guard, ok := stmt.(*ast.IfStmt)
	if !ok || len(guard.Body.List) != 1 {
		return false
	}
	if _, ok := guard.Body.List[0].(*ast.ReturnStmt); !ok {
		return false
	}
	call, ok := guard.Cond.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel := gateSelector(call.Fun, "Running")
	return sel != nil && sdkMethod(f, sel, "FrameLoop") && index.slot(f, sel.X) == key
}

// A statement before acquisition can only cancel the old handle. Calls
// inside a later callback, however, read the slot when the callback runs.
// Registering a method value captures its receiver, not the field it stops.
func motionReadsNow(f productionFile, stmt ast.Stmt, pos token.Pos) bool {
	if pos < stmt.Pos() || pos >= stmt.End() {
		return false
	}
	now := true
	ast.Inspect(stmt, func(n ast.Node) bool {
		if n == nil || !now || pos < n.Pos() || pos >= n.End() {
			return false
		}
		switch v := n.(type) {
		case *ast.FuncLit:
			now = false
		case *ast.CallExpr:
			if f.info != nil && len(v.Args) == 1 && v.Args[0].Pos() == pos && gateMember(f, v.Fun, mygoUIImportPath) == "OnCleanup" {
				if _, ok := calledObject(v.Args[0], f.info).(*types.Func); ok {
					now = false
				}
			}
		}
		return now
	})
	return now
}

// Only the current value can be stopped. If the same block overwrites a
// handle, its cleanup (or a copy retained for cleanup) must precede the
// overwrite. A write inside a later callback is not an immediate overwrite.
func (index motionIndex) owns(f productionFile, target ast.Expr, parents []ast.Node, refs motionReferences) bool {
	key := index.slot(f, target)
	uses := refs[key]
	if len(uses) == 0 {
		uses = index.helperUses(f, target, refs)
	}
	if key.root == nil {
		return false
	}
	for i := len(parents) - 1; i >= 0; i-- {
		block, ok := parents[i].(*ast.BlockStmt)
		if !ok {
			continue
		}
		for _, stmt := range block.List {
			if stmt.Pos() <= target.Pos() {
				if stmt.End() < target.Pos() {
					for i := len(uses) - 1; i >= 0; i-- {
						if motionReadsNow(f, stmt, uses[i]) {
							uses = append(uses[:i:i], uses[i+1:]...)
						}
					}
				}
				continue
			}
			if index.returnsIfRunning(f, stmt, key) {
				break
			}
			assign, ok := stmt.(*ast.AssignStmt)
			if !ok {
				continue
			}
			for _, lhs := range assign.Lhs {
				if index.slot(f, lhs) != key {
					continue
				}
				for _, use := range uses {
					if use > target.Pos() && use < stmt.Pos() {
						return true
					}
				}
				return false
			}
		}
		return len(uses) > 0 || index.collectionCleanup(f, block, target, refs)
	}
	return len(uses) > 0
}

// A stop routine may copy the function before clearing its slot.
func (index motionIndex) recordCancel(f productionFile, owner ast.Expr) {
	if owner == nil {
		return
	}
	if f.info != nil {
		switch obj := calledObject(owner, f.info).(type) {
		case *types.Func:
			if sel, ok := ast.Unparen(owner).(*ast.SelectorExpr); ok && obj.Signature().Recv() != nil && obj.Pkg() != nil && obj.Pkg().Name() == f.file.Name.Name {
				if key := index.slot(f, sel.X); key.root != nil {
					index.calls[key] = append(index.calls[key], motionCall{obj.Origin(), sel.Pos()})
				}
			}
			return
		case *types.Var:
		default:
			return
		}
	}
	for range 16 {
		key := index.slot(f, owner)
		if key.root == nil {
			return
		}
		index.cancels[key] = append(index.cancels[key], owner.Pos())
		id, ok := ast.Unparen(owner).(*ast.Ident)
		if !ok || index.written[gateBinding(f, id)] {
			return
		}
		owner = syntaxBindingValue(id)
	}
}
