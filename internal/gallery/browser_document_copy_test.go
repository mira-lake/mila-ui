package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCollapsedGoCopyReusesGeneratedSource(t *testing.T) {
	s := New()
	defer s.Close()
	entry, ok := LookupCatalogCode("StatusIndicator-01")
	if !ok {
		t.Fatal("missing status indicator form")
	}
	s.Page, s.locale = entry.Index, "en"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		detail := entry.sections(s)
		build := detail.BuildCode
		detail.BuildCode = func() string {
			builds++
			return build()
		}
		s.renderDocumentFooter(c, entry, detail)
	}, 800, 500)
	tt.SetLocale("en")
	action := func(key string) string {
		return galleryText("en", "codeAction", map[string]any{
			"action": galleryText("en", key), "example": entry.Code + " · Go",
		})
	}
	copyLabel, copiedLabel := action("documentCodeCopy"), action("documentCodeCopied")
	tt.Frame()
	if builds != 0 || !*s.documentState().collapsed("go-code") {
		t.Fatalf("initial collapsed footer built Go source %d times", builds)
	}
	mustClick(t, tt, copyLabel)
	first := tt.Clipboard()
	if !strings.Contains(first, "ReduceMotion: false") {
		t.Fatalf("initial clipboard = %q", first)
	}
	for range 4 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, copiedLabel); !ok || builds != 1 {
		t.Fatalf("copied receipt present = %v, source builds = %d, want true and one build", ok, builds)
	}
	s.StatusIndicator.ReduceMotion = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, copiedLabel); ok || builds != 2 {
		t.Fatalf("stale receipt present = %v, source builds = %d, want false and two builds", ok, builds)
	}
	mustClick(t, tt, copyLabel)
	if got := tt.Clipboard(); got == first || !strings.Contains(got, "ReduceMotion: true") || builds != 2 {
		t.Fatalf("updated clipboard = %q, source builds = %d", got, builds)
	}
}
