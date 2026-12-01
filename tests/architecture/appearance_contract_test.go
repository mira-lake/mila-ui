package architecture_test

import (
	"go/ast"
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
		return syntaxImportMember(expr, importedNames(f.file), path) == name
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
	for path, f := range productionFiles(t) {
		if strings.HasPrefix(path, "ui/theme/") {
			continue
		}
		imports := importedNames(f.file)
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
