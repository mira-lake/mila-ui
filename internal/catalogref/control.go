package catalogref

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

const modulePath = "github.com/mira-lake/mila-ui"

// GenericBase unwraps parenthesized or generic index expressions around a call
// target so qualified selectors like button.Button[string] resolve to button.Button.
func GenericBase(expr ast.Expr) ast.Expr {
	switch x := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return ast.Unparen(x.X)
	case *ast.IndexListExpr:
		return ast.Unparen(x.X)
	default:
		return x
	}
}

// RendersControl reports whether fn is a public rendering control entry point.
// Only a direct element result or an overlay builder signature identifies a
// control; constructors, state types, callbacks, and style helpers return false.
func RendersControl(fn *ast.FuncDecl, imports map[string]string) bool {
	if fn == nil || fn.Recv != nil || !fn.Name.IsExported() || fn.Type == nil {
		return false
	}
	var params []*ast.Field
	if fn.Type.Params != nil {
		params = fn.Type.Params.List
	}
	if fn.Type.Results == nil || fn.Type.Results.NumFields() == 0 {
		return buildsOverlay(fn.Type, imports)
	}
	// Style and Apply helpers return an existing element for chaining.
	if len(params) > 0 && (strings.HasPrefix(fn.Name.Name, "Style") || strings.HasPrefix(fn.Name.Name, "Apply")) &&
		isElement(params[0].Type, imports) {
		return false
	}
	for _, field := range fn.Type.Results.List {
		result := ast.Unparen(field.Type)
		if isElement(result, imports) {
			return true
		}
		// Hover cards expose the mounted panel through a reader.
		if reader, ok := result.(*ast.IndexExpr); ok && uiTypeName(reader.X, imports) == "Reader" &&
			uiTypeName(reader.Index, imports) == "Element" {
			return true
		}
	}
	return false
}

func isElement(expr ast.Expr, imports map[string]string) bool {
	if ptr, ok := ast.Unparen(expr).(*ast.StarExpr); ok {
		name := uiTypeName(GenericBase(ptr.X), imports)
		return strings.HasSuffix(name, "Element") || name == "MenuParts"
	}
	return uiTypeName(expr, imports) == "Element"
}

// Dialogs, drawers and anchored popups mount through an open signal, BoolValue
// type parameter, prop.Bool slot, or supplied menu parts without returning the
// transient panel.
func buildsOverlay(ft *ast.FuncType, imports map[string]string) bool {
	if ft.Params == nil {
		return false
	}
	boolParams := boolValueTypeParams(ft.TypeParams, imports)
	var open, anchor, content, menu, options bool
	for _, field := range ft.Params.List {
		switch x := ast.Unparen(field.Type).(type) {
		case *ast.StarExpr:
			menu = menu || uiTypeName(x.X, imports) == "MenuParts"
			if signal, ok := ast.Unparen(x.X).(*ast.IndexExpr); ok && uiTypeName(signal.X, imports) == "Signal" {
				if id, ok := ast.Unparen(signal.Index).(*ast.Ident); ok && id.Name == "bool" {
					open = true
				}
			}
		case *ast.FuncType:
			content = content || (x.Params == nil || x.Params.NumFields() == 0) && (x.Results == nil || x.Results.NumFields() == 0)
		case *ast.SelectorExpr:
			anchor = anchor || uiTypeName(x, imports) == "Element"
			open = open || propTypeName(x, imports) == "Bool"
		case *ast.Ident:
			options = options || strings.HasSuffix(x.Name, "Options")
			open = open || boolParams[x.Name]
		}
	}
	if menu {
		return options
	}
	if anchor {
		return open && (content || options)
	}
	return open && content && options
}

func boolValueTypeParams(typeParams *ast.FieldList, imports map[string]string) map[string]bool {
	if typeParams == nil || len(typeParams.List) == 0 {
		return nil
	}
	var out map[string]bool
	for _, field := range typeParams.List {
		if !isBoolConstraint(field.Type, imports) {
			continue
		}
		if out == nil {
			out = make(map[string]bool, len(field.Names))
		}
		for _, id := range field.Names {
			out[id.Name] = true
		}
	}
	return out
}

func isBoolConstraint(expr ast.Expr, imports map[string]string) bool {
	switch x := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		return uiTypeName(x, imports) == "BoolValue" || propTypeName(x, imports) == "Bool"
	case *ast.BinaryExpr:
		if x.Op == token.OR {
			return isBoolConstraint(x.X, imports) || isBoolConstraint(x.Y, imports)
		}
	}
	return false
}

func uiTypeName(expr ast.Expr, imports map[string]string) string {
	if sel, ok := ast.Unparen(expr).(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && imports[id.Name] == "github.com/egoist/mygo/ui" {
			return sel.Sel.Name
		}
	}
	return ""
}

func propTypeName(expr ast.Expr, imports map[string]string) string {
	if sel, ok := ast.Unparen(expr).(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && imports[id.Name] == modulePath+"/ui/prop" {
			return sel.Sel.Name
		}
	}
	return ""
}

// FamilyPackageIndex maps Gallery form family names to unique public packages.
// A family name matches either a unique public Go package name (highest
// precedence) or a unique public package exporting a rendering control named
// <Control> or <PkgName><Control>.
type FamilyPackageIndex struct {
	pkgNames map[string][]string
	controls map[string][]string
}

// NewFamilyPackageIndex constructs an empty family-to-package index.
func NewFamilyPackageIndex() *FamilyPackageIndex {
	return &FamilyPackageIndex{
		pkgNames: make(map[string][]string),
		controls: make(map[string][]string),
	}
}

func appendUniqueSorted(slice []string, value string) []string {
	if slices.Contains(slice, value) {
		return slice
	}
	slice = append(slice, value)
	slices.Sort(slice)
	return slice
}

// AddPackage registers a public package's Go package name.
func (idx *FamilyPackageIndex) AddPackage(pkgPath, pkgName string) {
	if pkgPath == "" || pkgName == "" {
		return
	}
	key := strings.ToLower(pkgName)
	idx.pkgNames[key] = appendUniqueSorted(idx.pkgNames[key], pkgPath)
}

// AddControl registers an exported rendering control name (and pkgName+controlName)
// belonging to pkgPath.
func (idx *FamilyPackageIndex) AddControl(pkgPath, pkgName, controlName string) {
	if pkgPath == "" || controlName == "" {
		return
	}
	key := strings.ToLower(controlName)
	idx.controls[key] = appendUniqueSorted(idx.controls[key], pkgPath)
	if pkgName != "" {
		qualified := strings.ToLower(pkgName + controlName)
		idx.controls[qualified] = appendUniqueSorted(idx.controls[qualified], pkgPath)
	}
}

// Resolve returns the unique public package owning family, plus the full sorted
// candidate list for diagnostics when resolution fails or is ambiguous.
func (idx *FamilyPackageIndex) Resolve(family string) (pkg string, candidates []string) {
	if idx == nil || family == "" {
		return "", nil
	}
	key := strings.ToLower(family)
	if pkgs := idx.pkgNames[key]; len(pkgs) > 0 {
		if len(pkgs) == 1 {
			return pkgs[0], pkgs
		}
		return "", pkgs
	}
	if pkgs := idx.controls[key]; len(pkgs) > 0 {
		if len(pkgs) == 1 {
			return pkgs[0], pkgs
		}
		return "", pkgs
	}
	return "", nil
}
