//go:build !mila_enhanced

package markdown_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdown"
)

// The official SDK has no document index. Run the public reader and its
// native editor against a literal test index so match movement is observable.
func TestOfficialFindComposition(t *testing.T) {
	if markdown.FindAvailable() {
		t.Fatal("the official SDK unexpectedly advertised native document search")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(root, "ui", "markdown", "find_official.go"): filepath.Join(root, "tests", "markdown", "find_literal_index.go.txt"),
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": files})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-count=1", "-overlay", path,
		"-run", "^TestFindKeysDuringComposition$/^(next|previous|close|candidate_then_close)$", "./tests/markdown")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "MARKDOWN_FIND_TEST_SOURCE="+compositionDocument)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("official reader input: %v\n%s", err, out)
	}
}
