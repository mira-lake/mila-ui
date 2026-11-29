package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func iconFixture(t *testing.T, metadata string, glyphs ...string) string {
	t.Helper()
	dir := t.TempDir()
	svg := filepath.Join(dir, "svg")
	if err := os.Mkdir(svg, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range glyphs {
		if err := os.WriteFile(filepath.Join(svg, name+".svg"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(metadata), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGeneratePackageRejectsAccessorCollisions(t *testing.T) {
	for _, tc := range []struct {
		name, metadata string
		glyphs         []string
	}{
		{"glyphs", `{}`, []string{"arrow-up-0-1", "arrow-up-01"}},
		{"different alias target", `{"aliases":{"arrow-up-01":"arrow-right"}}`, []string{"arrow-up-0-1", "arrow-right"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := iconFixture(t, tc.metadata, tc.glyphs...)
			err := generatePackage("icons", dir, "", nil)
			if err == nil || !strings.Contains(err.Error(), `ArrowUp01 collides for "arrow-up-0-1" and "arrow-up-01"`) {
				t.Fatalf("generatePackage error = %v, want both spellings in the collision", err)
			}
		})
	}
}

func TestGeneratePackageUsesAccessorNamesForAliases(t *testing.T) {
	dir := iconFixture(t, `{"aliases":{"arrow-up-01":"arrow-up-0-1","up-order":"arrow-up-0-1"}}`, "arrow-up-0-1")
	names := map[string]string{"up-order": "UpOrderAlt", "arrow-up-0-1": "UpOrder", "arrow-up-01": "UpOrder"}
	if err := generatePackage("icons", dir, "", names); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "icons.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(generated)
	if strings.Count(source, "func UpOrder()") != 1 ||
		!strings.Contains(source, "func UpOrderAlt()") ||
		!strings.Contains(source, "// UpOrderAlt is an alias for [UpOrder].") ||
		!strings.Contains(source, `"arrow-up-01":`) {
		t.Errorf("expected canonical accessor, documented alias accessor and lookup alias")
	}
}
