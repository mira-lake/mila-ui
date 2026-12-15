package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
)

// Rule 12: Token-only style.Dynamic closures in ui/*.
func scanRule12TokenOnlyStyleDynamic(rec *antiBloatRecorder, fset *token.FileSet, relPath, pkg string, f productionFile) {
	fileThemeVars := collectSyntaxThemeVars(f, f.file)
	ast.PreorderStack(f.file, nil, func(n ast.Node, stack []ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		if gateMember(f, unwrapIndexExpr(call.Fun), tokenStylePath) != "Dynamic" {
			return true
		}
		fl, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if !ok || fl.Body == nil {
			return true
		}
		var scopeThemeVars map[string]bool
		if f.info == nil {
			scopeThemeVars = maps.Clone(fileThemeVars)
			for _, anc := range stack {
				switch a := anc.(type) {
				case *ast.FuncDecl:
					maps.Copy(scopeThemeVars, collectSyntaxThemeVars(f, a))
				case *ast.FuncLit:
					maps.Copy(scopeThemeVars, collectSyntaxThemeVars(f, a))
				}
			}
		}
		if isTokenOnlyStyleDynamic(f, fl, scopeThemeVars) {
			rec.add(ruleTokenOnlyStyleDynamic, pkg, fmt.Sprintf("%s s.Dynamic(token-only)", posLabel(fset, relPath, call.Pos())))
		}
		return true
	})
}

func isTokenOnlyStyleDynamic(f productionFile, fl *ast.FuncLit, syntaxThemeVars map[string]bool) bool {
	if f.info == nil {
		return isSyntaxTokenOnlyStyleDynamic(f, fl, syntaxThemeVars)
	}
	localDefs := map[types.Object]bool{}
	ast.Inspect(fl, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if obj := f.info.Defs[id]; obj != nil {
				localDefs[obj] = true
			}
		}
		return true
	})

	readsThemeTokens := false
	hasNonTokenDynamic := false

	ast.Inspect(fl.Body, func(n ast.Node) bool {
		if hasNonTokenDynamic {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if obj := calledObject(x.Fun, f.info); obj != nil {
				if obj.Pkg() != nil {
					p := obj.Pkg().Path()
					switch {
					case p == tokenStylePath:
						return true
					case p == milaThemeImportPath:
						if obj.Name() == "TokensOf" || obj.Name() == "TokensFor" || obj.Name() == "TokensPtrFor" || obj.Name() == "Resolve" || obj.Name() == "ResolveOptions" {
							readsThemeTokens = true
						}
						return true
					case p == modulePath+"/internal/uishared/paintutil":
						if obj.Name() == "ResolveTokens" || obj.Name() == "TokensOf" {
							readsThemeTokens = true
						}
						return true
					}
				}
				if _, isBuiltin := obj.(*types.Builtin); isBuiltin {
					return true
				}
				if _, isTypeName := obj.(*types.TypeName); isTypeName {
					return true
				}
			}
			// Method calls on values.
			if sel, ok := unwrapIndexExpr(x.Fun).(*ast.SelectorExpr); ok {
				if selInfo := f.info.Selections[sel]; selInfo != nil {
					recv := selInfo.Recv()
					if isThemeTokensSource(recv) {
						readsThemeTokens = true
						return true
					}
					if isPureStyleOrTokenValue(recv) {
						return true
					}
					hasNonTokenDynamic = true
					return false
				}
			}
			// Calling a free variable function (e.g. prop.Bool, readDisabled(), etc.) or non-style helper.
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
				obj := f.info.Uses[id]
				if obj != nil && !localDefs[obj] {
					if _, isBuiltin := obj.(*types.Builtin); isBuiltin {
						return true
					}
					if _, isTypeName := obj.(*types.TypeName); isTypeName {
						return true
					}
					// Package-level pure helper? If it takes only tokens/scalars we cannot prove purity unless it has no captures;
					// conservatively treat any non-theme/non-style function call as dynamic to avoid false positives.
					hasNonTokenDynamic = true
					return false
				}
			} else if _, ok := x.Fun.(*ast.SelectorExpr); ok {
				// Non-style, non-theme package call (e.g. motion.Reduced(), paintutil.ObserveHost(), etc.).
				hasNonTokenDynamic = true
				return false
			}
		case *ast.Ident:
			obj := f.info.Uses[x]
			if obj == nil || localDefs[obj] {
				return true
			}
			v, isVar := obj.(*types.Var)
			if !isVar || v.IsField() {
				return true
			}
			if isThemeTokensSource(v.Type()) {
				readsThemeTokens = true
				return true
			}
			if isReactiveNonTokenType(v.Type()) {
				hasNonTokenDynamic = true
				return false
			}
		}
		return true
	})

	return readsThemeTokens && !hasNonTokenDynamic
}

func isThemeTokensSource(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	named, ok := u.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	pkg := named.Obj().Pkg().Path()
	name := named.Obj().Name()
	if pkg == milaThemeImportPath && (name == "Tokens" || name == "Appearance") {
		return true
	}
	if pkg == modulePath+"/internal/uishared/paintutil" && name == "ScopedTokens" {
		return true
	}
	if (pkg == mygoUIImportPath || pkg == reactivePath) && (name == "Reader" || name == "Memo" || name == "Signal") {
		if targs := named.TypeArgs(); targs != nil && targs.Len() == 1 {
			return isThemeTokensSource(targs.At(0))
		}
	}
	return false
}

func isPureStyleOrTokenValue(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	named, ok := u.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	pkg := named.Obj().Pkg().Path()
	return pkg == tokenStylePath || pkg == milaThemeImportPath
}

func isReactiveNonTokenType(t types.Type) bool {
	if t == nil {
		return false
	}
	if isThemeTokensSource(t) {
		return false
	}
	u := types.Unalias(t)
	if _, isSig := u.(*types.Signature); isSig {
		return true
	}
	return handleType(t)
}

func isSyntaxThemeTypeExpr(f productionFile, expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.StarExpr:
		return isSyntaxThemeTypeExpr(f, e.X)
	case *ast.IndexExpr:
		if m := gateMember(f, e.X, mygoUIImportPath); m == "Reader" || m == "Memo" || m == "Signal" {
			return isSyntaxThemeTypeExpr(f, e.Index)
		}
	case *ast.SelectorExpr:
		if m := gateMember(f, e, milaThemeImportPath); m == "Tokens" || m == "Appearance" {
			return true
		}
		if m := gateMember(f, e, modulePath+"/internal/uishared/paintutil"); m == "ScopedTokens" {
			return true
		}
	}
	return false
}

func isSyntaxThemeInitExpr(f productionFile, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	base := unwrapIndexExpr(call.Fun)
	if m := gateMember(f, base, milaThemeImportPath); m == "TokensOf" || m == "TokensFor" || m == "TokensPtrFor" || m == "Resolve" || m == "ResolveOptions" {
		return true
	}
	if m := gateMember(f, base, modulePath+"/internal/uishared/paintutil"); m == "ObserveTheme" || m == "ObserveThemeOn" || m == "ResolveTokens" || m == "TokensOf" {
		return true
	}
	return false
}

func collectSyntaxThemeVars(f productionFile, root ast.Node) map[string]bool {
	vars := map[string]bool{}
	addFieldList := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			if isSyntaxThemeTypeExpr(f, field.Type) {
				for _, id := range field.Names {
					vars[id.Name] = true
				}
			}
		}
	}
	switch r := root.(type) {
	case *ast.FuncDecl:
		addFieldList(r.Type.Params)
	case *ast.FuncLit:
		addFieldList(r.Type.Params)
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if n != root {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || i >= len(x.Rhs) {
					continue
				}
				if isSyntaxThemeInitExpr(f, x.Rhs[i]) {
					vars[id.Name] = true
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if isSyntaxThemeTypeExpr(f, x.Type) || (i < len(x.Values) && isSyntaxThemeInitExpr(f, x.Values[i])) {
					vars[id.Name] = true
				}
			}
		}
		return true
	})
	return vars
}

func isSyntaxTokenOnlyStyleDynamic(f productionFile, fl *ast.FuncLit, syntaxThemeVars map[string]bool) bool {
	themeVars := maps.Clone(syntaxThemeVars)
	if themeVars == nil {
		themeVars = map[string]bool{}
	}
	maps.Copy(themeVars, collectSyntaxThemeVars(f, fl))

	readsTheme := false
	hasOtherCall := false
	ast.Inspect(fl.Body, func(n ast.Node) bool {
		if hasOtherCall {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		base := unwrapIndexExpr(call.Fun)
		if gateMember(f, base, tokenStylePath) != "" {
			return true
		}
		if m := gateMember(f, base, milaThemeImportPath); m != "" {
			if m == "TokensOf" || m == "TokensFor" || m == "TokensPtrFor" || m == "Resolve" || m == "ResolveOptions" {
				readsTheme = true
			}
			return true
		}
		if sel, ok := base.(*ast.SelectorExpr); ok {
			if sel.Sel.Name == "Get" || sel.Sel.Name == "Peek" {
				if isSyntaxThemeInitExpr(f, sel.X) {
					readsTheme = true
					return true
				}
				if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok && themeVars[id.Name] {
					readsTheme = true
					return true
				}
			}
		}
		if id, ok := base.(*ast.Ident); ok {
			switch id.Name {
			case "min", "max", "len", "int", "float32", "float64", "uint8":
				return true
			}
		}
		hasOtherCall = true
		return false
	})
	return readsTheme && !hasOtherCall
}

func isRule13RootType(t types.Type) bool {
	if t == nil {
		return false
	}
	u := types.Unalias(t)
	if ptr, ok := u.(*types.Pointer); ok {
		u = types.Unalias(ptr.Elem())
	}
	return sdkType(u, "Element") ||
		sdkType(u, "TextInputElement") ||
		sdkType(u, "TextAreaElement") ||
		sdkType(u, "OneTimeCodeElement")
}

func isSyntaxRule13RootType(f productionFile, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(star.X)
	}
	switch gateMember(f, syntaxDeclType(expr), mygoUIImportPath) {
	case "Element", "TextInputElement", "TextAreaElement", "OneTimeCodeElement":
		return true
	}
	return false
}

func isRule13DisabledMethod(f productionFile, sel *ast.SelectorExpr) bool {
	if f.info == nil {
		return true
	}
	return sdkMethod(f, sel, "Element") ||
		sdkMethod(f, sel, "TextInputElement") ||
		sdkMethod(f, sel, "TextAreaElement") ||
		sdkMethod(f, sel, "OneTimeCodeElement")
}

func syntaxLocalTypeName(id *ast.Ident) string {
	if id == nil || id.Obj == nil {
		return ""
	}
	extract := func(expr ast.Expr) string {
		expr = ast.Unparen(expr)
		if star, ok := expr.(*ast.StarExpr); ok {
			expr = ast.Unparen(star.X)
		}
		if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			expr = ast.Unparen(unary.X)
		}
		if comp, ok := expr.(*ast.CompositeLit); ok {
			expr = ast.Unparen(comp.Type)
		}
		expr = unwrapIndexExpr(expr)
		if ident, ok := expr.(*ast.Ident); ok {
			return ident.Name
		}
		return ""
	}
	switch d := id.Obj.Decl.(type) {
	case *ast.Field:
		return extract(d.Type)
	case *ast.ValueSpec:
		if d.Type != nil {
			return extract(d.Type)
		}
		for i, name := range d.Names {
			if name.Obj == id.Obj && i < len(d.Values) {
				return extract(d.Values[i])
			}
		}
	case *ast.AssignStmt:
		for i, lhs := range d.Lhs {
			if lid, ok := ast.Unparen(lhs).(*ast.Ident); ok && lid.Obj == id.Obj && i < len(d.Rhs) {
				return extract(d.Rhs[i])
			}
		}
	}
	return ""
}

func funcDeclKey(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	recv := ast.Unparen(fn.Recv.List[0].Type)
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = ast.Unparen(star.X)
	}
	recv = unwrapIndexExpr(recv)
	if id, ok := recv.(*ast.Ident); ok {
		return id.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}

func typesFuncDeclKey(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return fn.Name()
	}
	recv := types.Unalias(sig.Recv().Type())
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(ptr.Elem())
	}
	if named, ok := recv.(*types.Named); ok {
		return named.Obj().Name() + "." + fn.Name()
	}
	return fn.Name()
}
