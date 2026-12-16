package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func parseTestFixtureFile(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample_test.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func TestTestQualityGateFixtures(t *testing.T) {
	t.Run(ruleTestClonedTestkitHelper, func(t *testing.T) {
		fset, f := parseTestFixtureFile(t, `package sample_test
func cloneRGBA() {}
func cropRGBA() {}
func imagesEqual() {}
func colorDist() {}
func checkTextContrast() {}
func contrastAppearances() {}
func checkOuterFocusRing() {}
func motionPending() {}
func framePending() {}
func domainHelper() {}
type helper struct{}
func (helper) cloneRGBA() {}
`)
		got := scanClonedTestkitHelpers(fset, "tests/sample/sample_test.go", f)
		if len(got) != 9 {
			t.Errorf("cloned helpers = %d (%v), want 9", len(got), got)
		}
	})

	t.Run(ruleTestWallClockPolling, func(t *testing.T) {
		fset, f := parseTestFixtureFile(t, `package sample_test
import "time"
func TestPoll() {
	start := time.Now()
	if time.Since(start) > 2*time.Second {
	}
	if time.Now().Sub(start) > 2*time.Second {
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	for {
		if time.Now().After(deadline) {
			break
		}
	}
	// Legitimate fixture timestamp outside wall-clock polling must pass.
	past := time.Now().Add(-5 * time.Minute)
	for i := 0; i < 3; i++ {
		_ = time.Now().Add(time.Duration(i) * time.Minute)
	}
	_ = past
}
`)
		got := scanWallClockPolling(fset, "tests/sample/sample_test.go", f)
		if len(got) != 5 {
			t.Errorf("wall clock polling = %d (%v), want 5", len(got), got)
		}
	})

	t.Run(ruleTestLiteralClickPoint, func(t *testing.T) {
		fset, f := parseTestFixtureFile(t, `package sample_test
import "github.com/egoist/mygo/ui"
type harness struct{}
func (harness) ClickAt(ui.Point) {}
func TestClick(h harness, r ui.Rect, x float32) {
	h.ClickAt(ui.Point{X: 20, Y: 18})
	h.ClickAt(ui.Point{20, 18})
	h.ClickAt(ui.Point{X: float32(10), Y: -5})
	h.ClickAt(ui.Point{X: 12})
	// Derived coordinates must pass.
	h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	h.ClickAt(ui.Point{X: x, Y: 10})
	pt := ui.Point{X: r.X + 4, Y: r.Y + 4}
	h.ClickAt(pt)
}
`)
		got := scanLiteralClickPoints(fset, "tests/sample/sample_test.go", f)
		if len(got) != 4 {
			t.Errorf("literal click points = %d (%v), want 4", len(got), got)
		}
	})

	t.Run(ruleRenderPackageIdleUnmountContract, func(t *testing.T) {
		const tkImp = `"` + testkitImportPath + `"`
		_, completeFile := parseTestFixtureFile(t, `package alpha_test
import (
	"testing"
	`+tkImp+`
)
func TestIdle(t *testing.T) {
	h := testkit.New(t, func() {})
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
`)
		_, standardFile := parseTestFixtureFile(t, `package std_test
import (
	"testing"
	tk `+tkImp+`
)
func TestStandard(t *testing.T) {
	tk.AssertStandardIdleAndUnmount(t, func() {})
}
`)
		_, crossHelperDef := parseTestFixtureFile(t, `package helper_test
import (
	"testing"
	`+tkImp+`
)
func verifyContract(t *testing.T) {
	h := testkit.New(t, func() {})
	h.AssertStandardIdleAndUnmount()
}
`)
		_, crossHelperCaller := parseTestFixtureFile(t, `package helper_test
import "testing"
func TestFromOtherFile(t *testing.T) {
	verifyContract(t)
}
`)
		_, partialFile := parseTestFixtureFile(t, `package beta_test
import (
	"testing"
	`+tkImp+`
)
func TestIdleOnly(t *testing.T) {
	h := testkit.New(t, func() {})
	h.AssertZeroIdleRepaints(100)
}
`)
		_, deadHelperFile := parseTestFixtureFile(t, `package dead_test
import (
	"testing"
	`+tkImp+`
)
func uncalledHelper(t *testing.T, h *testkit.Harness) {
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
func TestSomethingElse(t *testing.T) {}
`)
		_, fakeReceiverFile := parseTestFixtureFile(t, `package fake_test
import (
	"testing"
	fakekit "example.com/not/testkit"
)
type fakeHarness struct{}
func (fakeHarness) AssertZeroIdleRepaints(int) {}
func (fakeHarness) AssertCleanUnmount(any) {}
func AssertStandardIdleAndUnmount() {}
func TestFake(t *testing.T) {
	var f fakeHarness
	f.AssertZeroIdleRepaints(100)
	f.AssertCleanUnmount(nil)
	fakekit.AssertStandardIdleAndUnmount()
	AssertStandardIdleAndUnmount()
}
`)
		_, subtestFile := parseTestFixtureFile(t, `package sub_test
import (
	"testing"
	`+tkImp+`
)
func verifySub(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode any) {
		h := testkit.New(t, func() {})
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	})
}
func TestViaSubtest(t *testing.T) {
	t.Run("idle", verifySub)
}
`)
		_, uncalledRefFile := parseTestFixtureFile(t, `package deadref_test
import (
	"testing"
	`+tkImp+`
)
func verifyContract(t *testing.T) {
	h := testkit.New(t, func() {})
	h.AssertZeroIdleRepaints(100)
	h.AssertCleanUnmount(mounted)
}
func TestUnusedRefs(t *testing.T) {
	_ = verifyContract
	_ = func(h *testkit.Harness) {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(nil)
	}
}
`)
		_, paramIdxPassFile := parseTestFixtureFile(t, `package paramok_test
import (
	"testing"
	`+tkImp+`
)
func run(a, b func()) {
	a()
}
func TestInvokedParam(t *testing.T) {
	h := testkit.New(t, func() {})
	run(func() {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	}, func() {})
}
`)
		_, paramIdxFailFile := parseTestFixtureFile(t, `package parambad_test
import (
	"testing"
	`+tkImp+`
)
func run(a, b func()) {
	_ = func() { b() }
	a()
}
func TestUnexecutedParam(t *testing.T) {
	h := testkit.New(t, func() {})
	run(func() {}, func() {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	})
}
`)
		_, deepChainFile := parseTestFixtureFile(t, `package chain_test
import (
	"testing"
	`+tkImp+`
)
func stepA(fn func()) { stepB(fn) }
func stepB(fn func()) { stepC(fn) }
func stepC(fn func()) { stepD(fn) }
func stepD(fn func()) { fn() }
func TestDeepForward(t *testing.T) {
	h := testkit.New(t, func() {})
	stepA(func() {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	})
}
`)
		_, sameMethodNoopFile := parseTestFixtureFile(t, `package nooprecv_test
import (
	"testing"
	`+tkImp+`
)
type Noop struct{}
func (Noop) run(f func()) {}
type Live struct{}
func (Live) run(f func()) { f() }
func TestNoopReceiver(t *testing.T) {
	h := testkit.New(t, func() {})
	Noop{}.run(func() {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	})
}
`)
		_, sameMethodLiveFile := parseTestFixtureFile(t, `package liverecv_test
import (
	"testing"
	`+tkImp+`
)
type Noop struct{}
func (Noop) run(f func()) {}
type Live struct{}
func (Live) run(f func()) { f() }
func TestLiveReceiver(t *testing.T) {
	h := testkit.New(t, func() {})
	Live{}.run(func() {
		h.AssertZeroIdleRepaints(100)
		h.AssertCleanUnmount(mounted)
	})
}
`)
		_, emptyFile := parseTestFixtureFile(t, `package gamma_test
import "testing"
func TestBasic(t *testing.T) {}
`)
		pkgs := []string{"ui/alpha", "ui/std", "ui/helper", "ui/sub", "ui/paramok", "ui/chain", "ui/liverecv", "ui/beta", "ui/dead", "ui/deadref", "ui/parambad", "ui/nooprecv", "ui/fake", "x/gamma", "ui/prop"}
		exempt := map[string]string{
			"ui/prop":  "non-rendering helper package",
			"ui/stale": "removed package",
		}
		byDir := map[string][]*ast.File{
			"tests/alpha":    {completeFile},
			"tests/std":      {standardFile},
			"tests/helper":   {crossHelperDef, crossHelperCaller},
			"tests/sub":      {subtestFile},
			"tests/paramok":  {paramIdxPassFile},
			"tests/chain":    {deepChainFile},
			"tests/liverecv": {sameMethodLiveFile},
			"tests/beta":     {partialFile},
			"tests/dead":     {deadHelperFile},
			"tests/deadref":  {uncalledRefFile},
			"tests/parambad": {paramIdxFailFile},
			"tests/nooprecv": {sameMethodNoopFile},
			"tests/fake":     {fakeReceiverFile},
			"tests/x/gamma":  {emptyFile},
		}
		counts, details, stale := evaluateRenderPackageIdleUnmount(pkgs, exempt, byDir)
		for _, okPkg := range []string{"ui/alpha", "ui/std", "ui/helper", "ui/sub", "ui/paramok", "ui/chain", "ui/liverecv", "ui/prop"} {
			if counts[okPkg] != 0 {
				t.Errorf("%s should have 0 violations, got %d (%v)", okPkg, counts[okPkg], details[okPkg])
			}
		}
		if counts["ui/beta"] != 1 || !strings.Contains(strings.Join(details["ui/beta"], ","), "AssertCleanUnmount") {
			t.Errorf("ui/beta got count=%d details=%v, want 1 missing AssertCleanUnmount", counts["ui/beta"], details["ui/beta"])
		}
		for _, badPkg := range []string{"ui/dead", "ui/deadref", "ui/parambad", "ui/nooprecv", "ui/fake", "x/gamma"} {
			if counts[badPkg] != 2 {
				t.Errorf("%s got count=%d details=%v, want 2 missing contracts", badPkg, counts[badPkg], details[badPkg])
			}
		}
		if len(stale) != 1 || !strings.Contains(stale[0], "ui/stale") {
			t.Errorf("stale = %v, want ui/stale", stale)
		}
	})
}
