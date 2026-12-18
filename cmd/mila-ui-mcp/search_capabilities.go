package main

import (
	"go/ast"
	"strings"
)

// Index declarations while the package AST is still available. Keep fields
// scoped to public options, excluding private implementation details.
func (p publicPackage) indexSymbols(decl ast.Decl) {
	add := func(id *ast.Ident) {
		if id.IsExported() {
			p.symbols[strings.ToLower(id.Name)] = id.Name
		}
	}
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil {
			add(d.Name)
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.ValueSpec:
				for _, name := range s.Names {
					add(name)
				}
			case *ast.TypeSpec:
				add(s.Name)
				st, ok := s.Type.(*ast.StructType)
				if !ok || !s.Name.IsExported() || !strings.HasSuffix(s.Name.Name, "Options") {
					continue
				}
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						add(name)
					}
				}
			}
		}
	}
}

// Keep the guide title, summary, recommended uses and entry points. Negative
// guidance and related components would make unrelated forms match.
func guideSearchText(body string) string {
	var text strings.Builder
	for line := range strings.Lines(body) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			if line != "## Use / Do Not Use" && line != "## Entry Points & Forms" {
				break
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "- Do not ") || strings.HasPrefix(line, "- Import ") {
			continue
		}
		text.WriteString(line)
		text.WriteByte('\n')
	}
	return strings.ToLower(text.String())
}
