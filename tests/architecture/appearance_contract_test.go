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
		fieldType(f, expr, milaXPrefix+"session", "DotSaturation")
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
			if isPublicRelPath(path) {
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

func modeSwitchExcludesLightDark(sw *ast.SwitchStmt, isMode func(ast.Expr) bool, label func(ast.Expr) string) bool {
	if sw == nil || sw.Tag == nil || sw.Body == nil || !isMode(sw.Tag) {
		return false
	}
	var sawLight, sawDark, sawBlack, sawDefault bool
	for _, stmt := range sw.Body.List {
		cc, ok := stmt.(*ast.CaseClause)
		if !ok {
			continue
		}
		if len(cc.List) == 0 {
			sawDefault = true
			continue
		}
		for _, expr := range cc.List {
			switch label(expr) {
			case "light":
				sawLight = true
			case "dark":
				sawDark = true
			case "black":
				sawBlack = true
			}
		}
	}
	return sawDefault && sawLight && sawDark && !sawBlack
}

func collectModeBinOps(expr ast.Expr, chainOp, cmpOp token.Token, isMode func(ast.Expr) bool, label func(ast.Expr) string) (sawLight, sawDark bool) {
	expr = ast.Unparen(expr)
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return false, false
	}
	if bin.Op == chainOp {
		l1, d1 := collectModeBinOps(bin.X, chainOp, cmpOp, isMode, label)
		l2, d2 := collectModeBinOps(bin.Y, chainOp, cmpOp, isMode, label)
		return l1 || l2, d1 || d2
	}
	if bin.Op != cmpOp {
		return false, false
	}
	var hit string
	if isMode(bin.X) {
		hit = label(bin.Y)
	} else if isMode(bin.Y) {
		hit = label(bin.X)
	}
	return hit == "light", hit == "dark"
}

func modeExprExcludesLightDark(root ast.Node, isMode func(ast.Expr) bool, label func(ast.Expr) string) int {
	count := 0
	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.LAND {
				l, d := collectModeBinOps(x, token.LAND, token.NEQ, isMode, label)
				if l && d {
					count++
					return
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.NOT {
				l, d := collectModeBinOps(x.X, token.LOR, token.EQL, isMode, label)
				if l && d {
					count++
					return
				}
			}
		}
		ast.Inspect(n, func(child ast.Node) bool {
			if child == nil || child == n {
				return true
			}
			walk(child)
			return false
		})
	}
	walk(root)
	return count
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
		isModeAny := func(e ast.Expr) bool {
			return namedType(f.info.TypeOf(e), milaThemeImportPath, "AppearanceMode") || modeString(e)
		}
		modeLabel := func(e ast.Expr) string {
			tv := f.info.Types[e]
			if tv.Value != nil && tv.Value.Kind() == constant.String {
				return constant.StringVal(tv.Value)
			}
			return ""
		}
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
				if modeSwitchExcludesLightDark(node, isModeAny, modeLabel) {
					count++
				}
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
		count += modeExprExcludesLightDark(root, isModeAny, modeLabel)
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
	syntaxModeLabel := func(e ast.Expr) string {
		switch syntaxImportMember(syntaxAliasTarget(e), imports, milaThemeImportPath) {
		case "AppearanceLight":
			return "light"
		case "AppearanceDark":
			return "dark"
		case "AppearanceBlack":
			return "black"
		}
		if v := syntaxGateConstant(e, imports, -1, 0); v != nil && v.Kind() == constant.String {
			return constant.StringVal(v)
		}
		return ""
	}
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
			if modeSwitchExcludesLightDark(x, isMode, syntaxModeLabel) {
				count++
			}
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
	count += modeExprExcludesLightDark(root, isMode, syntaxModeLabel)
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

const (
	ruleNoComponentAccessibilityPrefs = "no_component_accessibility_prefs"
	ruleComponentAppearanceBranch     = "component_appearance_branch"
	ruleComponentStaticColorMix       = "component_static_color_mix"
)

func isThemeGovernanceExemptPath(relPath string) bool {
	if ns, rel, ok := trimPublicRelPath(relPath); ok {
		pkg := path.Dir(rel)
		if ns == "ui" && (pkg == "theme" || pkg == "icons/brands" || isExemptPaletteDataFile(pkg, path.Base(rel))) {
			return true
		}
	}
	return false
}

func isAccessibilityPrefField(pkg, field string) bool {
	switch field {
	case "HighContrast", "ReduceTransparency":
		return true
	case "ReduceMotion":
		return pkg != "ui/motion"
	default:
		return false
	}
}

func scanAccessibilityPrefReads(f productionFile, fset *token.FileSet, relPath, pkg string) []string {
	if pkg == "ui/theme" || f.file == nil {
		return nil
	}
	var isPrefs func(ast.Expr) bool
	if f.info != nil {
		isPrefs = func(expr ast.Expr) bool {
			typ := f.info.TypeOf(expr)
			if typ == nil {
				return false
			}
			if ptr, ok := types.Unalias(typ).(*types.Pointer); ok {
				typ = ptr.Elem()
			}
			return namedType(typ, mygoUIImportPath, "Preferences")
		}
	} else {
		directPrefs := func(expr ast.Expr) bool {
			if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
				if sel := gateSelector(call.Fun, "Preferences"); sel != nil {
					return true
				}
			}
			typ := syntaxReceiverType(expr, 0)
			if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
				typ = ptr.X
			}
			return fieldType(f, typ, mygoUIImportPath, "Preferences")
		}
		isPrefs = appearanceAliases(f, directPrefs)
	}

	var hits []string
	for n := range ast.Preorder(f.file) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !isAccessibilityPrefField(pkg, sel.Sel.Name) {
			continue
		}
		if isPrefs(sel.X) {
			hits = append(hits, fmt.Sprintf("%s Preferences.%s", posLabel(fset, relPath, sel.Pos()), sel.Sel.Name))
		}
	}
	return hits
}

func isAppearanceModeConstExpr(f productionFile, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	if f.info != nil {
		tv := f.info.Types[expr]
		if tv.Value != nil && tv.Value.Kind() == constant.String && namedType(tv.Type, milaThemeImportPath, "AppearanceMode") {
			switch constant.StringVal(tv.Value) {
			case "light", "dark", "black":
				return true
			}
		}
		return false
	}
	switch gateMember(f, expr, milaThemeImportPath) {
	case "AppearanceLight", "AppearanceDark", "AppearanceBlack":
		return true
	}
	return false
}

func isAppearanceModeExpr(f productionFile, expr ast.Expr, tokMode func(ast.Expr) bool) bool {
	if expr == nil {
		return false
	}
	if f.info != nil {
		return namedType(f.info.TypeOf(expr), milaThemeImportPath, "AppearanceMode")
	}
	if tokMode(expr) {
		return true
	}
	typ := syntaxReceiverType(expr, 0)
	if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
		typ = ptr.X
	}
	return fieldType(f, typ, milaThemeImportPath, "AppearanceMode")
}

func scanAppearanceBranches(f productionFile, fset *token.FileSet, relPath string) []themeRead {
	if f.file == nil || isThemeGovernanceExemptPath(relPath) {
		return nil
	}
	tokHighContrast := tokenField(f, "HighContrast")
	tokTraits := tokenField(f, "Traits")
	tokMode := tokenField(f, "Mode")
	modeExpr := appearanceAliases(f, func(expr ast.Expr) bool {
		return isAppearanceModeExpr(f, expr, tokMode)
	})

	var isTraitsReceiver func(ast.Expr) bool
	if f.info != nil {
		isTraitsReceiver = func(expr ast.Expr) bool {
			typ := f.info.TypeOf(expr)
			if typ == nil {
				return false
			}
			if ptr, ok := types.Unalias(typ).(*types.Pointer); ok {
				typ = ptr.Elem()
			}
			return namedType(typ, milaThemeImportPath, "AppearanceTraits")
		}
	} else {
		traitsDirect := func(expr ast.Expr) bool {
			if tokTraits(expr) {
				return true
			}
			if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && gateMember(f, call.Fun, milaThemeImportPath) == "TraitsFor" {
				return true
			}
			typ := syntaxReceiverType(expr, 0)
			if ptr, ok := ast.Unparen(typ).(*ast.StarExpr); ok {
				typ = ptr.X
			}
			return fieldType(f, typ, milaThemeImportPath, "AppearanceTraits")
		}
		isTraitsReceiver = appearanceAliases(f, traitsDirect)
	}

	var hits []themeRead
	for n := range ast.Preorder(f.file) {
		switch node := n.(type) {
		case *ast.SelectorExpr:
			if isTraitsReceiver(node.X) {
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentAppearanceBranch, "Traits."+node.Sel.Name, node))
			} else if tokHighContrast(node) {
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentAppearanceBranch, "Tokens.HighContrast", node))
			}
		case *ast.CallExpr:
			if gateMember(f, node.Fun, milaThemeImportPath) == "TraitsFor" {
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentAppearanceBranch, "theme.TraitsFor", node))
			}
		case *ast.BinaryExpr:
			if node.Op != token.EQL && node.Op != token.NEQ {
				continue
			}
			if isAppearanceModeConstExpr(f, node.X) || isAppearanceModeConstExpr(f, node.Y) ||
				modeExpr(node.X) || modeExpr(node.Y) {
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentAppearanceBranch, "mode compare", node))
			}
		case *ast.SwitchStmt:
			matched := false
			if node.Tag != nil && modeExpr(node.Tag) {
				matched = true
			}
			if !matched && node.Body != nil {
				for _, stmt := range node.Body.List {
					cc, ok := stmt.(*ast.CaseClause)
					if !ok {
						continue
					}
					for _, expr := range cc.List {
						if isAppearanceModeConstExpr(f, expr) {
							matched = true
							break
						}
					}
					if matched {
						break
					}
				}
			}
			if matched {
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentAppearanceBranch, "mode switch", node))
			}
		}
	}
	return hits
}

func isStaticColorMixName(name string) bool {
	switch name {
	case "Mix", "MixOklab", "Blend", "WithAlpha", "Lighten", "Darken":
		return true
	}
	return false
}

func scanStaticColorMixes(f productionFile, fset *token.FileSet, relPath string) []themeRead {
	if f.file == nil || isThemeGovernanceExemptPath(relPath) {
		return nil
	}
	constVars := collectConstOnlyVars(f, func(v constant.Value) bool { return v != nil }, true)
	byteVars := collectConstOnlyVars(f, alphaByteConstant, false)
	byteRefs := alphaByteReferences(f)
	propagateAppearanceAliases(f, byteRefs)

	mixFn := appearanceAliases(f, func(e ast.Expr) bool {
		if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok && isStaticColorMixName(sel.Sel.Name) && colorOperand(f, sel.X) {
			return true
		}
		if name := gateMember(f, e, milaThemeImportPath); isStaticColorMixName(name) {
			return true
		}
		if name := gateMember(f, e, tokenStylePath); isStaticColorMixName(name) {
			return true
		}
		return false
	})

	var hits []themeRead
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			continue
		}
		if withStaticAlphaByte(f, call, byteRefs, byteVars) {
			hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentStaticColorMix, "WithAlpha8(static)", call))
			continue
		}
		if mixFn(call.Fun) {
			weightArg := call.Args[len(call.Args)-1]
			if staticTokenNumber(f, weightArg, constVars) {
				label := types.ExprString(call.Fun)
				if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
					label = sel.Sel.Name
				}
				hits = append(hits, newThemeRead(f, fset, relPath, ruleComponentStaticColorMix, label+"(static)", call))
			}
		}
	}
	return hits
}

// TestThemeGovernanceRatchets enforces theme boundary ratchets across reusable
// component library packages (ui/* excluding ui/theme, x/*, and
// internal/uishared/*). The interactive demo host under internal/gallery is
// outside reusable component scope.
//   - no_component_accessibility_prefs: only ui/theme reads system contrast/transparency preferences.
//   - component_appearance_branch: components consume semantic tokens/recipes rather than branching on Traits, HighContrast, or AppearanceMode.
//   - component_static_color_mix: components avoid static-weight color mixing outside ui/theme while allowing dynamic animation interpolation.
func TestThemeGovernanceRatchets(t *testing.T) {
	fset := productionFileSet(t)
	files := libraryFiles(t)
	paths := make([]string, 0, len(files))
	for rel := range files {
		if isPublicRelPath(rel) || strings.HasPrefix(rel, "internal/uishared/") {
			paths = append(paths, rel)
		}
	}
	slices.Sort(paths)

	prefsCounts, prefsDetails := map[string]int{}, map[string][]string{}
	branchCounts, branchDetails := map[string]int{}, map[string][]string{}
	mixCounts, mixDetails := map[string]int{}, map[string][]string{}

	permissions := readRegistry{readCounts(identityReads), readCounts(recipeReads), readCounts(drawingReads)}
	for _, rel := range paths {
		f := files[rel]
		pkg := path.Dir(rel)
		for _, detail := range scanAccessibilityPrefReads(f, fset, rel, pkg) {
			prefsCounts[pkg]++
			prefsDetails[pkg] = append(prefsDetails[pkg], detail)
		}
		if pkg == recipePackage {
			for _, name := range invalidRecipeExports(f) {
				t.Errorf("%s: unexpected recipe export %s", rel, name)
			}
		}
		for _, r := range append(scanAppearanceBranches(f, fset, rel), scanStaticColorMixes(f, fset, rel)...) {
			if permissions.consume(f, r) {
				continue
			}
			switch pkg {
			case recipePackage, "internal/uishared/paintutil", "ui/icons", "ui/appearance":
				t.Errorf("unregistered theme use: %s", r)
			}
			if r.key.rule == ruleComponentAppearanceBranch {
				branchCounts[pkg]++
				branchDetails[pkg] = append(branchDetails[pkg], r.String())
			} else {
				mixCounts[pkg]++
				mixDetails[pkg] = append(mixDetails[pkg], r.String())
			}
		}
	}
	for _, k := range permissions.stale() {
		t.Errorf("unused theme permission: %+v", k)
	}

	t.Run(ruleNoComponentAccessibilityPrefs, func(t *testing.T) {
		checkCountRatchet(t, ruleNoComponentAccessibilityPrefs, prefsCounts, prefsDetails)
	})
	t.Run(ruleComponentAppearanceBranch, func(t *testing.T) {
		checkCountRatchet(t, ruleComponentAppearanceBranch, branchCounts, branchDetails)
	})
	t.Run(ruleComponentStaticColorMix, func(t *testing.T) {
		checkCountRatchet(t, ruleComponentStaticColorMix, mixCounts, mixDetails)
	})
}
