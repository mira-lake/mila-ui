package main

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

type componentExample struct {
	DocPath   string   `json:"doc_path"`
	Overview  string   `json:"overview"`
	Examples  []string `json:"examples"`
	Truncated bool     `json:"truncated,omitempty"`
}

func getExample(source fs.FS, target string) (componentExample, error) {
	catalog, err := readCatalog(source)
	if err != nil {
		return componentExample{}, err
	}
	file := catalog.resolveGuide(target)
	if file == "" {
		return componentExample{}, fmt.Errorf("no component guide for %q", target)
	}
	data, err := fs.ReadFile(source, file)
	if err != nil {
		return componentExample{}, err
	}
	return extractExample(file, string(data)), nil
}

func (c componentCatalog) resolveGuide(target string) string {
	for _, m := range c.modules {
		for _, f := range m.forms {
			if strings.EqualFold(f.Code, target) {
				return f.DocPath
			}
		}
	}
	// A filename is matched against known guides, never used as a path.
	direct := "docs/components/" + target
	if strings.HasSuffix(target, ".md") {
		if _, ok := c.guides[direct]; ok {
			return direct
		}
		return ""
	}
	pkg := normalizePackage(target)
	guides := c.guidesForPackage(pkg)
	if len(guides) > 0 {
		return guides[0]
	}
	if _, ok := c.guides[direct+".md"]; ok {
		return direct + ".md"
	}
	return ""
}

// These foundation packages share examples in guides owned by other packages.
var sharedGuides = map[string]string{
	"ui/icons":        "docs/components/icon-picker.md",
	"ui/icons/brands": "docs/components/project-navigation.md",
	"ui/motion":       "docs/components/foundation.md",
}

func (c componentCatalog) guidesForPackage(pkg string) []string {
	var guides []string
	for _, file := range sortedKeys(c.guides) {
		if c.guides[file].pkg == pkg {
			guides = append(guides, file)
		}
	}
	// Prefer the guide named for the package over guides for individual forms.
	if shared := sharedGuides[pkg]; shared != "" {
		if _, exists := c.guides[shared]; exists && !slices.Contains(guides, shared) {
			guides = append(guides, shared)
		}
	}
	stem := path.Base(pkg)
	slices.SortStableFunc(guides, func(a, b string) int {
		match := func(file string) bool {
			return strings.ReplaceAll(strings.TrimSuffix(path.Base(file), ".md"), "-", "") == stem
		}
		if match(a) == match(b) {
			return 0
		}
		if match(a) {
			return -1
		}
		return 1
	})
	return guides
}

func normalizePackage(pkg string) string {
	pkg = strings.TrimPrefix(strings.TrimSpace(pkg), modulePath+"/")
	if !strings.HasPrefix(pkg, "ui/") {
		pkg = "ui/" + pkg
	}
	return pkg
}

func guideOverview(data string) string {
	var paragraphs []string
	var current []string
	for raw := range strings.Lines(data) {
		line := strings.TrimSpace(raw)
		boundary := strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "Example imports") ||
			fence(raw) != "" || strings.HasPrefix(line, "|")
		if boundary || line == "" {
			if len(current) > 0 {
				paragraphs = append(paragraphs, strings.Join(current, " "))
				current = nil
			}
			// Some guides put a form table before the introduction.
			if boundary && (len(paragraphs) > 0 || !strings.HasPrefix(line, "|")) {
				break
			}
			continue
		}
		if !strings.HasPrefix(line, "# ") && !strings.HasPrefix(line, "Maintenance:") {
			current = append(current, line)
		}
	}
	if len(current) > 0 {
		paragraphs = append(paragraphs, strings.Join(current, " "))
	}
	return strings.Join(paragraphs, "\n\n")
}

func extractExample(file, data string) componentExample {
	const (
		maxOverview = 1000
		maxExamples = 5
		maxCode     = 8000
	)
	overview := guideOverview(data)
	result := componentExample{DocPath: file, Overview: boundedText(overview, maxOverview), Examples: []string{}}
	result.Truncated = len(result.Overview) < len(overview)
	remaining := maxCode
	var marker string
	var isGo bool
	var code strings.Builder
	for _, line := range strings.Split(data, "\n") {
		trimmed := strings.TrimSpace(line)
		candidate := fence(line)
		if marker == "" {
			if candidate != "" {
				marker = candidate
				info := strings.Fields(trimmed[len(marker):])
				isGo = len(info) > 0 && strings.EqualFold(info[0], "go")
			}
			continue
		}
		if strings.HasPrefix(candidate, marker) && strings.TrimSpace(trimmed[len(candidate):]) == "" {
			if isGo {
				if len(result.Examples) == maxExamples || remaining == 0 {
					result.Truncated = true
					break
				}
				example := strings.TrimRight(code.String(), "\n")
				short := boundedText(example, remaining)
				result.Examples = append(result.Examples, short)
				result.Truncated = result.Truncated || len(short) < len(example)
				remaining -= len(short)
				code.Reset()
			}
			marker = ""
			continue
		}
		if isGo {
			code.WriteString(line)
			code.WriteByte('\n')
		}
	}
	return result
}

func fence(raw string) string {
	line := strings.TrimLeft(raw, " ")
	if len(raw)-len(line) > 3 || len(line) < 3 || line[0] != '`' && line[0] != '~' {
		return ""
	}
	i := 1
	for i < len(line) && line[i] == line[0] {
		i++
	}
	if i < 3 {
		return ""
	}
	return line[:i]
}

func boundedText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	if line := strings.LastIndexByte(s[:limit], '\n'); line > limit/2 {
		limit = line
	}
	return s[:limit]
}
