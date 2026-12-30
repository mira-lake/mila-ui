package architecture_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

const (
	rulePublicSnippetTypecheck   = "public_snippet_typecheck"
	rulePublicPackageTriadParity = "public_package_triad_parity"
)

type rawDocFence struct {
	index int
	src   string
}

func extractRawGoFences(text string) []rawDocFence {
	var out []rawDocFence
	var code strings.Builder
	var fence string
	var goBlock bool
	idx := 0
	for line := range strings.Lines(text) {
		m := documentFence.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		switch {
		case fence == "" && (m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`"))):
		case fence == "":
			info := strings.Fields(m[2])
			fence, goBlock = m[1], len(info) > 0 && info[0] == "go"
		case m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
			if goBlock {
				idx++
				out = append(out, rawDocFence{index: idx, src: code.String()})
				code.Reset()
			}
			fence = ""
		case goBlock:
			code.WriteString(line)
		}
	}
	if fence != "" && goBlock {
		idx++
		out = append(out, rawDocFence{index: idx, src: code.String()})
	}
	return out
}

var snippetPackageClause = regexp.MustCompile(`(?m)^\s*package\s+[A-Za-z_][A-Za-z0-9_]*\b`)

func parseGoSnippetStrict(src string) (*ast.File, error) {
	normalized := normalizePlaceholderDots(src)
	fset := token.NewFileSet()
	if snippetPackageClause.MatchString(normalized) {
		return parser.ParseFile(fset, "", normalized, 0)
	}
	const header = "package snippet\n"
	if file, err := parser.ParseFile(fset, "", header+normalized, 0); err == nil {
		return file, nil
	}
	file, err := parser.ParseFile(fset, "", header+"func _() {\n"+normalized+"\n}\n", 0)
	if err == nil {
		return file, nil
	}
	// Preserve partial parse when explicit imports or top-level functions are present.
	if decls, declErr := parser.ParseFile(fset, "", header+normalized, 0); decls != nil && (len(decls.Imports) > 0 || slices.ContainsFunc(decls.Decls, func(d ast.Decl) bool {
		_, isFunc := d.(*ast.FuncDecl)
		return isFunc
	})) {
		return decls, declErr
	}
	return file, err
}

func snippetReferencesPublicPackage(file *ast.File, imports documentImports, idx *publicUITypeIndex) bool {
	if file == nil {
		return false
	}
	for _, impPath := range imports.paths {
		if isPublicImportPath(impPath) {
			return true
		}
	}
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		if found {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !sel.Sel.IsExported() {
			return true
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || id.Obj != nil {
			return true
		}
		if impPath, ok := imports.paths[id.Name]; ok {
			if isPublicImportPath(impPath) {
				found = true
				return false
			}
			return true
		}
		if len(imports.paths) == 0 && len(idx.byName[id.Name]) > 0 {
			found = true
			return false
		}
		return true
	})
	return found
}

type snippetTypeChecker struct {
	idx             *publicUITypeIndex
	imports         documentImports
	explicitImports bool
	resolvedImports map[string]*types.Package
	localTypes      map[string]bool
	scopes          []map[string]types.Type
	constScopes     []map[string]constant.Value
	loc             string
	seenErr         map[string]bool
	errs            []string
}

func newSnippetTypeChecker(loc string, imports documentImports, explicitImports bool, idx *publicUITypeIndex) *snippetTypeChecker {
	sc := &snippetTypeChecker{
		idx:             idx,
		imports:         imports,
		explicitImports: explicitImports,
		resolvedImports: map[string]*types.Package{},
		localTypes:      map[string]bool{},
		scopes:          []map[string]types.Type{{}},
		constScopes:     []map[string]constant.Value{{}},
		loc:             loc,
		seenErr:         map[string]bool{},
	}
	for alias, impPath := range imports.paths {
		if pkg := sc.lookupImportPackage(impPath); pkg != nil {
			sc.resolvedImports[alias] = pkg
		}
	}
	return sc
}

func (sc *snippetTypeChecker) lookupImportPackage(impPath string) *types.Package {
	if rel, ok := strings.CutPrefix(impPath, modulePath+"/"); ok {
		return sc.idx.byPath[rel]
	}
	switch impPath {
	case "github.com/egoist/mygo/ui":
		return sc.idx.externalPkgs["ui"]
	case "github.com/egoist/mygo/style":
		return sc.idx.externalPkgs["style"]
	case "github.com/egoist/mygo/ui/editor":
		return sc.idx.externalPkgs["editor"]
	}
	return nil
}

func (sc *snippetTypeChecker) addErr(msg string) {
	full := sc.loc + ": " + msg
	if !sc.seenErr[full] {
		sc.seenErr[full] = true
		sc.errs = append(sc.errs, full)
	}
}

func (sc *snippetTypeChecker) pushScope() {
	sc.scopes = append(sc.scopes, map[string]types.Type{})
	sc.constScopes = append(sc.constScopes, map[string]constant.Value{})
}

func (sc *snippetTypeChecker) popScope() {
	if len(sc.scopes) > 1 {
		sc.scopes = sc.scopes[:len(sc.scopes)-1]
	}
	if len(sc.constScopes) > 1 {
		sc.constScopes = sc.constScopes[:len(sc.constScopes)-1]
	}
}

func (sc *snippetTypeChecker) defineVar(name string, typ types.Type) {
	if name == "" || name == "_" {
		return
	}
	sc.scopes[len(sc.scopes)-1][name] = typ
	delete(sc.constScopes[len(sc.constScopes)-1], name)
}

func (sc *snippetTypeChecker) defineConst(name string, typ types.Type, val constant.Value) {
	if name == "" || name == "_" {
		return
	}
	sc.scopes[len(sc.scopes)-1][name] = typ
	if val != nil && val.Kind() != constant.Unknown {
		sc.constScopes[len(sc.constScopes)-1][name] = val
	}
}

func isNumericConstKind(k constant.Kind) bool {
	return k == constant.Int || k == constant.Float || k == constant.Complex
}

func isZeroNumericConst(v constant.Value) bool {
	if v == nil {
		return false
	}
	switch v.Kind() {
	case constant.Int, constant.Float:
		return constant.Sign(v) == 0
	case constant.Complex:
		return constant.Sign(constant.Real(v)) == 0 && constant.Sign(constant.Imag(v)) == 0
	default:
		return false
	}
}

func (sc *snippetTypeChecker) lookupConst(name string) constant.Value {
	for i := len(sc.scopes) - 1; i >= 0; i-- {
		if _, exists := sc.scopes[i][name]; exists {
			return sc.constScopes[i][name]
		}
	}
	return nil
}

func (sc *snippetTypeChecker) evalConst(expr ast.Expr) constant.Value {
	if expr == nil {
		return nil
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		v := constant.MakeFromLiteral(e.Value, e.Kind, 0)
		if v.Kind() == constant.Unknown {
			return nil
		}
		return v
	case *ast.Ident:
		if v := sc.lookupConst(e.Name); v != nil {
			return v
		}
		if _, isVar := sc.lookupVar(e.Name); isVar {
			return nil
		}
		switch e.Name {
		case "true":
			return constant.MakeBool(true)
		case "false":
			return constant.MakeBool(false)
		}
		return nil
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(e.X).(*ast.Ident); ok {
			if pkg := sc.resolvePackageIdent(id.Name); pkg != nil {
				if c, ok := pkg.Scope().Lookup(e.Sel.Name).(*types.Const); ok && c.Exported() {
					return c.Val()
				}
			}
		}
		return nil
	case *ast.UnaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.NOT, token.XOR:
			v := sc.evalConst(e.X)
			if v == nil || v.Kind() == constant.Unknown {
				return nil
			}
			if e.Op == token.NOT && v.Kind() != constant.Bool {
				return nil
			}
			if e.Op == token.XOR && v.Kind() != constant.Int {
				return nil
			}
			if (e.Op == token.ADD || e.Op == token.SUB) && v.Kind() != constant.Int && v.Kind() != constant.Float && v.Kind() != constant.Complex {
				return nil
			}
			return constant.UnaryOp(e.Op, v, 0)
		}
		return nil
	case *ast.BinaryExpr:
		lv := sc.evalConst(e.X)
		rv := sc.evalConst(e.Y)
		if lv == nil || rv == nil || lv.Kind() == constant.Unknown || rv.Kind() == constant.Unknown {
			return nil
		}
		switch e.Op {
		case token.SHL, token.SHR:
			if lv.Kind() != constant.Int || rv.Kind() != constant.Int {
				return nil
			}
			if shift, ok := constant.Uint64Val(rv); ok && shift <= 256 {
				return constant.Shift(lv, e.Op, uint(shift))
			}
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT:
			if e.Op == token.ADD && lv.Kind() == constant.String && rv.Kind() == constant.String {
				return constant.BinaryOp(lv, e.Op, rv)
			}
			if !isNumericConstKind(lv.Kind()) || !isNumericConstKind(rv.Kind()) {
				return nil
			}
			if (e.Op == token.REM || e.Op == token.AND || e.Op == token.OR || e.Op == token.XOR || e.Op == token.AND_NOT) &&
				(lv.Kind() != constant.Int || rv.Kind() != constant.Int) {
				return nil
			}
			if (e.Op == token.QUO || e.Op == token.REM) && isZeroNumericConst(rv) {
				return nil
			}
			op := e.Op
			if op == token.QUO && lv.Kind() == constant.Int && rv.Kind() == constant.Int {
				op = token.QUO_ASSIGN
			}
			return constant.BinaryOp(lv, op, rv)
		}
	}
	return nil
}

func (sc *snippetTypeChecker) lookupVar(name string) (types.Type, bool) {
	for i := len(sc.scopes) - 1; i >= 0; i-- {
		if typ, ok := sc.scopes[i][name]; ok {
			return typ, true
		}
	}
	return nil, false
}

func (sc *snippetTypeChecker) resolvePackageIdent(name string) *types.Package {
	if _, isLocal := sc.lookupVar(name); isLocal || sc.localTypes[name] {
		return nil
	}
	if pkg, ok := sc.resolvedImports[name]; ok {
		return pkg
	}
	if _, imported := sc.imports.paths[name]; imported {
		return nil
	}
	if sc.explicitImports || sc.imports.hasLibrary {
		return nil
	}
	if paths := sc.idx.byName[name]; len(paths) == 1 {
		return sc.idx.byPath[paths[0]]
	}
	if ext := sc.idx.externalPkgs[name]; ext != nil {
		return ext
	}
	return nil
}

func (sc *snippetTypeChecker) checkFile(file *ast.File) {
	// Pre-register top-level type declarations so local types shadow packages.
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					sc.localTypes[ts.Name.Name] = true
				}
			}
		}
	}
	for _, decl := range file.Decls {
		sc.checkDecl(decl)
	}
}

func (sc *snippetTypeChecker) checkDecl(decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.GenDecl:
		switch d.Tok {
		case token.VAR, token.CONST:
			for _, spec := range d.Specs {
				vs := spec.(*ast.ValueSpec)
				var declType types.Type
				if vs.Type != nil {
					declType = sc.resolveTypeExpr(vs.Type)
				}
				for i, id := range vs.Names {
					t := declType
					var cval constant.Value
					if i < len(vs.Values) {
						valType := sc.checkExpr(vs.Values[i], declType)
						cval = sc.evalConst(vs.Values[i])
						if declType != nil && !isSnippetAssignableVal(valType, cval, declType) {
							sc.addErr(fmt.Sprintf("cannot use %s as %s in variable %s", snippetTypeString(valType), snippetTypeString(declType), id.Name))
						}
						if t == nil {
							if d.Tok == token.CONST {
								t = valType
							} else {
								t = defaultAssignedType(valType)
							}
						}
					}
					if d.Tok == token.CONST {
						sc.defineConst(id.Name, t, cval)
					} else {
						sc.defineVar(id.Name, t)
					}
				}
			}
		case token.TYPE:
			for _, spec := range d.Specs {
				ts := spec.(*ast.TypeSpec)
				sc.localTypes[ts.Name.Name] = true
				sc.resolveTypeExpr(ts.Type)
			}
		}
	case *ast.FuncDecl:
		sc.pushScope()
		sc.bindFieldList(d.Recv)
		if d.Type != nil {
			sc.bindFieldList(d.Type.Params)
			sc.bindFieldList(d.Type.Results)
		}
		if d.Body != nil {
			sc.checkBlock(d.Body)
		}
		sc.popScope()
	}
}

func (sc *snippetTypeChecker) bindFieldList(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		t := sc.resolveTypeExpr(field.Type)
		for _, id := range field.Names {
			sc.defineVar(id.Name, t)
		}
	}
}

func (sc *snippetTypeChecker) checkBlock(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	sc.pushScope()
	defer sc.popScope()
	for _, stmt := range block.List {
		sc.checkStmt(stmt)
	}
}

func (sc *snippetTypeChecker) checkStmt(stmt ast.Stmt) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		sc.checkBlock(s)
	case *ast.DeclStmt:
		sc.checkDecl(s.Decl)
	case *ast.ExprStmt:
		sc.checkExpr(s.X, nil)
	case *ast.ReturnStmt:
		for _, res := range s.Results {
			sc.checkExpr(res, nil)
		}
	case *ast.DeferStmt:
		sc.checkExpr(s.Call, nil)
	case *ast.GoStmt:
		sc.checkExpr(s.Call, nil)
	case *ast.AssignStmt:
		rhsTypes := make([]types.Type, len(s.Rhs))
		for i, rhs := range s.Rhs {
			rhsTypes[i] = sc.checkExpr(rhs, nil)
		}
		for i, lhs := range s.Lhs {
			var rhsT types.Type
			if len(s.Lhs) == len(s.Rhs) {
				rhsT = rhsTypes[i]
			} else if len(s.Rhs) == 1 {
				if tup, ok := rhsTypes[0].(*types.Tuple); ok && i < tup.Len() {
					rhsT = tup.At(i).Type()
				}
			}
			if id, ok := ast.Unparen(lhs).(*ast.Ident); ok && s.Tok == token.DEFINE {
				sc.defineVar(id.Name, defaultAssignedType(rhsT))
				continue
			}
			lhsT := sc.checkExpr(lhs, nil)
			var rhsVal constant.Value
			if len(s.Lhs) == len(s.Rhs) {
				rhsVal = sc.evalConst(s.Rhs[i])
			}
			if s.Tok == token.ASSIGN && lhsT != nil && rhsT != nil && !isSnippetAssignableVal(rhsT, rhsVal, lhsT) {
				sc.addErr(fmt.Sprintf("cannot assign %s to %s", snippetTypeString(rhsT), snippetTypeString(lhsT)))
			}
		}
	case *ast.IfStmt:
		sc.pushScope()
		if s.Init != nil {
			sc.checkStmt(s.Init)
		}
		sc.checkExpr(s.Cond, nil)
		sc.checkBlock(s.Body)
		if s.Else != nil {
			sc.checkStmt(s.Else)
		}
		sc.popScope()
	case *ast.ForStmt:
		sc.pushScope()
		if s.Init != nil {
			sc.checkStmt(s.Init)
		}
		sc.checkExpr(s.Cond, nil)
		if s.Post != nil {
			sc.checkStmt(s.Post)
		}
		sc.checkBlock(s.Body)
		sc.popScope()
	case *ast.RangeStmt:
		sc.pushScope()
		rangeType := sc.checkExpr(s.X, nil)
		var elemType types.Type
		if rangeType != nil {
			switch u := unwrapExportedType(rangeType).Underlying().(type) {
			case *types.Slice:
				elemType = u.Elem()
			case *types.Array:
				elemType = u.Elem()
			case *types.Map:
				elemType = u.Elem()
			}
		}
		if s.Tok == token.DEFINE {
			if id, ok := s.Key.(*ast.Ident); ok {
				sc.defineVar(id.Name, nil)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				sc.defineVar(id.Name, elemType)
			}
		}
		sc.checkBlock(s.Body)
		sc.popScope()
	case *ast.SwitchStmt:
		sc.pushScope()
		if s.Init != nil {
			sc.checkStmt(s.Init)
		}
		tagType := sc.checkExpr(s.Tag, nil)
		if s.Body != nil {
			for _, item := range s.Body.List {
				cc, ok := item.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, e := range cc.List {
					sc.checkExpr(e, tagType)
				}
				for _, bs := range cc.Body {
					sc.checkStmt(bs)
				}
			}
		}
		sc.popScope()
	case *ast.SelectStmt:
		if s.Body != nil {
			for _, item := range s.Body.List {
				cc, ok := item.(*ast.CommClause)
				if !ok {
					continue
				}
				sc.checkStmt(cc.Comm)
				for _, bs := range cc.Body {
					sc.checkStmt(bs)
				}
			}
		}
	case *ast.SendStmt:
		sc.checkExpr(s.Chan, nil)
		sc.checkExpr(s.Value, nil)
	case *ast.IncDecStmt:
		sc.checkExpr(s.X, nil)
	case *ast.LabeledStmt:
		sc.checkStmt(s.Stmt)
	}
}

func (sc *snippetTypeChecker) resolveTypeExpr(expr ast.Expr) types.Type {
	if expr == nil {
		return nil
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if sc.localTypes[e.Name] {
			return nil
		}
		if obj := types.Universe.Lookup(e.Name); obj != nil {
			if tn, ok := obj.(*types.TypeName); ok {
				return tn.Type()
			}
		}
		return nil
	case *ast.StarExpr:
		if elem := sc.resolveTypeExpr(e.X); elem != nil {
			return types.NewPointer(elem)
		}
		return nil
	case *ast.ArrayType:
		elem := sc.resolveTypeExpr(e.Elt)
		if e.Len == nil {
			if elem != nil {
				return types.NewSlice(elem)
			}
			return nil
		}
		sc.checkExpr(e.Len, nil)
		if elem != nil {
			if bl, ok := ast.Unparen(e.Len).(*ast.BasicLit); ok && bl.Kind == token.INT {
				if n, err := strconv.ParseInt(bl.Value, 0, 64); err == nil && n >= 0 {
					return types.NewArray(elem, n)
				}
			}
		}
		return nil
	case *ast.MapType:
		k := sc.resolveTypeExpr(e.Key)
		v := sc.resolveTypeExpr(e.Value)
		if k != nil && v != nil {
			return types.NewMap(k, v)
		}
		return nil
	case *ast.ChanType:
		elem := sc.resolveTypeExpr(e.Value)
		if elem == nil {
			return nil
		}
		dir := types.SendRecv
		if e.Dir == ast.SEND {
			dir = types.SendOnly
		} else if e.Dir == ast.RECV {
			dir = types.RecvOnly
		}
		return types.NewChan(dir, elem)
	case *ast.IndexExpr:
		base := sc.resolveTypeExpr(e.X)
		arg := sc.resolveTypeExpr(e.Index)
		return instantiateGeneric(base, []types.Type{arg})
	case *ast.IndexListExpr:
		base := sc.resolveTypeExpr(e.X)
		args := make([]types.Type, len(e.Indices))
		for i, idx := range e.Indices {
			args[i] = sc.resolveTypeExpr(idx)
		}
		return instantiateGeneric(base, args)
	case *ast.SelectorExpr:
		obj, typ := sc.resolveSelector(e)
		if tn, ok := obj.(*types.TypeName); ok {
			return tn.Type()
		}
		return typ
	case *ast.FuncType:
		if sig := sc.resolveFuncSignature(e); sig != nil {
			return sig
		}
		return nil
	case *ast.StructType:
		if e.Fields != nil {
			for _, field := range e.Fields.List {
				sc.resolveTypeExpr(field.Type)
			}
		}
		return nil
	case *ast.InterfaceType:
		if e.Methods == nil || len(e.Methods.List) == 0 {
			return types.Universe.Lookup("any").Type()
		}
		return nil
	default:
		return nil
	}
}

func (sc *snippetTypeChecker) resolveFuncSignature(ft *ast.FuncType) *types.Signature {
	if ft == nil {
		return nil
	}
	resolveTuple := func(list *ast.FieldList, allowVariadic bool) (*types.Tuple, bool, bool) {
		if list == nil || len(list.List) == 0 {
			return nil, false, true
		}
		var vars []*types.Var
		variadic := false
		complete := true
		for fi, field := range list.List {
			ftExpr := field.Type
			isVariadicField := false
			if allowVariadic && fi == len(list.List)-1 {
				if ell, ok := ftExpr.(*ast.Ellipsis); ok {
					isVariadicField = true
					variadic = true
					ftExpr = ell.Elt
				}
			}
			t := sc.resolveTypeExpr(ftExpr)
			if t == nil {
				complete = false
				continue
			}
			if isVariadicField {
				t = types.NewSlice(t)
			}
			if len(field.Names) == 0 {
				vars = append(vars, types.NewVar(token.NoPos, nil, "", t))
				continue
			}
			for _, id := range field.Names {
				vars = append(vars, types.NewVar(token.NoPos, nil, id.Name, t))
			}
		}
		if !complete {
			return nil, variadic, false
		}
		return types.NewTuple(vars...), variadic, true
	}
	params, variadic, okP := resolveTuple(ft.Params, true)
	results, _, okR := resolveTuple(ft.Results, false)
	if !okP || !okR {
		return nil
	}
	return types.NewSignatureType(nil, nil, nil, params, results, variadic)
}

func instantiateGeneric(base types.Type, args []types.Type) types.Type {
	if base == nil || len(args) == 0 {
		return base
	}
	concrete := make([]types.Type, len(args))
	for i, arg := range args {
		if arg == nil {
			return base
		}
		d := defaultAssignedType(arg)
		if d == nil {
			return base
		}
		concrete[i] = d
	}
	if alias, ok := base.(*types.Alias); ok {
		if alias.TypeParams().Len() == len(concrete) {
			if inst, err := types.Instantiate(nil, alias, concrete, false); err == nil {
				return inst
			}
		}
	}
	if named, ok := base.(*types.Named); ok {
		if named.TypeParams().Len() == len(concrete) {
			if inst, err := types.Instantiate(nil, named, concrete, false); err == nil {
				return inst
			}
		}
	}
	return base
}

func defaultAssignedType(t types.Type) types.Type {
	if t == nil || t == types.Typ[types.UntypedNil] {
		return nil
	}
	return types.Default(t)
}

func isUntypedType(t types.Type) bool {
	if b, ok := t.(*types.Basic); ok {
		return (b.Info() & types.IsUntyped) != 0
	}
	return false
}

func containsTypeParam(t types.Type) bool {
	return containsTypeParamSeen(t, map[types.Type]bool{})
}

func containsTypeParamSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.(type) {
	case *types.TypeParam:
		return u != nil
	case *types.Alias:
		if u == nil {
			return false
		}
		if u.TypeArgs().Len() > 0 {
			for i := range u.TypeArgs().Len() {
				if containsTypeParamSeen(u.TypeArgs().At(i), seen) {
					return true
				}
			}
		}
		return containsTypeParamSeen(u.Rhs(), seen)
	case *types.Named:
		if u == nil {
			return false
		}
		if u.TypeArgs().Len() > 0 {
			for i := range u.TypeArgs().Len() {
				if containsTypeParamSeen(u.TypeArgs().At(i), seen) {
					return true
				}
			}
			return false
		}
		return u.TypeParams().Len() > 0
	case *types.Pointer:
		if u == nil {
			return false
		}
		return containsTypeParamSeen(u.Elem(), seen)
	case *types.Slice:
		if u == nil {
			return false
		}
		return containsTypeParamSeen(u.Elem(), seen)
	case *types.Array:
		if u == nil {
			return false
		}
		return containsTypeParamSeen(u.Elem(), seen)
	case *types.Map:
		if u == nil {
			return false
		}
		return containsTypeParamSeen(u.Key(), seen) || containsTypeParamSeen(u.Elem(), seen)
	case *types.Chan:
		if u == nil {
			return false
		}
		return containsTypeParamSeen(u.Elem(), seen)
	case *types.Tuple:
		if u == nil {
			return false
		}
		for i := range u.Len() {
			if containsTypeParamSeen(u.At(i).Type(), seen) {
				return true
			}
		}
	case *types.Signature:
		if u == nil {
			return false
		}
		if u.Params() != nil && containsTypeParamSeen(u.Params(), seen) {
			return true
		}
		if u.Results() != nil && containsTypeParamSeen(u.Results(), seen) {
			return true
		}
		return false
	case *types.Interface:
		if u == nil {
			return false
		}
		for i := range u.NumMethods() {
			if containsTypeParamSeen(u.Method(i).Type(), seen) {
				return true
			}
		}
		for i := range u.NumEmbeddeds() {
			if containsTypeParamSeen(u.EmbeddedType(i), seen) {
				return true
			}
		}
	case *types.Union:
		if u == nil {
			return false
		}
		for i := range u.Len() {
			if containsTypeParamSeen(u.Term(i).Type(), seen) {
				return true
			}
		}
	}
	return false
}

func canAcceptNil(t types.Type) bool {
	if t == nil {
		return true
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return true
	}
	return false
}

func snippetTypeString(t types.Type) string {
	if t == nil {
		return "<unknown>"
	}
	return types.TypeString(t, func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Name()
	})
}

func constantRepresentableInBasic(val constant.Value, wb *types.Basic) bool {
	if val == nil || val.Kind() == constant.Unknown || wb == nil {
		return true
	}
	switch wb.Kind() {
	case types.Int8, types.Int16, types.Int32, types.Int64, types.Int:
		iv := val
		if iv.Kind() == constant.Float {
			iv = constant.ToInt(iv)
		}
		if iv.Kind() != constant.Int {
			return false
		}
		v, ok := constant.Int64Val(iv)
		if !ok {
			return false
		}
		switch wb.Kind() {
		case types.Int8:
			return v >= math.MinInt8 && v <= math.MaxInt8
		case types.Int16:
			return v >= math.MinInt16 && v <= math.MaxInt16
		case types.Int32:
			return v >= math.MinInt32 && v <= math.MaxInt32
		default:
			return true
		}
	case types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uint, types.Uintptr:
		iv := val
		if iv.Kind() == constant.Float {
			iv = constant.ToInt(iv)
		}
		if iv.Kind() != constant.Int {
			return false
		}
		v, ok := constant.Uint64Val(iv)
		if !ok {
			return false
		}
		switch wb.Kind() {
		case types.Uint8:
			return v <= math.MaxUint8
		case types.Uint16:
			return v <= math.MaxUint16
		case types.Uint32:
			return v <= math.MaxUint32
		default:
			return true
		}
	case types.Float32:
		fv := constant.ToFloat(val)
		if fv.Kind() != constant.Float {
			return false
		}
		f, _ := constant.Float32Val(fv)
		return !math.IsInf(float64(f), 0) && !math.IsNaN(float64(f))
	case types.Float64:
		fv := constant.ToFloat(val)
		if fv.Kind() != constant.Float {
			return false
		}
		f, _ := constant.Float64Val(fv)
		return !math.IsInf(f, 0) && !math.IsNaN(f)
	}
	return true
}

func isSnippetAssignable(got, want types.Type) bool {
	return isSnippetAssignableVal(got, nil, want)
}

func isSnippetAssignableVal(got types.Type, val constant.Value, want types.Type) bool {
	if got == nil || want == nil {
		return true
	}
	if _, isTup := got.(*types.Tuple); isTup {
		return false
	}
	if containsTypeParam(want) {
		return true
	}
	if containsTypeParam(got) {
		// When an argument carries an unresolved type parameter (e.g. a method value
		// `sig.Get` of type `func() T` from an untyped host initial value), still check
		// outer structural compatibility such as signature arity.
		if gSig, okG := types.Unalias(got).Underlying().(*types.Signature); okG {
			wSig, okW := types.Unalias(want).Underlying().(*types.Signature)
			if !okW {
				if _, isIface := want.Underlying().(*types.Interface); isIface {
					return true
				}
				return false
			}
			return gSig.Params().Len() == wSig.Params().Len() && gSig.Results().Len() == wSig.Results().Len()
		}
		return true
	}
	if got == types.Typ[types.UntypedNil] {
		return canAcceptNil(want)
	}
	if b, ok := got.(*types.Basic); ok && (b.Info()&types.IsUntyped) != 0 {
		switch b.Kind() {
		case types.UntypedBool:
			if wb, ok := want.Underlying().(*types.Basic); ok {
				return (wb.Info() & types.IsBoolean) != 0
			}
			if _, ok := want.Underlying().(*types.Interface); ok {
				return types.AssignableTo(types.Typ[types.Bool], want)
			}
			return false
		case types.UntypedInt, types.UntypedRune:
			if wb, ok := want.Underlying().(*types.Basic); ok {
				if (wb.Info() & (types.IsInteger | types.IsFloat | types.IsComplex)) == 0 {
					return false
				}
				return constantRepresentableInBasic(val, wb)
			}
			if _, ok := want.Underlying().(*types.Interface); ok {
				return types.AssignableTo(types.Default(got), want)
			}
			return false
		case types.UntypedFloat:
			if wb, ok := want.Underlying().(*types.Basic); ok {
				if (wb.Info() & (types.IsFloat | types.IsComplex)) != 0 {
					return constantRepresentableInBasic(val, wb)
				}
				// Whole-number untyped float constants (e.g. 1.0) are representable as integers in Go.
				if (wb.Info()&types.IsInteger) != 0 && val != nil && val.Kind() == constant.Float {
					return constantRepresentableInBasic(val, wb)
				}
				return false
			}
			if _, ok := want.Underlying().(*types.Interface); ok {
				return types.AssignableTo(types.Typ[types.Float64], want)
			}
			return false
		case types.UntypedComplex:
			if wb, ok := want.Underlying().(*types.Basic); ok {
				return (wb.Info() & types.IsComplex) != 0
			}
			if _, ok := want.Underlying().(*types.Interface); ok {
				return types.AssignableTo(types.Typ[types.Complex128], want)
			}
			return false
		case types.UntypedString:
			if wb, ok := want.Underlying().(*types.Basic); ok {
				return (wb.Info() & types.IsString) != 0
			}
			if _, ok := want.Underlying().(*types.Interface); ok {
				return types.AssignableTo(types.Typ[types.String], want)
			}
			return false
		}
	}
	return types.AssignableTo(got, want)
}

func methodExprSignature(recvType types.Type, obj types.Object) types.Type {
	if obj == nil {
		return nil
	}
	sig, ok := obj.Type().(*types.Signature)
	if !ok || sig == nil || sig.Recv() == nil {
		return obj.Type()
	}
	n := 0
	if sig.Params() != nil {
		n = sig.Params().Len()
	}
	vars := make([]*types.Var, 0, n+1)
	vars = append(vars, types.NewVar(token.NoPos, nil, "", recvType))
	for i := range n {
		vars = append(vars, sig.Params().At(i))
	}
	return types.NewSignatureType(nil, nil, nil, types.NewTuple(vars...), sig.Results(), sig.Variadic())
}

func (sc *snippetTypeChecker) resolveSelector(sel *ast.SelectorExpr) (types.Object, types.Type) {
	if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
		if pkg := sc.resolvePackageIdent(id.Name); pkg != nil {
			if !sel.Sel.IsExported() {
				return nil, nil
			}
			obj := pkg.Scope().Lookup(sel.Sel.Name)
			if obj == nil || !obj.Exported() {
				sc.addErr(fmt.Sprintf("unknown exported symbol %s.%s in %s", pkg.Name(), sel.Sel.Name, pkg.Path()))
				return nil, nil
			}
			return obj, obj.Type()
		}
	}
	// Handle pointer method expression (*pkg.Type).Method.
	if star, ok := ast.Unparen(sel.X).(*ast.StarExpr); ok {
		if recvType := sc.resolveTypeExpr(star.X); recvType != nil {
			obj, ok := lookupExportedMember(recvType, sel.Sel.Name)
			if !ok {
				sc.addErr(fmt.Sprintf("%s has no exported method or field %q", snippetTypeString(recvType), sel.Sel.Name))
				return nil, nil
			}
			return obj, methodExprSignature(types.NewPointer(recvType), obj)
		}
	}
	// Handle value method expression pkg.Type.Method (e.g. ui.TableLayout.Equal).
	if innerSel, ok := ast.Unparen(sel.X).(*ast.SelectorExpr); ok {
		if id, ok := ast.Unparen(innerSel.X).(*ast.Ident); ok {
			if pkg := sc.resolvePackageIdent(id.Name); pkg != nil && innerSel.Sel.IsExported() {
				if tn, isTN := pkg.Scope().Lookup(innerSel.Sel.Name).(*types.TypeName); isTN && tn.Exported() {
					if !sel.Sel.IsExported() {
						return nil, nil
					}
					obj, ok := lookupExportedMember(tn.Type(), sel.Sel.Name)
					if !ok {
						sc.addErr(fmt.Sprintf("%s has no exported method or field %q", snippetTypeString(tn.Type()), sel.Sel.Name))
						return nil, nil
					}
					return obj, methodExprSignature(tn.Type(), obj)
				}
			}
		}
	}
	recvType := sc.checkExpr(sel.X, nil)
	if recvType == nil || !sel.Sel.IsExported() {
		return nil, nil
	}
	if _, isParam := unwrapExportedType(recvType).(*types.TypeParam); isParam {
		return nil, nil
	}
	obj, ok := lookupExportedMember(recvType, sel.Sel.Name)
	if !ok {
		sc.addErr(fmt.Sprintf("%s has no exported method or field %q", snippetTypeString(recvType), sel.Sel.Name))
		return nil, nil
	}
	return obj, obj.Type()
}

func (sc *snippetTypeChecker) checkExpr(expr ast.Expr, expected types.Type) types.Type {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return sc.checkExpr(e.X, expected)
	case *ast.BasicLit:
		switch e.Kind {
		case token.STRING:
			return types.Typ[types.UntypedString]
		case token.INT:
			return types.Typ[types.UntypedInt]
		case token.FLOAT:
			return types.Typ[types.UntypedFloat]
		case token.CHAR:
			return types.Typ[types.UntypedRune]
		case token.IMAG:
			return types.Typ[types.UntypedComplex]
		}
		return nil
	case *ast.Ident:
		if typ, ok := sc.lookupVar(e.Name); ok {
			return typ
		}
		switch e.Name {
		case "true", "false":
			return types.Typ[types.UntypedBool]
		case "nil":
			return types.Typ[types.UntypedNil]
		}
		return nil
	case *ast.StarExpr:
		t := sc.checkExpr(e.X, nil)
		if t == nil {
			return nil
		}
		if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
			return ptr.Elem()
		}
		return nil
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			t := sc.checkExpr(e.X, nil)
			if t != nil && !isUntypedType(t) {
				return types.NewPointer(t)
			}
			return nil
		}
		if e.Op == token.NOT {
			sc.checkExpr(e.X, nil)
			return types.Typ[types.UntypedBool]
		}
		if e.Op == token.ARROW {
			t := sc.checkExpr(e.X, nil)
			if t != nil {
				if ch, ok := types.Unalias(t).Underlying().(*types.Chan); ok {
					return ch.Elem()
				}
			}
			return nil
		}
		return sc.checkExpr(e.X, expected)
	case *ast.BinaryExpr:
		lt := sc.checkExpr(e.X, nil)
		rt := sc.checkExpr(e.Y, nil)
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return types.Typ[types.UntypedBool]
		default:
			return inferBinaryResultType(lt, rt)
		}
	case *ast.IndexExpr:
		xType := sc.checkExpr(e.X, nil)
		sc.checkExpr(e.Index, nil)
		if xType != nil {
			switch u := unwrapExportedType(xType).Underlying().(type) {
			case *types.Slice:
				return u.Elem()
			case *types.Array:
				return u.Elem()
			case *types.Map:
				return u.Elem()
			}
		}
		return nil
	case *ast.IndexListExpr:
		sc.checkExpr(e.X, nil)
		for _, idx := range e.Indices {
			sc.checkExpr(idx, nil)
		}
		return nil
	case *ast.SliceExpr:
		xType := sc.checkExpr(e.X, nil)
		sc.checkExpr(e.Low, nil)
		sc.checkExpr(e.High, nil)
		return xType
	case *ast.TypeAssertExpr:
		sc.checkExpr(e.X, nil)
		return sc.resolveTypeExpr(e.Type)
	case *ast.FuncLit:
		sig := sc.resolveFuncSignature(e.Type)
		sc.pushScope()
		if e.Type != nil {
			sc.bindFieldList(e.Type.Params)
			sc.bindFieldList(e.Type.Results)
		}
		sc.checkBlock(e.Body)
		sc.popScope()
		if sig != nil {
			return sig
		}
		return nil
	case *ast.SelectorExpr:
		_, typ := sc.resolveSelector(e)
		return typ
	case *ast.CompositeLit:
		litType := expected
		if e.Type != nil {
			litType = sc.resolveTypeExpr(e.Type)
		}
		var stType *types.Struct
		var keyExpected, elemExpected types.Type
		if litType != nil {
			switch u := unwrapExportedType(litType).Underlying().(type) {
			case *types.Struct:
				stType = u
			case *types.Slice:
				elemExpected = u.Elem()
			case *types.Array:
				elemExpected = u.Elem()
			case *types.Map:
				keyExpected = u.Key()
				elemExpected = u.Elem()
			}
		}
		for idx, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok && stType != nil {
				var fieldExpected types.Type
				var fieldName string
				if keyIdent, ok := kv.Key.(*ast.Ident); ok {
					fieldName = keyIdent.Name
					if obj, exists := lookupExportedStructField(litType, keyIdent.Name); !exists {
						sc.addErr(fmt.Sprintf("%s has no exported struct field %q", snippetTypeString(litType), keyIdent.Name))
					} else {
						fieldExpected = obj.Type()
					}
				} else {
					sc.checkExpr(kv.Key, nil)
				}
				gotVal := sc.checkExpr(kv.Value, fieldExpected)
				if fieldExpected != nil && !isSnippetAssignableVal(gotVal, sc.evalConst(kv.Value), fieldExpected) {
					sc.addErr(fmt.Sprintf("cannot use %s as %s in struct field %s.%s", snippetTypeString(gotVal), snippetTypeString(fieldExpected), snippetTypeString(litType), fieldName))
				}
				continue
			}
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				gotKey := sc.checkExpr(kv.Key, keyExpected)
				if keyExpected != nil && !isSnippetAssignableVal(gotKey, sc.evalConst(kv.Key), keyExpected) {
					sc.addErr(fmt.Sprintf("cannot use %s as %s key in %s", snippetTypeString(gotKey), snippetTypeString(keyExpected), snippetTypeString(litType)))
				}
				gotVal := sc.checkExpr(kv.Value, elemExpected)
				if elemExpected != nil && !isSnippetAssignableVal(gotVal, sc.evalConst(kv.Value), elemExpected) {
					sc.addErr(fmt.Sprintf("cannot use %s as %s element in %s", snippetTypeString(gotVal), snippetTypeString(elemExpected), snippetTypeString(litType)))
				}
				continue
			}
			if stType != nil && idx < stType.NumFields() {
				field := stType.Field(idx)
				gotVal := sc.checkExpr(elt, field.Type())
				if !isSnippetAssignableVal(gotVal, sc.evalConst(elt), field.Type()) {
					sc.addErr(fmt.Sprintf("cannot use %s as %s in struct field %s.%s", snippetTypeString(gotVal), snippetTypeString(field.Type()), snippetTypeString(litType), field.Name()))
				}
				continue
			}
			gotElem := sc.checkExpr(elt, elemExpected)
			if elemExpected != nil && !isSnippetAssignableVal(gotElem, sc.evalConst(elt), elemExpected) {
				sc.addErr(fmt.Sprintf("cannot use %s as %s element in %s", snippetTypeString(gotElem), snippetTypeString(elemExpected), snippetTypeString(litType)))
			}
		}
		return litType
	case *ast.CallExpr:
		return sc.checkCall(e)
	}
	return nil
}

func inferBinaryResultType(lt, rt types.Type) types.Type {
	if lt == nil {
		return rt
	}
	if rt == nil {
		return lt
	}
	if !isUntypedType(lt) {
		return lt
	}
	if !isUntypedType(rt) {
		return rt
	}
	lb, okL := lt.(*types.Basic)
	rb, okR := rt.(*types.Basic)
	if !okL || !okR {
		return nil
	}
	if lb.Kind() == types.UntypedString || rb.Kind() == types.UntypedString {
		return types.Typ[types.UntypedString]
	}
	if lb.Kind() == types.UntypedComplex || rb.Kind() == types.UntypedComplex {
		return types.Typ[types.UntypedComplex]
	}
	if lb.Kind() == types.UntypedFloat || rb.Kind() == types.UntypedFloat {
		return types.Typ[types.UntypedFloat]
	}
	if lb.Kind() == types.UntypedRune || rb.Kind() == types.UntypedRune {
		return types.Typ[types.UntypedRune]
	}
	return lt
}

func (sc *snippetTypeChecker) checkCall(call *ast.CallExpr) types.Type {
	funExpr := ast.Unparen(call.Fun)
	var explicitTypeArgs []types.Type
	explicitTypeArgCount := 0
	isIndexList := false
	switch idx := funExpr.(type) {
	case *ast.IndexExpr:
		t := sc.resolveTypeExpr(idx.Index)
		explicitTypeArgs = []types.Type{t}
		explicitTypeArgCount = 1
		funExpr = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		isIndexList = true
		for _, arg := range idx.Indices {
			explicitTypeArgs = append(explicitTypeArgs, sc.resolveTypeExpr(arg))
		}
		explicitTypeArgCount = len(idx.Indices)
		funExpr = ast.Unparen(idx.X)
	}

	// Builtin calls and predeclared type conversions (e.g. make, new, len, float32(x)).
	if id, ok := funExpr.(*ast.Ident); ok && len(explicitTypeArgs) == 0 {
		if _, shadowed := sc.lookupVar(id.Name); !shadowed && !sc.localTypes[id.Name] {
			switch id.Name {
			case "make":
				if len(call.Args) >= 1 {
					t := sc.resolveTypeExpr(call.Args[0])
					for _, arg := range call.Args[1:] {
						sc.checkExpr(arg, nil)
					}
					return t
				}
			case "new":
				if len(call.Args) == 1 {
					if t := sc.resolveTypeExpr(call.Args[0]); t != nil {
						return types.NewPointer(t)
					}
					return nil
				}
			case "len", "cap":
				for _, arg := range call.Args {
					sc.checkExpr(arg, nil)
				}
				return types.Typ[types.Int]
			case "append":
				var first types.Type
				for i, arg := range call.Args {
					t := sc.checkExpr(arg, nil)
					if i == 0 {
						first = t
					}
				}
				return first
			case "min", "max":
				var res types.Type
				for _, arg := range call.Args {
					t := sc.checkExpr(arg, nil)
					res = inferBinaryResultType(res, t)
				}
				return res
			default:
				if obj := types.Universe.Lookup(id.Name); obj != nil {
					if tn, isTN := obj.(*types.TypeName); isTN {
						for _, arg := range call.Args {
							sc.checkExpr(arg, nil)
						}
						return tn.Type()
					}
				}
			}
		}
	}

	var calleeObj types.Object
	var funType types.Type
	switch f := funExpr.(type) {
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(f.X).(*ast.Ident); ok {
			if pkg := sc.resolvePackageIdent(id.Name); pkg != nil && f.Sel.IsExported() {
				calleeObj = pkg.Scope().Lookup(f.Sel.Name)
				if calleeObj == nil || !calleeObj.Exported() {
					sc.addErr(fmt.Sprintf("unknown exported symbol %s.%s in %s", pkg.Name(), f.Sel.Name, pkg.Path()))
					for _, arg := range call.Args {
						sc.checkExpr(arg, nil)
					}
					return nil
				}
				funType = calleeObj.Type()
			}
		}
		if calleeObj == nil {
			obj, typ := sc.resolveSelector(f)
			calleeObj = obj
			funType = typ
		}
	default:
		funType = sc.checkExpr(funExpr, nil)
	}

	// Type conversion: pkg.Type(val).
	if tn, isType := calleeObj.(*types.TypeName); isType {
		for _, arg := range call.Args {
			sc.checkExpr(arg, nil)
		}
		return tn.Type()
	}

	sig, hasSig := funType.(*types.Signature)
	if !hasSig && funType != nil {
		sig, hasSig = types.Unalias(funType).Underlying().(*types.Signature)
	}

	paramExpectedAt := func(i int) types.Type {
		if !hasSig || sig == nil || i < 0 || sig.Params() == nil || sig.Params().Len() == 0 {
			return nil
		}
		if i < sig.Params().Len() {
			pt := sig.Params().At(i).Type()
			if sig.Variadic() && i == sig.Params().Len()-1 && !call.Ellipsis.IsValid() {
				if sl, ok := pt.(*types.Slice); ok {
					pt = sl.Elem()
				}
			}
			return pt
		}
		if sig.Variadic() {
			if sl, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice); ok {
				return sl.Elem()
			}
		}
		return nil
	}

	argTypes := make([]types.Type, len(call.Args))
	argVals := make([]constant.Value, len(call.Args))
	for i, arg := range call.Args {
		argTypes[i] = sc.checkExpr(arg, paramExpectedAt(i))
		argVals[i] = sc.evalConst(arg)
	}

	if hasSig && sig != nil {
		arityOK := sc.checkCallArity(calleeObj, call, sig, argTypes)
		bindings := map[*types.TypeParam]types.Type{}
		if arityOK {
			calleeName := types.ExprString(call.Fun)
			if calleeObj != nil && calleeObj.Pkg() != nil {
				calleeName = calleeObj.Pkg().Name() + "." + calleeObj.Name()
			}
			tpCount := sig.TypeParams().Len()
			tpIndex := map[*types.TypeParam]int{}
			for i := range tpCount {
				tpIndex[sig.TypeParams().At(i)] = i
			}
			if explicitTypeArgCount > 0 {
				// For IndexExpr (`f[x]()`), treat as a type-arg list when the callee is generic,
				// when multiple type args were given (`IndexListExpr`), or when the bracketed
				// expression resolved to a type.
				hasTypeArgList := isIndexList || tpCount > 0 || (len(explicitTypeArgs) > 0 && explicitTypeArgs[0] != nil)
				if hasTypeArgList {
					if tpCount == 0 {
						sc.addErr(fmt.Sprintf("call to %s has %d type arg(s), want 0", calleeName, explicitTypeArgCount))
					} else if explicitTypeArgCount > tpCount {
						sc.addErr(fmt.Sprintf("call to %s has %d type arg(s), want %d", calleeName, explicitTypeArgCount, tpCount))
					}
					for i, ta := range explicitTypeArgs {
						if i >= tpCount || ta == nil {
							continue
						}
						tp := sig.TypeParams().At(i)
						if !satisfiesTypeParamConstraint(ta, nil, tp.Constraint(), bindings) {
							sc.addErr(fmt.Sprintf("type argument %s does not satisfy %s in call to %s", snippetTypeString(ta), snippetTypeString(tp.Constraint()), calleeName))
						}
						bindings[tp] = ta
					}
				}
			}
			if len(call.Args) == 1 {
				if tup, isTup := argTypes[0].(*types.Tuple); isTup && tup.Len() > 1 {
					for i := range tup.Len() {
						sc.checkAndUnifyCallArg(paramExpectedAt(i), tup.At(i).Type(), nil, bindings, tpIndex, i+1, calleeName)
					}
					return sc.inferCallResult(sig, explicitTypeArgs, argTypes, bindings)
				}
			}
			for i, got := range argTypes {
				sc.checkAndUnifyCallArg(paramExpectedAt(i), got, argVals[i], bindings, tpIndex, i+1, calleeName)
			}
			// If explicit type arguments were supplied but fewer than sig.TypeParams().Len(),
			// flag when an omitted type parameter cannot be inferred from call parameters.
			if explicitTypeArgCount > 0 && explicitTypeArgCount < tpCount {
				missingUninferable := false
				for i := explicitTypeArgCount; i < tpCount; i++ {
					tp := sig.TypeParams().At(i)
					if _, bound := bindings[tp]; !bound && !typeParamMentionedInTuple(tp, sig.Params()) {
						missingUninferable = true
						break
					}
				}
				if missingUninferable {
					sc.addErr(fmt.Sprintf("call to %s has %d type arg(s), want %d", calleeName, explicitTypeArgCount, tpCount))
				}
			}
		}
		return sc.inferCallResult(sig, explicitTypeArgs, argTypes, bindings)
	}
	return nil
}

func typeParamMentionedInTuple(tp *types.TypeParam, tuple *types.Tuple) bool {
	if tp == nil || tuple == nil {
		return false
	}
	seen := map[types.Type]bool{}
	var walk func(types.Type) bool
	walk = func(t types.Type) bool {
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		switch u := t.(type) {
		case *types.TypeParam:
			return u == tp
		case *types.Alias:
			for i := range u.TypeArgs().Len() {
				if walk(u.TypeArgs().At(i)) {
					return true
				}
			}
			return walk(u.Rhs())
		case *types.Named:
			for i := range u.TypeArgs().Len() {
				if walk(u.TypeArgs().At(i)) {
					return true
				}
			}
		case *types.Pointer:
			return walk(u.Elem())
		case *types.Slice:
			return walk(u.Elem())
		case *types.Array:
			return walk(u.Elem())
		case *types.Map:
			return walk(u.Key()) || walk(u.Elem())
		case *types.Chan:
			return walk(u.Elem())
		case *types.Tuple:
			for i := range u.Len() {
				if walk(u.At(i).Type()) {
					return true
				}
			}
		case *types.Signature:
			return walk(u.Params()) || walk(u.Results())
		}
		return false
	}
	return walk(tuple)
}

func satisfiesTypeParamConstraint(cand types.Type, val constant.Value, constraint types.Type, bindings map[*types.TypeParam]types.Type) bool {
	if cand == nil || constraint == nil {
		return true
	}
	if containsTypeParam(cand) {
		return true
	}
	iface, ok := types.Unalias(constraint).Underlying().(*types.Interface)
	if !ok || iface == nil {
		return true
	}
	if !containsTypeParam(iface) {
		if !types.Satisfies(cand, iface) {
			return false
		}
		if wb, ok := cand.Underlying().(*types.Basic); ok && val != nil {
			return constantRepresentableInBasic(val, wb)
		}
		return true
	}
	// If the constraint is a generic named/alias interface (e.g. ui.ListValue[T]),
	// try instantiating it from already-bound type parameters.
	if inst := substituteTypeParams(constraint, bindings); inst != nil && !containsTypeParam(inst) {
		if instIface, ok := types.Unalias(inst).Underlying().(*types.Interface); ok && instIface != nil {
			return types.Satisfies(cand, instIface)
		}
	}
	// Structural union-term fallback when a constraint references an unbound type param
	// (e.g. ui.ListValue[T] = []T | func() []T | *Signal[[]T] | ...): reject arguments
	// that cannot match ANY term in the union.
	for i := range iface.NumEmbeddeds() {
		if union, ok := iface.EmbeddedType(i).(*types.Union); ok {
			for j := range union.Len() {
				term := union.Term(j)
				if structuralUnionTermMatch(term.Type(), term.Tilde(), cand, bindings) {
					return true
				}
			}
			return false
		}
	}
	return true
}

func structuralUnionTermMatch(termType types.Type, tilde bool, cand types.Type, bindings map[*types.TypeParam]types.Type) bool {
	if !containsTypeParam(termType) {
		if tilde {
			return types.Identical(cand.Underlying(), termType.Underlying())
		}
		return types.Identical(cand, termType)
	}
	term := types.Unalias(termType)
	c := types.Unalias(cand)
	if tilde {
		term = term.Underlying()
		c = c.Underlying()
	}
	switch t := term.(type) {
	case *types.TypeParam:
		if bound, ok := bindings[t]; ok {
			return types.Identical(c, bound)
		}
		return true
	case *types.Slice:
		cs, ok := c.(*types.Slice)
		return ok && structuralUnionTermMatch(t.Elem(), false, cs.Elem(), bindings)
	case *types.Array:
		ca, ok := c.(*types.Array)
		return ok && ca.Len() == t.Len() && structuralUnionTermMatch(t.Elem(), false, ca.Elem(), bindings)
	case *types.Pointer:
		cp, ok := c.(*types.Pointer)
		return ok && structuralUnionTermMatch(t.Elem(), false, cp.Elem(), bindings)
	case *types.Map:
		cm, ok := c.(*types.Map)
		return ok && structuralUnionTermMatch(t.Key(), false, cm.Key(), bindings) && structuralUnionTermMatch(t.Elem(), false, cm.Elem(), bindings)
	case *types.Chan:
		cc, ok := c.(*types.Chan)
		return ok && structuralUnionTermMatch(t.Elem(), false, cc.Elem(), bindings)
	case *types.Signature:
		cs, ok := c.(*types.Signature)
		if !ok || cs.Params().Len() != t.Params().Len() || cs.Results().Len() != t.Results().Len() || cs.Variadic() != t.Variadic() {
			return false
		}
		for i := range t.Params().Len() {
			if !structuralUnionTermMatch(t.Params().At(i).Type(), false, cs.Params().At(i).Type(), bindings) {
				return false
			}
		}
		for i := range t.Results().Len() {
			if !structuralUnionTermMatch(t.Results().At(i).Type(), false, cs.Results().At(i).Type(), bindings) {
				return false
			}
		}
		return true
	case *types.Named:
		cn, ok := c.(*types.Named)
		if !ok || t.Origin() != cn.Origin() || t.TypeArgs().Len() != cn.TypeArgs().Len() {
			return false
		}
		for i := range t.TypeArgs().Len() {
			if !structuralUnionTermMatch(t.TypeArgs().At(i), false, cn.TypeArgs().At(i), bindings) {
				return false
			}
		}
		return true
	}
	return true
}

func substituteTypeParams(t types.Type, bindings map[*types.TypeParam]types.Type) types.Type {
	if t == nil || len(bindings) == 0 || !containsTypeParam(t) {
		return t
	}
	switch u := t.(type) {
	case *types.TypeParam:
		if b, ok := bindings[u]; ok {
			return b
		}
		return u
	case *types.Pointer:
		if e := substituteTypeParams(u.Elem(), bindings); e != u.Elem() {
			return types.NewPointer(e)
		}
		return u
	case *types.Slice:
		if e := substituteTypeParams(u.Elem(), bindings); e != u.Elem() {
			return types.NewSlice(e)
		}
		return u
	case *types.Array:
		if e := substituteTypeParams(u.Elem(), bindings); e != u.Elem() {
			return types.NewArray(e, u.Len())
		}
		return u
	case *types.Map:
		k := substituteTypeParams(u.Key(), bindings)
		v := substituteTypeParams(u.Elem(), bindings)
		if k != u.Key() || v != u.Elem() {
			return types.NewMap(k, v)
		}
		return u
	case *types.Chan:
		if e := substituteTypeParams(u.Elem(), bindings); e != u.Elem() {
			return types.NewChan(u.Dir(), e)
		}
		return u
	case *types.Alias:
		if u.TypeArgs().Len() > 0 {
			args := make([]types.Type, u.TypeArgs().Len())
			for i := range u.TypeArgs().Len() {
				args[i] = substituteTypeParams(u.TypeArgs().At(i), bindings)
				if containsTypeParam(args[i]) {
					return u
				}
			}
			if inst, err := types.Instantiate(nil, u.Origin(), args, false); err == nil {
				return inst
			}
		}
		return u
	case *types.Named:
		if u.TypeArgs().Len() > 0 {
			args := make([]types.Type, u.TypeArgs().Len())
			for i := range u.TypeArgs().Len() {
				args[i] = substituteTypeParams(u.TypeArgs().At(i), bindings)
				if containsTypeParam(args[i]) {
					return u
				}
			}
			if inst, err := types.Instantiate(nil, u.Origin(), args, false); err == nil {
				return inst
			}
		}
		return u
	}
	return t
}

func (sc *snippetTypeChecker) checkAndUnifyCallArg(
	want, got types.Type,
	val constant.Value,
	bindings map[*types.TypeParam]types.Type,
	tpIndex map[*types.TypeParam]int,
	argNum int,
	calleeName string,
) {
	if want == nil || got == nil {
		return
	}
	if !containsTypeParam(want) {
		if !isSnippetAssignableVal(got, val, want) {
			sc.addErr(fmt.Sprintf("cannot use %s as %s in argument %d to %s", snippetTypeString(got), snippetTypeString(want), argNum, calleeName))
		}
		return
	}
	if tp, isTP := types.Unalias(want).(*types.TypeParam); isTP {
		if _, inCall := tpIndex[tp]; !inCall {
			return
		}
		if bound, ok := bindings[tp]; ok {
			if !isSnippetAssignableVal(got, val, bound) {
				sc.addErr(fmt.Sprintf("cannot use %s as %s in argument %d to %s", snippetTypeString(got), snippetTypeString(bound), argNum, calleeName))
			}
			return
		}
		if got == types.Typ[types.UntypedNil] {
			sc.addErr(fmt.Sprintf("cannot use nil to infer type parameter %s in argument %d to %s", snippetTypeString(want), argNum, calleeName))
			return
		}
		if containsTypeParam(got) {
			return
		}
		cand := defaultAssignedType(got)
		if cand == nil {
			return
		}
		if !satisfiesTypeParamConstraint(cand, val, tp.Constraint(), bindings) {
			sc.addErr(fmt.Sprintf("cannot use %s as %s (does not satisfy %s) in argument %d to %s", snippetTypeString(got), snippetTypeString(want), snippetTypeString(tp.Constraint()), argNum, calleeName))
			return
		}
		bindings[tp] = cand
		return
	}

	// Compound parameter containing call type parameters (e.g. *ui.Signal[T], []T, func(T) bool).
	if got == types.Typ[types.UntypedNil] {
		if !canAcceptNil(want) {
			sc.addErr(fmt.Sprintf("cannot use nil as %s in argument %d to %s", snippetTypeString(want), argNum, calleeName))
		}
		return
	}
	if subWant := substituteTypeParams(want, bindings); subWant != nil && !containsTypeParam(subWant) {
		if !isSnippetAssignableVal(got, val, subWant) {
			sc.addErr(fmt.Sprintf("cannot use %s as %s in argument %d to %s", snippetTypeString(got), snippetTypeString(subWant), argNum, calleeName))
		}
		return
	}
	if !sc.unifyCompoundParam(want, got, bindings, tpIndex) {
		sc.addErr(fmt.Sprintf("cannot use %s as %s in argument %d to %s", snippetTypeString(got), snippetTypeString(want), argNum, calleeName))
	}
}

func (sc *snippetTypeChecker) unifyCompoundParam(want, got types.Type, bindings map[*types.TypeParam]types.Type, tpIndex map[*types.TypeParam]int) bool {
	if want == nil || got == nil || containsTypeParam(got) {
		return true
	}
	if !containsTypeParam(want) {
		return isSnippetAssignable(got, want)
	}
	w := types.Unalias(want)
	g := types.Unalias(got)
	if tp, isTP := w.(*types.TypeParam); isTP {
		if _, inCall := tpIndex[tp]; !inCall {
			return true
		}
		if bound, ok := bindings[tp]; ok {
			return isSnippetAssignable(g, bound)
		}
		cand := defaultAssignedType(g)
		if cand == nil {
			return true
		}
		if !satisfiesTypeParamConstraint(cand, nil, tp.Constraint(), bindings) {
			return false
		}
		bindings[tp] = cand
		return true
	}
	switch wt := w.(type) {
	case *types.Pointer:
		gp, ok := g.Underlying().(*types.Pointer)
		return ok && sc.unifyCompoundParam(wt.Elem(), gp.Elem(), bindings, tpIndex)
	case *types.Slice:
		gs, ok := g.Underlying().(*types.Slice)
		return ok && sc.unifyCompoundParam(wt.Elem(), gs.Elem(), bindings, tpIndex)
	case *types.Array:
		ga, ok := g.Underlying().(*types.Array)
		return ok && ga.Len() == wt.Len() && sc.unifyCompoundParam(wt.Elem(), ga.Elem(), bindings, tpIndex)
	case *types.Map:
		gm, ok := g.Underlying().(*types.Map)
		return ok && sc.unifyCompoundParam(wt.Key(), gm.Key(), bindings, tpIndex) && sc.unifyCompoundParam(wt.Elem(), gm.Elem(), bindings, tpIndex)
	case *types.Chan:
		gc, ok := g.Underlying().(*types.Chan)
		return ok && sc.unifyCompoundParam(wt.Elem(), gc.Elem(), bindings, tpIndex)
	case *types.Signature:
		gs, ok := g.Underlying().(*types.Signature)
		if !ok || gs.Params().Len() != wt.Params().Len() || gs.Results().Len() != wt.Results().Len() || gs.Variadic() != wt.Variadic() {
			return false
		}
		for i := range wt.Params().Len() {
			if !sc.unifyCompoundParam(wt.Params().At(i).Type(), gs.Params().At(i).Type(), bindings, tpIndex) {
				return false
			}
		}
		for i := range wt.Results().Len() {
			if !sc.unifyCompoundParam(wt.Results().At(i).Type(), gs.Results().At(i).Type(), bindings, tpIndex) {
				return false
			}
		}
		return true
	case *types.Named:
		gn, ok := g.(*types.Named)
		if !ok || wt.Origin() != gn.Origin() || wt.TypeArgs().Len() != gn.TypeArgs().Len() {
			return false
		}
		for i := range wt.TypeArgs().Len() {
			if !sc.unifyCompoundParam(wt.TypeArgs().At(i), gn.TypeArgs().At(i), bindings, tpIndex) {
				return false
			}
		}
		return true
	}
	return true
}

func (sc *snippetTypeChecker) checkCallArity(calleeObj types.Object, call *ast.CallExpr, sig *types.Signature, argTypes []types.Type) bool {
	// Skip arity check when a single argument is a multi-return call.
	if len(call.Args) == 1 {
		if tup, ok := argTypes[0].(*types.Tuple); ok && tup.Len() > 1 {
			return true
		}
		// Unresolved call expressions might return multiple values (e.g. host helpers).
		if _, isCall := ast.Unparen(call.Args[0]).(*ast.CallExpr); isCall && argTypes[0] == nil {
			return true
		}
	}
	want := sig.Params().Len()
	got := len(call.Args)
	name := types.ExprString(call.Fun)
	if calleeObj != nil && calleeObj.Pkg() != nil {
		name = calleeObj.Pkg().Name() + "." + calleeObj.Name()
	}
	if sig.Variadic() {
		minArgs := want - 1
		if got < minArgs {
			sc.addErr(fmt.Sprintf("call to %s has %d arg(s), want at least %d", name, got, minArgs))
			return false
		}
		return true
	}
	if got != want {
		sc.addErr(fmt.Sprintf("call to %s has %d arg(s), want %d", name, got, want))
		return false
	}
	return true
}

func (sc *snippetTypeChecker) inferCallResult(sig *types.Signature, explicitTypeArgs, argTypes []types.Type, bindings map[*types.TypeParam]types.Type) types.Type {
	res := sig.Results()
	if res == nil || res.Len() == 0 {
		return nil
	}
	if res.Len() > 1 {
		return res
	}
	ret := res.At(0).Type()
	if len(bindings) > 0 {
		if sub := substituteTypeParams(ret, bindings); sub != nil && !containsTypeParam(sub) {
			return sub
		}
	}
	// Fallback single-type-parameter substitution (e.g. ui.NewSignal(true) -> *ui.Signal[bool]).
	if sig.TypeParams().Len() == 1 {
		var sub types.Type
		if len(explicitTypeArgs) == 1 {
			sub = defaultAssignedType(explicitTypeArgs[0])
		} else if len(argTypes) >= 1 && argTypes[0] != nil {
			sub = defaultAssignedType(argTypes[0])
		}
		if sub != nil {
			if _, isParam := types.Unalias(ret).(*types.TypeParam); isParam {
				return sub
			}
			if ptr, ok := types.Unalias(ret).(*types.Pointer); ok {
				if inst := instantiateGeneric(ptr.Elem(), []types.Type{sub}); inst != ptr.Elem() {
					return types.NewPointer(inst)
				}
			}
			return instantiateGeneric(ret, []types.Type{sub})
		}
	}
	if _, isParam := unwrapExportedType(ret).(*types.TypeParam); isParam {
		return nil
	}
	return ret
}

func checkPublicGoSnippet(loc, src string, pageImports documentImports, idx *publicUITypeIndex) []string {
	file, parseErr := parseGoSnippetStrict(src)
	if parseErr != nil {
		if file == nil {
			return []string{fmt.Sprintf("%s: parse error: %v", loc, parseErr)}
		}
	}
	imports := pageImports
	explicit := len(file.Imports) > 0
	if explicit {
		imports = exampleImports(file)
	}
	if isImportBlock(file) || !snippetReferencesPublicPackage(file, imports, idx) {
		return nil
	}
	var errs []string
	if parseErr != nil {
		errs = append(errs, fmt.Sprintf("%s: syntax error: %v", loc, parseErr))
	}
	sc := newSnippetTypeChecker(loc, imports, explicit, idx)
	sc.checkFile(file)
	return append(errs, sc.errs...)
}

func checkMarkdownInlineCalls(relPath, prose string, pageImports documentImports, idx *publicUITypeIndex) []string {
	var pagePublicPkgs []*types.Package
	for _, impPath := range pageImports.paths {
		if !isPublicImportPath(impPath) {
			continue
		}
		if rel, ok := strings.CutPrefix(impPath, modulePath+"/"); ok {
			if pkg := idx.byPath[rel]; pkg != nil && !slices.Contains(pagePublicPkgs, pkg) {
				pagePublicPkgs = append(pagePublicPkgs, pkg)
			}
		}
	}
	var errs []string
	seen := map[string]bool{}
	for _, rawSpan := range extractInlineCodeSpans(prose) {
		span := strings.TrimSpace(rawSpan)
		if span == "" || !strings.Contains(span, "(") || strings.Contains(span, "...") {
			continue
		}
		expr, err := parser.ParseExpr(span)
		if err != nil {
			continue
		}
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok {
			continue
		}
		loc := fmt.Sprintf("%s#inline(%s)", relPath, span)
		switch fun := ast.Unparen(call.Fun).(type) {
		case *ast.Ident:
			if !fun.IsExported() || len(pagePublicPkgs) == 0 {
				continue
			}
			var matchedPkg *types.Package
			ambiguous := false
			for _, pkg := range pagePublicPkgs {
				if fn, ok := pkg.Scope().Lookup(fun.Name).(*types.Func); ok && fn.Exported() {
					if matchedPkg != nil {
						ambiguous = true
						break
					}
					matchedPkg = pkg
				}
			}
			if matchedPkg == nil || ambiguous {
				continue
			}
			qualified := matchedPkg.Name() + "." + span
			imp := documentImports{
				paths:      map[string]string{matchedPkg.Name(): matchedPkg.Path()},
				hasLibrary: true,
			}
			for alias, impPath := range pageImports.paths {
				if _, exists := imp.paths[alias]; !exists {
					imp.paths[alias] = impPath
				}
			}
			for _, msg := range checkPublicGoSnippet(loc, qualified, imp, idx) {
				if !seen[msg] {
					seen[msg] = true
					errs = append(errs, msg)
				}
			}
		case *ast.SelectorExpr:
			if inner, ok := ast.Unparen(fun.X).(*ast.SelectorExpr); ok {
				if pkgID, ok := ast.Unparen(inner.X).(*ast.Ident); ok {
					var pkg *types.Package
					if impPath, found := pageImports.paths[pkgID.Name]; found {
						if rel, ok := strings.CutPrefix(impPath, modulePath+"/"); ok {
							pkg = idx.byPath[rel]
						}
					}
					if pkg == nil && len(idx.byName[pkgID.Name]) == 1 {
						pkg = idx.byPath[idx.byName[pkgID.Name][0]]
					}
					if pkg != nil {
						if tn, ok := pkg.Scope().Lookup(inner.Sel.Name).(*types.TypeName); ok && tn.Exported() {
							imp := documentImports{
								paths:      map[string]string{pkgID.Name: pkg.Path()},
								hasLibrary: true,
							}
							for alias, impPath := range pageImports.paths {
								if _, exists := imp.paths[alias]; !exists {
									imp.paths[alias] = impPath
								}
							}
							// Check the original expression first so valid Go method
							// expressions (e.g. pkg.Type.Method(recv, ...)) pass as-is;
							// fall back to receiver-less prose shorthand only on failure.
							if len(checkPublicGoSnippet(loc, span, imp, idx)) == 0 {
								continue
							}
							argsSrc := ""
							if len(call.Args) > 0 {
								parts := make([]string, len(call.Args))
								for i, arg := range call.Args {
									parts[i] = types.ExprString(arg)
								}
								argsSrc = strings.Join(parts, ", ")
							}
							rewritten := fmt.Sprintf("var _recv %s.%s\n_recv.%s(%s)", pkgID.Name, inner.Sel.Name, fun.Sel.Name, argsSrc)
							for _, msg := range checkPublicGoSnippet(loc, rewritten, imp, idx) {
								if !seen[msg] {
									seen[msg] = true
									errs = append(errs, msg)
								}
							}
							continue
						}
					}
				}
			}
			for _, msg := range checkPublicGoSnippet(loc, span, pageImports, idx) {
				if !seen[msg] {
					seen[msg] = true
					errs = append(errs, msg)
				}
			}
		default:
			for _, msg := range checkPublicGoSnippet(loc, span, pageImports, idx) {
				if !seen[msg] {
					seen[msg] = true
					errs = append(errs, msg)
				}
			}
		}
	}
	return errs
}

func checkMarkdownDocumentSnippets(relPath, text string, idx *publicUITypeIndex) []string {
	var errs []string
	var pageImports documentImports
	var hasImportBlock bool
	for _, fence := range extractRawGoFences(text) {
		if snippetPackageClause.MatchString(fence.src) {
			// Complete package programs are compiled by check-doc-examples.py; still track
			// fallback library imports if no page-level import block exists yet.
			if !hasImportBlock {
				if f, err := parseGoSnippetStrict(fence.src); err == nil && f != nil && len(f.Imports) > 0 {
					imp := exampleImports(f)
					if pageImports.paths == nil || (!pageImports.hasLibrary && imp.hasLibrary) {
						pageImports = imp
					}
				}
			}
			continue
		}
		f, _ := parseGoSnippetStrict(fence.src)
		if f != nil && isImportBlock(f) {
			pageImports, hasImportBlock = exampleImports(f), true
			continue
		}
		loc := fmt.Sprintf("%s#fence-%d", relPath, fence.index)
		errs = append(errs, checkPublicGoSnippet(loc, fence.src, pageImports, idx)...)
	}
	prose, _ := documentExamples(text)
	errs = append(errs, checkMarkdownInlineCalls(relPath, prose, pageImports, idx)...)
	return errs
}

func extractGallerySnippets(f productionFile, relPath string) []struct {
	label string
	src   string
} {
	if f.file == nil {
		return nil
	}
	var out []struct {
		label string
		src   string
	}
	recordLit := func(label string, expr ast.Expr) {
		bl, ok := ast.Unparen(expr).(*ast.BasicLit)
		if !ok || bl.Kind != token.STRING {
			return
		}
		val, err := strconv.Unquote(bl.Value)
		if err != nil || strings.TrimSpace(val) == "" || snippetPackageClause.MatchString(val) {
			return
		}
		out = append(out, struct {
			label string
			src   string
		}{label: label, src: val})
	}

	for _, decl := range f.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, id := range vs.Names {
				if strings.HasSuffix(id.Name, "Code") && i < len(vs.Values) {
					recordLit(relPath+":"+id.Name, vs.Values[i])
				}
			}
		}
	}

	if path.Base(relPath) == "browser_usage.go" {
		for n := range ast.Preorder(f.file) {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if keyLit, ok := kv.Key.(*ast.BasicLit); ok && keyLit.Kind == token.STRING {
				if key, err := strconv.Unquote(keyLit.Value); err == nil {
					recordLit(relPath+":"+key, kv.Value)
				}
			}
		}
	}

	for n := range ast.Preorder(f.file) {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Code" {
			recordLit(relPath+":Code", kv.Value)
		}
	}
	return out
}

// TestPublicSnippetTypecheck validates non-package Go fragments in
// docs/components/*.md, docs/guides/*.md, docs/architecture/*.md,
// .agents/skills/mila-ui/*.md (excluding references/components/*.md), and
// internal/gallery/*.go that reference public ui/* or x/* packages using the
// cached go/types package index, ratcheted per file.
func TestPublicSnippetTypecheck(t *testing.T) {
	root := repoRoot(t)
	idx := loadPublicUITypeIndex(t)

	counts := map[string]int{}
	details := map[string][]string{}

	tree := os.DirFS(root)
	for _, docRoot := range []string{"docs/components", "docs/guides", "docs/architecture", ".agents/skills/mila-ui"} {
		err := fs.WalkDir(tree, docRoot, func(rel string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if rel == ".agents/skills/mila-ui/references/components" {
					return fs.SkipDir
				}
				return nil
			}
			if filepath.Ext(rel) != ".md" || rel == "docs/architecture/migration.md" {
				// Historical migration notes intentionally reference removed APIs.
				return nil
			}
			data, err := fs.ReadFile(tree, rel)
			if err != nil {
				return err
			}
			for _, msg := range checkMarkdownDocumentSnippets(rel, string(data), idx) {
				counts[rel]++
				details[rel] = append(details[rel], msg)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	prod := productionFiles(t)
	galleryPaths := make([]string, 0)
	for rel := range prod {
		if !strings.HasPrefix(rel, "internal/gallery/") {
			continue
		}
		base := path.Base(rel)
		if strings.HasPrefix(base, "examples_gen") {
			continue
		}
		galleryPaths = append(galleryPaths, rel)
	}
	slices.Sort(galleryPaths)
	for _, rel := range galleryPaths {
		for _, sn := range extractGallerySnippets(prod[rel], rel) {
			for _, msg := range checkPublicGoSnippet(sn.label, sn.src, documentImports{}, idx) {
				counts[rel]++
				details[rel] = append(details[rel], msg)
			}
		}
	}

	checkCountRatchet(t, rulePublicSnippetTypecheck, counts, details)
}

func TestCheckMarkdownInlineMethodExpressionAndShorthand(t *testing.T) {
	idx := loadPublicUITypeIndex(t)
	imports := documentImports{
		paths:      map[string]string{"theme": modulePath + "/ui/theme"},
		hasLibrary: true,
	}
	prose := "Use `theme.PanelMaterial.IsZero(theme.PanelSolid)` or shorthand `theme.PanelMaterial.IsZero()`."
	if errs := checkMarkdownInlineCalls("docs/sample.md", prose, imports, idx); len(errs) != 0 {
		t.Fatalf("valid method expression and shorthand should pass, got: %v", errs)
	}
	badProse := "Bad `theme.PanelMaterial.IsZero(1, 2)` and `theme.PanelMaterial.NoSuchMethod()`."
	errs := checkMarkdownInlineCalls("docs/sample.md", badProse, imports, idx)
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors for invalid calls, got %d: %v", len(errs), errs)
	}
}

type packageTriadEntry struct {
	docsSlug    string
	skillSlug   string
	examplesDir string
}

// triadExemptPackages lists non-standalone public helper or asset subpackages
// that do not require an independent docs/skill/examples triad.
var triadExemptPackages = map[string]string{
	"ui/prop":         "reactive property type aliases and static helpers shared across component options",
	"ui/icons/brands": "nested brand-glyph asset subpackage documented with ui/icons",
}

// publicPackageTriadMap is the explicit, machine-checked mapping from every
// non-exempt public package (ui/* and x/*) to its repository engineering guide
// in docs/components/<docsSlug>.md, its consumer Skill L2 guide in
// .agents/skills/mila-ui/references/components/<skillSlug>.md, and its
// compilable example package in examples/<examplesDir>/.
var publicPackageTriadMap = map[string]packageTriadEntry{
	"ui/actioncluster":      {docsSlug: "action-cluster", skillSlug: "action-cluster", examplesDir: "actioncluster"},
	"ui/annotation":         {docsSlug: "text-annotation", skillSlug: "annotation", examplesDir: "annotation"},
	"ui/appearance":         {docsSlug: "appearance", skillSlug: "appearance", examplesDir: "appearance"},
	"ui/backdrop":           {docsSlug: "backdrop", skillSlug: "backdrop", examplesDir: "backdrop"},
	"ui/badge":              {docsSlug: "badge", skillSlug: "badge", examplesDir: "badge"},
	"ui/breadcrumb":         {docsSlug: "breadcrumb", skillSlug: "breadcrumb", examplesDir: "breadcrumb"},
	"ui/button":             {docsSlug: "button", skillSlug: "button", examplesDir: "button"},
	"ui/calendar":           {docsSlug: "calendar", skillSlug: "calendar", examplesDir: "calendar"},
	"ui/card":               {docsSlug: "expandable-card", skillSlug: "expandable-card", examplesDir: "expandablecard"},
	"ui/chart":              {docsSlug: "line-chart", skillSlug: "line-chart", examplesDir: "chart"},
	"ui/checkbox":           {docsSlug: "checkbox", skillSlug: "checkbox", examplesDir: "checkbox"},
	"ui/checkboxcard":       {docsSlug: "checkbox-cards", skillSlug: "checkbox-cards", examplesDir: "checkbox"},
	"ui/checklist":          {docsSlug: "task-checklist", skillSlug: "checklist", examplesDir: "taskchecklist"},
	"ui/codeblock":          {docsSlug: "code-block", skillSlug: "code-block", examplesDir: "codeblock"},
	"ui/codeeditor":         {docsSlug: "code-editor", skillSlug: "code-editor", examplesDir: "codeeditor"},
	"ui/codeinput":          {docsSlug: "input", skillSlug: "input", examplesDir: "input"},
	"ui/colorpicker":        {docsSlug: "color-picker", skillSlug: "color-picker", examplesDir: "colorpicker"},
	"ui/commandpalette":     {docsSlug: "command-palette", skillSlug: "command-palette", examplesDir: "commandpalette"},
	"ui/compare":            {docsSlug: "compare", skillSlug: "compare", examplesDir: "compare"},
	"ui/descriptions":       {docsSlug: "descriptions", skillSlug: "descriptions", examplesDir: "descriptions"},
	"ui/diffviewer":         {docsSlug: "diff-viewer", skillSlug: "diff-viewer", examplesDir: "diffviewer"},
	"ui/divider":            {docsSlug: "divider", skillSlug: "divider", examplesDir: "divider"},
	"ui/dropzone":           {docsSlug: "file-dropzone", skillSlug: "dropzone", examplesDir: "dropzone"},
	"ui/editabletext":       {docsSlug: "editable-text", skillSlug: "editable-text", examplesDir: "editabletext"},
	"ui/enveditor":          {docsSlug: "env-editor", skillSlug: "env-editor", examplesDir: "enveditor"},
	"ui/expandabletext":     {docsSlug: "expandable-text", skillSlug: "expandable-text", examplesDir: "expandabletext"},
	"ui/filetree":           {docsSlug: "file-tree", skillSlug: "file-tree", examplesDir: "filetree"},
	"ui/filter":             {docsSlug: "filter", skillSlug: "filter", examplesDir: "filter"},
	"ui/floatingpanel":      {docsSlug: "floating-panel", skillSlug: "floating-panel", examplesDir: "floatingpanel"},
	"ui/floatinput":         {docsSlug: "input", skillSlug: "input", examplesDir: "input"},
	"ui/gauge":              {docsSlug: "gauge", skillSlug: "gauge", examplesDir: "gauge"},
	"ui/heatmap":            {docsSlug: "activity-heatmap", skillSlug: "heatmap", examplesDir: "heatmap"},
	"ui/helptip":            {docsSlug: "help-tip", skillSlug: "helptip", examplesDir: "helptip"},
	"ui/holdbutton":         {docsSlug: "button", skillSlug: "button", examplesDir: "button"},
	"ui/hovercard":          {docsSlug: "hover-card", skillSlug: "hover-card", examplesDir: "hovercard"},
	"ui/iconpicker":         {docsSlug: "icon-picker", skillSlug: "icon-picker", examplesDir: "iconpicker"},
	"ui/icons":              {docsSlug: "morph-icon", skillSlug: "icons", examplesDir: "motion"},
	"ui/imageviewer":        {docsSlug: "image-viewer", skillSlug: "image-viewer", examplesDir: "imageviewer"},
	"ui/input":              {docsSlug: "input", skillSlug: "input", examplesDir: "input"},
	"ui/keybindings":        {docsSlug: "keybindings-settings", skillSlug: "keybindings-settings", examplesDir: "keybindings"},
	"ui/link":               {docsSlug: "link", skillSlug: "link", examplesDir: "link"},
	"ui/list":               {docsSlug: "list", skillSlug: "list", examplesDir: "list"},
	"ui/markdown":           {docsSlug: "markdown-reader", skillSlug: "markdown", examplesDir: "markdown"},
	"ui/markdowneditor":     {docsSlug: "markdown-editor", skillSlug: "markdown-editor", examplesDir: "markdowneditor"},
	"ui/menu":               {docsSlug: "menu", skillSlug: "menu", examplesDir: "menu"},
	"ui/menubar":            {docsSlug: "menubar", skillSlug: "menubar", examplesDir: "menu"},
	"ui/motion":             {docsSlug: "text-motion", skillSlug: "text-motion", examplesDir: "motion"},
	"ui/notification":       {docsSlug: "notification", skillSlug: "notification", examplesDir: "notification"},
	"ui/notificationcenter": {docsSlug: "notification-center", skillSlug: "notification-center", examplesDir: "notification"},
	"ui/numberinput":        {docsSlug: "input", skillSlug: "input", examplesDir: "input"},
	"ui/pagetransition":     {docsSlug: "page-transition", skillSlug: "page-transition", examplesDir: "motion"},
	"ui/pathpicker":         {docsSlug: "path-picker", skillSlug: "path-picker", examplesDir: "pathpicker"},
	"ui/picker":             {docsSlug: "picker", skillSlug: "picker", examplesDir: "picker"},
	"ui/pixelbutton":        {docsSlug: "button", skillSlug: "button", examplesDir: "button"},
	"ui/progressring":       {docsSlug: "progress-ring", skillSlug: "progress-ring", examplesDir: "progressring"},
	"ui/radiocard":          {docsSlug: "radio-cards", skillSlug: "radio-cards", examplesDir: "radiocards"},
	"ui/recorder":           {docsSlug: "recorder", skillSlug: "recorder", examplesDir: "recorder"},
	"ui/reorderlist":        {docsSlug: "reorderable-list", skillSlug: "reorder-list", examplesDir: "reorderablelist"},
	"ui/scrollprogress":     {docsSlug: "scroll-progress", skillSlug: "scroll-progress", examplesDir: "scrollprogress"},
	"ui/searchresults":      {docsSlug: "search-results", skillSlug: "search-results", examplesDir: "searchresults"},
	"ui/segmented":          {docsSlug: "segmented", skillSlug: "segmented", examplesDir: "segmented"},
	"ui/selectionbar":       {docsSlug: "selection-toolbar", skillSlug: "selection-bar", examplesDir: "selectiontoolbar"},
	"ui/settings":           {docsSlug: "settings", skillSlug: "settings", examplesDir: "toggle"}, // examples/toggle/setting_switch.go demonstrates settings.AutoSaveSwitch; switch to "settings" once examples/settings adds ui/settings examples.
	"ui/shortcut":           {docsSlug: "shortcut-recorder", skillSlug: "shortcut", examplesDir: "shortcut"},
	"ui/skeleton":           {docsSlug: "skeleton", skillSlug: "skeleton", examplesDir: "skeleton"},
	"ui/slideconfirm":       {docsSlug: "button", skillSlug: "button", examplesDir: "button"},
	"ui/slider":             {docsSlug: "slider", skillSlug: "slider", examplesDir: "slider"},
	"ui/spinner":            {docsSlug: "spinner", skillSlug: "spinner", examplesDir: "spinner"},
	"ui/split":              {docsSlug: "split", skillSlug: "split", examplesDir: "split"},
	"ui/spoiler":            {docsSlug: "spoiler", skillSlug: "spoiler", examplesDir: "spoiler"},
	"ui/status":             {docsSlug: "status-indicator", skillSlug: "status-indicator", examplesDir: "status"},
	"ui/statusbar":          {docsSlug: "status-bar", skillSlug: "status-bar", examplesDir: "statusbar"},
	"ui/stepper":            {docsSlug: "stepper", skillSlug: "stepper", examplesDir: "stepper"},
	"ui/surface":            {docsSlug: "surface", skillSlug: "surface", examplesDir: "dialog"},
	"ui/table":              {docsSlug: "table", skillSlug: "table", examplesDir: "table"},
	"ui/tableofcontents":    {docsSlug: "table-of-contents", skillSlug: "table-of-contents", examplesDir: "tableofcontents"},
	"ui/tabs":               {docsSlug: "tabs", skillSlug: "tabs", examplesDir: "tabs"},
	"ui/tag":                {docsSlug: "tag", skillSlug: "tag", examplesDir: "tag"},
	"ui/taginput":           {docsSlug: "tag-input", skillSlug: "tag-input", examplesDir: "taginput"},
	"ui/terrain":            {docsSlug: "activity-terrain", skillSlug: "terrain", examplesDir: "terrain"},
	"ui/textarea":           {docsSlug: "textarea", skillSlug: "textarea", examplesDir: "input"},
	"ui/textdiff":           {docsSlug: "text-diff", skillSlug: "text-diff", examplesDir: "textdiff"},
	"ui/theme":              {docsSlug: "foundation", skillSlug: "design-foundation", examplesDir: "appearance"},
	"ui/timer":              {docsSlug: "timer", skillSlug: "timer", examplesDir: "timer"},
	"ui/toggle":             {docsSlug: "toggle", skillSlug: "toggle", examplesDir: "toggle"},
	"ui/toolbar":            {docsSlug: "toolbar", skillSlug: "toolbar", examplesDir: "toolbar"},
	"ui/treetable":          {docsSlug: "tree-table", skillSlug: "tree-table", examplesDir: "treetable"},
	"ui/undobutton":         {docsSlug: "button", skillSlug: "button", examplesDir: "button"},
	"x/approval":            {docsSlug: "approval", skillSlug: "approval", examplesDir: "approval"},
	"x/changespanel":        {docsSlug: "changes-panel", skillSlug: "changes-panel", examplesDir: "changespanel"},
	"x/goal":                {docsSlug: "goal", skillSlug: "goal", examplesDir: "goal"},
	"x/modelpicker":         {docsSlug: "model-selector", skillSlug: "model-selector", examplesDir: "modelselector"},
	"x/composer":            {docsSlug: "composer", skillSlug: "composer", examplesDir: "composer"},
	"x/filepanel":           {docsSlug: "file-panel", skillSlug: "file-panel", examplesDir: "filepanel"},
	"x/inlineedit":          {docsSlug: "inline-edit", skillSlug: "inline-edit", examplesDir: "inlineedit"},
	"x/machineview":         {docsSlug: "machine-view", skillSlug: "machine-view", examplesDir: "machineview"},
	"x/messagenav":          {docsSlug: "message-navigation", skillSlug: "message-nav", examplesDir: "messagenav"},
	"x/contextmeter":        {docsSlug: "context-window", skillSlug: "context-meter", examplesDir: "contextmeter"},
	"ui/meter":              {docsSlug: "usage-meter", skillSlug: "usage-meter", examplesDir: "meter"},
	"x/quotapool":           {docsSlug: "quota-pool", skillSlug: "quota-pool", examplesDir: "quotapool"},
	"x/sendbutton":          {docsSlug: "send-button", skillSlug: "send-button", examplesDir: "sendbutton"},
	"x/session":             {docsSlug: "session-status", skillSlug: "session-status", examplesDir: "sessionstatus"},
	"x/sessioncanvas":       {docsSlug: "session-canvas", skillSlug: "session-canvas", examplesDir: "sessioncanvas"},
	"x/shell":               {docsSlug: "shell-layout", skillSlug: "shell", examplesDir: "shell"},
	"x/sidebar":             {docsSlug: "sidebar", skillSlug: "sidebar", examplesDir: "sidebar"},
	"x/speechbubble":        {docsSlug: "speech-bubble", skillSlug: "speech-bubble", examplesDir: "speechbubble"},
	"x/taskcard":            {docsSlug: "task-card", skillSlug: "task-card", examplesDir: "taskcard"},
	"x/taskmonitor":         {docsSlug: "task-monitor", skillSlug: "task-monitor", examplesDir: "taskmonitor"},
	"x/threadpanel":         {docsSlug: "thread-info", skillSlug: "thread-info", examplesDir: "threadinfo"},
	"x/planreview":          {docsSlug: "plan-review", skillSlug: "plan-review", examplesDir: "planreview"},
	"x/todo":                {docsSlug: "todo", skillSlug: "todo", examplesDir: "todo"},
	"x/toolcall":            {docsSlug: "tool-call", skillSlug: "tool-call", examplesDir: "toolcall"},
	"x/turnchanges":         {docsSlug: "turn-changes", skillSlug: "turn-changes", examplesDir: "turnchanges"},
	"x/working":             {docsSlug: "working-bar", skillSlug: "working", examplesDir: "working"},
}

func discoverPublicPackages(root string) ([]string, error) {
	seen := map[string]bool{}
	err := walkPublicPackages(root, func(_, name, _ string) error {
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		dir := path.Dir(name)
		if dir == "ui" || dir == "x" || slices.Contains(strings.Split(dir, "/"), "testdata") {
			return nil
		}
		seen[dir] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	pkgs := make([]string, 0, len(seen))
	for pkg := range seen {
		pkgs = append(pkgs, pkg)
	}
	slices.Sort(pkgs)
	return pkgs, nil
}

func exampleDirImportsPackage(root, examplesDir, pkg string) (dirExists bool, importsPkg bool) {
	fullDir := filepath.Join(root, "examples", filepath.FromSlash(examplesDir))
	entries, err := os.ReadDir(fullDir)
	if err != nil {
		return false, false
	}
	wantImport := modulePath + "/" + pkg
	fset := token.NewFileSet()
	hasNonTestGo := false
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		hasNonTestGo = true
		f, err := parser.ParseFile(fset, filepath.Join(fullDir, entry.Name()), nil, parser.ImportsOnly)
		if err != nil {
			continue
		}
		for _, imp := range fileImports(f) {
			if imp == wantImport {
				return true, true
			}
		}
	}
	return hasNonTestGo, false
}

func evaluatePackageTriadParity(
	root string,
	publicPkgs []string,
	triadMap map[string]packageTriadEntry,
	exempt map[string]string,
	canonicalGuides map[string][]string,
) (counts map[string]int, details map[string][]string, hardErrors []string) {
	counts = map[string]int{}
	details = map[string][]string{}
	present := make(map[string]bool, len(publicPkgs))
	for _, pkg := range publicPkgs {
		present[pkg] = true
		if reason, isExempt := exempt[pkg]; isExempt {
			if reason == "" {
				hardErrors = append(hardErrors, pkg+": exempt entry needs a non-empty reason")
			}
			continue
		}
		entry, ok := triadMap[pkg]
		if !ok {
			hardErrors = append(hardErrors, "missing publicPackageTriadMap entry: "+pkg)
			continue
		}
		if entry.docsSlug == "" {
			counts[pkg]++
			details[pkg] = append(details[pkg], "missing docs/components slug")
		} else {
			docPath := filepath.Join(root, "docs", "components", entry.docsSlug+".md")
			if info, err := os.Stat(docPath); err != nil || info.IsDir() {
				counts[pkg]++
				details[pkg] = append(details[pkg], "missing docs/components/"+entry.docsSlug+".md")
			}
		}
		if entry.skillSlug == "" {
			counts[pkg]++
			details[pkg] = append(details[pkg], "missing Skill L2 slug")
		} else {
			skillPath := filepath.Join(root, skillDirectory, "references", "components", entry.skillSlug+".md")
			if info, err := os.Stat(skillPath); err != nil || info.IsDir() {
				counts[pkg]++
				details[pkg] = append(details[pkg], "missing references/components/"+entry.skillSlug+".md")
			} else if !slices.Contains(canonicalGuides[entry.skillSlug], pkg) {
				counts[pkg]++
				details[pkg] = append(details[pkg], fmt.Sprintf("Skill L2 guide %q does not claim package %s", entry.skillSlug, pkg))
			}
		}
		if entry.examplesDir == "" {
			counts[pkg]++
			details[pkg] = append(details[pkg], "missing examples/ directory")
		} else {
			dirOK, impOK := exampleDirImportsPackage(root, entry.examplesDir, pkg)
			if !dirOK {
				counts[pkg]++
				details[pkg] = append(details[pkg], "missing examples/"+entry.examplesDir+" non-test Go sources")
			} else if !impOK {
				counts[pkg]++
				details[pkg] = append(details[pkg], fmt.Sprintf("examples/%s does not import %s", entry.examplesDir, pkg))
			}
		}
	}
	for pkg := range triadMap {
		if !present[pkg] {
			hardErrors = append(hardErrors, "stale publicPackageTriadMap entry: "+pkg)
		}
		if _, dup := exempt[pkg]; dup {
			hardErrors = append(hardErrors, "package listed in both publicPackageTriadMap and triadExemptPackages: "+pkg)
		}
	}
	for pkg := range exempt {
		if !present[pkg] {
			hardErrors = append(hardErrors, "stale triadExemptPackages entry: "+pkg)
		}
	}
	slices.Sort(hardErrors)
	return counts, details, hardErrors
}

// TestPublicPackageTriadParity ensures every non-exempt public package (ui/*
// and x/*) is explicitly mapped to and backed by a docs/components guide, a
// Skill L2 component reference, and a compilable examples/ package importing
// that public package.
func TestPublicPackageTriadParity(t *testing.T) {
	root := repoRoot(t)
	pkgs, err := discoverPublicPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	counts, details, hardErrors := evaluatePackageTriadParity(root, pkgs, publicPackageTriadMap, triadExemptPackages, catalogref.CanonicalGuidePackages)
	for _, msg := range hardErrors {
		t.Error(msg)
	}
	checkCountRatchet(t, rulePublicPackageTriadParity, counts, details)
}
