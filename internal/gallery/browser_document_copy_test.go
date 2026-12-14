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
	tt := newGalleryTester(t, func() {
		detail := entry.sections(s)
		build := detail.BuildCode
		detail.BuildCode = func() string {
			builds++
			return build()
		}
		s.renderDocumentFooter(entry, detail)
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
	if !strings.Contains(first, "status.StatusIndicator(") || strings.Contains(first, "theme.WithReducedMotion(") {
		t.Fatalf("initial clipboard = %q", first)
	}
	for range 4 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, copiedLabel); !ok || builds != 1 {
		t.Fatalf("copied receipt present = %v, source builds = %d, want true and one build", ok, builds)
	}
	s.StatusIndicator.ReduceMotion.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, copiedLabel); ok || builds != 2 {
		t.Fatalf("stale receipt present = %v, source builds = %d, want false and two builds", ok, builds)
	}
	mustClick(t, tt, copyLabel)
	if got := tt.Clipboard(); got == first || !strings.Contains(got, "theme.WithReducedMotion(ui.NewSignal(true), func() {") || builds != 2 {
		t.Fatalf("updated clipboard = %q, source builds = %d", got, builds)
	}
}

func TestDocumentSourceFollowsEditsOnlyWhenNeeded(t *testing.T) {
	s := &State{locale: "en"}
	entry := statusIndicatorCatalogEntry()
	entry.Code = "StatusIndicator-01"
	s.Page = entry.Index
	detail := entry.sections(s)
	build := detail.BuildCode
	builds := 0
	detail.BuildCode = func() string { builds++; return build() }
	mounts := 0
	export := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		mounts++
		s.renderDocumentFooter(entry, detail)
		// The exporter resolves the same footer in a live view.
		ui.Show(export.Get, func() { s.renderDocumentFooter(entry, detail) })
	}, 850, 800)
	action := func(key string) string {
		return galleryText("en", "codeAction", map[string]any{"action": galleryText("en", key), "example": entry.Code + " · Go"})
	}
	reduced := s.StatusIndicator.ReduceMotion
	reduced.Set(true)
	tt.Frame()
	if builds != 0 {
		t.Fatalf("unopened source generated %d times", builds)
	}
	mustClick(t, tt, action("documentCode01"))
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "theme.WithReducedMotion(ui.NewSignal(true), func() {") || builds != 1 {
		t.Fatalf("expanded code missed first edit: builds=%d, texts=%v", builds, tt.Texts())
	}
	reduced.Set(false)
	tt.Frame()
	if joined := strings.Join(tt.Texts(), "\n"); !strings.Contains(joined, "status.StatusIndicator(") || strings.Contains(joined, "theme.WithReducedMotion(") || builds != 2 {
		t.Fatalf("expanded code went stale: builds=%d, texts=%v", builds, tt.Texts())
	}
	mustClick(t, tt, action("documentCode02"))
	mustClick(t, tt, action("documentCodeCopy"))
	if clip := tt.Clipboard(); !strings.Contains(clip, "status.StatusIndicator(") || strings.Contains(clip, "theme.WithReducedMotion(") {
		t.Fatal("copy did not reuse current source")
	}
	reduced.Set(true)
	tt.Frame()
	if builds != 3 {
		t.Fatalf("receipt did not observe edit: %d", builds)
	}
	reduced.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, action("documentCodeCopied")); ok || builds != 3 || mounts != 1 {
		t.Fatalf("inactive receipt returned or kept generating code: copied=%v builds=%d mounts=%d", ok, builds, mounts)
	}
	var exported string
	s.Browser.captureExampleCode = func(code string) { exported = code }
	export.Set(true)
	tt.Frame()
	if exported != tt.Clipboard() || builds != 4 {
		t.Fatalf("export lost current settings: %q builds=%d", exported, builds)
	}
}
