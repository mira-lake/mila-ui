// Command icon-gen translates embedded SVG files in ui/icons/svg and ui/icons/brands/svg
// into typed Go accessor functions with lazy *ui.SVG parsing and caching.
//
// Usage:
//
//	go run ./cmd/icon-gen
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func toPascal(kebab string) string {
	parts := strings.Split(kebab, "-")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

func generatePackage(pkgName, dir, headerComment string, specialNames map[string]string) error {
	metadata := struct {
		Aliases map[string]string `json:"aliases"`
		Roles   map[string]string `json:"roles"`
	}{}
	if pkgName == "icons" {
		data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(data, &metadata); err != nil {
			return err
		}
	}
	svgDir := filepath.Join(dir, "svg")
	entries, err := os.ReadDir(svgDir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".svg") {
			names = append(names, strings.TrimSuffix(e.Name(), ".svg"))
		}
	}
	sort.Strings(names)

	funcName := func(name string) string {
		if custom, ok := specialNames[name]; ok {
			return custom
		}
		return toPascal(name)
	}
	used := map[string]string{
		"ByName": "ByName lookup", "NameOf": "NameOf lookup",
		"Must": "Must lookup", "Names": "Names inventory",
	}
	claim := func(fn, name string) error {
		if previous, ok := used[fn]; ok {
			return fmt.Errorf("icon accessor %s collides for %q and %q", fn, previous, name)
		}
		used[fn] = name
		return nil
	}

	aliasNames := make([]string, 0, len(metadata.Aliases))
	for name := range metadata.Aliases {
		aliasNames = append(aliasNames, name)
	}
	sort.Strings(aliasNames)

	var buf bytes.Buffer
	buf.WriteString(headerComment)
	buf.WriteString("\npackage " + pkgName + "\n\n")
	buf.WriteString("import (\n\t\"slices\"\n\t\"strings\"\n\t\"sync\"\n\n\t\"github.com/egoist/mygo/ui\"\n)\n\n")
	buf.WriteString("var (\n\tcacheMu sync.RWMutex\n\tcache   = make(map[string]*ui.SVG, 64)\n)\n\n")
	buf.WriteString(`func loadRaw(name, raw string) *ui.SVG {
	cacheMu.RLock()
	if svg, ok := cache[name]; ok {
		cacheMu.RUnlock()
		return svg
	}
	cacheMu.RUnlock()

	svg := ui.MustParseSVG([]byte(raw))
	cacheMu.Lock()
	if existing, ok := cache[name]; ok {
		cacheMu.Unlock()
		return existing
	}
	cache[name] = svg
	cacheMu.Unlock()
	return svg
}

func load(name string) *ui.SVG {
	name = canonicalAlias(name)
	cacheMu.RLock()
	if svg, ok := cache[name]; ok {
		cacheMu.RUnlock()
		return svg
	}
	cacheMu.RUnlock()

	raw, ok := lookupRaw(name)
	if !ok {
		return nil
	}
	return loadRaw(name, raw)
}

`)
	buf.WriteString(`func mustLoad(name string) *ui.SVG {
	svg := load(name)
	if svg == nil {
		panic("` + pkgName + `: missing embedded svg: " + name)
	}
	return svg
}

// ByName returns the shared *ui.SVG for a kebab-case icon name and true if found.
func ByName(name string) (*ui.SVG, bool) {
	k := strings.TrimSpace(strings.ToLower(name))
	svg := load(k)
	return svg, svg != nil
}

// NameOf returns the canonical name of a shared embedded glyph.
// It searches already loaded assets; nil and caller-created SVGs have no name.
func NameOf(glyph *ui.SVG) (string, bool) {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	for name, svg := range cache {
		if svg == glyph {
			return name, true
		}
	}
	return "", false
}

// Must returns the shared *ui.SVG for a kebab-case icon name, or panics if unknown.
func Must(name string) *ui.SVG {
	return mustLoad(strings.TrimSpace(strings.ToLower(name)))
}

// Names returns a sorted copy of all canonical kebab-case icon names in the package.
func Names() []string {
	return slices.Clone(allNames)
}

var allNames = []string{
`)
	for _, n := range names {
		fmt.Fprintf(&buf, "\t%q,\n", n)
	}
	buf.WriteString("}\n\n")
	buf.WriteString("func canonicalAlias(name string) string {\n\tswitch name {\n")
	for _, name := range aliasNames {
		fmt.Fprintf(&buf, "\tcase %q:\n\t\treturn %q\n", name, metadata.Aliases[name])
	}
	buf.WriteString("\tdefault:\n\t\treturn name\n\t}\n}\n\n")
	buf.WriteString("func lookupRaw(name string) (string, bool) {\n\tswitch name {\n")
	for _, name := range names {
		fmt.Fprintf(&buf, "\tcase %q:\n\t\treturn svg%s, true\n", name, funcName(name))
	}
	buf.WriteString("\tdefault:\n\t\treturn \"\", false\n\t}\n}\n\n")

	glyphs := make(map[string]bool, len(names))
	for _, n := range names {
		fn := funcName(n)
		if err := claim(fn, n); err != nil {
			return err
		}
		glyphs[n] = true
		data, err := os.ReadFile(filepath.Join(svgDir, n+".svg"))
		if err != nil {
			return err
		}
		fmt.Fprintf(&buf, "const svg%s = %s\n\n", fn, strconv.Quote(string(data)))
		if role := metadata.Roles[n]; role != "" {
			fmt.Fprintf(&buf, "// %s returns the shared %q glyph (%s). Treat it as read-only.\n", fn, n, role)
		} else {
			fmt.Fprintf(&buf, "// %s returns the shared %q glyph. Treat it as read-only.\n", fn, n)
		}
		fmt.Fprintf(&buf, "func %s() *ui.SVG { return loadRaw(%q, svg%s) }\n\n", fn, n, fn)
	}
	for _, name := range aliasNames {
		fn, target := funcName(name), metadata.Aliases[name]
		if !glyphs[target] {
			return fmt.Errorf("alias %s targets missing glyph %s", name, target)
		}
		if used[fn] == target {
			// This spelling already resolves to the canonical accessor.
			continue
		}
		if err := claim(fn, name); err != nil {
			return err
		}
		fmt.Fprintf(&buf, "// %s is an alias for [%s]. Treat it as read-only.\nfunc %s() *ui.SVG { return loadRaw(%q, svg%s) }\n\n", fn, funcName(target), fn, target, funcName(target))
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return err
	}
	outFile := filepath.Join(dir, pkgName+".go")
	return os.WriteFile(outFile, formatted, 0644)
}

func main() {
	if err := generatePackage(
		"icons",
		"ui/icons",
		"// Code generated by cmd/icon-gen from Lucide 1.66.0 and custom status shapes; DO NOT EDIT.\n// Package icons provides locally embedded Lucide 1.66.0 SVG glyphs for MyGo.\n// Assets use a 24-unit grid, 2-unit round strokes and inherited text color (currentColor).\n// Returned SVGs are lazily parsed and shared read-only across the process.\n// See LICENSE and README.md for the pinned source and full ISC/MIT attribution.",
		nil,
	); err != nil {
		fmt.Fprintf(os.Stderr, "icon-gen icons: %v\n", err)
		os.Exit(1)
	}
	if err := generatePackage(
		"brands",
		"ui/icons/brands",
		"// Code generated by cmd/icon-gen from @lobehub/icons-static-svg 1.94.0; DO NOT EDIT.\n// Package brands provides AI model and provider brand SVG marks for identification purposes.\n// All brand logos and trademarks are the property of their respective owners and are\n// included solely for nominative identification. SVG path data is licensed under MIT\n// by LobeHub (see LICENSE).",
		map[string]string{
			"openai":   "OpenAI",
			"opencode": "OpenCode",
		},
	); err != nil {
		fmt.Fprintf(os.Stderr, "icon-gen brands: %v\n", err)
		os.Exit(1)
	}
}
