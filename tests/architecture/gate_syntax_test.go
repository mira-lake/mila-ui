package architecture_test

import (
	"go/ast"
	"go/build/constraint"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

func syntaxBindingValue(id *ast.Ident) ast.Expr {
	if id.Obj == nil {
		return nil
	}
	switch d := id.Obj.Decl.(type) {
	case *ast.ValueSpec:
		for i, n := range d.Names {
			if n.Obj == id.Obj && i < len(d.Values) {
				return d.Values[i]
			}
		}
	case *ast.AssignStmt:
		if len(d.Lhs) == len(d.Rhs) {
			for i, lhs := range d.Lhs {
				if n, ok := lhs.(*ast.Ident); ok && n.Obj == id.Obj {
					return d.Rhs[i]
				}
			}
		}
	}
	return nil
}

type syntaxTypeIndex map[string]*ast.TypeSpec

type syntaxPackageVar struct {
	typ     ast.Expr
	value   ast.Expr
	imports map[string]string
}

type syntaxPackageFunc struct {
	result  ast.Expr
	imports map[string]string
}

type syntaxPackageIndex struct {
	types         syntaxTypeIndex
	imports       map[string]map[string]string
	methods       map[string]map[string]bool
	vars          map[string]syntaxPackageVar
	funcs         map[string]syntaxPackageFunc
	methodResults map[string]map[string]syntaxPackageFunc
}

func firstFuncResultType(decl *ast.FuncDecl) ast.Expr {
	if decl == nil || decl.Type == nil || decl.Type.Results == nil || len(decl.Type.Results.List) == 0 {
		return nil
	}
	return decl.Type.Results.List[0].Type
}

func buildSyntaxPackageIndex(files ...productionFile) *syntaxPackageIndex {
	idx := &syntaxPackageIndex{
		types:         syntaxTypeIndex{},
		imports:       map[string]map[string]string{},
		methods:       map[string]map[string]bool{},
		vars:          map[string]syntaxPackageVar{},
		funcs:         map[string]syntaxPackageFunc{},
		methodResults: map[string]map[string]syntaxPackageFunc{},
	}
	// Prefer active declarations when a type appears in both active and inactive files.
	for _, typed := range []bool{false, true} {
		for _, f := range files {
			if f.file == nil || (f.info != nil) != typed {
				continue
			}
			imports := f.importNames()
			for _, d := range f.file.Decls {
				switch decl := d.(type) {
				case *ast.GenDecl:
					switch decl.Tok {
					case token.TYPE:
						for _, spec := range decl.Specs {
							ts, ok := spec.(*ast.TypeSpec)
							if !ok {
								continue
							}
							idx.types[ts.Name.Name] = ts
							idx.imports[ts.Name.Name] = imports
						}
					case token.VAR:
						for _, spec := range decl.Specs {
							vs, ok := spec.(*ast.ValueSpec)
							if !ok {
								continue
							}
							for i, id := range vs.Names {
								if id.Name == "_" {
									continue
								}
								var val ast.Expr
								if i < len(vs.Values) {
									val = vs.Values[i]
								}
								if vs.Type == nil && val == nil {
									continue
								}
								idx.vars[id.Name] = syntaxPackageVar{
									typ:     vs.Type,
									value:   val,
									imports: imports,
								}
							}
						}
					}
				case *ast.FuncDecl:
					res := firstFuncResultType(decl)
					if decl.Recv == nil || len(decl.Recv.List) == 0 {
						if decl.Name != nil && decl.Name.Name != "_" && decl.Name.Name != "init" && res != nil {
							idx.funcs[decl.Name.Name] = syntaxPackageFunc{result: res, imports: imports}
						}
						continue
					}
					recvName := syntaxRecvTypeName(decl.Recv.List[0].Type)
					if recvName == "" {
						continue
					}
					if idx.methods[recvName] == nil {
						idx.methods[recvName] = map[string]bool{}
					}
					idx.methods[recvName][decl.Name.Name] = true
					if res != nil {
						if idx.methodResults[recvName] == nil {
							idx.methodResults[recvName] = map[string]syntaxPackageFunc{}
						}
						idx.methodResults[recvName][decl.Name.Name] = syntaxPackageFunc{result: res, imports: imports}
					}
				}
			}
		}
	}
	return idx
}

func fileBuildConstraint(f *ast.File) constraint.Expr {
	if f == nil {
		return nil
	}
	var plusLines []constraint.Expr
	for _, group := range f.Comments {
		if group.Pos() >= f.Package {
			break
		}
		for _, c := range group.List {
			if constraint.IsGoBuild(c.Text) {
				if expr, err := constraint.Parse(c.Text); err == nil {
					return expr
				}
			} else if constraint.IsPlusBuild(c.Text) {
				if expr, err := constraint.Parse(c.Text); err == nil {
					plusLines = append(plusLines, expr)
				}
			}
		}
	}
	if len(plusLines) == 0 {
		return nil
	}
	combined := plusLines[0]
	for _, next := range plusLines[1:] {
		combined = &constraint.AndExpr{X: combined, Y: next}
	}
	return combined
}

func collectConstraintTags(expr constraint.Expr, out map[string]struct{}) {
	switch e := expr.(type) {
	case *constraint.TagExpr:
		out[e.Tag] = struct{}{}
	case *constraint.NotExpr:
		collectConstraintTags(e.X, out)
	case *constraint.AndExpr:
		collectConstraintTags(e.X, out)
		collectConstraintTags(e.Y, out)
	case *constraint.OrExpr:
		collectConstraintTags(e.X, out)
		collectConstraintTags(e.Y, out)
	}
}

func isKnownGOOSTag(tag string) bool {
	switch tag {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios",
		"js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows":
		return true
	}
	return false
}

func isKnownGOARCHTag(tag string) bool {
	switch tag {
	case "386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le",
		"mipsle", "ppc64", "ppc64le", "riscv64", "s390x", "wasm":
		return true
	}
	return false
}

func validBuildTagAssignment(tags []string, mask int) bool {
	osCount, archCount := 0, 0
	for i, tag := range tags {
		if mask&(1<<i) == 0 {
			continue
		}
		if isKnownGOOSTag(tag) {
			osCount++
			if osCount > 1 {
				return false
			}
		}
		if isKnownGOARCHTag(tag) {
			archCount++
			if archCount > 1 {
				return false
			}
		}
	}
	return true
}

// syntaxPackageIndexesForFile builds one syntaxPackageIndex per distinct valid
// build-tag combination in which target participates, ensuring mutually
// exclusive build tracks never leak types or methods into target's index.
func syntaxPackageIndexesForFile(target productionFile, pkgFiles []productionFile) []*syntaxPackageIndex {
	targetExpr := fileBuildConstraint(target.file)
	exprs := make([]constraint.Expr, len(pkgFiles))
	tagSet := map[string]struct{}{}
	if targetExpr != nil {
		collectConstraintTags(targetExpr, tagSet)
	}
	for i, f := range pkgFiles {
		exprs[i] = fileBuildConstraint(f.file)
		if exprs[i] != nil {
			collectConstraintTags(exprs[i], tagSet)
		}
	}
	if len(tagSet) == 0 {
		return []*syntaxPackageIndex{buildSyntaxPackageIndex(pkgFiles...)}
	}
	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	if len(tags) > 10 {
		// Fall back to unconditional files plus target when tag fan-out is unusually wide.
		subset := make([]productionFile, 0, len(pkgFiles))
		for i, f := range pkgFiles {
			if exprs[i] == nil || f.file == target.file {
				subset = append(subset, f)
			}
		}
		return []*syntaxPackageIndex{buildSyntaxPackageIndex(subset...)}
	}

	tagPos := make(map[string]int, len(tags))
	for i, tag := range tags {
		tagPos[tag] = i
	}
	seenSubsets := map[string]bool{}
	var indexes []*syntaxPackageIndex
	buf := make([]byte, len(pkgFiles))
	limit := 1 << len(tags)
	for mask := range limit {
		if !validBuildTagAssignment(tags, mask) {
			continue
		}
		evalTag := func(tag string) bool {
			pos, ok := tagPos[tag]
			return ok && mask&(1<<pos) != 0
		}
		if targetExpr != nil && !targetExpr.Eval(evalTag) {
			continue
		}
		var subset []productionFile
		for i, f := range pkgFiles {
			if exprs[i] == nil || exprs[i].Eval(evalTag) {
				buf[i] = '1'
				subset = append(subset, f)
			} else {
				buf[i] = '0'
			}
		}
		key := string(buf)
		if seenSubsets[key] {
			continue
		}
		seenSubsets[key] = true
		indexes = append(indexes, buildSyntaxPackageIndex(subset...))
	}
	if len(indexes) == 0 {
		return []*syntaxPackageIndex{buildSyntaxPackageIndex(target)}
	}
	return indexes
}

func syntaxRecvTypeName(expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if p, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(p.X)
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
			return id.Name
		}
	case *ast.IndexListExpr:
		if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

func (pkg *syntaxPackageIndex) receiverType(e ast.Expr, depth int) ast.Expr {
	if pkg == nil {
		return syntaxTypeIndex(nil).receiverType(e, depth)
	}
	return pkg.types.receiverType(e, depth)
}

func syntaxReceiverType(e ast.Expr, depth int) ast.Expr {
	return syntaxTypeIndex(nil).receiverType(e, depth)
}

func (index syntaxTypeIndex) receiverType(e ast.Expr, depth int) ast.Expr {
	if depth > 16 {
		return nil
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if x.Obj == nil {
			if index[x.Name] != nil {
				return x
			}
			return nil
		}
		switch d := x.Obj.Decl.(type) {
		case *ast.Field:
			return d.Type
		case *ast.ValueSpec:
			if d.Type != nil {
				return d.Type
			}
		case *ast.TypeSpec:
			return x
		}
		return index.receiverType(syntaxBindingValue(x), depth+1)
	case *ast.CompositeLit:
		return x.Type
	case *ast.StarExpr:
		return index.receiverType(x.X, depth+1)
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			return index.receiverType(x.X, depth+1)
		}
	case *ast.SelectorExpr:
		if field := index.structField(x, depth+1); field != nil {
			return field.Type
		}
	}
	return nil
}

func syntaxStructField(s *ast.SelectorExpr) *ast.Field {
	return syntaxTypeIndex(nil).structField(s, 0)
}

func (index syntaxTypeIndex) structField(s *ast.SelectorExpr, depth int) *ast.Field {
	ty := index.receiverType(s.X, depth+1)
	if ptr, ok := syntaxDeclType(ty).(*ast.StarExpr); ok {
		ty = ptr.X
	}
	ty = syntaxDeclType(ty)
	for range 16 {
		id, ok := ty.(*ast.Ident)
		if !ok || id.Obj != nil || index[id.Name] == nil {
			break
		}
		ty = syntaxDeclType(index[id.Name].Type)
	}
	if st, ok := ty.(*ast.StructType); ok {
		for _, field := range st.Fields.List {
			for _, id := range field.Names {
				if id.Name == s.Sel.Name {
					return field
				}
			}
		}
	}
	return nil
}

// syntaxGateConstant folds numeric expressions whose definitions are available
// in the file. Unknown names and invalid combinations have no value.
func syntaxGateConstant(e ast.Expr, imports map[string]string, iotaValue, depth int) (value constant.Value) {
	if depth > 32 {
		return nil
	}
	defer func() {
		if recover() != nil {
			value = nil
		}
	}()
	fold := func(x ast.Expr) constant.Value { return syntaxGateConstant(x, imports, iotaValue, depth+1) }
	switch x := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		v := constant.MakeFromLiteral(x.Value, x.Kind, 0)
		if v.Kind() != constant.Unknown {
			return v
		}
	case *ast.Ident:
		if x.Obj != nil && x.Obj.Kind == ast.Con {
			index, ok := x.Obj.Data.(int)
			if !ok {
				index = -1
			}
			return syntaxGateConstant(syntaxBindingValue(x), imports, index, depth+1)
		}
		if x.Obj == nil && x.Name == "iota" && iotaValue >= 0 {
			return constant.MakeInt64(int64(iotaValue))
		}
		if x.Obj == nil && (x.Name == "true" || x.Name == "false") {
			return constant.MakeBool(x.Name == "true")
		}
	case *ast.UnaryExpr:
		if v := fold(x.X); v != nil {
			return constant.UnaryOp(x.Op, v, 0)
		}
	case *ast.BinaryExpr:
		a, b := fold(x.X), fold(x.Y)
		if a == nil || b == nil {
			return nil
		}
		if x.Op == token.SHL || x.Op == token.SHR {
			if n, ok := constant.Uint64Val(constant.ToInt(b)); ok && n < 4096 {
				return constant.Shift(a, x.Op, uint(n))
			}
			return nil
		}
		op := x.Op
		if op == token.QUO && a.Kind() == constant.Int && b.Kind() == constant.Int {
			op = token.QUO_ASSIGN
		}
		return constant.BinaryOp(a, op, b)
	case *ast.CallExpr:
		if len(x.Args) != 1 {
			return nil
		}
		v := fold(x.Args[0])
		if v == nil {
			return nil
		}
		if syntaxImportMember(x.Fun, imports, "time") == "Duration" {
			return constant.ToInt(v)
		}
		if id, ok := syntaxDeclType(x.Fun).(*ast.Ident); ok && id.Obj == nil {
			if typ, ok := types.Universe.Lookup(id.Name).(*types.TypeName); ok {
				if b, ok := typ.Type().Underlying().(*types.Basic); ok {
					if b.Info()&types.IsInteger != 0 {
						return constant.ToInt(v)
					}
					if b.Info()&types.IsFloat != 0 {
						return constant.ToFloat(v)
					}
				}
			}
		}
	}
	return nil
}

func syntaxAliasTarget(expr ast.Expr) ast.Expr {
	resolved, _ := syntaxAliasTargetWithPackage(nil, expr, nil)
	return resolved
}

func syntaxAliasTargetWithPackage(pkg *syntaxPackageIndex, expr ast.Expr, imports map[string]string) (ast.Expr, map[string]string) {
	for range 16 {
		expr = ast.Unparen(expr)
		id, ok := expr.(*ast.Ident)
		if !ok {
			return expr, imports
		}
		var decl *ast.TypeSpec
		nextImports := imports
		if id.Obj != nil {
			decl, _ = id.Obj.Decl.(*ast.TypeSpec)
		}
		if decl == nil && pkg != nil {
			decl = pkg.types[id.Name]
			if pkgImp := pkg.imports[id.Name]; pkgImp != nil {
				nextImports = pkgImp
			}
		}
		if decl == nil || !decl.Assign.IsValid() {
			return id, imports
		}
		expr = decl.Type
		imports = nextImports
		if p, ok := ast.Unparen(expr).(*ast.StarExpr); ok {
			expr = ast.Unparen(p.X)
		}
	}
	return expr, imports
}

func syntaxEmbeddedFieldName(expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if p, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(p.X)
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.IndexExpr:
		return syntaxEmbeddedFieldName(x.X)
	case *ast.IndexListExpr:
		return syntaxEmbeddedFieldName(x.X)
	}
	return ""
}

func syntaxContextKeyCall(pkg *syntaxPackageIndex, file *ast.File, expr ast.Expr, imports map[string]string, depth int) bool {
	if depth > 16 {
		return false
	}
	switch x := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Key" {
			return false
		}
		if syntaxSDKType(sel.X, imports, "Context", 0) {
			return true
		}
		if syntaxContextKeyCall(pkg, file, sel.X, imports, depth+1) {
			return true
		}
		return syntaxPromotedSDKMethodWithPackage(pkg, file, pkg.receiverType(sel.X, 0), "Key", imports, "Context", 0)
	case *ast.Ident:
		if val := syntaxBindingValue(x); val != nil {
			return syntaxContextKeyCall(pkg, file, val, imports, depth+1)
		}
	}
	return false
}

// syntaxPromotedSDKMethod follows local embedded types when no type checker
// is available. Resolution runs breadth-first by embedding depth so a shallower
// local method or field shadows deeper promoted SDK methods, and same-depth
// conflicts are rejected.
func syntaxPromotedSDKMethod(file *ast.File, typ ast.Expr, method string, imports map[string]string, sdkName string, depth int) bool {
	return syntaxPromotedSDKMethodWithPackage(nil, file, typ, method, imports, sdkName, depth)
}

type syntaxEmbedCandidate struct {
	typ     ast.Expr
	imports map[string]string
}

func syntaxHasLocalMethod(pkg *syntaxPackageIndex, file *ast.File, typeName, method string) bool {
	if pkg != nil {
		return pkg.methods[typeName][method]
	}
	if file == nil {
		return false
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && len(fn.Recv.List) > 0 && fn.Name.Name == method {
			if syntaxRecvTypeName(fn.Recv.List[0].Type) == typeName {
				return true
			}
		}
	}
	return false
}

func syntaxPromotedSDKMethodWithPackage(pkg *syntaxPackageIndex, file *ast.File, typ ast.Expr, method string, imports map[string]string, sdkName string, depth int) bool {
	if typ == nil || depth > 16 {
		return false
	}
	level := []syntaxEmbedCandidate{{typ: typ, imports: imports}}
	for d := depth; d <= 16 && len(level) > 0; d++ {
		sdkMatches, localMatches := 0, 0
		var next []syntaxEmbedCandidate
		for _, cand := range level {
			cur := ast.Unparen(cand.typ)
			if p, ok := cur.(*ast.StarExpr); ok {
				cur = ast.Unparen(p.X)
			}
			cur, curImports := syntaxAliasTargetWithPackage(pkg, cur, cand.imports)
			if syntaxSDKType(cur, curImports, sdkName, 0) {
				sdkMatches++
				continue
			}
			id, ok := cur.(*ast.Ident)
			if !ok {
				continue
			}
			var decl *ast.TypeSpec
			specImports := curImports
			if id.Obj != nil {
				decl, _ = id.Obj.Decl.(*ast.TypeSpec)
			}
			if decl == nil && pkg != nil {
				decl = pkg.types[id.Name]
				if pkgImp := pkg.imports[id.Name]; pkgImp != nil {
					specImports = pkgImp
				}
			}
			if decl == nil {
				continue
			}
			if syntaxHasLocalMethod(pkg, file, id.Name, method) {
				localMatches++
				continue
			}
			st, ok := ast.Unparen(decl.Type).(*ast.StructType)
			if !ok {
				continue
			}
			directFieldMatch := false
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.Name == method {
						directFieldMatch = true
						break
					}
				}
				if directFieldMatch {
					break
				}
				if len(field.Names) == 0 && syntaxEmbeddedFieldName(field.Type) == method {
					directFieldMatch = true
					break
				}
			}
			if directFieldMatch {
				localMatches++
				continue
			}
			for _, field := range st.Fields.List {
				if len(field.Names) == 0 {
					next = append(next, syntaxEmbedCandidate{typ: field.Type, imports: specImports})
				}
			}
		}
		if localMatches > 0 || sdkMatches > 0 {
			return localMatches == 0 && sdkMatches == 1
		}
		level = next
	}
	return false
}

func syntaxMethodExpression(f productionFile, sel *ast.SelectorExpr, name string) bool {
	imports := f.importNames()
	return syntaxSDKType(sel.X, imports, name, 0) && syntaxTypeExpression(sel.X, imports)
}

func syntaxTypeExpression(expr ast.Expr, imports map[string]string) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.StarExpr:
		return syntaxTypeExpression(e.X, imports)
	case *ast.Ident:
		return e.Obj != nil && e.Obj.Kind == ast.Typ || syntaxImportMember(e, imports, mygoUIImportPath) != ""
	case *ast.SelectorExpr:
		return syntaxImportMember(e, imports, mygoUIImportPath) != ""
	}
	return false
}
