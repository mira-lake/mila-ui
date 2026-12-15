package gallery

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCatalogCardPreviewBindings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Mode = true, "catalog"
	page := ui.NewSignal(-1)
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.DynamicOn(page.Get, func(index int) {
			if index < 0 {
				return
			}
			entry := catalogEntry(index)
			ui.Column().Key(entry.ID).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return browserCatalogSurface(*t) })), style.Overflow(style.Clip), style.Padding(catalogPreviewInset), style.Align(style.Center), style.Justify(style.Center)).Children(func() { s.browserPreview(entry) })
		})
	}, 302, 184, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, e := range Catalog() {
		if catalogCardRenderers[e.ID].draw == nil {
			t.Errorf("%s (%s) is missing a directory preview", e.Code, e.ID)
			continue
		}
		if !e.LivePreview {
			continue
		}
		page.Set(e.Index)
		tt.Resize(302, catalogPreviewHeight(e))
		tt.Frame()
		im := tt.Image()
		bg := im.RGBAAt(0, 0)
		// Sample the initial card surface, before any interaction can
		// legitimately clear an editor or finish a reversible action.
		uniform := true
		for y := 0; uniform && y < im.Bounds().Dy(); y++ {
			for x := 0; x < im.Bounds().Dx(); x++ {
				if im.RGBAAt(x, y) != bg {
					uniform = false
					break
				}
			}
		}
		if uniform {
			t.Errorf("%s (%s) mounted an empty live card", e.Code, e.ID)
		}
	}

	// A new live form cannot inherit another form's card by module, page
	// index, or having a valid full-size example.
	for _, code := range []string{"Tabs-01", "Button-01", "Input-01", "DesignFoundation-01"} {
		e, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatal(code)
		}
		e.ID = "unbound-form"
		if selectCatalogPreview(e).draw != nil {
			t.Errorf("unknown %s form inherited a preview", code)
		}
	}
}

func TestCatalogCardSelectionSurvivesFilteringAndDetail(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Filter-01")
	tt := newGalleryTester(t, s.View, 1280, 880, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	click := func(role ui.AccessRole, label string) {
		t.Helper()
		node, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("%s: missing %q", s.BrowserLocation(), label)
		}
		tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
		tt.Advance(time.Second)
	}
	route := func(path string) { s.RestoreBrowserLocation(path); tt.Frame() }
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Project")
	click(ui.RoleMenuItemRadio, "Atlas · Research workspace")
	conditions := s.Filters.Previews[0].Conditions
	if len(conditions) != 3 || conditions[2].Field != "project" {
		t.Fatalf("directory filter left conditions %+v", conditions)
	}

	click(ui.RoleButton, "Open example")
	if s.BrowserLocation() != "#components/Filter-01?q=Filter-01" || len(s.Filters.Forms[0].Conditions) != 2 {
		t.Fatalf("detail at %q inherited directory conditions: %+v", s.BrowserLocation(), s.Filters.Forms[0].Conditions)
	}

	route("#components?q=Pagination-01")
	click(ui.RoleButton, "Page 5")
	if s.Paginations.Previews[0].Page.Peek() != 5 || !tt.HasText("Showing items 41–50 of 60") {
		t.Fatal("directory pager did not advance its readout")
	}
	click(ui.RoleButton, "Open example")
	if s.BrowserLocation() != "#components/Pagination-01?q=Pagination-01" || s.Paginations.Forms[0].Page.Peek() != 2 {
		t.Fatal("detail pager inherited the card's page")
	}
	click(ui.RoleButton, "Page 3")

	route("#components?q=Filter-02")
	if len(s.Filters.Previews[1].Conditions) != 2 || s.Browser.LastFrameHiddenPreviews != 0 {
		t.Fatal("switching forms leaked conditions or retained the excluded cards' trees")
	}
	route("#components?q=Filter-01")
	if !tt.HasText("Atlas · Research workspace") {
		t.Fatal("returning to the directory filter lost its selected condition")
	}
	// A fourth condition wraps below the card's initial viewport. The
	// preview scrolls independently so its actions remain reachable.
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Model / program")
	click(ui.RoleMenuItemRadio, "Nova")
	chip, ok := tt.AccessByRole(ui.RoleButton, "Remove Project: Atlas · Research workspace")
	if !ok {
		t.Fatal("missing project chip before scrolling the card")
	}
	tt.Scroll(ui.Point{X: chip.Bounds.X + 5, Y: chip.Bounds.Y + 5}, 0, 160)
	tt.Advance(time.Second)
	mustClick(t, tt, "Clear all")
	if len(s.Filters.Previews[0].Conditions) != 0 {
		t.Fatal("could not clear wrapped conditions inside the card")
	}
	route("#components?q=Pagination-01")
	if s.Paginations.Previews[0].Page.Peek() != 5 || !tt.HasText("Showing items 41–50 of 60") {
		t.Fatal("returning to the directory pager lost its page")
	}
}

func TestMessageRailCardSelectionFollowsLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=MessageNavigation-02")
	tt := newGalleryTester(t, s.View, 1280, 880, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	chapter := galleryText("en", "messageNavChapter1")
	mustClick(t, tt, chapter)
	tt.Advance(time.Second)
	if s.cardExamples.chapter != "chapter-1" || !tt.HasText(chapter) {
		t.Fatalf("directory chapter selection = %q", s.cardExamples.chapter)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	localized := galleryText("zh-Hans", "messageNavChapter1")
	if !tt.HasText(localized) || tt.HasText(chapter) {
		t.Fatal("selected chapter did not update to the current language")
	}

	s.RestoreBrowserLocation("#components?q=MessageNavigation-01")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, localized); ok {
		t.Fatal("turn-only rail includes a chapter")
	}
	turn := galleryText("zh-Hans", "messageNavPrompt2")
	mustClick(t, tt, turn)
	tt.Advance(time.Second)
	if s.cardExamples.turn != "turn-2" || !tt.HasText(turn) {
		t.Fatalf("directory turn selection = %q", s.cardExamples.turn)
	}

	s.RestoreBrowserLocation("#components?q=MessageNavigation-02")
	tt.Frame()
	if !tt.HasText(localized) {
		t.Fatal("returning to the chapter card lost its selection")
	}
}

func TestSpeechBubble04CardPreviewRendersAttachment(t *testing.T) {
	entry, ok := LookupCatalogCode("SpeechBubble-04")
	if !ok {
		t.Fatal("SpeechBubble-04 missing from catalog")
	}
	for _, tc := range []struct {
		name   string
		mode   theme.AppearanceMode
		width  int
		reduce bool
	}{
		{"dark-desktop-frame1", theme.AppearanceDark, 1280, false},
		{"light-desktop", theme.AppearanceLight, 1280, true},
		{"oled-narrow", theme.AppearanceBlack, 390, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components?q=attachment")
			tt := newGalleryTester(t, s.View, float32(tc.width), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduce}})
			tt.SetLocale("en")
			tt.Frame()
			previewRect := s.Browser.CatalogCardHandles[entry.Index].preview.Bounds()
			pdfRect, pdfOK := tt.Find("design-spec.pdf")
			sizeRect, sizeOK := tt.Find("1.8 MB")
			metaRect, metaOK := tt.Find("You · 10:42")
			if !pdfOK || pdfRect.W <= 20 || pdfRect.H <= 8 {
				t.Fatalf("SpeechBubble-04 preview did not render attachment filename: ok=%v bounds=%+v preview=%+v", pdfOK, pdfRect, previewRect)
			}
			if !sizeOK || sizeRect.W <= 10 || sizeRect.H <= 8 {
				t.Fatalf("SpeechBubble-04 preview did not render attachment size: ok=%v bounds=%+v", sizeOK, sizeRect)
			}
			if !metaOK || metaRect.W <= 10 {
				t.Fatalf("SpeechBubble-04 preview missing metadata: ok=%v bounds=%+v", metaOK, metaRect)
			}
			if !tt.HasText(messageCopy("en", "PreviewCaption")) {
				t.Fatal("SpeechBubble-04 preview missing caption")
			}
			if pdfRect.Y < previewRect.Y || pdfRect.Y+pdfRect.H > previewRect.Y+previewRect.H+1 {
				t.Fatalf("SpeechBubble-04 attachment clipped outside preview viewport: pdf=%+v preview=%+v", pdfRect, previewRect)
			}
			shot(t, tt, "speechbubble04-"+tc.name)
		})
	}
}

func TestSpeechBubbleAndMenuCardPreviewsDifferentiated(t *testing.T) {
	renderCardImageHash := func(t *testing.T, code string) (uint64, []string) {
		t.Helper()
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing catalog code %s", code)
		}
		s := New()
		defer s.Close()
		s.ComponentsOnly, s.Mode = true, "catalog"
		tt := newGalleryTester(t, func() {
			theme.AdoptAppearance(s.Appearance)
			ui.Watch(ui.Current().Locale, func(locale, _ string) { s.locale = locale })
			ui.Column().Key(entry.ID).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return browserCatalogSurface(*t) })), style.Overflow(style.Clip), style.Padding(catalogPreviewInset), style.Align(style.Center), style.Justify(style.Center)).Children(func() { s.browserPreview(entry) })
		}, 302, catalogPreviewHeight(entry), ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		im := tt.Image()
		h := fnv.New64a()
		_, _ = h.Write(im.Pix)
		return h.Sum64(), tt.Texts()
	}

	// SpeechBubble-01..03 must render distinct visual previews.
	sbHashes := map[uint64]string{}
	for _, tc := range []struct {
		code string
		want []string
	}{
		{"SpeechBubble-01", []string{bubbleCopy("en", "ShortBody"), bubbleCopy("en", "Turn")}},
		{"SpeechBubble-02", []string{bubbleCopy("en", "PreviewStart"), bubbleCopy("en", "PreviewCenter"), bubbleCopy("en", "PreviewEnd")}},
		{"SpeechBubble-03", []string{"Read more", bubbleCopy("en", "Turn")}},
	} {
		hash, texts := renderCardImageHash(t, tc.code)
		if prev, dup := sbHashes[hash]; dup {
			t.Fatalf("%s preview pixels identical to %s", tc.code, prev)
		}
		sbHashes[hash] = tc.code
		joined := strings.Join(texts, "\n")
		for _, want := range tc.want {
			if !strings.Contains(joined, want) {
				t.Fatalf("%s preview missing %q; texts=%q", tc.code, want, joined)
			}
		}
	}

	// Menu-02 preview must derive its actual group heading ("Display") and unchecked state from menuDemoGroups.
	_, menu02Texts := renderCardImageHash(t, "Menu-02")
	menu02Joined := strings.Join(menu02Texts, "\n")
	if !strings.Contains(menu02Joined, menuCopy("en", "GroupView")) || strings.Contains(menu02Joined, menuCopy("en", "GroupEdit")) {
		t.Fatalf("Menu-02 preview mismatched group heading from menuDemoGroups: %q", menu02Joined)
	}

	// Menu-04..08 must render distinct visual previews instead of identical triggers.
	menuHashes := map[uint64]string{}
	for _, tc := range []struct {
		code string
		want []string
	}{
		{"Menu-04", []string{"below-start", "above-start", "before", "after"}},
		{"Menu-05", []string{menuCopy("en", "Settings"), menuCopy("en", "Delete")}},
		{"Menu-06", []string{"24 · max 224", galleryText("en", "menuCandidate", map[string]any{"number": 1})}},
		{"Menu-07", []string{"/rename", "F2", "/export", "Alt+E"}},
		{"Menu-08", []string{menuCopy("en", "Move"), "Mila UI", "Editor", menuCopy("en", "MoreProjects")}},
	} {
		hash, texts := renderCardImageHash(t, tc.code)
		if prev, dup := menuHashes[hash]; dup {
			t.Fatalf("%s preview pixels identical to %s", tc.code, prev)
		}
		menuHashes[hash] = tc.code
		joined := strings.Join(texts, "\n")
		for _, want := range tc.want {
			if !strings.Contains(joined, want) {
				t.Fatalf("%s preview missing %q; texts=%q", tc.code, want, joined)
			}
		}
	}
}

func TestSingleItemFamiliesMergedWithoutViewAllOne(t *testing.T) {
	for _, tc := range []struct {
		name     string
		category string
		locale   string
	}{
		{"motion-en", "视觉与动效", "en"},
		{"motion-zh", "视觉与动效", "zh-Hans"},
		{"ai-en", "AI 对话与执行", "en"},
		{"actions-en", "操作与导航", "en"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.Mode = "catalog"
			s.Category = tc.category
			tt := newGalleryTester(t, s.View, 1440, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			forbidden := galleryText(tc.locale, "moduleViewAll", map[string]any{"count": 1})
			if slices.Contains(tt.Texts(), forbidden) {
				t.Fatalf("%s: rendered redundant single-item link %q", tc.name, forbidden)
			}
			if tc.category == "视觉与动效" {
				// Consecutive single-item families PageTransition-01 and PanelReveal-01 share a grid row.
				r1, ok1 := tt.Find("PageTransition-01")
				r2, ok2 := tt.Find("PanelReveal-01")
				if !ok1 || !ok2 {
					t.Fatalf("missing foundations-and-motion single-item cards: ok=%v,%v", ok1, ok2)
				}
				if math.Abs(float64(r1.Y-r2.Y)) > 2 {
					t.Fatalf("consecutive single-item families did not share a grid row: y1=%g y2=%g", r1.Y, r2.Y)
				}
				// Multi-item Design Foundations family renders its View all 4 header.
				if !tt.HasText(galleryText(tc.locale, "moduleViewAll", map[string]any{"count": 4})) {
					t.Fatal("multi-item Design Foundations family missing View all 4 header")
				}
				// Each merged card displays its family tag cleanly.
				if !tt.HasText(navigationText(tc.locale, "页面过渡")) || !tt.HasText(navigationText(tc.locale, "面板滑出揭示")) {
					t.Fatal("merged single-item cards missing family tag labels")
				}
				// Multi-item Compare family keeps its View all 3 header.
				if !tt.HasText(galleryText(tc.locale, "moduleViewAll", map[string]any{"count": 3})) {
					t.Fatal("multi-item Compare family lost its View all 3 header")
				}
				shot(t, tt, "merged-singles-"+tc.name)
			}
			if tc.category == "AI 对话与执行" {
				// Multi-item AI Composer family keeps its View all N link above single-item Send Button.
				composerEntries := browserModuleEntries(browserModuleKey("AI 对话与执行", "AI 输入框"))
				if !tt.HasText(galleryText(tc.locale, "moduleViewAll", map[string]any{"count": len(composerEntries)})) {
					t.Fatalf("multi-item AI Composer family lost its View all %d link", len(composerEntries))
				}
			}
		})
	}

	// Detail page for a single-item family omits "View all 1", while multi-item Button-01 keeps it.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TextMotion-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("View all 1") {
		t.Fatal("single-item detail toolbar rendered redundant View all 1 button")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	siblings, _ := siblingModuleEntries(catalogEntry(s.Page))
	if !tt.HasText(fmt.Sprintf("View all %d", len(siblings))) {
		t.Fatalf("multi-item detail toolbar missing View all %d button", len(siblings))
	}
}

func TestTargetComponentsHaveNoChineseLeakInEnglish(t *testing.T) {
	hasCJK := func(s string) bool {
		for _, r := range s {
			if unicode.Is(unicode.Han, r) {
				return true
			}
		}
		return false
	}
	tocArticlePlain := func() string {
		// Strip markdown link destinations and emphasis markers so rendered article lines match verbatim.
		raw := strings.ReplaceAll(contentsArticle, "**", "")
		var b strings.Builder
		for i := 0; i < len(raw); {
			if raw[i] == '[' {
				if closeBracket := strings.IndexByte(raw[i+1:], ']'); closeBracket >= 0 {
					after := i + 1 + closeBracket + 1
					if after < len(raw) && raw[after] == '(' {
						if closeParen := strings.IndexByte(raw[after+1:], ')'); closeParen >= 0 {
							b.WriteString(raw[i+1 : i+1+closeBracket])
							i = after + 1 + closeParen + 1
							continue
						}
					}
				}
			}
			b.WriteByte(raw[i])
			i++
		}
		return b.String()
	}()
	allowedSample := func(code, text string) bool {
		// Language switcher option and multilingual sample source snippets inside code editors.
		if text == "简体中文" || text == "你好，世界" {
			return true
		}
		if code == "TableOfContents-01" && strings.Contains(tocArticlePlain, text) {
			return true
		}
		return strings.Contains(text, "中文与 English") || strings.Contains(text, "独立文档") || strings.Contains(text, "原始文本")
	}

	codes := []string{
		"Menu-01", "Menu-02", "Menu-03", "Menu-04", "Menu-05", "Menu-06", "Menu-07", "Menu-08",
		"Menu-09", "Menu-10", "Menu-11", "MenuBar-01", "MenuBar-02", "MenuBar-03", "MenuBar-04",
		"ActionMenu-02",
		"Working-01", "Working-02", "Working-03", "Working-06", "Working-07", "Working-09", "Working-10", "Working-11",
		"Segmented-01", "Segmented-02", "Segmented-07",
		"FileTree-01", "FileTree-05", "FileTree-09",
		"TableOfContents-01",
		"CodeEditor-01", "CodeEditor-05", "CodeEditor-10", "CodeEditor-12",
		"CodeBlock-01",
		"CommandPalette-01",
		"ShellLayout-01", "ShellLayout-02", "ShellLayout-03",
	}
	for _, code := range codes {
		t.Run(code, func(t *testing.T) {
			if _, ok := LookupCatalogCode(code); !ok {
				t.Fatalf("catalog code %s not found", code)
			}
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			if code == "TableOfContents-01" && !tt.HasText(galleryText("en", "tocTitle")) {
				t.Fatalf("TableOfContents-01 missing English title %q", galleryText("en", "tocTitle"))
			}
			for _, txt := range tt.Texts() {
				if hasCJK(txt) && !allowedSample(code, txt) {
					t.Errorf("%s leaked Chinese text in English mode: %q", code, txt)
				}
			}
		})
	}
}

func TestCatalogCodeStyleFollowsWindowWithoutReplacingReader(t *testing.T) {
	for _, index := range []int{0, 9} {
		entry := codeBlockCatalogEntry(index)
		t.Run(entry.ID, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Mode = true, "catalog"
			mounts := 0
			tt := newGalleryTester(t, func() {
				mounts++
				s.bindWindow()
				s.browserPreview(entry)
			}, 680, 480, ui.TesterOptions{ReduceMotion: true})
			d := s.CodeBlocks.Previews[index]
			reader := d.reader(index)
			initial := d.Style.Peek()
			before := slices.Clone(tt.Image().Pix)
			s.setCodeStyle(codeblock.CodeStyleDracula)
			tt.Frame()
			changed := !slices.Equal(before, tt.Image().Pix)
			if changed != (index == 0) || index == 0 && d.Style.Peek() != string(codeblock.CodeStyleDracula) || index == 9 && d.Style.Peek() != initial {
				t.Fatalf("unexpected style change: initial=%q current=%q pixels changed=%v", initial, d.Style.Peek(), changed)
			}
			s.setCodeStyle(codeblock.CodeStyleAuto)
			tt.Frame()
			if d.Style.Peek() != initial || d.reader(index) != reader || mounts != 1 || !slices.Equal(before, tt.Image().Pix) {
				t.Fatalf("reset replaced the native reader or lost its palette: mounts=%d style=%q", mounts, d.Style.Peek())
			}
		})
	}
}
