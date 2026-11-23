package gallery

import (
	"flag"
	"os"
	"os/exec"
	"regexp"
	"testing"

	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func withGalleryTypeface(t *testing.T) bool {
	t.Helper()
	// MyGo registers app fonts process-wide. On Linux every new Tester
	// registers those fonts in its own text system, growing the shared
	// Fontconfig registry and making later, unrelated tests progressively slower.
	const child = "MILA_GALLERY_TYPEFACE_TEST"
	if os.Getenv(child) != t.Name() {
		args := []string{"-test.run", "^" + regexp.QuoteMeta(t.Name()) + "$", "-test.timeout=5m"}
		if coverage := flag.Lookup("test.gocoverdir"); coverage != nil && coverage.Value.String() != "" {
			args = append(args, "-test.gocoverdir", coverage.Value.String())
		}
		command := exec.CommandContext(t.Context(), os.Args[0], args...)
		command.Env = append(os.Environ(), child+"="+t.Name())
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("isolated typeface test: %v\n%s", err, output)
		}
		return false
	}
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	return true
}
