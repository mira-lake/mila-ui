package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpeechBubbleGalleryFormsAndNativeEvidence(t *testing.T) {
	for index, id := range speechBubbleIDs {
		code := fmt.Sprintf("SpeechBubble-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || navigationGroup(e) != "AI 组件" || e.NavigationModule != "消息与过程" {
			t.Fatalf("missing message flow form: %s", code)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{300, 820} {
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(20).Children(func() { renderSpeechBubble(c, index, false) })
					}, width, 1000)
					tt.SetLocale(language)
					if index != 1 {
						body := speechBubbleOptions(index, language).Text
						if !tt.HasText(body) {
							t.Fatal("gallery changed the original body")
						}
						mustClick(t, tt, bubbleCopy(language, "Copy"))
						if tt.Clipboard() != body {
							t.Fatal("gallery copy included footer text")
						}
						tt.Move(0, 0)
						tt.Advance(4 * time.Second)
						if tt.FramePending() {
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
			tt := ui.NewTester(s.View, width, 1000)
			if !tt.HasText(bubbleCopy("zh-Hans", "Body")) || !tt.HasText("复制代码") {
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
)
func TestCopiedSpeechBubble(t *testing.T) {
`)
	for _, language := range []string{"zh-Hans", "en"} {
		for index, id := range speechBubbleIDs {
			source := speechBubbleSource(index, language)
			if index != 1 && !strings.Contains(source, fmt.Sprintf("%q", speechBubbleOptions(index, language).Text)) {
				t.Fatal("snippet body differs from the actual preview")
			}
			fmt.Fprintf(&copied, "t.Run(%q, func(t *testing.T) {\n", language+"/"+id)
			copied.WriteString(`
    tt := ui.NewTester(func(c *ui.Context) {
        ui.Column(c).Fill().Padding(20).Children(func() {
` + source + `
        })
    }, 820, 1000)
`)
			texts := []string{speechBubbleOptions(index, language).Text}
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
