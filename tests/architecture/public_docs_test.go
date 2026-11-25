package architecture_test

import (
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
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
		if rel == "local-notes" || strings.HasPrefix(rel, "local-notes/") {
			t.Errorf("local documentation included in distribution: %s", rel)
			continue
		}
		if rel != "docs" && rel != "licenses" && !strings.HasPrefix(rel, "docs/") && !strings.HasPrefix(rel, "licenses/") {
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
		if strings.HasPrefix(rel, "docs/") {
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
	accounted := map[string]bool{"licenses/README.md": true}
	for _, row := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(row, "|") || len(markdownLinkTargets(row)) == 0 {
			continue
		}
		cells := strings.Split(strings.Trim(row, "|"), "|")
		if len(cells) != 3 {
			t.Fatalf("expected upstream, repository material and license in %q", row)
		}
		hasMaterial := false
		for _, target := range markdownLinkTargets(cells[1]) {
			file := path.Clean(path.Join("licenses", target))
			if file == "go.mod" || strings.HasPrefix(file, "ui/") || strings.HasPrefix(file, "internal/") || strings.HasPrefix(file, "cmd/") || strings.HasPrefix(file, "enhancements/") {
				hasMaterial = true
			}
		}
		if !hasMaterial || len(markdownLinkTargets(cells[2])) == 0 {
			t.Errorf("notice needs an in-tree implementation or asset and a license link: %s", row)
		}
		for _, target := range markdownLinkTargets(cells[2]) {
			accounted[path.Clean(path.Join("licenses", target))] = true
		}
	}
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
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
