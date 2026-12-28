package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

type themeContract struct {
	Tokens      *packageAPI `json:"tokens,omitempty"`
	Appearances *packageAPI `json:"appearances,omitempty"`
	Syntax      *syntaxAPI  `json:"syntax,omitempty"`
}

type syntaxStyle struct {
	Name  string   `json:"name"`
	Value string   `json:"value"`
	Faces []string `json:"faces,omitempty"`
}

type syntaxAPI struct {
	Styles    []syntaxStyle `json:"styles"`
	Types     []declaration `json:"types"`
	Functions []declaration `json:"functions"`
	Constants []declaration `json:"constants"`
}

func listThemeTokens(source fs.FS, section string) (themeContract, error) {
	var result themeContract
	if section != "syntax" {
		api, err := readPackageAPI(source, "ui/theme")
		if err != nil {
			return result, err
		}
		if section == "all" || section == "tokens" {
			result.Tokens = &packageAPI{
				Package: api.Package, Doc: api.Doc,
				Types: selectDeclarations(api.Types, func(name string) bool {
					return strings.HasSuffix(name, "Tokens") ||
						strings.HasPrefix(name, "OLEDFrame") ||
						hasName(name, "Tone", "Tint", "ShadowSpec", "TokenGroup", "TokenSpec", "ContrastKind", "TextRole", "TextStyle", "ControlSize", "Recipes", "RowSurface", "ValueScaleSpec", "BackdropPalette")
				}),
				Functions: selectDeclarations(api.Functions, func(name string) bool {
					return strings.Contains(name, "Tokens") ||
						hasName(name, "Color", "ColorRoleCount", "Style", "TextRoleStyle", "ActiveScopeCount", "HasScope",
							"BindCompactControl", "DisabledValueColor", "InsideStrokeStyle", "MutedDiffColor", "SRGBA8", "SymbolContrastInks") ||
						strings.HasPrefix(name, "Apply") ||
						strings.HasPrefix(name, "Paint") ||
						strings.HasPrefix(name, "Contrast") ||
						strings.HasPrefix(name, "Recipe") ||
						hasName(name, "AccentOf", "Catalog", "ChartOf", "Composite", "DefaultAccent", "DiffOf", "FormatHex", "TintPercent", "TintAmount", "ScaleAlpha", "WithAlpha8", "RelativeLuminance", "NestedRadius", "OuterRadius", "ZoomLevels", "StepZoom")
				}),
				Methods: slices.DeleteFunc(slices.Clone(api.Methods), func(d declaration) bool {
					return !hasName(d.Receiver, "Tokens", "*Tokens", "ContrastKind", "Tint", "*Tint", "ShadowSpec", "TypographyTokens", "TextStyle", "ControlSize", "Recipes", "*Recipes", "RowSurface", "*RowSurface")
				}),
				Constants: selectDeclarations(api.Constants, func(name string) bool {
					return strings.HasPrefix(name, "DefaultTint") ||
						strings.HasPrefix(name, "Group") ||
						strings.HasPrefix(name, "Contrast") ||
						strings.HasPrefix(name, "OLEDFrame") ||
						strings.HasPrefix(name, "Space") ||
						strings.HasPrefix(name, "Control") ||
						strings.HasPrefix(name, "BorderWidth") ||
						strings.HasPrefix(name, "Duration") ||
						strings.HasPrefix(name, "Icon") ||
						strings.HasPrefix(name, "CapacityTrack") ||
						strings.HasPrefix(name, "ReadingWidth") ||
						strings.HasPrefix(name, "UserBubble") ||
						strings.HasPrefix(name, "LineHeight") ||
						strings.HasPrefix(name, "BaseSize") ||
						strings.HasPrefix(name, "ReadingSize") ||
						strings.HasPrefix(name, "Text") ||
						hasName(name, "RadiusPill", "ReadingSafePaddingX", "DefaultMonoFont")
				}),
				Variables: selectDeclarations(api.Variables, func(name string) bool {
					return hasName(name, "ReadingHeadingRatios")
				}),
			}
		}
		if section == "all" || section == "appearances" {
			result.Appearances = &packageAPI{
				Package: api.Package,
				Types: selectDeclarations(api.Types, func(name string) bool {
					return strings.HasPrefix(name, "Appearance") ||
						strings.HasPrefix(name, "Preset") ||
						hasName(name, "PanelMaterial", "RadiusStyle", "SyntaxScheme", "TypographyOptions")
				}),
				Functions: selectDeclarations(api.Functions, func(name string) bool {
					return strings.Contains(name, "Appearance") ||
						strings.Contains(name, "ReduceMotion") ||
						strings.Contains(name, "ReducedMotion") ||
						strings.HasPrefix(name, "Preset") ||
						hasName(name, "Theme", "ModeOf", "Adopt", "AdoptOptions", "WithOptions", "WithReducedMotion", "Resolve", "ResolveOptions", "SyntaxSchemeFor", "TraitsFor")
				}),
				Methods: slices.DeleteFunc(slices.Clone(api.Methods), func(d declaration) bool {
					return !hasName(d.Receiver, "*Appearance", "AppearancePrefs", "PanelMaterial", "*PanelMaterial", "RadiusStyle", "*RadiusStyle")
				}),
				Constants: selectDeclarations(api.Constants, func(name string) bool {
					return strings.HasPrefix(name, "Appearance") ||
						strings.HasPrefix(name, "Preset") ||
						strings.HasPrefix(name, "Panel") ||
						strings.HasPrefix(name, "Syntax") ||
						hasName(name, "RadiusCompact", "RadiusSharp", "RadiusSoft")
				}),
			}
		}
	}
	if section == "all" || section == "syntax" {
		syntax, err := readSyntaxAPI(source)
		if err != nil {
			return result, err
		}
		result.Syntax = &syntax
	}
	return result, nil
}

func readSyntaxAPI(source fs.FS) (syntaxAPI, error) {
	api, err := readPackageAPI(source, "ui/codeblock")
	if errors.Is(err, fs.ErrNotExist) {
		if xAPI, xErr := readPackageAPI(source, "x/codeblock"); xErr == nil || !errors.Is(xErr, fs.ErrNotExist) {
			api, err = xAPI, xErr
		}
	}
	if err != nil {
		return syntaxAPI{}, err
	}
	result := syntaxAPI{
		Types: selectDeclarations(api.Types, func(name string) bool {
			return hasName(name, "CodeStyle", "CodeColorMode", "AppearanceState")
		}),
		Functions: selectDeclarations(api.Functions, func(name string) bool {
			return hasName(name, "CodeStyles", "CodeTheme", "CodeThemeFor", "ResolveStyle", "ResolveStyleFor", "ApplyFace")
		}),
		Constants: selectDeclarations(api.Constants, func(name string) bool {
			return strings.HasPrefix(name, "CodeStyle") || strings.HasPrefix(name, "CodeColor")
		}),
	}
	// CodeStyles delegates display order and palette selection to the core.
	// Match by value so the result always names the public constants.
	if !slices.ContainsFunc(result.Functions, func(d declaration) bool { return d.Name == "CodeStyles" }) {
		return syntaxAPI{}, fmt.Errorf("%s: missing CodeStyles", api.Package)
	}
	publicNames := map[string]string{}
	for _, d := range result.Constants {
		if value, err := strconv.Unquote(d.Value); d.Type == "CodeStyle" && err == nil {
			publicNames[value] = d.Name
		}
	}
	fset, files, err := parseGoFiles(source, "internal/uikernel/codeblockcore", parser.SkipObjectResolution)
	if err != nil {
		return syntaxAPI{}, err
	}
	values := map[string]string{}
	var order []string
	faces := map[string][]string{}
	for _, file := range files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.GenDecl:
				if decl.Tok != token.CONST {
					continue
				}
				for _, item := range decl.Specs {
					spec := item.(*ast.ValueSpec)
					for i, name := range spec.Names {
						if i < len(spec.Values) {
							if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
								values[name.Name], _ = strconv.Unquote(lit.Value)
							}
						}
					}
				}
			case *ast.FuncDecl:
				if decl.Recv != nil || decl.Body == nil {
					continue
				}
				switch decl.Name.Name {
				case "BuiltInStyles":
					order = codeStyleOrder(decl.Body)
					if len(order) == 0 {
						return syntaxAPI{}, fmt.Errorf("%s: cannot resolve BuiltInStyles order", fset.Position(decl.Pos()))
					}
				case "syntaxPaletteFor":
					faces = syntaxFaces(decl.Body)
				}
			}
		}
	}
	if len(order) == 0 {
		return syntaxAPI{}, fmt.Errorf("%s: cannot read CodeStyles", api.Package)
	}
	for _, name := range order {
		value, ok := values[name]
		if !ok || publicNames[value] == "" {
			return syntaxAPI{}, fmt.Errorf("%s: no matching CodeStyle constant for %s", api.Package, name)
		}
		result.Styles = append(result.Styles, syntaxStyle{Name: publicNames[value], Value: value, Faces: faces[name]})
	}
	return result, nil
}

func codeStyleOrder(body *ast.BlockStmt) []string {
	var list *ast.CompositeLit
	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			count++
			if len(n.Results) == 1 {
				list, _ = ast.Unparen(n.Results[0]).(*ast.CompositeLit)
			}
			return false
		}
		return true
	})
	if count != 1 || list == nil {
		return nil
	}
	var order []string
	for _, item := range list.Elts {
		id, ok := item.(*ast.Ident)
		if !ok {
			return nil
		}
		order = append(order, id.Name)
	}
	return order
}

func syntaxFaces(body *ast.BlockStmt) map[string][]string {
	faces := map[string][]string{}
	ast.Inspect(body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested {
			return false
		}
		clause, ok := node.(*ast.CaseClause)
		if !ok {
			return true
		}
		var names []string
		for _, stmt := range clause.Body {
			ast.Inspect(stmt, func(node ast.Node) bool {
				if _, nested := node.(*ast.FuncLit); nested {
					return false
				}
				ret, ok := node.(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					return true
				}
				if addr, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr); ok && addr.Op == token.AND {
					if id, ok := addr.X.(*ast.Ident); ok {
						names = append(names, id.Name)
					}
				}
				return true
			})
		}
		for _, expr := range clause.List {
			if id, ok := expr.(*ast.Ident); ok {
				faces[id.Name] = names
			}
		}
		return false
	})
	return faces
}

func selectDeclarations(all []declaration, keep func(string) bool) []declaration {
	var selected []declaration
	for _, decl := range all {
		if keep(decl.Name) {
			selected = append(selected, decl)
		}
	}
	return selected
}

func hasName(name string, options ...string) bool {
	return slices.Contains(options, name)
}
