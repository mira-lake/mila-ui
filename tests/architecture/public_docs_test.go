package architecture_test

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestPublicDocumentationTree checks what a reader receives in a checkout or source archive.
func TestPublicDocumentationTree(t *testing.T) {
	root := repoRoot(t)
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	missing := map[string]bool{"docs/README.md": true, "licenses/README.md": true}
	for _, rel := range files {
		inSkill := strings.HasPrefix(rel, skillDirectory+"/")
		if rel != "docs" && rel != "licenses" && !strings.HasPrefix(rel, "docs/") && !strings.HasPrefix(rel, "licenses/") && !inSkill {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue // A tracked file can be removed before it is staged.
		}
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := filepath.EvalSymlinks(path)
		if !info.Mode().IsRegular() || err != nil || resolved != path {
			t.Errorf("%s must be a regular file in the public tree", rel)
			continue
		}
		delete(missing, rel)
		if !strings.HasSuffix(rel, ".md") {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if homePath.Match(data) {
			t.Errorf("%s contains a local home directory", rel)
		}
		if strings.HasPrefix(rel, "docs/") || inSkill {
			for _, raw := range documentURL.FindAllString(string(data), -1) {
				if !publicDocumentURL(rel, raw) {
					t.Errorf("%s: external link %q needs a documented API use", rel, raw)
				}
			}
		}
	}
	for rel := range missing {
		t.Errorf("missing public documentation entry point %s", rel)
	}
}

var documentURL = regexp.MustCompile("(?i)(?:https?:)?//[a-z0-9][^\\s<>()\\[\\]\"'\x60]*")
var homePath = regexp.MustCompile(`(?:/(?:home|Users)/[^/\s]+/|[A-Za-z]:[\\/]Users[\\/][^\\/\s]+[\\/])`)

// These pages specify external APIs used in the linked guides.
var apiReferences = map[string]string{
	"https://go.dev/doc/modules/version-numbers":                                           "docs/architecture/api-conventions.md",
	"https://pkg.go.dev/golang.org/x/exp/cmd/apidiff":                                      "docs/architecture/api-conventions.md",
	"https://pkg.go.dev/cmd/go":                                                            "docs/contributing/build-cache.md",
	"https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia":           "docs/components/recorder.md",
	"https://developer.mozilla.org/en-US/docs/Web/API/AnalyserNode/getFloatTimeDomainData": "docs/components/recorder.md",
}

func publicDocumentURL(page, raw string) bool {
	raw = strings.TrimRight(raw, ".,;:!*")
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	u.Fragment = ""
	switch u.Hostname() {
	case "ui.withmila.dev":
		return u.Scheme == "https" && u.Host == "ui.withmila.dev" && (u.Path == "/" || u.Path == "")
	case "github.com":
		return u.Scheme == "https" && u.Host == "github.com" && (u.Path == "/mira-lake/mila-ui" || strings.HasPrefix(u.Path, "/mira-lake/mila-ui/"))
	case "127.0.0.1", "localhost", "preview.example.org", "gallery.example.org":
		return page == "docs/architecture/publish-web.md"
	}
	return apiReferences[u.String()] == page
}

func TestDocumentationReferenceExamples(t *testing.T) {
	const guide = "docs/components/recorder.md"
	for _, line := range []string{
		"[Control](https://reference.example/widgets)",
		"[page]: //reference.example/widgets",
		"Compare <https://reference.example/widgets>.",
		"See https://reference.example/widgets for the design.",
	} {
		targets := documentURL.FindAllString(line, -1)
		if len(targets) != 1 || publicDocumentURL(guide, targets[0]) {
			t.Errorf("unrelated reference escaped the public guide check: %s", line)
		}
	}
	if !publicDocumentURL(guide, "https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia#exceptions") {
		t.Error("microphone API reference rejected")
	}
}

func TestLicenseInventoryLinksToDistributedMaterial(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "licenses", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	accounted := map[string]bool{"licenses/README.md": true}
	for i, row := range strings.Split(string(data), "\n") {
		notices, err := inventoryNotices(row, files)
		if err != nil {
			t.Errorf("licenses/README.md:%d: %v", i+1, err)
		}
		for _, target := range notices {
			accounted[path.Clean(path.Join("licenses", target))] = true
		}
	}
	for _, file := range files {
		if !strings.HasPrefix(file, "licenses/") || accounted[file] {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(file))); !os.IsNotExist(err) {
			t.Errorf("no inventory entry for %s", file)
		}
	}
}

func inventoryNotices(row string, files []string) ([]string, error) {
	row = strings.TrimSpace(row)
	if !strings.HasPrefix(row, "|") {
		if documentURL.MatchString(row) {
			return nil, fmt.Errorf("external reference outside an inventory entry")
		}
		return nil, nil
	}
	if strings.Trim(row, "|-: \t") == "" {
		return nil, nil
	}
	cells := strings.Split(strings.Trim(row, "|"), "|")
	if len(cells) != 3 {
		return nil, fmt.Errorf("expected upstream, repository material and license")
	}
	if strings.TrimSpace(cells[0]) == "Upstream" && strings.TrimSpace(cells[2]) == "License" && !documentURL.MatchString(row) {
		return nil, nil
	}
	notices := markdownLinkTargets(cells[2])
	if strings.TrimSpace(cells[0]) == "" || len(notices) == 0 {
		return nil, fmt.Errorf("entry needs an upstream name and a license link")
	}
	for _, target := range markdownLinkTargets(cells[1]) {
		if inventoryMaterial(target, files) {
			return notices, nil
		}
	}
	return nil, fmt.Errorf("entry needs a link to a distributed source file, dependency or asset")
}

func inventoryMaterial(target string, files []string) bool {
	u, err := url.Parse(strings.Trim(target, "<>"))
	if err != nil || u.IsAbs() || u.Host != "" || path.IsAbs(u.Path) {
		return false
	}
	file := path.Join("licenses", u.Path)
	scope, _, _ := strings.Cut(file, "/")
	switch scope {
	case "go.mod", "ui", "x", "internal", "cmd":
	default:
		return false
	}
	name := strings.ToLower(path.Base(file))
	if strings.HasSuffix(name, ".md") || strings.HasSuffix(name, "_test.go") || strings.Contains(file, "/licenses/") {
		return false
	}
	switch strings.TrimSuffix(name, ".txt") {
	case "license", "notice", "copying", "readme":
		return false
	}
	return slices.Contains(files, file)
}

func TestInventoryReferenceExamples(t *testing.T) {
	files := []string{"go.mod", "ui/icons/icons.go", "ui/icons/LICENSE", "ui/icons/README.md", "x/session/session.go", "x/session/LICENSE", "x/session/README.md"}
	for _, row := range []string{
		"- [Widget](https://reference.example/widgets)",
		"[source]: https://reference.example/widgets",
		"See https://reference.example/widgets.",
		"| Widget | Reference only | License |",
		"| Widget | [Notice](../ui/icons/LICENSE) | [License](../ui/icons/LICENSE) |",
		"| Widget | [Guide](../ui/icons/README.md) | [License](../ui/icons/LICENSE) |",
		"| Widget | [Package](../ui/icons) | [License](../ui/icons/LICENSE) |",
		"| Widget | [Missing](../ui/icons/missing.go) | [License](../ui/icons/LICENSE) |",
		"| Widget | [X Notice](../x/session/LICENSE) | [License](../x/session/LICENSE) |",
		"| Widget | [X Guide](../x/session/README.md) | [License](../x/session/LICENSE) |",
	} {
		if _, err := inventoryNotices(row, files); err == nil {
			t.Errorf("accepted an entry without distributed material: %s", row)
		}
	}
	if _, err := inventoryNotices("| Session | [Source](../x/session/session.go) | [License](../x/session/LICENSE) |", files); err != nil {
		t.Errorf("rejected valid x/ distributed material: %v", err)
	}
}
