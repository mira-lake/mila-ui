package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// gallerySource reads the data expressions in Gallery registrations. It never
// calls compiled Gallery code or evaluates rendering closures. Missing values
// matter only when the enclosing registration needs them for its metadata.
type gallerySource struct {
	fset        *token.FileSet
	globals     map[string]ast.Expr
	funcs       map[string]*ast.FuncDecl
	zh          map[string]string
	en          map[string]string
	imports     map[string]map[string]string
	purposeKeys map[string]string
}

type bindings map[string]any

// Cloning a scope preserves existing variables while allowing local declarations
// to bind the same name independently.
type evalScope map[string]*any

func (in catalogInputs) parseGallery(packages publicPackages) (*gallerySource, error) {
	fset, files, err := in.gallery.parse(0)
	if err != nil {
		return nil, err
	}
	g := &gallerySource{
		fset:    fset,
		globals: map[string]ast.Expr{},
		funcs:   map[string]*ast.FuncDecl{},
		imports: map[string]map[string]string{},
	}
	if g.zh, err = decodeMessages(in.zh, "zh-Hans"); err != nil {
		return nil, err
	}
	if g.en, err = decodeMessages(in.en, "en"); err != nil {
		return nil, err
	}
	for _, file := range files {
		g.imports[fset.File(file.Pos()).Name()] = packages.sourceImports(file)
		for _, node := range file.Decls {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if node.Recv == nil {
					g.funcs[node.Name.Name] = node
				}
			case *ast.GenDecl:
				for _, spec := range node.Specs {
					if value, ok := spec.(*ast.ValueSpec); ok {
						for i, init := range value.Values {
							if i < len(value.Names) {
								g.globals[value.Names[i].Name] = init
							}
						}
					}
				}
			}
		}
	}
	if decl := g.globals["catalogPurposeKeys"]; decl != nil {
		literal, ok := decl.(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("catalogPurposeKeys: expected a map literal")
		}
		g.purposeKeys = make(map[string]string, len(literal.Elts))
		for _, elt := range literal.Elts {
			field, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return nil, fmt.Errorf("catalogPurposeKeys: expected an entry ID and message key")
			}
			id, key := asString(g.eval(field.Key, nil, 0)), asString(g.eval(field.Value, nil, 0))
			if id == "" || key == "" {
				return nil, fmt.Errorf("catalogPurposeKeys: invalid entry at %s", fset.Position(elt.Pos()))
			}
			g.purposeKeys[id] = key
		}
	}
	return g, nil
}

// purposes follows the Gallery's explicit, derived, then alternative key order.
// The source locale establishes key presence and supplies untranslated text.
func (g *gallerySource) purposes(id string, row bindings) (en, zh string) {
	keys := [...]string{asString(row["PurposeKey"]), "catalog_" + strings.ReplaceAll(id, "-", "_") + "_purpose", g.purposeKeys[id]}
	for _, key := range keys {
		local, ok := g.zh[key]
		if key == "" || !ok {
			continue
		}
		if english, ok := g.en[key]; ok {
			return english, local
		}
		return local, local
	}
	raw := asString(row["Purpose"])
	return raw, raw
}

func decodeMessages(data []byte, locale string) (map[string]string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	messages := make(map[string]string, len(fields))
	for key, raw := range fields {
		if strings.HasPrefix(key, "@") {
			continue // Translation metadata.
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("%s locale key %s: %w", locale, key, err)
		}
		messages[key] = value
	}
	return messages, nil
}

func (g *gallerySource) eval(node ast.Expr, scope evalScope, depth int) any {
	if depth > 64 {
		return nil
	}
	eval := func(expr ast.Expr) any { return g.eval(expr, scope, depth+1) }
	switch node := node.(type) {
	case *ast.BasicLit:
		switch node.Kind {
		case token.STRING:
			s, _ := strconv.Unquote(node.Value)
			return s
		case token.INT:
			n, _ := strconv.ParseInt(node.Value, 0, strconv.IntSize)
			return int(n)
		}
	case *ast.Ident:
		if value, ok := scope[node.Name]; ok {
			return *value
		}
		switch node.Name {
		case "true":
			return true
		case "false":
			return false
		}
		return g.eval(g.globals[node.Name], nil, depth+1)
	case *ast.ParenExpr:
		return eval(node.X)
	case *ast.UnaryExpr:
		switch x := eval(node.X).(type) {
		case bool:
			if node.Op == token.NOT {
				return !x
			}
		case int:
			if node.Op == token.SUB {
				return -x
			}
		}
	case *ast.BinaryExpr:
		x := eval(node.X)
		if x == false && node.Op == token.LAND || x == true && node.Op == token.LOR {
			return x
		}
		return dataBinary(node.Op, x, eval(node.Y))
	case *ast.IndexExpr:
		if values, ok := eval(node.X).([]any); ok {
			if i, ok := eval(node.Index).(int); ok && i >= 0 && i < len(values) {
				return values[i]
			}
		}
	case *ast.SliceExpr:
		if node.Low == nil && node.High == nil && node.Max == nil {
			return eval(node.X)
		}
	case *ast.SelectorExpr:
		if fields, ok := eval(node.X).(bindings); ok {
			return fields[node.Sel.Name]
		}
	case *ast.CallExpr:
		name := ""
		switch fun := node.Fun.(type) {
		case *ast.Ident:
			name = fun.Name
		case *ast.SelectorExpr:
			if pkg, ok := fun.X.(*ast.Ident); ok {
				name = pkg.Name + "." + fun.Sel.Name
			}
		}
		args := make([]any, len(node.Args))
		for i, arg := range node.Args {
			args[i] = eval(arg)
		}
		return g.call(name, args, depth+1)
	case *ast.CompositeLit:
		switch t := node.Type.(type) {
		case *ast.Ident:
			if t.Name == "CatalogEntry" {
				return g.entry(node, scope, depth+1)
			}
		case *ast.ArrayType, nil:
			values := make([]any, len(node.Elts))
			for i, elt := range node.Elts {
				values[i] = eval(elt)
			}
			return values
		}
	}
	return nil
}

func dataBinary(op token.Token, x, y any) any {
	switch a := x.(type) {
	case string:
		if b, ok := y.(string); ok {
			switch op {
			case token.ADD:
				return a + b
			case token.EQL:
				return a == b
			case token.NEQ:
				return a != b
			}
		}
	case int:
		if b, ok := y.(int); ok {
			switch op {
			case token.ADD:
				return a + b
			case token.SUB:
				return a - b
			case token.EQL:
				return a == b
			case token.NEQ:
				return a != b
			case token.GEQ:
				return a >= b
			case token.GTR:
				return a > b
			case token.LEQ:
				return a <= b
			case token.LSS:
				return a < b
			}
		}
	case bool:
		if b, ok := y.(bool); ok {
			switch op {
			case token.LAND:
				return a && b
			case token.LOR:
				return a || b
			case token.EQL:
				return a == b
			case token.NEQ:
				return a != b
			}
		}
	}
	return nil
}

func (g *gallerySource) entry(literal *ast.CompositeLit, scope evalScope, depth int) bindings {
	row := bindings{}
	for _, elt := range literal.Elts {
		if field, ok := elt.(*ast.KeyValueExpr); ok {
			if key, ok := field.Key.(*ast.Ident); ok {
				switch key.Name {
				case "Code", "EnglishName", "Topic", "Guide", "sourceFile", "ID", "Index", "Name", "ShortName", "Purpose", "PurposeKey":
					row[key.Name] = g.eval(field.Value, scope, depth+1)
				case "render", "customRender", "sections", "readingSections":
					row[key.Name] = field.Value
				}
			}
		}
	}
	return row
}

func (g *gallerySource) call(name string, args []any, depth int) any {
	str := func(i int) string {
		if i < len(args) {
			return asString(args[i])
		}
		return ""
	}
	switch name {
	case "append":
		if len(args) != 0 {
			if values, ok := args[0].([]any); ok {
				return slices.Concat(values, args[1:])
			}
		}
	case "len":
		if len(args) == 1 {
			if values, ok := args[0].([]any); ok {
				return len(values)
			}
		}
	case "galleryText":
		if str(0) == "zh-Hans" {
			return g.zh[str(1)]
		}
	case "fmt.Sprint":
		return fmt.Sprint(args...)
	case "fmt.Sprintf":
		if len(args) > 0 {
			return fmt.Sprintf(str(0), args[1:]...)
		}
	case "strings.ReplaceAll":
		return strings.ReplaceAll(str(0), str(1), str(2))
	case "strings.Fields":
		return strings.Fields(str(0))
	case "strings.HasPrefix":
		return strings.HasPrefix(str(0), str(1))
	case "strings.HasSuffix":
		return strings.HasSuffix(str(0), str(1))
	case "strconv.Itoa":
		if len(args) == 1 {
			if value, ok := args[0].(int); ok {
				return strconv.Itoa(value)
			}
		}
	default:
		fn := g.funcs[name]
		if fn == nil || depth > 64 || !isDataFunction(fn) {
			return nil
		}
		scope := evalScope{}
		i := 0
		for _, field := range fn.Type.Params.List {
			for _, param := range field.Names {
				if i < len(args) {
					scope[param.Name] = new(args[i])
				}
				i++
			}
		}
		value, _ := g.evalBlock(fn.Body.List, scope, depth+1)
		return value
	}
	return nil
}

func isDataFunction(fn *ast.FuncDecl) bool {
	if fn.Body == nil || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return false
	}
	result, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
	return ok && (result.Name == "string" || result.Name == "CatalogEntry")
}

func (g *gallerySource) evalBlock(stmts []ast.Stmt, scope evalScope, depth int) (any, bool) {
	eval := func(expr ast.Expr) any { return g.eval(expr, scope, depth+1) }
	for _, node := range stmts {
		switch node := node.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) == len(node.Rhs) && (node.Tok == token.DEFINE || node.Tok == token.ASSIGN) {
				values := make([]any, len(node.Rhs))
				for i, expr := range node.Rhs {
					values[i] = eval(expr)
				}
				for i, expr := range node.Lhs {
					switch expr := expr.(type) {
					case *ast.Ident:
						if variable := scope[expr.Name]; node.Tok == token.ASSIGN && variable != nil {
							*variable = values[i]
						} else {
							scope[expr.Name] = &values[i]
						}
					case *ast.SelectorExpr:
						if fields, ok := eval(expr.X).(bindings); ok {
							switch name := expr.Sel.Name; name {
							case "render", "customRender", "sections", "readingSections":
								fields[name] = node.Rhs[i]
							default:
								fields[name] = values[i]
							}
						}
					}
				}
			}
		case *ast.IfStmt:
			local := maps.Clone(scope)
			if node.Init != nil {
				g.evalBlock([]ast.Stmt{node.Init}, local, depth)
			}
			condition, ok := g.eval(node.Cond, local, depth+1).(bool)
			if !ok {
				continue
			}
			if condition {
				if value, returned := g.evalBlock(node.Body.List, local, depth); returned {
					return value, true
				}
			} else if node.Else != nil {
				if value, returned := g.evalBlock([]ast.Stmt{node.Else}, local, depth); returned {
					return value, true
				}
			}
		case *ast.BlockStmt:
			if value, returned := g.evalBlock(node.List, maps.Clone(scope), depth); returned {
				return value, true
			}
		case *ast.SwitchStmt:
			local := maps.Clone(scope)
			if node.Init != nil {
				g.evalBlock([]ast.Stmt{node.Init}, local, depth)
			}
			tag := g.eval(node.Tag, local, depth+1)
			if node.Tag == nil {
				tag = true
			}
			var body []ast.Stmt
			for _, item := range node.Body.List {
				clause := item.(*ast.CaseClause)
				if clause.List == nil {
					body = clause.Body
				}
				if slices.ContainsFunc(clause.List, func(expr ast.Expr) bool {
					return dataBinary(token.EQL, tag, g.eval(expr, local, depth+1)) == true
				}) {
					body = clause.Body
					break
				}
			}
			if value, returned := g.evalBlock(body, local, depth); returned {
				return value, true
			}
		case *ast.ReturnStmt:
			if len(node.Results) == 1 {
				return eval(node.Results[0]), true
			}
		}
	}
	return nil, false
}

func asString(value any) string {
	s, _ := value.(string)
	return s
}
