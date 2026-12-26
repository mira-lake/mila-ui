package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

type publicUITypeIndex struct {
	byPath       map[string]*types.Package
	byName       map[string][]string // Go package name -> full relative ui/... or x/... paths
	externalPkgs map[string]*types.Package
	closeTypes   map[string][]string // full relative ui/... or x/... path -> sorted exported Close() type names
}

var cachedPublicUITypeIndex = sync.OnceValues(func() (*publicUITypeIndex, error) {
	pkgIndex, err := loadPackages()
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	imp := newExportImporter(fset, pkgIndex.exports)

	idx := &publicUITypeIndex{
		byPath:       map[string]*types.Package{},
		byName:       map[string][]string{},
		externalPkgs: map[string]*types.Package{},
		closeTypes:   map[string][]string{},
	}

	for _, p := range pkgIndex.packages {
		if p.Export == "" {
			continue
		}
		if rel, local := strings.CutPrefix(p.ImportPath, modulePath+"/"); local && isPublicRelPath(rel) {
			tp, err := imp.Import(p.ImportPath)
			if err != nil {
				return nil, fmt.Errorf("import %s: %w", p.ImportPath, err)
			}
			idx.byPath[rel] = tp
			idx.byName[tp.Name()] = append(idx.byName[tp.Name()], rel)
			idx.closeTypes[rel] = collectPackageCloseTypes(tp)
		}
	}
	for name := range idx.byName {
		slices.Sort(idx.byName[name])
	}

	for alias, importPath := range map[string]string{
		"ui":     "github.com/egoist/mygo/ui",
		"style":  "github.com/egoist/mygo/style",
		"editor": "github.com/egoist/mygo/ui/editor",
	} {
		if pkgIndex.exports[importPath] != "" {
			if tp, err := imp.Import(importPath); err == nil {
				idx.externalPkgs[alias] = tp
			}
		}
	}
	return idx, nil
})

func loadPublicUITypeIndex(t *testing.T) *publicUITypeIndex {
	t.Helper()
	idx, err := cachedPublicUITypeIndex()
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func collectPackageCloseTypes(pkg *types.Package) []string {
	var out []string
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !tn.Exported() || tn.IsAlias() {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, pkg, "Close")
		fn, ok := obj.(*types.Func)
		if ok && fn.Exported() && fn.Pkg() == pkg {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// unwrapExportedType peels Go 1.27 *types.Alias layers and pointer indirections
// so member lookup treats type aliases uniformly alongside *types.Named.
func unwrapExportedType(t types.Type) types.Type {
	for t != nil {
		switch u := t.(type) {
		case *types.Alias:
			t = u.Rhs()
		case *types.Pointer:
			t = u.Elem()
		default:
			return t
		}
	}
	return nil
}

func lookupExportedMember(t types.Type, member string) (types.Object, bool) {
	if t == nil || !ast.IsExported(member) {
		return nil, false
	}
	base := unwrapExportedType(t)
	obj, _, _ := types.LookupFieldOrMethod(base, true, nil, member)
	if obj == nil || !obj.Exported() {
		return nil, false
	}
	return obj, true
}

func lookupExportedStructField(t types.Type, field string) (types.Object, bool) {
	obj, ok := lookupExportedMember(t, field)
	if !ok {
		return nil, false
	}
	v, isVar := obj.(*types.Var)
	if !isVar || !v.IsField() {
		return nil, false
	}
	return v, true
}

var (
	agentGuideWildcardSym   = regexp.MustCompile(`\b[A-Za-z][A-Za-z0-9_]*\.[A-Z][A-Za-z0-9_]*\*`)
	agentGuideImportPath    = regexp.MustCompile(`^[a-z0-9.-]+/[A-Za-z0-9_./-]+$`)
	agentGuideRelFilePath   = regexp.MustCompile(`^(?:\./|\.\./)?(?:ui|x|docs|cmd|scripts|references|components)/[A-Za-z0-9_./-]+$`)
	agentGuideBareFilename  = regexp.MustCompile(`^[A-Za-z0-9_.-]+\.(?:md|go|json|yaml|yml|sh|py)$`)
	agentGuideURLSpan       = regexp.MustCompile(`^(?:https?|mailto):[^\s]+$`)
	agentGuideFallbackQual  = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?(?:\.[A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?)*)`)
	agentGuideFallbackType  = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([A-Z][A-Za-z0-9_]*)(?:\[[^\]]+\])?\.([A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?(?:\.[A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?)*)`)
	agentGuideDotsArg       = regexp.MustCompile(`([,(]\s*)\.\.\.(\s*[,)])`)
	agentGuideDotsBraceTail = regexp.MustCompile(`,\s*\.\.\.\s*\}`)
	agentGuideDotsBraceOnly = regexp.MustCompile(`\{\s*\.\.\.\s*\}`)
)

var stdlibOrLocalQualifiers = map[string]bool{
	"time": true, "context": true, "image": true, "color": true, "io": true,
	"os": true, "fmt": true, "strings": true, "slices": true, "math": true,
	"errors": true, "sync": true, "unicode": true, "utf8": true,
	// Conventional local variable names in concise Go call/field snippets.
	"c": true, "o": true, "s": true, "w": true, "m": true, "p": true, "v": true,
	"r": true, "d": true, "el": true, "ev": true, "tok": true, "app": true,
	"req": true, "res": true, "ctx": true, "cfg": true, "opt": true, "opts": true,
	"btn": true, "row": true, "col": true, "item": true, "node": true, "tab": true,
	"doc": true, "buf": true, "state": true, "scope": true, "view": true, "win": true,
	"window": true, "panel": true, "field": true, "model": true,
}

func isNonGoCodeSpan(span string) bool {
	if span == "" {
		return true
	}
	if strings.HasPrefix(span, "#") {
		return true
	}
	if !strings.ContainsAny(span, " \t\n") {
		if agentGuideURLSpan.MatchString(span) ||
			agentGuideImportPath.MatchString(span) ||
			agentGuideRelFilePath.MatchString(span) ||
			agentGuideBareFilename.MatchString(span) {
			return true
		}
		if m := agentGuideFormCodePattern.FindString(span); m == span {
			return true
		}
	}
	// Plain shortcut / trigger tokens containing no selector and no composite literal.
	if !strings.ContainsAny(span, ".{}") {
		return true
	}
	return false
}

type symbolChecker struct {
	idx           *publicUITypeIndex
	claimedPaths  []string
	claimedPkgs   []*types.Package
	claimedByName map[string][]*types.Package
	seenErr       map[string]bool
	errs          []string
}

func checkAgentGuideSymbols(body string, claimedPackages []string, idx *publicUITypeIndex) []string {
	sc := &symbolChecker{
		idx:           idx,
		claimedPaths:  claimedPackages,
		claimedByName: map[string][]*types.Package{},
		seenErr:       map[string]bool{},
	}
	for _, pkgPath := range claimedPackages {
		if pkg := idx.byPath[pkgPath]; pkg != nil {
			sc.claimedPkgs = append(sc.claimedPkgs, pkg)
			sc.claimedByName[pkg.Name()] = append(sc.claimedByName[pkg.Name()], pkg)
		}
	}

	spans := extractInlineCodeSpanLocs(body)
	for i, sp := range spans {
		span := strings.TrimSpace(sp.text)
		if verb, isCall, ok := bareLifecycleVerb(span); ok {
			if owner, ok := sc.memberListOwnerBefore(body, spans, i, isCall); ok {
				sc.checkSpan(owner + "." + verb)
			}
			continue
		}
		if isNonGoCodeSpan(span) {
			continue
		}
		if match := agentGuideWildcardSym.FindString(span); match != "" {
			sc.addErr(fmt.Sprintf("wildcard symbol reference %q is forbidden; name exact exported symbols", match))
			continue
		}
		sc.checkSpan(span)
	}
	return sc.errs
}

func (sc *symbolChecker) addErr(msg string) {
	if !sc.seenErr[msg] {
		sc.seenErr[msg] = true
		sc.errs = append(sc.errs, msg)
	}
}

func normalizePlaceholderDots(span string) string {
	s := span
	for {
		next := agentGuideDotsArg.ReplaceAllString(s, "${1}_${2}")
		if next == s {
			break
		}
		s = next
	}
	s = agentGuideDotsBraceTail.ReplaceAllString(s, "}")
	s = agentGuideDotsBraceOnly.ReplaceAllString(s, "{}")
	return s
}

func (sc *symbolChecker) checkSpan(span string) {
	normalized := normalizePlaceholderDots(span)

	if expr, err := parser.ParseExpr(normalized); err == nil {
		sc.validateExpr(span, expr)
		return
	}

	// Support single Go statements like `*confirmed = true` or assignments.
	fset := token.NewFileSet()
	if file, err := parser.ParseFile(fset, "", "package p\nfunc _() {\n"+normalized+"\n}\n", 0); err == nil {
		if fn, ok := file.Decls[0].(*ast.FuncDecl); ok && fn.Body != nil {
			for _, stmt := range fn.Body.List {
				sc.validateNode(span, stmt)
			}
			return
		}
	}

	// Fallback for non-expression fragments (e.g. GoDoc signature fragments):
	// resolve any qualified or unqualified symbol chains via go/types.
	sc.checkFallbackDottedChains(span, normalized)
}

func (sc *symbolChecker) validateNode(span string, node ast.Node) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case ast.Expr:
		sc.validateExpr(span, n)
	case *ast.ExprStmt:
		sc.validateExpr(span, n.X)
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			sc.validateExpr(span, lhs)
		}
		for _, rhs := range n.Rhs {
			sc.validateExpr(span, rhs)
		}
	default:
		ast.Inspect(node, func(child ast.Node) bool {
			if child == node {
				return true
			}
			if expr, ok := child.(ast.Expr); ok {
				sc.validateExpr(span, expr)
				return false
			}
			return true
		})
	}
}

func (sc *symbolChecker) validateExpr(span string, expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.ParenExpr:
		sc.validateExpr(span, e.X)
	case *ast.StarExpr:
		sc.validateExpr(span, e.X)
	case *ast.UnaryExpr:
		sc.validateExpr(span, e.X)
	case *ast.BinaryExpr:
		sc.validateExpr(span, e.X)
		sc.validateExpr(span, e.Y)
	case *ast.CallExpr:
		sc.validateExpr(span, e.Fun)
		for _, arg := range e.Args {
			sc.validateExpr(span, arg)
		}
	case *ast.IndexExpr:
		sc.validateExpr(span, e.X)
		sc.validateExpr(span, e.Index)
	case *ast.IndexListExpr:
		sc.validateExpr(span, e.X)
		for _, idx := range e.Indices {
			sc.validateExpr(span, idx)
		}
	case *ast.ArrayType:
		sc.validateExpr(span, e.Len)
		sc.validateExpr(span, e.Elt)
	case *ast.MapType:
		sc.validateExpr(span, e.Key)
		sc.validateExpr(span, e.Value)
	case *ast.KeyValueExpr:
		sc.validateExpr(span, e.Key)
		sc.validateExpr(span, e.Value)
	case *ast.CompositeLit:
		litType := sc.resolveTypeExpr(span, e.Type)
		isStruct := false
		if litType != nil {
			_, isStruct = unwrapExportedType(litType).Underlying().(*types.Struct)
		}
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok && isStruct {
				if keyIdent, ok := kv.Key.(*ast.Ident); ok {
					if _, exists := lookupExportedStructField(litType, keyIdent.Name); !exists {
						sc.addErr(fmt.Sprintf("in `%s`: %s has no exported struct field %q", span, types.TypeString(litType, nil), keyIdent.Name))
					}
				} else {
					sc.validateExpr(span, kv.Key)
				}
				sc.validateExpr(span, kv.Value)
				continue
			}
			sc.validateExpr(span, elt)
		}
	case *ast.SelectorExpr:
		sc.validateSelectorChain(span, e)
	}
}

func (sc *symbolChecker) resolveTypeExpr(span string, expr ast.Expr) types.Type {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.StarExpr:
		return sc.resolveTypeExpr(span, e.X)
	case *ast.IndexExpr:
		sc.validateExpr(span, e.Index)
		return sc.resolveTypeExpr(span, e.X)
	case *ast.IndexListExpr:
		for _, idx := range e.Indices {
			sc.validateExpr(span, idx)
		}
		return sc.resolveTypeExpr(span, e.X)
	case *ast.SelectorExpr:
		obj, ok := sc.validateSelectorChain(span, e)
		if !ok || obj == nil {
			return nil
		}
		if tn, isType := obj.(*types.TypeName); isType {
			return tn.Type()
		}
		return obj.Type()
	case *ast.Ident:
		if !ast.IsExported(e.Name) {
			return nil
		}
		for _, pkg := range sc.claimedPkgs {
			if obj := pkg.Scope().Lookup(e.Name); obj != nil {
				if tn, ok := obj.(*types.TypeName); ok && tn.Exported() {
					return tn.Type()
				}
			}
		}
		return nil
	default:
		sc.validateExpr(span, expr)
		return nil
	}
}

func (sc *symbolChecker) validateSelectorChain(span string, sel *ast.SelectorExpr) (types.Object, bool) {
	var chain []string
	var root ast.Expr = sel
	for {
		switch cur := root.(type) {
		case *ast.SelectorExpr:
			chain = append(chain, cur.Sel.Name)
			root = cur.X
		case *ast.IndexExpr:
			sc.validateExpr(span, cur.Index)
			root = cur.X
		case *ast.IndexListExpr:
			for _, idx := range cur.Indices {
				sc.validateExpr(span, idx)
			}
			root = cur.X
		case *ast.ParenExpr:
			root = cur.X
		default:
			goto doneUnwind
		}
	}
doneUnwind:
	slices.Reverse(chain)

	id, ok := root.(*ast.Ident)
	if !ok {
		sc.validateExpr(span, root)
		return nil, true
	}

	return sc.resolveIdentChain(span, id.Name, chain)
}

var knownMyGoHostTypes = map[string]map[string]bool{
	// github.com/egoist/mygo.Window is imported by host apps rather than ui/*.
	"Window": {
		"Update": true, "Close": true, "SetTitle": true, "Focus": true,
		"Invalidate": true, "Clipboard": true,
	},
}

func (sc *symbolChecker) resolveIdentChain(span, rootName string, chain []string) (types.Object, bool) {
	if len(chain) == 0 {
		return nil, true
	}
	if !ast.IsExported(rootName) {
		// Lowercase qualifier: package name or local variable.
		if !ast.IsExported(chain[0]) {
			return nil, true
		}
		if matches := sc.claimedByName[rootName]; len(matches) == 1 {
			return sc.resolveInPackage(span, matches[0], chain)
		} else if len(matches) > 1 {
			sc.addErr(fmt.Sprintf("in `%s`: ambiguous qualifier %q across claimed packages", span, rootName))
			return nil, false
		}
		if paths := sc.idx.byName[rootName]; len(paths) == 1 {
			return sc.resolveInPackage(span, sc.idx.byPath[paths[0]], chain)
		} else if len(paths) > 1 {
			sc.addErr(fmt.Sprintf("in `%s`: ambiguous package qualifier %q matches %v", span, rootName, paths))
			return nil, false
		}
		if extPkg := sc.idx.externalPkgs[rootName]; extPkg != nil {
			return sc.resolveInPackage(span, extPkg, chain)
		}
		if stdlibOrLocalQualifiers[rootName] {
			return nil, true
		}
		sc.addErr(fmt.Sprintf("in `%s`: unknown qualifier %q in %s.%s", span, rootName, rootName, strings.Join(chain, ".")))
		return nil, false
	}

	// Uppercase root: unqualified exported Type.Member in claimed packages or external MyGo ui package.
	var candidates []*types.Package
	for _, pkg := range sc.claimedPkgs {
		if tn, ok := pkg.Scope().Lookup(rootName).(*types.TypeName); ok && tn.Exported() {
			candidates = append(candidates, pkg)
		}
	}
	if len(candidates) == 0 {
		if methods, ok := knownMyGoHostTypes[rootName]; ok && len(chain) == 1 && methods[chain[0]] {
			return nil, true
		}
		if uiPkg := sc.idx.externalPkgs["ui"]; uiPkg != nil {
			if tn, ok := uiPkg.Scope().Lookup(rootName).(*types.TypeName); ok && tn.Exported() {
				candidates = append(candidates, uiPkg)
			}
		}
	}
	if len(candidates) == 0 {
		sc.addErr(fmt.Sprintf("in `%s`: unqualified %s.%s refers to type %q not declared in claimed packages %v",
			span, rootName, strings.Join(chain, "."), rootName, sc.claimedPaths))
		return nil, false
	}

	var lastErr string
	for _, pkg := range candidates {
		tn := pkg.Scope().Lookup(rootName).(*types.TypeName)
		obj, errMsg := walkTypeMemberChain(pkg.Name()+"."+rootName, tn.Type(), chain)
		if errMsg == "" {
			return obj, true
		}
		lastErr = errMsg
	}
	sc.addErr(fmt.Sprintf("in `%s`: %s", span, lastErr))
	return nil, false
}

func (sc *symbolChecker) resolveInPackage(span string, pkg *types.Package, chain []string) (types.Object, bool) {
	sym := chain[0]
	obj := pkg.Scope().Lookup(sym)
	if obj == nil || !obj.Exported() {
		sc.addErr(fmt.Sprintf("in `%s`: unknown exported symbol %s.%s in %s", span, pkg.Name(), sym, pkg.Path()))
		return nil, false
	}
	if len(chain) == 1 {
		return obj, true
	}
	tailObj, errMsg := walkTypeMemberChain(pkg.Name()+"."+sym, obj.Type(), chain[1:])
	if errMsg != "" {
		sc.addErr(fmt.Sprintf("in `%s`: %s", span, errMsg))
		return nil, false
	}
	return tailObj, true
}

func walkTypeMemberChain(label string, start types.Type, members []string) (types.Object, string) {
	curType := start
	curLabel := label
	var lastObj types.Object
	for i, member := range members {
		obj, ok := lookupExportedMember(curType, member)
		if !ok {
			return nil, fmt.Sprintf("%s has no exported method or field %q", curLabel, member)
		}
		lastObj = obj
		if i+1 < len(members) {
			if fn, isFunc := obj.(*types.Func); isFunc {
				sig := fn.Type().(*types.Signature)
				if sig.Results().Len() == 1 {
					curType = sig.Results().At(0).Type()
					curLabel = curLabel + "." + member + "()"
					continue
				}
				return nil, fmt.Sprintf("method %s.%s cannot be chained with .%s", curLabel, member, members[i+1])
			}
			curType = obj.Type()
			curLabel = curLabel + "." + member
		}
	}
	return lastObj, ""
}

func (sc *symbolChecker) checkFallbackDottedChains(span, normalized string) {
	covered := make([]bool, len(normalized))
	for _, loc := range agentGuideFallbackQual.FindAllStringSubmatchIndex(normalized, -1) {
		for i := loc[2]; i < loc[5]; i++ {
			covered[i] = true
		}
		qual := normalized[loc[2]:loc[3]]
		chain := splitSymbolChain(normalized[loc[4]:loc[5]])
		sc.resolveIdentChain(span, qual, chain)
	}
	for _, loc := range agentGuideFallbackType.FindAllStringSubmatchIndex(normalized, -1) {
		if loc[2] < len(covered) && covered[loc[2]] {
			continue
		}
		typeName := normalized[loc[2]:loc[3]]
		chain := splitSymbolChain(normalized[loc[4]:loc[5]])
		sc.resolveIdentChain(span, typeName, chain)
	}
}

func splitSymbolChain(raw string) []string {
	parts := strings.Split(raw, ".")
	for i, p := range parts {
		if idx := strings.IndexByte(p, '['); idx >= 0 {
			parts[i] = p[:idx]
		}
	}
	return parts
}

type inlineCodeSpan struct {
	start int // byte offset of opening backtick in text
	end   int // byte offset immediately after closing backtick in text
	text  string
}

func extractInlineCodeSpanLocs(text string) []inlineCodeSpan {
	var spans []inlineCodeSpan
	offset := 0
	for offset < len(text) {
		rel := strings.IndexByte(text[offset:], '`')
		if rel < 0 {
			break
		}
		start := offset + rel
		n := 1
		for start+n < len(text) && text[start+n] == '`' {
			n++
		}
		contentStart := start + n
		end := -1
		for i := contentStart; i < len(text); {
			next := strings.IndexByte(text[i:], '`')
			if next < 0 {
				break
			}
			i += next
			length := 1
			for i+length < len(text) && text[i+length] == '`' {
				length++
			}
			if length == n {
				end = i
				break
			}
			i += length
		}
		if end < 0 {
			offset = contentStart
			continue
		}
		spans = append(spans, inlineCodeSpan{
			start: start,
			end:   end + n,
			text:  text[contentStart:end],
		})
		offset = end + n
	}
	return spans
}

func extractInlineCodeSpans(text string) []string {
	locs := extractInlineCodeSpanLocs(text)
	spans := make([]string, len(locs))
	for i, loc := range locs {
		spans[i] = loc.text
	}
	return spans
}

func bareLifecycleVerb(span string) (verb string, isCall bool, ok bool) {
	if trimmed, cut := strings.CutSuffix(span, "()"); cut {
		span = trimmed
		isCall = true
	}
	switch span {
	case "Close", "Dismiss", "Reset":
		return span, isCall, true
	default:
		return "", false, false
	}
}

// memberListOwnerBefore inspects only the local gap behind a bare Close/Dismiss/Reset
// span to find an owning exported type in either a '+' chain (`Type` + `Reset` + `Close`)
// or a parenthesized member list (`Type` (`A`, `B`, `Close`)).
func (sc *symbolChecker) memberListOwnerBefore(body string, spans []inlineCodeSpan, idx int, isCall bool) (string, bool) {
	// '+'-joined list immediately after a type (`LaunchState` + `Reset` + `Close`).
	for j := idx; j > 0; j-- {
		gap := body[spans[j-1].end:spans[j].start]
		if strings.ContainsRune(gap, '\n') || strings.TrimSpace(gap) != "+" {
			break
		}
		if owner, ok := sc.resolveOwnerTypeName(spans[j-1].text); ok {
			return owner, true
		}
	}

	// Parenthesized member list (`toolbar.State` (`IsMoreOpen`, `Close`)).
	if !isCall && !hasMemberListFollow(body[spans[idx].end:]) {
		return "", false
	}
	for j := idx; j > 0; j-- {
		gap := body[spans[j-1].end:spans[j].start]
		if strings.ContainsRune(gap, '\n') {
			return "", false
		}
		if strings.TrimSpace(gap) == "(" {
			return sc.resolveOwnerTypeName(spans[j-1].text)
		}
		if !isMemberListGap(gap, j == idx) {
			return "", false
		}
	}
	return "", false
}

func hasMemberListFollow(rest string) bool {
	rest = strings.TrimLeft(rest, " \t")
	return len(rest) > 0 && strings.ContainsRune(",);/+", rune(rest[0]))
}

func isMemberListGap(gap string, requireSep bool) bool {
	hasSep := false
	for _, r := range gap {
		switch r {
		case ',', ';', '/', '+':
			hasSep = true
		case ' ', '\t':
		default:
			return false
		}
	}
	return !requireSep || hasSep
}

func (sc *symbolChecker) resolveOwnerTypeName(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "*")
	if i := strings.IndexByte(s, '['); i >= 0 && strings.HasSuffix(s, "]") {
		s = s[:i]
	}
	if s == "" || strings.ContainsAny(s, " \t\n(){}") {
		return "", false
	}
	pkgName, typeName, qualified := strings.Cut(s, ".")
	if !qualified {
		if !ast.IsExported(s) {
			return "", false
		}
		for _, pkg := range sc.claimedPkgs {
			if tn, ok := pkg.Scope().Lookup(s).(*types.TypeName); ok && tn.Exported() {
				return s, true
			}
		}
		return "", false
	}
	if strings.ContainsRune(typeName, '.') || ast.IsExported(pkgName) || !ast.IsExported(typeName) {
		return "", false
	}
	var pkg *types.Package
	if matches := sc.claimedByName[pkgName]; len(matches) == 1 {
		pkg = matches[0]
	} else if paths := sc.idx.byName[pkgName]; len(paths) == 1 {
		pkg = sc.idx.byPath[paths[0]]
	} else if extPkg := sc.idx.externalPkgs[pkgName]; extPkg != nil {
		pkg = extPkg
	}
	if pkg == nil {
		return "", false
	}
	if tn, ok := pkg.Scope().Lookup(typeName).(*types.TypeName); ok && tn.Exported() {
		return pkgName + "." + typeName, true
	}
	return "", false
}

// TestAgentGuidesSymbolValidation verifies type alias resolution, imported
// selector chaining, keyed composite literal checking, and division-expression
// checking via go/types + go/parser.ParseExpr.
func TestAgentGuidesSymbolValidation(t *testing.T) {
	idx := loadPublicUITypeIndex(t)

	// Positive: type alias method, type alias field, alias composite literal, and nested keyed literal.
	positiveCases := []struct {
		name     string
		packages []string
		body     string
	}{
		{
			name:     "type alias method chart.AreaChartState.Replace",
			packages: []string{"ui/chart"},
			body:     "Call `chart.AreaChartState.Replace` or `AreaChartState.Replace` with `chart.AreaChartSnapshot`.",
		},
		{
			name:     "type alias struct fields and literal",
			packages: []string{"ui/chart"},
			body:     "Populate `chart.AreaChartSeries.Values`, `AreaChartPoint.Label`, and `chart.AreaChartSeries{ID: \"cpu\", Label: \"CPU\", Values: vals}`.",
		},
		{
			name:     "SDK color signal",
			packages: []string{"ui/colorpicker"},
			body:     "Bind `*ui.Signal[style.Color]`.",
		},
		{
			name:     "valid keyed composite literal with nested struct",
			packages: []string{"ui/button"},
			body:     "Pass `button.Options{Style: button.Style{Variant: button.Primary}}` to `button.Button(c, \"Save\", button.Options{Style: button.Style{Variant: button.Primary}})`.",
		},
		{
			name:     "imported field type chaining across packages",
			packages: []string{"ui/helptip"},
			body:     "Retain `helptip.Options.Scope` and call `helptip.Options.Scope.Dismiss()`.",
		},
		{
			name:     "qualified lifecycle methods in member lists",
			packages: []string{"ui/toolbar"},
			body:     "State: `toolbar.State` (`IsMoreOpen`, `SetMoreOpen`, `State.Dismiss`). No public `Close()` method exists on `ui/toolbar`.",
		},
		{
			name:     "qualified and plus-joined lifecycle methods in member lists",
			packages: []string{"x/threadpanel"},
			body:     "States: `GitState` (`GitAutoCommitLimit`, `GitState.Reset`, `Refresh`), `ArtifactsState` (`ArtifactsState.Reset`), and `ArtifactsState` + `Reset`.",
		},
		{
			name:     "valid bare lifecycle method and struct field in member lists",
			packages: []string{"ui/split"},
			body:     "Use `split.Options` (`Width`, `SideWidth`, `Reset`, `Mode`), `todo.State` (`IsOpen()`, `Dismiss()`), and `undobutton.State` (`Reset()` to clear timers).",
		},
		{
			name:     "prose negation and unrelated parentheticals do not false-positive",
			packages: []string{"ui/toolbar"},
			body:     "No public `Close()` method exists on `ui/toolbar`. `toolbar.State` (no `Close()` method; use `State.Dismiss()`), `toolbar.State` (`IsMoreOpen`, not `Close`), `toolbar.Options` (renders a `Close` button), `toolbar.Options` (`Close` button label), and `toolbar.Options` (retains `dropzone.State` and calls `Close()`).",
		},
	}
	for _, tc := range positiveCases {
		t.Run("accept/"+tc.name, func(t *testing.T) {
			if errs := checkAgentGuideSymbols(tc.body, tc.packages, idx); len(errs) != 0 {
				t.Fatalf("unexpected symbol errors for valid %s: %v", tc.name, errs)
			}
		})
	}

	// Negative: imaginary keyed literal fields (bare and inside call), division expression, bad alias member, bad generic method.
	negativeCases := []struct {
		name      string
		packages  []string
		body      string
		wantError string
	}{
		{
			name:      "imaginary keyed composite literal field",
			packages:  []string{"ui/button"},
			body:      "Use `button.Options{Imaginary: true}`.",
			wantError: `has no exported struct field "Imaginary"`,
		},
		{
			name:      "imaginary keyed literal inside function call",
			packages:  []string{"ui/button"},
			body:      "Call `button.Button(c, \"Save\", button.Options{Imaginary: true})`.",
			wantError: `has no exported struct field "Imaginary"`,
		},
		{
			name:      "division expression containing slash is not skipped",
			packages:  []string{"ui/button"},
			body:      "Compute `button.Options.Style.Imaginary / 2`.",
			wantError: `has no exported method or field "Imaginary"`,
		},
		{
			name:      "imaginary field on type alias",
			packages:  []string{"ui/chart"},
			body:      "Read `chart.AreaChartSeries.NoSuchField`.",
			wantError: `has no exported method or field "NoSuchField"`,
		},
		{
			name:      "unknown generic method",
			packages:  []string{"ui/helptip"},
			body:      "Call `settings.PreferenceField[bool].NoSuchMethod`.",
			wantError: `has no exported method or field "NoSuchMethod"`,
		},
		{
			name:      "wildcard symbol rejected",
			packages:  []string{"ui/helptip"},
			body:      "Use `helptip.Trigger*`.",
			wantError: "wildcard symbol",
		},
		{
			name:      "invalid SDK style type",
			packages:  []string{"ui/colorpicker"},
			body:      "Bind `*ui.Signal[style.NotAColor]`.",
			wantError: "unknown exported symbol style.NotAColor",
		},
		{
			name:      "unknown package qualifier rejected",
			packages:  []string{"ui/helptip"},
			body:      "Use `boguspkg.TriggerClick`.",
			wantError: `unknown qualifier "boguspkg"`,
		},
		{
			name:      "bare Close in parenthesized member list rejected when owner lacks Close",
			packages:  []string{"ui/toolbar"},
			body:      "State: `toolbar.State` (`IsMoreOpen`, `SetMoreOpen`, `Close`).",
			wantError: `toolbar.State has no exported method or field "Close"`,
		},
		{
			name:      "bare Close after field-type pairs in parenthesized list rejected",
			packages:  []string{"ui/menu"},
			body:      "State: `menu.ActionMenuState` (`Open *ui.Signal[bool]`, `IsOpen`, `Close`).",
			wantError: `menu.ActionMenuState has no exported method or field "Close"`,
		},
		{
			name:      "bare Close after constructor in parenthesized list rejected",
			packages:  []string{"x/contextmeter"},
			body:      "State: `contextmeter.ContextCapacityState` (`contextmeter.NewContextCapacityState`, `Snapshot`, `Close`, `Open`).",
			wantError: `contextmeter.ContextCapacityState has no exported method or field "Close"`,
		},
		{
			name:      "bare Close() lead-in call note rejected when owner lacks Close",
			packages:  []string{"ui/toolbar"},
			body:      "Retain `toolbar.State` (`Close()` to close overflow menus).",
			wantError: `toolbar.State has no exported method or field "Close"`,
		},
		{
			name:      "bare Reset in member list rejected when owner only has Dismiss",
			packages:  []string{"ui/toolbar"},
			body:      "State: `toolbar.State` (`IsMoreOpen`, `Reset`).",
			wantError: `toolbar.State has no exported method or field "Reset"`,
		},
		{
			name:      "qualified nonexistent Close method in member list rejected",
			packages:  []string{"ui/toolbar"},
			body:      "State: `toolbar.State` (`IsMoreOpen`, `State.Close`).",
			wantError: `toolbar.State has no exported method or field "Close"`,
		},
	}
	for _, tc := range negativeCases {
		t.Run("reject/"+tc.name, func(t *testing.T) {
			errs := checkAgentGuideSymbols(tc.body, tc.packages, idx)
			if !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, tc.wantError) }) {
				t.Errorf("got errors %v, want substring %q", errs, tc.wantError)
			}
		})
	}

	t.Run("reject/all_threadpanel_bare_close_lists", func(t *testing.T) {
		body := "States: `GitState` (`PickFilesOpen`, `Close`, `Refresh`), `ArtifactsState` (`ActiveRevision`, `Close`, `Refresh`), and `CollaborationState` (`SectionExpanded`, `Close`, `Refresh`)."
		errs := checkAgentGuideSymbols(body, []string{"x/threadpanel"}, idx)
		for _, typ := range []string{"GitState", "ArtifactsState", "CollaborationState"} {
			want := `threadpanel.` + typ + ` has no exported method or field "Close"`
			if !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, want) }) {
				t.Errorf("got errors %v, want substring %q", errs, want)
			}
		}
	})

	t.Run("reject/filepanel_and_sessioncanvas_bare_and_plus_joined_close", func(t *testing.T) {
		fileBody := "States: `State` (`RevealActive`, `Close`, `Refresh`) and `ViewState` (`HasUnsavedChanges`, `Close`, `Refresh`)."
		fileErrs := checkAgentGuideSymbols(fileBody, []string{"x/filepanel"}, idx)
		for _, typ := range []string{"State", "ViewState"} {
			want := `filepanel.` + typ + ` has no exported method or field "Close"`
			if !slices.ContainsFunc(fileErrs, func(e string) bool { return strings.Contains(e, want) }) {
				t.Errorf("got filepanel errors %v, want substring %q", fileErrs, want)
			}
		}
		canvasBody := "Use `sessioncanvas.LaunchCanvas(state, o)` (`LaunchState` + `Reset` + `Close`)."
		canvasErrs := checkAgentGuideSymbols(canvasBody, []string{"x/sessioncanvas"}, idx)
		wantCanvas := `sessioncanvas.LaunchState has no exported method or field "Close"`
		if !slices.ContainsFunc(canvasErrs, func(e string) bool { return strings.Contains(e, wantCanvas) }) {
			t.Errorf("got sessioncanvas errors %v, want substring %q", canvasErrs, wantCanvas)
		}
	})
}

func TestAgentGuidesTypesAliasHandling(t *testing.T) {
	fset := token.NewFileSet()
	src := `package prop
type Text = func() string
type Bool = func() bool
type Target struct { Label Text; Enabled Bool }
func (Target) Reset() {}
type AliasTarget = Target
type AliasPtr = *Target
`
	file, err := parser.ParseFile(fset, "prop.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{}
	pkg, err := conf.Check(modulePath+"/ui/prop", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx := &publicUITypeIndex{
		byPath: map[string]*types.Package{"ui/prop": pkg},
		byName: map[string][]string{"prop": {"ui/prop"}},
	}

	if errs := checkAgentGuideSymbols(
		"Use `prop.Text`, `prop.Bool`, `prop.AliasTarget.Label`, `prop.AliasPtr.Reset`, and `prop.AliasTarget{Label: fn, Enabled: ok}`.",
		[]string{"ui/prop"}, idx,
	); len(errs) != 0 {
		t.Fatalf("valid *types.Alias references rejected: %v", errs)
	}
	errs := checkAgentGuideSymbols(
		"Bad `prop.Text.Missing`, `prop.AliasTarget{Nope: true}`, and `prop.AliasPtr.Missing`.",
		[]string{"ui/prop"}, idx,
	)
	if len(errs) != 3 {
		t.Fatalf("expected 3 alias symbol errors, got %d: %v", len(errs), errs)
	}

	xFile, err := parser.ParseFile(fset, "session.go", `package session
type Tone uint8
type Options struct { Label string }
func StatusDot(o Options) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	xPkg, err := conf.Check(modulePath+"/x/session", fset, []*ast.File{xFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xIdx := &publicUITypeIndex{
		byPath: map[string]*types.Package{"x/session": xPkg},
		byName: map[string][]string{"session": {"x/session"}},
	}
	if errs := checkAgentGuideSymbols(
		"Import `github.com/mira-lake/mila-ui/x/session` from `x/session/session.go` and call `session.StatusDot(session.Options{Label: \"ok\"})` with `Options.Label`.",
		[]string{"x/session"}, xIdx,
	); len(errs) != 0 {
		t.Fatalf("valid x/session references rejected: %v", errs)
	}
	if errs := checkAgentGuideSymbols("Use `session.Options{Missing: true}`.", []string{"x/session"}, xIdx); len(errs) != 1 {
		t.Fatalf("expected 1 x/session field error, got %v", errs)
	}
}
