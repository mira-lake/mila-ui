package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// TextEdit represents a surgical byte-offset replacement in one Go source file.
type TextEdit struct {
	Start   int
	End     int
	Replace string
}

func applyEdits(src []byte, edits []TextEdit) ([]byte, error) {
	if len(edits) == 0 {
		return src, nil
	}
	sorted := make([]TextEdit, len(edits))
	copy(sorted, edits)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Start != sorted[j].Start {
			return sorted[i].Start < sorted[j].Start
		}
		return sorted[i].End < sorted[j].End
	})

	var out bytes.Buffer
	out.Grow(len(src))
	cursor := 0
	for _, e := range sorted {
		if e.Start < 0 || e.End < e.Start || e.End > len(src) {
			return nil, fmt.Errorf("invalid edit span [%d:%d] for file length %d", e.Start, e.End, len(src))
		}
		if e.Start < cursor {
			return nil, fmt.Errorf("overlapping edit span [%d:%d] before cursor %d", e.Start, e.End, cursor)
		}
		out.Write(src[cursor:e.Start])
		out.WriteString(e.Replace)
		cursor = e.End
	}
	out.Write(src[cursor:])

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format edited Go source: %w", err)
	}
	return formatted, nil
}

func offsetOf(fset *token.FileSet, pos token.Pos) int {
	return fset.PositionFor(pos, false).Offset
}

func lineOf(fset *token.FileSet, pos token.Pos) int {
	return fset.PositionFor(pos, false).Line
}

func nodeSnippet(fset *token.FileSet, src []byte, node ast.Node) string {
	start := offsetOf(fset, node.Pos())
	end := offsetOf(fset, node.End())
	if start < 0 || end < start || end > len(src) {
		return ""
	}
	s := strings.TrimSpace(string(src[start:end]))
	if len(s) > 160 {
		return s[:157] + "..."
	}
	return s
}

func nodeBytes(fset *token.FileSet, src []byte, node ast.Node) string {
	start := offsetOf(fset, node.Pos())
	end := offsetOf(fset, node.End())
	if start < 0 || end < start || end > len(src) {
		return ""
	}
	return string(src[start:end])
}

// removeKVEdits builds non-overlapping edits removing the selected element
// indices from a composite literal while preserving surrounding comments.
func removeKVEdits(fset *token.FileSet, src []byte, lit *ast.CompositeLit, indices []int) []TextEdit {
	if len(indices) == 0 {
		return nil
	}
	sortedIdx := make([]int, len(indices))
	copy(sortedIdx, indices)
	sort.Ints(sortedIdx)

	// If removing every element in the composite literal, collapse inside braces
	// cleanly unless standalone comments live between braces.
	if len(sortedIdx) == len(lit.Elts) {
		innerStart := offsetOf(fset, lit.Lbrace) + 1
		innerEnd := offsetOf(fset, lit.Rbrace)
		if innerStart <= innerEnd && !bytes.Contains(src[innerStart:innerEnd], []byte("//")) && !bytes.Contains(src[innerStart:innerEnd], []byte("/*")) {
			return []TextEdit{{Start: innerStart, End: innerEnd, Replace: ""}}
		}
	}

	var edits []TextEdit
	for _, idx := range sortedIdx {
		elt := lit.Elts[idx]
		start := offsetOf(fset, elt.Pos())
		end := offsetOf(fset, elt.End())

		// Consume a trailing comma if present directly after the element.
		after := skipHorizontalSpace(src, end)
		hasTrailingComma := after < len(src) && src[after] == ','
		if hasTrailingComma {
			end = after + 1
			// If nothing else remains on this line before newline, consume trailing
			// spaces and the newline too so we don't leave a blank gap.
			tail := skipHorizontalSpace(src, end)
			if tail < len(src) && src[tail] == '\n' {
				end = tail + 1
				// Also back up across leading indentation on the same line if nothing precedes start.
				lineStart := start
				for lineStart > 0 && (src[lineStart-1] == ' ' || src[lineStart-1] == '\t') {
					lineStart--
				}
				if lineStart == 0 || src[lineStart-1] == '\n' {
					start = lineStart
				}
			} else if tail > end {
				end = tail
			}
		} else {
			// Last element on a single line without a trailing comma: eat preceding comma.
			before := start
			for before > 0 && (src[before-1] == ' ' || src[before-1] == '\t') {
				before--
			}
			if before > 0 && src[before-1] == ',' {
				start = before - 1
			}
		}
		edits = append(edits, TextEdit{Start: start, End: end, Replace: ""})
	}
	return coalesceAdjacentEdits(edits)
}

func coalesceAdjacentEdits(edits []TextEdit) []TextEdit {
	if len(edits) <= 1 {
		return edits
	}
	sort.Slice(edits, func(i, j int) bool {
		if edits[i].Start != edits[j].Start {
			return edits[i].Start < edits[j].Start
		}
		return edits[i].End < edits[j].End
	})
	out := []TextEdit{edits[0]}
	for _, cur := range edits[1:] {
		last := &out[len(out)-1]
		if cur.Start <= last.End && last.Replace == "" && cur.Replace == "" {
			if cur.End > last.End {
				last.End = cur.End
			}
			continue
		}
		out = append(out, cur)
	}
	return out
}

func skipHorizontalSpace(src []byte, pos int) int {
	for pos < len(src) && (src[pos] == ' ' || src[pos] == '\t') {
		pos++
	}
	return pos
}

// removeStructFieldNameEdits removes specific field names from a struct Field.
func removeStructFieldNameEdits(fset *token.FileSet, src []byte, field *ast.Field, removeNames map[string]bool) []TextEdit {
	if len(field.Names) == 0 {
		return nil
	}
	var kept []*ast.Ident
	for _, id := range field.Names {
		if !removeNames[id.Name] {
			kept = append(kept, id)
		}
	}
	if len(kept) == len(field.Names) {
		return nil
	}
	if len(kept) == 0 {
		start := offsetOf(fset, field.Pos())
		end := offsetOf(fset, field.End())
		if field.Comment != nil {
			end = offsetOf(fset, field.Comment.End())
		}
		// Expand to full line boundaries when standalone on its line.
		lineStart := start
		for lineStart > 0 && (src[lineStart-1] == ' ' || src[lineStart-1] == '\t') {
			lineStart--
		}
		if lineStart == 0 || src[lineStart-1] == '\n' {
			start = lineStart
		}
		tail := skipHorizontalSpace(src, end)
		if tail < len(src) && src[tail] == '\n' {
			end = tail + 1
		}
		return []TextEdit{{Start: start, End: end, Replace: ""}}
	}

	// Partial removal from a multi-name declaration like `Label, ReduceMotion string`:
	// replace just the name list span up to the type expression.
	firstStart := offsetOf(fset, field.Names[0].Pos())
	lastEnd := offsetOf(fset, field.Names[len(field.Names)-1].End())
	names := make([]string, len(kept))
	for i, id := range kept {
		names[i] = id.Name
	}
	return []TextEdit{{Start: firstStart, End: lastEnd, Replace: strings.Join(names, ", ")}}
}

// ensureImportEdit returns the package identifier to use for importPath and an
// optional TextEdit inserting the import if it is not yet imported.
// If preferredAlias collides with an existing import or local identifier in the
// file, an alternate alias (e.g. "uiprop") is chosen automatically.
func ensureImportEdit(fset *token.FileSet, src []byte, file *ast.File, importPath, preferredAlias string) (string, *TextEdit) {
	existingAliases := make(map[string]bool)
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		alias := defaultImportAlias(p)
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		if p == importPath {
			if alias == "_" || alias == "." {
				break
			}
			return alias, nil
		}
		existingAliases[alias] = true
	}

	usedIdents := collectFileIdentNames(file)
	alias := preferredAlias
	needExplicitAlias := false
	if existingAliases[alias] || usedIdents[alias] {
		needExplicitAlias = true
		candidates := []string{"ui" + preferredAlias, preferredAlias + "pkg"}
		chosen := ""
		for _, c := range candidates {
			if !existingAliases[c] && !usedIdents[c] {
				chosen = c
				break
			}
		}
		if chosen == "" {
			for n := 2; ; n++ {
				c := fmt.Sprintf("ui%s%d", preferredAlias, n)
				if !existingAliases[c] && !usedIdents[c] {
					chosen = c
					break
				}
			}
		}
		alias = chosen
	}

	var specLine string
	if needExplicitAlias || alias != defaultImportAlias(importPath) {
		specLine = fmt.Sprintf("\t%s %q\n", alias, importPath)
	} else {
		specLine = fmt.Sprintf("\t%q\n", importPath)
	}

	// Find an existing import declaration.
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			continue
		}
		if gen.Lparen.IsValid() {
			insertAt := offsetOf(fset, gen.Rparen)
			return alias, &TextEdit{Start: insertAt, End: insertAt, Replace: specLine}
		}
		// Single-line import `import "foo"`: expand into grouped import block.
		if len(gen.Specs) == 1 {
			specStart := offsetOf(fset, gen.Specs[0].Pos())
			specEnd := offsetOf(fset, gen.Specs[0].End())
			existingSpec := string(src[specStart:specEnd])
			replacement := fmt.Sprintf("(\n\t%s\n%s)", existingSpec, specLine)
			return alias, &TextEdit{Start: specStart, End: specEnd, Replace: replacement}
		}
	}

	// No existing import block: insert after package clause.
	pkgEnd := offsetOf(fset, file.Name.End())
	insertion := fmt.Sprintf("\n\nimport (\n%s)\n", specLine)
	return alias, &TextEdit{Start: pkgEnd, End: pkgEnd, Replace: insertion}
}

func defaultImportAlias(importPath string) string {
	idx := strings.LastIndex(importPath, "/")
	if idx >= 0 {
		return importPath[idx+1:]
	}
	return importPath
}

func collectFileIdentNames(file *ast.File) map[string]bool {
	names := make(map[string]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.SelectorExpr:
			// Inspect receiver X, not selector field/method Sel.
			ast.Inspect(x.X, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok {
					names[id.Name] = true
				}
				return true
			})
			return false
		case *ast.KeyValueExpr:
			// Ignore struct literal field keys; only values reference variables.
			ast.Inspect(x.Value, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok {
					names[id.Name] = true
				}
				return true
			})
			return false
		case *ast.Ident:
			names[x.Name] = true
		}
		return true
	})
	return names
}
