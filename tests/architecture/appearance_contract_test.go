package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func hasContextInScope(f productionFile, pos token.Pos) bool {
	scope := f.info.Scopes[f.file].Innermost(pos)
	for s := scope; s != nil && s.Parent() != nil; s = s.Parent() {
		for _, name := range s.Names() {
			_, obj := scope.LookupParent(name, pos)
			if v, ok := obj.(*types.Var); ok && sdkType(v.Type(), "Context") {
				return true
			}
		}
	}
	return false
}

func tintName(s string) bool {
	s = strings.ToLower(s)
	return strings.HasSuffix(s, "tint") || strings.Contains(s, "tintintensity") || strings.Contains(s, "saturation")
}

// fieldType checks declared API types, using the import spelling in inactive files.
func fieldType(f productionFile, expr ast.Expr, path, name string) bool {
	if f.info != nil {
		t := f.info.TypeOf(expr)
		if path == "" {
			return types.Identical(t, types.Universe.Lookup(name).Type())
		}
		return namedType(t, path, name)
	}
	expr = syntaxAliasTarget(expr)
	if path != "" {
		return syntaxImportMember(expr, f.importNames(), path) == name
	}
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name && id.Obj == nil
}

func appearancePointer(f productionFile, expr ast.Expr) bool {
	if f.info != nil {
		ptr, ok := types.Unalias(f.info.TypeOf(expr)).(*types.Pointer)
		return ok && namedType(ptr.Elem(), milaThemeImportPath, "Appearance")
	}
	ptr, ok := syntaxDeclType(expr).(*ast.StarExpr)
	return ok && fieldType(f, ptr.X, milaThemeImportPath, "Appearance")
}

func tintField(f productionFile, expr ast.Expr) bool {
	if fn, ok := syntaxDeclType(expr).(*ast.FuncType); ok && fn.Params.NumFields() == 0 && fn.Results.NumFields() == 1 {
		expr = fn.Results.List[0].Type
	}
	return fieldType(f, expr, tokenStylePath, "Color") ||
		fieldType(f, expr, milaThemeImportPath, "Tint") ||
		fieldType(f, expr, milaUIPrefix+"status", "SessionDotSaturation")
}

func appearanceAPI(f productionFile, d ast.Decl) []string {
	var bad []string
	fields := func(list *ast.FieldList, fn string) {
		if list == nil {
			return
		}
		for _, field := range list.List {
			if appearancePointer(f, field.Type) {
				bad = append(bad, "appearance parameter or field")
			}
			if fn != "" {
				low := strings.ToLower(fn)
				control := strings.Contains(low, "tint") || strings.Contains(low, "monochrome")
				for _, id := range field.Names {
					control = control || tintName(id.Name) || strings.Contains(strings.ToLower(id.Name), "monochrome")
				}
				if control && (fieldType(f, field.Type, "", "bool") || fieldType(f, field.Type, "", "float32")) {
					bad = append(bad, fn+" tint parameter")
				}
				continue
			}
			for _, id := range field.Names {
				if !id.IsExported() {
					continue
				}
				low := strings.ToLower(id.Name)
				mono := strings.Contains(low, "monochrome")
				if mono && fieldType(f, field.Type, "", "bool") {
					bad = append(bad, id.Name)
				}
				if tintName(low) && !tintField(f, field.Type) {
					bad = append(bad, id.Name)
				}
			}
		}
	}
	switch v := d.(type) {
	case *ast.FuncDecl:
		if v.Name.IsExported() {
			fields(v.Type.Params, v.Name.Name)
			if v.Type.Results != nil {
				for _, r := range v.Type.Results.List {
					if appearancePointer(f, r.Type) {
						bad = append(bad, "appearance result")
					}
				}
			}
		}
	case *ast.GenDecl:
		for _, spec := range v.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.IsExported() {
				if st, ok := ts.Type.(*ast.StructType); ok {
					fields(st.Fields, "")
				}
			}
		}
	}
	return bad
}

func singleAppearanceResult(fn *ast.FuncLit) ast.Expr {
	if len(fn.Body.List) == 1 {
		if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			return ast.Unparen(ret.Results[0])
		}
	}
	return nil
}

func snapshotResolver(f productionFile, e ast.Expr) bool {
	switch gateMember(f, e, milaThemeImportPath) {
	case "TokensFor", "TokensPtrFor":
		return true
	}
	return false
}

// A native theme supplied by a painter or an explicit override is independent
// of the window scope. Reconstructing tokens from Context.Theme loses adopted
// roles, even when the resolver or the theme was saved under another name.
func scopedSnapshots(f productionFile) func(ast.Decl) []ast.Expr {
	resolve := appearanceAliases(f, func(e ast.Expr) bool { return snapshotResolver(f, e) })
	current := appearanceAliases(f, func(e ast.Expr) bool {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		return ok && gateMember(f, call.Fun, mygoUIImportPath) == "Current"
	})
	windowTheme := appearanceAliases(f, func(e ast.Expr) bool {
		sel := gateSelector(e, "Theme")
		return sel != nil && (current(sel.X) || sdkMethod(f, sel, "Context"))
	})
	window := appearanceAliases(f, func(e ast.Expr) bool {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			return false
		}
		if gateMember(f, call.Fun, mygoUIImportPath) == "Untrack" && len(call.Args) == 1 {
			arg := ast.Unparen(call.Args[0])
			if fn, ok := arg.(*ast.FuncLit); ok {
				result, ok := singleAppearanceResult(fn).(*ast.CallExpr)
				return ok && windowTheme(result.Fun)
			}
			return windowTheme(arg)
		}
		return windowTheme(call.Fun)
	})
	return func(d ast.Decl) []ast.Expr {
		inScope := func(e ast.Expr) bool {
			if f.info == nil {
				return syntaxContext(d, e.Pos(), f.importNames())
			}
			return hasContextInScope(f, e.Pos())
		}
		var bad []ast.Expr
		called := map[ast.Expr]bool{}
		for n := range ast.Preorder(d) {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 || !resolve(call.Fun) {
				continue
			}
			called[ast.Unparen(call.Fun)] = true
			arg := ast.Unparen(call.Args[0])
			id, _ := arg.(*ast.Ident)
			if window(arg) || id != nil && id.Obj == nil && id.Name == "nil" && inScope(arg) {
				bad = append(bad, call)
			}
		}
		for e := range referenceExpressions(d) {
			if !called[e] && snapshotResolver(f, e) && inScope(e) {
				bad = append(bad, e)
			}
		}
		return bad
	}
}

func TestAppearanceOwnership(t *testing.T) {
	for path, f := range libraryFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			continue
		}
		snapshots := scopedSnapshots(f)
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			key := path + " " + symbol
			if strings.HasPrefix(path, "ui/") {
				for _, bad := range appearanceAPI(f, d) {
					t.Errorf("%s: %s", key, bad)
				}
			}
			for _, e := range snapshots(d) {
				t.Errorf("%s: use TokensOf for scoped tokens: %s", key, types.ExprString(e))
			}
			for e := range referenceExpressions(d) {
				if gateMember(f, e, mygoUIImportPath) == "Themed" {
					t.Errorf("%s: use a scoped theme provider", key)
				}
			}
		})
	}
}

// rawBlackModeAllowlist records the exact verified references to
// theme.AppearanceBlack outside ui/theme/. Every remaining reference is pure
// mode-identity selection or labeling, an explicit black/white ink endpoint,
// or OLED preset normalization; visual branching belongs in
// theme.AppearanceTraits and theme.Tokens recipes.
var rawBlackModeAllowlist = map[string]int{
	"ui/appearance/summary.go":      6,
	"ui/appearance/theme_picker.go": 2,
	"ui/appearance/types.go":        2,
	"ui/codeblock/theme.go":         1,
	"ui/radiocard/appearance.go":    1,
}

func isBlackStringConst(tv types.TypeAndValue) bool {
	return tv.Value != nil && tv.Value.Kind() == constant.String && constant.StringVal(tv.Value) == "black"
}

func isBlackAppearanceConst(tv types.TypeAndValue) bool {
	return isBlackStringConst(tv) && namedType(tv.Type, milaThemeImportPath, "AppearanceMode")
}

func containsBlackAppearanceConst(info *types.Info, root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		if found {
			return false
		}
		if expr, ok := n.(ast.Expr); ok && isBlackAppearanceConst(info.Types[expr]) {
			found = true
			return false
		}
		return true
	})
	return found
}

func isStringConvertedAppearanceMode(info *types.Info, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	if tv, ok := info.Types[call.Fun]; !ok || !tv.IsType() {
		return false
	}
	if !types.Identical(info.TypeOf(call), types.Typ[types.String]) {
		return false
	}
	return namedType(info.TypeOf(call.Args[0]), milaThemeImportPath, "AppearanceMode")
}

func isSyntaxBlackStringConst(expr ast.Expr, imports map[string]string) bool {
	v := syntaxGateConstant(expr, imports, -1, 0)
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == "black"
}

// tokenField recognizes reads through the reactive reader as well as native
// snapshots. Unrelated models can also have fields named Mode or Preset.
func tokenField(f productionFile, field string) func(ast.Expr) bool {
	if f.info != nil {
		return func(e ast.Expr) bool {
			sel := gateSelector(e, field)
			if sel == nil {
				return false
			}
			typ := f.info.TypeOf(sel.X)
			if p, ok := types.Unalias(typ).(*types.Pointer); ok {
				typ = p.Elem()
			}
			return namedType(typ, milaThemeImportPath, "Tokens")
		}
	}
	resolver := appearanceAliases(f, func(e ast.Expr) bool {
		switch gateMember(f, e, milaThemeImportPath) {
		case "TokensFor", "TokensPtrFor", "Resolve", "ResolveOptions":
			return true
		}
		return false
	})
	reader := appearanceAliases(f, func(e ast.Expr) bool {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		return ok && gateMember(f, call.Fun, milaThemeImportPath) == "TokensOf"
	})
	tokens := appearanceAliases(f, func(e ast.Expr) bool {
		if call, ok := ast.Unparen(e).(*ast.CallExpr); ok {
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			return resolver(call.Fun) || ok && (sel.Sel.Name == "Get" || sel.Sel.Name == "Peek") && reader(sel.X)
		}
		typ := syntaxReceiverType(e, 0)
		if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
			typ = ptr.X
		}
		return fieldType(f, typ, milaThemeImportPath, "Tokens")
	})
	return func(e ast.Expr) bool {
		sel := gateSelector(e, field)
		return sel != nil && tokens(sel.X)
	}
}

func appearanceStringSource(e ast.Expr) ast.Expr {
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok && len(call.Args) == 1 {
		if id, ok := syntaxAliasTarget(call.Fun).(*ast.Ident); ok && id.Name == "string" && id.Obj == nil {
			return call.Args[0]
		}
	}
	return e
}

func presetBranches(f productionFile) []ast.Expr {
	preset := tokenField(f, "Preset")
	source := appearanceAliases(f, func(e ast.Expr) bool {
		return preset(appearanceStringSource(e))
	})
	usesPreset := func(e ast.Expr) bool { return source(appearanceStringSource(e)) }
	var bad []ast.Expr
	for n := range ast.Preorder(f.file) {
		switch x := n.(type) {
		case *ast.BinaryExpr:
			switch x.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				if !usesPreset(x.X) && !usesPreset(x.Y) {
					continue
				}
				bad = append(bad, x)
			}
		case *ast.SwitchStmt:
			if x.Tag != nil && usesPreset(x.Tag) {
				bad = append(bad, x.Tag)
			}
		}
	}
	return bad
}

func TestAppearancePresetBranches(t *testing.T) {
	for path, f := range libraryFiles(t) {
		if !strings.HasPrefix(path, "ui/theme/") {
			for _, expr := range presetBranches(f) {
				t.Errorf("%s: use a semantic token instead of branching on %s", path, types.ExprString(expr))
			}
		}
	}
}

func rawBlackModeRefs(f productionFile, root ast.Node) int {
	if f.info != nil {
		modeString := appearanceAliases(f, func(e ast.Expr) bool {
			return isStringConvertedAppearanceMode(f.info, e)
		})
		count := 0
		ast.Inspect(root, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok && isBlackAppearanceConst(f.info.Types[expr]) {
				count++
				return false
			}
			switch node := n.(type) {
			case *ast.BinaryExpr:
				if node.Op != token.EQL && node.Op != token.NEQ {
					return true
				}
				if modeString(node.X) && isBlackStringConst(f.info.Types[node.Y]) && !containsBlackAppearanceConst(f.info, node.Y) {
					count++
				}
				if modeString(node.Y) && isBlackStringConst(f.info.Types[node.X]) && !containsBlackAppearanceConst(f.info, node.X) {
					count++
				}
			case *ast.SwitchStmt:
				if node.Tag == nil || !modeString(node.Tag) {
					return true
				}
				for _, stmt := range node.Body.List {
					cc, ok := stmt.(*ast.CaseClause)
					if !ok {
						continue
					}
					for _, expr := range cc.List {
						if isBlackStringConst(f.info.Types[expr]) && !containsBlackAppearanceConst(f.info, expr) {
							count++
						}
					}
				}
			}
			return true
		})
		return count
	}

	imports := f.importNames()
	namedMapOrArray := map[string]bool{}
	mode := tokenField(f, "Mode")
	modeSource := appearanceAliases(f, func(e ast.Expr) bool {
		e = appearanceStringSource(e)
		if mode(e) || fieldType(f, syntaxReceiverType(e, 0), milaThemeImportPath, "AppearanceMode") {
			return true
		}
		if sel := gateSelector(e, "Mode"); sel != nil {
			typ := syntaxReceiverType(sel.X, 0)
			if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
				typ = ptr.X
			}
			return fieldType(f, typ, milaThemeImportPath, "AppearanceOptions")
		}
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		return ok && gateMember(f, call.Fun, milaThemeImportPath) == "ModeOf"
	})
	isMode := func(e ast.Expr) bool { return modeSource(appearanceStringSource(e)) }
	for n := range ast.Preorder(root) {
		if x, ok := n.(*ast.TypeSpec); ok {
			switch ast.Unparen(x.Type).(type) {
			case *ast.MapType, *ast.ArrayType:
				namedMapOrArray[x.Name.Name] = true
			}
		}
	}

	count := 0
	skipped := map[*ast.Ident]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Field:
			for _, name := range x.Names {
				skipped[name] = true
			}
		case *ast.LabeledStmt:
			if x.Label != nil {
				skipped[x.Label] = true
			}
		case *ast.BranchStmt:
			if x.Label != nil {
				skipped[x.Label] = true
			}
		case *ast.FuncDecl:
			if x.Name != nil {
				skipped[x.Name] = true
			}
		case *ast.TypeSpec:
			if x.Name != nil {
				skipped[x.Name] = true
			}
		case *ast.ValueSpec:
			for _, name := range x.Names {
				skipped[name] = true
			}
		case *ast.CompositeLit:
			isMapOrArray := false
			if x.Type != nil {
				switch t := ast.Unparen(x.Type).(type) {
				case *ast.MapType, *ast.ArrayType:
					isMapOrArray = true
				case *ast.Ident:
					isMapOrArray = namedMapOrArray[t.Name]
				}
			}
			if !isMapOrArray {
				for _, elt := range x.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						if id, ok := kv.Key.(*ast.Ident); ok {
							skipped[id] = true
						}
					}
				}
			}
		case *ast.BinaryExpr:
			if x.Op == token.EQL || x.Op == token.NEQ {
				if isMode(x.X) && isSyntaxBlackStringConst(x.Y, imports) {
					count++
				}
				if isMode(x.Y) && isSyntaxBlackStringConst(x.X, imports) {
					count++
				}
			}
		case *ast.SwitchStmt:
			if x.Tag != nil && isMode(x.Tag) {
				for _, stmt := range x.Body.List {
					cc, ok := stmt.(*ast.CaseClause)
					if !ok {
						continue
					}
					for _, expr := range cc.List {
						if isSyntaxBlackStringConst(expr, imports) {
							count++
						}
					}
				}
			}
		case *ast.CallExpr:
			if len(x.Args) == 1 && syntaxImportMember(syntaxAliasTarget(x.Fun), imports, milaThemeImportPath) == "AppearanceMode" {
				if isSyntaxBlackStringConst(x.Args[0], imports) {
					count++
					return false
				}
			}
		case *ast.SelectorExpr:
			skipped[x.Sel] = true
			if syntaxImportMember(x, imports, milaThemeImportPath) == "AppearanceBlack" {
				count++
				return false
			}
		case *ast.Ident:
			if !skipped[x] && syntaxImportMember(x, imports, milaThemeImportPath) == "AppearanceBlack" {
				count++
				return false
			}
		}
		return true
	})
	return count
}

func rawBlackModeCounts(files map[string]productionFile) map[string]int {
	actual := map[string]int{}
	for path, f := range files {
		if strings.HasPrefix(path, "ui/theme/") {
			continue
		}
		if n := rawBlackModeRefs(f, f.file); n > 0 {
			actual[path] = n
		}
	}
	return actual
}

func TestNoRawBlackModeBranching(t *testing.T) {
	checkGateBudget(t, rawBlackModeCounts(libraryFiles(t)), rawBlackModeAllowlist)
}

func syntaxContext(d ast.Decl, pos token.Pos, imports map[string]string) bool {
	for n := range ast.Preorder(d) {
		if pos < n.Pos() || pos > n.End() {
			continue
		}
		var lists []*ast.FieldList
		switch v := n.(type) {
		case *ast.FuncDecl:
			lists = []*ast.FieldList{v.Recv, v.Type.Params}
		case *ast.FuncLit:
			lists = []*ast.FieldList{v.Type.Params}
		}
		for _, list := range lists {
			if list == nil {
				continue
			}
			for _, field := range list.List {
				ptr, ok := syntaxDeclType(field.Type).(*ast.StarExpr)
				if ok && len(field.Names) > 0 && syntaxImportMember(syntaxAliasTarget(ptr.X), imports, mygoUIImportPath) == "Context" {
					return true
				}
			}
		}
	}
	return false
}
