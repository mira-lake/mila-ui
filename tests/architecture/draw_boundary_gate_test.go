package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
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
		case "Draw", "DrawOver":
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
	for i := len(parents) - 1; i >= 0; i-- {
		switch x := parents[i].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			return ok && (sel.Sel.Name == "Post" || sel.Sel.Name == "After") &&
				len(x.Args) != 0 && ast.Unparen(x.Args[len(x.Args)-1]) == lit && drawContext(f, sel)
		}
		break
	}
	return false
}

func drawProblems(f productionFile) []string {
	var out []string
	seen := map[*ast.CallExpr]bool{}
	for _, lit := range drawCallbacks(f) {
		ast.PreorderStack(lit.Body, nil, func(n ast.Node, parents []ast.Node) bool {
			if nested, ok := n.(*ast.FuncLit); ok && deferredDrawBody(f, nested, parents) {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok || seen[call] {
				return true
			}
			seen[call] = true
			if gateMember(f, call.Fun, mygoUIImportPath) == "OnFrame" {
				out = append(out, "draw callback starts a frame loop")
				return true
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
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
				recv := drawReceiver(f, call, sel)
				key := drawBinding(f, recv)
				if pos := enclosingBindingPos(key.root); pos.IsValid() && pos < lit.Pos() && !validityGuard(f, n, parents, key) {
					out = append(out, "draw callback uses captured "+types.ExprString(recv)+"."+name+" without Valid")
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
			return true
		})
	}
	return out
}

func TestNoDrawBoundaryViolations(t *testing.T) {
	for name, f := range libraryFiles(t) {
		if !strings.HasPrefix(name, "ui/") && !strings.HasPrefix(name, "internal/uishared/") {
			continue
		}
		for _, bad := range drawProblems(f) {
			t.Errorf("%s: %s", name, bad)
		}
	}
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
