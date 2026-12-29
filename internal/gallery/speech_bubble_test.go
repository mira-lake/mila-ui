package gallery

import (
	"fmt"
	"math"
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
		if !ok || e.key != id || navigationGroup(e) != "AI 对话与执行" || e.NavigationModule != "消息气泡" {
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

func TestSpeechBubble03PreviewLinesReadout(t *testing.T) {
	findReadout := func(tt *ui.Tester, sliderBounds ui.Rect, want string) (ui.AccessInfo, bool) {
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleText && a.Name == want && a.Bounds.W > 0 && a.Bounds.H > 0 &&
				a.Bounds.X >= sliderBounds.X+sliderBounds.W-0.5 &&
				a.Bounds.Y >= sliderBounds.Y-4 &&
				a.Bounds.Y+a.Bounds.H <= sliderBounds.Y+sliderBounds.H+4 {
				return a, true
			}
		}
		return ui.AccessInfo{}, false
	}

	for _, tc := range []struct {
		name   string
		locale string
		mode   theme.AppearanceMode
		width  float32
	}{
		{"en-dark-desktop", "en", theme.AppearanceDark, 1280},
		{"zh-light-desktop", "zh-Hans", theme.AppearanceLight, 1280},
		{"en-black-compact", "en", theme.AppearanceBlack, 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/SpeechBubble-03")
			tt := newGalleryTester(t, s.View, tc.width, 1000, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(tc.locale)
			tt.Frame()

			labelText := bubbleCopy(tc.locale, "PreviewLines")
			labelNode, ok := tt.AccessByRole(ui.RoleText, labelText)
			if !ok || labelNode.Bounds.W <= 0 || labelNode.Bounds.H <= 0 {
				t.Fatalf("missing preview lines label %q", labelText)
			}
			sliderNode, ok := tt.AccessByRole(ui.RoleSlider, labelText)
			if !ok || sliderNode.Bounds.W <= 0 || sliderNode.Bounds.H <= 0 {
				t.Fatalf("missing preview lines slider %q", labelText)
			}
			readout6, ok := findReadout(tt, sliderNode.Bounds, "6")
			if !ok {
				t.Fatalf("missing default preview lines readout beside slider %+v", sliderNode.Bounds)
			}
			gap := readout6.Bounds.X - (sliderNode.Bounds.X + sliderNode.Bounds.W)
			if gap < 4 || gap > 32 {
				t.Fatalf("unexpected gap between slider and readout: %g (slider=%+v readout=%+v)", gap, sliderNode.Bounds, readout6.Bounds)
			}
			if readout6.Bounds.Y < labelNode.Bounds.Y+labelNode.Bounds.H-0.5 {
				t.Fatalf("readout %+v overlaps label %+v", readout6.Bounds, labelNode.Bounds)
			}
			if readout6.Bounds.X+readout6.Bounds.W > tc.width+0.5 {
				t.Fatalf("readout %+v overflows viewport width %g", readout6.Bounds, tc.width)
			}
			if diff := math.Abs(float64(readout6.Bounds.Center().Y - sliderNode.Bounds.Center().Y)); diff > 1.5 {
				t.Fatalf("readout center misaligned with slider: slider=%+v readout=%+v diff=%g", sliderNode.Bounds, readout6.Bounds, diff)
			}

			// Keyboard adjustment updates the readout, bubble height, and saved state without shifting slider width.
			tt.ClickAt(sliderNode.Bounds.Center())
			tt.Key(0, ui.KeyEnd)
			tt.Frame()
			sliderAt12, ok := tt.AccessByRole(ui.RoleSlider, labelText)
			if !ok {
				t.Fatal("slider disappeared after moving to maximum")
			}
			readout12, ok := findReadout(tt, sliderAt12.Bounds, "12")
			if !ok {
				t.Fatalf("readout did not update to 12 beside slider %+v", sliderAt12.Bounds)
			}
			if _, stale := findReadout(tt, sliderAt12.Bounds, "6"); stale {
				t.Fatal("stale readout 6 remained visible after moving to 12")
			}
			if math.Abs(float64(sliderAt12.Bounds.W-sliderNode.Bounds.W)) > 0.5 {
				t.Fatalf("slider width shifted between 1-digit and 2-digit readouts: before=%g after=%g", sliderNode.Bounds.W, sliderAt12.Bounds.W)
			}
			if got := *s.speechBubblePreviewLines(2); got != 12 {
				t.Fatalf("saved preview lines = %g, want 12", got)
			}
			if readout12.Bounds.X+readout12.Bounds.W > tc.width+0.5 {
				t.Fatalf("2-digit readout %+v overflows viewport width %g", readout12.Bounds, tc.width)
			}

			tt.Key(0, ui.KeyHome)
			tt.Frame()
			sliderAt2, ok := tt.AccessByRole(ui.RoleSlider, labelText)
			if !ok {
				t.Fatal("slider disappeared after moving to minimum")
			}
			if _, ok := findReadout(tt, sliderAt2.Bounds, "2"); !ok {
				t.Fatalf("readout did not update to 2 beside slider %+v", sliderAt2.Bounds)
			}
			if math.Abs(float64(sliderAt2.Bounds.W-sliderNode.Bounds.W)) > 0.5 {
				t.Fatalf("slider width shifted at minimum value: before=%g after=%g", sliderNode.Bounds.W, sliderAt2.Bounds.W)
			}
			if sliderAt2.Bounds.Y >= sliderAt12.Bounds.Y {
				t.Fatalf("lowering preview lines from 12 to 2 did not shrink the folded bubble: y2=%g y12=%g", sliderAt2.Bounds.Y, sliderAt12.Bounds.Y)
			}
			if got := *s.speechBubblePreviewLines(2); got != 2 {
				t.Fatalf("saved preview lines = %g, want 2", got)
			}

			// Persisted value reappears after route round-trip, and live locale switch updates the label.
			s.RestoreBrowserLocation("#components/SpeechBubble-01")
			tt.Frame()
			s.RestoreBrowserLocation("#components/SpeechBubble-03")
			tt.Frame()
			sliderReturned, ok := tt.AccessByRole(ui.RoleSlider, labelText)
			if !ok {
				t.Fatal("slider missing after route return")
			}
			if _, ok := findReadout(tt, sliderReturned.Bounds, "2"); !ok {
				t.Fatal("persisted preview lines readout 2 lost after route return")
			}

			otherLocale := "zh-Hans"
			if tc.locale == "zh-Hans" {
				otherLocale = "en"
			}
			tt.SetLocale(otherLocale)
			tt.Frame()
			wantLabel := bubbleCopy(otherLocale, "PreviewLines")
			if _, ok := tt.AccessByRole(ui.RoleText, wantLabel); !ok {
				t.Fatalf("preview lines label did not switch to %q for locale %s", wantLabel, otherLocale)
			}
			sliderLocalized, ok := tt.AccessByRole(ui.RoleSlider, wantLabel)
			if !ok {
				t.Fatalf("slider label did not switch to %q for locale %s", wantLabel, otherLocale)
			}
			if _, ok := findReadout(tt, sliderLocalized.Bounds, "2"); !ok {
				t.Fatalf("preview lines readout lost after live locale switch (slider=%+v)", sliderLocalized.Bounds)
			}
		})
	}
}
