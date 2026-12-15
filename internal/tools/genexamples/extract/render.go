package extract

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const switchFileOverheadLines = 9

// FormatGoStringLiteral returns a raw Go string literal when s contains neither
// backticks nor carriage returns, and falls back to strconv.Quote otherwise.
func FormatGoStringLiteral(s string) string {
	if !strings.ContainsAny(s, "`\r") {
		return "`" + s + "`"
	}
	return strconv.Quote(s)
}

type preparedExample struct {
	code       string
	sourcePath string
	literal    string
	caseLines  int
}

func prepareExamples(examples []Example, maxLines int) ([]preparedExample, error) {
	items := make([]preparedExample, len(examples))
	for i, ex := range examples {
		lit := FormatGoStringLiteral(ex.Snippet)
		lines := 2 + strings.Count(lit, "\n") // "case ...:\n" + "return ..., ..., true\n"
		if maxLines > 0 && switchFileOverheadLines+lines > maxLines {
			// Fall back to a single-line quoted literal so long raw snippets fit the budget.
			lit = strconv.Quote(ex.Snippet)
			lines = 2
		}
		if maxLines > 0 && switchFileOverheadLines+lines > maxLines {
			return nil, fmt.Errorf("example %s requires at least %d generated lines, exceeding max-lines %d", ex.Code, switchFileOverheadLines+lines, maxLines)
		}
		items[i] = preparedExample{
			code:       ex.Code,
			sourcePath: ex.SourcePath,
			literal:    lit,
			caseLines:  lines,
		}
	}
	return items, nil
}

// RenderFiles formats the generated switch lookup file(s). When maxLines > 0
// and the single-file output exceeds maxLines, examples are partitioned in one
// linear pass into sorted shard files (<stem>_part01.go, ...) with a thin
// dispatcher in baseName, strictly enforcing lineCount <= maxLines on every
// emitted file (singleton, shards, and dispatcher).
func RenderFiles(baseName, pkgName string, examples []Example, maxLines int) ([]GeneratedFile, error) {
	if maxLines < 0 {
		return nil, fmt.Errorf("invalid max-lines %d: must be >= 0", maxLines)
	}
	sorted := slices.Clone(examples)
	slices.SortFunc(sorted, func(a, b Example) int {
		return strings.Compare(a.Code, b.Code)
	})

	items, err := prepareExamples(sorted, maxLines)
	if err != nil {
		return nil, err
	}

	totalEstimated := switchFileOverheadLines
	for _, item := range items {
		totalEstimated += item.caseLines
	}

	if maxLines == 0 || totalEstimated <= maxLines || len(items) == 0 {
		single, err := renderSwitchFile(pkgName, "compiledGalleryExample", items)
		if err != nil {
			return nil, err
		}
		if maxLines == 0 || lineCount(single) <= maxLines {
			return []GeneratedFile{{Name: baseName, Content: single}}, nil
		}
		if len(items) <= 1 {
			return nil, fmt.Errorf("generated %s has %d lines, exceeding max-lines %d", baseName, lineCount(single), maxLines)
		}
	}

	stem := strings.TrimSuffix(baseName, ".go")
	var (
		shards     []GeneratedFile
		shardEnds  []string
		shardFuncs []string
		idx        int
	)
	for idx < len(items) {
		partNum := len(shards) + 1
		funcName := fmt.Sprintf("compiledGalleryExamplePart%02d", partNum)
		fileName := fmt.Sprintf("%s_part%02d.go", stem, partNum)

		end := idx + 1
		used := switchFileOverheadLines + items[idx].caseLines
		for end < len(items) && used+items[end].caseLines <= maxLines {
			used += items[end].caseLines
			end++
		}

		// Format once; shrink if gofmt ever adds unexpected lines.
		var content []byte
		for {
			content, err = renderSwitchFile(pkgName, funcName, items[idx:end])
			if err != nil {
				return nil, err
			}
			if lineCount(content) <= maxLines {
				break
			}
			if end == idx+1 {
				return nil, fmt.Errorf("generated %s (example %s) has %d lines, exceeding max-lines %d", fileName, items[idx].code, lineCount(content), maxLines)
			}
			end--
		}

		shards = append(shards, GeneratedFile{Name: fileName, Content: content})
		shardEnds = append(shardEnds, items[end-1].code)
		shardFuncs = append(shardFuncs, funcName)
		idx = end
	}

	dispatcher, err := renderDispatcherFile(pkgName, shardEnds, shardFuncs)
	if err != nil {
		return nil, err
	}
	if maxLines > 0 && lineCount(dispatcher) > maxLines {
		return nil, fmt.Errorf("generated dispatcher %s has %d lines across %d shards, exceeding max-lines %d", baseName, lineCount(dispatcher), len(shards), maxLines)
	}

	out := make([]GeneratedFile, 0, len(shards)+1)
	out = append(out, GeneratedFile{Name: baseName, Content: dispatcher})
	out = append(out, shards...)
	return out, nil
}

func renderSwitchFile(pkgName, funcName string, items []preparedExample) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\n", pkgName)
	fmt.Fprintf(&b, "func %s(code string) (string, string, bool) {\n", funcName)
	if len(items) > 0 {
		b.WriteString("\tswitch code {\n")
		for _, item := range items {
			fmt.Fprintf(&b, "\tcase %s:\n", strconv.Quote(item.code))
			fmt.Fprintf(&b, "\t\treturn %s, %s, true\n", item.literal, strconv.Quote(item.sourcePath))
		}
		b.WriteString("\t}\n")
	}
	b.WriteString("\treturn \"\", \"\", false\n}\n")
	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated %s: %w", funcName, err)
	}
	return formatted, nil
}

func renderDispatcherFile(pkgName string, shardEnds, shardFuncs []string) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(generatedHeader)
	fmt.Fprintf(&b, "package %s\n\n", pkgName)
	b.WriteString("func compiledGalleryExample(code string) (string, string, bool) {\n")
	b.WriteString("\tswitch {\n")
	for i := range shardEnds {
		fmt.Fprintf(&b, "\tcase code <= %s:\n", strconv.Quote(shardEnds[i]))
		fmt.Fprintf(&b, "\t\treturn %s(code)\n", shardFuncs[i])
	}
	b.WriteString("\t}\n")
	b.WriteString("\treturn \"\", \"\", false\n}\n")
	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated dispatcher: %w", err)
	}
	return formatted, nil
}

func lineCount(data []byte) int {
	n := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

func isShardFile(name, stem string) bool {
	prefix := stem + "_part"
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".go") {
		return false
	}
	digits := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".go")
	if len(digits) < 2 {
		return false
	}
	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	return true
}

func checkGeneratedTarget(path string) (exists bool, err error) {
	info, statErr := os.Lstat(path)
	if errors.Is(statErr, os.ErrNotExist) {
		return false, nil
	}
	if statErr != nil {
		return false, fmt.Errorf("stat %s: %w", path, statErr)
	}
	if !info.Mode().IsRegular() {
		return true, fmt.Errorf("refusing to touch non-regular file %s", path)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		return true, fmt.Errorf("read %s: %w", path, readErr)
	}
	if !bytes.HasPrefix(data, []byte(generatedHeader)) {
		return true, fmt.Errorf("refusing to overwrite or delete non-generated file %s", path)
	}
	return true, nil
}

// SyncDir compares (when checkOnly is true) or atomically writes generated
// files rooted at outPath and detects/removes stale generated shard files.
// Any conflicting non-generated or non-regular file aborts before disk writes.
func SyncDir(outPath, pkgName string, examples []Example, maxLines int, checkOnly bool) error {
	dir := filepath.Dir(outPath)
	baseName := filepath.Base(outPath)
	stem := strings.TrimSuffix(baseName, ".go")

	files, err := RenderFiles(baseName, pkgName, examples, maxLines)
	if err != nil {
		return err
	}
	expected := make(map[string][]byte, len(files))
	for _, f := range files {
		expected[f.Name] = f.Content
	}

	existingShards, err := listExistingShards(dir, stem)
	if err != nil {
		return err
	}

	// Preflight ownership verification on every planned output and matching shard
	// before modifying or removing anything on disk.
	checked := make(map[string]bool, len(files)+len(existingShards))
	for _, f := range files {
		target := filepath.Join(dir, f.Name)
		checked[f.Name] = true
		if _, err := checkGeneratedTarget(target); err != nil {
			return err
		}
	}
	for _, shard := range existingShards {
		if checked[shard] {
			continue
		}
		target := filepath.Join(dir, shard)
		if _, err := checkGeneratedTarget(target); err != nil {
			return err
		}
	}

	if checkOnly {
		var problems []string
		for _, f := range files {
			target := filepath.Join(dir, f.Name)
			got, readErr := os.ReadFile(target)
			if readErr != nil {
				problems = append(problems, fmt.Sprintf("missing %s", target))
				continue
			}
			if !bytes.Equal(got, f.Content) {
				problems = append(problems, fmt.Sprintf("stale %s", target))
			}
		}
		for _, shard := range existingShards {
			if _, keep := expected[shard]; !keep {
				problems = append(problems, fmt.Sprintf("unexpected stale shard %s", filepath.Join(dir, shard)))
			}
		}
		if len(problems) > 0 {
			return fmt.Errorf("generated gallery examples are out of date (%s); run python3 scripts/generate-gallery-examples.py", strings.Join(problems, "; "))
		}
		return nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output dir %s: %w", dir, err)
	}
	for _, f := range files {
		target := filepath.Join(dir, f.Name)
		if existing, readErr := os.ReadFile(target); readErr == nil && bytes.Equal(existing, f.Content) {
			continue
		}
		if err := writeFileAtomic(target, f.Content); err != nil {
			return err
		}
	}
	for _, shard := range existingShards {
		if _, keep := expected[shard]; !keep {
			if err := os.Remove(filepath.Join(dir, shard)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove stale shard %s: %w", shard, err)
			}
		}
	}
	return nil
}

func listExistingShards(dir, stem string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read output dir %s: %w", dir, err)
	}
	var shards []string
	for _, entry := range entries {
		if isShardFile(entry.Name(), stem) {
			shards = append(shards, entry.Name())
		}
	}
	slices.Sort(shards)
	return shards, nil
}

func writeFileAtomic(target string, content []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".genexamples-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", tmpName, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("replace %s: %w", target, err)
	}
	cleanup = false
	return nil
}
