package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// memoryImporter type-checks self-contained in-memory test packages without
// invoking `go list` for fast, deterministic unit tests.
type memoryImporter struct {
	pkgs map[string]*types.Package
	std  types.Importer
}

func (m *memoryImporter) Import(importPath string) (*types.Package, error) {
	if pkg, ok := m.pkgs[importPath]; ok {
		return pkg, nil
	}
	return m.std.Import(importPath)
}

type memPkgSpec struct {
	importPath string
	files      map[string]string
}

func buildMemoryFiles(t *testing.T, specs []memPkgSpec, targetPkg, targetRel string, isTest bool) *loadedFile {
	t.Helper()
	imp := &memoryImporter{
		pkgs: make(map[string]*types.Package),
		std:  importer.Default(),
	}

	var target *loadedFile
	for _, spec := range specs {
		fset := token.NewFileSet()
		info := newTypeInfo()
		var parsed []*ast.File
		var names []string
		var sources [][]byte
		for name, src := range spec.files {
			f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse %s/%s: %v", spec.importPath, name, err)
			}
			parsed = append(parsed, f)
			names = append(names, name)
			sources = append(sources, []byte(src))
		}
		conf := types.Config{
			Importer: imp,
			Error:    func(error) {},
		}
		pkg, _ := conf.Check(spec.importPath, fset, parsed, info)
		if pkg != nil {
			imp.pkgs[spec.importPath] = pkg
		}
		if spec.importPath == targetPkg {
			for i, name := range names {
				if name == filepath.Base(targetRel) {
					target = &loadedFile{
						Path:    targetRel,
						RelPath: targetRel,
						PkgPath: spec.importPath,
						IsTest:  isTest,
						Src:     sources[i],
						Fset:    fset,
						File:    parsed[i],
						Info:    info,
						Imports: fileImportMap(parsed[i]),
					}
				}
			}
		}
	}
	if target == nil {
		t.Fatalf("target file %s in %s not found", targetRel, targetPkg)
	}
	return target
}

func baseStubPackages() []memPkgSpec {
	return []memPkgSpec{
		{
			importPath: mygoUIImport,
			files: map[string]string{
				"ui.go": `package ui
type Element interface {
	Disabled(any) Element
	Tooltip(any) Element
}
type SVG struct{}
func Plus() *SVG { return nil }
type Signal[T any] struct{}
func (s *Signal[T]) Get() T { var z T; return z }
type TesterOptions struct { ReduceMotion bool }
type Preferences struct { ReduceMotion bool }
func NewTesterWith(fn func(), opts TesterOptions) {}
`,
			},
		},
		{
			importPath: milaPropImport,
			files: map[string]string{
				"prop.go": `package prop
type Text = func() string
type Bool = func() bool
func Str(s string) Text { return func() string { return s } }
func True() bool { return true }
func False() bool { return false }
func Flag(v bool) Bool { return func() bool { return v } }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/theme",
			files: map[string]string{
				"theme.go": `package theme
type AppearanceOptions struct {
	LightPreset  string
	ReduceMotion bool
}
type Appearance struct { ReduceMotion bool }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/motion",
			files: map[string]string{
				"policy.go": `package motion
type Policy struct { ReduceMotion bool }
func Reduced(local bool, fn func() bool) func() bool { return nil }
`,
			},
		},
		{
			importPath: milaModulePath + "/internal/uikernel/demo",
			files: map[string]string{
				"kernel.go": `package demo
type KernelInput struct { ReduceMotion bool }
`,
			},
		},
		{
			importPath: milaModulePath + "/internal/uishared/i18n",
			files: map[string]string{
				"i18n.go": `package i18n
type Catalog struct{}
func (Catalog) Format(key string, args map[string]any) string { return key }
func T(key string) string { return key }
func TextFor(locale, key string, args map[string]any) string { return key }
`,
			},
		},
		{
			importPath: milaModulePath + "/tests/internal/testkit",
			files: map[string]string{
				"testkit.go": `package testkit
type Option func()
type Harness struct{}
func New(t any, build func(), opts ...Option) *Harness { return &Harness{} }
func WithReduceMotion(v bool) Option { return nil }
func WithAppearanceOptions(opts any) Option { return nil }
func WithSize(w, h int) Option { return nil }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/button",
			files: map[string]string{
				"button.go": `package button
import "github.com/egoist/mygo/ui"
type Style struct {
	Disabled     bool
	DisabledFunc func() bool
}
type Options struct {
	Style            Style
	Label            string
	LabelFunc        func() string
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	Tooltip          string
	TooltipFunc      func() string
	Busy             bool
	BusyFunc         func() bool
	Variant          string
	VariantFunc      func() string
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnClick          func()
	OnClickFunc      func() func()
	State            *State
	StateFunc        func() *State
}
type State struct{}
type SplitParts struct{}
func Button(label string, o Options) ui.Element { return nil }
func SplitButton(label string, o Options) (ui.Element, *SplitParts) { return nil, nil }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/menu",
			files: map[string]string{
				"menu.go": `package menu
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)
type Item struct {
	Label        string
	Disabled     bool
	DisabledFunc func() bool
}
type Options struct {
	Trigger button.Options
	Items   []Item
}
func Menu(o Options) ui.Element { return nil }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/badge",
			files: map[string]string{
				"badge.go": `package badge
import "github.com/egoist/mygo/ui"
type Options struct { Text string }
type OptionsValue interface { Options | func() Options | *ui.Signal[Options] }
func Badge[V OptionsValue](o V) ui.Element { return nil }
`,
			},
		},
		{
			importPath: milaModulePath + "/ui/sidebar",
			files: map[string]string{
				"sidebar.go": `package sidebar
import "github.com/egoist/mygo/ui"
type Options struct { Label string }
func Sidebar(o Options) ui.Element { return nil }
func SidebarFunc(fn func() Options) ui.Element { return nil }
`,
			},
		},
	}
}

func TestPassReduceMotionPreservesAllowlistAndHoistsTestkit(t *testing.T) {
	testSrc := `package button_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/demo"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAllowlistAndHoist(t any) {
	_ = ui.TesterOptions{ReduceMotion: true}
	_ = ui.Preferences{ReduceMotion: true}
	_ = theme.AppearanceOptions{ReduceMotion: true}
	_ = motion.Policy{ReduceMotion: true}
	_ = demo.KernelInput{ReduceMotion: true}

	_ = testkit.New(t, func() {
		button.Button("Save", button.Options{
			Label:        "Save",
			ReduceMotion: true,
		})
	}, testkit.WithSize(400, 300))
}

func TestDynamicReduceMotionFlagged(t any) {
	dyn := func() bool { return true }
	_ = testkit.New(t, func() {
		button.Button("Spin", button.Options{
			ReduceMotionFunc: dyn,
		})
	})
}
`
	specs := append(baseStubPackages(), memPkgSpec{
		importPath: milaModulePath + "/tests/button_test",
		files:      map[string]string{"button_test.go": testSrc},
	})
	f := buildMemoryFiles(t, specs, milaModulePath+"/tests/button_test", "tests/button/button_test.go", true)
	report := &MigrationReport{}
	edits, err := runPassReduceMotion(f, nil, report)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := applyEdits(f.Src, edits)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	// Allowlisted structs MUST keep ReduceMotion: true intact.
	for _, preserved := range []string{
		"ui.TesterOptions{ReduceMotion: true}",
		"ui.Preferences{ReduceMotion: true}",
		"theme.AppearanceOptions{ReduceMotion: true}",
		"motion.Policy{ReduceMotion: true}",
		"demo.KernelInput{ReduceMotion: true}",
	} {
		if !strings.Contains(got, preserved) {
			t.Errorf("expected allowlisted literal %q to be preserved; got:\n%s", preserved, got)
		}
	}

	// Pure-true test scope MUST hoist testkit.WithReduceMotion(true).
	if !strings.Contains(got, "testkit.WithSize(400, 300), testkit.WithReduceMotion(true)") {
		t.Errorf("expected testkit.WithReduceMotion(true) hoisted onto testkit.New; got:\n%s", got)
	}
	// Dynamic ReduceMotionFunc MUST be left intact and flagged for manual migration.
	if !strings.Contains(got, "ReduceMotionFunc: dyn") {
		t.Errorf("expected dynamic ReduceMotionFunc to be preserved for manual review; got:\n%s", got)
	}

	// Dynamic scope MUST NOT get WithReduceMotion(true) hoisted and MUST emit report item.
	if strings.Count(got, "WithReduceMotion(true)") != 1 {
		t.Errorf("expected exactly 1 WithReduceMotion(true) hoist, got %d:\n%s", strings.Count(got, "WithReduceMotion(true)"), got)
	}
	if len(report.Items) != 1 || report.Items[0].Kind != "dynamic-or-mixed-reduce-motion" {
		t.Errorf("expected 1 dynamic-or-mixed-reduce-motion report item, got %+v", report.Items)
	}

	// Idempotency check: second run must produce zero edits.
	specs2 := append(baseStubPackages(), memPkgSpec{
		importPath: milaModulePath + "/tests/button_test",
		files:      map[string]string{"button_test.go": got},
	})
	f2 := buildMemoryFiles(t, specs2, milaModulePath+"/tests/button_test", "tests/button/button_test.go", true)
	edits2, err := runPassReduceMotion(f2, nil, &MigrationReport{})
	if err != nil {
		t.Fatal(err)
	}
	if len(edits2) != 0 {
		t.Errorf("expected idempotent 2nd pass with 0 edits, got %d edits", len(edits2))
	}
}

func TestPassDisabledRespectsSliceItemsNestedOptionsAndDirectCalls(t *testing.T) {
	src := `package sample

import (
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func Demo(fn func() bool, dis bool) {
	// 1. Direct call sites (lift to .Disabled(...)).
	_ = button.Button("Save", button.Options{Label: "Save", Disabled: true})
	_ = button.Button("Run", button.Options{DisabledFunc: fn})
	_ = button.Button("Enabled", button.Options{Disabled: false})
	_ = button.Button("Styled", button.Options{Style: button.Style{DisabledFunc: fn}})

	// 2. Single-use variable Options (safe to lift).
	single := button.Options{Label: "Once", Disabled: dis}
	_ = button.Button("Once", single)

	// 3. Reused variable Options (must NOT lift, must report).
	reused := button.Options{Disabled: true}
	_ = button.Button("A", reused)
	_ = button.Button("B", reused)

	// 4. Data-slice items: BOTH explicit and type-inferred (compLit.Type == nil) MUST stay fields!
	_ = []menu.Item{
		menu.Item{Label: "Explicit", Disabled: true},
		{Label: "Inferred", Disabled: true, DisabledFunc: fn},
	}

	// 5. Nested sub-widget Options (HAZARD: must NOT blindly lift onto menu.Menu!).
	_ = menu.Menu(menu.Options{
		Trigger: button.Options{DisabledFunc: fn},
	})
	_ = menu.Menu(menu.Options{
		Trigger: button.Options{Style: button.Style{DisabledFunc: fn}},
	})
}
`
	specs := append(baseStubPackages(), memPkgSpec{
		importPath: milaModulePath + "/internal/sample",
		files:      map[string]string{"sample.go": src},
	})
	f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
	report := &MigrationReport{}
	edits, err := runPassDisabled(f, nil, report)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := applyEdits(f.Src, edits)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	for _, want := range []string{
		`button.Button("Save", button.Options{Label: "Save"}).Disabled(true)`,
		`button.Button("Run", button.Options{}).Disabled(fn)`,
		`_ = button.Button("Enabled", button.Options{})`,
		`button.Button("Styled", button.Options{Style: button.Style{}}).Disabled(fn)`,
		`single := button.Options{Label: "Once"}`,
		`button.Button("Once", single).Disabled(dis)`,
		`menu.Item{Label: "Explicit", Disabled: true}`,
		`{Label: "Inferred", Disabled: true, DisabledFunc: fn}`,
		`Trigger: button.Options{DisabledFunc: fn}`,
		`Trigger: button.Options{Style: button.Style{DisabledFunc: fn}}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing expected snippet %q in output:\n%s", want, got)
		}
	}

	if strings.Contains(got, "menu.Menu(menu.Options{\n\t\tTrigger: button.Options{},\n\t}).Disabled") {
		t.Errorf("nested sub-widget Disabled was erroneously lifted onto menu.Menu:\n%s", got)
	}

	kinds := make(map[string]int)
	for _, item := range report.Items {
		kinds[item.Kind]++
	}
	if kinds["nested-subwidget-disabled"] != 2 {
		t.Errorf("expected 2 nested-subwidget-disabled report items, got %+v", report.Items)
	}
	if kinds["var-reused-options-disabled"] != 1 {
		t.Errorf("expected 1 var-reused-options-disabled report item, got %+v", report.Items)
	}
}

func TestPassPropHandlesStrFoldImportShadowAndPreservesI18nLive(t *testing.T) {
	schemaJSON := `{
		"github.com/mira-lake/mila-ui/ui/button.Options": {
			"Label":   {"action": "prop.Text", "merge_from": "LabelFunc"},
			"Busy":    {"action": "prop.Bool", "merge_from": "BusyFunc"},
			"Tooltip": {"action": "chain", "method": "Tooltip", "merge_from": "TooltipFunc"},
			"Variant": {"action": "static", "drop_twin": "VariantFunc"}
		}
	}`
	schema, err := ParseDispositionSchema([]byte(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}

	src := `package sample

import (
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
)

func Demo(liveLabel func() string, isBusy bool, liveVariant func() string) {
	prop := "shadowed local variable"
	_ = prop
	_ = button.Button("Go", button.Options{
		Label:       "Save",
		Busy:        true,
		Tooltip:     "Commit changes",
		VariantFunc: liveVariant,
	})
	_ = button.Button("Live", button.Options{
		LabelFunc: liveLabel,
		Busy:      isBusy,
	})
	_ = button.Button("Empty", button.Options{
		Label: "",
		Busy:  false,
	})
	_ = button.Button("L10nA", button.Options{
		Label: i18n.T("action.save"),
	})
	_ = button.Button("L10nB", button.Options{
		Label: i18n.TextFor("en", "action.save", nil),
	})
}
`
	specs := append(baseStubPackages(), memPkgSpec{
		importPath: milaModulePath + "/internal/sample",
		files:      map[string]string{"sample.go": src},
	})
	f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
	report := &MigrationReport{}
	edits, err := runPassProp(f, schema, report)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := applyEdits(f.Src, edits)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	// Local `prop` variable shadows package name -> must alias import as uiprop!
	for _, want := range []string{
		`uiprop "github.com/mira-lake/mila-ui/ui/prop"`,
		`Label:       uiprop.Str("Save")`,
		`Busy:        uiprop.True`,
		`.Tooltip("Commit changes")`,
		`Label: liveLabel`,
		`Busy:  uiprop.Flag(isBusy)`,
		`Label: i18n.T("action.save")`,
		`Label: i18n.TextFor("en", "action.save", nil)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing expected snippet %q in output:\n%s", want, got)
		}
	}

	// CRITICAL: i18n.T / i18n.TextFor MUST NEVER be wrapped in prop.Str(...)!
	if strings.Contains(got, "Str(i18n.") {
		t.Errorf("i18n call was erroneously wrapped in prop.Str:\n%s", got)
	}

	kinds := make(map[string]int)
	for _, item := range report.Items {
		kinds[item.Kind]++
	}
	if kinds["i18n-live-required"] != 2 {
		t.Errorf("expected 2 i18n-live-required report items, got %+v", report.Items)
	}
	if kinds["static-field-func-removed"] != 1 {
		t.Errorf("expected 1 static-field-func-removed report item, got %+v", report.Items)
	}
}

func TestPassDropFuncUnwrapsTrivialAndFlagsDynamicSwappers(t *testing.T) {
	schemaJSON := `{
		"structs": {
			"github.com/mira-lake/mila-ui/ui/button.Options": {
				"OnClickFunc": {"action": "delete", "base_field": "OnClick"},
				"StateFunc":   {"action": "delete", "base_field": "State"}
			}
		},
		"options_values": {
			"github.com/mira-lake/mila-ui/ui/badge.Badge": {
				"options_type": "github.com/mira-lake/mila-ui/ui/badge.Options"
			}
		},
		"func_constructors": {
			"github.com/mira-lake/mila-ui/ui/sidebar.SidebarFunc": {
				"target": "Sidebar"
			}
		}
	}`
	schema, err := ParseDispositionSchema([]byte(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}

	src := `package sample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func Demo(onClick func(), st *button.State, dynState func() *button.State, liveBadge *ui.Signal[badge.Options], liveSide func() sidebar.Options) {
	// Trivial constant-returning closures unwrap cleanly.
	_ = button.Button("A", button.Options{
		OnClickFunc: func() func() { return onClick },
		StateFunc:   func() *button.State { return st },
	})
	// Dynamic swapper flagged to report.
	_ = button.Button("B", button.Options{
		StateFunc: dynState,
	})
	// Explicit OptionsValue type arg stripped; dynamic Signal flagged.
	_ = badge.Badge[badge.Options](badge.Options{Text: "New"})
	_ = badge.Badge(liveBadge)
	// Trivial SidebarFunc unwrapped; dynamic SidebarFunc flagged.
	_ = sidebar.SidebarFunc(func() sidebar.Options { return sidebar.Options{Label: "Nav"} })
	_ = sidebar.SidebarFunc(liveSide)
}
`
	specs := append(baseStubPackages(), memPkgSpec{
		importPath: milaModulePath + "/internal/sample",
		files:      map[string]string{"sample.go": src},
	})
	f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
	report := &MigrationReport{}
	edits, err := runPassDropFunc(f, schema, report)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := applyEdits(f.Src, edits)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	for _, want := range []string{
		`OnClick: onClick`,
		`State:   st`,
		`StateFunc: dynState`,
		`_ = badge.Badge(badge.Options{Text: "New"})`,
		`_ = sidebar.Sidebar(sidebar.Options{Label: "Nav"})`,
		`_ = sidebar.SidebarFunc(liveSide)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing expected snippet %q in output:\n%s", want, got)
		}
	}

	kinds := make(map[string]int)
	for _, item := range report.Items {
		kinds[item.Kind]++
	}
	if kinds["dynamic-swapper-to-DynamicOn"] != 1 {
		t.Errorf("expected 1 dynamic-swapper-to-DynamicOn item, got %+v", report.Items)
	}
	if kinds["options-value-to-DynamicOn"] != 1 {
		t.Errorf("expected 1 options-value-to-DynamicOn item, got %+v", report.Items)
	}
	if kinds["func-constructor-to-DynamicOn"] != 1 {
		t.Errorf("expected 1 func-constructor-to-DynamicOn item, got %+v", report.Items)
	}
}

func TestLoaderEndToEndWithGoList(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]string{
		"go.mod": "module github.com/mira-lake/mila-ui\n\ngo 1.24\n",
		"ui/button/button.go": `package button
type Options struct {
	Label        string
	ReduceMotion bool
}
func Button(o Options) {}
`,
		"tests/internal/testkit/testkit.go": `package testkit
type Option func()
func New(t any, build func(), opts ...Option) {}
func WithReduceMotion(v bool) Option { return nil }
`,
		"tests/button/button_test.go": `package button_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestButton(t *testing.T) {
	testkit.New(t, func() {
		button.Button(button.Options{Label: "OK", ReduceMotion: true})
	})
}
`,
	}
	for rel, content := range files {
		full := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	report, err := runCodemod(tmp, []string{"./..."}, []string{"reduce-motion"}, nil, true)
	if err != nil {
		t.Fatalf("runCodemod failed: %v", err)
	}
	if report.FilesModified != 2 {
		t.Fatalf("expected 2 modified files (ui/button + tests/button), got %+v", report)
	}

	gotTest, err := os.ReadFile(filepath.Join(tmp, "tests/button/button_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotTest), "testkit.WithReduceMotion(true)") {
		t.Errorf("expected hoisted testkit.WithReduceMotion(true), got:\n%s", gotTest)
	}
	if strings.Contains(string(gotTest), "ReduceMotion: true") {
		t.Errorf("expected ReduceMotion: true stripped, got:\n%s", gotTest)
	}

	gotButton, err := os.ReadFile(filepath.Join(tmp, "ui/button/button.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotButton), "ReduceMotion") {
		t.Errorf("expected ReduceMotion field stripped from ui/button/button.go, got:\n%s", gotButton)
	}
}

func TestCodemodReviewRegressions(t *testing.T) {
	t.Run("disabled_rejects_tuple_and_preserves_dual_precedence", func(t *testing.T) {
		src := `package sample

import "github.com/mira-lake/mila-ui/ui/button"

func Demo(fn func() bool) {
	_, _ = button.SplitButton("Split", button.Options{Disabled: true})
	_ = button.Button("DualFunc", button.Options{Disabled: true, DisabledFunc: fn})
	_ = button.Button("DualLit", button.Options{Disabled: true, DisabledFunc: func() bool { return false }})
}
`
		specs := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/internal/sample",
			files:      map[string]string{"sample.go": src},
		})
		f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
		report := &MigrationReport{}
		edits, err := runPassDisabled(f, nil, report)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, err := applyEdits(f.Src, edits)
		if err != nil {
			t.Fatal(err)
		}
		got := string(gotBytes)
		if strings.Contains(got, ").Disabled(") && strings.Contains(got, "SplitButton") && strings.Contains(got, `SplitButton("Split", button.Options{}).Disabled`) {
			t.Fatalf("multi-return SplitButton must not receive chained .Disabled: %s", got)
		}
		if strings.Contains(got, "||") {
			t.Fatalf("dual Disabled + DisabledFunc must not synthesize OR: %s", got)
		}
		if !strings.Contains(got, `button.Button("DualFunc", button.Options{Disabled: true, DisabledFunc: fn})`) {
			t.Fatalf("ambiguous dual Disabled + non-literal DisabledFunc should stay intact for manual review; got:\n%s", got)
		}
		if !strings.Contains(got, `button.Button("DualLit", button.Options{}).Disabled(func() bool { return false })`) {
			t.Fatalf("provably non-nil DisabledFunc closure should take precedence over static Disabled; got:\n%s", got)
		}
	})

	t.Run("drop_func_never_unwraps_reactive_closure", func(t *testing.T) {
		schemaJSON := `{
			"func_constructors": {
				"github.com/mira-lake/mila-ui/ui/sidebar.SidebarFunc": {
					"target": "Sidebar"
				}
			}
		}`
		schema, err := ParseDispositionSchema([]byte(schemaJSON))
		if err != nil {
			t.Fatal(err)
		}
		src := `package sample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func Demo(title *ui.Signal[string]) {
	_ = sidebar.SidebarFunc(func() sidebar.Options { return sidebar.Options{Label: title.Get()} })
}
`
		specs := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/internal/sample",
			files:      map[string]string{"sample.go": src},
		})
		f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
		report := &MigrationReport{}
		edits, err := runPassDropFunc(f, schema, report)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, err := applyEdits(f.Src, edits)
		if err != nil {
			t.Fatal(err)
		}
		got := string(gotBytes)
		if !strings.Contains(got, "sidebar.SidebarFunc(func() sidebar.Options") {
			t.Fatalf("reactive .Get() closure must not be unwrapped out of SidebarFunc; got:\n%s", got)
		}
		if len(report.Items) != 1 || report.Items[0].Kind != "func-constructor-to-DynamicOn" {
			t.Fatalf("expected reactive closure to be reported as func-constructor-to-DynamicOn, got %+v", report.Items)
		}
	})

	t.Run("reduce_motion_requires_unique_hoist_and_checks_appearance_field", func(t *testing.T) {
		src := `package button_test

import (
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func NoHarness() {
	_ = button.Button("A", button.Options{ReduceMotion: true})
}

func ColorOnlyAppearance(t any) {
	_ = testkit.New(t, func() {
		button.Button("B", button.Options{ReduceMotion: true})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{LightPreset: "paper"}))
	_ = testkit.New(t, func() {
		button.Button("C", button.Options{})
	})
}
`
		specs := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/tests/button_test",
			files:      map[string]string{"button_test.go": src},
		})
		f := buildMemoryFiles(t, specs, milaModulePath+"/tests/button_test", "tests/button/button_test.go", true)
		report := &MigrationReport{}
		edits, err := runPassReduceMotion(f, nil, report)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, err := applyEdits(f.Src, edits)
		if err != nil {
			t.Fatal(err)
		}
		got := string(gotBytes)
		if !strings.Contains(got, `button.Button("A", button.Options{ReduceMotion: true})`) {
			t.Fatalf("ReduceMotion: true without harness must be preserved for manual review; got:\n%s", got)
		}
		if strings.Count(got, "testkit.WithReduceMotion(true)") != 1 {
			t.Fatalf("expected exactly 1 WithReduceMotion(true) on the enclosing harness only; got:\n%s", got)
		}
	})

	t.Run("prop_flags_catalog_format_and_dynamic_calls", func(t *testing.T) {
		schemaJSON := `{
			"github.com/mira-lake/mila-ui/ui/button.Options": {
				"Label":   {"action": "prop.Text"},
				"Tooltip": {"action": "chain", "method": "Tooltip"}
			}
		}`
		schema, err := ParseDispositionSchema([]byte(schemaJSON))
		if err != nil {
			t.Fatal(err)
		}
		src := `package sample

import (
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
)

func compute() string { return "dyn" }

func Demo(cat i18n.Catalog) {
	_ = button.Button("A", button.Options{Label: cat.Format("k", nil)})
	_ = button.Button("B", button.Options{Label: compute()})
}
`
		specs := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/internal/sample",
			files:      map[string]string{"sample.go": src},
		})
		f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
		report := &MigrationReport{}
		edits, err := runPassProp(f, schema, report)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, err := applyEdits(f.Src, edits)
		if err != nil {
			t.Fatal(err)
		}
		got := string(gotBytes)
		if strings.Contains(got, "prop.Str(") {
			t.Fatalf("i18n.Catalog.Format and dynamic calls must not be wrapped in prop.Str; got:\n%s", got)
		}
		kinds := map[string]int{}
		for _, item := range report.Items {
			kinds[item.Kind]++
		}
		if kinds["i18n-live-required"] != 1 || kinds["dynamic-string-call-review"] != 1 {
			t.Fatalf("unexpected report items: %+v", report.Items)
		}
	})

	t.Run("target_packages_and_live_func_zero_closure", func(t *testing.T) {
		schemaJSON := `{
			"target_packages": ["github.com/mira-lake/mila-ui/ui/button"],
			"structs": {
				"github.com/mira-lake/mila-ui/ui/button.Options": {
					"Icon": {"action": "live_func", "merge_from": "IconFunc"}
				}
			}
		}`
		schema, err := ParseDispositionSchema([]byte(schemaJSON))
		if err != nil {
			t.Fatal(err)
		}
		src := `package sample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func Demo(raw *ui.SVG) {
	_ = button.Button("A", button.Options{Icon: ui.Plus(), Disabled: true})
	_ = button.Button("B", button.Options{Icon: raw})
	_ = button.Button("C", button.Options{Icon: nil})
	_ = menu.Menu(menu.Options{Trigger: button.Options{Icon: ui.Plus()}})
}
`
		specs := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/internal/sample",
			files:      map[string]string{"sample.go": src},
		})
		f := buildMemoryFiles(t, specs, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
		report := &MigrationReport{}
		edits, err := runPassDisabled(f, schema, report)
		if err != nil {
			t.Fatal(err)
		}
		got1, err := applyEdits(f.Src, edits)
		if err != nil {
			t.Fatal(err)
		}
		specs2 := append(baseStubPackages(), memPkgSpec{
			importPath: milaModulePath + "/internal/sample",
			files:      map[string]string{"sample.go": string(got1)},
		})
		f2 := buildMemoryFiles(t, specs2, milaModulePath+"/internal/sample", "internal/sample/sample.go", false)
		edits2, err := runPassProp(f2, schema, report)
		if err != nil {
			t.Fatal(err)
		}
		got2, err := applyEdits(f2.Src, edits2)
		if err != nil {
			t.Fatal(err)
		}
		got := string(got2)
		for _, want := range []string{
			`button.Button("A", button.Options{Icon: ui.Plus}).Disabled(true)`,
			`button.Button("B", button.Options{Icon: func() *ui.SVG { return raw }})`,
			`button.Button("C", button.Options{Icon: nil})`,
			`Trigger: button.Options{Icon: ui.Plus}`,
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("missing %q in:\n%s", want, got)
			}
		}
	})
}
