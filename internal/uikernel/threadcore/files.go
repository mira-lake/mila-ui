package threadcore

import (
	"path"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
	if !kernelbase.IsASCII(ext) {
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

// FileDisplay captures whether a loaded document can show a source editor.
// An editable source can be empty, while an image may have no source at all.
type FileDisplay struct {
	Kind             FileKind
	Ready, HasSource bool
}

// SupportsDualPreviewSource reports whether the host supplied both modes.
func (d FileDisplay) SupportsDualPreviewSource() bool {
	return d.Ready && d.HasSource && (d.Kind == FileKindHTML || d.Kind == FileKindImage)
}

// ShowsCodeEditor reports whether to mount and retain the code editor.
func (d FileDisplay) ShowsCodeEditor(preview bool) bool {
	return d.Ready && (d.Kind == FileKindCode || (!preview && d.SupportsDualPreviewSource()))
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
	tabGap = kernelbase.ClampNonNeg32(tabGap)
	overflowBtnW = kernelbase.ClampNonNeg32(overflowBtnW)
	dst = dst[:0]
	if !IsFinitePositive(availW) {
		for i := range n {
			dst = append(dst, i)
		}
		return dst, false
	}

	widthAt := func(i int) float32 {
		return kernelbase.ClampNonNeg32(widths[i])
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

// PruneStringKeys calls prune with a membership predicate backed by liveKeys
// (or nil when liveKeys is empty so callers can clear their map directly).
// Small live key slices (<=16) stay stack-resident without heap allocation.
func PruneStringKeys(liveKeys []string, prune func(isLive func(string) bool)) {
	if prune == nil {
		return
	}
	if len(liveKeys) == 0 {
		prune(nil)
		return
	}
	var live kernelbase.SmallStringSet
	live.Reset(liveKeys)
	prune(live.Contains)
	live.Reset(nil)
}

// FileTreeRef captures the comparable file-source reference identity for one
// node in a directory tree.
type FileTreeRef struct {
	Server, Session, Root, Source, Window, Path string
}

// FileTreeSig captures the complete comparable structural and metadata
// signature of one visited node in a directory tree. Icon holds an opaque
// comparable icon token (such as a pointer identity).
type FileTreeSig struct {
	ParentIdx       int
	ID              string
	Name            string
	Path            string
	Ref             FileTreeRef
	Icon            any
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

// FileTreeView supplies zero-copy read access to caller-owned tree nodes
// for MatchFileTreeSig and BuildFileTreeSigInto. RootAt and ChildAt must return
// untyped nil for nil nodes so cycle detection and nil skipping work uniformly.
type FileTreeView interface {
	RootCount() int
	RootAt(i int) any
	Sig(node any, parentIdx int) FileTreeSig
	ChildCount(node any) int
	ChildAt(node any, i int) any
}

// MatchFileTreeSig checks whether view matches prev in deduplicated preorder
// (including effective parent indices for cycle/restructuring detection) and
// returns the unique changed-file count. In steady state with a reusable
// visited map it allocates zero heap memory.
func MatchFileTreeSig(
	view FileTreeView,
	prev []FileTreeSig,
	visited map[any]struct{},
) (matched bool, changedCount int) {
	if view == nil || view.RootCount() == 0 {
		return len(prev) == 0, 0
	}
	if visited == nil {
		visited = make(map[any]struct{}, view.RootCount())
	} else {
		clear(visited)
	}
	_, idx, changed, ok := walkFileTreeRoots(view, prev, nil, visited, false)
	return ok && idx == len(prev), changed
}

// BuildFileTreeSigInto writes the deduplicated preorder signature of view into
// buf, clearing any shrunk tail so discarded strings and icon tokens do not
// remain pinned, and returns the resulting slice and changed-file count.
func BuildFileTreeSigInto(
	view FileTreeView,
	buf []FileTreeSig,
	visited map[any]struct{},
) ([]FileTreeSig, int) {
	oldLen := len(buf)
	if view == nil || view.RootCount() == 0 {
		if oldLen > 0 {
			clear(buf)
		}
		return buf[:0], 0
	}
	rootCount := view.RootCount()
	if visited == nil {
		visited = make(map[any]struct{}, rootCount)
	} else {
		clear(visited)
	}
	if cap(buf) < rootCount {
		buf = make([]FileTreeSig, 0, rootCount)
		oldLen = 0
	}
	out, _, changed, _ := walkFileTreeRoots(view, nil, buf[:0], visited, true)
	if len(out) < oldLen {
		clear(buf[len(out):oldLen])
	}
	return out, changed
}

func walkFileTreeRoots(
	view FileTreeView,
	prev, out []FileTreeSig,
	visited map[any]struct{},
	building bool,
) ([]FileTreeSig, int, int, bool) {
	idx, changedCount := 0, 0
	rootCount := view.RootCount()
	for i := range rootCount {
		n := view.RootAt(i)
		if n == nil {
			continue
		}
		var ok bool
		out, idx, changedCount, ok = walkFileTreeNode(view, n, -1, prev, out, visited, idx, changedCount, building)
		if !ok {
			return out, idx, changedCount, false
		}
	}
	return out, idx, changedCount, true
}

func walkFileTreeNode(
	view FileTreeView,
	n any,
	parentIdx int,
	prev, out []FileTreeSig,
	visited map[any]struct{},
	idx, changedCount int,
	building bool,
) ([]FileTreeSig, int, int, bool) {
	if _, seen := visited[n]; seen {
		return out, idx, changedCount, true
	}
	visited[n] = struct{}{}
	curIdx := idx
	sig := view.Sig(n, parentIdx)
	if building {
		out = append(out, sig)
	} else if curIdx >= len(prev) || prev[curIdx] != sig {
		return out, idx, changedCount, false
	}
	idx++
	if !sig.Directory && (sig.Modified || sig.ContainsChanges) {
		changedCount++
	}
	childCount := view.ChildCount(n)
	for i := range childCount {
		ch := view.ChildAt(n, i)
		if ch == nil {
			continue
		}
		var ok bool
		out, idx, changedCount, ok = walkFileTreeNode(view, ch, curIdx, prev, out, visited, idx, changedCount, building)
		if !ok {
			return out, idx, changedCount, false
		}
	}
	return out, idx, changedCount, true
}
