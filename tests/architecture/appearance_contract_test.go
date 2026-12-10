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
	ptr, ok := expr.(*ast.StarExpr)
	return ok && fieldType(f, ptr.X, milaThemeImportPath, "Appearance")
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
				if tintName(low) && !fieldType(f, field.Type, mygoUIImportPath, "Color") && !fieldType(f, field.Type, milaThemeImportPath, "Tint") && !fieldType(f, field.Type, milaUIPrefix+"status", "SessionDotSaturation") {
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

func TestAppearanceOwnership(t *testing.T) {
	actual := map[string]int{}
	for path, f := range libraryFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			continue
		}
		imports := f.importNames()
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			key := path + " " + symbol
			if strings.HasPrefix(path, "ui/") {
				for _, bad := range appearanceAPI(f, d) {
					t.Errorf("%s: %s", key, bad)
				}
			}
			for n := range ast.Preorder(d) {
				if f.info == nil {
					expr, ok := n.(ast.Expr)
					if !ok {
						continue
					}
					if syntaxImportMember(expr, imports, mygoUIImportPath) == "Themed" {
						actual[key]++
					}
					if syntaxImportMember(expr, imports, milaThemeImportPath) == "TokensFor" && syntaxContext(d, expr.Pos(), imports) {
						t.Errorf("%s: check scoped token lookup", key)
					}
					continue
				}
				id, ok := n.(*ast.Ident)
				if !ok {
					continue
				}
				obj := f.info.Uses[id]
				if packageFunction(obj, mygoUIImportPath, "Themed") {
					actual[key]++
				}
				if packageFunction(obj, milaThemeImportPath, "TokensFor") && hasContextInScope(f, id.Pos()) {
					t.Errorf("%s: use TokensOf", key)
				}
			}
		})
	}
	for _, err := range symbolDifferences(actual, map[string]int{
		"ui/input/group.go DecimalInput": 1, "ui/list/list.go List": 2,
		"ui/messagenav/rail.go rail": 2, "ui/messagenav/directory.go Directory": 2,
		"ui/searchresults/view.go Panel": 1, "ui/searchresults/matches.go (*panelView).matches": 1,
		"ui/filter/click_menu.go renderClickMenu": 2,
	}) {
		t.Error(err)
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
	"ui/checkbox/checkbox.go":       1,
	"ui/codeblock/theme.go":         1,
	"ui/radiocard/appearance.go":    5,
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

func collectModeStringVars(info *types.Info, root ast.Node) map[*types.Var]bool {
	vars := map[*types.Var]bool{}
	invalid := map[*types.Var]bool{}
	record := func(v *types.Var, rhs ast.Expr) {
		if v == nil || invalid[v] {
			return
		}
		if isStringConvertedAppearanceMode(info, rhs) {
			vars[v] = true
			return
		}
		delete(vars, v)
		invalid[v] = true
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			if len(stmt.Lhs) == len(stmt.Rhs) {
				for i, lhs := range stmt.Lhs {
					if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
						if obj, ok := info.ObjectOf(id).(*types.Var); ok {
							record(obj, stmt.Rhs[i])
						}
					}
				}
			}
		case *ast.ValueSpec:
			if len(stmt.Names) == len(stmt.Values) {
				for i, name := range stmt.Names {
					if obj, ok := info.Defs[name].(*types.Var); ok {
						record(obj, stmt.Values[i])
					}
				}
			}
		}
		return true
	})
	return vars
}

func isAppearanceModeStringExpr(info *types.Info, modeVars map[*types.Var]bool, expr ast.Expr) bool {
	if isStringConvertedAppearanceMode(info, expr) {
		return true
	}
	if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
		if v, ok := info.Uses[id].(*types.Var); ok && modeVars[v] {
			return true
		}
	}
	return false
}

func isSyntaxBlackStringConst(expr ast.Expr, imports map[string]string) bool {
	v := syntaxGateConstant(expr, imports, -1, 0)
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == "black"
}

func isSyntaxModeOperand(expr ast.Expr, imports map[string]string, modeVars, tokenVars map[string]bool) bool {
	e := ast.Unparen(expr)
	switch x := e.(type) {
	case *ast.CallExpr:
		if len(x.Args) == 1 {
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && id.Name == "string" {
				return isSyntaxModeOperand(x.Args[0], imports, modeVars, tokenVars)
			}
			if syntaxImportMember(syntaxAliasTarget(x.Fun), imports, milaThemeImportPath) == "ModeOf" {
				return true
			}
		}
	case *ast.SelectorExpr:
		if x.Sel.Name == "Mode" {
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok && tokenVars[id.Name] {
				return true
			}
			if call, ok := ast.Unparen(x.X).(*ast.CallExpr); ok {
				member := syntaxImportMember(syntaxAliasTarget(call.Fun), imports, milaThemeImportPath)
				if member == "TokensOf" || member == "TokensPtrOf" || member == "TokensFor" {
					return true
				}
			}
		}
	case *ast.Ident:
		return modeVars[x.Name]
	}
	return false
}

func rawBlackModeRefs(f productionFile, root ast.Node) int {
	if f.info != nil {
		modeVars := collectModeStringVars(f.info, root)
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
				if isAppearanceModeStringExpr(f.info, modeVars, node.X) && isBlackStringConst(f.info.Types[node.Y]) && !containsBlackAppearanceConst(f.info, node.Y) {
					count++
				}
				if isAppearanceModeStringExpr(f.info, modeVars, node.Y) && isBlackStringConst(f.info.Types[node.X]) && !containsBlackAppearanceConst(f.info, node.X) {
					count++
				}
			case *ast.SwitchStmt:
				if node.Tag == nil || !isAppearanceModeStringExpr(f.info, modeVars, node.Tag) {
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
	tokenVars := map[string]bool{}
	modeVars := map[string]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeSpec:
			switch ast.Unparen(x.Type).(type) {
			case *ast.MapType, *ast.ArrayType:
				namedMapOrArray[x.Name.Name] = true
			}
		case *ast.Field:
			t := ast.Unparen(x.Type)
			if star, ok := t.(*ast.StarExpr); ok {
				t = ast.Unparen(star.X)
			}
			member := syntaxImportMember(t, imports, milaThemeImportPath)
			for _, name := range x.Names {
				if member == "Tokens" || member == "AppearanceOptions" {
					tokenVars[name.Name] = true
				} else if member == "AppearanceMode" {
					modeVars[name.Name] = true
				}
			}
		case *ast.AssignStmt:
			if len(x.Lhs) == len(x.Rhs) {
				for i, lhs := range x.Lhs {
					id, ok := ast.Unparen(lhs).(*ast.Ident)
					if !ok {
						continue
					}
					rhs := ast.Unparen(x.Rhs[i])
					if call, ok := rhs.(*ast.CallExpr); ok {
						member := syntaxImportMember(syntaxAliasTarget(call.Fun), imports, milaThemeImportPath)
						if member == "TokensOf" || member == "TokensPtrOf" || member == "TokensFor" {
							tokenVars[id.Name] = true
						} else if member == "ModeOf" {
							modeVars[id.Name] = true
						}
					}
					if isSyntaxModeOperand(rhs, imports, modeVars, tokenVars) {
						modeVars[id.Name] = true
					}
				}
			}
		}
		return true
	})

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
				if isSyntaxModeOperand(x.X, imports, modeVars, tokenVars) && isSyntaxBlackStringConst(x.Y, imports) {
					count++
				}
				if isSyntaxModeOperand(x.Y, imports, modeVars, tokenVars) && isSyntaxBlackStringConst(x.X, imports) {
					count++
				}
			}
		case *ast.SwitchStmt:
			if x.Tag != nil && isSyntaxModeOperand(x.Tag, imports, modeVars, tokenVars) {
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
				ptr, ok := field.Type.(*ast.StarExpr)
				if ok && len(field.Names) > 0 && syntaxImportMember(ptr.X, imports, mygoUIImportPath) == "Context" {
					return true
				}
			}
		}
	}
	return false
}
