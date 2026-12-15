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
	if detail := entry.sections(s); detail.BuildCode != nil || detail.resolveCode() != compiledExample("StatusIndicator-01") {
		t.Fatalf("StatusIndicator-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	reduced := ui.NewSignal(false)
	builds := 0
	tt := newGalleryTester(t, func() {
		detail := documentDetail{
			BuildCode: func() string {
				builds++
				if reduced.Get() {
					return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n\tstatus.Indicator(status.Running)\n})"
				}
				return "status.Indicator(status.Running)"
			},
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
	if !strings.Contains(first, "status.Indicator(") || strings.Contains(first, "theme.WithReducedMotion(") {
		t.Fatalf("initial clipboard = %q", first)
	}
	for range 4 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, copiedLabel); !ok || builds != 1 {
		t.Fatalf("copied receipt present = %v, source builds = %d, want true and one build", ok, builds)
	}
	reduced.Set(true)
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
	reduced := ui.NewSignal(false)
	builds := 0
	detail := documentDetail{
		BuildCode: func() string {
			builds++
			if reduced.Get() {
				return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n\tstatus.Indicator(status.Running)\n})"
			}
			return "status.Indicator(status.Running)"
		},
	}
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
	if joined := strings.Join(tt.Texts(), "\n"); !strings.Contains(joined, "status.Indicator(") || strings.Contains(joined, "theme.WithReducedMotion(") || builds != 2 {
		t.Fatalf("expanded code went stale: builds=%d, texts=%v", builds, tt.Texts())
	}
	mustClick(t, tt, action("documentCode02"))
	mustClick(t, tt, action("documentCodeCopy"))
	if clip := tt.Clipboard(); !strings.Contains(clip, "status.Indicator(") || strings.Contains(clip, "theme.WithReducedMotion(") {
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
