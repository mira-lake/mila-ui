package architecture_test

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
)

const maxProductionLines = 1000

func checkProductionSize(name string, src []byte) error {
	lines := bytes.Count(src, []byte{'\n'})
	if len(src) > 0 && src[len(src)-1] != '\n' {
		lines++
	}
	if lines <= maxProductionLines || strings.HasSuffix(name, "_test.go") {
		return nil
	}
	switch name {
	case "ui/icons/icons.go", "ui/icons/brands/brands.go":
		return nil
	}
	base := path.Base(name)
	part, _ := path.Match("*_gen_part*.go", base)
	if part || strings.HasSuffix(base, "_gen.go") {
		return nil
	}
	return fmt.Errorf("%s has %d lines (maximum %d)", name, lines, maxProductionLines)
}

func TestProductionFileSize(t *testing.T) {
	root := repoRoot(t)
	for _, tree := range []string{"ui", "x", "internal", "cmd"} {
		err := walkGoSources(root, tree, func(name, filename string) error {
			src, err := os.ReadFile(filename)
			if err != nil {
				return err
			}
			if err := checkProductionSize(name, src); err != nil {
				t.Error(err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestProductionFileSizeBoundary(t *testing.T) {
	const name = "ui/sample/view.go"
	src := bytes.Repeat([]byte("// line\n"), 1000)
	if err := checkProductionSize(name, src); err != nil {
		t.Fatal(err)
	}
	src = append(src, "// final line"...)
	if err := checkProductionSize(name, src); err == nil || !strings.Contains(err.Error(), name+" has 1001 lines") {
		t.Fatalf("missing oversized file diagnostic, got %v", err)
	}
	for _, exempt := range []string{"view_gen.go", "view_gen_part1.go", "view_test.go", "ui/icons/icons.go", "ui/icons/brands/brands.go"} {
		if err := checkProductionSize(exempt, src); err != nil {
			t.Error(err)
		}
	}
}
