package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
)

var fixedDefaultPlacementTypes = map[string]bool{
	"composer.OrchestrationPlacement": true, // Chooses a position within the composer layout.
	"dropzone.ListPlacement":          true, // Chooses where the drop target shows its list.
	"inlineedit.BarPlacement":         true, // Chooses which side of the span holds the inline bar.
}

var directionalPlacementDefaults = map[string]string{
	"menu.Placement":         "MenuBelowStart",     // Starts below the anchor and adjusts to space.
	"notification.Placement": "NotificationTopEnd", // Starts in the viewport's top-end corner.
}

type placementConstant struct {
	name       *ast.Ident
	typ, value ast.Expr
	index      int
	file       productionFile
}

func collectPlacementConstants(files []productionFile) []placementConstant {
	var constants []placementConstant
	for _, f := range files {
		for _, decl := range f.file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.CONST {
				continue
			}
			var typ ast.Expr
			var values []ast.Expr
			for index, spec := range group.Specs {
				cs := spec.(*ast.ValueSpec)
				if len(cs.Values) > 0 {
					typ, values = cs.Type, cs.Values
				}
				for i, id := range cs.Names {
					if i < len(values) {
						constants = append(constants, placementConstant{id, typ, values[i], index, f})
					}
				}
			}
		}
	}
	return constants
}

type placementIndex struct {
	names   map[string]placementConstant
	objects map[*ast.Object]placementConstant
}

func (idx placementIndex) syntaxValue(c placementConstant, depth int) (string, constant.Value) {
	if depth > 32 {
		return "", nil
	}
	value := ast.Unparen(c.value)
	typ, _ := syntaxAliasTarget(c.typ).(*ast.Ident)
	if typ == nil {
		if call, ok := value.(*ast.CallExpr); ok && len(call.Args) == 1 {
			typ, _ = syntaxAliasTarget(call.Fun).(*ast.Ident)
			if typ != nil {
				value = call.Args[0]
			}
		}
	}
	name := ""
	if typ != nil {
		name = typ.Name
	}
	if ref, ok := value.(*ast.Ident); ok {
		entry, found := idx.objects[ref.Obj]
		if ref.Obj == nil && ref.Name != "iota" {
			entry, found = idx.names[ref.Name]
		}
		if found {
			referencedType, v := idx.syntaxValue(entry, depth+1)
			if name == "" {
				name = referencedType
			}
			return name, v
		}
	}
	return name, syntaxGateConstant(value, c.file.importNames(), c.index, 0)
}

func placementProblems(files []productionFile, layouts map[string]bool, defaults map[string]string) ([]string, map[string]bool, map[string]string) {
	var problems []string
	actual := map[string]bool{}
	directional := map[string]string{}
	pkg := files[0].file.Name.Name
	placementTypes := map[string]bool{}
	zeroConstants := map[string][]string{}
	for _, f := range files {
		for _, decl := range f.file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				ty := spec.(*ast.TypeSpec)
				name := ty.Name.Name
				if !ty.Name.IsExported() || !strings.HasSuffix(name, "Placement") {
					continue
				}
				if pkg == "sidebar" && name == "HoverPlacement" && !ty.Assign.IsValid() {
					problems = append(problems, "sidebar.HoverPlacement must reuse an existing placement type")
				}
				if pkg == "helptip" || pkg == "picker" {
					if !ty.Assign.IsValid() || gateMember(f, ty.Type, milaUIPrefix+"surface") != "Placement" {
						problems = append(problems, pkg+"."+name+" must alias surface.Placement")
					}
				}
				if !ty.Assign.IsValid() {
					if f.info != nil {
						basic, ok := gateUnderlying(f, ty.Type).(*types.Basic)
						if !ok || basic.Info()&types.IsInteger == 0 {
							continue
						}
					} else {
						id, ok := syntaxDeclType(ty.Type).(*ast.Ident)
						if !ok || !strings.HasPrefix(id.Name, "int") && !strings.HasPrefix(id.Name, "uint") {
							continue
						}
					}
					placementTypes[name] = true
				}
			}
		}
	}
	constants := collectPlacementConstants(files)
	idx := placementIndex{map[string]placementConstant{}, map[*ast.Object]placementConstant{}}
	for _, c := range constants {
		if c.name.Obj != nil {
			idx.objects[c.name.Obj] = c
		}
		if prev, ok := idx.names[c.name.Name]; !ok || prev.file.info == nil && c.file.info != nil {
			idx.names[c.name.Name] = c
		}
	}
	for _, c := range constants {
		var name string
		var value constant.Value
		if c.file.info != nil {
			con, ok := c.file.info.Defs[c.name].(*types.Const)
			if !ok {
				continue
			}
			named, ok := types.Unalias(con.Type()).(*types.Named)
			if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Scope() != c.file.info.Scopes[c.file.file].Parent() {
				continue
			}
			name, value = named.Obj().Name(), con.Val()
		} else {
			name, value = idx.syntaxValue(c, 0)
		}
		if value != nil && value.Kind() == constant.Int && constant.Sign(value) == 0 {
			zeroConstants[name] = append(zeroConstants[name], c.name.Name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(placementTypes)) {
		key := pkg + "." + name
		if layouts[key] {
			actual[key] = true
			continue
		}
		zeros := zeroConstants[name]
		if len(zeros) == 0 {
			problems = append(problems, key+" must declare a zero-valued Auto constant")
			continue
		}
		for _, zero := range zeros {
			if defaults[key] == zero {
				directional[key] = zero
				continue
			}
			if !strings.HasSuffix(zero, "Auto") {
				problems = append(problems, pkg+"."+zero+" must end in Auto")
			}
		}
	}
	return problems, actual, directional
}

func TestPlacementVocabulary(t *testing.T) {
	actual := map[string]bool{}
	directional := map[string]string{}
	files := uiGateFiles(t)
	packages := map[string][]productionFile{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		dir := path.Dir(name)
		packages[dir] = append(packages[dir], files[name])
	}
	for name, pkg := range packages {
		problems, layouts, defaults := placementProblems(pkg, fixedDefaultPlacementTypes, directionalPlacementDefaults)
		for _, p := range problems {
			t.Errorf("%s: %s", name, p)
		}
		for key := range layouts {
			actual[key] = true
		}
		for key, value := range defaults {
			directional[key] = value
		}
	}
	checkGateBudget(t, actual, fixedDefaultPlacementTypes)
	checkGateBudget(t, directional, directionalPlacementDefaults)
}
