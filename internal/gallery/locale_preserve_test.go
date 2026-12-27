package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestLocaleSwitchPreservesMountedEditorsAfterCatalogVisit(t *testing.T) {
	t.Run("input_text_after_home", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		s.RestoreBrowserLocation("#components/input-text")
		tt.Frame()

		mustClick(t, tt, "项目名称")
		tt.Type("draft")
		tt.Frame()
		detail := inputExampleState(&s.InputFamily.Examples, "plain")
		if got := detail.Value.Peek(); got != "draft" {
			t.Fatalf("typed value = %q, want %q", got, "draft")
		}

		winBefore := s.window
		bodyBefore := s.Browser.detailBody
		buildsBefore := builds

		tt.SetLocale("en")
		tt.Frame()

		if builds != buildsBefore {
			t.Fatalf("switching locale after home visit rebuilt root view: builds %d -> %d", buildsBefore, builds)
		}
		if s.window != winBefore || s.Browser.detailBody != bodyBefore {
			t.Fatalf("switching locale after home visit replaced mounted window or detail body: windowSame=%v bodySame=%v",
				s.window == winBefore, s.Browser.detailBody == bodyBefore)
		}
		if !tt.Focused("Project name") {
			t.Fatalf("input lost focus across locale switch after home visit; expected focused %q", "Project name")
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		tt.Frame()
		if got := detail.Value.Peek(); got != "" {
			t.Fatalf("undo stack lost after home visit and locale switch: value after Ctrl+Z = %q, want empty", got)
		}
	})

	t.Run("input_text_after_catalog", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		s.RestoreBrowserLocation("#components/input-text")
		tt.Frame()

		mustClick(t, tt, "项目名称")
		tt.Type("draft")
		tt.Frame()
		detail := inputExampleState(&s.InputFamily.Examples, "plain")
		if got := detail.Value.Peek(); got != "draft" {
			t.Fatalf("typed value = %q, want %q", got, "draft")
		}

		winBefore := s.window
		bodyBefore := s.Browser.detailBody
		buildsBefore := builds

		tt.SetLocale("en")
		tt.Frame()

		if builds != buildsBefore {
			t.Fatalf("switching locale rebuilt root view: builds %d -> %d", buildsBefore, builds)
		}
		if s.window != winBefore || s.Browser.detailBody != bodyBefore {
			t.Fatalf("switching locale replaced mounted window or detail body: windowSame=%v bodySame=%v",
				s.window == winBefore, s.Browser.detailBody == bodyBefore)
		}
		if !tt.Focused("Project name") {
			t.Fatalf("input lost focus across locale switch; expected focused %q", "Project name")
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		tt.Frame()
		if got := detail.Value.Peek(); got != "" {
			t.Fatalf("undo stack lost after locale switch: value after Ctrl+Z = %q, want empty", got)
		}
	})

	t.Run("code_editor_after_catalog", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		s.RestoreBrowserLocation("#components/CodeEditor-01")
		tt.Frame()

		d := s.CodeEditors.Forms[0]
		label := codeBlockFilename(d.Language.Peek())
		focusGalleryEditor(t, tt, label)
		beforeText := d.Views[0].Buffer.String()
		tt.Type("xyz")
		tt.Frame()
		if d.Views[0].Buffer.String() == beforeText {
			t.Fatal("code editor did not accept typed text")
		}
		// Select the last 3 typed characters to verify selection preservation too.
		for range 3 {
			tt.Key(ui.Shift, ui.KeyLeft)
		}
		tt.Frame()
		selBefore := slices.Clone(d.Views[0].Selections())

		winBefore := s.window
		bodyBefore := s.Browser.detailBody
		buildsBefore := builds

		tt.SetLocale("en")
		tt.Frame()

		if builds != buildsBefore {
			t.Fatalf("switching locale on CodeEditor-01 rebuilt root view: builds %d -> %d", buildsBefore, builds)
		}
		if s.window != winBefore || s.Browser.detailBody != bodyBefore {
			t.Fatalf("CodeEditor-01 replaced mounted window or detail body")
		}
		if !tt.Focused(label) {
			t.Fatalf("CodeEditor-01 lost focus after locale switch")
		}
		selAfter := d.Views[0].Selections()
		if len(selAfter) != len(selBefore) || (len(selBefore) > 0 && selAfter[0] != selBefore[0]) {
			t.Fatalf("CodeEditor-01 selection changed: before=%+v after=%+v", selBefore, selAfter)
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		tt.Frame()
		if d.Views[0].Buffer.String() != beforeText {
			t.Fatalf("CodeEditor-01 undo stack lost after locale switch")
		}
	})

	t.Run("markdown_editor_after_catalog", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		s.RestoreBrowserLocation("#components/MarkdownEditor-01")
		tt.Frame()

		d := s.MarkdownEditors.form(0, false)
		focusGalleryEditor(t, tt, mdEditorCopy("zh-Hans", "RichLabel"))
		beforeMD := d.Editor.Markdown()
		tt.Type("probe")
		tt.Frame()
		if !d.Editor.Dirty() || d.Editor.Markdown() == beforeMD || !strings.Contains(d.Editor.Markdown(), "probe") {
			t.Fatalf("MarkdownEditor-01 did not accept typed text: dirty=%v", d.Editor.Dirty())
		}

		winBefore := s.window
		bodyBefore := s.Browser.detailBody
		buildsBefore := builds

		tt.SetLocale("en")
		tt.Frame()

		if builds != buildsBefore {
			t.Fatalf("switching locale on MarkdownEditor-01 rebuilt root view: builds %d -> %d", buildsBefore, builds)
		}
		if s.window != winBefore || s.Browser.detailBody != bodyBefore {
			t.Fatalf("MarkdownEditor-01 replaced mounted window or detail body")
		}
		if !tt.Focused(mdEditorCopy("en", "RichLabel")) {
			t.Fatalf("MarkdownEditor-01 lost focus after locale switch")
		}
		if !d.Editor.CanUndo() {
			t.Fatal("MarkdownEditor-01 lost undo history after locale switch")
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		tt.Frame()
		if strings.Contains(d.Editor.Markdown(), "probe") {
			t.Fatalf("MarkdownEditor-01 Ctrl+Z failed to undo typed text after locale switch")
		}
	})
}

// Entries whose underlying public control or runtime widget currently reads
// locale during mount or layout rather than solely inside reactive bindings.
// Keep this allowlist minimal and shrink it as controls adopt live locale reads.
var localeRebuildControlAllowlist = map[string]bool{
	// DiffView reads locale when building collapsed gap separators or hunk actions.
	"file-change-approval":    true,
	"file-change-result":      true,
	"diff-viewer-split":       true,
	"diff-viewer-unified":     true,
	"diff-viewer-inline":      true,
	"diff-viewer-context":     true,
	"diff-viewer-editable":    true,
	"diff-viewer-actions":     true,
	"diff-viewer-selection":   true,
	"diff-viewer-annotations": true,
	"diff-viewer-host":        true,
	"diff-viewer-shared":      true,
	"diff-viewer-themes":      true,
	"diff-viewer-patch":       true,
	"diff-viewer-large":       true,

	// Markdown image fallback reads locale inside the SDK image placeholder mount.
	"markdown-reader-fallbacks": true,
}

func TestAllCatalogRoutesLocaleSwitchDoesNotRebuildWindow(t *testing.T) {
	t.Run("home_initial_view", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		buildsBefore := builds
		tt.SetLocale("en")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("home overview rebuilt root view on locale switch: builds %d -> %d", buildsBefore, builds)
		}
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("home overview rebuilt root view on return to zh-Hans: builds %d -> %d", buildsBefore, builds)
		}
	})

	t.Run("catalog_initial_view", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		buildsBefore := builds
		tt.SetLocale("en")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("catalog overview rebuilt root view on locale switch: builds %d -> %d", buildsBefore, builds)
		}
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("catalog overview rebuilt root view on return to zh-Hans: builds %d -> %d", buildsBefore, builds)
		}
	})

	t.Run("entries", func(t *testing.T) {
		var rebuilt []string
		var staleAllow []string
		seenAllowlist := make(map[string]bool, len(localeRebuildControlAllowlist))
		checked := 0
		for _, entry := range catalogEntries {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.ID)
			builds := 0
			tt := newGalleryTester(t, func() {
				builds++
				s.View()
			}, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			buildsBefore := builds
			tt.SetLocale("en")
			tt.Frame()
			didRebuild := builds != buildsBefore
			if localeRebuildControlAllowlist[entry.ID] {
				seenAllowlist[entry.ID] = true
				if !didRebuild {
					staleAllow = append(staleAllow, entry.ID)
				}
			} else {
				checked++
				if didRebuild {
					rebuilt = append(rebuilt, entry.ID)
				}
			}
			tt.Close()
			s.Close()
		}
		if checked < 200 {
			t.Fatalf("expected at least 200 non-allowlisted catalog routes, checked %d", checked)
		}
		if len(rebuilt) > 0 {
			t.Fatalf("entries rebuilt root view on locale switch (%d): %s", len(rebuilt), strings.Join(rebuilt, ", "))
		}
		if len(staleAllow) > 0 {
			t.Fatalf("allowlisted entries no longer rebuild (remove from allowlist): %s", strings.Join(staleAllow, ", "))
		}
		if orphans := missingLocaleAllowlistEntries(localeRebuildControlAllowlist, seenAllowlist); len(orphans) > 0 {
			t.Fatalf("orphan allowlist entries not present in catalogEntries: %s", strings.Join(orphans, ", "))
		}
	})
}

func missingLocaleAllowlistEntries(allowlist, seen map[string]bool) []string {
	var orphans []string
	for id := range allowlist {
		if !seen[id] {
			orphans = append(orphans, id)
		}
	}
	slices.Sort(orphans)
	return orphans
}

func TestLocaleRebuildAllowlistDetectsOrphanKeys(t *testing.T) {
	allow := map[string]bool{"kept-route": true, "removed-route": true}
	seen := map[string]bool{"kept-route": true}
	if got := missingLocaleAllowlistEntries(allow, seen); !slices.Equal(got, []string{"removed-route"}) {
		t.Fatalf("missingLocaleAllowlistEntries = %v, want [removed-route]", got)
	}
}

func TestProjectNavigationOpenMenuTitleFollowsLocaleSwitch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	zhTitle := projectNavigationText("zh-Hans", "conversation-spacing")
	enTitle := projectNavigationText("en", "conversation-spacing")
	row, ok := tt.Find(zhTitle)
	if !ok {
		t.Fatalf("missing row %q", zhTitle)
	}
	tt.RightClickAt(row.Center())
	tt.Frame()

	d := s.projectNavigation.detail
	if d == nil || d.RowMenus["conversation-spacing"] == nil || !d.RowMenus["conversation-spacing"].IsContextOpen() {
		t.Fatal("row context menu did not open")
	}
	menuHasTitle := func(want string) bool {
		var panel ui.Rect
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMenu {
				panel = a.Bounds
				break
			}
		}
		if panel.W <= 0 || panel.H <= 0 {
			return false
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleText && a.Name == want &&
				a.Bounds.X >= panel.X-1 && a.Bounds.X+a.Bounds.W <= panel.X+panel.W+1 &&
				a.Bounds.Y >= panel.Y-1 && a.Bounds.Y+a.Bounds.H <= panel.Y+panel.H+1 {
				return true
			}
		}
		return false
	}
	if !menuHasTitle(zhTitle) {
		t.Fatalf("open row menu missing initial Chinese header title %q", zhTitle)
	}

	tt.SetLocale("en")
	tt.Frame()

	if !d.RowMenus["conversation-spacing"].IsContextOpen() {
		t.Fatal("switching locale closed open row menu")
	}
	if !menuHasTitle(enTitle) {
		t.Fatalf("open row menu title did not update to English %q after locale switch (still zh=%v)", enTitle, menuHasTitle(zhTitle))
	}
}

func TestLocaleSwitchPreservesTranslationAndThinkingCardState(t *testing.T) {
	t.Run("SpeechBubble-06", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/SpeechBubble-06")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		d := &s.speechBubbleTranslation
		d.userOriginal.Set(true)
		d.thinkExpanded.Set(true)
		d.thinkView.Set(toolcall.TranslationViewOriginal)
		d.replyView.Set(sessioncanvas.TranslationViewOriginal)
		d.forkCount.Set(2)
		tt.Frame()

		buildsBefore := builds
		tt.SetLocale("en")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("SpeechBubble-06 rebuilt root view on locale switch: %d -> %d", buildsBefore, builds)
		}
		if !d.userOriginal.Peek() || !d.thinkExpanded.Peek() || d.thinkView.Peek() != toolcall.TranslationViewOriginal || d.replyView.Peek() != sessioncanvas.TranslationViewOriginal || d.forkCount.Peek() != 2 {
			t.Fatalf("SpeechBubble-06 lost state across locale switch: userOrig=%v thinkExp=%v thinkView=%v replyView=%v forks=%d",
				d.userOriginal.Peek(), d.thinkExpanded.Peek(), d.thinkView.Peek(), d.replyView.Peek(), d.forkCount.Peek())
		}
		if !tt.HasText(galleryText("en", "translationDemoHeaderTranslated")) {
			t.Fatalf("SpeechBubble-06 header copy did not localize to English")
		}

		tt.SetLocale("zh-Hans")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("SpeechBubble-06 rebuilt root view returning to zh-Hans: %d -> %d", buildsBefore, builds)
		}
		if !tt.HasText(galleryText("zh-Hans", "translationDemoHeaderTranslated")) {
			t.Fatalf("SpeechBubble-06 header copy did not localize back to Chinese")
		}
	})

	t.Run("ToolCall-08", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/ToolCall-08")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		d := &s.toolCallThinking
		d.simReady.Set(true)
		d.expPending.Set(true)
		d.expReady.Set(false)
		d.viewPending.Set(toolcall.TranslationViewOriginal)
		d.viewOrig.Set(toolcall.TranslationViewTranslated)
		tt.Frame()

		buildsBefore := builds
		tt.SetLocale("en")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("ToolCall-08 rebuilt root view on locale switch: %d -> %d", buildsBefore, builds)
		}
		if !d.simReady.Peek() || !d.expPending.Peek() || d.expReady.Peek() || d.viewPending.Peek() != toolcall.TranslationViewOriginal || d.viewOrig.Peek() != toolcall.TranslationViewTranslated {
			t.Fatalf("ToolCall-08 lost card state across locale switch: simReady=%v expPending=%v expReady=%v viewPending=%v viewOrig=%v",
				d.simReady.Peek(), d.expPending.Peek(), d.expReady.Peek(), d.viewPending.Peek(), d.viewOrig.Peek())
		}
		if !tt.HasText(galleryText("en", "thinkingDemoResetWaiting")) {
			t.Fatalf("ToolCall-08 action button did not localize to English")
		}

		tt.SetLocale("zh-Hans")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("ToolCall-08 rebuilt root view returning to zh-Hans: %d -> %d", buildsBefore, builds)
		}
		if !tt.HasText(galleryText("zh-Hans", "thinkingDemoResetWaiting")) {
			t.Fatalf("ToolCall-08 action button did not localize back to Chinese")
		}
	})

	t.Run("Composer-09", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-09")
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			s.View()
		}, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		d := &s.Composers.VerbatimForm
		buildsBefore := builds
		// Unedited initial draft follows locale switch.
		tt.SetLocale("en")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("Composer-09 rebuilt root view on locale switch: %d -> %d", buildsBefore, builds)
		}
		if got, want := d.draftText.Peek(), galleryText("en", "composerVerbatimInitialDraft"); got != want {
			t.Fatalf("Composer-09 unedited draft in en = %q, want %q", got, want)
		}
		if !tt.HasText(galleryText("en", "composerVerbatimLiveLabel")) {
			t.Fatalf("Composer-09 live label did not localize to English")
		}

		// User-edited draft is preserved across subsequent locale switches.
		d.Composer.ReplaceDraft("Custom [[KeepMe]] note")
		d.draftText.Set("Custom [[KeepMe]] note")
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("Composer-09 rebuilt root view returning to zh-Hans: %d -> %d", buildsBefore, builds)
		}
		if got := d.draftText.Peek(); got != "Custom [[KeepMe]] note" {
			t.Fatalf("Composer-09 clobbered user-edited draft on locale switch: %q", got)
		}
		if !tt.HasText(galleryText("zh-Hans", "composerVerbatimLiveLabel")) {
			t.Fatalf("Composer-09 live label did not localize back to Chinese")
		}
	})
}

func TestComposerOrchestrationLocalePreservesSelection(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/composer-orchestration")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("draft")
	tt.Key(ui.Shift, ui.KeyLeft)
	before := builds
	tt.SetLocale("en")
	tt.Frame()
	if builds != before || !tt.Focused("Message composer") {
		t.Errorf("builds %d -> %d, focused=%v", before, builds, tt.Focused("Message composer"))
	}
	tt.Type("g")
	if got := s.Composers.OrchestrationForm.Composer.Text; got != "drafg" {
		t.Fatalf("replacing selected character after locale switch yielded %q", got)
	}
}
