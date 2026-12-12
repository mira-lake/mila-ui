package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
)

// A window-only reader belongs to the declaration that combines it with
// local state. An extra default in the same file must still be reviewed.
var ambientMotionDefaults = map[string]int{
	// Policy display and options-free meters.
	"ui/appearance/section_motion.go (*panel).motionSection": 1,
	"ui/meter/percent.go ContextPercent":                     1,
	"ui/meter/context_ring.go ContextRing":                   1,

	// Static and reactive overrides are combined in these reader adapters.
	"ui/card/reactive.go combineReduce":              1,
	"ui/checklist/reactive.go combineReduce":         1,
	"ui/gauge/gauge.go combineReduce":                1,
	"ui/imageviewer/reactive.go combineReduce":       1,
	"ui/menu/reactive.go combineReduce":              1,
	"ui/meter/reactive.go combineReduce":             1,
	"ui/motion/paint.go combineReduceSource":         1,
	"ui/pagetransition/page.go combineReduce":        1,
	"ui/progressring/ring.go combineReduce":          1,
	"ui/radiocard/radiocard.go combineReduce":        1,
	"ui/recorder/reactive.go combineReduce":          1,
	"ui/scrollprogress/types.go combineReduceSource": 1,
	"ui/skeleton/appearance.go combineReduce":        1,
	"ui/spinner/spinner.go combineReduce":            1,
	"ui/spoiler/text.go combineReduceSource":         1,
	"ui/stepper/reactive.go combineReduce":           1,
	"ui/taskcard/reactive.go combineReduce":          1,
	"ui/toggle/reactive.go combineReduce":            1,
	"ui/toolbar/reactive.go combineReduce":           1,

	// Window state is shared across independently sampled options or cells.
	"ui/badge/badge.go buildIndicatorNode":                   1,
	"ui/pathpicker/interaction.go bind":                      1,
	"ui/table/table.go Table":                                1,
	"ui/table/valuebar.go ValueBarCell":                      1,
	"ui/table/valuebar_entrance.go ValueBarEntranceProgress": 1,
	"ui/tableofcontents/navigation.go Navigation":            1,
	"ui/working/motion.go bindPaint":                         1, // The draw callback applies the local veto.
}

func reducedFunction(f productionFile, expr ast.Expr) bool {
	for range 16 {
		switch e := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = e.X
			continue
		case *ast.Ident:
			if value := syntaxBindingValue(e); value != nil {
				expr = value
				continue
			}
		}
		return gateMember(f, expr, milaUIPrefix+"motion") == "Reduced"
	}
	return false
}

func motionDefaults(f productionFile) int {
	return countMotionDefaults(f.file, f)
}

func countMotionDefaults(node ast.Node, f productionFile) int {
	count := 0
	for n := range ast.Preorder(node) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !reducedFunction(f, call.Fun) {
			continue
		}
		arg := ast.Unparen(call.Args[0])
		if fn, ok := arg.(*ast.FuncLit); ok && len(fn.Body.List) == 1 {
			if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				arg = ret.Results[0]
			}
		}
		v := gateValue(f, arg)
		if v != nil && v.Kind() == constant.Bool && !constant.BoolVal(v) {
			count++
		}
	}
	return count
}

func motionField(name string) bool {
	return name == "ReduceMotion" || name == "ReduceMotionFunc" || name == "ReduceMotionReader"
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
				for _, id := range field.Names {
					if !motionField(id.Name) || id.Name == "ReduceMotion" && !boolField(f, field.Type) {
						continue
					}
					name := ty.Name.Name
					if id.Name != "ReduceMotion" {
						name += "." + id.Name
					}
					fields[gateBinding(f, id)] = name
					if id.Obj != nil {
						fields[id.Obj] = name
					}
				}
			}
		}
	}
	return fields
}

func motionOverrideReads(f productionFile, index syntaxTypeIndex) map[any]bool {
	ignored := map[*ast.SelectorExpr]bool{}
	for n := range ast.Preorder(f.file) {
		s, ok := n.(*ast.AssignStmt)
		if !ok || (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) {
			continue
		}
		for i, lhs := range s.Lhs {
			expr := ast.Unparen(lhs)
			if id, ok := expr.(*ast.Ident); ok && id.Name == "_" && len(s.Lhs) == len(s.Rhs) {
				expr = ast.Unparen(s.Rhs[i])
			}
			if sel, ok := expr.(*ast.SelectorExpr); ok && motionField(sel.Sel.Name) {
				ignored[sel] = true
			}
		}
	}
	got := map[any]bool{}
	for n := range ast.Preorder(f.file) {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || !motionField(s.Sel.Name) || ignored[s] {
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
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if n := countMotionDefaults(d, f); n > 0 {
				defaults[filename+" "+symbol] += n
			}
		})
		dir := path.Dir(filename)
		packages[dir] = append(packages[dir], f)
	}
	for dir, pkg := range packages {
		for name, read := range packageMotionOverrides(pkg) {
			if !read {
				if !strings.Contains(name, ".") {
					name += ".ReduceMotion"
				}
				t.Errorf("%s: %s is never read", dir, name)
			}
		}
	}
	checkGateBudget(t, defaults, ambientMotionDefaults)
}

// Check each override independently, including write-only siblings on a
// type whose static option is consumed.
func TestComponentMotionOverrideReaders(t *testing.T) {
	fixtureTracks(t, `import (
        sdk "github.com/egoist/mygo/ui"
        m "github.com/mira-lake/mila-ui/ui/motion"
    )
    type Options struct {
        ReduceMotion bool
        ReduceMotionFunc func() bool
        ReduceMotionReader sdk.Reader[bool]
    }
    type Other struct {
        ReduceMotion bool
        ReduceMotionFunc func() bool
        ReduceMotionReader sdk.Reader[bool]
    }
    func mount(o Options, x Other) {
        const off = !true
        read := m.Reduced[bool]
        _ = read(off)
        _ = m.Reduced[bool](false)
        _ = m.Reduced(func() bool { return false })
        _ = m.Reduced(true)
        _ = m.Reduced(o.ReduceMotion)
        _ = m.Reduced(x.ReduceMotionFunc)
        _ = m.Reduced(x.ReduceMotionReader.Get)
        o.ReduceMotionFunc, o.ReduceMotionReader = nil, nil
        x.ReduceMotion = true
        _, _ = x.ReduceMotion, o.ReduceMotionFunc
    }
    `, func(t *testing.T, f productionFile) {
		if got := motionDefaults(f); got != 3 {
			t.Errorf("window-only readers = %d, want 3", got)
		}
		checkGateBudget(t, packageMotionOverrides([]productionFile{f}), map[string]bool{
			"Options": true, "Options.ReduceMotionFunc": false, "Options.ReduceMotionReader": false,
			"Other": false, "Other.ReduceMotionFunc": true, "Other.ReduceMotionReader": true,
		})
	})
}
