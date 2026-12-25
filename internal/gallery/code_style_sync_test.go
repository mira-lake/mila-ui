package gallery

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func imagesEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func TestMountedCodeReadersFollowDynamicCodeStyle(t *testing.T) {
	t.Run("agent_guide_row", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/HelpTip-01")
		tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		d := s.documentState()
		d.Scroll.ScrollTo(0, d.Scroll.MaxY())
		tt.Frame()

		expandLabel := galleryText("en", "codeAction", map[string]any{
			"action":  galleryText("en", "documentAgentGuideExpand"),
			"example": "HelpTip-01 · " + galleryText("en", "documentAgentGuideTitle"),
		})
		mustClick(t, tt, expandLabel)
		tt.Frame()

		if d.agentGuideReader == nil {
			t.Fatal("agent guide reader not mounted after expanding")
		}

		s.setCodeStyle(codeblock.CodeStyleGitHub)
		tt.Frame()
		if got := d.agentGuideReader.Style(); got != codeblock.CodeStyleGitHub {
			t.Fatalf("agentGuideReader.Style() = %q, want %q", got, codeblock.CodeStyleGitHub)
		}
	})

	t.Run("search_results", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/SearchResults-01")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		d := s.SearchResults.demo(false)
		res, ok := d.Search.Selected()
		if !ok || res.Document() == nil {
			t.Fatal("SearchResults-01 did not select an initial document")
		}
		doc := res.Document()
		r := d.reader(doc)
		wantDracula := codeblock.CodeThemeFor(s.Appearance.Theme, codeblock.CodeStyleDracula)
		if r.State.Theme != nil && r.State.Theme.TokenColor(editor.TokenKeyword) == wantDracula.TokenColor(editor.TokenKeyword) {
			t.Fatal("initial preview theme unexpectedly matches Dracula")
		}

		s.setCodeStyle(codeblock.CodeStyleDracula)
		tt.Frame()
		if r.State.Theme == nil {
			t.Fatal("SearchResults preview theme is nil after switching to Dracula")
		}
		if got := r.State.Theme.TokenColor(editor.TokenKeyword); got != wantDracula.TokenColor(editor.TokenKeyword) {
			t.Fatalf("SearchResults preview theme did not update to Dracula: got=%v want=%v", got, wantDracula.TokenColor(editor.TokenKeyword))
		}

		d.open(res)
		tt.Frame()
		wantCat := codeblock.CodeThemeFor(s.Appearance.Theme, codeblock.CodeStyleCatppuccin)
		s.setCodeStyle(codeblock.CodeStyleCatppuccin)
		tt.Frame()
		if r.Source.Theme == nil {
			t.Fatal("SearchResults source theme is nil after switching to Catppuccin")
		}
		if got := r.Source.Theme.TokenColor(editor.TokenKeyword); got != wantCat.TokenColor(editor.TokenKeyword) {
			t.Fatalf("SearchResults source theme did not update to Catppuccin: got=%v want=%v", got, wantCat.TokenColor(editor.TokenKeyword))
		}
	})

	t.Run("message_images", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/SpeechBubble-04")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		s.setCodeStyle(codeblock.CodeStyleTokyoNight)
		tt.Frame()
		if got := s.MessageImages.Form.ReplyReader.Style(); got != codeblock.CodeStyleTokyoNight {
			t.Fatalf("MessageImages ReplyReader.Style() = %q, want %q", got, codeblock.CodeStyleTokyoNight)
		}
	})

	t.Run("turn_changes", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/TurnChanges-01")
		tt := newGalleryTester(t, s.View, 1440, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("4 changed files"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(400 * time.Millisecond)
		if err := tt.Click("viewer.go"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(400 * time.Millisecond)

		beforeInline := tt.Image()
		s.setCodeStyle(codeblock.CodeStyleDracula)
		tt.Frame()
		afterInline := tt.Image()
		if imagesEqual(beforeInline, afterInline) {
			t.Fatal("TurnChanges inline diff pixels did not change after switching CodeStyle to Dracula")
		}

		d := &s.TurnChanges.Form
		samples := d.samples()
		if d.Drawer == nil {
			t.Fatal("TurnChanges drawer state not mounted")
		}
		d.Drawer.show(samples[0], "diff", false)
		tt.Frame()
		wantCat := codeblock.CodeThemeFor(s.Appearance.Theme, codeblock.CodeStyleCatppuccin)
		s.setCodeStyle(codeblock.CodeStyleCatppuccin)
		tt.Frame()
		selected := d.Drawer.selected.Peek()
		if selected == nil || selected.diff == nil || selected.diff.Theme == nil {
			t.Fatal("TurnChanges drawer diff theme is nil after switching to Catppuccin")
		}
		if got := selected.diff.Theme.TokenColor(editor.TokenKeyword); got != wantCat.TokenColor(editor.TokenKeyword) {
			t.Fatalf("TurnChanges drawer diff theme did not update to Catppuccin: got=%v want=%v", got, wantCat.TokenColor(editor.TokenKeyword))
		}

		d.Drawer.mode.Set("source")
		tt.Frame()
		wantTokyo := codeblock.CodeThemeFor(s.Appearance.Theme, codeblock.CodeStyleTokyoNight)
		s.setCodeStyle(codeblock.CodeStyleTokyoNight)
		tt.Frame()
		ed := selected.code.Editor()
		if ed == nil || ed.Theme == nil {
			t.Fatal("TurnChanges drawer code block editor/theme is nil")
		}
		if got := ed.Theme.TokenColor(editor.TokenKeyword); got != wantTokyo.TokenColor(editor.TokenKeyword) {
			t.Fatalf("TurnChanges drawer code block theme did not update to TokyoNight: got=%v want=%v", got, wantTokyo.TokenColor(editor.TokenKeyword))
		}
	})

	t.Run("table_of_contents", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/TableOfContents-01")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		s.setCodeStyle(codeblock.CodeStyleGitHub)
		tt.Frame()
		if got := s.contentsDemo().reader.Style(); got != codeblock.CodeStyleGitHub {
			t.Fatalf("TableOfContents reader.Style() = %q, want %q", got, codeblock.CodeStyleGitHub)
		}
	})
}
