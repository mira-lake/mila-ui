package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestInternalUnusedExportsFixtures(t *testing.T) {
	fset := token.NewFileSet()
	leafSrc := `package leafcore

func LiveLeaf() int { return 1 }
func OnlyCalledByDead() int { return 2 }
`
	coreSrc := `package samplecore

import "` + modulePath + `/internal/uikernel/leafcore"

type UsedMetrics struct {
	Width float32
}

func (UsedMetrics) String() string { return "ok" }
func (UsedMetrics) CustomCheck(n int) bool { return n > 0 }
func (UsedMetrics) Close(bogus int) {} // wrong signature for io.Closer => dead
func (UsedMetrics) DeadMethod() int { return 0 }

type GenericBox[T any] struct {
	Value T
}

func (GenericBox[T]) String() string { return "box" }
func (GenericBox[T]) DeadGenericMethod() int { return 0 }

type DeadType struct {
	Value int
}

const UsedConst = 1
const DeadConst = 2

func UsedEntry() UsedMetrics {
	_ = leafcore.LiveLeaf()
	return helperExported()
}

func helperExported() UsedMetrics {
	return LiveInternalExport()
}

func LiveInternalExport() UsedMetrics {
	return UsedMetrics{Width: UsedConst}
}

func DeadFuncA() int { return DeadFuncB() + leafcore.OnlyCalledByDead() }
func DeadFuncB() int { return 42 }
`
	callerSrc := `package consumer
import "` + modulePath + `/internal/uikernel/samplecore"

type customChecker interface {
	CustomCheck(int) bool
}

func Use() (float32, bool) {
	// Does not name samplecore.UsedMetrics explicitly, only consumes the returned value.
	m := samplecore.UsedEntry()
	var chk customChecker = m
	var box samplecore.GenericBox[int]
	_ = box.Value
	return m.Width, chk.CustomCheck(1)
}
`
	leafFile, err := parser.ParseFile(fset, "leaf.go", leafSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	leafInfo := newTypeInfo()
	leafPkg, err := (&types.Config{}).Check(modulePath+"/internal/uikernel/leafcore", fset, []*ast.File{leafFile}, leafInfo)
	if err != nil {
		t.Fatal(err)
	}

	coreFile, err := parser.ParseFile(fset, "core.go", coreSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	coreInfo := newTypeInfo()
	coreImp := mapPackageImporter{modulePath + "/internal/uikernel/leafcore": leafPkg}
	corePkg, err := (&types.Config{Importer: coreImp}).Check(modulePath+"/internal/uikernel/samplecore", fset, []*ast.File{coreFile}, coreInfo)
	if err != nil {
		t.Fatal(err)
	}

	callerFile, err := parser.ParseFile(fset, "consumer.go", callerSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	callerInfo := newTypeInfo()
	imp := mapPackageImporter{modulePath + "/internal/uikernel/samplecore": corePkg}
	if _, err := (&types.Config{Importer: imp}).Check(modulePath+"/ui/consumer", fset, []*ast.File{callerFile}, callerInfo); err != nil {
		t.Fatal(err)
	}

	typed := map[string]productionFile{
		"internal/uikernel/leafcore/leaf.go":   newProductionFile(leafFile, leafInfo),
		"internal/uikernel/samplecore/core.go": newProductionFile(coreFile, coreInfo),
		"ui/consumer/consumer.go":              newProductionFile(callerFile, callerInfo),
	}
	counts, details := scanInternalUnusedExports(fset, typed, nil)
	const corePkgPath = "internal/uikernel/samplecore"
	const leafPkgPath = "internal/uikernel/leafcore"

	// samplecore expected dead exports:
	// UsedMetrics.Close (bad signature), UsedMetrics.DeadMethod, GenericBox.DeadGenericMethod,
	// DeadType, DeadConst, DeadFuncA, DeadFuncB (7 total).
	// UsedMetrics, UsedMetrics.String (fmt.Stringer), UsedMetrics.CustomCheck (customChecker),
	// GenericBox, GenericBox.String (instantiated fmt.Stringer),
	// UsedConst, UsedEntry, and LiveInternalExport must NOT be flagged.
	gotCore := details[corePkgPath]
	if counts[corePkgPath] != 7 {
		t.Fatalf("samplecore unused export count = %d (%v), want 7", counts[corePkgPath], gotCore)
	}
	joinedCore := strings.Join(gotCore, "\n")
	for _, want := range []string{"UsedMetrics.Close", "UsedMetrics.DeadMethod", "GenericBox.DeadGenericMethod", "DeadType", "DeadConst", "DeadFuncA", "DeadFuncB"} {
		if !strings.Contains(joinedCore, want) {
			t.Errorf("missing dead export %q in:\n%s", want, joinedCore)
		}
	}
	for _, unexpected := range []string{"UsedEntry", "LiveInternalExport", "UsedConst", "UsedMetrics.String", "UsedMetrics.CustomCheck", "GenericBox.String"} {
		if strings.Contains(joinedCore, unexpected) {
			t.Errorf("false positive on live symbol %q in:\n%s", unexpected, joinedCore)
		}
	}

	// leafcore expected dead export: OnlyCalledByDead (called ONLY by dead samplecore.DeadFuncA).
	// LiveLeaf (called transitively by live samplecore.UsedEntry) must NOT be flagged.
	gotLeaf := details[leafPkgPath]
	if counts[leafPkgPath] != 1 || !strings.Contains(strings.Join(gotLeaf, "\n"), "OnlyCalledByDead") {
		t.Fatalf("leafcore unused exports = %d (%v), want 1 (OnlyCalledByDead)", counts[leafPkgPath], gotLeaf)
	}
}
