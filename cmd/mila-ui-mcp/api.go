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
	Name      string `json:"name"`
	Signature string `json:"signature"`
	Doc       string `json:"doc,omitempty"`
	Receiver  string `json:"receiver,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
	Iota      *int   `json:"iota,omitempty"`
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

func (api *packageAPI) sort() {
	for _, decls := range [][]declaration{api.Functions, api.Types, api.Methods, api.Constants, api.Variables} {
		slices.SortFunc(decls, func(a, b declaration) int {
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
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return nil, nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		if !isProductionGo(entry) {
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
	fset, files, err := parseGoFiles(source, pkg)
	if err != nil {
		return packageAPI{}, err
	}
	documentation, err := doc.NewFromFiles(fset, files, modulePath+"/"+pkg, doc.AllDecls|doc.PreserveAST)
	if err != nil {
		return packageAPI{}, fmt.Errorf("document %s: %w", pkg, err)
	}
	api := packageAPI{Package: pkg, Doc: documentation.Doc}
	for _, file := range files {
		for _, node := range file.Decls {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if !node.Name.IsExported() || node.Recv != nil && !exportedEmbedded(node.Recv.List[0].Type) {
					continue
				}
				fn := *node
				fn.Body, fn.Doc = nil, nil
				d := declaration{Name: fn.Name.Name, Signature: goText(fset, &fn), Doc: node.Doc.Text()}
				if fn.Recv == nil {
					api.Functions = append(api.Functions, d)
				} else {
					d.Receiver = goText(fset, fn.Recv.List[0].Type)
					api.Methods = append(api.Methods, d)
				}
			case *ast.GenDecl:
				api.addDeclarations(fset, node)
			}
		}
	}
	api.sort()
	return api, nil
}

func (api *packageAPI) addDeclarations(fset *token.FileSet, node *ast.GenDecl) {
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
					} else if !exportedEmbedded(field.Type) {
						continue
					}
					fields.List = append(fields.List, &public)
				}
				structureCopy.Fields = &fields
				copy.Type = &structureCopy
			}
			api.Types = append(api.Types, declaration{
				Name: spec.Name.Name, Signature: "type " + goText(fset, &copy),
				Doc: declarationDoc(spec.Doc, node.Doc),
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
				d := declaration{Name: name.Name, Signature: node.Tok.String() + " " + goText(fset, &copy), Doc: declarationDoc(spec.Doc, node.Doc)}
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

func exportedEmbedded(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.IsExported()
	case *ast.SelectorExpr:
		return expr.Sel.IsExported()
	case *ast.StarExpr:
		return exportedEmbedded(expr.X)
	case *ast.IndexExpr:
		return exportedEmbedded(expr.X)
	case *ast.IndexListExpr:
		return exportedEmbedded(expr.X)
	default:
		return false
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
