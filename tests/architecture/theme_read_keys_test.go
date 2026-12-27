package architecture_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/printer"
	"go/scanner"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// A site has a statement key for paint and a separate slice of downstream
// uses for identity checks. Coordinates are diagnostic only.
type readSite struct {
	info      *types.Info
	file      *ast.File
	names     map[types.Object]string
	facts     strings.Builder
	nextLocal int
}

func (s *readSite) bindParams(sig *types.Signature, prefix string) {
	if sig.Recv() != nil {
		s.names[sig.Recv()] = prefix + "recv"
	}
	for i := range sig.Params().Len() {
		s.names[sig.Params().At(i)] = fmt.Sprintf("%sp%d", prefix, i)
	}
}

func (s *readSite) identifier(id *ast.Ident) string {
	obj := s.info.ObjectOf(id)
	if obj == nil {
		return id.Name
	}
	if pkg, ok := obj.(*types.PkgName); ok {
		fmt.Fprintln(&s.facts, pkg.Imported().Path())
		return pkg.Imported().Name()
	}
	if obj.Pkg() == nil {
		return id.Name
	}
	if c, ok := obj.(*types.Const); ok {
		fmt.Fprintln(&s.facts, c.Val().ExactString())
	}
	if obj.Parent() == obj.Pkg().Scope() {
		fmt.Fprintln(&s.facts, obj.Pkg().Path())
		if v, ok := obj.(*types.Var); ok {
			s.packageValues(v)
		}
		return obj.Name()
	}
	if v, ok := obj.(*types.Var); ok && v.IsField() {
		return id.Name
	}
	if obj.Parent() == nil {
		return id.Name
	}
	if s.names[obj] == "" {
		s.names[obj] = fmt.Sprintf("v%d", s.nextLocal)
		s.nextLocal++
	}
	fmt.Fprintln(&s.facts, obj.Type())
	return s.names[obj]
}

// InitOrder includes declarations in sibling files. The static-weight
// scanner also recognizes variables assigned constants in a function.
func (s *readSite) packageValues(v *types.Var) {
	for _, init := range s.info.InitOrder {
		if len(init.Lhs) == 1 && init.Lhs[0] == v {
			if value := s.info.Types[init.Rhs].Value; value != nil {
				fmt.Fprintln(&s.facts, value.ExactString())
			}
			break
		}
	}
	for n := range ast.Preorder(s.file) {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN {
			gatePairsAt(a, func(lhs, rhs ast.Expr) {
				if value := s.info.Types[rhs].Value; value != nil && exprObject(lhs, s.info) == v {
					fmt.Fprintln(&s.facts, value.ExactString())
				}
			})
		}
	}
}

// Match printed identifiers to their bindings in lexical order. Never edit
// the shared syntax tree, or replace names inside literals and field names.
func (s *readSite) syntax(node ast.Node) string {
	if node == nil {
		return ""
	}
	var b bytes.Buffer
	cfg := printer.Config{Mode: printer.RawFormat}
	if err := cfg.Fprint(&b, token.NewFileSet(), node); err != nil {
		panic(err)
	}
	if s.info == nil {
		return b.String()
	}
	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, b.Len())
	scan.Init(file, b.Bytes(), nil, 0)
	var out strings.Builder
	start := 0
	for n := range ast.Preorder(node) {
		id, ok := n.(*ast.Ident)
		if !ok {
			continue
		}
		for {
			pos, tok, lit := scan.Scan()
			if tok == token.EOF || tok == token.IDENT && lit != id.Name {
				panic("theme read syntax lost identifier " + id.Name)
			}
			if tok == token.IDENT {
				i := file.Offset(pos)
				out.Write(b.Bytes()[start:i])
				out.WriteString(s.identifier(id))
				start = i + len(lit)
				break
			}
		}
	}
	out.Write(b.Bytes()[start:])
	return out.String()
}

type closureSite struct {
	label   string
	binding ast.Expr
}

func closureBinding(info *types.Info, parents []ast.Node) closureSite {
	for i, p := range slices.Backward(parents[:len(parents)-1]) {
		child := parents[i+1]
		switch x := p.(type) {
		case *ast.AssignStmt:
			for j, rhs := range x.Rhs {
				if rhs == child {
					return closureSite{types.ExprString(x.Lhs[j]), x.Lhs[j]}
				}
			}
		case *ast.ValueSpec:
			for j, rhs := range x.Values {
				if rhs == child {
					return closureSite{x.Names[j].Name, x.Names[j]}
				}
			}
		case *ast.KeyValueExpr:
			return closureSite{label: types.ExprString(x.Key)}
		case *ast.CallExpr:
			if child == x.Fun {
				return closureSite{label: "invoke"}
			}
			callee := types.ExprString(x.Fun)
			if info != nil {
				if fn, ok := calledObject(x.Fun, info).(*types.Func); ok {
					callee = fn.FullName()
				}
			}
			for j, arg := range x.Args {
				if arg == child {
					return closureSite{label: fmt.Sprintf("%s[%d]", callee, j)}
				}
			}
		case ast.Stmt:
			return closureSite{label: fmt.Sprintf("%T", x)}
		}
	}
	return closureSite{label: "func"}
}

func readStatement(path []ast.Node, keyValue bool) ast.Node {
	for _, n := range slices.Backward(path) {
		if _, ok := n.(*ast.KeyValueExpr); keyValue && ok {
			return n
		}
		if _, ok := n.(ast.Stmt); ok {
			return n
		}
	}
	return nil
}

func newThemeRead(f productionFile, fs *token.FileSet, file, rule, kind string, node ast.Node) themeRead {
	pos := token.Position{}
	if fs != nil {
		pos = fs.Position(node.Pos())
	}
	r := themeRead{key: readKey{file: file, rule: rule, kind: kind}, node: node, line: pos.Line, column: pos.Column}
	s := readSite{info: f.info, file: f.file, names: make(map[types.Object]string)}
	var ancestors []ast.Node
	ast.PreorderStack(f.file, nil, func(n ast.Node, stack []ast.Node) bool {
		if n == node {
			ancestors = append(slices.Clone(stack), n)
			return false
		}
		return n.Pos() <= node.Pos() && node.End() <= n.End()
	})
	var fn *ast.FuncDecl
	depth := 0
	for i, n := range ancestors {
		switch x := n.(type) {
		case *ast.FuncDecl:
			fn = x
			r.key.function = x.Name.Name
			if x.Recv != nil {
				r.key.function = types.ExprString(x.Recv.List[0].Type) + "." + x.Name.Name
			}
			if f.info != nil {
				s.bindParams(f.info.Defs[x.Name].Type().(*types.Signature), "")
			}
		case *ast.FuncLit:
			depth++
			r.key.function += "/" + closureBinding(f.info, ancestors[:i+1]).label
			if f.info != nil {
				s.bindParams(f.info.TypeOf(x).(*types.Signature), fmt.Sprintf("c%d_", depth))
			}
		}
	}
	expr := node
	if sw, ok := node.(*ast.SwitchStmt); ok {
		expr = sw.Tag
	}
	r.key.expression = s.syntax(expr)
	if fn == nil || f.info == nil {
		return r
	}
	identity := rule == ruleComponentAppearanceBranch && !strings.HasPrefix(file, recipePackage+"/")
	stmt := readStatement(ancestors, identity)
	ordinal := 0
	for n := range ast.Preorder(stmt) {
		if n == node {
			break
		}
		ordinal++
	}
	text := s.syntax(stmt)
	r.key.use = fmt.Sprintf("%x/%d", s.digest(text), ordinal)
	if identity {
		r.key.flow = s.identityFlow(fn, stmt, readStatement(ancestors, false))
	}
	return r
}

func (s *readSite) digest(text string) []byte {
	sum := sha256.Sum256([]byte(text + "\x00" + s.facts.String()))
	s.facts.Reset()
	return sum[:12]
}

// Track uses by object, including captures by nested functions, address
// escapes and copies into other locals. A keyed field writes the enclosing
// assignment's destination without granting the rest of the literal.
func (s *readSite) identityFlow(fn *ast.FuncDecl, site, owner ast.Node) string {
	uses := make(map[types.Object][]ast.Node)
	captures := make(map[ast.Node][]closureSite)
	ast.PreorderStack(fn.Body, nil, func(n ast.Node, parents []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := s.info.Uses[id].(*types.Var)
		if !ok || v.IsField() {
			return false
		}
		stmt := readStatement(parents, false)
		if a, ok := stmt.(*ast.AssignStmt); ok && (a.Tok == token.ASSIGN || a.Tok == token.DEFINE) && slices.Contains(a.Lhs, ast.Expr(id)) {
			return false
		}
		uses[v] = append(uses[v], stmt)
		if _, seen := captures[stmt]; !seen {
			captures[stmt] = nil
			for i, parent := range parents {
				if _, ok := parent.(*ast.FuncLit); ok && !(parent.Pos() <= site.Pos() && site.End() <= parent.End()) {
					captures[stmt] = append(captures[stmt], closureBinding(s.info, parents[:i+1]))
				}
			}
		}
		return false
	})
	seen := map[ast.Node]bool{owner: true}
	pending := []ast.Node{owner}
	track := func(e ast.Expr) {
		obj := referenceRoot(e, s.info)
		for _, stmt := range uses[obj] {
			if !seen[stmt] && !(owner.Pos() <= stmt.Pos() && stmt.End() <= owner.End()) {
				seen[stmt] = true
				pending = append(pending, stmt)
			}
		}
	}
	var flow strings.Builder
	for len(pending) > 0 {
		current := pending[0]
		pending = pending[1:]
		if current != owner {
			fmt.Fprintln(&flow, s.syntax(current))
			// A closure can hand the captured value to a later caller.
			for _, capture := range captures[current] {
				if capture.binding != nil {
					fmt.Fprintln(&flow, s.syntax(capture.binding))
					track(capture.binding)
				} else {
					fmt.Fprintln(&flow, capture.label)
				}
			}
		}
		for n := range ast.Preorder(current) {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					track(lhs)
				}
			case *ast.ValueSpec:
				for _, id := range x.Names {
					track(id)
				}
			case *ast.IncDecStmt:
				track(x.X)
			}
		}
	}
	if site != owner {
		// Ignore sibling fields in a direct literal. A call wrapping the
		// literal is itself a consumer and must retain its approved callee.
		sink := owner
		if a, ok := owner.(*ast.AssignStmt); ok && len(a.Rhs) == 1 && len(a.Lhs) == 1 {
			if _, literal := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit); literal {
				sink = a.Lhs[0]
			}
		}
		fmt.Fprintln(&flow, s.syntax(sink))
	}
	if flow.Len() == 0 {
		return ""
	}
	return fmt.Sprintf("%x", s.digest(flow.String()))
}
