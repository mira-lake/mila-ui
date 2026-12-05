package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const choiceInputImportPath = modulePath + "/internal/uishared/choiceinput"

// baseControlReuseBudget records the per-package ceiling of direct native
// control-primitive references outside their owning L1 packages:
//
//   - rawButton:    references to ui.Button (hard-locked to 0 everywhere)
//   - buttonBase:   references to ui.ButtonBase outside ui/button (structural
//     rows, cells, triggers, and bespoke geometric surfaces only)
//   - rawTextInput: references to ui.TextInputBase, ui.TextInput,
//     ui.TextAreaBase, or ui.TextArea outside ui/input and ui/textarea
//   - rawChoice:    references to native single-choice constructors
//     (ui.CheckboxBase, ui.SwitchBase, ui.ToggleBase, ui.RadioBase,
//     ui.Checkbox, ui.Switch, ui.Toggle, ui.Radio), internal/uishared/choiceinput
//     helpers (Checkbox, CheckboxState, Switch, Toggle, Radio), or choice roles
//     (ui.RoleCheckBox, ui.RoleSwitch, ui.RoleRadio, ui.RoleToggleButton)
//     outside owning choice packages
type baseControlReuseBudget struct {
	rawButton    int
	buttonBase   int
	rawTextInput int
	rawChoice    int
}

// baseControlReuseBudgets is a strict downward-only ratchet across ui/*
// packages. Any unlisted or new ui/* package has an implicit ceiling of
// {0, 0, 0, 0}. Both regressions (got > limit) AND stale ceilings (got < limit
// or removed package) fail TestBaseControlReuseRatchet so paid-down raw
// primitives cannot be silently re-introduced. rawButton is always hard-locked
// to 0 and non-zero entries in this table are rejected.
//
// Every non-zero entry below represents a verified structural container,
// bespoke interactive surface, data-viz toggle/tile, or specialized embedded
// editor host rather than a duplicated standard button, search field, or choice
// control.
var baseControlReuseBudgets = map[string]baseControlReuseBudget{
	"actioncluster":      {buttonBase: 3},                  // bespoke spring-morphing action cluster pills
	"annotation":         {buttonBase: 2},                  // inline review annotation spans and thread anchors
	"calendar":           {buttonBase: 5},                  // date grid cells, datepicker/reel triggers, and reel footer chip styled via StyleButton
	"card":               {buttonBase: 1},                  // collapsible tool-call summary header target
	"chart":              {rawChoice: 1},                   // interactive chart series legend visibility toggle
	"checklist":          {buttonBase: 1},                  // multi-part checklist disclosure header styled via StyleButton
	"codeblock":          {buttonBase: 1, rawChoice: 1},    // compact collapsible header target; KeepFocus compact reader checkbox helper
	"colorpicker":        {buttonBase: 2},                  // swatch trigger and palette color tiles
	"commandpalette":     {buttonBase: 1},                  // option list row container
	"composer":           {buttonBase: 8, rawChoice: 5},    // structural rows/triggers/cards; permission radio tile, speed/fast pill switches, and choiceface-backed scope checkbox rows
	"diffviewer":         {buttonBase: 3},                  // collapsible section header, file row trigger, multi-part statistics toggle styled via StyleButton
	"dropzone":           {buttonBase: 1},                  // full-surface drag-and-drop prompt container
	"editabletext":       {rawTextInput: 2},                // inline click-to-edit single/multiline host
	"enveditor":          {rawTextInput: 1},                // compact inline multiline env-value editor styled via input.StyleFace
	"expandabletext":     {buttonBase: 1},                  // inline expandable prose trigger
	"filter":             {buttonBase: 2},                  // click-menu back button (StyleButton) and option row container
	"floatingpanel":      {rawTextInput: 2},                // inline floating text editor host
	"heatmap":            {buttonBase: 1, rawChoice: 1},    // calendar heatmap grid cell and legend range filter toggle
	"iconpicker":         {buttonBase: 2},                  // popover trigger and icon grid cell
	"imageviewer":        {buttonBase: 1},                  // image thumbnail tile
	"input":              {buttonBase: 1},                  // numeric scrubbing display slot inside NumberInput
	"list":               {buttonBase: 1},                  // selectable list row container
	"machineview":        {buttonBase: 1},                  // machine overview card container
	"markdown":           {buttonBase: 1},                  // media thumbnail button styled via StyleButton
	"messagenav":         {buttonBase: 4},                  // directory/latest triggers (StyleButton) and directory/rail row targets
	"meter":              {buttonBase: 3, rawChoice: 4},    // capacity trigger/disclosures and stacked-bar / legend inspection toggle cells
	"notificationcenter": {buttonBase: 3},                  // animated vector bell trigger, filter tab (StyleFace), and disclosure row (StyleFace)
	"pathpicker":         {buttonBase: 1},                  // multi-column directory entry row container
	"picker":             {buttonBase: 3},                  // popup search and tree dropdown triggers
	"quotapool":          {buttonBase: 2},                  // circular water pool surface and rail scroll capsule
	"recorder":           {buttonBase: 2},                  // animated anchor and inline recording controls
	"reorderlist":        {buttonBase: 1},                  // drag-handle grip target
	"scrollprogress":     {buttonBase: 1},                  // circular scroll-to-top ring control
	"searchresults":      {buttonBase: 1},                  // result match row container
	"sidebar":            {buttonBase: 3},                  // action row, workspace tree row, and hover-card rich action (StyleButton)
	"slider":             {buttonBase: 1},                  // reasoning scale tick anchor
	"speechbubble":       {buttonBase: 2},                  // attachment tile and disclosure row
	"split":              {buttonBase: 1},                  // native window caption control buttons
	"spoiler":            {buttonBase: 1},                  // click-to-reveal masked text span
	"status":             {rawChoice: 1},                   // status bar legend pin toggle pill
	"stepper":            {buttonBase: 2},                  // step header and connector targets
	"surface":            {buttonBase: 1},                  // modal/drawer header trigger surface
	"tableofcontents":    {buttonBase: 1},                  // outline navigation item row
	"tag":                {buttonBase: 4, rawChoice: 1},    // L1 peer package: close target, animated pill surfaces, and checkable tag
	"taginput":           {buttonBase: 1, rawTextInput: 1}, // embedded tag chip-bar container and inline draft input
	"taskcard":           {buttonBase: 2},                  // collapsible card disclosure header and rich session link (StyleButton)
	"taskmonitor":        {buttonBase: 1},                  // multi-part live indicator trigger (StyleButton)
	"terrain":            {buttonBase: 1, rawChoice: 1},    // interactive 3D terrain canvas surface and hourly inspection toggle
	"timer":              {buttonBase: 1},                  // clickable relative timestamp toggle
	"toggle":             {buttonBase: 1},                  // busy switch hit-target overlay
	"toolbar":            {buttonBase: 1, rawChoice: 2},    // roving inline action item and compact choiceface switch/toggle
}

var (
	buttonBaseOwners = map[string]bool{
		"button": true,
	}
	rawTextInputOwners = map[string]bool{
		"input":    true,
		"textarea": true,
	}
	rawChoiceOwners = map[string]bool{
		"button":       true,
		"checkbox":     true,
		"checkboxcard": true,
		"radio":        true,
		"radiocard":    true,
		"segmented":    true,
		"toggle":       true,
	}
)

// TestBaseControlReuseRatchet enforces that ui/* packages, internal/showcase/*
// applications, and internal/gallery shell file families reuse shared L1 base
// controls (ui/button, ui/input, ui/textarea, ui/checkbox, ui/toggle,
// ui/segmented) instead of hand-drawing raw native control primitives.
func TestBaseControlReuseRatchet(t *testing.T) {
	files := productionFiles(t)
	uiActual := map[string]baseControlReuseBudget{}
	showcaseActual := map[string]baseControlReuseBudget{}
	checkedShell := map[string]bool{}

	for filename, f := range files {
		switch {
		case strings.HasPrefix(filename, "ui/"):
			rel := strings.TrimPrefix(filename, "ui/")
			pkg := path.Dir(rel)
			if pkg == "theme" || pkg == "motion" || pkg == "icons" || pkg == "icons/brands" {
				continue
			}
			got := scanFileBaseControlPrimitives(f, pkg)
			sum := uiActual[pkg]
			sum.rawButton += got.rawButton
			sum.buttonBase += got.buttonBase
			sum.rawTextInput += got.rawTextInput
			sum.rawChoice += got.rawChoice
			uiActual[pkg] = sum
		case strings.HasPrefix(filename, "internal/showcase/"):
			rel := strings.TrimPrefix(filename, "internal/showcase/")
			pkg := path.Dir(rel)
			got := scanFileBaseControlPrimitives(f, "")
			sum := showcaseActual[pkg]
			sum.rawButton += got.rawButton
			sum.buttonBase += got.buttonBase
			sum.rawTextInput += got.rawTextInput
			sum.rawChoice += got.rawChoice
			showcaseActual[pkg] = sum
		case isGalleryShellFile(filename):
			checkedShell[filename] = true
			if got := scanFileBaseControlPrimitives(f, ""); got != (baseControlReuseBudget{}) {
				t.Errorf("%s: direct native control primitives %+v must be zero in gallery shell; compose public ui/* components instead", filename, got)
			}
		}
	}

	for _, msg := range checkBaseControlReuseBudgets(uiActual, baseControlReuseBudgets) {
		t.Error(msg)
	}

	showcasePkgs := make([]string, 0, len(showcaseActual))
	for pkg := range showcaseActual {
		showcasePkgs = append(showcasePkgs, pkg)
	}
	sort.Strings(showcasePkgs)
	for _, pkg := range showcasePkgs {
		got := showcaseActual[pkg]
		if got != (baseControlReuseBudget{}) {
			t.Errorf("internal/showcase/%s: direct native control primitives %+v must be zero; compose public ui/* components instead", pkg, got)
		}
	}

	// Also scan any non-active build variants in gallery shell file families via
	// syntax-only parsing when they were not already covered with type info.
	for _, rel := range galleryShellDiskFiles(t) {
		if checkedShell[rel] {
			continue
		}
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, filepath.Join("../..", filepath.FromSlash(rel)), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		if got := scanFileBaseControlPrimitives(productionFile{file: parsed}, ""); got != (baseControlReuseBudget{}) {
			t.Errorf("%s: direct native control primitives %+v must be zero in gallery shell; compose public ui/* components instead", rel, got)
		}
	}

	// Check displayed Go usage snippets in internal/gallery/browser_usage.go so
	// documented examples never regress back to legacy raw control primitives.
	usageFile, ok := files["internal/gallery/browser_usage.go"]
	if !ok {
		t.Fatal("missing internal/gallery/browser_usage.go in production files")
	}
	for _, msg := range checkGalleryUsageSnippets(usageFile.file) {
		t.Error(msg)
	}
}

func isGalleryShellFile(rel string) bool {
	if !strings.HasPrefix(rel, "internal/gallery/") || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
		return false
	}
	base := path.Base(rel)
	return strings.HasPrefix(base, "browser") ||
		strings.HasPrefix(base, "shell_layout") ||
		strings.HasPrefix(base, "settings_primitives")
}

func galleryShellDiskFiles(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("..", "..", "internal", "gallery"))
	if err != nil {
		t.Fatalf("read internal/gallery: %v", err)
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		rel := "internal/gallery/" + entry.Name()
		if isGalleryShellFile(rel) {
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out
}

func scanFileBaseControlPrimitives(f productionFile, uiPkg string) baseControlReuseBudget {
	var b baseControlReuseBudget
	if f.info != nil {
		ast.Inspect(f.file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			obj := f.info.Uses[id]
			if obj == nil || obj.Pkg() == nil {
				return true
			}
			switch sym := obj.(type) {
			case *types.Func:
				sig, ok := sym.Type().(*types.Signature)
				if !ok || sig.Recv() != nil {
					return true
				}
				recordPrimitiveRef(&b, sym.Pkg().Path(), sym.Name(), uiPkg)
			case *types.Const:
				recordRoleRef(&b, sym.Pkg().Path(), sym.Name(), uiPkg)
			}
			return true
		})
		return b
	}

	imports := maps.Collect(fileImports(f.file))
	dotUI, dotChoice := fileDotImports(f.file)
	scanSyntaxNode(f.file, imports, dotUI, dotChoice, uiPkg, &b)
	return b
}

func scanSyntaxNode(root ast.Node, imports map[string]string, dotUI, dotChoice bool, uiPkg string, b *baseControlReuseBudget) {
	if root == nil {
		return
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				if pkgPath, ok := imports[id.Name]; ok {
					recordPrimitiveRef(b, pkgPath, x.Sel.Name, uiPkg)
					recordRoleRef(b, pkgPath, x.Sel.Name, uiPkg)
					return false
				}
			}
			// Recurse into receiver expression x.X (e.g. ButtonBase(c).Role(...))
			// while skipping x.Sel so field/method names never collide with dot imports.
			scanSyntaxNode(x.X, imports, dotUI, dotChoice, uiPkg, b)
			return false
		case *ast.KeyValueExpr:
			// Struct field keys like Options{Button: ...} are not value references.
			scanSyntaxNode(x.Value, imports, dotUI, dotChoice, uiPkg, b)
			return false
		case *ast.Ident:
			before := *b
			if dotUI {
				recordPrimitiveRef(b, mygoUIImportPath, x.Name, uiPkg)
				recordRoleRef(b, mygoUIImportPath, x.Name, uiPkg)
			}
			if dotChoice && *b == before {
				recordPrimitiveRef(b, choiceInputImportPath, x.Name, uiPkg)
			}
		}
		return true
	})
}

func fileDotImports(file *ast.File) (dotUI, dotChoice bool) {
	for _, imp := range file.Imports {
		if imp.Name == nil || imp.Name.Name != "." {
			continue
		}
		pkgPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		switch pkgPath {
		case mygoUIImportPath:
			dotUI = true
		case choiceInputImportPath:
			dotChoice = true
		}
	}
	return dotUI, dotChoice
}

func recordPrimitiveRef(b *baseControlReuseBudget, pkgPath, name, uiPkg string) {
	switch pkgPath {
	case mygoUIImportPath:
		switch name {
		case "Button":
			b.rawButton++
		case "ButtonBase":
			if !buttonBaseOwners[uiPkg] {
				b.buttonBase++
			}
		case "TextInputBase", "TextInput", "TextAreaBase", "TextArea":
			if !rawTextInputOwners[uiPkg] {
				b.rawTextInput++
			}
		case "CheckboxBase", "SwitchBase", "ToggleBase", "RadioBase",
			"Checkbox", "Switch", "Toggle", "Radio":
			if !rawChoiceOwners[uiPkg] {
				b.rawChoice++
			}
		}
	case choiceInputImportPath:
		switch name {
		case "Checkbox", "CheckboxState", "Switch", "Toggle", "Radio":
			if !rawChoiceOwners[uiPkg] {
				b.rawChoice++
			}
		}
	}
}

func recordRoleRef(b *baseControlReuseBudget, pkgPath, name, uiPkg string) {
	if pkgPath != mygoUIImportPath || rawChoiceOwners[uiPkg] {
		return
	}
	switch name {
	case "RoleCheckBox", "RoleSwitch", "RoleRadio", "RoleToggleButton":
		b.rawChoice++
	}
}

func checkGalleryUsageSnippets(file *ast.File) []string {
	var errs []string
	ast.Inspect(file, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		keyLit, ok := kv.Key.(*ast.BasicLit)
		if !ok || keyLit.Kind != token.STRING {
			return true
		}
		valLit, ok := kv.Value.(*ast.BasicLit)
		if !ok || valLit.Kind != token.STRING {
			return true
		}
		key, err1 := strconv.Unquote(keyLit.Value)
		snippet, err2 := strconv.Unquote(valLit.Value)
		if err1 != nil || err2 != nil {
			return true
		}
		if got := scanUsageSnippet(snippet); got != (baseControlReuseBudget{}) {
			errs = append(errs, fmt.Sprintf("internal/gallery/browser_usage.go[%q]: usage snippet references raw native control primitives %+v; show public ui/* base controls instead", key, got))
		}
		return true
	})
	return errs
}

func scanUsageSnippet(snippet string) baseControlReuseBudget {
	wrapped := "package snippet\nimport (\n\tui \"" + mygoUIImportPath + "\"\n\tchoiceinput \"" + choiceInputImportPath + "\"\n)\nfunc _() {\n" + snippet + "\n}\n"
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, "snippet.go", wrapped, 0)
	if err != nil {
		// Some snippets are single expressions (e.g. a call without a trailing statement).
		wrapped = "package snippet\nimport (\n\tui \"" + mygoUIImportPath + "\"\n\tchoiceinput \"" + choiceInputImportPath + "\"\n)\nvar _ = (\n" + snippet + "\n)\n"
		parsed, err = parser.ParseFile(fset, "snippet.go", wrapped, 0)
		if err != nil {
			return baseControlReuseBudget{}
		}
	}
	return scanFileBaseControlPrimitives(productionFile{file: parsed}, "")
}

func checkBaseControlReuseBudgets(actual, budgets map[string]baseControlReuseBudget) []string {
	var errs []string
	checkMetric := func(pkg, name string, got, limit int, hint string) {
		if got > limit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: %s = %d exceeds base-control reuse ceiling %d; %s (if this is a verified structural container or trigger, document it beside the call and update baseControlReuseBudgets)",
				pkg, name, got, limit, hint))
		} else if got < limit {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: %s dropped to %d (ceiling %d); lower baseControlReuseBudgets[%q].%s to %d so reclaimed budget cannot be re-spent",
				pkg, name, got, limit, pkg, name, got))
		}
	}

	pkgs := make([]string, 0, len(actual))
	for pkg := range actual {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		got := actual[pkg]
		limit := budgets[pkg]
		if got.rawButton > 0 {
			errs = append(errs, fmt.Sprintf(
				"ui/%s: rawButton = %d; ui.Button is permanently disallowed outside tests (use button.Button or button.IconButton instead)",
				pkg, got.rawButton))
		}
		checkMetric(pkg, "buttonBase", got.buttonBase, limit.buttonBase, "reuse or extend ui/button instead of hand-drawing ui.ButtonBase")
		checkMetric(pkg, "rawTextInput", got.rawTextInput, limit.rawTextInput, "reuse ui/input or ui/textarea instead of raw native editors")
		checkMetric(pkg, "rawChoice", got.rawChoice, limit.rawChoice, "reuse ui/checkbox, ui/toggle, ui/segmented, or internal/uishared/choiceface instead of raw choice primitives")
	}

	budgetKeys := make([]string, 0, len(budgets))
	for pkg := range budgets {
		budgetKeys = append(budgetKeys, pkg)
	}
	sort.Strings(budgetKeys)
	for _, pkg := range budgetKeys {
		limit := budgets[pkg]
		if limit.rawButton != 0 {
			errs = append(errs, fmt.Sprintf("ui/%s: baseControlReuseBudgets.rawButton must always be 0 (got %d)", pkg, limit.rawButton))
		}
		if limit == (baseControlReuseBudget{}) {
			errs = append(errs, fmt.Sprintf("ui/%s: baseControlReuseBudgets entry is all zero; remove it", pkg))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("ui/%s: stale baseControlReuseBudgets entry (package removed or reached zero); remove it", pkg))
		}
	}
	return errs
}

// TestBaseControlReuseScannerAndChecker verifies AST detection (aliased imports,
// dot imports, function values, callbacks, generic instantiations, native choice
// constructors, usage snippets, shell file family matching) and downward-only /
// anti-stale budget enforcement.
func TestBaseControlReuseScannerAndChecker(t *testing.T) {
	const aliasedSrc = `package sample

import (
	myui "github.com/egoist/mygo/ui"
	ci "github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
)

func pass(fn any) {}

func build(c *myui.Context, text *string, on *bool, sel *int) {
	_ = myui.Button(c, "Legacy")
	_ = myui.ButtonBase(c).Role(myui.RoleCheckBox)
	makeField := myui.TextInputBase
	_ = makeField(c, text)
	pass(myui.TextArea)
	_ = myui.ToggleBase(c, on)
	_ = myui.RadioBase(c, sel, 1)
	_ = ci.Switch(c, on, false)
	_ = ci.CheckboxState(c, nil, false)
	_ = ci.Radio[int](c, sel, 1, false)
}
`
	fset := token.NewFileSet()
	aliasedFile, err := parser.ParseFile(fset, "sample.go", aliasedSrc, 0)
	if err != nil {
		t.Fatalf("parse aliased fixture: %v", err)
	}

	got := scanFileBaseControlPrimitives(productionFile{file: aliasedFile}, "sample")
	want := baseControlReuseBudget{rawButton: 1, buttonBase: 1, rawTextInput: 2, rawChoice: 6}
	if got != want {
		t.Fatalf("scanFileBaseControlPrimitives(sample) = %+v, want %+v", got, want)
	}
	// Owning packages exempt their own native primitive while still rejecting ui.Button.
	if gotBtn := scanFileBaseControlPrimitives(productionFile{file: aliasedFile}, "button"); gotBtn != (baseControlReuseBudget{rawButton: 1, rawTextInput: 2}) {
		t.Fatalf("scanFileBaseControlPrimitives(button) = %+v, want rawButton=1 rawTextInput=2", gotBtn)
	}
	if gotInp := scanFileBaseControlPrimitives(productionFile{file: aliasedFile}, "input"); gotInp != (baseControlReuseBudget{rawButton: 1, buttonBase: 1, rawChoice: 6}) {
		t.Fatalf("scanFileBaseControlPrimitives(input) = %+v, want rawButton=1 buttonBase=1 rawChoice=6", gotInp)
	}

	// Dot-imported constructors and role constants must still be detected cleanly.
	const dotSrc = `package dotsample

import (
	. "github.com/egoist/mygo/ui"
	. "github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
)

func build(c *Context, sel *int) {
	_ = ButtonBase(c).Role(RoleToggleButton)
	_ = Radio[int](c, sel, 1, false)
}
`
	dotFile, err := parser.ParseFile(fset, "dotsample.go", dotSrc, 0)
	if err != nil {
		t.Fatalf("parse dot fixture: %v", err)
	}
	if gotDot := scanFileBaseControlPrimitives(productionFile{file: dotFile}, "dotsample"); gotDot != (baseControlReuseBudget{buttonBase: 1, rawChoice: 2}) {
		t.Fatalf("scanFileBaseControlPrimitives(dot) = %+v, want buttonBase=1 rawChoice=2", gotDot)
	}

	// Gallery shell family matcher must cover split shell files and exclude tests.
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"internal/gallery/browser.go", true},
		{"internal/gallery/browser_document.go", true},
		{"internal/gallery/shell_layout.go", true},
		{"internal/gallery/shell_layout_toolbar.go", true},
		{"internal/gallery/settings_primitives.go", true},
		{"internal/gallery/settings_primitives_extra.go", true},
		{"internal/gallery/shell_layout_lifetime_test.go", false},
		{"internal/gallery/button.go", false},
	} {
		if got := isGalleryShellFile(tc.path); got != tc.want {
			t.Errorf("isGalleryShellFile(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}

	// Usage snippet checker must reject legacy raw primitives (former surface snippet regression).
	legacySurface := `c.Key("draft")
input.StyleInput(c, ui.TextInput(c, &state.Draft)).Label("Note")`
	if got := scanUsageSnippet(legacySurface); got.rawTextInput != 1 {
		t.Fatalf("scanUsageSnippet(legacySurface) = %+v, want rawTextInput=1", got)
	}
	cleanSurface := `c.Key("draft")
input.Input(c, &state.Draft, input.Options{Label: "Note"})`
	if got := scanUsageSnippet(cleanSurface); got != (baseControlReuseBudget{}) {
		t.Fatalf("scanUsageSnippet(cleanSurface) = %+v, want zero", got)
	}

	// Hard-locked rawButton=0 must fail even when a caller attempts to add a budget entry.
	errs := checkBaseControlReuseBudgets(
		map[string]baseControlReuseBudget{
			"newpkg":    {buttonBase: 1},
			"shrunk":    {buttonBase: 1},
			"rawbutton": {rawButton: 1},
		},
		map[string]baseControlReuseBudget{
			"shrunk":    {buttonBase: 2},
			"rawbutton": {rawButton: 1},
			"stale":     {rawTextInput: 1},
			"zeroed":    {},
		},
	)
	if len(errs) != 6 {
		t.Fatalf("checkBaseControlReuseBudgets returned %d errors (%v), want 6", len(errs), errs)
	}
}
