package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"
	"testing"
)

const (
	milaI18nImportPath    = modulePath + "/internal/uishared/i18n"
	milaSessionImportPath = modulePath + "/x/session"
	milaMountImportPath   = modulePath + "/internal/uishared/mount"
	milaReadersImportPath = modulePath + "/internal/uishared/readers"
	milaGalleryImportPath = modulePath + "/internal/gallery"
)

// TestGalleryNoBodyLocaleReads guards against reading the active UI locale
// inside gallery component bodies, which marks the MyGo window for full-view
// destruction on locale switches and drops mounted editor focus and undo state.
func TestGalleryNoBodyLocaleReads(t *testing.T) {
	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]productionFile{}
	for rel, f := range productionFiles(t) {
		if !strings.HasPrefix(rel, "internal/gallery/") {
			continue
		}
		base := path.Base(rel)
		if strings.HasPrefix(base, "examples_gen") {
			continue
		}
		if f.info != nil {
			files[rel] = f
		}
	}
	if len(files) == 0 {
		t.Fatal("no internal/gallery production files loaded")
	}
	for _, violation := range scanGalleryBodyLocaleReads(sources.fset, files) {
		t.Error(violation)
	}
}

func TestGalleryBodyLocaleGateFixtures(t *testing.T) {
	t.Run("direct_body_read_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func renderBad() {
	c := ui.Current()
	ui.Text(c.Locale())
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) == 0 {
			t.Fatal("expected body locale read to be rejected")
		}
	})

	t.Run("children_and_dynamic_on_body_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func renderBad(sig *ui.Signal[int]) {
	c := ui.Current()
	ui.Column().Children(func() {
		ui.DynamicOn(sig.Get, func(_ int) {
			_ = c.Locale()
		})
	})
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) == 0 {
			t.Fatal("expected locale read inside DynamicOn body to be rejected")
		}
	})

	t.Run("helper_called_in_body_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func currentLang() string {
	return ui.Current().Locale()
}
func renderBad() {
	ui.Text(currentLang())
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) == 0 {
			t.Fatal("expected transitive helper locale read in body to be rejected")
		}
	})

	t.Run("local_closure_helper_called_in_body_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func renderBad() {
	c := ui.Current()
	text := func(k string) string { return c.Locale() + ":" + k }
	ui.Text(text("title"))
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) == 0 {
			t.Fatal("expected local closure helper invoked in body to be rejected")
		}
	})

	t.Run("indirect_i18n_and_session_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/x/session"
)
func renderBad() {
	ui.Text(i18n.Text("codeBlockCopy", nil))
	ui.Text(session.StatusText(session.Running))
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) < 2 {
			t.Fatalf("expected 2 indirect body locale reads, got %d: %v", len(got), got)
		}
	})

	t.Run("reactive_getters_watch_dynamic_on_key_and_events_allowed", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/x/session"
)
func currentLang() string {
	return ui.Current().Locale()
}
func renderGood() {
	c := ui.Current()
	text := func(k string) string { return c.Locale() + ":" + k }
	ui.Text(func() string { return text("title") })
	ui.Text(func() string { return currentLang() })
	ui.Text(func() string { return i18n.Text("codeBlockCopy", nil) })
	ui.Text(func() string { return session.StatusText(session.Running) })
	ui.Watch(c.Locale, func(next, _ string) { _ = c.Locale(); _ = next })
	ui.Dynamic(func() { ui.Text(c.Locale()) })
	ui.DynamicOn(c.Locale, func(locale string) { ui.Text(locale) })
	ui.Button("ok").OnClick(func() { _ = c.Locale() })
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) > 0 {
			t.Fatalf("expected reactive/callback reads to be allowed, got: %v", got)
		}
	})

	t.Run("named_closure_passed_to_body_arg_rejected", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func renderBad(sig *ui.Signal[int], show *ui.Signal[bool]) {
	c := ui.Current()
	childBody := func() {
		ui.Text(c.Locale())
	}
	dynBody := func(_ int) {
		_ = c.Locale()
	}
	showBody := func() {
		_ = c.Locale()
	}
	ui.Column().Children(childBody)
	ui.DynamicOn(sig.Get, dynBody)
	ui.Show(show.Get, showBody)
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) < 3 {
			t.Fatalf("expected 3 body locale reads through named closures, got %d: %v", len(got), got)
		}
	})

	t.Run("named_closure_passed_to_safe_callback_allowed", func(t *testing.T) {
		files := galleryLocaleFixture(t, `
import "github.com/egoist/mygo/ui"
func renderGood() {
	c := ui.Current()
	dynRead := func() {
		ui.Text(c.Locale())
	}
	labelRead := func() string {
		return c.Locale()
	}
	clickHandler := func() {
		_ = c.Locale()
	}
	ui.Dynamic(dynRead)
	ui.Text(labelRead)
	ui.Button("ok").OnClick(clickHandler)
}
`)
		got := scanGalleryBodyLocaleReads(fixtureFileSet(files), files)
		if len(got) > 0 {
			t.Fatalf("expected named closures passed to safe callbacks to be allowed, got: %v", got)
		}
	})
}

func galleryLocaleFixture(t *testing.T, src string) map[string]productionFile {
	t.Helper()
	loaded := packageFixture(t, src)
	return map[string]productionFile{"internal/gallery/fixture.go": loaded[0]}
}

func fixtureFileSet(files map[string]productionFile) *token.FileSet {
	// packageFixture parses without exposing its FileSet; line numbers fall back
	// to offsets when fset is nil.
	return nil
}

type galleryLocaleSite struct {
	rel  string
	pos  token.Pos
	desc string
}

type galleryFuncInfo struct {
	rel         string
	file        productionFile
	decl        *ast.FuncDecl
	obj         *types.Func
	isUI        bool
	directReads []galleryLocaleSite
	bodyCalls   []galleryBodyCall
}

type galleryBodyCall struct {
	callee *types.Func
	pos    token.Pos
}

func scanGalleryBodyLocaleReads(fset *token.FileSet, files map[string]productionFile) []string {
	funcs := map[*types.Func]*galleryFuncInfo{}
	var ordered []*galleryFuncInfo

	rels := make([]string, 0, len(files))
	for rel := range files {
		rels = append(rels, rel)
	}
	slices.Sort(rels)

	for _, rel := range rels {
		f := files[rel]
		for _, decl := range f.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			obj, _ := f.info.Defs[fn.Name].(*types.Func)
			if obj == nil {
				continue
			}
			fi := &galleryFuncInfo{rel: rel, file: f, decl: fn, obj: obj}
			funcs[obj] = fi
			ordered = append(ordered, fi)
		}
	}

	safePkgParams := collectSafePkgHelperParams(ordered)
	for _, fi := range ordered {
		analyzeGalleryFunc(fi, funcs, safePkgParams)
	}

	// Propagate UI-body status downward along body calls? Actually we propagate
	// locale-read taint UPWARD along body calls: if callee reads locale in its
	// own top-level body, then any caller invoking callee in a body also reads
	// locale in a body.
	readsLocale := map[*types.Func]galleryLocaleSite{}
	for _, fi := range ordered {
		if len(fi.directReads) > 0 {
			readsLocale[fi.obj] = fi.directReads[0]
		}
	}
	for changed := true; changed; {
		changed = false
		for _, fi := range ordered {
			if _, ok := readsLocale[fi.obj]; ok {
				continue
			}
			for _, bc := range fi.bodyCalls {
				if site, ok := readsLocale[bc.callee]; ok {
					readsLocale[fi.obj] = galleryLocaleSite{
						rel:  fi.rel,
						pos:  bc.pos,
						desc: fmt.Sprintf("calls %s (%s)", bc.callee.Name(), site.desc),
					}
					changed = true
					break
				}
			}
		}
	}

	// A function is flagged when it is itself a UI-constructing function (or
	// returns documentDetail / CatalogEntry) and directly or transitively reads
	// locale in its body. Pure helper functions (like currentLocale or
	// messageNavText) that are ONLY ever called from reactive getters/callbacks
	// are permitted.
	var violations []string
	for _, fi := range ordered {
		if !fi.isUI {
			continue
		}
		for _, site := range fi.directReads {
			violations = append(violations, fmt.Sprintf("%s: locale read in component body (%s)", formatLocalePos(fset, site.rel, site.pos), site.desc))
		}
		for _, bc := range fi.bodyCalls {
			if site, ok := readsLocale[bc.callee]; ok {
				violations = append(violations, fmt.Sprintf("%s: component body calls %s which reads locale (%s)", formatLocalePos(fset, fi.rel, bc.pos), bc.callee.Name(), site.desc))
			}
		}
	}
	return violations
}

func formatLocalePos(fset *token.FileSet, rel string, pos token.Pos) string {
	if fset != nil && pos.IsValid() {
		p := fset.Position(pos)
		if p.Line > 0 {
			return fmt.Sprintf("%s:%d", rel, p.Line)
		}
	}
	return fmt.Sprintf("%s@%d", rel, pos)
}

func analyzeGalleryFunc(fi *galleryFuncInfo, pkgFuncs map[*types.Func]*galleryFuncInfo, safePkgParams map[types.Object]map[int]bool) {
	f := fi.file
	if funcDeclReturnsUIOrGalleryDetail(f, fi.decl) {
		fi.isUI = true
	}

	// Collect local closure variables (`name := func(...) { ... }`) and simple
	// aliases (`alias := name`) so we can tell whether a closure reading locale
	// is invoked or forwarded into a component-body parameter vs only passed as
	// a reactive getter or event callback.
	localClosures := map[types.Object]*ast.FuncLit{}
	localClosureLits := map[types.Object][]*ast.FuncLit{}
	localAliases := map[types.Object]types.Object{}
	ast.Inspect(fi.decl.Body, func(n ast.Node) bool {
		gatePairsAt(n, func(lhs, rhs ast.Expr) {
			obj := exprObject(lhs, f.info)
			if obj == nil {
				return
			}
			rhs = ast.Unparen(rhs)
			if fl, ok := rhs.(*ast.FuncLit); ok {
				localClosures[obj] = fl
				localClosureLits[obj] = append(localClosureLits[obj], fl)
				return
			}
			if rhsObj := exprObject(rhs, f.info); rhsObj != nil && rhsObj != obj {
				localAliases[obj] = rhsObj
			}
		})
		return true
	})

	resolveLocalClosures := func(obj types.Object) (types.Object, []*ast.FuncLit) {
		seen := map[types.Object]bool{}
		for obj != nil && !seen[obj] {
			seen[obj] = true
			if lits := localClosureLits[obj]; len(lits) > 0 {
				return obj, lits
			}
			obj = localAliases[obj]
		}
		return nil, nil
	}

	// Determine which local closures directly perform a locale read in their body
	// (ignoring nested safe reactive/callback closures inside them).
	localReadsLocale := map[types.Object]string{}
	for obj, lits := range localClosureLits {
		for _, fl := range lits {
			if desc := firstDirectBodyLocaleRead(f, fl.Body); desc != "" {
				localReadsLocale[obj] = desc
				break
			}
		}
	}
	// Propagate local helper -> local helper calls.
	for changed := true; changed; {
		changed = false
		for obj, lits := range localClosureLits {
			if _, ok := localReadsLocale[obj]; ok {
				continue
			}
			for _, fl := range lits {
				if desc := firstLocalHelperBodyCall(f, fl.Body, localReadsLocale); desc != "" {
					localReadsLocale[obj] = desc
					changed = true
					break
				}
			}
		}
	}

	// Collect void-callback parameters of local helpers whose parameter is ONLY
	// forwarded into safe event/callback positions (e.g. `neutral(..., click)`
	// forwarding `click` to `.OnClick(click)`), seeded with package-level safe params.
	safeHelperParams := collectSafeLocalHelperParams(f, localClosures, safePkgParams)

	scannedBodyLits := map[*ast.FuncLit]bool{}

	var walk func(node ast.Node, inBody bool)
	scanBodyLit := func(fl *ast.FuncLit) {
		if fl == nil || scannedBodyLits[fl] {
			return
		}
		scannedBodyLits[fl] = true
		walk(fl.Body, true)
	}
	walk = func(node ast.Node, inBody bool) {
		if node == nil {
			return
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			switch x := n.(type) {
			case *ast.CallExpr:
				if isGalleryUIConstructionCall(f, x) {
					fi.isUI = true
				}
				if inBody {
					if desc := directLocaleReadDesc(f, x); desc != "" {
						fi.directReads = append(fi.directReads, galleryLocaleSite{rel: fi.rel, pos: x.Pos(), desc: desc})
					} else if callee, ok := calledObject(x.Fun, f.info).(*types.Func); ok && pkgFuncs[callee] != nil {
						fi.bodyCalls = append(fi.bodyCalls, galleryBodyCall{callee: callee, pos: x.Pos()})
					} else if localObj := exprObject(x.Fun, f.info); localObj != nil {
						rootObj, lits := resolveLocalClosures(localObj)
						if desc, ok := localReadsLocale[rootObj]; ok {
							fi.directReads = append(fi.directReads, galleryLocaleSite{
								rel:  fi.rel,
								pos:  x.Pos(),
								desc: fmt.Sprintf("calls local %s (%s)", localObj.Name(), desc),
							})
						} else {
							for _, fl := range lits {
								scanBodyLit(fl)
							}
						}
					}
				}
				// Walk callee expression (for chained calls like ui.Column().Children(...)).
				walk(x.Fun, inBody)
				// Walk arguments with per-argument context classification.
				for i, arg := range x.Args {
					if fl, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
						argBody := inBody && callArgFuncLitIsBody(f, x, i, fl, safeHelperParams)
						walk(fl.Body, argBody)
						continue
					}
					if inBody {
						if _, lits := resolveLocalClosures(exprObject(arg, f.info)); len(lits) > 0 {
							for _, fl := range lits {
								if callArgFuncLitIsBody(f, x, i, fl, safeHelperParams) {
									scanBodyLit(fl)
								}
							}
						}
					}
					walk(arg, inBody)
				}
				return false

			case *ast.KeyValueExpr:
				walk(x.Key, inBody)
				if fl, ok := ast.Unparen(x.Value).(*ast.FuncLit); ok {
					valBody := inBody && fieldFuncLitIsBody(f, x, fl)
					walk(fl.Body, valBody)
					return false
				}
				if inBody {
					if _, lits := resolveLocalClosures(exprObject(x.Value, f.info)); len(lits) > 0 {
						for _, fl := range lits {
							if fieldFuncLitIsBody(f, x, fl) {
								scanBodyLit(fl)
							}
						}
					}
				}
				walk(x.Value, inBody)
				return false

			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i := range x.Lhs {
						walk(x.Lhs[i], inBody)
						if fl, ok := ast.Unparen(x.Rhs[i]).(*ast.FuncLit); ok {
							// An assigned closure is only evaluated when invoked or
							// forwarded into a body position; struct-field assignments
							// like `x.LinkMenu = func(...)` are checked via field name.
							assignBody := false
							if sel, ok := ast.Unparen(x.Lhs[i]).(*ast.SelectorExpr); ok {
								assignBody = inBody && structFieldNameIsBody(f, sel.Sel.Name, fl)
							}
							walk(fl.Body, assignBody)
							continue
						}
						if inBody {
							if sel, ok := ast.Unparen(x.Lhs[i]).(*ast.SelectorExpr); ok {
								if _, lits := resolveLocalClosures(exprObject(x.Rhs[i], f.info)); len(lits) > 0 {
									for _, fl := range lits {
										if structFieldNameIsBody(f, sel.Sel.Name, fl) {
											scanBodyLit(fl)
										}
									}
								}
							}
						}
						walk(x.Rhs[i], inBody)
					}
					return false
				}

			case *ast.FuncLit:
				// Any remaining FuncLit (e.g. returned closure or slice element)
				// is not immediately executed as a component body unless it returns
				// ui.Element or documentDetail.
				litBody := inBody && funcLitReturnsUIOrGalleryDetail(f, x)
				walk(x.Body, litBody)
				return false
			}
			return true
		})
	}
	walk(fi.decl.Body, true)
}

func firstDirectBodyLocaleRead(f productionFile, body *ast.BlockStmt) string {
	var found string
	var walk func(ast.Node)
	walk = func(node ast.Node) {
		if node == nil || found != "" {
			return
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if n == nil || found != "" {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if desc := directLocaleReadDesc(f, x); desc != "" {
					found = desc
					return false
				}
			}
			return true
		})
	}
	walk(body)
	return found
}

func firstLocalHelperBodyCall(f productionFile, body *ast.BlockStmt, localReads map[types.Object]string) string {
	var found string
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil || found != "" {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if obj := exprObject(x.Fun, f.info); obj != nil {
				if desc, ok := localReads[obj]; ok {
					found = fmt.Sprintf("calls local %s (%s)", obj.Name(), desc)
					return false
				}
			}
		}
		return true
	})
	return found
}

func collectSafePkgHelperParams(ordered []*galleryFuncInfo) map[types.Object]map[int]bool {
	out := map[types.Object]map[int]bool{}
	type entry struct {
		fi       *galleryFuncInfo
		paramIdx map[types.Object]int
	}
	var candidates []entry
	for _, fi := range ordered {
		if fi.decl.Type.Params == nil || fi.decl.Body == nil {
			continue
		}
		paramIdx := funcParamObjects(fi.file, fi.decl.Type.Params)
		if len(paramIdx) > 0 {
			candidates = append(candidates, entry{fi: fi, paramIdx: paramIdx})
		}
	}
	for changed := true; changed; {
		changed = false
		for _, c := range candidates {
			if markSafeCallbackParams(c.fi.file, c.fi.obj, c.paramIdx, c.fi.decl.Body, out) {
				changed = true
			}
		}
	}
	return out
}

func collectSafeLocalHelperParams(f productionFile, localClosures map[types.Object]*ast.FuncLit, seed map[types.Object]map[int]bool) map[types.Object]map[int]bool {
	out := map[types.Object]map[int]bool{}
	for k, v := range seed {
		out[k] = v
	}
	// Run a small fixpoint so multi-hop local callback wrappers
	// (e.g. `neutral` forwarding `fn` to `button` which forwards to `.OnClick`)
	// are recognized without hardcoding wrapper names.
	for changed := true; changed; {
		changed = false
		for fnObj, fl := range localClosures {
			if fl.Type.Params == nil {
				continue
			}
			paramIdx := funcParamObjects(f, fl.Type.Params)
			if len(paramIdx) == 0 {
				continue
			}
			if markSafeCallbackParams(f, fnObj, paramIdx, fl.Body, out) {
				changed = true
			}
		}
	}
	return out
}

func funcParamObjects(f productionFile, params *ast.FieldList) map[types.Object]int {
	paramIdx := map[types.Object]int{}
	idx := 0
	for _, field := range params.List {
		if len(field.Names) == 0 {
			idx++
			continue
		}
		for _, name := range field.Names {
			if obj := f.info.Defs[name]; obj != nil {
				if _, isSig := obj.Type().Underlying().(*types.Signature); isSig {
					paramIdx[obj] = idx
				}
			}
			idx++
		}
	}
	return paramIdx
}

func markSafeCallbackParams(f productionFile, fnObj types.Object, paramIdx map[types.Object]int, body *ast.BlockStmt, out map[types.Object]map[int]bool) bool {
	unsafeUse := map[types.Object]bool{}
	used := map[types.Object]bool{}
	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		obj := f.info.Uses[id]
		if _, tracked := paramIdx[obj]; !tracked {
			return true
		}
		used[obj] = true
		if !paramUseIsInSafeCallback(f, id, stack, out) {
			unsafeUse[obj] = true
		}
		return true
	})
	changed := false
	for obj, i := range paramIdx {
		if used[obj] && !unsafeUse[obj] && !out[fnObj][i] {
			if out[fnObj] == nil {
				out[fnObj] = map[int]bool{}
			}
			out[fnObj][i] = true
			changed = true
		}
	}
	return changed
}

func paramUseIsInSafeCallback(f productionFile, id *ast.Ident, stack []ast.Node, safeHelperParams map[types.Object]map[int]bool) bool {
	// Nil checks (p == nil / p != nil) do not invoke p.
	if len(stack) > 0 {
		if bin, ok := stack[len(stack)-1].(*ast.BinaryExpr); ok && (bin.Op == token.EQL || bin.Op == token.NEQ) {
			other := bin.Y
			if ast.Unparen(bin.Y) == id {
				other = bin.X
			}
			if otherID, ok := ast.Unparen(other).(*ast.Ident); ok && otherID.Name == "nil" {
				return true
			}
		}
	}
	// Check if id is either inside a safe FuncLit or directly passed as an
	// argument to a safe event/callback call or assigned to a safe field.
	for i := len(stack) - 1; i >= 0; i-- {
		switch parent := stack[i].(type) {
		case *ast.CallExpr:
			if i == len(stack)-1 {
				// Direct argument to call?
				for argIdx, arg := range parent.Args {
					if ast.Unparen(arg) == id {
						if callArgNameIsSafeCallback(f, parent, argIdx) {
							return true
						}
						if fnObj := calledObject(parent.Fun, f.info); fnObj != nil && safeHelperParams[fnObj][argIdx] {
							return true
						}
						if fnObj := exprObject(parent.Fun, f.info); fnObj != nil && safeHelperParams[fnObj][argIdx] {
							return true
						}
						return false
					}
				}
			}
		case *ast.KeyValueExpr:
			if i == len(stack)-1 && ast.Unparen(parent.Value) == id {
				if key, ok := parent.Key.(*ast.Ident); ok {
					return fieldNameIsSafeCallback(key.Name)
				}
			}
		case *ast.FuncLit:
			// Check whether this enclosing FuncLit is itself a safe callback.
			if i > 0 {
				switch gp := stack[i-1].(type) {
				case *ast.CallExpr:
					for argIdx, arg := range gp.Args {
						if ast.Unparen(arg) == parent && !callArgFuncLitIsBody(f, gp, argIdx, parent, safeHelperParams) {
							return true
						}
					}
				case *ast.KeyValueExpr:
					if ast.Unparen(gp.Value) == parent && !fieldFuncLitIsBody(f, gp, parent) {
						return true
					}
				}
			}
		}
	}
	return false
}

func directLocaleReadDesc(f productionFile, call *ast.CallExpr) string {
	fun := ast.Unparen(call.Fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if sel.Sel.Name == "Locale" && sdkMethod(f, sel, "Context") {
			return "(*ui.Context).Locale()"
		}
	}
	switch gateMember(f, fun, milaI18nImportPath) {
	case "Text", "TextIn", "SessionStatusTextIn", "Locale":
		return "i18n." + gateMember(f, fun, milaI18nImportPath) + "()"
	}
	if gateMember(f, fun, milaSessionImportPath) == "StatusText" {
		return "session.StatusText()"
	}
	if obj := calledObject(fun, f.info); obj != nil && obj.Name() == "currentLocale" {
		if obj.Pkg() != nil && obj.Pkg().Path() == milaGalleryImportPath {
			return "(*State).currentLocale()"
		}
	}
	return ""
}

func isGalleryUIConstructionCall(f productionFile, call *ast.CallExpr) bool {
	if returnsUIElement(f, call) {
		return true
	}
	obj := calledObject(call.Fun, f.info)
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	pkg := obj.Pkg().Path()
	if pkg == mygoUIImportPath {
		switch obj.Name() {
		case "Show", "For", "Dynamic", "DynamicOn", "Themed", "Text", "Box", "Row", "Column", "Stack", "Button", "ButtonBase", "ScrollView", "Icon", "Canvas", "RadioGroup", "RadioBase", "Select", "Spacer":
			return true
		}
	}
	if pkg == milaMountImportPath && strings.HasPrefix(obj.Name(), "Keyed") {
		return true
	}
	// Only package-level widget constructors (no receiver) indicate UI building;
	// methods on state/model structs (e.g. Tree.Apply, Model.ReceiveChildren)
	// can run in timers or event callbacks outside component bodies.
	fn, isFunc := obj.(*types.Func)
	if !isFunc || fn.Signature().Recv() != nil {
		return false
	}
	if strings.HasPrefix(pkg, milaUIPrefix) && pkg != milaPropImportPath && pkg != milaThemeImportPath && pkg != milaUIPrefix+"icons" && pkg != milaUIPrefix+"motion" {
		return true
	}
	if strings.HasPrefix(pkg, milaXPrefix) && pkg != milaSessionImportPath {
		return true
	}
	return false
}

func funcDeclReturnsUIOrGalleryDetail(f productionFile, decl *ast.FuncDecl) bool {
	if funcDeclReturnsUIElement(f, decl) {
		return true
	}
	if decl == nil || f.info == nil {
		return false
	}
	fn, ok := f.info.Defs[decl.Name].(*types.Func)
	if !ok {
		return false
	}
	return sigReturnsGalleryUI(fn.Signature())
}

func funcLitReturnsUIOrGalleryDetail(f productionFile, fl *ast.FuncLit) bool {
	if fl == nil || f.info == nil {
		return false
	}
	sig, ok := f.info.TypeOf(fl).(*types.Signature)
	if !ok {
		return false
	}
	return sigReturnsGalleryUI(sig)
}

func sigReturnsGalleryUI(sig *types.Signature) bool {
	if sig == nil {
		return false
	}
	for i := range sig.Results().Len() {
		t := sig.Results().At(i).Type()
		if sdkType(t, "Element") {
			return true
		}
		if named, ok := types.Unalias(t).(*types.Named); ok {
			if named.Obj().Name() == "documentDetail" {
				return true
			}
		}
	}
	return false
}

func callArgFuncLitIsBody(f productionFile, call *ast.CallExpr, argIdx int, fl *ast.FuncLit, safeHelperParams map[types.Object]map[int]bool) bool {
	// Value-returning closures (that do not return ui.Element/documentDetail)
	// are reactive getters or value event handlers, never component bodies.
	if fl.Type.Results != nil && len(fl.Type.Results.List) > 0 {
		return funcLitReturnsUIOrGalleryDetail(f, fl)
	}
	// Check known safe SDK / gallery callback functions first.
	if callArgNameIsSafeCallback(f, call, argIdx) {
		return false
	}
	// Check local & package helper callbacks whose parameter only flows to safe callbacks.
	if safeHelperParams != nil {
		if fnObj := calledObject(call.Fun, f.info); fnObj != nil {
			if safeHelperParams[fnObj][argIdx] {
				return false
			}
		}
		if fnObj := exprObject(call.Fun, f.info); fnObj != nil {
			if safeHelperParams[fnObj][argIdx] {
				return false
			}
		}
	}
	// Known body-building calls.
	switch gateMember(f, unwrapIndexExpr(call.Fun), mygoUIImportPath) {
	case "Dynamic":
		return false // ui.Dynamic runs tracked (InBody == false)
	case "DynamicOn":
		return argIdx == 1
	case "For":
		return argIdx == 2
	case "Show":
		return argIdx >= 1
	}
	if strings.HasPrefix(gateMember(f, unwrapIndexExpr(call.Fun), milaMountImportPath), "Keyed") {
		return argIdx == 1
	}
	return true
}

func callArgNameIsSafeCallback(f productionFile, call *ast.CallExpr, argIdx int) bool {
	fun := ast.Unparen(call.Fun)
	switch gateMember(f, unwrapIndexExpr(fun), mygoUIImportPath) {
	case "Dynamic", "Watch", "WatchFunc", "Effect", "NewMemo", "NewMemoEqual", "OnCleanup":
		return true
	}
	if strings.HasPrefix(gateMember(f, unwrapIndexExpr(fun), milaReadersImportPath), "Watch") {
		return true
	}
	if gateMember(f, unwrapIndexExpr(fun), milaMountImportPath) == "BindGuardedClick" {
		return true
	}
	name := ""
	switch x := fun.(type) {
	case *ast.Ident:
		name = x.Name
	case *ast.SelectorExpr:
		name = x.Sel.Name
	}
	if eventField(name) {
		return true
	}
	switch name {
	case "After", "AfterFrame", "Post", "WriteClipboardThen", "Draw", "DrawOver", "Measure",
		"memoVersion", "toolReceipt", "watchReadingDeadline", "treeDemoDeadline",
		"bindCompaction", "settingsAction", "composerAction", "projectRowClick", "drive":
		return true
	}
	return false
}

func fieldFuncLitIsBody(f productionFile, kv *ast.KeyValueExpr, fl *ast.FuncLit) bool {
	if fl.Type.Results != nil && len(fl.Type.Results.List) > 0 {
		return funcLitReturnsUIOrGalleryDetail(f, fl)
	}
	id, ok := kv.Key.(*ast.Ident)
	if !ok {
		return true
	}
	return structFieldNameIsBody(f, id.Name, fl)
}

func structFieldNameIsBody(f productionFile, name string, fl *ast.FuncLit) bool {
	if fl.Type.Results != nil && len(fl.Type.Results.List) > 0 {
		return funcLitReturnsUIOrGalleryDetail(f, fl)
	}
	return !fieldNameIsSafeCallback(name)
}

func fieldNameIsSafeCallback(name string) bool {
	if eventField(name) {
		return true
	}
	switch name {
	case "LinkMenu", "Read", "Draw", "DrawOver", "Measure", "CopyPayload":
		return true
	}
	return false
}
