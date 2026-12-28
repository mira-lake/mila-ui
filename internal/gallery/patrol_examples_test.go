package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMenuAndSelectEnglishDisableCopy(t *testing.T) {
	for _, code := range []string{"Menu-01", "ContextMenu-01", "MenuBar-01", "Select-01"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Disable input"); ok {
				t.Fatalf("%s still renders mistranslated checkbox label %q", code, "Disable input")
			}
			if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Disable this example"); !ok {
				t.Fatalf("%s missing checkbox label %q", code, "Disable this example")
			}
		})
	}
}

func TestDesignFoundationControlAlignmentLocalizesSegments(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-03")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	for _, forbidden := range []string{"Light", "Dark", "Std"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, forbidden); ok {
			t.Fatalf("DesignFoundation-03 Chinese view still has hardcoded English segment %q", forbidden)
		}
	}
	for _, want := range []string{"浅色", "深色", "标准", "OLED"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, want); !ok {
			t.Fatalf("DesignFoundation-03 Chinese view missing localized segment %q", want)
		}
	}

	tt.SetLocale("en")
	tt.Frame()
	for _, want := range []string{"Light", "Dark", "Std", "OLED"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, want); !ok {
			t.Fatalf("DesignFoundation-03 English view missing segment %q", want)
		}
	}
}

func TestTable04CollapseAllButtonUsesNaturalWidth(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-04")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, tableCopy("zh-Hans", "DetailsClose"))
	if !ok {
		t.Fatal("missing Table-04 collapse-all button")
	}
	if btn.Bounds.W > 240 {
		t.Fatalf("Table-04 collapse-all button stretched too wide: bounds=%+v", btn.Bounds)
	}
}

func TestBadge06SidebarLocalizesInboxInChinese(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Badge-06")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	foundZh := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem && strings.Contains(a.Name, "Inbox") {
			t.Fatalf("Badge-06 Chinese sidebar still contains hardcoded English tree item %q", a.Name)
		}
		if a.Role == ui.RoleTreeItem && strings.Contains(a.Name, "收件箱") {
			foundZh = true
		}
	}
	if !foundZh {
		t.Fatal("Badge-06 Chinese sidebar missing localized 收件箱 item")
	}

	tt.SetLocale("en")
	tt.Frame()
	foundEn := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem && strings.Contains(a.Name, "Inbox") {
			foundEn = true
			break
		}
	}
	if !foundEn {
		t.Fatal("Badge-06 English sidebar missing Inbox item")
	}
}

func TestLocalizedReadingAndSendButtonContent(t *testing.T) {
	t.Run("TableOfContents-01", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/TableOfContents-01")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleButton, "消费者服务条款"); ok {
			t.Fatal("TableOfContents-01 English mode still renders Chinese TOC item")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Consumer Terms"); !ok {
			t.Fatal("TableOfContents-01 English mode missing localized English TOC heading")
		}

		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "消费者服务条款"); !ok {
			t.Fatal("TableOfContents-01 switching back to Chinese did not restore Chinese TOC heading")
		}
	})

	t.Run("MarkdownReader-01..12_and_MarkdownReader-15..18", func(t *testing.T) {
		cases := []struct {
			code        string
			forbiddenZh string
		}{
			{"MarkdownReader-01", "阅读有自己的节奏"},
			{"MarkdownReader-02", "行内表达"},
			{"MarkdownReader-03", "从计划到完成"},
			{"MarkdownReader-04", "一段引用需要留出空间"},
			{"MarkdownReader-05", "一张工作表"},
			{"MarkdownReader-06", "文档导航"},
			{"MarkdownReader-07", "声明语言的代码"},
			{"MarkdownReader-08", "长行阅读"},
			{"MarkdownReader-09", "声明语言的代码"},
			{"MarkdownReader-10", "原始文稿"},
			{"MarkdownReader-11", "图片与透明回退"},
			{"MarkdownReader-12", "一份长文档"},
			{"MarkdownReader-15", "一份正在形成的回复"},
			{"MarkdownReader-16", "尚未写完"},
			{"MarkdownReader-17", "先选中这段中文"},
			{"MarkdownReader-18", "如何把组件拼成一个 Workspace"},
		}
		for _, tc := range cases {
			t.Run(tc.code, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + tc.code)
				tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				if tt.HasText(tc.forbiddenZh) {
					t.Fatalf("%s in English mode still renders Chinese body text %q", tc.code, tc.forbiddenZh)
				}
			})
		}
	})

	t.Run("SendButton-01_default_draft_follows_locale_without_clobbering_edits", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/SendButton-01")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		d := &s.SendButtons.Form
		if got, want := d.Draft.Peek(), sendButtonCopy("en", "Draft"); got != want {
			t.Fatalf("SendButton-01 unedited draft in en = %q, want %q", got, want)
		}
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if got, want := d.Draft.Peek(), sendButtonCopy("zh-Hans", "Draft"); got != want {
			t.Fatalf("SendButton-01 unedited draft after switching to zh-Hans = %q, want %q", got, want)
		}

		// User edits must be preserved across subsequent locale switches.
		d.Draft.Set("Custom release note")
		tt.SetLocale("en")
		tt.Frame()
		if got := d.Draft.Peek(); got != "Custom release note" {
			t.Fatalf("SendButton-01 clobbered user-edited draft: %q", got)
		}
	})
}

func TestCodeAndMarkdownSettingsSelectsHaveVisibleLabels(t *testing.T) {
	cases := []struct {
		code   string
		labels func(locale string) []string
	}{
		{
			code: "CodeBlock-10",
			labels: func(loc string) []string {
				return []string{codeBlockCopy(loc, "Language"), codeBlockCopy(loc, "Theme"), codeBlockCopy(loc, "ColorMode")}
			},
		},
		{
			code: "CodeBlock-11",
			labels: func(loc string) []string {
				return []string{codeBlockCopy(loc, "Language"), codeBlockCopy(loc, "ColorMode")}
			},
		},
		{
			code: "MarkdownReader-13",
			labels: func(loc string) []string {
				return []string{markdownCopy(loc, "CodeTheme"), markdownCopy(loc, "CodeAppearance"), markdownCopy(loc, "BodySize")}
			},
		},
		{
			code: "MarkdownReader-14",
			labels: func(loc string) []string {
				return []string{markdownCopy(loc, "FocusMode")}
			},
		},
		{
			code: "MarkdownReader-15",
			labels: func(loc string) []string {
				return []string{markdownCopy(loc, "Reveal")}
			},
		},
		{
			code: "MarkdownReader-16",
			labels: func(loc string) []string {
				return []string{markdownCopy(loc, "PartialInput")}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			for _, locale := range []string{"zh-Hans", "en"} {
				tt.SetLocale(locale)
				tt.Frame()
				for _, want := range tc.labels(locale) {
					lbl, ok := tt.Find(want)
					if !ok || lbl.H <= 0 {
						t.Fatalf("%s (%s) missing visible field label text %q", tc.code, locale, want)
					}
					var ctrl ui.Rect
					if sel, found := tt.AccessByRole(ui.RolePopUpButton, want); found {
						ctrl = sel.Bounds
					} else if radio, found := tt.AccessByRole(ui.RoleRadio, "14"); found {
						ctrl = radio.Bounds
					} else {
						t.Fatalf("%s (%s) missing control for field %q", tc.code, locale, want)
					}
					if lbl.Y+lbl.H > ctrl.Y+1 {
						t.Fatalf("%s (%s) field %q has no visible label above control: label=%+v control=%+v", tc.code, locale, want, lbl, ctrl)
					}
				}
			}
		})
	}
}

func TestMarkdownReader05HeaderActionOrderMatchesPeers(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-05")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	wrapBtn, ok := tt.AccessByRole(ui.RoleButton, "代码自动换行")
	if !ok {
		t.Fatal("MarkdownReader-05 missing wrap toggle button")
	}
	copyBtn, ok := tt.AccessByRole(ui.RoleButton, "复制原始Markdown")
	if !ok {
		t.Fatal("MarkdownReader-05 missing copy source button")
	}
	if wrapBtn.Bounds.X >= copyBtn.Bounds.X {
		t.Fatalf("MarkdownReader-05 header icon order reversed: wrap=%+v copy=%+v", wrapBtn.Bounds, copyBtn.Bounds)
	}
}

func TestQuotaPoolSubmergedTermConsistentInChinese(t *testing.T) {
	for _, code := range []string{"QuotaPool-02", "QuotaPool-03", "QuotaPool-04"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			if tt.HasText("淹没徽标") {
				t.Fatalf("%s still displays inconsistent Chinese term 淹没徽标", code)
			}
			if !tt.HasText("浸润徽标") {
				t.Fatalf("%s missing unified Chinese term 浸润徽标", code)
			}
		})
	}
}

func TestFeedbackSectionsProvideInitialGuidance(t *testing.T) {
	for _, code := range []string{"FileTree-04", "FileTree-07", "FileTree-08", "CodeBlock-05", "ActionMenu-03", "ContextMeter-01"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			for _, locale := range []string{"zh-Hans", "en"} {
				tt.SetLocale(locale)
				tt.Frame()
				heading, ok := tt.Find(galleryText(locale, "documentExample02"))
				if !ok {
					t.Fatalf("%s (%s) missing feedback section heading", code, locale)
				}
				footer, hasFooter := tt.Find(galleryText(locale, "documentAgentGuideTitle"))
				maxY := heading.Y + 80
				if hasFooter && footer.Y > heading.Y {
					maxY = footer.Y - 1
				}
				hasContent := false
				for _, a := range tt.AccessAll() {
					if (a.Role == ui.RoleStatus || a.Role == ui.RoleText) &&
						a.Bounds.Y >= heading.Y+heading.H-1 && a.Bounds.Y < maxY &&
						strings.TrimSpace(a.Name) != "" && a.Name != galleryText(locale, "documentExample02") {
						hasContent = true
						break
					}
				}
				if !hasContent {
					t.Fatalf("%s (%s) rendered empty feedback placeholder below %+v (maxY=%.1f)", code, locale, heading, maxY)
				}
			}
		})
	}
}
