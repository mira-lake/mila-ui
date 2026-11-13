package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpoilerGalleryFormsAndNativeEvidence(t *testing.T) {
	for index, id := range spoilerIDs {
		code := fmt.Sprintf("Spoiler-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || navigationGroup(e) != "基础控件" || e.NavigationModule != "遮盖文本" {
			t.Fatalf("missing spoiler form: %s", code)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{240, 820} {
					d := &spoilerDemo{}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(20).Children(func() { renderSpoiler(c, index, d, false) })
					}, width, 400)
					tt.SetLocale(language)
					shot(t, tt, fmt.Sprintf("%s-%s-%d-dark-%v-hidden", code, language, width, dark))
					value := spoilerCopy(language, "Body")
					if index == 2 {
						value = spoilerAccount
					}
					if tt.HasText(value) {
						t.Fatal("concealed demo value was mounted")
					}
					label := "Show " + spoilerOptions(index, language).Label
					if language == "zh-Hans" {
						label = "显示" + spoilerOptions(index, language).Label
					}
					mustClick(t, tt, label)
					tt.Move(0, 0)
					tt.Advance(90 * time.Millisecond)
					if language == "zh-Hans" && !dark && width == 820 {
						shot(t, tt, code+"-reveal-in-progress")
					}
					tt.Advance(time.Second)
					if !tt.HasText(value) || !d.Value.Revealed {
						t.Fatal("gallery form did not reveal its original text")
					}
					if index == 2 {
						mustClick(t, tt, spoilerCopy(language, "Copy"))
						if tt.Clipboard() != spoilerAccount || d.URL.Revealed || tt.HasText(spoilerSubscription) {
							t.Fatal("account copy affected the original value or subscription visibility")
						}
						tt.Move(0, 0)
						tt.Advance(4 * time.Second)
					}
					if tt.FramePending() {
						t.Fatal("gallery form did not settle")
					}
					shot(t, tt, fmt.Sprintf("%s-%s-%d-dark-%v-revealed", code, language, width, dark))
				}
			}
			if !strings.Contains(spoilerSource(index, language), "spoiler.Text") || !strings.Contains(spoilerSource(index, language), fmt.Sprintf("%q", spoilerOptions(index, language).Label)) {
				t.Fatal("usage does not match the rendered form")
			}
		}
	}
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Spoiler-03")
		tt := ui.NewTester(s.View, width, 1000)
		shot(t, tt, fmt.Sprintf("spoiler-account-detail-%d", width))
		if s.Spoilers.Details[2].Value.Revealed || s.Spoilers.Previews[2].Value.Revealed {
			t.Fatal("detail entry unexpectedly changed visibility")
		}
	}
}
