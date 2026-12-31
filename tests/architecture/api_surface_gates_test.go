package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"
	"testing"
)

type apiField struct {
	key, name    string
	inStruct     bool
	field        *ast.Field
	callback     *ast.FuncType
	callbackType *types.Signature
}

func publicAPIFields(f productionFile) []apiField {
	var out []apiField
	add := func(prefix string, field *ast.Field, names []*ast.Ident, inStruct bool) {
		fieldInfo := apiField{key: prefix, field: field, inStruct: inStruct}
		if f.info != nil {
			fieldInfo.callbackType, _ = gateUnderlying(f, field.Type).(*types.Signature)
		} else if cb, ok := syntaxDeclType(field.Type).(*ast.FuncType); ok {
			fieldInfo.callback = cb
		}
		if len(names) == 0 {
			out = append(out, fieldInfo)
		}
		for _, name := range names {
			copy := fieldInfo
			copy.key += "." + name.Name
			copy.name = name.Name
			out = append(out, copy)
		}
	}
	declarationNodes(f.file, func(name string, decl ast.Decl) {
		prefix := f.file.Name.Name + "." + name
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !publicAPIFunction(d) {
				return
			}
			for _, field := range d.Type.Params.List {
				add(prefix, field, field.Names, false)
			}
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				return
			}
			spec := d.Specs[0].(*ast.TypeSpec)
			if !spec.Name.IsExported() {
				return
			}
			if st, ok := ast.Unparen(spec.Type).(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						if name.IsExported() {
							add(prefix, field, []*ast.Ident{name}, true)
						}
					}
					if len(field.Names) == 0 {
						add(prefix, field, nil, true)
					}
				}
			}
		}
	})
	return out
}

func callbackContext(f productionFile, field apiField) bool {
	if sig := field.callbackType; sig != nil {
		for v := range sig.Params().Variables() {
			if p, ok := types.Unalias(v.Type()).(*types.Pointer); ok && sdkType(p.Elem(), "Context") {
				return true
			}
		}
	}
	if field.callback != nil {
		for _, p := range field.callback.Params.List {
			if ptr, ok := syntaxDeclType(p.Type).(*ast.StarExpr); ok && syntaxSDKType(ptr.X, f.importNames(), "Context", 0) {
				return true
			}
		}
	}
	return false
}

func TestCallbacksTakeNoContext(t *testing.T) {
	actual := map[string]bool{}
	for _, f := range publicGateFiles(t) {
		for _, field := range publicAPIFields(f) {
			if callbackContext(f, field) {
				actual[field.key] = true
			}
		}
	}
	checkGateBudget(t, actual, nil)
}

func buttonSizeField(f productionFile, field apiField) bool {
	if f.info != nil {
		obj := calledObject(ast.Unparen(field.field.Type), f.info)
		if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == milaUIPrefix+"button" && obj.Name() == "Size" {
			return true
		}
		for typ := f.info.TypeOf(field.field.Type); typ != nil; {
			alias, ok := typ.(*types.Alias)
			if !ok {
				break
			}
			obj := alias.Obj()
			if obj.Pkg() != nil && obj.Pkg().Path() == milaUIPrefix+"button" && obj.Name() == "Size" {
				return true
			}
			typ = alias.Rhs()
		}
		return false
	}
	return syntaxImportMember(syntaxAliasTarget(field.field.Type), f.importNames(), milaUIPrefix+"button") == "Size"
}

func TestSharedControlSize(t *testing.T) {
	for filename, f := range publicGateFiles(t) {
		if path.Dir(filename) == "ui/button" {
			continue
		}
		for _, field := range publicAPIFields(f) {
			if buttonSizeField(f, field) {
				t.Errorf("%s must use theme.ControlSize", field.key)
			}
		}
	}
}

var allowedRenderSlotNames = map[string]bool{
	"ResultMark":       true,
	"RenderLevel":      true,
	"Actions":          true,
	"Attachments":      true,
	"Body":             true,
	"BottomDock":       true,
	"Build":            true,
	"Cards":            true,
	"Center":           true,
	"Composer":         true,
	"Configure":        true,
	"Content":          true,
	"ContextBar":       true,
	"ContextSlot":      true,
	"Conversation":     true,
	"Detail":           true,
	"Extra":            true,
	"Footer":           true,
	"Header":           true,
	"HeaderActions":    true,
	"HeaderCell":       true,
	"HeaderExtra":      true,
	"HeaderMetadata":   true,
	"HeaderTrailing":   true,
	"Icon":             true,
	"Layout":           true,
	"Leading":          true,
	"LeadingActions":   true,
	"LeadingControls":  true,
	"LeadingToolbar":   true,
	"LeftRail":         true,
	"Lower":            true,
	"Middle":           true,
	"Navigation":       true,
	"NavigationRail":   true,
	"Notice":           true,
	"Overview":         true,
	"Preview":          true,
	"Render":           true,
	"RenderCardFooter": true,
	"RenderFooter":     true,
	"RenderHTML":       true,
	"RenderMenu":       true,
	"RenderPreview":    true,
	"Rows":             true,
	"SessionView":      true,
	"SideAction":       true,
	"Status":           true,
	"Summary":          true,
	"Title":            true,
	"TitleBar":         true,
	"Tool":             true,
	"ToolSwitch":       true,
	"TopHeader":        true,
	"TopTray":          true,
	"Trailing":         true,
	"TrailingActions":  true,
	"TrailingToolbar":  true,
}
var allowedHookFieldNames = map[string]bool{
	"CanMove":               true,
	"CodeTarget":            true,
	"Compare":               true,
	"ConflictFunc":          true,
	"DisabledDate":          true,
	"DisabledReason":        true,
	"Ease":                  true,
	"FileLabel":             true,
	"FormatBubble":          true,
	"FormatJSON":            true,
	"FormatValue":           true,
	"HoverTrailing":         true,
	"Query":                 true,
	"Read":                  true,
	"ScopesOverlap":         true,
	"SessionTailActive":     true,
	"SteerDisabledReason":   true,
	"ValidateCommitMessage": true,
}

// A computed value reads signals without consuming an event. An element
// result normally builds content. A Func binding can also supply a live
// target element. Error results can report failure from an action.
func computedField(f productionFile, field apiField) bool {
	if allowedHookFieldNames[field.name] || allowedRenderSlotNames[field.name] {
		return false
	}
	elementReader := strings.HasSuffix(field.name, "Func")
	if sig := field.callbackType; sig != nil {
		if sig.Params().Len() != 0 || sig.Results().Len() == 0 {
			return false
		}
		for r := range sig.Results().Variables() {
			if rendererType(r.Type()) && !elementReader || types.Identical(r.Type(), types.Universe.Lookup("error").Type()) {
				return false
			}
		}
		return true
	}
	cb := field.callback
	if cb == nil || cb.Params.NumFields() != 0 || cb.Results.NumFields() == 0 {
		return false
	}
	for _, r := range cb.Results.List {
		typ := syntaxAliasTarget(r.Type)
		if rendererResult(f, typ) && !elementReader || types.ExprString(typ) == "error" {
			return false
		}
	}
	return true
}

func structCallbackNames(f productionFile) map[string]bool {
	out := map[string]bool{}
	for _, field := range publicAPIFields(f) {
		if field.inStruct && field.name != "" && (field.callbackType != nil || field.callback != nil) && !eventField(field.name) && !computedField(f, field) {
			out[field.name] = true
		}
	}
	return out
}

func TestEventCallbackNaming(t *testing.T) {
	actual := map[string]bool{}
	allowed := map[string]bool{}
	for name := range allowedRenderSlotNames {
		allowed[name] = true
	}
	for name := range allowedHookFieldNames {
		if allowed[name] {
			t.Errorf("%s cannot classify both a render slot and a policy hook", name)
		}
		allowed[name] = true
	}
	for _, f := range publicGateFiles(t) {
		for name := range structCallbackNames(f) {
			actual[name] = true
		}
	}
	checkGateBudget(t, actual, allowed)
}

func shadowSetFields(f productionFile) []string {
	var out []string
	for _, decl := range f.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			st, ok := ast.Unparen(typ.Type).(*ast.StructType)
			if !typ.Name.IsExported() || !ok {
				continue
			}
			for _, field := range st.Fields.List {
				if !boolField(f, field.Type) {
					continue
				}
				for _, name := range field.Names {
					if name.IsExported() && strings.HasSuffix(name.Name, "Set") {
						out = append(out, typ.Name.Name+"."+name.Name)
					}
				}
			}
		}
	}
	return out
}

func boolField(f productionFile, e ast.Expr) bool {
	if f.info != nil {
		ty := f.info.TypeOf(e)
		return ty != nil && types.Identical(types.Unalias(ty), types.Typ[types.Bool])
	}
	id, ok := syntaxDeclType(e).(*ast.Ident)
	return ok && id.Name == "bool" && id.Obj == nil
}

func TestNoShadowSetBooleans(t *testing.T) {
	for name, f := range publicGateFiles(t) {
		for _, field := range shadowSetFields(f) {
			t.Errorf("%s: %s uses a boolean presence flag", name, field)
		}
	}
}

// A component may have a reactive constructor alongside its static one.
// Require the static constructor to forward to the same element builder
// with a snapshot function, so a Func suffix alone cannot bypass naming.
func reactiveConstructor(f productionFile, fn *ast.FuncDecl, prefix string) bool {
	if fn.Name.Name != prefix+"Func" || fn.Type.Params.NumFields() != 1 || fn.Type.Results.NumFields() != 1 ||
		!rendererResult(f, fn.Type.Results.List[0].Type) {
		return false
	}
	read, ok := syntaxDeclType(fn.Type.Params.List[0].Type).(*ast.FuncType)
	if !ok || read.Params.NumFields() != 0 || read.Results.NumFields() == 0 {
		return false
	}
	for _, decl := range f.file.Decls {
		base, ok := decl.(*ast.FuncDecl)
		if !ok || base.Recv != nil || base.Name.Name != prefix || base.Type.Params.NumFields() != read.Results.NumFields() {
			continue
		}
		call := soleReturnCall(base)
		if call == nil || len(call.Args) != 1 || gateBinding(f, call.Fun) == nil || gateBinding(f, call.Fun) != gateBinding(f, fn.Name) {
			return false
		}
		snapshot, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if !ok || len(snapshot.Body.List) != 1 {
			return false
		}
		ret, ok := snapshot.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != read.Results.NumFields() {
			return false
		}
		for i, arg := range ret.Results {
			param := stateArgument(base.Type, i)
			if param == nil || gateBinding(f, arg) != gateBinding(f, param) {
				return false
			}
		}
		return true
	}
	return false
}

func stutteringIdentifiers(f productionFile) map[string]bool {
	out := map[string]bool{}
	pkg := f.file.Name.Name
	prefix := strings.ToUpper(pkg[:1]) + pkg[1:]
	check := func(name string, constructor bool) {
		if !ast.IsExported(name) {
			return
		}
		rest, ok := strings.CutPrefix(name, prefix)
		hasNew := !ok && strings.HasPrefix(name, "New")
		if hasNew {
			rest, ok = strings.CutPrefix(name[3:], prefix)
		}
		if ok && (rest == "" && (!constructor || hasNew) || rest != "" && (rest[0] >= 'A' && rest[0] <= 'Z' || rest[0] >= '0' && rest[0] <= '9')) {
			out[pkg+"."+name] = true
		}
	}
	for _, decl := range f.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && !reactiveConstructor(f, d, prefix) {
				check(d.Name.Name, true)
			}
		case *ast.GenDecl:
			if d.Tok != token.CONST {
				continue
			}
			for _, spec := range d.Specs {
				for _, id := range spec.(*ast.ValueSpec).Names {
					check(id.Name, false)
				}
			}
		}
	}
	return out
}

func TestNoPackageStutteringIdentifiers(t *testing.T) {
	actual := map[string]bool{}
	for _, f := range publicGateFiles(t) {
		for name := range stutteringIdentifiers(f) {
			actual[name] = true
		}
	}
	checkGateBudget(t, actual, nil)
}
