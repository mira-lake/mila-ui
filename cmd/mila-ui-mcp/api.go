package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"
	"strings"
)

type declaration struct {
	Name string `json:"name"`
	declarationForm
	Alternatives []declarationForm `json:"alternatives,omitempty"`

	receiverBase string // Go method identity excludes pointer indirection and type parameter names.
}

// Each form describes one source declaration under its own build conditions.
// Keep the default SDK's form inline for clients reading signature and doc.
type declarationForm struct {
	Signature        string            `json:"signature"`
	Doc              string            `json:"doc,omitempty"`
	Receiver         string            `json:"receiver,omitempty"`
	Type             string            `json:"type,omitempty"`
	Value            string            `json:"value,omitempty"`
	Iota             *int              `json:"iota,omitempty"`
	Build            *declarationBuild `json:"build,omitempty"`
	ReturnExpression string            `json:"return_expression,omitempty"`
}

type packageAPI struct {
	Package   string        `json:"package"`
	Doc       string        `json:"doc"`
	Functions []declaration `json:"functions,omitempty"`
	Types     []declaration `json:"types,omitempty"`
	Methods   []declaration `json:"methods,omitempty"`
	Constants []declaration `json:"constants,omitempty"`
	Variables []declaration `json:"variables,omitempty"`
}

func (api *packageAPI) organizeDeclarations() {
	for _, group := range []*[]declaration{&api.Functions, &api.Types, &api.Methods, &api.Constants, &api.Variables} {
		*group = pairSDKDeclarations(*group)
		slices.SortStableFunc(*group, func(a, b declaration) int {
			if cmp := strings.Compare(a.Receiver, b.Receiver); cmp != 0 {
				return cmp
			}
			if cmp := strings.Compare(a.Name, b.Name); cmp != 0 {
				return cmp
			}
			return strings.Compare(a.Signature, b.Signature)
		})
	}
}

func parseGoFiles(source fs.FS, dir string) (*token.FileSet, []*ast.File, error) {
	return parseMatchingGoFiles(source, dir, isProductionGo)
}

func parseMatchingGoFiles(source fs.FS, dir string, include func(fs.DirEntry) bool) (*token.FileSet, []*ast.File, error) {
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return nil, nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		if !include(entry) {
			continue
		}
		name := dir + "/" + entry.Name()
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return nil, nil, err
		}
		file, err := parser.ParseFile(fset, name, data, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, err
		}
		files = append(files, file)
	}
	return fset, files, nil
}

func readPackageAPI(source fs.FS, pkg string) (packageAPI, error) {
	fset, files, err := parseMatchingGoFiles(source, pkg, func(entry fs.DirEntry) bool {
		// Go ignores dot and underscore files even when they contain valid declarations.
		name := entry.Name()
		return isProductionGo(entry) && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
	})
	if err != nil {
		return packageAPI{}, err
	}
	documentation, err := doc.NewFromFiles(fset, files, modulePath+"/"+pkg, doc.AllDecls|doc.PreserveAST)
	if err != nil {
		return packageAPI{}, fmt.Errorf("document %s: %w", pkg, err)
	}
	api := packageAPI{Package: pkg, Doc: documentation.Doc}
	for _, file := range files {
		build, err := fileDeclarationBuild(fset.File(file.Package), file)
		if err != nil {
			return packageAPI{}, err
		}
		for _, node := range file.Decls {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if !node.Name.IsExported() {
					continue
				}
				d := declaration{Name: node.Name.Name}
				if node.Recv != nil {
					if len(node.Recv.List) != 1 {
						continue
					}
					receiver := node.Recv.List[0].Type
					d.receiverBase = embeddedTypeName(receiver)
					if !ast.IsExported(d.receiverBase) {
						continue
					}
					d.Receiver = goText(fset, receiver)
				}
				fn := *node
				fn.Body, fn.Doc = nil, nil
				d.Signature, d.Doc = goText(fset, &fn), node.Doc.Text()
				d.Build = build
				if build != nil {
					d.ReturnExpression = literalReturn(node.Body)
				}
				if fn.Recv == nil {
					api.Functions = append(api.Functions, d)
				} else {
					api.Methods = append(api.Methods, d)
				}
			case *ast.GenDecl:
				api.addDeclarations(fset, node, build)
			}
		}
	}
	api.organizeDeclarations()
	return api, nil
}

func (api *packageAPI) addDeclarations(fset *token.FileSet, node *ast.GenDecl, build *declarationBuild) {
	var initializer *ast.ValueSpec
	for ordinal, spec := range node.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if !spec.Name.IsExported() {
				continue
			}
			copy := *spec
			copy.Doc, copy.Comment = nil, nil
			if structure, ok := spec.Type.(*ast.StructType); ok {
				structureCopy := *structure
				fields := *structure.Fields
				fields.List = nil
				for _, field := range structure.Fields.List {
					public := *field
					if len(field.Names) > 0 {
						public.Names = nil
						for _, name := range field.Names {
							if name.IsExported() {
								public.Names = append(public.Names, name)
							}
						}
						if len(public.Names) == 0 {
							continue
						}
					} else if !ast.IsExported(embeddedTypeName(field.Type)) {
						continue
					}
					fields.List = append(fields.List, &public)
				}
				structureCopy.Fields = &fields
				copy.Type = &structureCopy
			}
			api.Types = append(api.Types, declaration{
				Name: spec.Name.Name, declarationForm: declarationForm{
					Signature: "type " + goText(fset, &copy), Doc: declarationDoc(spec.Doc, node.Doc), Build: build,
				},
			})
		case *ast.ValueSpec:
			if len(spec.Values) != 0 {
				initializer = spec
			}
			for i, name := range spec.Names {
				if !name.IsExported() {
					continue
				}
				copy := *spec
				copy.Doc, copy.Comment = nil, nil
				d := declaration{Name: name.Name, declarationForm: declarationForm{
					Signature: node.Tok.String() + " " + goText(fset, &copy), Doc: declarationDoc(spec.Doc, node.Doc), Build: build,
				}}
				if node.Tok == token.CONST {
					// A constant without an initializer repeats the preceding
					// expression at this row's iota position.
					if initializer != nil && initializer.Type != nil {
						d.Type = goText(fset, initializer.Type)
					}
					if initializer != nil && i < len(initializer.Values) {
						expr := initializer.Values[i]
						d.Value = goText(fset, expr)
						ast.Inspect(expr, func(node ast.Node) bool {
							if id, ok := node.(*ast.Ident); ok && id.Name == "iota" {
								d.Iota = &ordinal
							}
							return true
						})
					}
					api.Constants = append(api.Constants, d)
				} else {
					api.Variables = append(api.Variables, d)
				}
			}
		}
	}
}

func embeddedTypeName(expr ast.Expr) string {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.StarExpr:
		return embeddedTypeName(expr.X)
	case *ast.IndexExpr:
		return embeddedTypeName(expr.X)
	case *ast.IndexListExpr:
		return embeddedTypeName(expr.X)
	default:
		return ""
	}
}

func declarationDoc(primary, fallback *ast.CommentGroup) string {
	if primary == nil {
		primary = fallback
	}
	return primary.Text()
}

func goText(fset *token.FileSet, node ast.Node) string {
	var out strings.Builder
	// Nodes come from successful Go parsing and the writer cannot fail.
	_ = format.Node(&out, fset, node)
	return out.String()
}

func packageSynopsis(source fs.FS, name string) (string, error) {
	data, err := fs.ReadFile(source, name)
	if err != nil {
		return "", err
	}
	file, err := parser.ParseFile(token.NewFileSet(), name, data, parser.PackageClauseOnly|parser.ParseComments)
	if err != nil {
		return "", err
	}
	summary := strings.Join(strings.Fields(doc.Synopsis(file.Doc.Text())), " ")
	if summary == "" {
		return "", fmt.Errorf("%s has no package synopsis", name)
	}
	return summary, nil
}
