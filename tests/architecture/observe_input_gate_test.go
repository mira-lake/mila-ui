package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strings"
	"testing"
)

const ruleDirectObserveInput = "direct_observe_input"

func hasPathSegment(rel, seg string) bool {
	return slices.Contains(strings.Split(rel, "/"), seg)
}

func isDirectObserveInputPath(rel string) bool {
	if strings.HasSuffix(rel, "_test.go") || hasPathSegment(rel, "testdata") {
		return false
	}
	if path.Dir(rel) == "internal/uishared/mount" {
		return false
	}
	return isPublicRelPath(rel) || strings.HasPrefix(rel, "internal/")
}

func isSDKElementTypeName(name string) bool {
	switch name {
	case "Element",
		"CalendarElement",
		"ChoiceElement",
		"FieldElement",
		"GridElement",
		"ImageElement",
		"ListElement",
		"MultiSelectElement",
		"OneTimeCodeElement",
		"OutlineTableElement",
		"RangeCalendarElement",
		"ShortcutRecorderElement",
		"SplitElement",
		"TableElement",
		"TextAreaElement",
		"TextInputElement",
		"TokenFieldElement":
		return true
	}
	return false
}

func isSDKElementConstructorName(name string) bool {
	switch name {
	case "Box", "Row", "Column", "Stack", "Text", "Button", "ButtonBase", "ScrollView",
		"Spacer", "Canvas", "Image", "Icon", "Themed", "Overlay", "Popup", "Tooltip",
		"TextField", "TextInput", "TextArea", "OneTimeCodeInput", "TokenField",
		"CheckBox", "Checkbox", "Switch", "Slider", "Progress", "Divider", "Spinner",
		"Menu", "Popover", "List", "GridView", "Table", "OutlineTable", "Tree", "TreeBase",
		"Split", "Calendar", "RangeCalendar", "ShortcutRecorder", "Field", "MultiSelect",
		"Segmented", "Tabs", "Fragment", "Scroll", "RichText":
		return true
	}
	return false
}

func isElementFluentMethodName(name string) bool {
	switch name {
	case "Style", "Children", "Disabled", "Hidden", "Label", "Description", "Tooltip",
		"Role", "Key", "OnClick", "OnHover", "OnPress", "OnKey", "OnFocus", "OnBlur",
		"PassThrough", "DimDisabled", "Checked", "Selected", "Focusable", "Cursor",
		"HitTest", "Draw", "DrawOver", "DrawUnder", "Ref", "ID",
		"KeepFocus", "OnFocusLeave", "OnFocusEnter", "TrackScroll", "Scrollbars",
		"TabStop", "AccessHidden", "IgnoreInput", "Expanded", "HasPopup", "Controls",
		"KeyShortcuts", "FocusRing", "FocusRingOffset", "Group", "Range", "Value",
		"Orientation", "FocusGroup":
		return true
	}
	return false
}

type syntaxResolvedType struct {
	expr       ast.Expr
	imports    map[string]string
	isSDKGuard bool
}

func unwrapSyntaxTypeExpr(expr ast.Expr) ast.Expr {
	for expr != nil {
		expr = ast.Unparen(expr)
		switch x := expr.(type) {
		case *ast.StarExpr:
			expr = x.X
		case *ast.IndexExpr:
			expr = x.X
		case *ast.IndexListExpr:
			expr = x.X
		default:
			return expr
		}
	}
	return nil
}

func lookupSyntaxTypeSpec(pkg *syntaxPackageIndex, expr ast.Expr, imports map[string]string) (string, *ast.TypeSpec, map[string]string) {
	cur := unwrapSyntaxTypeExpr(expr)
	cur, curImports := syntaxAliasTargetWithPackage(pkg, cur, imports)
	cur = unwrapSyntaxTypeExpr(cur)
	id, ok := cur.(*ast.Ident)
	if !ok {
		return "", nil, nil
	}
	if id.Obj != nil {
		if ts, ok := id.Obj.Decl.(*ast.TypeSpec); ok {
			return id.Name, ts, curImports
		}
	}
	if pkg != nil && pkg.types[id.Name] != nil {
		specImports := curImports
		if pkgImp := pkg.imports[id.Name]; pkgImp != nil {
			specImports = pkgImp
		}
		return id.Name, pkg.types[id.Name], specImports
	}
	return "", nil, nil
}

func lookupSyntaxStructField(pkg *syntaxPackageIndex, recv syntaxResolvedType, fieldName string) (syntaxResolvedType, bool) {
	if recv.isSDKGuard || recv.expr == nil {
		return syntaxResolvedType{}, false
	}
	level := []syntaxResolvedType{recv}
	visited := map[string]bool{}
	for depth := 0; depth <= 16 && len(level) > 0; depth++ {
		var next []syntaxResolvedType
		var found syntaxResolvedType
		matches := 0
		for _, cand := range level {
			typeName, ts, specImports := lookupSyntaxTypeSpec(pkg, cand.expr, cand.imports)
			if ts == nil {
				continue
			}
			if typeName != "" {
				if visited[typeName] {
					continue
				}
				visited[typeName] = true
			}
			st, ok := ast.Unparen(ts.Type).(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.Name == fieldName {
						found = syntaxResolvedType{expr: field.Type, imports: specImports}
						matches++
					}
				}
				if len(field.Names) == 0 {
					if syntaxEmbeddedFieldName(field.Type) == fieldName {
						found = syntaxResolvedType{expr: field.Type, imports: specImports}
						matches++
					} else {
						next = append(next, syntaxResolvedType{expr: field.Type, imports: specImports})
					}
				}
			}
		}
		if matches > 0 {
			return found, matches == 1
		}
		level = next
	}
	return syntaxResolvedType{}, false
}

func lookupSyntaxMethodResult(pkg *syntaxPackageIndex, recv syntaxResolvedType, methodName string) (syntaxResolvedType, bool) {
	if pkg == nil || recv.isSDKGuard || recv.expr == nil {
		return syntaxResolvedType{}, false
	}
	level := []syntaxResolvedType{recv}
	visited := map[string]bool{}
	for depth := 0; depth <= 16 && len(level) > 0; depth++ {
		var next []syntaxResolvedType
		var found syntaxResolvedType
		matches := 0
		for _, cand := range level {
			typeName, ts, specImports := lookupSyntaxTypeSpec(pkg, cand.expr, cand.imports)
			if typeName == "" {
				continue
			}
			if visited[typeName] {
				continue
			}
			visited[typeName] = true
			if pkg.methods[typeName][methodName] {
				if mr, ok := pkg.methodResults[typeName][methodName]; ok && mr.result != nil {
					found = syntaxResolvedType{expr: mr.result, imports: mr.imports}
					matches++
				} else {
					return syntaxResolvedType{}, false
				}
				continue
			}
			if ts == nil {
				continue
			}
			if st, ok := ast.Unparen(ts.Type).(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					if len(field.Names) == 0 {
						next = append(next, syntaxResolvedType{expr: field.Type, imports: specImports})
					}
				}
			}
		}
		if matches > 0 {
			return found, matches == 1
		}
		level = next
	}
	return syntaxResolvedType{}, false
}

func syntaxTypePromotesElementObserveInput(pkg *syntaxPackageIndex, file *ast.File, typ syntaxResolvedType) bool {
	if typ.isSDKGuard {
		return true
	}
	if typ.expr == nil {
		return false
	}
	level := []syntaxResolvedType{typ}
	visited := map[string]bool{}
	for depth := 0; depth <= 16 && len(level) > 0; depth++ {
		sdkMatches, localMatches := 0, 0
		var next []syntaxResolvedType
		for _, cand := range level {
			cur := unwrapSyntaxTypeExpr(cand.expr)
			cur, curImports := syntaxAliasTargetWithPackage(pkg, cur, cand.imports)
			cur = unwrapSyntaxTypeExpr(cur)
			if isSDKElementTypeName(syntaxImportMember(cur, curImports, mygoUIImportPath)) {
				sdkMatches++
				continue
			}
			typeName, ts, specImports := lookupSyntaxTypeSpec(pkg, cur, curImports)
			if typeName == "" || ts == nil {
				continue
			}
			if visited[typeName] {
				continue
			}
			visited[typeName] = true
			if syntaxHasLocalMethod(pkg, file, typeName, "ObserveInput") {
				localMatches++
				continue
			}
			st, ok := ast.Unparen(ts.Type).(*ast.StructType)
			if !ok {
				continue
			}
			directFieldMatch := false
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.Name == "ObserveInput" {
						directFieldMatch = true
						break
					}
				}
				if directFieldMatch {
					break
				}
				if len(field.Names) == 0 && syntaxEmbeddedFieldName(field.Type) == "ObserveInput" {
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
					next = append(next, syntaxResolvedType{expr: field.Type, imports: specImports})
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

func syntaxResolveExprType(pkg *syntaxPackageIndex, file *ast.File, expr ast.Expr, imports map[string]string, depth int) (syntaxResolvedType, bool) {
	if expr == nil || depth > 16 {
		return syntaxResolvedType{}, false
	}
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if x.Obj != nil {
			switch d := x.Obj.Decl.(type) {
			case *ast.Field:
				return syntaxResolvedType{expr: d.Type, imports: imports}, true
			case *ast.ValueSpec:
				if d.Type != nil {
					return syntaxResolvedType{expr: d.Type, imports: imports}, true
				}
				return syntaxResolveExprType(pkg, file, syntaxBindingValue(x), imports, depth+1)
			case *ast.TypeSpec:
				return syntaxResolvedType{expr: x, imports: imports}, true
			case *ast.AssignStmt:
				return syntaxResolveExprType(pkg, file, syntaxBindingValue(x), imports, depth+1)
			}
			return syntaxResolvedType{}, false
		}
		if pkg != nil {
			if v, ok := pkg.vars[x.Name]; ok {
				if v.typ != nil {
					return syntaxResolvedType{expr: v.typ, imports: v.imports}, true
				}
				return syntaxResolveExprType(pkg, nil, v.value, v.imports, depth+1)
			}
			if pkg.types[x.Name] != nil {
				specImports := imports
				if pkgImp := pkg.imports[x.Name]; pkgImp != nil {
					specImports = pkgImp
				}
				return syntaxResolvedType{expr: x, imports: specImports}, true
			}
		}
	case *ast.CompositeLit:
		return syntaxResolvedType{expr: x.Type, imports: imports}, true
	case *ast.StarExpr:
		resolved, ok := syntaxResolveExprType(pkg, file, x.X, imports, depth+1)
		if !ok {
			return syntaxResolvedType{}, false
		}
		if !resolved.isSDKGuard {
			if ptr, isPtr := ast.Unparen(resolved.expr).(*ast.StarExpr); isPtr {
				resolved.expr = ptr.X
			}
		}
		return resolved, true
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			return syntaxResolveExprType(pkg, file, x.X, imports, depth+1)
		}
	case *ast.IndexExpr:
		if resolved, ok := syntaxResolveExprType(pkg, file, x.X, imports, depth+1); ok && !resolved.isSDKGuard {
			switch ct := ast.Unparen(resolved.expr).(type) {
			case *ast.ArrayType:
				return syntaxResolvedType{expr: ct.Elt, imports: resolved.imports}, true
			case *ast.MapType:
				return syntaxResolvedType{expr: ct.Value, imports: resolved.imports}, true
			}
		}
		if isSDKElementTypeName(syntaxImportMember(x.X, imports, mygoUIImportPath)) {
			return syntaxResolvedType{expr: x, imports: imports}, true
		}
	case *ast.IndexListExpr:
		if isSDKElementTypeName(syntaxImportMember(x.X, imports, mygoUIImportPath)) {
			return syntaxResolvedType{expr: x, imports: imports}, true
		}
	case *ast.SelectorExpr:
		if isSDKElementTypeName(syntaxImportMember(x, imports, mygoUIImportPath)) {
			return syntaxResolvedType{expr: x, imports: imports}, true
		}
		if recv, ok := syntaxResolveExprType(pkg, file, x.X, imports, depth+1); ok {
			if field, ok := lookupSyntaxStructField(pkg, recv, x.Sel.Name); ok {
				return field, true
			}
		}
	case *ast.CallExpr:
		fun := unwrapGenericExpr(x.Fun)
		if isSDKElementConstructorName(syntaxImportMember(fun, imports, mygoUIImportPath)) {
			return syntaxResolvedType{isSDKGuard: true}, true
		}
		if len(x.Args) == 1 {
			if isSDKElementTypeName(syntaxImportMember(unwrapSyntaxTypeExpr(fun), imports, mygoUIImportPath)) {
				return syntaxResolvedType{expr: fun, imports: imports}, true
			}
			if _, ts, specImports := lookupSyntaxTypeSpec(pkg, fun, imports); ts != nil {
				return syntaxResolvedType{expr: fun, imports: specImports}, true
			}
		}
		switch fn := fun.(type) {
		case *ast.Ident:
			if fn.Obj != nil {
				if decl, ok := fn.Obj.Decl.(*ast.FuncDecl); ok {
					if res := firstFuncResultType(decl); res != nil {
						return syntaxResolvedType{expr: res, imports: imports}, true
					}
				}
			} else if pkg != nil {
				if pf, ok := pkg.funcs[fn.Name]; ok && pf.result != nil {
					return syntaxResolvedType{expr: pf.result, imports: pf.imports}, true
				}
			}
		case *ast.SelectorExpr:
			if fn.Sel.Name == "Resolve" && (syntaxSDKType(fn.X, imports, "Context", 0) || syntaxContextKeyCall(pkg, file, fn.X, imports, 0)) {
				return syntaxResolvedType{isSDKGuard: true}, true
			}
			if recv, ok := syntaxResolveExprType(pkg, file, fn.X, imports, depth+1); ok {
				if mr, ok := lookupSyntaxMethodResult(pkg, recv, fn.Sel.Name); ok {
					return mr, true
				}
				if isElementFluentMethodName(fn.Sel.Name) && syntaxTypePromotesElementObserveInput(pkg, file, recv) {
					return recv, true
				}
			}
		}
	}
	return syntaxResolvedType{}, false
}

func directObserveInputExprWithImports(pkg *syntaxPackageIndex, file *ast.File, expr ast.Expr, imports map[string]string, depth int) bool {
	if expr == nil || depth > 16 {
		return false
	}
	expr = ast.Unparen(expr)
	if id, ok := expr.(*ast.Ident); ok && id.Obj == nil && pkg != nil {
		if v, ok := pkg.vars[id.Name]; ok && v.value != nil {
			return directObserveInputExprWithImports(pkg, nil, v.value, v.imports, depth+1)
		}
		return false
	}
	sel := gateSelector(expr, "ObserveInput")
	if sel == nil {
		return false
	}
	recv, ok := syntaxResolveExprType(pkg, file, sel.X, imports, 0)
	if !ok {
		return false
	}
	return syntaxTypePromotesElementObserveInput(pkg, file, recv)
}

func directObserveInputExprInPackage(f productionFile, indexes []*syntaxPackageIndex, expr ast.Expr) bool {
	if f.info != nil {
		sel := gateSelector(expr, "ObserveInput")
		if sel == nil {
			return false
		}
		return methodOn(f.info, sel, mygoUIImportPath, "Element")
	}
	imports := f.importNames()
	if len(indexes) == 0 {
		return directObserveInputExprWithImports(nil, f.file, expr, imports, 0)
	}
	for _, pkg := range indexes {
		if directObserveInputExprWithImports(pkg, f.file, expr, imports, 0) {
			return true
		}
	}
	return false
}

func packageObserveInputAliases(f productionFile, pkgFiles []productionFile, indexes []*syntaxPackageIndex) func(ast.Expr) bool {
	seen := map[any]bool{}
	direct := func(pf productionFile, e ast.Expr) bool {
		return directObserveInputExprInPackage(pf, indexes, e)
	}
	if f.info != nil && len(pkgFiles) > 0 {
		for _, pf := range pkgFiles {
			if pf.info != f.info || pf.file == nil {
				continue
			}
			gatePairs(pf.file, func(lhs, rhs ast.Expr) {
				if dst := gateBinding(pf, lhs); dst != nil && direct(pf, rhs) {
					seen[dst] = true
				}
			})
		}
		for changed := true; changed; {
			changed = false
			for _, pf := range pkgFiles {
				if pf.info != f.info || pf.file == nil {
					continue
				}
				gatePairs(pf.file, func(lhs, rhs ast.Expr) {
					dst, src := gateBinding(pf, lhs), gateBinding(pf, rhs)
					if dst != nil && src != nil && seen[src] && !seen[dst] {
						seen[dst] = true
						changed = true
					}
				})
			}
		}
		return func(e ast.Expr) bool { return seen[gateBinding(f, e)] || direct(f, e) }
	}
	return appearanceAliases(f, func(e ast.Expr) bool {
		return direct(f, e)
	})
}

func scanDirectObserveInputInPackage(f productionFile, pkgFiles []productionFile, indexes []*syntaxPackageIndex, fset *token.FileSet, relPath string) []string {
	if f.file == nil || !isDirectObserveInputPath(relPath) {
		return nil
	}
	if f.info == nil && len(indexes) == 0 {
		if len(pkgFiles) > 0 {
			indexes = syntaxPackageIndexesForFile(f, pkgFiles)
		} else {
			indexes = []*syntaxPackageIndex{buildSyntaxPackageIndex(f)}
		}
	}
	obsFn := packageObserveInputAliases(f, pkgFiles, indexes)
	var hits []string
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		if obsFn(call.Fun) {
			hits = append(hits, fmt.Sprintf("%s Element.ObserveInput", posLabel(fset, relPath, call.Pos())))
		}
	}
	return hits
}

func scanDirectObserveInput(f productionFile, fset *token.FileSet, relPath string) []string {
	return scanDirectObserveInputInPackage(f, nil, nil, fset, relPath)
}

// TestNoDirectObserveInput ratchets direct ui.Element.ObserveInput calls
// across production packages in ui/, x/, and internal/ (excluding tests,
// testdata, and internal/uishared/mount itself). Host elements expose a single
// ObserveInput slot; new listeners must register through mount.ObserveInput so
// independent observers compose without clobbering one another.
func TestNoDirectObserveInput(t *testing.T) {
	fset := productionFileSet(t)
	files := productionFiles(t)

	allFiles := make(map[string]productionFile, len(files))
	for rel, f := range files {
		if isDirectObserveInputPath(rel) {
			allFiles[rel] = f
		}
	}

	// Also cover any internal/ production packages outside the preloaded set
	// using syntax-only parsing so newly added internal packages are enforced.
	if err := walkGoSources(repoRoot(t), "internal", func(name, filename string) error {
		if !isDirectObserveInputPath(name) {
			return nil
		}
		if _, ok := allFiles[name]; ok {
			return nil
		}
		parsed, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		allFiles[name] = newProductionFile(parsed, nil)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	paths := make([]string, 0, len(allFiles))
	for rel := range allFiles {
		paths = append(paths, rel)
	}
	slices.Sort(paths)

	byPkg := map[string][]productionFile{}
	for _, rel := range paths {
		pkg := path.Dir(rel)
		byPkg[pkg] = append(byPkg[pkg], allFiles[rel])
	}

	counts := map[string]int{}
	details := map[string][]string{}
	for _, rel := range paths {
		f := allFiles[rel]
		pkg := path.Dir(rel)
		var indexes []*syntaxPackageIndex
		if f.info == nil {
			indexes = syntaxPackageIndexesForFile(f, byPkg[pkg])
		}
		for _, hit := range scanDirectObserveInputInPackage(f, byPkg[pkg], indexes, fset, rel) {
			counts[pkg]++
			details[pkg] = append(details[pkg], hit)
		}
	}
	checkCountRatchet(t, ruleDirectObserveInput, counts, details)
}

func TestDirectObserveInputGateFixtures(t *testing.T) {
	fixtureTracks(t, `import (
	s "github.com/egoist/mygo/style"
	sdk "github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)
type wrappedElement struct {
	sdk.Element
}
type customRecorder struct{}
func (customRecorder) ObserveInput(sdk.InputEvent) {}

func check(el sdk.Element, in *sdk.TextInputElement, w wrappedElement, rec customRecorder) {
	// Direct, chained, fluent, promoted, aliased, and method-expression calls must be caught (8 hits).
	el.ObserveInput(func(sdk.InputEvent) {})
	sdk.Row().Style(s.Width(10)).ObserveInput(func(sdk.InputEvent) {})
	el.KeepFocus().ObserveInput(func(sdk.InputEvent) {})
	el.OnFocusLeave(func() {}).ObserveInput(func(sdk.InputEvent) {})
	in.ObserveInput(func(sdk.InputEvent) {})
	w.ObserveInput(func(sdk.InputEvent) {})
	obs := el.ObserveInput
	obs(func(sdk.InputEvent) {})
	sdk.Element.ObserveInput(el, func(sdk.InputEvent) {})

	// Shared multicast helper and unrelated ObserveInput methods must be allowed.
	mount.ObserveInput(el, func(sdk.InputEvent) {})
	rec.ObserveInput(sdk.InputEvent{})
}`, func(t *testing.T, f productionFile) {
		got := scanDirectObserveInput(f, nil, "ui/sample/view.go")
		if len(got) != 8 {
			t.Errorf("direct_observe_input = %d (%v), want 8", len(got), got)
		}
		if gotMount := scanDirectObserveInput(f, nil, "internal/uishared/mount/mount.go"); len(gotMount) != 0 {
			t.Errorf("internal/uishared/mount must be exempt, got %v", gotMount)
		}
		if gotTestdata := scanDirectObserveInput(f, nil, "ui/sample/testdata/fixture.go"); len(gotTestdata) != 0 {
			t.Errorf("testdata must be exempt, got %v", gotTestdata)
		}
		if gotTest := scanDirectObserveInput(f, nil, "ui/sample/view_test.go"); len(gotTest) != 0 {
			t.Errorf("test files must be exempt, got %v", gotTest)
		}
	})
}

func TestDirectObserveInputCrossFileFixtures(t *testing.T) {
	fileA := `import sdk "github.com/egoist/mygo/ui"

type aliasEl = sdk.Element
type wrappedHost struct{ sdk.Element }
type shadowedHost struct{ sdk.Element }
func (shadowedHost) ObserveInput(any) {}

type customRecorder struct{}
func (customRecorder) ObserveInput(any) {}

type holder struct {
	el      sdk.Element
	wrapped wrappedHost
	rec     customRecorder
}
func (h holder) getEl() sdk.Element { return h.el }

type outerHolder struct {
	holder
}

var sharedEl sdk.Element
var inferredEl = sdk.Box()
var sharedInput *sdk.TextInputElement
var sharedAlias aliasEl
var sharedWrapped wrappedHost
var sharedShadowed shadowedHost
var sharedRec customRecorder
var sharedHolder holder
var sharedOuter outerHolder
var sharedObs = sharedEl.ObserveInput

func getEl() sdk.Element { return sharedEl }
func makeHandler() func(sdk.InputEvent) { return func(sdk.InputEvent) {} }
`
	// fileB deliberately omits any import of github.com/egoist/mygo/ui.
	fileB := `
func triggerCrossFile(h holder, r customRecorder) {
	// All 15 Element-backed calls across file boundaries must be caught.
	sharedEl.ObserveInput(makeHandler())
	inferredEl.ObserveInput(makeHandler())
	sharedInput.ObserveInput(makeHandler())
	sharedAlias.ObserveInput(makeHandler())
	sharedWrapped.ObserveInput(makeHandler())
	sharedHolder.el.ObserveInput(makeHandler())
	sharedHolder.wrapped.ObserveInput(makeHandler())
	sharedOuter.el.ObserveInput(makeHandler())
	getEl().ObserveInput(makeHandler())
	h.getEl().ObserveInput(makeHandler())
	sharedEl.KeepFocus().ObserveInput(makeHandler())
	aliasEl.ObserveInput(sharedEl, makeHandler())
	obs := sharedEl.ObserveInput
	obs(makeHandler())
	sharedObs(makeHandler())
	h.el.ObserveInput(makeHandler())

	// Non-Element ObserveInput methods and shadowed local methods must be allowed.
	sharedRec.ObserveInput(nil)
	sharedHolder.rec.ObserveInput(nil)
	sharedOuter.rec.ObserveInput(nil)
	sharedShadowed.ObserveInput(nil)
	r.ObserveInput(nil)
}
`
	typedFiles := packageFixture(t, fileA, fileB)
	syntaxFiles := make([]productionFile, len(typedFiles))
	for i, pf := range typedFiles {
		syntaxFiles[i] = newProductionFile(pf.file, nil)
	}

	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typedFiles},
		{"syntax", syntaxFiles},
	} {
		t.Run(track.name, func(t *testing.T) {
			var indexes []*syntaxPackageIndex
			if track.files[1].info == nil {
				indexes = syntaxPackageIndexesForFile(track.files[1], track.files)
			}
			got := scanDirectObserveInputInPackage(track.files[1], track.files, indexes, nil, "ui/sample/b.go")
			if len(got) != 15 {
				t.Fatalf("cross-file direct_observe_input = %d (%v), want 15", len(got), got)
			}
		})
	}
}
