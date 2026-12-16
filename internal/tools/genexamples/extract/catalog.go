package extract

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LoadCatalogCodes parses internal/gallery's catalog_organization.go (and any
// referenced package-level string constants in catalogDir) to return the exact
// set of registered Gallery form codes without compiling internal/gallery.
func LoadCatalogCodes(catalogDir string) (map[string]bool, error) {
	orgPath := filepath.Join(catalogDir, "catalog_organization.go")
	fset := token.NewFileSet()
	orgFile, err := parser.ParseFile(fset, orgPath, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", orgPath, err)
	}

	resolver, err := loadPackageStringConsts(catalogDir)
	if err != nil {
		return nil, err
	}

	var modulesExpr *ast.CompositeLit
	for _, decl := range orgFile.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if name.Name == "catalogModules" && i < len(vs.Values) {
					if lit, ok := ast.Unparen(vs.Values[i]).(*ast.CompositeLit); ok {
						modulesExpr = lit
					}
				}
			}
		}
	}
	if modulesExpr == nil {
		return nil, fmt.Errorf("%s: missing catalogModules table", orgPath)
	}

	codes := make(map[string]bool)
	for _, elt := range modulesExpr.Elts {
		row, ok := ast.Unparen(elt).(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: expected composite literal in catalogModules", orgPath)
		}
		var codesExpr ast.Expr
		for i, field := range row.Elts {
			if kv, ok := field.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "codes" {
					codesExpr = kv.Value
					break
				}
			} else if i == 3 {
				codesExpr = field
			}
		}
		if codesExpr == nil {
			return nil, fmt.Errorf("%s: catalogModule entry missing codes field", orgPath)
		}
		rowCodes, err := evalCodeListExpr(codesExpr, resolver)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", orgPath, fset.PositionFor(codesExpr.Pos(), false).Line, err)
		}
		for _, code := range rowCodes {
			codes[code] = true
		}
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("%s: loaded zero catalog form codes", orgPath)
	}
	return codes, nil
}

type constResolver struct {
	raw      map[string]ast.Expr
	resolved map[string]string
	visiting map[string]bool
}

func parseCatalogDirFiles(dir string) (*token.FileSet, map[string]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read catalog dir %s: %w", dir, err)
	}
	fset := token.NewFileSet()
	files := make(map[string]*ast.File)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "examples_gen") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", filepath.Join(dir, name), err)
		}
		files[name] = file
	}
	return fset, files, nil
}

func buildConstResolver(files map[string]*ast.File) *constResolver {
	raw := make(map[string]ast.Expr)
	for _, file := range files {
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			var prevValues []ast.Expr
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				vals := vs.Values
				if len(vals) == 0 {
					vals = prevValues
				} else {
					prevValues = vals
				}
				for i, id := range vs.Names {
					if id.Name != "_" && i < len(vals) {
						raw[id.Name] = vals[i]
					}
				}
			}
		}
	}
	return &constResolver{
		raw:      raw,
		resolved: make(map[string]string),
		visiting: make(map[string]bool),
	}
}

func loadPackageStringConsts(dir string) (*constResolver, error) {
	_, files, err := parseCatalogDirFiles(dir)
	if err != nil {
		return nil, err
	}
	return buildConstResolver(files), nil
}

// LoadReadingCodes parses internal/gallery's catalog_entries.go (and any
// same-package entry factories in catalogDir) to return the exact set of
// registered reading-page catalog form codes (entries that set readingSections).
// If catalog_entries.go is absent, an empty set is returned.
func LoadReadingCodes(catalogDir string) (map[string]bool, error) {
	entriesPath := filepath.Join(catalogDir, "catalog_entries.go")
	if _, err := os.Stat(entriesPath); errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("stat %s: %w", entriesPath, err)
	}

	fset, files, err := parseCatalogDirFiles(catalogDir)
	if err != nil {
		return nil, err
	}
	entriesFile, ok := files["catalog_entries.go"]
	if !ok {
		return map[string]bool{}, nil
	}
	resolver := buildConstResolver(files)

	// Identify top-level same-package factory functions that configure readingSections.
	readingFactories := make(map[string]bool)
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name == nil || fn.Body == nil {
				continue
			}
			if funcSetsReadingSections(fn.Body) {
				readingFactories[fn.Name.Name] = true
			}
		}
	}

	sliceLit := findCatalogEntriesSlice(entriesFile)
	if sliceLit == nil {
		return nil, fmt.Errorf("%s: missing catalogEntries table", entriesPath)
	}

	reading := make(map[string]bool)
	for _, elt := range sliceLit.Elts {
		switch x := ast.Unparen(elt).(type) {
		case *ast.CompositeLit:
			if !compositeSetsReadingSections(x) {
				continue
			}
			codeExpr := compositeFieldExpr(x, "Code")
			if codeExpr == nil {
				return nil, fmt.Errorf("%s:%d: reading CatalogEntry missing Code field", entriesPath, fset.PositionFor(x.Pos(), false).Line)
			}
			code, err := resolver.evalExpr(codeExpr)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", entriesPath, fset.PositionFor(codeExpr.Pos(), false).Line, err)
			}
			reading[code] = true
		case *ast.CallExpr:
			id, ok := ast.Unparen(x.Fun).(*ast.Ident)
			if !ok || id.Name != "catalogIdentity" || len(x.Args) != 3 {
				continue
			}
			if !exprIsReadingEntry(x.Args[2], readingFactories) {
				continue
			}
			code, err := resolver.evalExpr(x.Args[0])
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", entriesPath, fset.PositionFor(x.Args[0].Pos(), false).Line, err)
			}
			reading[code] = true
		}
	}
	return reading, nil
}

func findCatalogEntriesSlice(file *ast.File) *ast.CompositeLit {
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if name.Name != "catalogEntries" || i >= len(vs.Values) {
					continue
				}
				val := ast.Unparen(vs.Values[i])
				if lit, ok := val.(*ast.CompositeLit); ok {
					return lit
				}
				if call, ok := val.(*ast.CallExpr); ok && len(call.Args) == 1 {
					if lit, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit); ok {
						return lit
					}
				}
			}
		}
	}
	return nil
}

func isNilIdent(expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && id.Name == "nil"
}

func compositeFieldExpr(lit *ast.CompositeLit, field string) ast.Expr {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && id.Name == field {
			return kv.Value
		}
	}
	return nil
}

func compositeSetsReadingSections(lit *ast.CompositeLit) bool {
	val := compositeFieldExpr(lit, "readingSections")
	return val != nil && !isNilIdent(val)
}

func funcSetsReadingSections(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.CompositeLit:
			if compositeSetsReadingSections(x) {
				found = true
				return false
			}
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "readingSections" || i >= len(x.Rhs) {
					continue
				}
				if !isNilIdent(x.Rhs[i]) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func exprIsReadingEntry(expr ast.Expr, readingFactories map[string]bool) bool {
	switch x := ast.Unparen(expr).(type) {
	case *ast.CompositeLit:
		return compositeSetsReadingSections(x)
	case *ast.CallExpr:
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
			return readingFactories[id.Name]
		}
	}
	return false
}

func (r *constResolver) resolveName(name string) (string, error) {
	if v, ok := r.resolved[name]; ok {
		return v, nil
	}
	if r.visiting[name] {
		return "", fmt.Errorf("cyclic string constant reference %q", name)
	}
	expr, ok := r.raw[name]
	if !ok {
		return "", fmt.Errorf("unresolved string constant %q", name)
	}
	r.visiting[name] = true
	val, err := r.evalExpr(expr)
	delete(r.visiting, name)
	if err != nil {
		return "", err
	}
	r.resolved[name] = val
	return val, nil
}

func (r *constResolver) evalExpr(expr ast.Expr) (string, error) {
	switch x := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", fmt.Errorf("unsupported literal kind %s", x.Kind)
		}
		s, err := strconv.Unquote(x.Value)
		if err != nil {
			return "", fmt.Errorf("unquote string literal: %w", err)
		}
		return s, nil
	case *ast.Ident:
		if x.Name == "iota" {
			return "", errors.New("iota is not a string constant")
		}
		return r.resolveName(x.Name)
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", fmt.Errorf("unsupported binary operator %s in string expression", x.Op)
		}
		l, err := r.evalExpr(x.X)
		if err != nil {
			return "", err
		}
		rv, err := r.evalExpr(x.Y)
		if err != nil {
			return "", err
		}
		return l + rv, nil
	default:
		return "", fmt.Errorf("unsupported constant expression %T", expr)
	}
}

func evalCodeListExpr(expr ast.Expr, resolver *constResolver) ([]string, error) {
	switch x := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if !ok {
			return nil, errors.New("expected strings.Fields(...) or []string{...}")
		}
		id, idOK := ast.Unparen(sel.X).(*ast.Ident)
		if !idOK || id.Name != "strings" || sel.Sel.Name != "Fields" || len(x.Args) != 1 {
			return nil, errors.New("expected strings.Fields(...) or []string{...}")
		}
		val, err := resolver.evalExpr(x.Args[0])
		if err != nil {
			return nil, fmt.Errorf("cannot evaluate strings.Fields argument statically: %w", err)
		}
		return strings.Fields(val), nil
	case *ast.CompositeLit:
		var out []string
		for _, elt := range x.Elts {
			val, err := resolver.evalExpr(elt)
			if err != nil {
				return nil, fmt.Errorf("cannot evaluate []string element statically: %w", err)
			}
			out = append(out, val)
		}
		return out, nil
	default:
		return nil, errors.New("unsupported codes expression in catalogModules")
	}
}

// ValidateCodes verifies that every discovered example targets a registered
// catalog form, that reading-page section directives (<FormCode>#<section>)
// use valid slugs and target reading-page catalog entries exclusively, and that
// ordinary forms never use section directives while reading forms always do.
func ValidateCodes(examples []Example, valid, reading map[string]bool) error {
	var problems []string
	for _, ex := range examples {
		formCode, section, hasSection := SplitCode(ex.Code)
		if hasSection {
			if formCode == "" || !ValidSectionSlug(section) {
				problems = append(problems, fmt.Sprintf("invalid section directive %s (%s)", ex.Code, ex.SourceFile))
				continue
			}
			if !valid[formCode] {
				problems = append(problems, fmt.Sprintf("unknown catalog form code %s in %s (%s)", formCode, ex.Code, ex.SourceFile))
				continue
			}
			if !reading[formCode] {
				problems = append(problems, fmt.Sprintf("non-reading catalog form %s cannot use section directive %s (%s)", formCode, ex.Code, ex.SourceFile))
			}
			continue
		}
		if !valid[formCode] {
			problems = append(problems, fmt.Sprintf("unknown catalog form code %s (%s)", ex.Code, ex.SourceFile))
			continue
		}
		if reading[formCode] {
			problems = append(problems, fmt.Sprintf("reading-page catalog form %s must use a section directive <FormCode>#<section> (%s)", ex.Code, ex.SourceFile))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid example form code(s): %s", strings.Join(problems, ", "))
	}
	return nil
}
