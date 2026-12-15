package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAntiBloatGateDetectsViolations verifies with positive and negative
// synthetic fixtures that all 15 permanent anti-bloat rules catch real
// offenders on both active typed and inactive syntax-only tracks.
func TestAntiBloatGateDetectsViolations(t *testing.T) {
	checkDualTrack := func(t *testing.T, relPath, rule, src string, want int) {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Base(relPath), "package fixture\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, exports := listGoPackages(t, repoRoot(t))
		conf := types.Config{Importer: newExportImporter(fset, exports)}
		info := newTypeInfo()
		if _, err := conf.Check("fixture", fset, []*ast.File{file}, info); err != nil {
			t.Fatalf("typecheck fixture %s: %v", rule, err)
		}
		typedFile := newProductionFile(file, info)
		syntaxFile := newProductionFile(file, nil)
		indexes := []*syntaxPackageIndex{buildSyntaxPackageIndex(syntaxFile)}

		for _, track := range []struct {
			name string
			pf   productionFile
			idx  []*syntaxPackageIndex
		}{
			{"typed", typedFile, nil},
			{"syntax", syntaxFile, indexes},
		} {
			t.Run(track.name, func(t *testing.T) {
				rec := newAntiBloatRecorder()
				var rootBuilders map[string]bool
				if isPublicRelPath(relPath) {
					rootBuilders = packageRootElementBuilders([]productionFile{track.pf})
				}
				scanAntiBloatFile(rec, fset, relPath, track.pf, track.idx, rootBuilders)
				if got := rec.total(rule); got != want {
					t.Errorf("rule %s (%s track): got %d violation(s) %v, want %d",
						rule, track.name, got, rec.details[rule], want)
				}
			})
		}
	}

	t.Run(rulePublicFuncOptionField, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", rulePublicFuncOptionField, `
type Options struct {
	LabelFunc func() string
	OnClick   func()
}
`, 1)
		checkDualTrack(t, "ui/shortcut/shortcut.go", rulePublicFuncOptionField, `
type Options struct {
	ConflictFunc func(string) bool
}
`, 0)
	})

	t.Run(ruleOptionsValueUnion, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleOptionsValueUnion, `
type Options struct{}
type OptionsValue interface { Options | func() Options }
type Clean interface { Reset() }
`, 1)
	})

	t.Run(ruleFuncSuffixConstructor, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleFuncSuffixConstructor, `
func WidgetFunc() {}
func Widget() {}
func helperFunc() {}
`, 1)
	})

	t.Run(ruleAsyncInPublicConstraints, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleAsyncInPublicConstraints, `
import "github.com/egoist/mygo/ui"
type BadSource interface { string | *ui.Async[string] }
func BadGeneric[V string | *ui.Async[string]](v V) {}
type GoodSource interface { string | func() string | *ui.Signal[string] }
`, 2)
	})

	t.Run(ruleComponentReduceMotion, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleComponentReduceMotion, `
type Options struct {
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}
`, 2)
		checkDualTrack(t, "ui/motion/policy.go", ruleComponentReduceMotion, `
type Policy struct { ReduceMotion bool }
`, 0)
		checkDualTrack(t, "ui/theme/appearance.go", ruleComponentReduceMotion, `
type Appearance struct { ReduceMotion bool }
`, 0)
	})

	t.Run(ruleMaxExportedGenericLines, func(t *testing.T) {
		var longBody strings.Builder
		longBody.WriteString("func TooLong[T any](v T) T {\n")
		for range 22 {
			longBody.WriteString("\t_ = v\n")
		}
		longBody.WriteString("\treturn v\n}\nfunc Short[T any](v T) T { return v }\n")
		checkDualTrack(t, "ui/sample/sample.go", ruleMaxExportedGenericLines, longBody.String(), 1)
	})

	t.Run(ruleNonSDKMethodValue, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNonSDKMethodValue, `
import "github.com/egoist/mygo/ui"
type ctrl struct{}
func (c *ctrl) active() bool { return true }
func check(sig *ui.Signal[bool], el ui.Element, ctx *ui.Context) {
	c := &ctrl{}
	_ = c.active
	_ = c.active()
	_ = sig.Get
	_ = sig.Peek
	_ = el.Focused
	_ = ctx.WindowHidden
}
`, 1)
	})

	t.Run(ruleNamedStructReactive, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNamedStructReactive, `
import (
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)
type snap struct{ a, b bool }
func check() {
	readers.WatchSnapshot(func() snap { return snap{} }, func(snap, snap) {})
	readers.WatchSnapshot(func() bool { return true }, func(bool, bool) {})
	mount.Keyed(func() snap { return snap{} }, func(snap) {})
	mount.Keyed(func() int { return 0 }, func(int) {})
	_ = readers.Memo(func() [2]bool { return [2]bool{} })
	_ = readers.Memo(func() string { return "" })
}
`, 3)
	})

	t.Run(ruleGenericSlicesHotOps, func(t *testing.T) {
		checkDualTrack(t, "internal/uikernel/samplecore/sort.go", ruleGenericSlicesHotOps, `
import "slices"
func work(xs []int) []int {
	slices.SortFunc(xs, func(a, b int) int { return a - b })
	xs = slices.DeleteFunc(xs, func(v int) bool { return v < 0 })
	xs = slices.Replace(xs, 0, 0, 1)
	return slices.Clone(xs)
}
`, 3)
	})

	t.Run(ruleEmptyStructSignal, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleEmptyStructSignal, `
import "github.com/egoist/mygo/ui"
func check() {
	_ = ui.NewSignal(struct{}{})
	_ = ui.NewSignal(0)
}
`, 1)
	})

	t.Run(ruleNonScalarCollectionKey, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleNonScalarCollectionKey, `
import "github.com/egoist/mygo/ui"
type item struct{ id string }
func check(items []item) {
	ui.For(items, func(it item) item { return it }, func(item) {})
	ui.For(items, func(it item) string { return it.id }, func(item) {})
	ui.ForStore(items, func(it item) string { return it.id }, func(*ui.Store[item]) {})
}
`, 2)
	})

	t.Run(ruleTokenOnlyStyleDynamic, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleTokenOnlyStyleDynamic, `
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)
func check(active *ui.Signal[bool]) {
	_ = s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		return s.Background(tok.Surface.Canvas)
	})
	_ = s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		if active.Get() {
			return s.Background(tok.Text.Primary)
		}
		return s.Background(tok.Surface.Canvas)
	})
}
`, 1)
	})

	t.Run(ruleRootDisabledCall, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleRootDisabledCall, `
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)
func BadChain() ui.Element {
	return ui.Button("A").Disabled(true)
}
func BadVar(flag func() bool) ui.Element {
	root := ui.Button("B")
	mount.BindDisabled(root, flag)
	return root
}
func BadInitChain() ui.Element {
	root := ui.Column().Disabled(true)
	return root
}
func BadAliasChain() ui.Element {
	inner := ui.Column().Disabled(true)
	root := inner
	return root
}
func BadHelperCaller() ui.Element {
	return badTailHelper()
}
func badTailHelper() ui.Element {
	return ui.Column().Disabled(true)
}
func BadClosureCaller() ui.Element {
	build := func() ui.Element {
		return ui.Column().Disabled(true)
	}
	return build()
}
func BadTextInput(sig *ui.Signal[string]) *ui.TextInputElement {
	ed := ui.TextInput(sig)
	ed.Element.Disabled(true)
	return ed
}
func Good() ui.Element {
	root := ui.Box()
	root.Children(func() {
		ui.Button("Inner").Disabled(true)
		_ = goodChildButton()
	})
	return root
}
func goodChildButton() ui.Element {
	return ui.Button("Child").Disabled(true)
}
`, 7)
	})

	t.Run(ruleDefensiveTower, func(t *testing.T) {
		checkDualTrack(t, "ui/sample/sample.go", ruleDefensiveTower, `
func NewHostProbe() int { return 0 }
func GuardPress() int { return 0 }
func check() {
	_ = NewHostProbe()
	_ = GuardPress()
	ownerGen := 1
	_ = ownerGen
}
`, 6)
		// Destructive confirmation hold file is allowlisted for GuardPress/GuardRelease.
		checkDualTrack(t, "ui/holdbutton/holdbutton.go", ruleDefensiveTower, `
func GuardPress() int { return 0 }
func check() {
	_ = GuardPress()
}
`, 0)
	})

	t.Run(ruleDirectNewTester, func(t *testing.T) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "sample_test.go", `package sample_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestBad(t *testing.T) {
	_ = ui.NewTester(func() {}, 100, 100)
	_ = ui.NewTesterWith(func() {}, 100, 100, ui.TesterOptions{})
}
func BenchmarkAllowed(b *testing.B) {
	_ = ui.NewTester(func() {}, 100, 100)
}
func ExampleAllowed() {
	_ = ui.NewTester(func() {}, 100, 100)
}
`, 0)
		if err != nil {
			t.Fatal(err)
		}
		rec := newAntiBloatRecorder()
		scanTestFileForDirectNewTester(rec, fset, "tests/sample/sample_test.go", "tests/sample", file)
		if got := rec.total(ruleDirectNewTester); got != 2 {
			t.Fatalf("rule %s: got %d violations %v, want 2", ruleDirectNewTester, got, rec.details[ruleDirectNewTester])
		}
		// Verify tests/x/<pkg>/*_test.go is also scanned by scanComponentTestsForDirectNewTester.
		tmp := t.TempDir()
		xTestDir := filepath.Join(tmp, "tests", "x", "session")
		if err := os.MkdirAll(xTestDir, 0o755); err != nil {
			t.Fatal(err)
		}
		xSrc := "package session_test\nimport (\n\t\"testing\"\n\t\"github.com/egoist/mygo/ui\"\n)\nfunc TestXBad(t *testing.T) { _ = ui.NewTester(func() {}, 10, 10) }\n"
		if err := os.WriteFile(filepath.Join(xTestDir, "session_test.go"), []byte(xSrc), 0o644); err != nil {
			t.Fatal(err)
		}
		recX := newAntiBloatRecorder()
		scanComponentTestsForDirectNewTester(t, recX, tmp)
		if got := recX.counts[ruleDirectNewTester]["tests/x/session"]; got != 1 {
			t.Fatalf("rule %s on tests/x/session: got %d (%v), want 1", ruleDirectNewTester, got, recX.details[ruleDirectNewTester])
		}
	})

	t.Run("x_namespace_covered", func(t *testing.T) {
		checkDualTrack(t, "x/sample/sample.go", rulePublicFuncOptionField, `
type Options struct {
	LabelFunc func() string
}
`, 1)
	})
}
