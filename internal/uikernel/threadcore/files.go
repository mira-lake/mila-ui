package threadcore

import (
	"path"
	"strings"
)

// FileKind classifies how FilesPanel presents a document inside its viewer or
// editor pane. FileKindAuto infers the presentation kind from the path extension.
type FileKind uint8

// Canonical file presentation kinds.
const (
	FileKindAuto FileKind = iota
	FileKindMarkdown
	FileKindCode
	FileKindImage
	FileKindHTML
	FileKindBinary
)

// ResolveFileKind returns explicit non-auto kinds unchanged and otherwise
// infers FileKind from the lowercase file extension of baseName (such as
// pathcore.LiteralBase(filePath)).
func ResolveFileKind(baseName string, kind FileKind) FileKind {
	switch kind {
	case FileKindMarkdown, FileKindCode, FileKindImage, FileKindHTML, FileKindBinary:
		return kind
	}
	ext := path.Ext(baseName)
	if !isASCIIString(ext) {
		ext = strings.ToLower(ext)
	}
	switch len(ext) {
	case 3:
		if strings.EqualFold(ext, ".md") {
			return FileKindMarkdown
		}
	case 4:
		switch {
		case strings.EqualFold(ext, ".mdx"):
			return FileKindMarkdown
		case strings.EqualFold(ext, ".png"),
			strings.EqualFold(ext, ".jpg"),
			strings.EqualFold(ext, ".gif"),
			strings.EqualFold(ext, ".svg"):
			return FileKindImage
		case strings.EqualFold(ext, ".htm"):
			return FileKindHTML
		}
	case 5:
		switch {
		case strings.EqualFold(ext, ".jpeg"),
			strings.EqualFold(ext, ".webp"):
			return FileKindImage
		case strings.EqualFold(ext, ".html"):
			return FileKindHTML
		}
	case 9:
		if strings.EqualFold(ext, ".markdown") {
			return FileKindMarkdown
		}
	}
	return FileKindCode
}

// ResolveDocumentKind resolves the effective presentation kind for a document,
// prioritizing Binary over explicit or inferred kinds.
func ResolveDocumentKind(hasDoc bool, filePath string, kind FileKind, binary bool) FileKind {
	if !hasDoc {
		return FileKindAuto
	}
	if binary {
		return FileKindBinary
	}
	return ResolveFileKind(filePath, kind)
}

// IsPreviewableKind reports whether kind supports rendered preview mode.
func IsPreviewableKind(kind FileKind) bool {
	return kind == FileKindImage || kind == FileKindHTML
}

// SupportsDualPreviewSource reports whether a document can toggle between
// rendered preview and raw source code.
func SupportsDualPreviewSource(hasDoc bool, kind FileKind, content string, loading, hasError, tooLarge, binary bool) bool {
	if !hasDoc || loading || hasError || tooLarge || binary {
		return false
	}
	switch kind {
	case FileKindHTML, FileKindImage:
		return content != ""
	default:
		return false
	}
}

// ShowsCodeEditor reports whether a document renders inside the code editor.
func ShowsCodeEditor(hasDoc bool, kind FileKind, content string, loading, hasError, tooLarge, binary, previewMode bool) bool {
	if !hasDoc || loading || hasError || tooLarge || binary {
		return false
	}
	if kind == FileKindCode {
		return true
	}
	return (kind == FileKindHTML || kind == FileKindImage) && !previewMode && content != ""
}

// NormalizeFilesTabSize clamps explicit tab widths to supported values (2, 4,
// or 8), mapping all other values to 0 (language default).
func NormalizeFilesTabSize(size int) int {
	switch size {
	case 2, 4, 8:
		return size
	default:
		return 0
	}
}

// ResolveOpenFiles deduplicates non-empty open file paths and ensures
// activeDocPath is represented when non-empty.
func ResolveOpenFiles(openFiles []string, activeDocPath string) []string {
	if len(openFiles) == 0 {
		if activeDocPath != "" {
			return []string{activeDocPath}
		}
		return nil
	}
	seen := make(map[string]bool, len(openFiles)+1)
	out := make([]string, 0, len(openFiles)+1)
	for _, p := range openFiles {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if activeDocPath != "" && !seen[activeDocPath] {
		out = append(out, activeDocPath)
	}
	return out
}

// ComputeVisibleFileTabs computes the contiguous subset of tab indices fitting
// within availW and reports whether an overflow dropdown is required. All
// floating-point inputs are finite-guarded and dst is reused with zero heap
// allocations in steady state.
func ComputeVisibleFileTabs(widths []float32, activeIdx int, availW, tabGap, overflowBtnW float32, dst []int) ([]int, bool) {
	n := len(widths)
	if n == 0 {
		return dst[:0], false
	}
	if !isFiniteFloat32(tabGap) || tabGap < 0 {
		tabGap = 0
	}
	if !isFiniteFloat32(overflowBtnW) || overflowBtnW < 0 {
		overflowBtnW = 0
	}
	dst = dst[:0]
	if !IsFinitePositive(availW) {
		for i := range n {
			dst = append(dst, i)
		}
		return dst, false
	}

	widthAt := func(i int) float32 {
		w := widths[i]
		if !isFiniteFloat32(w) || w < 0 {
			return 0
		}
		return w
	}

	totalW := float32(0)
	for i := range n {
		totalW += widthAt(i)
		if i > 0 {
			totalW += tabGap
		}
	}
	if totalW <= availW+0.5 {
		for i := range n {
			dst = append(dst, i)
		}
		return dst, false
	}

	budget := max(float32(0), availW-overflowBtnW)
	if activeIdx < 0 || activeIdx >= n {
		activeIdx = 0
	}

	// Fill left-to-right greedily when the active tab fits inside the prefix.
	used := float32(0)
	activeInPrefix := false
	for i := range n {
		need := widthAt(i)
		if len(dst) > 0 {
			need += tabGap
		}
		if len(dst) > 0 && used+need > budget+0.5 {
			break
		}
		dst = append(dst, i)
		used += need
		if i == activeIdx {
			activeInPrefix = true
		}
	}
	if activeInPrefix {
		return dst, len(dst) < n
	}

	// Anchor a contiguous window around activeIdx so the active tab stays visible.
	start := activeIdx
	used = widthAt(activeIdx)
	for start > 0 {
		need := widthAt(start-1) + tabGap
		if used+need > budget+0.5 {
			break
		}
		start--
		used += need
	}
	end := activeIdx
	for end+1 < n {
		need := widthAt(end+1) + tabGap
		if used+need > budget+0.5 {
			break
		}
		end++
		used += need
	}
	dst = dst[:0]
	for i := start; i <= end; i++ {
		dst = append(dst, i)
	}
	return dst, len(dst) < n
}

// PruneStringMap deletes keys from m that are absent from liveKeys (or clears m
// when liveKeys is empty).
func PruneStringMap[V any](m map[string]V, liveKeys []string) {
	if len(m) == 0 {
		return
	}
	if len(liveKeys) == 0 {
		clear(m)
		return
	}
	live := make(map[string]struct{}, len(liveKeys))
	for _, k := range liveKeys {
		live[k] = struct{}{}
	}
	for k := range m {
		if _, ok := live[k]; !ok {
			delete(m, k)
		}
	}
}

// FileTreeSig captures the complete comparable structural and metadata
// signature of one visited node in a directory tree. Type parameter R holds
// the complete comparable file-source reference identity and I holds an opaque
// comparable icon token (such as a pointer identity).
type FileTreeSig[R comparable, I comparable] struct {
	ParentIdx       int
	ID              string
	Name            string
	Path            string
	Ref             R
	Icon            I
	Directory       bool
	Loaded          bool
	Loading         bool
	Partial         bool
	Modified        bool
	ContainsChanges bool
	Ignored         bool
	ReadOnly        bool
	Status          string
	StatusLabel     string
	StatusTone      uint8
	ErrText         string
	LinkTarget      string
	ChildCount      int
}

// FileTreeSigAdapter supplies zero-copy read access to caller-owned tree nodes
// for MatchFileTreeSig and BuildFileTreeSigInto.
type FileTreeSigAdapter[N comparable, R comparable, I comparable] struct {
	IsNil    func(N) bool
	Sig      func(node N, parentIdx int) FileTreeSig[R, I]
	Children func(N) []N
}

// MatchFileTreeSig checks whether roots match prev in deduplicated preorder
// (including effective parent indices for cycle/restructuring detection) and
// returns the unique changed-file count. In steady state with a reusable
// visited map it allocates zero heap memory.
func MatchFileTreeSig[N comparable, R comparable, I comparable](
	roots []N,
	prev []FileTreeSig[R, I],
	visited map[N]struct{},
	adapter FileTreeSigAdapter[N, R, I],
) (matched bool, changedCount int) {
	if len(roots) == 0 {
		return len(prev) == 0, 0
	}
	_, idx, changed, ok := walkFileTreeSig(roots, -1, prev, nil, visited, 0, 0, false, adapter)
	return ok && idx == len(prev), changed
}

// BuildFileTreeSigInto writes the deduplicated preorder signature of roots into
// buf, clearing any shrunk tail so discarded strings and icon tokens do not
// remain pinned, and returns the resulting slice and changed-file count.
func BuildFileTreeSigInto[N comparable, R comparable, I comparable](
	roots []N,
	buf []FileTreeSig[R, I],
	visited map[N]struct{},
	adapter FileTreeSigAdapter[N, R, I],
) ([]FileTreeSig[R, I], int) {
	oldLen := len(buf)
	if len(roots) == 0 {
		if oldLen > 0 {
			clear(buf)
		}
		return buf[:0], 0
	}
	if cap(buf) < len(roots) {
		buf = make([]FileTreeSig[R, I], 0, len(roots))
		oldLen = 0
	}
	out, _, changed, _ := walkFileTreeSig(roots, -1, nil, buf[:0], visited, 0, 0, true, adapter)
	if len(out) < oldLen {
		clear(buf[len(out):oldLen])
	}
	return out, changed
}

func walkFileTreeSig[N comparable, R comparable, I comparable](
	list []N,
	parentIdx int,
	prev, out []FileTreeSig[R, I],
	visited map[N]struct{},
	idx, changedCount int,
	building bool,
	adapter FileTreeSigAdapter[N, R, I],
) ([]FileTreeSig[R, I], int, int, bool) {
	for _, n := range list {
		if adapter.IsNil != nil && adapter.IsNil(n) {
			continue
		}
		if _, seen := visited[n]; seen {
			continue
		}
		visited[n] = struct{}{}
		curIdx := idx
		sig := adapter.Sig(n, parentIdx)
		if building {
			out = append(out, sig)
		} else if curIdx >= len(prev) || prev[curIdx] != sig {
			return out, idx, changedCount, false
		}
		idx++
		if !sig.Directory && (sig.Modified || sig.ContainsChanges) {
			changedCount++
		}
		children := adapter.Children(n)
		if len(children) > 0 {
			var ok bool
			out, idx, changedCount, ok = walkFileTreeSig(children, curIdx, prev, out, visited, idx, changedCount, building, adapter)
			if !ok {
				return out, idx, changedCount, false
			}
		}
	}
	return out, idx, changedCount, true
}
