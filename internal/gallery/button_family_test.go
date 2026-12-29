package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonFormsHaveDistinctRoutesAndMatchingDocuments(t *testing.T) {
	forms := []string{"button", "button-icon-text", "button-icon", "button-toggle", "button-mode", "button-menu", "button-split", "button-loading", "button-motion"}
	firstAction := map[string]string{"button": "保存", "button-icon-text": "添加项目", "button-icon": "复制", "button-toggle": "Fast", "button-mode": "Plan，切换到Build", "button-menu": "操作", "button-split": "导出", "button-loading": "提交", "button-motion": "转动图标"}
	for _, id := range forms {
		entry, ok := lookupCatalogKeyForTest(id)
		if !ok || entry.Legacy || entry.NavigationModule != "按钮" || entry.sections == nil || !entry.LivePreview {
			t.Fatalf("missing explicit form: %s", id)
		}
		for _, width := range []int{1440, 390} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
					tt := newGalleryTester(t, s.View, float32(width), 844)
					if !tt.HasText(entry.Name) {
						t.Fatal("new component title missing")
					}
					action, found := tt.AccessNamed(firstAction[id])
					if !found || action.Bounds.H < 28 {
						t.Fatal("first viewport has no real component")
					}
					if action.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > float32(width)+1 || action.Bounds.Y+action.Bounds.H > 844 {
						t.Fatalf("first specimen is not visible: %+v", action.Bounds)
					}

					detail, reading, isReading := s.entryContent(catalogEntry(s.Code))
					if outline := documentOutline(detail, reading, isReading); len(outline) > 1 {
						for _, section := range outline {
							if width < 1200 {
								mustClick(t, tt, "本页目录")
							}
							mustClick(t, tt, "跳转到"+section.Title)
							tt.Frame()
							tt.Frame()
						}
					}
				})
			}
		}
	}
	s := New()
	defer s.Close()
	for _, id := range forms {
		entry, _ := lookupCatalogKeyForTest(id)
		detail := entry.sections(s)
		want := compiledExample(entry.Code)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s code mismatch (dynamic=%v)", entry.Code, detail.BuildCode != nil)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "button-example.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
			t.Fatalf("invalid usage %s: %v", entry.Code, err)
		}
	}
}

func TestButtonCardAndDocumentStateAreIndependent(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-05")
	tt := newGalleryTester(t, s.View, 1440, 844)
	mustClick(t, tt, "Plan，切换到Build")
	state := buttonExampleState(&s.ButtonFamily.Examples, "button-plan-build")
	if !state.Build.Peek() || s.Mode != "" {
		t.Fatal("document mode did not switch in place")
	}
	s.RestoreBrowserLocation("#components?q=模式切换按钮")
	tt.Frame()
	if state := buttonExampleState(&s.ButtonFamily.Previews, "button-mode"); state.Build.Peek() {
		t.Fatal("document mode leaked into card")
	}
	mustClick(t, tt, "Plan，切换到Build")
	if s.Mode != "catalog" || !strings.Contains(s.Query, "模式") {
		t.Fatal("card control navigated away")
	}
	s.RestoreBrowserLocation("#components/Button-05")
	tt.Frame()
	if !state.Build.Peek() {
		t.Fatal("returning discarded document state")
	}
}

func TestLoadingSpecimensKeepContentWidthWhenBusy(t *testing.T) {
	for _, width := range []int{1440, 390} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", width, dark), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/Button-08")
				tt := newGalleryTester(t, s.View, float32(width), 844)
				before, ok := tt.AccessByRole(ui.RoleButton, "提交")
				if !ok || before.Bounds.W < 36 || before.Bounds.W > 120 {
					t.Fatalf("text loading specimen stretched beyond its content: %+v", before.Bounds)
				}
				mustClick(t, tt, "提交")
				after, _ := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "loadingSpecBusy"))
				if !after.Busy || before.Bounds.W != after.Bounds.W {
					t.Fatal("loading changed the specimen width")
				}
			})
		}
	}
}

func TestButtonMenuExamplesFitAndAlign(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, split := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%v/split=%v", width, dark, split), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					code, label := "Button-06", galleryText("zh-Hans", "buttonSections35")
					if split {
						code, label = "Button-07", galleryText("zh-Hans", "buttonSections42")
					}
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 900)
					mustClick(t, tt, label)
					trigger, _ := tt.AccessByRole(ui.RoleMenuButton, label)
					panel, ok := tt.AccessByRole(ui.RoleMenu, "")
					if !ok || panel.Bounds.W >= 200 || panel.Bounds.X < 0 || panel.Bounds.X+panel.Bounds.W > float32(width) {
						t.Fatalf("short menu did not fit its example: %+v", panel)
					}
					if split && math.Abs(float64(panel.Bounds.X+panel.Bounds.W-trigger.Bounds.X-trigger.Bounds.W)) > 1 {
						t.Fatalf("split popup detached from the joined end: trigger=%v panel=%v", trigger.Bounds, panel.Bounds)
					}
					shot(t, tt, fmt.Sprintf("%s-open-%d-%v", code, width, dark))
					tt.Key(0, ui.KeyEscape)
					if !tt.Focused(label) {
						t.Fatal("popup dismissal lost the native trigger focus")
					}
				})
			}
		}
	}
}

func TestButton01EnglishPath(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.locale = "en"
	tt := newGalleryTester(t, s.View, 1440, 844)
	tt.SetLocale("en")

	// Search in English to locate Button-01.
	matches := browserMatches("Text Button", "")
	if len(matches) == 0 || matches[0].Code != "Button-01" {
		t.Fatalf("expected Button-01 first for English search, got %+v", matches)
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()

	for _, want := range []string{
		"Text Button",
		"Action hierarchy",
		"Sizes",
		"Disabled",
		"Save",
		"Cancel",
		"Later",
		"Remove",
		"Disable buttons",
		"Reduce motion",
		"Agent Guide",
		"Go",
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing English Button-01 text %q", want)
		}
	}
	enPurpose := galleryText("en", "catalog_button_purpose")
	if enPurpose == galleryText("zh-Hans", "catalog_button_purpose") {
		t.Fatal("missing translated Button-01 catalog purpose metadata")
	}
	if tt.HasText(enPurpose) || tt.HasText("Interaction contract") {
		t.Fatal("Button-01 detail page should omit purpose subtitle and interaction contract prose")
	}

	// Click an action and verify English feedback.
	mustClick(t, tt, "Save")
	tt.Frame()
	if !tt.HasText("Pressed “Save”.") {
		t.Fatal("missing English action feedback after clicking Save")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("已按下“保存”。") {
		t.Fatal("switching language left the last action label in English")
	}
	tt.SetLocale("en")
	tt.Frame()

	// Verify TOC navigation works in English.
	mustClick(t, tt, "Jump to Sizes")
	tt.Frame()

	// Verify copyable Go snippet for Button-01 stays identical to the canonical
	// compiled English example across locale switches and live setting toggles
	// while the live preview still responds to settings.
	entry, ok := LookupCatalogCode("Button-01")
	if !ok {
		t.Fatal("missing Button-01 catalog entry")
	}
	want := compiledExample("Button-01")
	d := s.buttonExample("button-faces")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		tt.SetLocale(lang)
		for _, disabled := range []bool{false, true, false} {
			d.Disabled.Set(disabled)
			d.Reduced.Set(disabled)
			tt.Frame()
			saveLabel := galleryText(lang, "renderButtonFaces01")
			if btn, ok := tt.AccessByRole(ui.RoleButton, saveLabel); !ok || btn.Disabled != disabled {
				t.Fatalf("lang=%s disabled=%t: live Save button state = (%v, %+v)", lang, disabled, ok, btn)
			}
			detail := entry.sections(s)
			if detail.BuildCode != nil {
				t.Fatal("Button-01 should use static compiled example Code instead of BuildCode")
			}
			if got := detail.resolveCode(); got != want {
				t.Fatalf("Button-01 snippet drifted (lang=%s disabled=%t):\ngot:\n%s\nwant:\n%s", lang, disabled, got, want)
			}
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "button-example.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
		t.Fatalf("invalid Button-01 usage: %v", err)
	}
}

func TestButtonFeedbackAndLiveSettings(t *testing.T) {
	d := newButtonExample()
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderButtonFaces(d)
			d.feedback()
		})
	}, 420, 350)
	tt.SetLocale("en")
	mustClick(t, tt, "Save")
	if !tt.HasText("Pressed “Save”.") {
		t.Fatal("missing first action feedback")
	}
	before := tt.Stats()
	mustClick(t, tt, "Cancel")
	if !tt.HasText("Pressed “Cancel”.") || tt.Stats().Made != before.Made {
		t.Fatal("changing the last action replaced the preview or kept its old label")
	}
	d.Disabled.Set(true)
	d.Reduced.Set(true)
	tt.Frame()
	if b, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok || !b.Disabled || tt.Stats().Made != before.Made {
		t.Fatal("settings should update existing faces")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText(galleryText("zh-Hans", "renderButtonFaces05", map[string]any{"action": galleryText("zh-Hans", "renderButtonFaces02")})) {
		t.Fatal("saved feedback kept the old language")
	}
	s := New()
	defer s.Close()
	for _, code := range []string{"Button-02", "Button-04", "Button-05", "Button-06", "Button-07", "Button-09"} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing %s", code)
		}
		want := compiledExample(code)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := entry.sections(s)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s snippet drifted (lang=%s dynamic=%v)", code, lang, detail.BuildCode != nil)
			}
		}
	}
}

func TestButtonToggleFavoriteUsesFilledStarWhenActive(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			s.RestoreBrowserLocation("#components/Button-04")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale("en")

			star, ok := tt.AccessByRole(ui.RoleToggleButton, galleryText("en", "buttonSections30"))
			if !ok || star.Checked {
				t.Fatalf("initial favorite toggle = (%v, %+v)", ok, star)
			}
			cx, cy := int(star.Bounds.Center().X), int(star.Bounds.Center().Y)
			bgX, bgY := int(star.Bounds.X)+4, int(star.Bounds.Y)+4

			offImg := tt.Image()
			if offImg.RGBAAt(cx, cy) != offImg.RGBAAt(bgX, bgY) {
				t.Fatalf("inactive favorite star should remain hollow at center: center=%v bg=%v", offImg.RGBAAt(cx, cy), offImg.RGBAAt(bgX, bgY))
			}

			mustClick(t, tt, galleryText("en", "buttonSections30"))
			tt.MoveTo(ui.Point{})
			tt.Frame()
			activeStar, ok := tt.AccessByRole(ui.RoleToggleButton, galleryText("en", "buttonSections30"))
			if !ok || !activeStar.Checked {
				t.Fatalf("favorite toggle did not activate: (%v, %+v)", ok, activeStar)
			}
			onImg := tt.Image()
			if onImg.RGBAAt(cx, cy) == onImg.RGBAAt(bgX, bgY) {
				t.Fatalf("active favorite star should render filled center: center=%v bg=%v", onImg.RGBAAt(cx, cy), onImg.RGBAAt(bgX, bgY))
			}

			mustClick(t, tt, galleryText("en", "buttonSections30"))
			tt.MoveTo(ui.Point{})
			tt.Frame()
			revertedImg := tt.Image()
			if revertedImg.RGBAAt(cx, cy) != revertedImg.RGBAAt(bgX, bgY) {
				t.Fatalf("deactivated favorite star did not restore hollow center: center=%v bg=%v", revertedImg.RGBAAt(cx, cy), revertedImg.RGBAAt(bgX, bgY))
			}
		})
	}
}

func TestButtonModeEchoesCurrentModeInPlace(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	d := s.buttonExample("button-plan-build")
	stage := s.buttonDetail("button-mode").Stages[0]
	tt := newGalleryTester(t, stage.Feedback, 320, 96)
	check := func(locale, want, old string) {
		t.Helper()
		if !tt.HasExactText(galleryText(locale, "descriptionsMode")) || !tt.HasExactText(want) || tt.HasExactText(old) {
			t.Fatalf("expected only the current mode %q, got %v", want, tt.Texts())
		}
	}
	tt.SetLocale("en")
	check("en", "Plan", "Build")
	d.Build.Set(true)
	tt.Frame()
	check("en", "Build", "Plan")
	tt.SetLocale("zh-Hans")
	check("zh-Hans", "Build", "Plan")
	d.Build.Set(false)
	tt.Frame()
	check("zh-Hans", "Plan", "Build")
}

func TestButtonMotionDetailsExpandsSampleInPlace(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, width := range []float32{1440, 390} {
			t.Run(fmt.Sprintf("%s/%.0f", locale, width), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.locale = locale
				s.RestoreBrowserLocation("#components/Button-09")
				tt := newGalleryTester(t, s.View, width, 900)
				tt.SetLocale(locale)

				label := galleryText(locale, "buttonSections59")
				summary := galleryText(locale, "catalog_button_motion_summary")
				btn, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if !ok || btn.Checked {
					t.Fatalf("details toggle missing or initially checked: (%v, %+v)", ok, btn)
				}
				if tt.HasText(summary) {
					t.Fatal("details sample should stay hidden while collapsed")
				}

				center := btn.Bounds.Center()
				tt.ClickAt(center)
				expanded, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if !ok || !expanded.Checked || expanded.Bounds != btn.Bounds {
					t.Fatalf("expanding details moved button or failed to toggle: before=%+v after=%+v", btn.Bounds, expanded)
				}
				if !tt.HasText(summary) {
					t.Fatalf("missing expanded details sample %q", summary)
				}

				tt.ClickAt(center)
				collapsed, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if !ok || collapsed.Checked || collapsed.Bounds != btn.Bounds || tt.HasText(summary) {
					t.Fatalf("collapsing details from original point failed: before=%+v after=%+v hasText=%v", btn.Bounds, collapsed, tt.HasText(summary))
				}
			})
		}
	}
}
