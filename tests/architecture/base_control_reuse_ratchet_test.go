package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"iter"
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
//   - rawButton:    native styled buttons (hard-locked to 0 everywhere)
//   - buttonBase:   references to ui.ButtonBase outside ui/button (structural
//     rows, cells, triggers, and bespoke geometric surfaces only)
//   - rawTextInput: signal- and buffer-backed native editors outside
//     ui/input and ui/textarea
//   - rawChoice: native choice controls, choiceinput helpers and choice
//     roles outside their owning packages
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
	"calendar":           {buttonBase: 1},                  // date grid cells
	"card":               {buttonBase: 1},                  // collapsible tool-call summary header target
	"codeblock":          {rawChoice: 1},                   // KeepFocus compact reader checkbox helper
	"colorpicker":        {buttonBase: 2},                  // swatch trigger and palette color tiles
	"commandpalette":     {buttonBase: 1},                  // option list row container
	"x/composer":         {buttonBase: 5, rawChoice: 3},    // structural rows/cards; permission radio tile, shared speed pill switch, and shared scope checkbox row
	"dropzone":           {buttonBase: 1},                  // full-surface drag-and-drop prompt container
	"editabletext":       {rawTextInput: 2},                // inline click-to-edit single/multiline host
	"filter":             {buttonBase: 1},                  // click-menu option row container
	"heatmap":            {buttonBase: 1},                  // calendar heatmap grid cell
	"iconpicker":         {buttonBase: 1},                  // icon grid cell
	"imageviewer":        {buttonBase: 1},                  // image thumbnail tile
	"list":               {buttonBase: 1},                  // selectable list row container
	"messagenav":         {buttonBase: 2},                  // directory and rail row targets
	"x/meter":            {buttonBase: 2, rawChoice: 1},    // category read row, disclosure and shared inspection toggle
	"notificationcenter": {buttonBase: 2},                  // animated vector bell trigger and disclosure row (StyleFace)
	"numberinput":        {buttonBase: 1},                  // numeric scrubbing display slot inside NumberInput
	"picker":             {buttonBase: 3},                  // popup search and tree dropdown triggers
	"x/quotapool":        {buttonBase: 2},                  // circular water pool surface and rail scroll capsule
	"recorder":           {buttonBase: 2},                  // animated anchor and inline recording controls
	"reorderlist":        {buttonBase: 1},                  // drag-handle grip target
	"scrollprogress":     {buttonBase: 1},                  // circular scroll-to-top ring control
	"x/sidebar":          {buttonBase: 2},                  // action row and workspace tree row
	"slider":             {buttonBase: 1},                  // reasoning scale tick anchor
	"split":              {buttonBase: 1},                  // native window caption control buttons
	"spoiler":            {buttonBase: 1},                  // click-to-reveal masked text span
	"tableofcontents":    {buttonBase: 1},                  // outline navigation item row
	"tag":                {buttonBase: 2, rawChoice: 1},    // close target, animated pill and checkable tag
	"taginput":           {buttonBase: 1, rawTextInput: 1}, // embedded tag chip-bar container and inline draft input
	"x/taskcard":         {buttonBase: 1},                  // collapsible card disclosure header
	"terrain":            {buttonBase: 1},                  // interactive 3D terrain canvas surface
	"toggle":             {buttonBase: 1},                  // busy switch hit-target overlay
	"toolbar":            {buttonBase: 1, rawChoice: 2},    // roving inline action item and compact choiceface switch/toggle
}

var (
	buttonBaseOwners = map[string]bool{
		"button":       true,
		"holdbutton":   true,
		"pixelbutton":  true,
		"undobutton":   true,
		"x/sendbutton": true,
	}
	rawTextInputOwners = map[string]bool{
		"codeinput":   true,
		"floatinput":  true,
		"input":       true,
		"numberinput": true,
		"textarea":    true,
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
	const usagePath = "internal/gallery/browser_usage.go"
	usageFile := files[usagePath].file

	for filename, f := range files {
		switch {
		case isPublicRelPath(filename):
			ns, rel, _ := trimPublicRelPath(filename)
			pkg := path.Dir(rel)
			if ns == "ui" && (pkg == "theme" || pkg == "motion" || pkg == "icons" || pkg == "icons/brands") {
				continue
			}
			key := pkg
			if ns != "ui" {
				key = ns + "/" + pkg
			}
			got := scanFileBaseControlPrimitives(f, key)
			sum := uiActual[key]
			sum.rawButton += got.rawButton
			sum.buttonBase += got.buttonBase
			sum.rawTextInput += got.rawTextInput
			sum.rawChoice += got.rawChoice
			uiActual[key] = sum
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
		if _, checked := files[rel]; checked {
			continue
		}
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, filepath.Join("../..", filepath.FromSlash(rel)), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		if rel == usagePath {
			usageFile = parsed
		}
		if got := scanFileBaseControlPrimitives(productionFile{file: parsed}, ""); got != (baseControlReuseBudget{}) {
			t.Errorf("%s: direct native control primitives %+v must be zero in gallery shell; compose public ui/* components instead", rel, got)
		}
	}

	// Check displayed Go usage snippets in internal/gallery/browser_usage.go so
	// documented examples never regress back to legacy raw control primitives.
	if usageFile == nil {
		t.Fatal("missing internal/gallery/browser_usage.go in production files")
	}
	for _, msg := range checkGalleryUsageSnippets(usageFile) {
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

// Only unresolved identifiers can refer to dot imports. Method declarations
// may also have a nil Obj, and struct literal keys are not imported names.
func controlReferences(file *ast.File) iter.Seq[ast.Expr] {
	return func(yield func(ast.Expr) bool) {
		unresolved := make(map[*ast.Ident]bool, len(file.Unresolved))
		for _, id := range file.Unresolved {
			unresolved[id] = true
		}
		for ref := range referenceExpressions(file) {
			if id, ok := ref.(*ast.Ident); ok && !unresolved[id] {
				continue
			}
			if !yield(ref) {
				return
			}
		}
	}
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

	imports := f.importNames()
	for ref := range controlReferences(f.file) {
		if name := syntaxImportMember(ref, imports, mygoUIImportPath); name != "" {
			recordPrimitiveRef(&b, mygoUIImportPath, name, uiPkg)
			recordRoleRef(&b, mygoUIImportPath, name, uiPkg)
		} else if name := syntaxImportMember(ref, imports, choiceInputImportPath); name != "" {
			recordPrimitiveRef(&b, choiceInputImportPath, name, uiPkg)
		}
	}
	return b
}

func recordPrimitiveRef(b *baseControlReuseBudget, pkgPath, name, uiPkg string) {
	switch pkgPath {
	case mygoUIImportPath:
		switch name {
		case "Button", "PrimaryButton", "SplitButton", "PrimarySplitButton", "MenuButton", "PopoverMenuButton":
			b.rawButton++
		case "ButtonBase":
			if !buttonBaseOwners[uiPkg] {
				b.buttonBase++
			}
		case "TextInputBase", "TextInput", "TextInputBuffer", "TextInputBufferBase",
			"TextAreaBase", "TextArea", "TextAreaBuffer", "TextAreaBufferBase",
			"SearchField", "Autocomplete", "Combobox":
			if !rawTextInputOwners[uiPkg] {
				b.rawTextInput++
			}
		case "CheckboxBase", "SwitchBase", "ToggleBase", "RadioBase",
			"Checkbox", "CheckboxState", "CheckboxStateBase", "Switch", "Toggle", "Radio", "Segmented", "SegmentedBase":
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
		label := formatPublicPkgKey(pkg)
		if got > limit {
			errs = append(errs, fmt.Sprintf(
				"%s: %s = %d exceeds base-control reuse ceiling %d; %s",
				label, name, got, limit, hint))
		} else if got < limit {
			errs = append(errs, fmt.Sprintf(
				"%s: %s dropped to %d (ceiling %d); lower baseControlReuseBudgets[%q].%s to %d so reclaimed budget cannot be re-spent",
				label, name, got, limit, pkg, name, got))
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
				"%s: rawButton = %d; native styled buttons are permanently disallowed outside tests (use button.Button or button.IconButton instead)",
				formatPublicPkgKey(pkg), got.rawButton))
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
		label := formatPublicPkgKey(pkg)
		if limit.rawButton != 0 {
			errs = append(errs, fmt.Sprintf("%s: baseControlReuseBudgets.rawButton must always be 0 (got %d)", label, limit.rawButton))
		}
		if limit == (baseControlReuseBudget{}) {
			errs = append(errs, fmt.Sprintf("%s: baseControlReuseBudgets entry is all zero; remove it", label))
			continue
		}
		if _, ok := actual[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("%s: stale baseControlReuseBudgets entry (package removed or reached zero); remove it", label))
		}
	}
	return errs
}

// TestBaseControlReuseScannerAndChecker verifies AST detection (aliased imports,
// dot imports, function values, callbacks, generic instantiations, native choice
// constructors, usage snippets, shell file family matching) and downward-only /
// anti-stale budget enforcement.
func TestBaseControlReuseScannerAndChecker(t *testing.T) {
	fixtureTracks(t, `import (
	myui "github.com/egoist/mygo/ui"
	ci "github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
)

func pass(fn any) {}

func build(text *myui.Signal[string], on *myui.Signal[bool], sel *myui.Signal[int]) {
	_ = myui.Button("Save")
	_ = myui.ButtonBase().Role(myui.RoleCheckBox)
	makeField := myui.TextInputBase
	_ = makeField(text)
	pass(myui.TextArea)
	_ = myui.ToggleBase(on)
	_ = myui.RadioBase(sel, 1)
	_ = ci.Switch(on, nil)
	_ = ci.CheckboxState(nil, nil)
	_ = ci.Radio[int](sel, 1, nil)
}`, func(t *testing.T, f productionFile) {
		for pkg, want := range map[string]baseControlReuseBudget{
			"sample": {rawButton: 1, buttonBase: 1, rawTextInput: 2, rawChoice: 6},
			"button": {rawButton: 1, rawTextInput: 2},
			"input":  {rawButton: 1, buttonBase: 1, rawChoice: 6},
		} {
			if got := scanFileBaseControlPrimitives(f, pkg); got != want {
				t.Errorf("scan(%s) = %+v, want %+v", pkg, got, want)
			}
		}
	})

	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
type custom struct{}
func (custom) ButtonBase(){}
func build(sel *Signal[int]) {
	_ = ButtonBase().Role(RoleToggleButton)
	_ = Radio[int](sel, 1, "One")
	ButtonBase := func(){}
	ButtonBase()
}`, func(t *testing.T, f productionFile) {
		if got := scanFileBaseControlPrimitives(f, "sample"); got != (baseControlReuseBudget{buttonBase: 1, rawChoice: 2}) {
			t.Errorf("dot import = %+v", got)
		}
	})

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
	rawSurface := `input.StyleInput(ui.TextInput(state.Draft)).Label("Note")`
	if got := scanUsageSnippet(rawSurface); got.rawTextInput != 1 {
		t.Fatalf("scanUsageSnippet(rawSurface) = %+v, want rawTextInput=1", got)
	}
	cleanSurface := `input.Input(state.Draft, input.Options{Label: "Note"})`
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

func TestBaseControlReuseReactiveControls(t *testing.T) {
	fixtureTracks(t, `import (
		sdk "github.com/egoist/mygo/ui"
		. "github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
		"github.com/mira-lake/mila-ui/ui/button"
		"github.com/mira-lake/mila-ui/ui/input"
	)
	func build() {
		_ = sdk.PrimaryButton[string]
		_ = sdk.SplitButton
		_ = sdk.PrimarySplitButton
		_ = sdk.MenuButton
		_ = sdk.PopoverMenuButton
		_ = button.StyleButton(sdk.ButtonBase(), button.Style{})
		_ = input.StyleInput(sdk.TextInputBufferBase(nil))
		_ = sdk.TextInputBuffer
		_ = sdk.TextAreaBuffer
		_ = sdk.TextAreaBufferBase
		_ = sdk.SearchField
		_ = sdk.Autocomplete[[]string]
		_ = sdk.Combobox[[]string]
		_ = sdk.CheckboxState
		_ = sdk.CheckboxStateBase
		_ = sdk.SegmentedBase
		_ = sdk.Segmented
		_ = Radio[int]
	}`, func(t *testing.T, f productionFile) {
		want := baseControlReuseBudget{rawButton: 5, buttonBase: 1, rawTextInput: 7, rawChoice: 5}
		if got := scanFileBaseControlPrimitives(f, ""); got != want {
			t.Errorf("scan = %+v, want %+v", got, want)
		}
	})
	fixtureTracks(t, `import (
		ui "github.com/mira-lake/mila-ui/ui/button"
		"github.com/mira-lake/mila-ui/ui/input"
		"github.com/mira-lake/mila-ui/ui/textarea"
		"github.com/mira-lake/mila-ui/ui/checkbox"
		"github.com/mira-lake/mila-ui/ui/toggle"
	)
	func build() {
		ui.Button("Save", ui.Options{})
		input.Input(nil, input.Options{})
		textarea.TextArea(nil, textarea.Options{})
		checkbox.Checkbox(nil, checkbox.Options{})
		toggle.Switch(nil, toggle.SwitchOptions{})
	}`, func(t *testing.T, f productionFile) {
		if got := scanFileBaseControlPrimitives(f, ""); got != (baseControlReuseBudget{}) {
			t.Errorf("public controls counted as native primitives: %+v", got)
		}
	})
}
