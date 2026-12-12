package gallery

import (
	"go/parser"
	"go/token"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/catalogref"
)

// Run alone with -benchtime=1x in a fresh process to measure a first lookup.
func BenchmarkLookupAgentGuide(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := lookupAgentGuide("expandable-text"); !ok {
			b.Fatal("missing expandable-text guide")
		}
	}
}

func BenchmarkAgentGuideCopy(b *testing.B) {
	entry, ok := LookupCatalogCode("ExpandableText-01")
	if !ok {
		b.Fatal("missing expandable text example")
	}
	formatAgentGuidePayload(entry)
	b.ReportAllocs()
	for b.Loop() {
		formatAgentGuidePayload(entry)
	}
}

func TestMinimalShellColdGuideLookup(t *testing.T) {
	if !inFreshGalleryProcess(t) {
		return
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	guide, ok := lookupAgentGuide("expandable-text")
	runtime.ReadMemStats(&after)
	if !ok || guide.Body == "" {
		t.Fatal("missing expandable-text guide")
	}
	// Allow parser scratch while detecting a scan of the whole embedded library.
	if n := after.TotalAlloc - before.TotalAlloc; n > 128<<10 {
		t.Fatalf("first guide lookup allocated %d bytes", n)
	}
}

func TestMinimalShellRegisteredAgentGuides(t *testing.T) {
	for slug := range agentGuideFallbackPackages {
		raw, err := embeddedAgentGuidesFS.ReadFile("agent_guides_gen/" + slug + ".md")
		if err != nil {
			t.Fatal(err)
		}
		meta, body, err := catalogref.ParseRegisteredGuide(slug, raw)
		if err != nil {
			t.Fatal(err)
		}
		guide, ok := lookupAgentGuide(slug)
		if !ok || guide.Slug != slug || !slices.Equal(guide.Packages, meta.Packages) ||
			guide.Extended != meta.Extended || guide.Body != body {
			t.Fatalf("lookup differs from embedded guide %q", slug)
		}
	}
	for _, slug := range []string{"", "unauthored-sample", "Button", "button.md", "../button", "sub/button", `sub\button`} {
		if _, ok := lookupAgentGuide(slug); ok {
			t.Errorf("accepted guide key %q", slug)
		}
		payload := formatAgentGuidePayload(CatalogEntry{Code: "Synthetic-01", Guide: slug})
		if !strings.HasSuffix(payload, "Guide not yet generated; use `mila-ui-mcp` for API details.") {
			t.Errorf("missing fallback for guide key %q", slug)
		}
	}
}

func TestCatalogGuideTaxonomyAndCodeParity(t *testing.T) {
	catalog := Catalog()
	if len(catalog) != 541 {
		t.Fatalf("Catalog() len = %d, want 541", len(catalog))
	}

	wantZeroCode := map[string]bool{
		"FileTree-01": true,
		"Settings-01": true,
		"Settings-02": true,
		"ToolCall-01": true,
		"ToolCall-02": true,
		"ToolCall-03": true,
		"ToolCall-04": true,
		"ToolCall-05": true,
		"ToolCall-06": true,
		"ToolCall-07": true,
	}

	usedGuides := map[string]bool{}
	s := New()
	defer s.Close()
	s.locale = "en"

	for _, entry := range catalog {
		if entry.Guide == "" {
			t.Fatalf("%s (%s) missing Guide slug", entry.Code, entry.ID)
		}
		if _, ok := agentGuideFallbackPackages[entry.Guide]; !ok {
			t.Fatalf("%s (%s) Guide %q not in canonical 107-slug table", entry.Code, entry.ID, entry.Guide)
		}
		usedGuides[entry.Guide] = true

		if strings.HasPrefix(entry.Code, "DesignFoundation-") {
			if entry.readingSections == nil || entry.sections != nil {
				t.Fatalf("%s must use readingSections exclusively", entry.Code)
			}
			continue
		}
		if entry.readingSections != nil || entry.sections == nil {
			t.Fatalf("%s must use typed sections exclusively", entry.Code)
		}
		detail := entry.sections(s)
		if wantZeroCode[entry.Code] {
			if detail.hasCode() || strings.TrimSpace(detail.resolveCode()) != "" {
				t.Fatalf("zero-code form %s unexpectedly returned Go code", entry.Code)
			}
		} else {
			if !detail.hasCode() || strings.TrimSpace(detail.resolveCode()) == "" {
				t.Fatalf("ordinary form %s missing page-level Go code", entry.Code)
			}
		}
	}

	// 109 direct-form slugs + 1 package-only slug ("surface") = 110 canonical slugs.
	if len(agentGuideFallbackPackages) != 110 {
		t.Fatalf("canonical slug table size = %d, want 110", len(agentGuideFallbackPackages))
	}
	if len(usedGuides) != 109 || usedGuides["surface"] {
		t.Fatalf("used direct-form slugs = %d (surface=%v), want 109", len(usedGuides), usedGuides["surface"])
	}
}

func TestMergedMultiFragmentGoSnippetsParseCleanly(t *testing.T) {
	mergedCodes := []string{
		"Button-01", "Button-02", "Button-04", "Button-06", "Button-08",
		"Button-09", "Button-18", "Button-19", "Checkbox-01", "CodeInput-01",
		"Input-02", "Input-08", "Input-09", "Input-10", "InputGroup-02",
		"InputGroup-04", "NumberInput-01", "ProjectNavigation-02",
		"ProjectNavigation-03", "SelectionToolbar-01", "SendButton-01",
		"SessionStatus-01", "SessionStatus-02", "StatusIndicator-01",
		"Switch-04", "TaskChecklist-01",
	}
	s := New()
	defer s.Close()
	s.locale = "en"

	for _, code := range mergedCodes {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing catalog form %s", code)
		}
		snippet := strings.TrimSpace(entry.sections(s).resolveCode())
		if snippet == "" {
			t.Fatalf("%s has empty merged Go snippet", code)
		}
		wrapped := "package example\nfunc view() {\n" + snippet + "\n}\n"
		if _, err := parser.ParseFile(token.NewFileSet(), code+".go", wrapped, 0); err != nil {
			t.Errorf("%s merged Go snippet failed syntax check: %v\n%s", code, err, snippet)
		}
		switch code {
		case "CodeInput-01":
			for _, want := range []string{`.Key("verification-code-digits")`, `.Key("verification-code-uppercase")`, `digitCode`, `upperCode`} {
				if !strings.Contains(snippet, want) {
					t.Errorf("CodeInput-01 missing distinct key/state %q:\n%s", want, snippet)
				}
			}
		case "Button-08":
			if strings.Contains(snippet, "model.Due") {
				t.Errorf("Button-08 must not share one model.Due across 3 loading buttons:\n%s", snippet)
			}
			for _, want := range []string{"model.TextDue", "model.ReplaceDue", "model.IconDue"} {
				if !strings.Contains(snippet, want) {
					t.Errorf("Button-08 missing independent deadline %q:\n%s", want, snippet)
				}
			}
		case "Button-01":
			if strings.Contains(snippet, ".Key(i)") {
				t.Errorf("Button-01 must not reuse integer loop keys across concatenated blocks:\n%s", snippet)
			}
			for _, want := range []string{`"variant-primary"`, `"size-small"`, `.Key(action.key)`, `.Key(item.key)`} {
				if !strings.Contains(snippet, want) {
					t.Errorf("Button-01 missing explicit key %q:\n%s", want, snippet)
				}
			}
		case "SelectionToolbar-01":
			if !strings.Contains(snippet, `.Key("floating-selection-bar")`) {
				t.Errorf("SelectionToolbar-01 missing distinct floating bar key:\n%s", snippet)
			}
		}
	}

	// Select-02 and CodeEditor-08 must have clean single usage snippets without package main.
	for _, code := range []string{"Select-02", "CodeEditor-08"} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing catalog form %s", code)
		}
		snippet := entry.sections(s).resolveCode()
		if strings.TrimSpace(snippet) == "" || strings.Contains(snippet, "package main") {
			t.Fatalf("%s snippet should be a single usage example without package main:\n%s", code, snippet)
		}
	}
}

func TestMinimalDetailShellLazyAgentGuideAndAccessibility(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/HelpTip-01")
	tt := newGalleryTester(t, s.View, 1280, 960)
	tt.SetLocale("en")
	tt.Frame()

	entry, _ := LookupCatalogCode("HelpTip-01")
	d := s.documentState()

	// Purpose subtitle must not be rendered under the Big Title.
	if tt.HasText(catalogText("en", entry, "purpose")) {
		t.Fatal("Purpose subtitle leaked under the Big Title")
	}
	// Agent Guide must be lazily initialized: reader stays nil and body stays unrendered while collapsed.
	if d.agentGuideReader != nil {
		t.Fatal("collapsed Agent Guide eagerly allocated Markdown reader state")
	}
	if tt.HasText("Key Contracts & Pitfalls") {
		t.Fatal("collapsed Agent Guide rendered Markdown body prematurely")
	}

	// Both disclosure toggle buttons must expose Expanded == false while collapsed.
	agentExpandLabel := galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentAgentGuideExpand"),
		"example": entry.Code + " · " + galleryText("en", "documentAgentGuideTitle"),
	})
	goExpandLabel := galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentCode01"),
		"example": entry.Code + " · Go",
	})
	agentToggle, ok := tt.AccessByRole(ui.RoleButton, agentExpandLabel)
	if !ok || agentToggle.Expanded {
		t.Fatalf("Agent Guide expand button missing or wrong Expanded state: ok=%v expanded=%v", ok, agentToggle.Expanded)
	}
	goToggle, ok := tt.AccessByRole(ui.RoleButton, goExpandLabel)
	if !ok || goToggle.Expanded {
		t.Fatalf("Go expand button missing or wrong Expanded state: ok=%v expanded=%v", ok, goToggle.Expanded)
	}

	// Copy while collapsed must write the exact English header + body (without frontmatter).
	agentCopyLabel := galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentAgentGuideCopy"),
		"example": entry.Code + " · " + galleryText("en", "documentAgentGuideTitle"),
	})
	mustClick(t, tt, agentCopyLabel)
	tt.Frame()
	wantPayload := formatAgentGuidePayload(entry)
	if got := tt.Clipboard(); got != wantPayload {
		t.Fatalf("copied Agent Guide payload mismatch:\ngot:\n%s\nwant:\n%s", got, wantPayload)
	}
	if !strings.HasPrefix(wantPayload, "**Form:** `HelpTip-01` · **Package:** `ui/helptip` · **Route:** `#components/HelpTip-01`\n\n") {
		t.Fatalf("unexpected Agent Guide header:\n%s", wantPayload)
	}
	if strings.Contains(wantPayload, "\n---\n") || strings.HasPrefix(wantPayload, "---") {
		t.Fatalf("Agent Guide payload leaked YAML frontmatter:\n%s", wantPayload)
	}

	// Expanding Agent Guide allocates the retained Markdown reader and sets Expanded == true.
	mustClick(t, tt, agentExpandLabel)
	tt.Frame()
	if d.agentGuideReader == nil {
		t.Fatal("expanded Agent Guide did not allocate Markdown reader state")
	}
	agentCollapseLabel := galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentAgentGuideCollapse"),
		"example": entry.Code + " · " + galleryText("en", "documentAgentGuideTitle"),
	})
	agentToggle, ok = tt.AccessByRole(ui.RoleButton, agentCollapseLabel)
	if !ok || !agentToggle.Expanded {
		t.Fatalf("expanded Agent Guide toggle missing or Expanded=false: ok=%v expanded=%v", ok, agentToggle.Expanded)
	}
	if !tt.HasText("Key Contracts & Pitfalls") {
		t.Fatal("expanded Agent Guide did not render Markdown content")
	}
	reader, markdown := d.agentGuideReader, d.agentGuideMarkdown
	mustClick(t, tt, agentCollapseLabel)
	if tt.HasText("Key Contracts & Pitfalls") {
		t.Fatal("collapsed Agent Guide still rendered the reader")
	}
	mustClick(t, tt, agentExpandLabel)
	if d.agentGuideReader != reader || unsafe.StringData(d.agentGuideMarkdown) != unsafe.StringData(markdown) ||
		!tt.HasText("Key Contracts & Pitfalls") {
		t.Fatal("reopening lost the retained reader or rebuilt its Markdown")
	}

	// Expanding Go row shows the Go snippet and source link inside the disclosure, with Expanded == true.
	s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
	tt.Frame()
	mustClick(t, tt, goExpandLabel)
	tt.Frame()
	goCollapseLabel := galleryText("en", "codeAction", map[string]any{
		"action":  galleryText("en", "documentCode02"),
		"example": entry.Code + " · Go",
	})
	goToggle, ok = tt.AccessByRole(ui.RoleButton, goCollapseLabel)
	if !ok || !goToggle.Expanded {
		t.Fatalf("expanded Go toggle missing or Expanded=false: ok=%v expanded=%v", ok, goToggle.Expanded)
	}
	if !tt.HasText("helptip.HelpTip") || !tt.HasText(galleryText("en", "documentLink01")) {
		t.Fatal("expanded Go disclosure missing snippet or source link")
	}
}

func TestMinimalDetailZeroCodeAndStarterGuides(t *testing.T) {
	// Verify zero-code pages render Agent Guide + direct source-only Go row without dead Copy/Expand.
	for _, code := range []string{"FileTree-01", "Settings-01", "ToolCall-02"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1280, 960)
			tt.SetLocale("en")
			tt.Frame()

			goCopyLabel := galleryText("en", "codeAction", map[string]any{
				"action":  galleryText("en", "documentCodeCopy"),
				"example": code + " · Go",
			})
			goExpandLabel := galleryText("en", "codeAction", map[string]any{
				"action":  galleryText("en", "documentCode01"),
				"example": code + " · Go",
			})
			if _, ok := tt.AccessByRole(ui.RoleButton, goCopyLabel); ok {
				t.Fatalf("zero-code form %s rendered dead Copy button on Go row", code)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, goExpandLabel); ok {
				t.Fatalf("zero-code form %s rendered dead Expand button on Go row", code)
			}
			agentExpandLabel := galleryText("en", "codeAction", map[string]any{
				"action":  galleryText("en", "documentAgentGuideExpand"),
				"example": code + " · " + galleryText("en", "documentAgentGuideTitle"),
			})
			if _, ok := tt.AccessByRole(ui.RoleButton, agentExpandLabel); !ok {
				t.Fatalf("zero-code form %s missing Agent Guide row", code)
			}
			if !tt.HasText(galleryText("en", "documentLink01")) {
				t.Fatalf("zero-code form %s missing direct source link on Go row", code)
			}
		})
	}

	// Spot-check the payload a reader copies for each kind of form.
	for _, tc := range []struct {
		code       string
		wantSubstr string
	}{
		{"HelpTip-01", "helptip.HelpTip"},
		{"Button-01", "UndoButtonState.Close"},
		{"Composer-01", "ExecutionState.Close"},
		{"Badge-01", "badge.Badge"},
		{"ModelSelector-01", "ExecutionState.Close"},
		{"PathPicker-01", "State.Close"},
		{"ToolCall-01", "ToolGroupState.Close"},
	} {
		entry, ok := LookupCatalogCode(tc.code)
		if !ok {
			t.Fatalf("missing %s", tc.code)
		}
		payload := formatAgentGuidePayload(entry)
		if !strings.Contains(payload, tc.wantSubstr) {
			t.Fatalf("%s Agent Guide payload missing %q:\n%s", tc.code, tc.wantSubstr, payload)
		}
	}
}

func TestClipboardReceiptStalenessGuardAcrossRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/HelpTip-01")
	d1 := s.documentState()

	// Simulate an in-flight copy on HelpTip-01 followed by a route transition before callback fires.
	d1.copyAttempt++
	s.Browser.copyEpoch++
	attempt, epoch := d1.copyAttempt, s.Browser.copyEpoch
	d1.copyID, d1.copyTarget, d1.copyResultKey = "agent-guide", "HelpTip-01", ""

	entry2, _ := LookupCatalogCode("Button-01")
	s.browserNavigate(entry2.Index, "")
	if s.Browser.copyEpoch == epoch {
		t.Fatal("route change did not bump Browser.copyEpoch")
	}

	// Late callback checks the same guard condition used by renderDocumentFooterRow.
	if d1.copyAttempt == attempt && s.Browser.copyEpoch == epoch {
		d1.copyResultKey = "documentCodeCopied"
	}
	if d1.copyResultKey != "" {
		t.Fatalf("stale clipboard callback mutated copyResultKey after route change: %q", d1.copyResultKey)
	}
}

func TestModuleOverviewExcludesFootersAndExtraSettings(t *testing.T) {
	for _, tc := range []struct {
		code         string
		forbiddenTxt string
	}{
		{"Settings-01", galleryText("en", "documentAgentGuideTitle")},
		{"Composer-05", galleryText("en", "documentAgentGuideTitle")},
		{"Composer-05", galleryText("en", "documentCodeCopy")},
		{"Button-01", galleryText("en", "documentAgentGuideTitle")},
	} {
		t.Run(tc.code+"/"+tc.forbiddenTxt, func(t *testing.T) {
			entry, ok := LookupCatalogCode(tc.code)
			if !ok {
				t.Fatalf("missing %s", tc.code)
			}
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.browserNavigateModule(browserModuleKey(navigationGroup(entry), entry.NavigationModule))
			if s.Mode != "module" {
				t.Fatalf("module navigation for %s did not enter module mode (got %q)", tc.code, s.Mode)
			}
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale("en")
			tt.Frame()
			if tt.HasText(tc.forbiddenTxt) {
				t.Fatalf("module overview for %s leaked footer text %q", tc.code, tc.forbiddenTxt)
			}
		})
	}
}

func TestMinimalDetailShellDefersCodeFormattingWhileCollapsed(t *testing.T) {
	t.Run("Button-08", func(t *testing.T) {
		formats := 0
		prev := loadingCodeFormatObserver
		loadingCodeFormatObserver = func() { formats++ }
		t.Cleanup(func() { loadingCodeFormatObserver = prev })

		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Button-08")
		tt := newGalleryTester(t, s.View, 1280, 960)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if formats != 0 {
			t.Fatalf("collapsed Button-08 formatted Go code %d times, want 0", formats)
		}

		copyLabel := galleryText("en", "codeAction", map[string]any{
			"action":  galleryText("en", "documentCodeCopy"),
			"example": "Button-08 · Go",
		})
		s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
		tt.Frame()
		if formats != 0 {
			t.Fatalf("scrolling collapsed Button-08 formatted Go code %d times, want 0", formats)
		}
		mustClick(t, tt, copyLabel)
		tt.Frame()
		if formats == 0 {
			t.Fatal("copying Button-08 Go code did not invoke lazy formatter")
		}
		if clip := tt.Clipboard(); !strings.Contains(clip, "model.TextDue") || !strings.Contains(clip, "model.IconDue") {
			t.Fatalf("unexpected copied Button-08 Go snippet:\n%s", clip)
		}
	})

	t.Run("StatusIndicator-01", func(t *testing.T) {
		formats := 0
		prev := statusIndicatorCodeFormatObserver
		statusIndicatorCodeFormatObserver = func() { formats++ }
		t.Cleanup(func() { statusIndicatorCodeFormatObserver = prev })

		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/StatusIndicator-01")
		tt := newGalleryTester(t, s.View, 1280, 960)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if formats != 0 {
			t.Fatalf("collapsed StatusIndicator-01 formatted Go code %d times, want 0", formats)
		}

		expandLabel := galleryText("en", "codeAction", map[string]any{
			"action":  galleryText("en", "documentCode01"),
			"example": "StatusIndicator-01 · Go",
		})
		s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
		tt.Frame()
		mustClick(t, tt, expandLabel)
		tt.Frame()
		if formats != 1 {
			t.Fatalf("expanding StatusIndicator-01 formatted Go code %d times, want 1", formats)
		}
		// Subsequent expanded redraws with unchanged settings & locale reuse cache.
		tt.Frame()
		tt.Frame()
		if formats != 1 {
			t.Fatalf("cached expanded StatusIndicator-01 reformatted Go code (%d total), want 1", formats)
		}
	})
}
