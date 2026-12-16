package architecture_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
)

const (
	ruleTestClonedTestkitHelper          = "test_cloned_testkit_helper"
	ruleTestWallClockPolling             = "test_wall_clock_polling"
	ruleTestLiteralClickPoint            = "test_literal_click_point"
	ruleRenderPackageIdleUnmountContract = "render_package_idle_unmount_contract"

	testkitImportPath = modulePath + "/tests/internal/testkit"
)

type parsedTestFile struct {
	rel          string
	pkg          string
	file         *ast.File
	hasWallClock bool
	hasClickAt   bool
	hasIdleCall  bool
	hasCloned    bool
}

type repoTestSyntax struct {
	fset       *token.FileSet
	files      []parsedTestFile
	dirAllPath map[string][]string // dir rel -> all *_test.go full paths in that dir
}

// testFileMightDeclareClonedHelper performs a fast, sound raw-byte pre-filter
// checking whether a test file has any top-level `func <name>` matching
// clonedTestkitHelperNames before incurring full AST parsing.
func testFileMightDeclareClonedHelper(data []byte) bool {
	offset := 0
	for offset < len(data) {
		idx := bytes.Index(data[offset:], []byte("func"))
		if idx < 0 {
			return false
		}
		pos := offset + idx + 4
		offset = pos
		if pos >= len(data) || (data[pos] != ' ' && data[pos] != '\t') {
			continue
		}
		for pos < len(data) && (data[pos] == ' ' || data[pos] == '\t') {
			pos++
		}
		start := pos
		for pos < len(data) && ((data[pos] >= 'a' && data[pos] <= 'z') || (data[pos] >= 'A' && data[pos] <= 'Z') || (data[pos] >= '0' && data[pos] <= '9') || data[pos] == '_') {
			pos++
		}
		if pos > start && clonedTestkitHelperNames[strings.ToLower(string(data[start:pos]))] {
			return true
		}
	}
	return false
}

var loadRepoTestSyntax = sync.OnceValues(func() (repoTestSyntax, error) {
	root, err := filepath.Abs("../..")
	if err != nil {
		return repoTestSyntax{}, err
	}
	res := repoTestSyntax{
		fset:       token.NewFileSet(),
		dirAllPath: map[string][]string{},
	}
	for _, tree := range []string{"tests", "internal"} {
		base := filepath.Join(root, tree)
		if _, err := os.Stat(base); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(base, func(full string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			relPath, err := filepath.Rel(root, full)
			if err != nil {
				return err
			}
			rel := filepath.ToSlash(relPath)
			if d.IsDir() {
				if rel == "tests/architecture" || rel == "tests/internal/testkit" || d.Name() == "testdata" {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			pkgDir := path.Dir(rel)
			res.dirAllPath[pkgDir] = append(res.dirAllPath[pkgDir], full)
			data, err := os.ReadFile(full)
			if err != nil {
				return err
			}
			hasWall := bytes.Contains(data, []byte(`"time"`)) &&
				(bytes.Contains(data, []byte("Sleep")) ||
					bytes.Contains(data, []byte("Since")) ||
					bytes.Contains(data, []byte("Now")) ||
					bytes.Contains(data, []byte("Until")))
			hasClick := bytes.Contains(data, []byte("ClickAt"))
			hasIdle := bytes.Contains(data, []byte("AssertZeroIdleRepaints")) ||
				bytes.Contains(data, []byte("AssertCleanUnmount")) ||
				bytes.Contains(data, []byte("AssertStandardIdleAndUnmount"))
			hasCloned := strings.HasPrefix(rel, "tests/") && testFileMightDeclareClonedHelper(data)
			if !hasWall && !hasClick && !hasIdle && !hasCloned {
				return nil
			}
			f, err := parser.ParseFile(res.fset, full, data, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			res.files = append(res.files, parsedTestFile{
				rel:          rel,
				pkg:          pkgDir,
				file:         f,
				hasWallClock: hasWall,
				hasClickAt:   hasClick,
				hasIdleCall:  hasIdle,
				hasCloned:    hasCloned,
			})
			return nil
		})
		if err != nil {
			return repoTestSyntax{}, err
		}
	}
	slices.SortFunc(res.files, func(a, b parsedTestFile) int {
		return strings.Compare(a.rel, b.rel)
	})
	return res, nil
})

// clonedTestkitHelperNames lists lowercase helper function names that duplicate
// shared helpers already exported by tests/internal/testkit.
var clonedTestkitHelperNames = map[string]bool{
	"torgba":                 true,
	"clonergba":              true,
	"cloneimage":             true,
	"croprgba":               true,
	"snapshotrgba":           true,
	"imagesequal":            true,
	"diffpixels":             true,
	"diffbounds":             true,
	"paintedbounds":          true,
	"colordist":              true,
	"rgbanear":               true,
	"standardappearances":    true,
	"contrastappearances":    true,
	"peakcontrast":           true,
	"checktextcontrast":      true,
	"asserttextcontrast":     true,
	"assertlivethemeswitch":  true,
	"checkouterfocusring":    true,
	"motionpending":          true,
	"framepending":           true,
	"assertidle":             true,
	"assertzeroidlerepaints": true,
	"assertcleanunmount":     true,
	"accesscenter":           true,
	"mustfindaccess":         true,
	"mustclickaccess":        true,
	"mustclickrole":          true,
	"clickrect":              true,
	"dragbetween":            true,
	"assertdisabledcontract": true,
}

func scanClonedTestkitHelpers(fset *token.FileSet, rel string, f *ast.File) []string {
	if f == nil {
		return nil
	}
	var hits []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name == nil {
			continue
		}
		if clonedTestkitHelperNames[strings.ToLower(fn.Name.Name)] {
			hits = append(hits, fmt.Sprintf("%s func %s", posLabel(fset, rel, fn.Name.Pos()), fn.Name.Name))
		}
	}
	return hits
}

func isTimeCall(expr ast.Expr, timeAliases map[string]bool, fnName string) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	switch fn := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(fn.X).(*ast.Ident); ok && timeAliases[id.Name] && fn.Sel.Name == fnName {
			return true
		}
	case *ast.Ident:
		if timeAliases["."] && fn.Name == fnName {
			return true
		}
	}
	return false
}

func containsTimeNowCall(root ast.Node, timeAliases map[string]bool) bool {
	if root == nil {
		return false
	}
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		if found {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		if expr, ok := n.(ast.Expr); ok && isTimeCall(expr, timeAliases, "Now") {
			found = true
			return false
		}
		return true
	})
	return found
}

func scanWallClockPolling(fset *token.FileSet, rel string, f *ast.File) []string {
	if f == nil {
		return nil
	}
	timeAliases := map[string]bool{}
	for alias, imp := range fileImports(f) {
		if imp == "time" {
			timeAliases[alias] = true
		}
	}
	if len(timeAliases) == 0 {
		return nil
	}

	var hits []string
	seenPos := map[token.Pos]bool{}
	record := func(pos token.Pos, label string) {
		if !seenPos[pos] {
			seenPos[pos] = true
			hits = append(hits, fmt.Sprintf("%s %s", posLabel(fset, rel, pos), label))
		}
	}

	var walk func(node ast.Node, inLoop bool)
	walk = func(node ast.Node, inLoop bool) {
		if node == nil {
			return
		}
		ast.Inspect(node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				// Reset loop nesting across closure boundaries.
				walk(x.Body, false)
				return false
			case *ast.ForStmt:
				if x.Init != nil {
					walk(x.Init, inLoop)
				}
				if x.Cond != nil {
					if containsTimeNowCall(x.Cond, timeAliases) {
						record(x.Cond.Pos(), "for time.Now() polling")
					}
					walk(x.Cond, true)
				}
				if x.Post != nil {
					walk(x.Post, true)
				}
				if x.Body != nil {
					walk(x.Body, true)
				}
				return false
			case *ast.CallExpr:
				if isTimeCall(x, timeAliases, "Sleep") {
					record(x.Pos(), "time.Sleep")
					return true
				}
				if isTimeCall(x, timeAliases, "Since") {
					record(x.Pos(), "time.Since")
					return true
				}
				if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Sub" {
					if isTimeCall(sel.X, timeAliases, "Now") {
						record(x.Pos(), "time.Now().Sub")
						return true
					}
					for _, arg := range x.Args {
						if isTimeCall(arg, timeAliases, "Now") {
							record(x.Pos(), "Sub(time.Now())")
							return true
						}
					}
				}
				if inLoop {
					if isTimeCall(x, timeAliases, "Until") {
						record(x.Pos(), "for time.Until")
						return true
					}
					if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
						switch sel.Sel.Name {
						case "Before", "After":
							if isTimeCall(sel.X, timeAliases, "Now") {
								record(x.Pos(), "for time.Now()."+sel.Sel.Name)
							} else {
								for _, arg := range x.Args {
									if isTimeCall(arg, timeAliases, "Now") {
										record(x.Pos(), "for "+sel.Sel.Name+"(time.Now())")
										break
									}
								}
							}
						}
					}
				}
			}
			return true
		})
	}
	walk(f, false)
	return hits
}

func isNumericLiteralExpr(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return e.Kind == token.INT || e.Kind == token.FLOAT
	case *ast.UnaryExpr:
		return (e.Op == token.ADD || e.Op == token.SUB) && isNumericLiteralExpr(e.X)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			return isNumericLiteralExpr(e.X) && isNumericLiteralExpr(e.Y)
		}
	case *ast.CallExpr:
		if len(e.Args) == 1 {
			if id, ok := ast.Unparen(e.Fun).(*ast.Ident); ok {
				switch id.Name {
				case "float32", "float64", "int", "int32", "int64":
					return isNumericLiteralExpr(e.Args[0])
				}
			}
		}
	}
	return false
}

func isPointTypeExpr(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		return e.Sel.Name == "Point"
	case *ast.Ident:
		return e.Name == "Point"
	}
	return false
}

func isAllLiteralPointComposite(expr ast.Expr) bool {
	cl, ok := ast.Unparen(expr).(*ast.CompositeLit)
	if !ok || !isPointTypeExpr(cl.Type) {
		return false
	}
	for _, elt := range cl.Elts {
		val := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			val = kv.Value
		}
		if !isNumericLiteralExpr(val) {
			return false
		}
	}
	return true
}

func scanLiteralClickPoints(fset *token.FileSet, rel string, f *ast.File) []string {
	if f == nil {
		return nil
	}
	var hits []string
	for n := range ast.Preorder(f) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			continue
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "ClickAt" {
			continue
		}
		if isAllLiteralPointComposite(call.Args[0]) {
			hits = append(hits, fmt.Sprintf("%s ClickAt(literal Point)", posLabel(fset, rel, call.Pos())))
		}
	}
	return hits
}

var nonRenderingIdleUnmountExempt = map[string]string{
	"ui/prop":         "reactive property type aliases and static helpers without rendered elements",
	"ui/icons/brands": "nested brand-glyph asset subpackage verified under tests/icons",
}

func isTestkitHarnessTypeExpr(expr ast.Expr, tkAliases, pkgHarnessTypes map[string]bool) bool {
	if expr == nil {
		return false
	}
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(star.X)
	}
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(e.X).(*ast.Ident); ok && tkAliases[id.Name] && e.Sel.Name == "Harness" {
			return true
		}
	case *ast.Ident:
		if tkAliases["."] && e.Name == "Harness" {
			return true
		}
		if pkgHarnessTypes[e.Name] {
			return true
		}
	}
	return false
}

func localStructTypeName(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(star.X)
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func isTestingTTypeExpr(expr ast.Expr, testingAliases map[string]bool) bool {
	if expr == nil {
		return false
	}
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		switch t := ast.Unparen(star.X).(type) {
		case *ast.SelectorExpr:
			if id, ok := ast.Unparen(t.X).(*ast.Ident); ok && testingAliases[id.Name] && t.Sel.Name == "T" {
				return true
			}
		case *ast.Ident:
			if testingAliases["."] && t.Name == "T" {
				return true
			}
		}
		return false
	}
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(t.X).(*ast.Ident); ok && testingAliases[id.Name] && t.Sel.Name == "TB" {
			return true
		}
	case *ast.Ident:
		if testingAliases["."] && t.Name == "TB" {
			return true
		}
	}
	return false
}

func isGoTestEntryFunc(fn *ast.FuncDecl, testingAliases map[string]bool) bool {
	if fn == nil || fn.Recv != nil || fn.Name == nil || fn.Body == nil {
		return false
	}
	name := fn.Name.Name
	if name == "TestMain" || !strings.HasPrefix(name, "Test") {
		return false
	}
	if len(name) > 4 && unicode.IsLower(rune(name[4])) {
		return false
	}
	if fn.Type == nil || fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}
	param := fn.Type.Params.List[0]
	if len(param.Names) > 1 {
		return false
	}
	star, ok := ast.Unparen(param.Type).(*ast.StarExpr)
	if !ok {
		return false
	}
	return isTestingTTypeExpr(star, testingAliases)
}

// funcDeclInvokedFuncParamIndices returns the 0-based parameter indices of
// func-typed parameters that are actually invoked along executed paths of fn
// (skipping unexecuted closures and forwarding through known immediate runners
// such as t.Run or same-package helpers whose invoked indices are already known).
func funcDeclInvokedFuncParamIndices(
	fn *ast.FuncDecl,
	testingAliases map[string]bool,
	tkAliases map[string]bool,
	helperInvoked map[string]map[int]bool,
) map[int]bool {
	if fn == nil || fn.Body == nil || fn.Type == nil || fn.Type.Params == nil {
		return nil
	}
	funcParamIdx := map[string]int{}
	testingParams := map[string]bool{}
	paramPos := 0
	for _, field := range fn.Type.Params.List {
		_, isFunc := ast.Unparen(field.Type).(*ast.FuncType)
		isT := isTestingTTypeExpr(field.Type, testingAliases)
		if len(field.Names) == 0 {
			paramPos++
			continue
		}
		for _, id := range field.Names {
			if id.Name != "_" {
				if isFunc {
					funcParamIdx[id.Name] = paramPos
				}
				if isT {
					testingParams[id.Name] = true
				}
			}
			paramPos++
		}
	}
	if len(funcParamIdx) == 0 {
		return nil
	}

	invoked := map[int]bool{}
	walkedLits := map[*ast.FuncLit]bool{}
	var walkBlock func(block *ast.BlockStmt)
	walkBlock = func(block *ast.BlockStmt) {
		if block == nil {
			return
		}
		localAliases := map[string]int{}
		localLits := map[string]*ast.FuncLit{}
		ast.Inspect(block, func(n ast.Node) bool {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
			switch s := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range s.Lhs {
					id, ok := ast.Unparen(lhs).(*ast.Ident)
					if !ok || id.Name == "_" || i >= len(s.Rhs) {
						continue
					}
					u := ast.Unparen(s.Rhs[i])
					if lit, ok := u.(*ast.FuncLit); ok {
						localLits[id.Name] = lit
					} else if ref, ok := u.(*ast.Ident); ok {
						if idx, ok := funcParamIdx[ref.Name]; ok {
							localAliases[id.Name] = idx
						} else if idx, ok := localAliases[ref.Name]; ok {
							localAliases[id.Name] = idx
						}
					}
				}
			case *ast.ValueSpec:
				for i, id := range s.Names {
					if id.Name == "_" || i >= len(s.Values) {
						continue
					}
					u := ast.Unparen(s.Values[i])
					if lit, ok := u.(*ast.FuncLit); ok {
						localLits[id.Name] = lit
					} else if ref, ok := u.(*ast.Ident); ok {
						if idx, ok := funcParamIdx[ref.Name]; ok {
							localAliases[id.Name] = idx
						} else if idx, ok := localAliases[ref.Name]; ok {
							localAliases[id.Name] = idx
						}
					}
				}
			}
			return true
		})

		markParamExpr := func(expr ast.Expr) {
			switch a := ast.Unparen(expr).(type) {
			case *ast.FuncLit:
				if !walkedLits[a] {
					walkedLits[a] = true
					walkBlock(a.Body)
				}
			case *ast.Ident:
				if idx, ok := funcParamIdx[a.Name]; ok {
					invoked[idx] = true
				} else if idx, ok := localAliases[a.Name]; ok {
					invoked[idx] = true
				} else if lit := localLits[a.Name]; lit != nil && !walkedLits[lit] {
					walkedLits[lit] = true
					walkBlock(lit.Body)
				}
			}
		}

		ast.Inspect(block, func(n ast.Node) bool {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := ast.Unparen(call.Fun).(type) {
			case *ast.FuncLit:
				if !walkedLits[fun] {
					walkedLits[fun] = true
					walkBlock(fun.Body)
				}
			case *ast.Ident:
				if idx, ok := funcParamIdx[fun.Name]; ok {
					invoked[idx] = true
				} else if idx, ok := localAliases[fun.Name]; ok {
					invoked[idx] = true
				} else if lit := localLits[fun.Name]; lit != nil && !walkedLits[lit] {
					walkedLits[lit] = true
					walkBlock(lit.Body)
				}
				if indices := helperInvoked["fn:"+fun.Name]; len(indices) > 0 {
					for idx := range indices {
						if idx >= 0 && idx < len(call.Args) {
							markParamExpr(call.Args[idx])
						}
					}
				}
			case *ast.SelectorExpr:
				if id, ok := ast.Unparen(fun.X).(*ast.Ident); ok {
					if testingParams[id.Name] && (fun.Sel.Name == "Run" || fun.Sel.Name == "Cleanup") {
						for _, arg := range call.Args {
							markParamExpr(arg)
						}
					} else if tkAliases[id.Name] {
						switch fun.Sel.Name {
						case "ForEachMode", "ForEachAppearance", "ForEachPreset", "WithModes", "AssertStandardIdleAndUnmount", "New", "NewWith":
							for _, arg := range call.Args {
								markParamExpr(arg)
							}
						}
					}
				}
			}
			return true
		})
	}
	walkBlock(fn.Body)
	if len(invoked) == 0 {
		return nil
	}
	return invoked
}

func testPackageIdleUnmountCoverage(files []*ast.File) (hasZeroIdle, hasCleanUnmount bool) {
	if len(files) == 0 {
		return false, false
	}
	byPkg := map[string][]*ast.File{}
	for _, f := range files {
		if f == nil || f.Name == nil {
			continue
		}
		byPkg[f.Name.Name] = append(byPkg[f.Name.Name], f)
	}
	for _, pkgFiles := range byPkg {
		z, u := singlePackageIdleUnmountCoverage(pkgFiles)
		hasZeroIdle = hasZeroIdle || z
		hasCleanUnmount = hasCleanUnmount || u
		if hasZeroIdle && hasCleanUnmount {
			return true, true
		}
	}
	return hasZeroIdle, hasCleanUnmount
}

func singlePackageIdleUnmountCoverage(files []*ast.File) (hasZeroIdle, hasCleanUnmount bool) {
	type fileMeta struct {
		file           *ast.File
		tkAliases      map[string]bool
		testingAliases map[string]bool
		allImportNames map[string]bool
	}
	metas := make([]fileMeta, 0, len(files))
	for _, f := range files {
		tk := map[string]bool{}
		tst := map[string]bool{}
		allImp := map[string]bool{}
		for alias, imp := range fileImports(f) {
			if alias != "." && alias != "_" {
				allImp[alias] = true
			}
			if imp == testkitImportPath {
				tk[alias] = true
			}
			if imp == "testing" {
				tst[alias] = true
			}
		}
		metas = append(metas, fileMeta{
			file:           f,
			tkAliases:      tk,
			testingAliases: tst,
			allImportNames: allImp,
		})
	}

	// Pass 1: discover package-level harness types (aliases or structs embedding testkit.Harness),
	// struct fields holding a harness, harness-returning helper functions, package-level vars,
	// and all declared top-level functions/methods.
	pkgHarnessTypes := map[string]bool{}
	pkgStructDefs := map[string]struct {
		meta fileMeta
		st   *ast.StructType
	}{}
	pkgLocalFuncs := map[string]bool{}
	for _, m := range metas {
		for _, decl := range m.file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts := spec.(*ast.TypeSpec)
					if ts.Name == nil {
						continue
					}
					if isTestkitHarnessTypeExpr(ts.Type, m.tkAliases, pkgHarnessTypes) {
						pkgHarnessTypes[ts.Name.Name] = true
					}
					if st, ok := ast.Unparen(ts.Type).(*ast.StructType); ok {
						pkgStructDefs[ts.Name.Name] = struct {
							meta fileMeta
							st   *ast.StructType
						}{meta: m, st: st}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name != nil {
					pkgLocalFuncs[d.Name.Name] = true
				}
			}
		}
	}
	// Fixed-point propagate embedded harness types.
	for changed := true; changed; {
		changed = false
		for name, def := range pkgStructDefs {
			if pkgHarnessTypes[name] || def.st.Fields == nil {
				continue
			}
			for _, field := range def.st.Fields.List {
				if len(field.Names) == 0 && isTestkitHarnessTypeExpr(field.Type, def.meta.tkAliases, pkgHarnessTypes) {
					pkgHarnessTypes[name] = true
					changed = true
					break
				}
			}
		}
	}
	pkgHarnessFields := map[string]map[string]bool{}
	for name, def := range pkgStructDefs {
		if def.st.Fields == nil {
			continue
		}
		for _, field := range def.st.Fields.List {
			if !isTestkitHarnessTypeExpr(field.Type, def.meta.tkAliases, pkgHarnessTypes) {
				continue
			}
			if pkgHarnessFields[name] == nil {
				pkgHarnessFields[name] = map[string]bool{}
			}
			if len(field.Names) == 0 {
				if emb := embeddedTypeName(field.Type); emb != "" {
					pkgHarnessFields[name][emb] = true
				}
				continue
			}
			for _, id := range field.Names {
				pkgHarnessFields[name][id.Name] = true
			}
		}
	}

	pkgHarnessFuncs := map[string]bool{}
	pkgHarnessMethods := map[string]bool{}
	pkgHarnessVars := map[string]bool{}
	type fnNode struct {
		key  string
		meta fileMeta
		decl *ast.FuncDecl
	}
	nodes := map[string]fnNode{}
	methodsByName := map[string][]string{}
	var roots []string

	isTestkitNewCall := func(expr ast.Expr, m fileMeta, localShadows map[string]bool) bool {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok {
			return false
		}
		switch fn := ast.Unparen(call.Fun).(type) {
		case *ast.SelectorExpr:
			if id, ok := ast.Unparen(fn.X).(*ast.Ident); ok && m.tkAliases[id.Name] && !localShadows[id.Name] {
				return fn.Sel.Name == "New" || fn.Sel.Name == "NewWith"
			}
			if pkgHarnessMethods[fn.Sel.Name] {
				return true
			}
		case *ast.Ident:
			if m.tkAliases["."] && !localShadows[fn.Name] && !pkgLocalFuncs[fn.Name] && (fn.Name == "New" || fn.Name == "NewWith") {
				return true
			}
			if pkgHarnessFuncs[fn.Name] && !localShadows[fn.Name] {
				return true
			}
		}
		return false
	}

	for _, m := range metas {
		for _, decl := range m.file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil || d.Name.Name == "_" {
					continue
				}
				returnsHarness := false
				if d.Type != nil && d.Type.Results != nil {
					for _, field := range d.Type.Results.List {
						if isTestkitHarnessTypeExpr(field.Type, m.tkAliases, pkgHarnessTypes) {
							returnsHarness = true
							break
						}
					}
				}
				var key string
				if d.Recv == nil {
					key = "fn:" + d.Name.Name
					if returnsHarness {
						pkgHarnessFuncs[d.Name.Name] = true
					}
					if isGoTestEntryFunc(d, m.testingAliases) {
						roots = append(roots, key)
					}
				} else if len(d.Recv.List) > 0 {
					rn := embeddedTypeName(d.Recv.List[0].Type)
					key = "m:" + rn + "." + d.Name.Name
					methodsByName[d.Name.Name] = append(methodsByName[d.Name.Name], key)
					if returnsHarness {
						pkgHarnessMethods[d.Name.Name] = true
					}
				}
				if key != "" && d.Body != nil {
					nodes[key] = fnNode{key: key, meta: m, decl: d}
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if vs.Type != nil && isTestkitHarnessTypeExpr(vs.Type, m.tkAliases, pkgHarnessTypes) {
						for _, id := range vs.Names {
							pkgHarnessVars[id.Name] = true
						}
					}
				}
			}
		}
	}
	if len(roots) == 0 {
		return false, false
	}

	// Pass 2: for each function/method body, collect executed testkit idle/unmount calls and call-graph edges.
	// Deterministically propagate invoked func-param indices to a true fixed point across same-package helpers.
	nodeKeys := make([]string, 0, len(nodes))
	for k := range nodes {
		nodeKeys = append(nodeKeys, k)
	}
	slices.Sort(nodeKeys)

	helperInvokedParamIndices := map[string]map[int]bool{}
	for {
		changed := false
		for _, key := range nodeKeys {
			node := nodes[key]
			next := funcDeclInvokedFuncParamIndices(node.decl, node.meta.testingAliases, node.meta.tkAliases, helperInvokedParamIndices)
			if len(next) == 0 {
				continue
			}
			cur := helperInvokedParamIndices[key]
			if len(cur) != len(next) {
				helperInvokedParamIndices[key] = next
				changed = true
				continue
			}
			for idx := range next {
				if !cur[idx] {
					helperInvokedParamIndices[key] = next
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}

	nodeZero := map[string]bool{}
	nodeUnmount := map[string]bool{}
	edges := map[string]map[string]bool{}
	addEdge := func(src, dst string) {
		if src == dst || dst == "" {
			return
		}
		if _, exists := nodes[dst]; !exists {
			return
		}
		if edges[src] == nil {
			edges[src] = map[string]bool{}
		}
		edges[src][dst] = true
	}

	for key, node := range nodes {
		m := node.meta
		fn := node.decl
		localShadows := map[string]bool{}
		harnessVars := map[string]bool{}
		typedVars := map[string]string{}
		testingVars := map[string]bool{}
		localFuncLits := map[string]*ast.FuncLit{}
		localFuncAliases := map[string]string{}

		bindFieldList := func(list *ast.FieldList) {
			if list == nil {
				return
			}
			for _, field := range list.List {
				isH := isTestkitHarnessTypeExpr(field.Type, m.tkAliases, pkgHarnessTypes)
				isT := isTestingTTypeExpr(field.Type, m.testingAliases)
				stName := localStructTypeName(field.Type)
				for _, id := range field.Names {
					localShadows[id.Name] = true
					if isH {
						harnessVars[id.Name] = true
					}
					if isT {
						testingVars[id.Name] = true
					}
					if stName != "" {
						typedVars[id.Name] = stName
					}
				}
			}
		}
		bindFieldList(fn.Recv)
		if fn.Type != nil {
			bindFieldList(fn.Type.Params)
			bindFieldList(fn.Type.Results)
		}

		isHarnessExpr := func(expr ast.Expr) bool {
			for expr != nil {
				expr = ast.Unparen(expr)
				switch e := expr.(type) {
				case *ast.StarExpr:
					expr = e.X
					continue
				case *ast.UnaryExpr:
					if e.Op == token.AND {
						expr = e.X
						continue
					}
					return false
				case *ast.Ident:
					if harnessVars[e.Name] {
						return true
					}
					return !localShadows[e.Name] && pkgHarnessVars[e.Name]
				case *ast.CallExpr:
					return isTestkitNewCall(e, m, localShadows)
				case *ast.SelectorExpr:
					if id, ok := ast.Unparen(e.X).(*ast.Ident); ok {
						if stName := typedVars[id.Name]; stName != "" && pkgHarnessFields[stName][e.Sel.Name] {
							return true
						}
					}
					if e.Sel.Name == "Harness" {
						expr = e.X
						continue
					}
					return false
				case *ast.CompositeLit:
					return isTestkitHarnessTypeExpr(e.Type, m.tkAliases, pkgHarnessTypes)
				default:
					return false
				}
			}
			return false
		}

		bindLocalExpr := func(name string, rhs ast.Expr) {
			if name == "" || name == "_" || rhs == nil {
				return
			}
			u := ast.Unparen(rhs)
			if isHarnessExpr(u) {
				harnessVars[name] = true
			}
			if lit, ok := u.(*ast.FuncLit); ok {
				localFuncLits[name] = lit
			} else if ref, ok := u.(*ast.Ident); ok {
				if !localShadows[ref.Name] && pkgLocalFuncs[ref.Name] {
					localFuncAliases[name] = "fn:" + ref.Name
				} else if existing, ok := localFuncAliases[ref.Name]; ok {
					localFuncAliases[name] = existing
				} else if lit, ok := localFuncLits[ref.Name]; ok {
					localFuncLits[name] = lit
				}
			}
			if cl, ok := u.(*ast.CompositeLit); ok {
				if sn := localStructTypeName(cl.Type); sn != "" {
					typedVars[name] = sn
				}
			} else if un, ok := u.(*ast.UnaryExpr); ok && un.Op == token.AND {
				if cl, ok := ast.Unparen(un.X).(*ast.CompositeLit); ok {
					if sn := localStructTypeName(cl.Type); sn != "" {
						typedVars[name] = sn
					}
				}
			}
		}

		collectBlockBindings := func(block *ast.BlockStmt) {
			if block == nil {
				return
			}
			for pass := 0; pass < 2; pass++ {
				ast.Inspect(block, func(n ast.Node) bool {
					if _, isLit := n.(*ast.FuncLit); isLit {
						return false
					}
					switch s := n.(type) {
					case *ast.ValueSpec:
						isH := isTestkitHarnessTypeExpr(s.Type, m.tkAliases, pkgHarnessTypes)
						stName := localStructTypeName(s.Type)
						for i, id := range s.Names {
							if id.Name == "_" {
								continue
							}
							localShadows[id.Name] = true
							if isH {
								harnessVars[id.Name] = true
							}
							if stName != "" {
								typedVars[id.Name] = stName
							}
							if i < len(s.Values) {
								bindLocalExpr(id.Name, s.Values[i])
							}
						}
					case *ast.AssignStmt:
						for i, lhs := range s.Lhs {
							id, ok := ast.Unparen(lhs).(*ast.Ident)
							if !ok || id.Name == "_" {
								continue
							}
							if s.Tok == token.DEFINE {
								localShadows[id.Name] = true
							}
							if i < len(s.Rhs) {
								bindLocalExpr(id.Name, s.Rhs[i])
							}
						}
					}
					return true
				})
			}
		}

		markIdleKind := func(name string) {
			switch name {
			case "AssertZeroIdleRepaints":
				nodeZero[key] = true
			case "AssertCleanUnmount":
				nodeUnmount[key] = true
			case "AssertStandardIdleAndUnmount":
				nodeZero[key] = true
				nodeUnmount[key] = true
			}
		}

		receiverStructTypeName := func(expr ast.Expr) string {
			for expr != nil {
				expr = ast.Unparen(expr)
				switch e := expr.(type) {
				case *ast.StarExpr:
					expr = e.X
					continue
				case *ast.UnaryExpr:
					if e.Op == token.AND {
						expr = e.X
						continue
					}
					return ""
				case *ast.Ident:
					return typedVars[e.Name]
				case *ast.CompositeLit:
					return localStructTypeName(e.Type)
				default:
					return ""
				}
			}
			return ""
		}

		immediateCallbackArgIndices := func(call *ast.CallExpr) (allArgs bool, indices map[int]bool) {
			switch fun := ast.Unparen(call.Fun).(type) {
			case *ast.SelectorExpr:
				if id, ok := ast.Unparen(fun.X).(*ast.Ident); ok {
					if testingVars[id.Name] && (fun.Sel.Name == "Run" || fun.Sel.Name == "Cleanup") {
						return true, nil
					}
					if m.tkAliases[id.Name] && !localShadows[id.Name] {
						switch fun.Sel.Name {
						case "ForEachMode", "ForEachAppearance", "ForEachPreset", "WithModes", "AssertStandardIdleAndUnmount", "New", "NewWith":
							return true, nil
						}
					}
				}
				if stName := receiverStructTypeName(fun.X); stName != "" {
					target := "m:" + stName + "." + fun.Sel.Name
					if _, exists := nodes[target]; exists {
						return false, helperInvokedParamIndices[target]
					}
				}
				if isHarnessExpr(fun.X) && (fun.Sel.Name == "Run" || fun.Sel.Name == "Update") {
					return true, nil
				}
				if id, ok := ast.Unparen(fun.X).(*ast.Ident); !ok || !m.allImportNames[id.Name] || localShadows[id.Name] {
					merged := map[int]bool{}
					for _, target := range methodsByName[fun.Sel.Name] {
						for idx := range helperInvokedParamIndices[target] {
							merged[idx] = true
						}
					}
					if len(merged) > 0 {
						return false, merged
					}
				}
			case *ast.Ident:
				if m.tkAliases["."] && !localShadows[fun.Name] && !pkgLocalFuncs[fun.Name] {
					switch fun.Name {
					case "ForEachMode", "ForEachAppearance", "ForEachPreset", "WithModes", "AssertStandardIdleAndUnmount", "New", "NewWith":
						return true, nil
					}
				}
				if !localShadows[fun.Name] {
					if idxs := helperInvokedParamIndices["fn:"+fun.Name]; len(idxs) > 0 {
						return false, idxs
					}
				}
			}
			return false, nil
		}

		walkedLits := map[*ast.FuncLit]bool{}
		var walkExecuted func(block *ast.BlockStmt)
		walkExecutedLit := func(lit *ast.FuncLit) {
			if lit == nil || lit.Body == nil || walkedLits[lit] {
				return
			}
			walkedLits[lit] = true
			if lit.Type != nil {
				bindFieldList(lit.Type.Params)
				bindFieldList(lit.Type.Results)
			}
			walkExecuted(lit.Body)
		}
		traceCallbackArg := func(arg ast.Expr) {
			switch a := ast.Unparen(arg).(type) {
			case *ast.FuncLit:
				walkExecutedLit(a)
			case *ast.Ident:
				if lit := localFuncLits[a.Name]; lit != nil {
					walkExecutedLit(lit)
				} else if alias := localFuncAliases[a.Name]; alias != "" {
					addEdge(key, alias)
				} else if !localShadows[a.Name] && pkgLocalFuncs[a.Name] {
					addEdge(key, "fn:"+a.Name)
				}
			case *ast.SelectorExpr:
				if id, ok := ast.Unparen(a.X).(*ast.Ident); ok && m.allImportNames[id.Name] && !localShadows[id.Name] {
					return
				}
				if stName := receiverStructTypeName(a.X); stName != "" {
					target := "m:" + stName + "." + a.Sel.Name
					if _, exists := nodes[target]; exists {
						addEdge(key, target)
						return
					}
				}
				for _, target := range methodsByName[a.Sel.Name] {
					addEdge(key, target)
				}
			}
		}

		walkExecuted = func(block *ast.BlockStmt) {
			if block == nil {
				return
			}
			collectBlockBindings(block)
			ast.Inspect(block, func(n ast.Node) bool {
				// Never descend into unexecuted closures; only invoked FuncLits and
				// callbacks passed to immediately-executing runners are walked.
				if _, isLit := n.(*ast.FuncLit); isLit {
					return false
				}
				x, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fun := ast.Unparen(x.Fun).(type) {
				case *ast.FuncLit:
					walkExecutedLit(fun)
				case *ast.SelectorExpr:
					switch fun.Sel.Name {
					case "AssertZeroIdleRepaints", "AssertCleanUnmount", "AssertStandardIdleAndUnmount":
						if id, ok := ast.Unparen(fun.X).(*ast.Ident); ok && m.tkAliases[id.Name] && !localShadows[id.Name] {
							markIdleKind(fun.Sel.Name)
						} else if isHarnessExpr(fun.X) {
							markIdleKind(fun.Sel.Name)
						}
					}
					if id, ok := ast.Unparen(fun.X).(*ast.Ident); ok && m.allImportNames[id.Name] && !localShadows[id.Name] {
						// Imported package call: no same-package method edge.
					} else {
						matchedTyped := false
						if stName := receiverStructTypeName(fun.X); stName != "" {
							target := "m:" + stName + "." + fun.Sel.Name
							if _, exists := nodes[target]; exists {
								addEdge(key, target)
								matchedTyped = true
							}
						}
						if !matchedTyped {
							for _, target := range methodsByName[fun.Sel.Name] {
								addEdge(key, target)
							}
						}
					}
				case *ast.Ident:
					switch fun.Name {
					case "AssertZeroIdleRepaints", "AssertCleanUnmount", "AssertStandardIdleAndUnmount":
						if m.tkAliases["."] && !localShadows[fun.Name] && !pkgLocalFuncs[fun.Name] {
							markIdleKind(fun.Name)
						}
					}
					if lit := localFuncLits[fun.Name]; lit != nil {
						walkExecutedLit(lit)
					} else if alias := localFuncAliases[fun.Name]; alias != "" {
						addEdge(key, alias)
					} else if !localShadows[fun.Name] && pkgLocalFuncs[fun.Name] {
						addEdge(key, "fn:"+fun.Name)
					}
				}
				if allArgs, indices := immediateCallbackArgIndices(x); allArgs {
					for _, arg := range x.Args {
						traceCallbackArg(arg)
					}
				} else if len(indices) > 0 {
					for idx := range indices {
						if idx >= 0 && idx < len(x.Args) {
							traceCallbackArg(x.Args[idx])
						}
					}
				}
				return true
			})
		}

		walkExecuted(fn.Body)
	}

	// Pass 3: BFS from all Test*(t *testing.T) roots.
	visited := map[string]bool{}
	queue := make([]string, 0, len(roots))
	for _, r := range roots {
		if !visited[r] {
			visited[r] = true
			queue = append(queue, r)
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if nodeZero[cur] {
			hasZeroIdle = true
		}
		if nodeUnmount[cur] {
			hasCleanUnmount = true
		}
		if hasZeroIdle && hasCleanUnmount {
			return true, true
		}
		for dst := range edges[cur] {
			if !visited[dst] {
				visited[dst] = true
				queue = append(queue, dst)
			}
		}
	}
	return hasZeroIdle, hasCleanUnmount
}

func mirroredTestDirForPublicPackage(pkg string) string {
	if rest, ok := strings.CutPrefix(pkg, "ui/"); ok {
		return "tests/" + rest
	}
	if rest, ok := strings.CutPrefix(pkg, "x/"); ok {
		return "tests/x/" + rest
	}
	return ""
}

func evaluateRenderPackageIdleUnmount(
	publicPkgs []string,
	exempt map[string]string,
	testFilesByDir map[string][]*ast.File,
) (counts map[string]int, details map[string][]string, stale []string) {
	counts = map[string]int{}
	details = map[string][]string{}
	present := make(map[string]bool, len(publicPkgs))
	for _, pkg := range publicPkgs {
		present[pkg] = true
		if reason, ok := exempt[pkg]; ok {
			if reason == "" {
				stale = append(stale, pkg+": exempt entry needs a non-empty reason")
			}
			continue
		}
		testDir := mirroredTestDirForPublicPackage(pkg)
		hasZeroIdle, hasCleanUnmount := testPackageIdleUnmountCoverage(testFilesByDir[testDir])
		if !hasZeroIdle {
			counts[pkg]++
			details[pkg] = append(details[pkg], "missing reachable testkit.AssertZeroIdleRepaints in "+testDir)
		}
		if !hasCleanUnmount {
			counts[pkg]++
			details[pkg] = append(details[pkg], "missing reachable testkit.AssertCleanUnmount in "+testDir)
		}
	}
	for pkg := range exempt {
		if !present[pkg] {
			stale = append(stale, "stale nonRenderingIdleUnmountExempt entry: "+pkg)
		}
	}
	slices.Sort(stale)
	return counts, details, stale
}

// TestTestQualityGates enforces test-suite quality ratchets using a single
// shared parse pass over tests/ and internal/ *_test.go files:
//   - test_cloned_testkit_helper: reuse tests/internal/testkit instead of cloning helpers.
//   - test_wall_clock_polling: forbid time.Sleep, time.Since, and wall-clock polling loops.
//   - test_literal_click_point: derive ClickAt coordinates from layout/access bounds rather than literal numbers.
//   - render_package_idle_unmount_contract: require zero-idle-repaints and clean-unmount assertions for every rendering public package.
func TestTestQualityGates(t *testing.T) {
	root := repoRoot(t)
	syntax, err := loadRepoTestSyntax()
	if err != nil {
		t.Fatal(err)
	}

	clonedCounts, clonedDetails := map[string]int{}, map[string][]string{}
	wallCounts, wallDetails := map[string]int{}, map[string][]string{}
	clickCounts, clickDetails := map[string]int{}, map[string][]string{}
	byDir := map[string][]*ast.File{}
	parsedPathSet := map[string]bool{}

	for _, tf := range syntax.files {
		if tf.hasIdleCall {
			byDir[tf.pkg] = append(byDir[tf.pkg], tf.file)
			parsedPathSet[filepath.Join(root, filepath.FromSlash(tf.rel))] = true
		}
		if tf.hasCloned {
			for _, d := range scanClonedTestkitHelpers(syntax.fset, tf.rel, tf.file) {
				clonedCounts[tf.pkg]++
				clonedDetails[tf.pkg] = append(clonedDetails[tf.pkg], d)
			}
		}
		if tf.hasWallClock {
			for _, d := range scanWallClockPolling(syntax.fset, tf.rel, tf.file) {
				wallCounts[tf.pkg]++
				wallDetails[tf.pkg] = append(wallDetails[tf.pkg], d)
			}
		}
		if tf.hasClickAt {
			for _, d := range scanLiteralClickPoints(syntax.fset, tf.rel, tf.file) {
				clickCounts[tf.pkg]++
				clickDetails[tf.pkg] = append(clickDetails[tf.pkg], d)
			}
		}
	}

	// Lazily parse remaining sibling *_test.go files only for directories whose
	// idle/unmount assertions live in helpers not yet reached by already-parsed files.
	for dir, files := range byDir {
		z, u := testPackageIdleUnmountCoverage(files)
		if z && u {
			continue
		}
		for _, full := range syntax.dirAllPath[dir] {
			if parsedPathSet[full] {
				continue
			}
			f, err := parser.ParseFile(syntax.fset, full, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Errorf("parse %s: %v", full, err)
				continue
			}
			byDir[dir] = append(byDir[dir], f)
			parsedPathSet[full] = true
		}
	}

	publicPkgs, err := discoverPublicPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	idleCounts, idleDetails, stale := evaluateRenderPackageIdleUnmount(publicPkgs, nonRenderingIdleUnmountExempt, byDir)
	for _, msg := range stale {
		t.Error(msg)
	}

	t.Run(ruleTestClonedTestkitHelper, func(t *testing.T) {
		checkCountRatchet(t, ruleTestClonedTestkitHelper, clonedCounts, clonedDetails)
	})
	t.Run(ruleTestWallClockPolling, func(t *testing.T) {
		checkCountRatchet(t, ruleTestWallClockPolling, wallCounts, wallDetails)
	})
	t.Run(ruleTestLiteralClickPoint, func(t *testing.T) {
		checkCountRatchet(t, ruleTestLiteralClickPoint, clickCounts, clickDetails)
	})
	t.Run(ruleRenderPackageIdleUnmountContract, func(t *testing.T) {
		checkCountRatchet(t, ruleRenderPackageIdleUnmountContract, idleCounts, idleDetails)
	})
}
