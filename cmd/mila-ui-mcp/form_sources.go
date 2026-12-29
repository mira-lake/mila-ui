package main

import (
	"go/ast"
	"slices"
	"strings"
)

type sourceLocation struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	EndLine int    `json:"end_line"`
	Symbol  string `json:"symbol,omitempty"`
}

// formSources anchors each result to its registration and rendering code. The
// registration retains the form's arguments even when many forms share a factory.
func (g *gallerySource) formSources(registration ast.Expr, fields bindings) []sourceLocation {
	var sources []sourceLocation
	add := func(kind, symbol string, node ast.Node) {
		sources = g.addSource(sources, kind, symbol, node)
	}
	add("registration", asString(fields["Code"]), registration)
	factory := registration
	if call, ok := factory.(*ast.CallExpr); ok && len(call.Args) == 3 {
		if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "catalogIdentity" {
			factory = call.Args[2]
		}
	}
	if call, ok := factory.(*ast.CallExpr); ok {
		if id, ok := call.Fun.(*ast.Ident); ok && g.funcs[id.Name] != nil {
			add("factory", id.Name, g.funcs[id.Name])
		}
	}
	for _, field := range []struct{ name, kind string }{{"customRender", "render"}, {"render", "render"}, {"sections", "detail"}, {"readingSections", "detail"}} {
		if expr, ok := fields[field.name].(ast.Expr); ok {
			add(field.kind, "", expr)
			if fn := g.namedFunction(expr); fn != nil {
				add("composition", fn.Name.Name, fn)
			}
		}
	}
	// Inline render callbacks sometimes live directly in the registration.
	// Include their named composition entrypoints when they cross files.
	for _, node := range []ast.Node{factory, fieldExpr(fields, "customRender"), fieldExpr(fields, "render"), fieldExpr(fields, "sections"), fieldExpr(fields, "readingSections")} {
		if node == nil {
			continue
		}
		var scope evalScope
		if node != factory {
			scope, _ = fields["scope"].(evalScope)
		}
		g.inspectRender(node, scope, func(call *ast.CallExpr) {
			if fn := g.namedFunction(call.Fun); fn != nil && strings.HasPrefix(fn.Name.Name, "render") {
				add("composition", fn.Name.Name, fn)
			}
		})
	}
	return sources
}

func (g *gallerySource) addSource(sources []sourceLocation, kind, symbol string, node ast.Node) []sourceLocation {
	const maxLocations = 8
	if len(sources) == maxLocations {
		return sources
	}
	start := g.fset.PositionFor(node.Pos(), false)
	end := g.fset.PositionFor(node.End(), false)
	loc := sourceLocation{kind, start.Filename, start.Line, end.Line, symbol}
	if kind == "composition" && symbol == "" {
		for _, src := range sources {
			if src.Path == loc.Path && src.Line <= loc.Line && src.EndLine >= loc.EndLine {
				return sources
			}
		}
	}
	if !slices.Contains(sources, loc) {
		sources = append(sources, loc)
	}
	return sources
}

func fieldExpr(fields bindings, name string) ast.Expr {
	expr, _ := fields[name].(ast.Expr)
	return expr
}

// A local variable can shadow a package function with the same name.
func (g *gallerySource) namedFunction(expr ast.Expr) *ast.FuncDecl {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Obj != nil && id.Obj.Kind != ast.Fun {
		return nil
	}
	fn := g.funcs[id.Name]
	if fn == nil || fn.Body == nil {
		return nil
	}
	return fn
}
