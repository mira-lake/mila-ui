package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpeechBubbleGalleryFormsAndNativeEvidence(t *testing.T) {
	for index, id := range speechBubbleIDs {
		code := fmt.Sprintf("SpeechBubble-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || navigationGroup(e) != "AI 对话与执行" || e.NavigationModule != "消息气泡" {
			t.Fatalf("missing message flow form: %s", code)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{300, 820} {
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderSpeechBubble(index, false) })
					}, float32(width), 1000)
					tt.SetLocale(language)
					if index != 1 {
						body := speechBubbleText(index, language)
						if !tt.HasText(body) {
							t.Fatal("gallery changed the original body")
						}
						mustClick(t, tt, bubbleCopy(language, "Copy"))
						if tt.Clipboard() != body {
							t.Fatal("gallery copy included footer text")
						}
						tt.MoveTo(ui.Point{})
						tt.Advance(4 * time.Second)
						if galleryPending(tt) {
							t.Fatal("copy feedback did not settle")
						}
					}
					shot(t, tt, fmt.Sprintf("%s-%s-%d-dark-%v", code, language, width, dark))
				}
			}
		}
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/SpeechBubble-01")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			if !tt.HasText(bubbleCopy("zh-Hans", "Body")) || !tt.HasText("复制") {
				t.Fatal("detail page lost real message or matching usage")
			}
			shot(t, tt, fmt.Sprintf("speech-bubble-detail-%d-dark-%v", width, dark))
			s.Close()
		}
	}
}

func TestSpeechBubbleCopiedUsageMatchesThePreview(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range speechBubbleIDs {
		codeID := fmt.Sprintf("SpeechBubble-%02d", index+1)
		want := compiledExample(codeID)
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			detail := s.speechBubbleSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", codeID, language, detail.BuildCode != nil)
			}
		}
		if !strings.Contains(want, "speechbubble.Bubble(") {
			t.Fatalf("%s compiled snippet missing speechbubble.Bubble", codeID)
		}
	}
}

func TestInlineMessageActionsFollowVisibleBody(t *testing.T) {
	var d speechBubbleInlineDemo
	d.init()
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() { d.preview(700); d.settings() })
	}, 740, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "/review")
	if got := *d.LastTag.Peek(); got.ID != "cmd-review" || got.Label != "/review" {
		t.Fatalf("tag receipt = %+v", got)
	}
	mustClick(t, tt, galleryText("en", "bubbleInlineSettingReadOnly"))
	mustClick(t, tt, galleryText("en", "bubbleInlineSettingLong"))
	if !tt.HasText(galleryText("en", "bubbleInlineFeedbackReadOnly")) {
		t.Fatal("read-only mode kept the previous callback")
	}
	text, _ := speechBubbleInlineSample("en", true)
	mustClick(t, tt, bubbleCopy("en", "Copy"))
	if tt.Clipboard() != text {
		t.Fatal("copy lost the rest of the folded message")
	}
	mustClick(t, tt, galleryText("en", "bubbleInlineSettingQueued"))
	if !d.Queued.Peek() || !d.Long.Peek() || !d.ReadOnly.Peek() {
		t.Fatal("inline message settings did not update live demo state")
	}
	s := New()
	defer s.Close()
	if detail := s.speechBubbleInlineTagsSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("SpeechBubble-05") {
		t.Fatalf("SpeechBubble-05 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestInlineMessageUsesDefaultBodyLanguageForAttachments(t *testing.T) {
	var d speechBubbleInlineDemo
	d.init()
	tt := newGalleryTester(t, func() { d.preview(760) }, 800, 820)
	tt.SetLocale("")
	_, tags := speechBubbleInlineSample("", false)
	if len(tags) != 6 {
		t.Errorf("default body has %d inline tags, want 6", len(tags))
	}
	for _, attachment := range []struct{ label, id string }{{"[截图1]", "att-image"}, {"[粘贴1]", "att-paste"}} {
		mustClick(t, tt, attachment.label)
		if got := *d.LastTag.Peek(); got.ID != attachment.id || got.Label != attachment.label {
			t.Fatalf("attachment %q opened %+v", attachment.label, got)
		}
	}
}

func TestSpeechBubbleRegionalLocaleCopiesVisibleBody(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SpeechBubble-01")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en-US")
	body := speechBubbleText(0, "en-US")
	if body != bubbleCopy("en", "Body") || !tt.HasText(body) {
		t.Fatal("missing English message for the regional locale")
	}
	mustClick(t, tt, "Copy: SpeechBubble-01 · Go")
	if got, want := tt.Clipboard(), compiledExample("SpeechBubble-01"); got != want {
		t.Fatalf("copied snippet drifted from compiled canonical example:\ngot:\n%s\nwant:\n%s", got, want)
	}
	for i := range speechBubbleIDs {
		want := compiledExample(fmt.Sprintf("SpeechBubble-%02d", i+1))
		s.locale = "en-US"
		if detail := s.speechBubbleSections(i); detail.BuildCode != nil || detail.resolveCode() != want {
			t.Errorf("example %d drifted from compiled canonical example", i)
		}
	}
}
