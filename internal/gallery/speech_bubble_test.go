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
	var copied strings.Builder
	copied.WriteString(`package input_test
import (
    "testing"
    "github.com/egoist/mygo/ui"
    "github.com/egoist/mygo/style"
    "github.com/mira-lake/mila-ui/ui/prop"
)
func TestCopiedSpeechBubble(t *testing.T) {
`)
	for _, language := range []string{"zh-Hans", "en"} {
		for index, id := range speechBubbleIDs {
			source := speechBubbleSource(index, language)
			if index != 1 && !strings.Contains(source, fmt.Sprintf("%q", speechBubbleText(index, language))) {
				t.Fatal("snippet body differs from the actual preview")
			}
			fmt.Fprintf(&copied, "t.Run(%q, func(t *testing.T) {\n", language+"/"+id)
			copied.WriteString(`
    tt := ui.NewTester(func() {
        ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
` + source + `
        })
    }, 820, 1000)
    defer tt.Close()
`)
			texts := []string{speechBubbleText(index, language)}
			if index == 1 {
				texts = nil
				for _, placement := range speechBubblePlacements {
					texts = append(texts, bubbleCopy(language, placement.textKey))
				}
			}
			fmt.Fprintf(&copied, `
    for _, text := range %#v {
        if !tt.HasText(text) { t.Fatalf("copied usage did not render message %%q", text) }
    }
})
`, texts)
		}
	}
	copied.WriteString("}\n")
	testCopiedUsage(t, copied.String(), "TestCopiedSpeechBubble")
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
	code := speechBubbleInlineTagsCode("en", &d)
	if strings.Contains(code, "handleInlineTag(") || !strings.Contains(code, fmt.Sprintf("%q", text)) || !strings.Contains(code, "Queued:        prop.True") {
		t.Fatal("source did not follow inline message settings")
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
	if !strings.Contains(tt.Clipboard(), fmt.Sprintf("%q", body)) {
		t.Error("copied example omitted the visible body")
	}
	for i := range speechBubbleIDs {
		if speechBubbleSource(i, "en-US") != speechBubbleSource(i, "en") {
			t.Errorf("example %d did not match the English preview", i)
		}
	}
}
