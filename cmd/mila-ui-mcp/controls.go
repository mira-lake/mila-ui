package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

type publicPackage struct {
	name, doc, summary string
	symbols            map[string]string // Lowercase lookup to the public spelling.
	functions          map[string]bool   // All exported functions, true for rendering entry points.
}

type publicPackages struct {
	byPath   map[string]publicPackage
	byName   map[string]string // Default qualifiers in contextual Gallery fragments.
	families *catalogref.FamilyPackageIndex
}

func (packages publicPackages) exists(pkg string) bool {
	_, ok := packages.byPath[pkg]
	return ok
}

func (packages publicPackages) familyPackage(family string) string {
	pkg, _ := packages.families.Resolve(family)
	return pkg
}

func indexPublicPackages(sources []goPackageFiles) (publicPackages, error) {
	packages := publicPackages{
		byPath:   map[string]publicPackage{},
		byName:   map[string]string{},
		families: catalogref.NewFamilyPackageIndex(),
	}
	for _, pkg := range sources {
		file := pkg.dir + "/doc.go"
		fset, files, err := pkg.parse(parser.ParseComments | parser.SkipObjectResolution)
		if err != nil {
			return publicPackages{}, err
		}
		info := publicPackage{functions: make(map[string]bool), symbols: make(map[string]string)}
		for _, parsed := range files {
			if fset.File(parsed.Pos()).Name() == file {
				info.doc = strings.TrimSpace(parsed.Doc.Text())
				info.summary = strings.Join(strings.Fields(doc.Synopsis(info.doc)), " ")
				info.name = parsed.Name.Name
				if _, exists := packages.byName[info.name]; exists {
					packages.byName[info.name] = "" // Fragments must import ambiguous qualifiers.
				} else {
					packages.byName[info.name] = pkg.dir
				}
			}
			imports := packages.sourceImports(parsed)
			for _, decl := range parsed.Decls {
				info.indexSymbols(decl)
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
					info.functions[fn.Name.Name] = info.functions[fn.Name.Name] || catalogref.RendersControl(fn, imports)
				}
			}
		}
		if info.summary == "" {
			return publicPackages{}, fmt.Errorf("%s has no package synopsis", file)
		}
		packages.byPath[pkg.dir] = info
		packages.families.AddPackage(pkg.dir, info.name)
		for fnName, isRender := range info.functions {
			if isRender {
				packages.families.AddControl(pkg.dir, info.name, fnName)
			}
		}
	}
	return packages, nil
}

func (packages publicPackages) sourceImports(file *ast.File) map[string]string {
	imports := make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		full, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(full)
		if spec.Name != nil {
			name = spec.Name.Name
		} else if pkg, local := strings.CutPrefix(full, modulePath+"/"); local && packages.byPath[pkg].name != "" {
			name = packages.byPath[pkg].name
		}
		imports[name] = full
	}
	return imports
}

type controlCall struct {
	pkg, name string
	render    bool
}

func (packages publicPackages) qualifier(sel *ast.SelectorExpr, imports map[string]string, fragment bool) string {
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Obj != nil {
		return ""
	}
	full, imported := imports[id.Name]
	if !imported && fragment {
		return packages.byName[id.Name]
	}
	pkg, local := strings.CutPrefix(full, modulePath+"/")
	if !local {
		return ""
	}
	return pkg
}

func (packages publicPackages) publicCall(call *ast.CallExpr, imports map[string]string, fragment bool) (controlCall, bool) {
	sel, ok := catalogref.GenericBase(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return controlCall{}, false
	}
	pkg := packages.qualifier(sel, imports, fragment)
	name := sel.Sel.Name
	render, exists := packages.byPath[pkg].functions[name]
	return controlCall{pkg, name, render}, exists
}

type usageExample struct {
	code    string
	symbols map[string][]string
}

// Gallery publishes both complete programs and fragments with caller-owned
// state. Parse them as Go so selectors inside strings and comments stay inert.
func (packages publicPackages) exampleCalls(code string) (calls []controlCall, roots []string, symbols map[string][]string, parsed bool) {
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
					call, _ := ast.Unparen(expr.X).(*ast.CallExpr)
					for call != nil {
						if ctl, ok := packages.publicCall(call, nil, true); ok && ctl.render {
							roots = append(roots, ctl.pkg)
							break
						}
						// Follow the receiver in Control(...).Style(...).OnClick(...).
						sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
						if !ok {
							break
						}
						call, _ = ast.Unparen(sel.X).(*ast.CallExpr)
					}
				}
			}
		} else {
			file, err = parse("package example\n" + code)
		}
	}
	if err != nil {
		return nil, nil, nil, false
	}
	imports := packages.sourceImports(file)
	symbols = map[string][]string{}
	add := func(pkg, name string) {
		term := strings.ToLower(name)
		if packages.byPath[pkg].symbols[term] == name {
			symbols[pkg] = append(symbols[pkg], term)
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.SelectorExpr:
			if pkg := packages.qualifier(x, imports, fragment); pkg != "" {
				add(pkg, x.Sel.Name)
			}
		case *ast.CompositeLit:
			// A keyed field belongs to its literal's type, even inside another control.
			sel, ok := catalogref.GenericBase(x.Type).(*ast.SelectorExpr)
			if !ok || !strings.HasSuffix(sel.Sel.Name, "Options") {
				break
			}
			pkg := packages.qualifier(sel, imports, fragment)
			for _, elt := range x.Elts {
				if pair, ok := elt.(*ast.KeyValueExpr); ok {
					if id, ok := pair.Key.(*ast.Ident); ok {
						add(pkg, id.Name)
					}
				}
			}
		}
		if call, ok := node.(*ast.CallExpr); ok {
			if ctl, exists := packages.publicCall(call, imports, fragment); exists {
				calls = append(calls, ctl)
			}
		}
		return true
	})
	return calls, roots, symbols, true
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
		} else if fn := g.namedFunction(call.Fun); fn != nil && strings.HasPrefix(fn.Name.Name, "render") && !seen[fn] {
			seen[fn] = true
			ast.Inspect(fn.Body, visit)
		}
		return true
	}
	for _, field := range []string{"customRender", "render"} {
		if render := fieldExpr(row, field); render != nil {
			if fn := g.namedFunction(render); fn != nil {
				seen[fn] = true
				ast.Inspect(fn.Body, visit)
			} else {
				ast.Inspect(render, visit)
			}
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
	if exists && fragments == nil {
		f.assetStatus = "unreadable"
	}
	usedPackages := map[string]bool{}
	var calls []controlCall
	var roots []string
	for _, code := range fragments {
		used, direct, symbols, parsed := packages.exampleCalls(code)
		if !parsed || strings.TrimSpace(code) == "" {
			f.assetStatus = "unreadable"
			continue
		}
		for pkg := range symbols {
			usedPackages[pkg] = true
		}
		f.examples = append(f.examples, usageExample{code: code, symbols: symbols})
		calls = append(calls, used...)
		roots = append(roots, direct...)
	}
	if g != nil && (len(f.examples) == 0 || len(calls) == 0 && f.assetStatus == "unreadable") {
		calls = g.renderCalls(row, packages)
	}
	rendered, controls := map[string]bool{}, map[string]bool{}
	for _, call := range calls {
		usedPackages[call.pkg] = true
		if !call.render {
			continue
		}
		controls[call.pkg+"."+call.name] = true
		rendered[call.pkg] = true
	}
	f.Controls = sortedKeys(controls)
	f.usedPackages = sortedKeys(usedPackages)
	slices.Sort(roots)
	roots = slices.Compact(roots)
	family, _, _ := strings.Cut(f.Code, "-")
	switch {
	case packages.familyPackage(family) != "":
		f.Package = packages.familyPackage(family)
	case len(roots) == 1:
		f.Package = roots[0]
	case len(f.examples) > 0 && len(rendered) == 1:
		f.Package = sortedKeys(rendered)[0]
	}
	f.DocPath = f.SourcePath
	if f.Package != "" {
		f.DocPath = f.Package + "/doc.go"
	}
}
