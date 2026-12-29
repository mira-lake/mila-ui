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

// Invisible measurement text remains in Tester.Texts. Check every field
// exposed to assistive technology, including the disclosure description.
func spoilerExposed(tt *ui.Tester, value string) bool {
	for _, node := range tt.AccessAll() {
		if strings.Contains(node.Name, value) || strings.Contains(node.Value, value) || strings.Contains(node.Description, value) {
			return true
		}
	}
	return false
}

func TestSpoilerGalleryFormsAndNativeEvidence(t *testing.T) {
	for index, id := range spoilerIDs {
		code := fmt.Sprintf("Spoiler-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.key != id || navigationGroup(e) != "内容与集合" || e.NavigationModule != "遮盖文本" {
			t.Fatalf("missing spoiler form: %s", code)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{240, 820} {
					d := &spoilerDemo{}
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderSpoiler(index, d, false) })
					}, float32(width), 400)
					tt.SetLocale(language)
					shot(t, tt, fmt.Sprintf("%s-%s-%d-dark-%v-hidden", code, language, width, dark))
					value := spoilerCopy(language, "Body")
					if index == 1 {
						value = spoilerAccount
						accountCopy, _ := tt.AccessByRole(ui.RoleButton, spoilerCopy(language, "Copy"))
						linkCopy, _ := tt.AccessByRole(ui.RoleButton, spoilerCopy(language, "CopySubscription"))
						if !accountCopy.Disabled || !linkCopy.Disabled || accountCopy.Bounds.X != linkCopy.Bounds.X || accountCopy.Bounds.W != 28 || linkCopy.Bounds.W != 28 {
							t.Fatalf("copy actions lost their shared column: account=%+v link=%+v", accountCopy, linkCopy)
						}
					}
					if spoilerExposed(tt, value) {
						t.Fatal("concealed demo value was exposed")
					}
					labelKey := "Label"
					if index == 1 {
						labelKey = "Account"
					}
					label := "Show " + spoilerCopy(language, labelKey)
					if language == "zh-Hans" {
						label = "显示" + spoilerCopy(language, labelKey)
					}
					mustClick(t, tt, label)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Advance(90 * time.Millisecond)
					if language == "zh-Hans" && !dark && width == 820 {
						shot(t, tt, code+"-reveal-in-progress")
					}
					tt.Advance(time.Second)
					if !tt.HasText(value) || !spoilerExposed(tt, value) || !d.Value.PeekRevealed() {
						t.Fatal("gallery form did not reveal its original text")
					}
					if index == 1 {
						mustClick(t, tt, spoilerCopy(language, "Copy"))
						if tt.Clipboard() != spoilerAccount || d.URL.PeekRevealed() || spoilerExposed(tt, spoilerSubscription) {
							t.Fatal("account copy affected the original value or subscription visibility")
						}
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						tt.Advance(4 * time.Second)
						linkLabel := "Show " + spoilerCopy(language, "Subscription")
						if language == "zh-Hans" {
							linkLabel = "显示" + spoilerCopy(language, "Subscription")
						}
						before, _ := tt.AccessByRole(ui.RoleButton, linkLabel)
						mustClick(t, tt, linkLabel)
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						tt.Advance(time.Second)
						openedLabel := "Hide " + spoilerCopy(language, "Subscription")
						if language == "zh-Hans" {
							openedLabel = "隐藏" + spoilerCopy(language, "Subscription")
						}
						after, _ := tt.AccessByRole(ui.RoleButton, openedLabel)
						if before.Bounds != after.Bounds || !tt.HasText(spoilerSubscription) || !spoilerExposed(tt, spoilerSubscription) {
							t.Fatalf("subscription geometry changed: hidden=%+v open=%+v", before.Bounds, after.Bounds)
						}
					}
					if galleryPending(tt) {
						t.Fatal("gallery form did not settle")
					}
					shot(t, tt, fmt.Sprintf("%s-%s-%d-dark-%v-revealed", code, language, width, dark))
				}
			}
			s := New()
			s.locale = language
			detail := s.spoilerSections(index)
			want := compiledExample(code)
			if detail.BuildCode != nil || detail.resolveCode() != want || !strings.Contains(want, "spoiler.Text") {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", code, language, detail.BuildCode != nil)
			}
			s.Close()
		}
	}
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Spoiler-02")
		tt := newGalleryTester(t, s.View, float32(width), 1000)
		shot(t, tt, fmt.Sprintf("spoiler-account-detail-%d", width))
		if s.Code != "Spoiler-02" || s.Spoilers.Details[1].Value.PeekRevealed() || s.Spoilers.Previews[1].Value.PeekRevealed() {
			t.Fatal("detail entry unexpectedly changed visibility")
		}
	}
}

func TestSpoilerGrainHintTracksDisclosure(t *testing.T) {
	d := &spoilerDemo{}
	tt := newGalleryTester(t, func() { renderSpoiler(0, d, false) }, 600, 300, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	check := func(action, hint string, revealed bool) {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleButton, action+spoilerCopy("en", "Label"))
		if !ok || node.Expanded != revealed || !tt.HasExactText(spoilerCopy("en", hint)) || spoilerExposed(tt, spoilerCopy("en", "Body")) != revealed {
			t.Fatalf("expected %s with %s, got %+v and %v", action, hint, node, tt.Texts())
		}
	}
	check("Show ", "RevealHint", false)
	mustClick(t, tt, "Show "+spoilerCopy("en", "Label"))
	check("Hide ", "HideHint", true)
	tt.Key(0, ui.KeyEscape)
	check("Show ", "RevealHint", false)
}

func TestSpoilerAccountUsageUsesFrostedForm(t *testing.T) {
	if entry, ok := LookupCatalogCode("Timer-03"); !ok || entry.Code != "Timer-03" {
		t.Fatal("spoiler integration replaced the existing timer identity")
	}
	forms := 0
	for _, entry := range Catalog() {
		if strings.HasPrefix(entry.Code, "Spoiler-") {
			forms++
			if entry.key == "spoiler-account" {
				t.Fatal("account usage remained a separate discoverable form")
			}
		}
	}
	if forms != 3 {
		t.Fatalf("expected three visual treatments, got %d", forms)
	}
	entry, ok := LookupCatalogCode("Spoiler-02")
	if !ok || entry.Code != "Spoiler-02" || entry.key != "spoiler-veil" {
		t.Fatalf("frosted form did not resolve by code: %+v", entry)
	}
	if _, ok := LookupCatalogCode("spoiler-veil"); ok {
		t.Fatal("retired entry slug unexpectedly resolved")
	}
	s := New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Spoiler-02")
	if s.Code != "Spoiler-02" {
		t.Fatalf("frosted form code opened %q", s.Code)
	}
	s.Close()
}

func TestSpoilerGalleryRouteVisibilityIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Spoiler-02")
	tt := newGalleryTester(t, s.View, 1440, 1200)
	account := spoilerCopy("zh-Hans", "Account")
	subscription := spoilerCopy("zh-Hans", "Subscription")
	mustClick(t, tt, "显示"+account)
	mustClick(t, tt, "显示"+subscription)
	mustClick(t, tt, spoilerCopy("zh-Hans", "CopySubscription"))
	if tt.Clipboard() != spoilerSubscription {
		t.Fatal("detail did not copy the revealed subscription")
	}

	navigate := func(route string) {
		t.Helper()
		s.RestoreBrowserLocation(route)
		tt.Frame()
	}
	navigate("#components/module/spoiler-text")
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示"+account); !ok {
		t.Fatal("module inherited the retained detail's revealed account")
	}
	mustClick(t, tt, "显示"+account)
	mustClick(t, tt, "隐藏"+account)

	navigate("#components?q=Spoiler-02")
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示"+account); !ok {
		t.Fatal("catalog preview inherited visibility from another route")
	}
	mustClick(t, tt, "显示"+account)
	if !s.Spoilers.Previews[1].Value.PeekRevealed() {
		t.Fatal("catalog activation did not reach its own state")
	}
	navigate("#components/Spoiler-02")
	for _, field := range []string{account, subscription} {
		if _, ok := tt.AccessByRole(ui.RoleButton, "隐藏"+field); !ok {
			t.Fatalf("returning to detail lost disclosure for %q", field)
		}
	}
	navigate("#components/Spoiler-02")
	if s.BrowserLocation() != "#components/Spoiler-02" {
		t.Fatal("detail slug failed to preserve canonical identity")
	}
}
