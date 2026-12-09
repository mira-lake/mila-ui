package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"maps"
	"path"
	"slices"
	"testing"
)

var ambientMotionDefaults = map[string]int{
	"ui/appearance/section_motion.go": 1, // Displays the effective window policy.
	"ui/meter/percent.go":             1, // Applies the window default to the options-free percentage helper.
	"ui/table/valuebar.go":            1, // Snapshots window policy independently of each value bar.
}

func motionDefaults(f productionFile) int {
	count := 0
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 || gateMember(f, call.Fun, milaUIPrefix+"motion") != "Reduced" {
			continue
		}
		v := gateValue(f, call.Args[1])
		if v != nil && v.Kind() == constant.Bool && !constant.BoolVal(v) {
			count++
		}
	}
	return count
}

func motionOverrideFields(f productionFile) map[any]string {
	fields := map[any]string{}
	for _, decl := range f.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			ty := spec.(*ast.TypeSpec)
			st, ok := ast.Unparen(ty.Type).(*ast.StructType)
			if !ok || !ty.Name.IsExported() {
				continue
			}
			for _, field := range st.Fields.List {
				if !boolField(f, field.Type) {
					continue
				}
				for _, id := range field.Names {
					if id.Name == "ReduceMotion" {
						fields[gateBinding(f, id)] = ty.Name.Name
						if id.Obj != nil {
							fields[id.Obj] = ty.Name.Name
						}
					}
				}
			}
		}
	}
	return fields
}

func motionOverrideReads(f productionFile, index syntaxTypeIndex) map[any]bool {
	writes := map[*ast.SelectorExpr]bool{}
	for n := range ast.Preorder(f.file) {
		if s, ok := n.(*ast.AssignStmt); ok && (s.Tok == token.ASSIGN || s.Tok == token.DEFINE) {
			for _, lhs := range s.Lhs {
				if sel := gateSelector(lhs, "ReduceMotion"); sel != nil {
					writes[sel] = true
				}
			}
		}
	}
	got := map[any]bool{}
	for n := range ast.Preorder(f.file) {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || s.Sel.Name != "ReduceMotion" || writes[s] {
			continue
		}
		if f.info != nil {
			if selection := f.info.Selections[s]; selection != nil {
				got[selection.Obj()] = true
			}
		} else if field := index.structField(s, 0); field != nil {
			for _, id := range field.Names {
				if id.Name == s.Sel.Name {
					got[id.Obj] = true
				}
			}
		}
	}
	return got
}

func packageMotionOverrides(files []productionFile) map[string]bool {
	index := syntaxTypeIndex{}
	// Prefer active declarations for unresolved type names in inactive files.
	for _, typed := range []bool{false, true} {
		for _, f := range files {
			if (f.info != nil) != typed {
				continue
			}
			for name, obj := range f.file.Scope.Objects {
				if spec, ok := obj.Decl.(*ast.TypeSpec); ok {
					index[name] = spec
				}
			}
		}
	}
	declarations := map[any]string{}
	reads := map[any]bool{}
	for _, f := range files {
		maps.Copy(declarations, motionOverrideFields(f))
		maps.Copy(reads, motionOverrideReads(f, index))
	}
	consumed := map[string]bool{}
	for key, name := range declarations {
		consumed[name] = consumed[name] || reads[key]
	}
	return consumed
}

func TestComponentMotionOverride(t *testing.T) {
	defaults := map[string]int{}
	files := uiGateFiles(t)
	packages := map[string][]productionFile{}
	for _, filename := range slices.Sorted(maps.Keys(files)) {
		f := files[filename]
		if n := motionDefaults(f); n > 0 {
			defaults[filename] = n
		}
		dir := path.Dir(filename)
		packages[dir] = append(packages[dir], f)
	}
	for dir, pkg := range packages {
		for name, read := range packageMotionOverrides(pkg) {
			if !read {
				t.Errorf("%s: %s.ReduceMotion is never read", dir, name)
			}
		}
	}
	checkGateBudget(t, defaults, ambientMotionDefaults)
}
