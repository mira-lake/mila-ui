package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

type publicPackage struct {
	doc, summary string
	functions    map[string]bool // True for entry points taking a MyGo context.
}

type publicPackages struct {
	byPath map[string]publicPackage
	byName map[string]string // Default qualifiers in contextual Gallery fragments.
}

func readPublicPackages(source fs.FS) (publicPackages, error) {
	packages := publicPackages{map[string]publicPackage{}, map[string]string{}}
	err := fs.WalkDir(source, "ui", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Name() != "doc.go" || entry.IsDir() {
			return err
		}
		pkg := path.Dir(file)
		fset, files, err := parseGoFiles(source, pkg, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		info := publicPackage{functions: make(map[string]bool)}
		for _, parsed := range files {
			if fset.File(parsed.Pos()).Name() == file {
				info.doc = strings.TrimSpace(parsed.Doc.Text())
				info.summary = strings.Join(strings.Fields(doc.Synopsis(info.doc)), " ")
				name := parsed.Name.Name
				if _, exists := packages.byName[name]; exists {
					packages.byName[name] = "" // Fragments must import ambiguous qualifiers.
				} else {
					packages.byName[name] = pkg
				}
			}
			imports := sourceImports(parsed)
			for _, decl := range parsed.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
					info.functions[fn.Name.Name] = takesUIContext(fn, imports)
				}
			}
		}
		if info.summary == "" {
			return fmt.Errorf("%s has no package synopsis", file)
		}
		packages.byPath[pkg] = info
		return nil
	})
	return packages, err
}

func takesUIContext(fn *ast.FuncDecl, imports map[string]string) bool {
	if len(fn.Type.Params.List) == 0 {
		return false
	}
	ptr, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	typ, ok := ptr.X.(*ast.SelectorExpr)
	if !ok || typ.Sel.Name != "Context" {
		return false
	}
	qualifier, ok := typ.X.(*ast.Ident)
	return ok && imports[qualifier.Name] == "github.com/egoist/mygo/ui"
}

func sourceImports(file *ast.File) map[string]string {
	imports := make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		full, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(full)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = full
	}
	return imports
}

type controlCall struct {
	pkg, name string
	render    bool
}

func (packages publicPackages) publicCall(call *ast.CallExpr, imports map[string]string, fragment bool) (controlCall, bool) {
	target := ast.Unparen(call.Fun)
	switch generic := target.(type) {
	case *ast.IndexExpr:
		target = generic.X
	case *ast.IndexListExpr:
		target = generic.X
	}
	sel, ok := target.(*ast.SelectorExpr)
	if !ok {
		return controlCall{}, false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Obj != nil {
		return controlCall{}, false
	}
	full, imported := imports[id.Name]
	pkg, local := strings.CutPrefix(full, modulePath+"/")
	switch {
	case !imported && fragment:
		pkg = packages.byName[id.Name]
	case !local:
		return controlCall{}, false
	}
	name := sel.Sel.Name
	render, exists := packages.byPath[pkg].functions[name]
	return controlCall{pkg, name, render}, exists
}

type usageExample struct {
	code     string
	packages []string
}

// Gallery publishes both complete programs and fragments with caller-owned
// state. Parse them as Go so selectors inside strings and comments stay inert.
func (packages publicPackages) exampleCalls(code string) (calls []controlCall, roots []string) {
	parse := func(src string) (*ast.File, error) {
		return parser.ParseFile(token.NewFileSet(), "", src, 0)
	}
	file, err := parse(code)
	fragment := err != nil
	if fragment {
		file, err = parse("package example\nfunc view() {\n" + code + "\n}")
		if err == nil {
			for _, stmt := range file.Decls[0].(*ast.FuncDecl).Body.List {
				if expr, ok := stmt.(*ast.ExprStmt); ok {
					call, _ := expr.X.(*ast.CallExpr)
					for call != nil {
						if ctl, ok := packages.publicCall(call, nil, true); ok && ctl.render {
							roots = append(roots, ctl.pkg)
							break
						}
						// Follow the receiver in Control(...).Width(...).Height(...).
						sel, ok := call.Fun.(*ast.SelectorExpr)
						if !ok {
							break
						}
						call, _ = sel.X.(*ast.CallExpr)
					}
				}
			}
		} else {
			file, err = parse("package example\n" + code)
		}
	}
	if err != nil {
		return nil, nil
	}
	imports := sourceImports(file)
	ast.Inspect(file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if ctl, exists := packages.publicCall(call, imports, fragment); exists {
				calls = append(calls, ctl)
			}
		}
		return true
	})
	return calls, roots
}

// For forms without copied code, follow named render functions from the
// registered callback. Their actual import scopes identify the public controls.
func (g *gallerySource) renderCalls(row bindings, packages publicPackages) []controlCall {
	var calls []controlCall
	seen := map[*ast.FuncDecl]bool{}
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		imports := g.imports[g.fset.File(call.Pos()).Name()]
		if ctl, ok := packages.publicCall(call, imports, false); ok {
			calls = append(calls, ctl)
		} else if id, ok := call.Fun.(*ast.Ident); ok && strings.HasPrefix(id.Name, "render") && (id.Obj == nil || id.Obj.Kind == ast.Fun) {
			if fn := g.funcs[id.Name]; fn != nil && fn.Body != nil && !seen[fn] {
				seen[fn] = true
				ast.Inspect(fn.Body, visit)
			}
		}
		return true
	}
	if render := fieldExpr(row, "render"); render != nil {
		if id, ok := render.(*ast.Ident); ok && g.funcs[id.Name] != nil && g.funcs[id.Name].Body != nil {
			ast.Inspect(g.funcs[id.Name].Body, visit)
		} else {
			ast.Inspect(render, visit)
		}
	}
	// Some factories take the actual render callback at the registration.
	if call, ok := row["registration"].(*ast.CallExpr); ok {
		ast.Inspect(call, func(node ast.Node) bool {
			if fn, ok := node.(*ast.FuncLit); ok {
				ast.Inspect(fn.Body, visit)
				return false
			}
			return true
		})
	}
	return calls
}

func (f *form) readUsage(g *gallerySource, row bindings, packages publicPackages, asset galleryExamples) {
	f.assetStatus = asset.status
	fragments, exists := asset.forms[f.Code]
	if !exists && f.assetStatus == "" {
		f.assetStatus = "stale"
	}
	var calls []controlCall
	var roots []string
	for _, code := range fragments {
		used, direct := packages.exampleCalls(code)
		paths := map[string]bool{}
		for _, call := range used {
			paths[call.pkg] = true
		}
		f.examples = append(f.examples, usageExample{code, sortedKeys(paths)})
		calls = append(calls, used...)
		roots = append(roots, direct...)
	}
	if len(fragments) == 0 {
		calls = g.renderCalls(row, packages)
	}
	named, rendered, controls := map[string]bool{}, map[string]bool{}, map[string]bool{}
	family, _, _ := strings.Cut(f.Code, "-")
	stem := strings.ReplaceAll(f.Topic, "-", "")
	usedPackages := map[string]bool{}
	for _, call := range calls {
		usedPackages[call.pkg] = true
		if !call.render {
			continue
		}
		controls[call.pkg+"."+call.name] = true
		rendered[call.pkg] = true
		if strings.EqualFold(call.name, family) || strings.EqualFold(call.name, stem) {
			named[call.pkg] = true
		}
	}
	f.Controls = sortedKeys(controls)
	f.usedPackages = sortedKeys(usedPackages)
	slices.Sort(roots)
	roots = slices.Compact(roots)
	switch pkg := "ui/" + stem; {
	case packages.byPath[pkg].doc != "":
		f.Package = pkg
	case len(named) == 1:
		f.Package = sortedKeys(named)[0]
	case len(roots) == 1:
		f.Package = roots[0]
	case len(fragments) > 0 && len(rendered) == 1:
		f.Package = sortedKeys(rendered)[0]
	}
	f.DocPath = f.SourcePath
	if f.Package != "" {
		f.DocPath = f.Package + "/doc.go"
	}
}
