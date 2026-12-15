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

type iconMetadata struct {
	Aliases map[string]string `json:"aliases"`
	Roles   map[string]string `json:"roles"`
}

type iconSpec struct {
	pkgName       string
	dir           string
	headerComment string
	specialNames  map[string]string
	metadata      iconMetadata
	names         []string
	aliasNames    []string
	svgData       map[string]string
}

func scanIconPackage(pkgName, dir, headerComment string, specialNames map[string]string) (*iconSpec, error) {
	spec := &iconSpec{
		pkgName:       pkgName,
		dir:           dir,
		headerComment: headerComment,
		specialNames:  specialNames,
	}
	if pkgName == "icons" {
		data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &spec.metadata); err != nil {
			return nil, err
		}
	}
	svgDir := filepath.Join(dir, "svg")
	entries, err := os.ReadDir(svgDir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".svg") {
			spec.names = append(spec.names, strings.TrimSuffix(e.Name(), ".svg"))
		}
	}
	sort.Strings(spec.names)

	spec.aliasNames = make([]string, 0, len(spec.metadata.Aliases))
	for name := range spec.metadata.Aliases {
		spec.aliasNames = append(spec.aliasNames, name)
	}
	sort.Strings(spec.aliasNames)

	spec.svgData = make(map[string]string, len(spec.names))
	for _, n := range spec.names {
		data, err := os.ReadFile(filepath.Join(svgDir, n+".svg"))
		if err != nil {
			return nil, err
		}
		spec.svgData[n] = string(data)
	}
	return spec, nil
}

func (s *iconSpec) funcName(name string) string {
	if custom, ok := s.specialNames[name]; ok {
		return custom
	}
	return toPascal(name)
}

func renderIconPackage(spec *iconSpec) ([]byte, error) {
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

	var buf bytes.Buffer
	buf.WriteString(spec.headerComment)
	buf.WriteString("\npackage " + spec.pkgName + "\n\n")
	buf.WriteString("import (\n\t\"strings\"\n\t\"sync\"\n\n\t\"github.com/egoist/mygo/ui\"\n)\n\n")
	buf.WriteString("var (\n\tcacheMu sync.RWMutex\n\tcache   = make(map[string]*ui.SVG, 64)\n\tbyGlyph = make(map[*ui.SVG]string, 64)\n)\n\n")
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
	byGlyph[svg] = name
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
		panic("` + spec.pkgName + `: missing embedded svg: " + name)
	}
	return svg
}

// ByName returns the shared *ui.SVG for a kebab-case icon name and true if found.
// Calling ByName retains all embedded SVG literals in the binary; prefer typed
// accessors when the icon set is known at compile time.
func ByName(name string) (*ui.SVG, bool) {
	k := strings.TrimSpace(strings.ToLower(name))
	svg := load(k)
	return svg, svg != nil
}

// NameOf returns the canonical name of a shared embedded glyph.
// It checks already loaded assets in O(1) time; nil and caller-created SVGs have no name.
func NameOf(glyph *ui.SVG) (string, bool) {
	if glyph == nil {
		return "", false
	}
	cacheMu.RLock()
	name, ok := byGlyph[glyph]
	cacheMu.RUnlock()
	return name, ok
}

// Must returns the shared *ui.SVG for a kebab-case icon name, or panics if unknown.
// Calling Must retains all embedded SVG literals in the binary; prefer typed
// accessors when the icon set is known at compile time.
func Must(name string) *ui.SVG {
	return mustLoad(strings.TrimSpace(strings.ToLower(name)))
}

// Names returns a sorted copy of all canonical kebab-case icon names in the package.
func Names() []string {
	out := make([]string, len(allNames))
	copy(out, allNames[:])
	return out
}

var allNames = [...]string{
`)
	for _, n := range spec.names {
		fmt.Fprintf(&buf, "\t%q,\n", n)
	}
	buf.WriteString("}\n\n")
	if len(spec.aliasNames) == 0 {
		buf.WriteString("func canonicalAlias(name string) string {\n\treturn name\n}\n\n")
	} else {
		buf.WriteString("var iconAliases = [...]struct{ from, to string }{\n")
		for _, name := range spec.aliasNames {
			fmt.Fprintf(&buf, "\t{%q, %q},\n", name, spec.metadata.Aliases[name])
		}
		buf.WriteString("}\n\n")
		buf.WriteString(`func canonicalAlias(name string) string {
	lo, hi := 0, len(iconAliases)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if iconAliases[mid].from < name {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(iconAliases) && iconAliases[lo].from == name {
		return iconAliases[lo].to
	}
	return name
}

`)
	}
	buf.WriteString("var allRaw = [...]string{\n")
	for _, name := range spec.names {
		fmt.Fprintf(&buf, "\tsvg%s,\n", spec.funcName(name))
	}
	buf.WriteString("}\n\n")
	buf.WriteString(`func lookupRaw(name string) (string, bool) {
	lo, hi := 0, len(allNames)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if allNames[mid] < name {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(allNames) && allNames[lo] == name {
		return allRaw[lo], true
	}
	return "", false
}

`)

	glyphs := make(map[string]bool, len(spec.names))
	for _, n := range spec.names {
		fn := spec.funcName(n)
		if err := claim(fn, n); err != nil {
			return nil, err
		}
		glyphs[n] = true
		fmt.Fprintf(&buf, "const svg%s = %s\n\n", fn, strconv.Quote(spec.svgData[n]))
		if role := spec.metadata.Roles[n]; role != "" {
			fmt.Fprintf(&buf, "// %s returns the shared %q glyph (%s). Treat it as read-only.\n", fn, n, role)
		} else {
			fmt.Fprintf(&buf, "// %s returns the shared %q glyph. Treat it as read-only.\n", fn, n)
		}
		fmt.Fprintf(&buf, "func %s() *ui.SVG { return loadRaw(%q, svg%s) }\n\n", fn, n, fn)
	}
	for _, name := range spec.aliasNames {
		fn, target := spec.funcName(name), spec.metadata.Aliases[name]
		if !glyphs[target] {
			return nil, fmt.Errorf("alias %s targets missing glyph %s", name, target)
		}
		if used[fn] == target {
			// This spelling already resolves to the canonical accessor.
			continue
		}
		if err := claim(fn, name); err != nil {
			return nil, err
		}
		targetFn := spec.funcName(target)
		fmt.Fprintf(&buf, "// %s is an alias for [%s]. Treat it as read-only.\nfunc %s() *ui.SVG { return loadRaw(%q, svg%s) }\n\n", fn, targetFn, fn, target, targetFn)
	}
	return buf.Bytes(), nil
}

func formatAndWrite(outFile string, raw []byte) error {
	formatted, err := format.Source(raw)
	if err != nil {
		return err
	}
	return os.WriteFile(outFile, formatted, 0644)
}

func generatePackage(pkgName, dir, headerComment string, specialNames map[string]string) error {
	spec, err := scanIconPackage(pkgName, dir, headerComment, specialNames)
	if err != nil {
		return err
	}
	raw, err := renderIconPackage(spec)
	if err != nil {
		return err
	}
	return formatAndWrite(filepath.Join(dir, pkgName+".go"), raw)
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
