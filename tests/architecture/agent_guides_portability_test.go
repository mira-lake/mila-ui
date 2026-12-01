package architecture_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	agentGuidesSourceDir = ".agents/skills/mila-ui/references/components"
	agentGuidesEmbedDir  = "internal/gallery/agent_guides_gen"
)

var htmlNavAttrPattern = regexp.MustCompile(`(?i)<[a-z][a-z0-9-]*\b[^>]*\b(?:href|src)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)

// TestSkillStandalonePortability verifies that copying only .agents/skills/mila-ui/
// into an isolated directory leaves zero escaping, broken, HTML-escaping, or
// missing-anchor links.
func TestSkillStandalonePortability(t *testing.T) {
	root := repoRoot(t)
	srcSkill := filepath.Join(root, skillDirectory)
	dstSkill := filepath.Join(t.TempDir(), "mila-ui")

	if err := copyDirectoryTree(srcSkill, dstSkill); err != nil {
		t.Fatalf("copy standalone skill tree: %v", err)
	}

	resolvedRoot, err := filepath.EvalSymlinks(dstSkill)
	if err != nil {
		t.Fatal(err)
	}

	mdCount := 0
	err = filepath.WalkDir(dstSkill, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(filePath) != ".md" {
			return err
		}
		mdCount++
		relFile, _ := filepath.Rel(dstSkill, filePath)
		data, err := os.ReadFile(filePath)
		if err != nil {
			t.Errorf("%s: read: %v", relFile, err)
			return nil
		}
		for _, msg := range checkStandaloneSkillMarkdown(resolvedRoot, filePath, string(data)) {
			t.Errorf("%s: %s", filepath.ToSlash(relFile), msg)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if mdCount == 0 {
		t.Fatal("standalone skill tree contained zero Markdown files")
	}
}

func copyDirectoryTree(srcRoot, dstRoot string) error {
	return filepath.WalkDir(srcRoot, func(srcPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcRoot, srcPath)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dstRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0o755)
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0o644)
	})
}

func checkStandaloneSkillMarkdown(skillRoot, sourceFile, text string) []string {
	var errs []string
	for _, rawTarget := range markdownLinkTargets(text) {
		dest, err := parseMarkdownLinkDestination(rawTarget)
		if err != nil {
			errs = append(errs, fmt.Sprintf("invalid Markdown link %q: %v", rawTarget, err))
			continue
		}
		if err := checkStandaloneSkillLink(skillRoot, sourceFile, dest); err != nil {
			errs = append(errs, fmt.Sprintf("invalid link %q: %v", rawTarget, err))
		}
	}
	for _, attrTarget := range extractHTMLNavigationTargets(text) {
		errs = append(errs, fmt.Sprintf("raw HTML navigation attribute %q is forbidden in standalone Skill files", attrTarget))
	}
	return errs
}

// parseMarkdownLinkDestination strips optional CommonMark link titles
// (`target "title"`, `target 'title'`, or `<target> "title"`) and returns the
// link destination itself.
func parseMarkdownLinkDestination(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty link target")
	}
	if strings.HasPrefix(s, "<") {
		end := strings.IndexByte(s, '>')
		if end < 0 {
			return "", fmt.Errorf("unterminated angle-bracket destination %q", raw)
		}
		dest := s[1:end]
		rest := strings.TrimSpace(s[end+1:])
		if rest != "" && !isMarkdownLinkTitle(rest) {
			return "", fmt.Errorf("unexpected trailing text %q after link destination", rest)
		}
		return dest, nil
	}
	idx := strings.IndexAny(s, " \t")
	if idx < 0 {
		return s, nil
	}
	dest := s[:idx]
	rest := strings.TrimSpace(s[idx:])
	if rest != "" && !isMarkdownLinkTitle(rest) {
		return "", fmt.Errorf("unexpected trailing text %q after link destination", rest)
	}
	return dest, nil
}

func isMarkdownLinkTitle(rest string) bool {
	if len(rest) < 2 {
		return false
	}
	first, last := rest[0], rest[len(rest)-1]
	return (first == '"' && last == '"') ||
		(first == '\'' && last == '\'') ||
		(first == '(' && last == ')')
}

func extractHTMLNavigationTargets(text string) []string {
	prose := stripMarkdownFencesAndCodeSpans(text)
	var targets []string
	for _, match := range htmlNavAttrPattern.FindAllStringSubmatch(prose, -1) {
		val := match[1]
		if val == "" {
			val = match[2]
		}
		if val == "" {
			val = match[3]
		}
		targets = append(targets, val)
	}
	return targets
}

func stripMarkdownFencesAndCodeSpans(text string) string {
	text = markdownWithoutFences(text)
	var prose strings.Builder
	for len(text) > 0 {
		start := strings.IndexByte(text, '`')
		if start < 0 {
			prose.WriteString(text)
			break
		}
		n := 1
		for start+n < len(text) && text[start+n] == '`' {
			n++
		}
		end := -1
		for i := start + n; i < len(text); {
			next := strings.IndexByte(text[i:], '`')
			if next < 0 {
				break
			}
			i += next
			length := 1
			for i+length < len(text) && text[i+length] == '`' {
				length++
			}
			if length == n {
				end = i + n
				break
			}
			i += length
		}
		if end < 0 {
			prose.WriteString(text[:start+n])
			text = text[start+n:]
			continue
		}
		prose.WriteString(text[:start])
		prose.WriteByte(' ')
		text = text[end:]
	}
	return prose.String()
}

func checkStandaloneSkillLink(skillRoot, sourceFile, target string) error {
	if target == "" {
		return fmt.Errorf("empty link target")
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return err
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto":
		return nil
	case "":
		if parsed.Host != "" {
			return fmt.Errorf("protocol-relative external link %q is not allowed", target)
		}
	default:
		return fmt.Errorf("unsupported URI scheme %q", parsed.Scheme)
	}
	if filepath.IsAbs(filepath.FromSlash(parsed.Path)) {
		return fmt.Errorf("absolute path escapes standalone skill")
	}
	dest := sourceFile
	if parsed.Path != "" {
		dest = filepath.Join(filepath.Dir(sourceFile), filepath.FromSlash(parsed.Path))
	}
	cleaned := filepath.Clean(dest)
	rel, err := filepath.Rel(skillRoot, cleaned)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target escapes standalone skill root")
	}
	info, err := os.Stat(cleaned)
	if err != nil {
		return fmt.Errorf("target does not exist in standalone skill: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return err
	}
	relResolved, err := filepath.Rel(skillRoot, resolved)
	if err != nil || relResolved == ".." || strings.HasPrefix(relResolved, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target resolves outside standalone skill root")
	}
	if parsed.Fragment == "" || !strings.EqualFold(filepath.Ext(cleaned), ".md") || info.IsDir() {
		return nil
	}
	targetData, err := os.ReadFile(cleaned)
	if err != nil {
		return err
	}
	if !markdownAnchors(string(targetData))[parsed.Fragment] {
		return fmt.Errorf("missing Markdown anchor #%s", parsed.Fragment)
	}
	return nil
}

// TestSkillStandalonePortabilityEdgeCases verifies titled Markdown links pass
// while raw HTML navigation links and escaping targets are rejected.
func TestSkillStandalonePortabilityEdgeCases(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "references", "foo.md")
	if err := os.WriteFile(target, []byte("# Foo\n\n## Overview\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "SKILL.md")
	if err := os.WriteFile(source, []byte("# Skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	valid := "See [Guide](references/foo.md \"Foo Guide\"), [Alt](references/foo.md#overview 'Overview'), and inline `<a href=\"../../README.md\">example</a>`.\n"
	if errs := checkStandaloneSkillMarkdown(resolvedRoot, source, valid); len(errs) != 0 {
		t.Fatalf("valid titled links failed: %v", errs)
	}

	for _, tc := range []struct {
		name, md, want string
	}{
		{"raw HTML escaping anchor", `Read <a href="../../../../../README.md">README</a>.`, "raw HTML navigation"},
		{"raw HTML image src", `<img src="../../../logo.png" alt="logo">`, "raw HTML navigation"},
		{"escaping titled Markdown link", `[README](../../../README.md "Root README")`, "escapes standalone skill root"},
		{"missing anchor on titled link", `[Missing](references/foo.md#nope "Bad")`, "missing Markdown anchor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := checkStandaloneSkillMarkdown(resolvedRoot, source, tc.md)
			if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Errorf("got errs=%v, want substring %q", errs, tc.want)
			}
		})
	}
}

// TestAgentGuidesEmbedParity enforces exact filename and byte-for-byte parity
// between canonical Skill component guides and Gallery embedded copies.
func TestAgentGuidesEmbedParity(t *testing.T) {
	root := repoRoot(t)
	canonical := readMarkdownDirExact(t, filepath.Join(root, agentGuidesSourceDir))
	embedded := readMarkdownDirExact(t, filepath.Join(root, agentGuidesEmbedDir))

	if len(canonical) == 0 {
		t.Fatalf("no component guides found under %s", agentGuidesSourceDir)
	}
	for name, want := range canonical {
		got, ok := embedded[name]
		if !ok {
			t.Errorf("%s: missing embedded copy for %s (run python3 scripts/generate-agent-guides.py)", agentGuidesEmbedDir, name)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s/%s differs from canonical %s/%s (run python3 scripts/generate-agent-guides.py)", agentGuidesEmbedDir, name, agentGuidesSourceDir, name)
		}
	}
	for name := range embedded {
		if _, ok := canonical[name]; !ok {
			t.Errorf("%s: orphan embedded guide %s has no canonical source under %s", agentGuidesEmbedDir, name, agentGuidesSourceDir)
		}
	}
}

func readMarkdownDirExact(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	files := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			t.Errorf("%s: unexpected subdirectory %s", dir, entry.Name())
			continue
		}
		if filepath.Ext(entry.Name()) != ".md" {
			t.Errorf("%s: unexpected non-Markdown file %s", dir, entry.Name())
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s/%s: %v", dir, entry.Name(), err)
		}
		files[entry.Name()] = data
	}
	return files
}
