package main

import (
	"go/ast"
	"go/token"
	"strings"
)

// Only a direct result identifies an element. Callbacks, state, icons and
// other values may also mention UI types anywhere in their signatures.
func rendersControl(fn *ast.FuncDecl, imports map[string]string) bool {
	params := fn.Type.Params.List
	if fn.Type.Results.NumFields() == 0 {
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
		name := uiTypeName(genericBase(ptr.X), imports)
		return strings.HasSuffix(name, "Element") || name == "MenuParts"
	}
	return uiTypeName(expr, imports) == "Element"
}

// Dialogs, drawers and anchored popups mount through an open signal, BoolValue
// type parameter, prop.Bool slot, or supplied menu parts without returning the
// transient panel.
func buildsOverlay(ft *ast.FuncType, imports map[string]string) bool {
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
			content = content || x.Params.NumFields() == 0 && x.Results.NumFields() == 0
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
