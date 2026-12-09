package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"strings"
	"testing"
)

func uiGateFiles(t *testing.T) map[string]productionFile {
	files := map[string]productionFile{}
	for name, f := range libraryFiles(t) {
		if strings.HasPrefix(name, "ui/") {
			files[name] = f
		}
	}
	return files
}

type stateFunction struct {
	file productionFile
	decl *ast.FuncDecl
}

type statePackage struct {
	functions map[string][]stateFunction
	types     map[string]bool
}

func indexStatePackage(files []productionFile) statePackage {
	pkg := statePackage{functions: map[string][]stateFunction{}, types: map[string]bool{}}
	for _, f := range files {
		declarationNodes(f.file, func(_ string, d ast.Decl) {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Body != nil {
					pkg.functions[d.Name.Name] = append(pkg.functions[d.Name.Name], stateFunction{f, d})
				}
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					ty := d.Specs[0].(*ast.TypeSpec)
					if !ty.Assign.IsValid() {
						pkg.types[ty.Name.Name] = true
					}
				}
			}
		})
	}
	return pkg
}

func stateParameter(f productionFile, e ast.Expr, pkg statePackage) bool {
	if f.info != nil {
		typ := f.info.TypeOf(e)
		if typ == nil {
			return false
		}
		p, ok := types.Unalias(typ).(*types.Pointer)
		if !ok {
			return false
		}
		named, ok := types.Unalias(p.Elem()).(*types.Named)
		return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Scope() == f.info.Scopes[f.file].Parent() && strings.HasSuffix(named.Obj().Name(), "State")
	}
	p, ok := syntaxAliasTarget(e).(*ast.StarExpr)
	if !ok {
		return false
	}
	n, ok := syntaxAliasTarget(p.X).(*ast.Ident)
	return ok && pkg.types[n.Name] && (n.Obj == nil || n.Obj.Kind == ast.Typ) && strings.HasSuffix(n.Name, "State")
}

func nilCondition(expr ast.Expr, f productionFile) (ast.Expr, token.Token) {
	cond, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL && cond.Op != token.NEQ {
		return nil, token.ILLEGAL
	}
	for _, pair := range [][2]ast.Expr{{cond.X, cond.Y}, {cond.Y, cond.X}} {
		if id, ok := ast.Unparen(pair[1]).(*ast.Ident); ok && id.Name == "nil" && gateBinding(f, id) == nil {
			return pair[0], cond.Op
		}
		if f.info != nil {
			if _, ok := calledObject(pair[1], f.info).(*types.Nil); ok {
				return pair[0], cond.Op
			}
		}
	}
	return nil, token.ILLEGAL
}

type nilStateBehavior struct {
	guarded, observesNil, panics bool
	allocations, boxes           int
}

type stateContract struct {
	key, doc, param string
	nilStateBehavior
}

func rendererStateContracts(f productionFile, pkg statePackage) []stateContract {
	var contracts []stateContract
	imports := f.importNames()
	declarationNodes(f.file, func(name string, decl ast.Decl) {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !fn.Name.IsExported() || fn.Body == nil || fn.Type.Results == nil {
			return
		}
		renders := false
		for _, result := range fn.Type.Results.List {
			if f.info != nil {
				renders = renders || sdkType(f.info.TypeOf(result.Type), "Element")
			} else {
				renders = renders || syntaxSDKType(result.Type, imports, "Element", 0)
			}
		}
		if !renders {
			return
		}
		for _, field := range fn.Type.Params.List {
			if !stateParameter(f, field.Type, pkg) {
				continue
			}
			if len(field.Names) == 0 {
				contracts = append(contracts, stateContract{key: f.file.Name.Name + "." + name, doc: fn.Doc.Text(), param: "state"})
			}
			for _, param := range field.Names {
				c := stateContract{key: f.file.Name.Name + "." + name, doc: fn.Doc.Text(), param: param.Name}
				c.nilStateBehavior = inspectNilState(pkg, stateFunction{f, fn}, param, map[*ast.Ident]bool{})
				contracts = append(contracts, c)
			}
		}
	})
	return contracts
}

func nilStateCondition(f productionFile, e ast.Expr, binding any) bool {
	if cond, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && (cond.Op == token.LOR || cond.Op == token.LAND) {
		return nilStateCondition(f, cond.X, binding) || nilStateCondition(f, cond.Y, binding)
	}
	target, op := nilCondition(e, f)
	return op == token.EQL && gateBinding(f, target) == binding
}

func builtinCall(f productionFile, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || id.Name != name {
		return false
	}
	if f.info == nil {
		return id.Obj == nil
	}
	return f.info.Uses[id] == types.Universe.Lookup(name)
}

func ephemeralStateValue(pkg statePackage, fn stateFunction, expr ast.Expr) bool {
	f := fn.file
	switch e := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		if e.Op != token.AND {
			return false
		}
		switch target := ast.Unparen(e.X).(type) {
		case *ast.CompositeLit:
			return true
		case *ast.Ident:
			pos := enclosingBindingPos(gateBinding(f, target))
			return pos >= fn.decl.Pos() && pos < fn.decl.End()
		}
	case *ast.CallExpr:
		if builtinCall(f, e, "new") {
			return true
		}
		if target, ok := localStateFunction(pkg, f, e); ok && target.decl.Recv == nil {
			return strings.HasPrefix(strings.ToLower(target.decl.Name.Name), "new")
		}
	}
	return false
}

func inspectNilState(pkg statePackage, fn stateFunction, param *ast.Ident, seen map[*ast.Ident]bool) nilStateBehavior {
	if seen[param] {
		return nilStateBehavior{}
	}
	seen[param] = true
	defer delete(seen, param)
	f := fn.file
	binding := gateBinding(f, param)
	if binding == nil || param.Name == "_" {
		return nilStateBehavior{}
	}
	var result nilStateBehavior
	aliases := map[any]bool{binding: true}
	gatePairs(fn.decl.Body, func(lhs, rhs ast.Expr) {
		id, ok := ast.Unparen(lhs).(*ast.Ident)
		if !ok || !aliases[gateBinding(f, rhs)] {
			return
		}
		if key := gateBinding(f, id); enclosingBindingPos(key) > fn.decl.Body.Pos() {
			aliases[key] = true
		}
	})
	// A one-statement wrapper may pass its state directly to a local renderer.
	if len(fn.decl.Body.List) == 1 {
		if ret, ok := fn.decl.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr); ok {
				if target, ok := localStateFunction(pkg, f, call); ok && target.decl.Recv == nil {
					i := 0
					for _, field := range target.decl.Type.Params.List {
						for _, name := range field.Names {
							if i < len(call.Args) && gateBinding(f, call.Args[i]) == binding {
								return inspectNilState(pkg, target, name, seen)
							}
							i++
						}
					}
				}
			}
		}
	}
	for n := range ast.Preorder(fn.decl.Body) {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			target, op := nilCondition(n, f)
			if op != token.ILLEGAL && aliases[gateBinding(f, target)] {
				result.observesNil = true
			}
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && aliases[gateBinding(f, sel.X)] {
				if target, ok := localStateFunction(pkg, f, n); ok && target.decl.Recv != nil {
					recv := target.decl.Recv.List[0].Names
					if len(recv) == 1 && inspectNilState(pkg, target, recv[0], seen).observesNil {
						result.observesNil = true
					}
				}
			}
		case *ast.IfStmt:
			nilBranch := false
			for alias := range aliases {
				if !nilStateCondition(f, n.Cond, alias) {
					continue
				}
				result.guarded = true
				nilBranch = true
				gatePairs(n.Body, func(lhs, rhs ast.Expr) {
					if gateBinding(f, lhs) != alias {
						return
					}
					if ephemeralStateValue(pkg, fn, rhs) {
						result.allocations++
					}
				})
			}
			if !nilBranch {
				continue
			}
			for _, stmt := range n.Body.List {
				if ret, ok := stmt.(*ast.ReturnStmt); ok {
					for _, e := range ret.Results {
						if call, ok := ast.Unparen(e).(*ast.CallExpr); ok && gateMember(f, call.Fun, mygoUIImportPath) == "Box" {
							result.boxes++
						}
					}
				}
			}
		}
	}
	// The guard must run before code can use the caller's state.
	for _, stmt := range fn.decl.Body.List {
		if guard, ok := stmt.(*ast.IfStmt); ok {
			target, op := nilCondition(guard.Cond, f)
			if op == token.EQL && gateBinding(f, target) == binding {
				for _, stmt := range guard.Body.List {
					if e, ok := stmt.(*ast.ExprStmt); ok {
						if call, ok := ast.Unparen(e.X).(*ast.CallExpr); ok && builtinCall(f, call, "panic") {
							result.panics = true
							break
						}
					}
					if _, ok := stmt.(*ast.ReturnStmt); ok {
						break
					}
				}
				break
			}
		}
		used := false
		for n := range ast.Preorder(stmt) {
			if id, ok := n.(*ast.Ident); ok && gateBinding(f, id) == binding {
				used = true
				break
			}
		}
		if used {
			break
		}
	}
	return result
}

func localStateFunction(pkg statePackage, f productionFile, call *ast.CallExpr) (stateFunction, bool) {
	if f.info != nil {
		fn, ok := calledObject(call.Fun, f.info).(*types.Func)
		if !ok {
			return stateFunction{}, false
		}
		for _, target := range pkg.functions[fn.Name()] {
			if target.file.info != nil && target.file.info.Defs[target.decl.Name] == fn {
				return target, true
			}
		}
		return stateFunction{}, false
	}
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if fun.Obj != nil {
			decl, ok := fun.Obj.Decl.(*ast.FuncDecl)
			return stateFunction{f, decl}, ok && decl.Recv == nil && decl.Body != nil
		}
		if list := pkg.functions[fun.Name]; len(list) == 1 && list[0].decl.Recv == nil {
			target := list[0]
			target.file.info = nil
			return target, true
		}
	case *ast.SelectorExpr:
		ty := syntaxReceiverType(fun.X, 0)
		if p, ok := ast.Unparen(ty).(*ast.StarExpr); ok {
			ty = p.X
		}
		id, ok := syntaxAliasTarget(ty).(*ast.Ident)
		if !ok {
			return stateFunction{}, false
		}
		for _, target := range pkg.functions[fun.Sel.Name] {
			if target.decl.Recv == nil {
				continue
			}
			recv := ast.Unparen(target.decl.Recv.List[0].Type)
			if p, ok := recv.(*ast.StarExpr); ok {
				recv = p.X
			}
			if n, ok := recv.(*ast.Ident); ok && n.Name == id.Name {
				target.file.info = nil
				return target, true
			}
		}
	}
	return stateFunction{}, false
}

func allRendererStateContracts(t *testing.T) []stateContract {
	packages := map[string][]productionFile{}
	for name, f := range uiGateFiles(t) {
		packages[path.Dir(name)] = append(packages[path.Dir(name)], f)
	}
	var out []stateContract
	for _, files := range packages {
		pkg := indexStatePackage(files)
		for _, f := range files {
			out = append(out, rendererStateContracts(f, pkg)...)
		}
	}
	return out
}

var optionalNilStateRenderers = map[string]string{
	"annotation.Reader":                            "Retires the previous mount using a hidden key-consuming sentinel.",
	"annotation.Review":                            "Retires the previous mount using a hidden key-consuming sentinel.",
	"appearance.SettingsPanel":                     "Keeps fallback settings state on the mounted panel.",
	"appearance.ThemePicker":                       "Keeps fallback picker state on the mounted view.",
	"button.UndoButton":                            "Shows a disabled control before caller state is available.",
	"calendar.Calendar":                            "Omits the calendar until a selection model is available.",
	"calendar.DatePicker":                          "Omits the single-date trigger while there is no field state.",
	"calendar.DateRangePicker":                     "Omits the date-range trigger while there is no field state.",
	"calendar.DateReel":                            "Keeps fallback date state on the mounted wheel card.",
	"calendar.DateReelPicker":                      "Keeps fallback picker state on the mounted trigger.",
	"card.Recap":                                   "Omits the recap while there is no disclosure state.",
	"card.ToolGroup":                               "Omits the group while its caller-owned model is unavailable.",
	"chart.BarChart":                               "Omits the chart while there is no trend state.",
	"chart.Sparkline":                              "Shows a static chart without point scrubbing.",
	"checklist.TodoPopover":                        "Omits the checklist trigger while there is no task state.",
	"commandpalette.Palette":                       "Retires the previous palette mount without opening a replacement.",
	"composer.Composer":                            "Keeps fallback composition state on the mounted editor.",
	"composer.GoalPopover":                         "Omits the floating goal control when there is no goal state.",
	"diffviewer.TurnChanges":                       "Shows every file without card-level collapse and overflow controls.",
	"dropzone.View":                                "Keeps fallback upload state on the mounted drop target.",
	"floatingpanel.Panel":                          "Retires the previous mounted panel without showing a replacement.",
	"floatingpanel.TextPanel":                      "Omits the editor until its draft state is available.",
	"floatingpanel.Trigger":                        "Omits the trigger until its anchor owner is available.",
	"heatmap.ActivityHeatmap":                      "Omits the heatmap while there is no activity state.",
	"imageviewer.Thumbnail":                        "Shows the thumbnail without opening a viewer on activation.",
	"imageviewer.Viewer":                           "Omits the overlay when no viewer state owns the image.",
	"inlineedit.View":                              "Keeps the selection view read-only.",
	"keybindings.Panel":                            "Keeps fallback settings state on the mounted panel.",
	"machineview.View":                             "Keeps disclosure and spotlight state on the mounted overview.",
	"markdown.FocusRail":                           "Omits the rail and content while there is no focus-rail state.",
	"markdown.MarkdownReader":                      "Omits the view while there is no document reader state.",
	"menu.ActionMenu":                              "Skips menu registration until there is anchor state.",
	"messagenav.Directory":                         "Omits the navigation list while there is no directory state.",
	"messagenav.Navigator":                         "Omits navigation until there is a reading index.",
	"messagenav.Rail":                              "Omits the navigation rail until there is a reading state.",
	"notification.NotificationViewport":            "Shows native toasts without host-side expiry or focus tracking.",
	"notification.NotificationViewportWithOptions": "Shows native toasts without host-side expiry or focus tracking.",
	"notificationcenter.Center":                    "Omits the notification center while there is no center state.",
	"pathpicker.Browser":                           "Omits the browser while there is no path-selection state.",
	"pathpicker.PathInput":                         "Omits the input while there is no path-selection state.",
	"pathpicker.PathPickerDialog":                  "Omits the modal while there is no path-selection state.",
	"quotapool.Rail":                               "Keeps fallback detail state on the mounted rail.",
	"shortcut.ConflictBanner":                      "Omits conflict controls when no recording is active.",
	"shortcut.Recorder":                            "Keeps fallback recording state on the mounted control.",
	"sidebar.ArchivedSessionsView":                 "Omits archived-session management without live view state.",
	"sidebar.WorkspaceEmptyFilterFooter":           "Consumes a stable key and suppresses the footer before filters exist.",
	"sidebar.WorkspaceSectionBar":                  "Consumes a stable key and suppresses the header before filters exist.",
	"spoiler.Text":                                 "Keeps the value concealed in a disabled control.",
	"tableofcontents.Navigation":                   "Keeps fallback reading state on the mounted navigation.",
	"taginput.Input":                               "Renders a disabled input using mounted local bookkeeping.",
	"taskcard.Card":                                "Shows expanded details without a disclosure control.",
	"taskmonitor.Panel":                            "Omits the monitor body when there is no task-monitor state.",
	"taskmonitor.Popover":                          "Omits the popup when there is no task-monitor state.",
	"terrain.ActivityTerrain":                      "Omits the stage while there is no terrain state.",
	"toolbar.Toolbar":                              "Keeps fallback overflow and focus state on the mounted toolbar.",
	"treetable.CollectionView":                     "Retains the collection chrome and omits tree rows without a model.",
	"treetable.TreeTable":                          "Omits the table while there is no tree state.",
}

func TestNoEphemeralNilStateAlloc(t *testing.T) {
	for _, c := range allRendererStateContracts(t) {
		if c.allocations > 0 {
			t.Errorf("%s allocates state when the caller passes nil", c.key)
		}
	}
}

func documentsNilState(c stateContract) bool {
	target := "(?:state|" + regexp.QuoteMeta(strings.ToLower(c.param)) + ")"
	pattern := "\\bnil " + target + "\\b|\\b" + target + " (?:is|==) nil\\b"
	return regexp.MustCompile(pattern).MatchString(strings.ToLower(strings.Join(strings.Fields(c.doc), " ")))
}

func TestRenderStateNilContract(t *testing.T) {
	actual := map[string]bool{}
	allowed := map[string]bool{}
	for key, reason := range optionalNilStateRenderers {
		if reason == "" {
			t.Errorf("%s needs a reason for accepting nil", key)
		}
		allowed[key] = true
	}
	for _, c := range allRendererStateContracts(t) {
		if c.boxes > 0 {
			t.Errorf("%s returns a bare Box when the caller passes nil", c.key)
		}
		if c.panics {
			continue
		}
		if c.observesNil {
			actual[c.key] = true
		}
		if !allowed[c.key] {
			t.Errorf("%s requires an entry panic for nil state or an explicit optional-state contract", c.key)
		} else if !documentsNilState(c) {
			t.Errorf("%s must document nil state", c.key)
		}
	}
	checkGateBudget(t, actual, allowed)
}

type apiField struct {
	key, name    string
	inStruct     bool
	field        *ast.Field
	callback     *ast.FieldList
	callbackType *types.Signature
}

func publicAPIFields(f productionFile) []apiField {
	var out []apiField
	add := func(prefix string, field *ast.Field, names []*ast.Ident, inStruct bool) {
		fieldInfo := apiField{key: prefix, field: field, inStruct: inStruct}
		if f.info != nil {
			fieldInfo.callbackType, _ = gateUnderlying(f, field.Type).(*types.Signature)
		} else if cb, ok := syntaxDeclType(field.Type).(*ast.FuncType); ok {
			fieldInfo.callback = cb.Params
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
			if !d.Name.IsExported() {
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
		for _, p := range field.callback.List {
			if ptr, ok := syntaxDeclType(p.Type).(*ast.StarExpr); ok && syntaxSDKType(ptr.X, f.importNames(), "Context", 0) {
				return true
			}
		}
	}
	return false
}

var frameworkContextCallbacks = map[string]bool{}

func TestCallbacksTakeNoContext(t *testing.T) {
	actual := map[string]bool{}
	for _, f := range uiGateFiles(t) {
		for _, field := range publicAPIFields(f) {
			if callbackContext(f, field) {
				actual[field.key] = true
			}
		}
	}
	checkGateBudget(t, actual, frameworkContextCallbacks)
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
	for filename, f := range uiGateFiles(t) {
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
	"CanMove":       true,
	"Compare":       true,
	"ConflictFunc":  true,
	"DisabledDate":  true,
	"Ease":          true,
	"FormatBubble":  true,
	"FormatJSON":    true,
	"FormatValue":   true,
	"HoverTrailing": true,
	"Query":         true,
	"Read":          true,
	"ScopesOverlap": true,
}

func structCallbackNames(f productionFile) map[string]bool {
	out := map[string]bool{}
	for _, field := range publicAPIFields(f) {
		if field.inStruct && field.name != "" && (field.callbackType != nil || field.callback != nil) && !eventField(field.name) {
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
	for _, f := range uiGateFiles(t) {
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
	for name, f := range uiGateFiles(t) {
		for _, field := range shadowSetFields(f) {
			t.Errorf("%s: %s uses a boolean presence flag", name, field)
		}
	}
}

var legacyStutteringIdentifiers = map[string]bool{
	"checkbox.CheckboxState":                       true,
	"badge.BadgeAccent":                            true,
	"badge.BadgeAnchorAuto":                        true,
	"badge.BadgeBottomEnd":                         true,
	"badge.BadgeBottomStart":                       true,
	"badge.BadgeBox":                               true,
	"badge.BadgeBrand":                             true,
	"badge.BadgeCircular":                          true,
	"badge.BadgeDanger":                            true,
	"badge.BadgeDefaultMax":                        true,
	"badge.BadgeDisplayText":                       true,
	"badge.BadgeMedium":                            true,
	"badge.BadgeNeutral":                           true,
	"badge.BadgeNoMax":                             true,
	"badge.BadgeRectangular":                       true,
	"badge.BadgeSmall":                             true,
	"badge.BadgeSuccess":                           true,
	"badge.BadgeTopEnd":                            true,
	"badge.BadgeTopStart":                          true,
	"badge.BadgeVisible":                           true,
	"badge.BadgeWarning":                           true,
	"calendar.CalendarDay":                         true,
	"calendar.CalendarMonth":                       true,
	"calendar.CalendarMultiple":                    true,
	"calendar.CalendarQuarter":                     true,
	"calendar.CalendarRange":                       true,
	"calendar.CalendarWeek":                        true,
	"calendar.CalendarYear":                        true,
	"checkbox.CheckboxGroup":                       true,
	"gauge.GaugeAccent":                            true,
	"gauge.GaugeDanger":                            true,
	"gauge.GaugeSuccess":                           true,
	"gauge.GaugeWarning":                           true,
	"input.InputGroup":                             true,
	"markdown.MarkdownReader":                      true,
	"menu.MenuAboveEnd":                            true,
	"menu.MenuAboveStart":                          true,
	"menu.MenuAfter":                               true,
	"menu.MenuBefore":                              true,
	"menu.MenuBelowEnd":                            true,
	"menu.MenuBelowStart":                          true,
	"menu.MenuControlCheckbox":                     true,
	"menu.MenuControlDefault":                      true,
	"menu.MenuControlSwitch":                       true,
	"menu.MenuControlVisibility":                   true,
	"notification.NotificationBottomEnd":           true,
	"notification.NotificationError":               true,
	"notification.NotificationInfo":                true,
	"notification.NotificationPlain":               true,
	"notification.NotificationStackCollapsible":    true,
	"notification.NotificationStackExpanded":       true,
	"notification.NotificationSuccess":             true,
	"notification.NotificationTopEnd":              true,
	"notification.NotificationViewport":            true,
	"notification.NotificationViewportWithOptions": true,
	"notification.NotificationWarning":             true,
	"slider.SliderInput":                           true,
	"split.SplitBoth":                              true,
	"split.SplitLayout":                            true,
	"split.SplitMain":                              true,
	"split.SplitSide":                              true,
	"status.StatusDone":                            true,
	"status.StatusFailed":                          true,
	"status.StatusIndicator":                       true,
	"status.StatusPending":                         true,
	"status.StatusRunning":                         true,
	"status.StatusUnknown":                         true,
	"stepper.StepperDots":                          true,
	"stepper.StepperIcons":                         true,
	"stepper.StepperNumbers":                       true,
	"tag.TagBrand":                                 true,
	"tag.TagDanger":                                true,
	"tag.TagMedium":                                true,
	"tag.TagMicro":                                 true,
	"tag.TagNeutral":                               true,
	"tag.TagProcessing":                            true,
	"tag.TagSuccess":                               true,
	"tag.TagWarning":                               true,
	"working.WorkingActivity":                      true,
	"working.WorkingBar":                           true,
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
			if d.Recv == nil {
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
	for _, f := range uiGateFiles(t) {
		for name := range stutteringIdentifiers(f) {
			actual[name] = true
		}
	}
	checkGateBudget(t, actual, legacyStutteringIdentifiers)
}
