package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagGalleryFormsBilingualBoundsAndInteractions(t *testing.T) {
	codes := []string{"Tag-01", "Tag-02", "Tag-03", "Tag-04", "Tag-05", "Tag-06", "Tag-07"}
	englishTitles := []string{
		"Basic and Link Tag",
		"Closable Tag",
		"Status and Animated Tag",
		"Icon and Colored Tag",
		"Checkable Tag",
		"Dynamic Editable Tags",
		"Animated Transfer Tags",
	}

	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		wantIndex := 187 + i
		if i == 6 {
			wantIndex = 791
		}
		if !ok || entry.ID != tagIDs[i] || entry.Index != wantIndex {
			t.Fatalf("unexpected registration for %s: %+v (ok=%v)", code, entry, ok)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, float32(width), 844)
				if !tt.HasText(code) {
					t.Fatalf("%s missing code at width=%d dark=%v", code, width, dark)
				}
				tt.SetLocale("en")
				if !tt.HasText(englishTitles[i]) || !tt.HasText("Interactive example") {
					t.Fatalf("%s missing English copy at width=%d dark=%v", code, width, dark)
				}
				if tt.HasText("交互示例") {
					t.Fatalf("%s leaked Chinese heading in English locale", code)
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestTagCustomColorsShowTopicsAndColorHints(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tag-04")
	tt := newGalleryTester(t, s.View, 1280, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Solid fill")
	for _, item := range []struct{ topic, hex string }{
		{"Design", "#7c3aed"}, {"Docs", "#0891b2"}, {"Feedback", "#db2777"}, {"Testing", "#ca8a04"},
	} {
		bounds, ok := tt.Find(item.topic)
		if !ok {
			t.Fatalf("missing topic %q", item.topic)
		}
		tt.MoveTo(bounds.Center())
		tt.Advance(time.Second)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, item.hex); !ok {
			t.Fatalf("missing %s hint on %s", item.hex, item.topic)
		}
	}
}

func TestTagClosablePreventDefaultCheckableAndDynamicEditing(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true

	// Tag-02: Prevent Default keeps tag while Tag 2 closes and restores.
	s.RestoreBrowserLocation("#components/Tag-02")
	tt := newGalleryTester(t, s.View, 1280, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Remove Prevent Default")
	if s.Tags.Forms[1].Intercepted.Peek() != 1 || !tt.HasText("Prevent Default") {
		t.Fatalf("Prevent Default failed: intercepted=%d", s.Tags.Forms[1].Intercepted.Peek())
	}
	mustClick(t, tt, "Remove Tag 2")
	if s.Tags.Forms[1].ShowTag2.Peek() {
		t.Fatal("Tag 2 did not close")
	}
	mustClick(t, tt, "Restore closed tags")
	if !s.Tags.Forms[1].ShowTag2.Peek() || !s.Tags.Forms[1].ShowTag3.Peek() {
		t.Fatal("Restore closed tags did not restore Tag 2/3")
	}

	// Tag-05: CheckableTag toggles filter state.
	s.RestoreBrowserLocation("#components/Tag-05")
	tt.Frame()
	if s.Tags.Forms[4].Checked[1].Peek() {
		t.Fatal("expected Design Tokens initially unchecked")
	}
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Design Tokens")
	if !ok {
		t.Fatal("missing Design Tokens CheckableTag")
	}
	tt.ClickAt(info.Bounds.Center())
	if !s.Tags.Forms[4].Checked[1].Peek() {
		t.Fatal("clicking Design Tokens CheckableTag did not toggle state")
	}

	// Tag-06: + New Tag inline input commits on Enter, deduplicates, and preserves draft across navigation.
	s.RestoreBrowserLocation("#components/Tag-06")
	tt.Frame()
	mustClick(t, tt, "New Tag")
	if !s.Tags.Forms[5].Editing.Peek() || !tt.Focused("New tag name") {
		t.Fatal("clicking New Tag did not open and focus inline input")
	}
	tt.Type("GraphQL")
	tt.Key(0, ui.KeyEnter)
	if s.Tags.Forms[5].Editing.Peek() || !tt.HasText("GraphQL") {
		t.Fatal("Enter did not commit new GraphQL tag")
	}

	// Duplicate submission leaves count unchanged and surfaces notice.
	countBefore := len(*s.Tags.Forms[5].Items.Peek())
	mustClick(t, tt, "New Tag")
	tt.Type("graphql")
	tt.Key(0, ui.KeyEnter)
	if len(*s.Tags.Forms[5].Items.Peek()) != countBefore || !tt.HasText(`Tag "GraphQL" already exists.`) {
		t.Fatal("duplicate tag was not rejected with notice")
	}
	if !tt.Focused("New tag name") || s.Tags.Forms[5].Draft.Peek() != "graphql" {
		t.Fatal("duplicate submission lost the draft or focus")
	}

	// Navigating away and back preserves in-progress draft and Escape cancels cleanly.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("InProgressDraft")
	if tt.HasText(`Tag "GraphQL" already exists.`) {
		t.Fatal("duplicate notice remained after editing the draft")
	}
	s.browserNavigate(-1, "~")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Tag-06")
	tt.Frame()
	if s.Tags.Forms[5].Draft.Peek() != "InProgressDraft" || !s.Tags.Forms[5].Editing.Peek() {
		t.Fatalf("draft lost across catalog navigation: draft=%q editing=%v", s.Tags.Forms[5].Draft.Peek(), s.Tags.Forms[5].Editing.Peek())
	}
	mustClick(t, tt, "New tag name")
	tt.Key(0, ui.KeyEscape)
	if s.Tags.Forms[5].Editing.Peek() || s.Tags.Forms[5].Draft.Peek() != "" {
		t.Fatal("Escape did not cancel inline tag editing")
	}
}

func TestTagCompiledExamplesStayStaticUnderInteractiveMutations(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range 7 {
		codeName := fmt.Sprintf("Tag-%02d", i+1)
		want := compiledExample(codeName)
		d := &s.Tags.ensure().Forms[i]
		d.Intercepted.Set(d.Intercepted.Peek() + 3)
		d.ShowTag2.Set(false)
		d.Checked[1].Set(!d.Checked[1].Peek())
		d.Draft.Set(fmt.Sprintf("draft-%d", i))
		d.TransferSelected.Set(append(d.TransferSelected.Peek(), "browser"))
		d.Disabled.Set(true)
		d.Spin.Set(false)
		for _, locale := range []string{"en", "zh-Hans"} {
			s.locale = locale
			detail := s.tagSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s) expected static compiled example, dynamic=%v", codeName, locale, detail.BuildCode != nil)
			}
		}
	}
}

func TestTagEditableNarrowCloseAndLocalizedDuplicate(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tag-06")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("design tokens")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText(`Tag "Design Tokens" already exists.`) {
		t.Fatal("missing English duplicate notice")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("标签“Design Tokens”已存在，未重复添加。") {
		t.Error("duplicate notice did not follow the active locale")
	}
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "New Tag")
	tt.Type(strings.Repeat("Long classification ", 8))
	tt.Key(0, ui.KeyEnter)
	label := strings.TrimSpace(strings.Repeat("Long classification ", 8))
	closeName := "Remove " + label
	info, ok := tt.AccessByRole(ui.RoleButton, closeName)
	if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 390 {
		t.Fatalf("new tag close does not fit narrow gallery: %+v (found=%v)", info.Bounds, ok)
	}
	mustClick(t, tt, closeName)
	if !tt.HasText("MyGo") || tt.HasText(label) {
		t.Fatal("closing the new tag did not remove just the intended entry")
	}
}

func TestTagEditableDuplicateRetryAndCancel(t *testing.T) {
	d := newTagDemo(5)
	tt := newGalleryTester(t, func() { renderTag(5, &d, false) }, 560, 300)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("Keyboard")
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, "New Tag")
	tt.Type("  myGO")
	mustClick(t, tt, "Add")
	if !tt.Focused("New tag name") || d.Draft.Peek() != "  myGO" || !tt.HasExactText(`Tag "MyGo" already exists.`) || len(*d.Items.Peek()) != 4 {
		t.Fatalf("duplicate via Add: draft=%q items=%v texts=%v", d.Draft.Peek(), *d.Items.Peek(), tt.Texts())
	}
	tt.Type(" UI ")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasExactText("myGO UI") || !tt.HasExactText("New Tag") || d.Draft.Peek() != "" || d.DuplicateLabel.Peek() != "" {
		t.Fatalf("retry failed: %v", tt.Texts())
	}
	mustClick(t, tt, "New Tag")
	tt.Type("design tokens")
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("New tag name") || d.Draft.Peek() != "design tokens" || d.DuplicateLabel.Peek() != "Design Tokens" {
		t.Fatal("duplicate via Enter lost the editor or feedback")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "New Tag")
	if !tt.Focused("New tag name") || d.Draft.Peek() != "" || d.DuplicateLabel.Peek() != "" {
		t.Fatal("Escape did not clear the duplicate draft and notice")
	}
	tt.Type("Shortcut")
	mustClick(t, tt, "Add")
	mustClick(t, tt, "Remove Keyboard")
	if d.Editing.Peek() || d.Draft.Peek() != "" || !tt.HasExactText("Shortcut") || len(*d.Items.Peek()) != 5 {
		t.Fatalf("add and removal after cancellation: %v", *d.Items.Peek())
	}
}

func TestTagEditableAnnouncesEachDuplicate(t *testing.T) {
	d := newTagDemo(5)
	tt := newGalleryTester(t, func() { renderTag(5, &d, false) }, 560, 300)
	tt.UseScreenReader()
	check := func(want ...string) {
		t.Helper()
		tt.Frame()
		if got := tt.Announcements(); !slices.Equal(got, want) {
			t.Errorf("announcements = %q, want %q", got, want)
		}
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		open := tagCopy(locale, "NewTagButton")
		add := tagCopy(locale, "AddConfirm")
		want := tagCopy(locale, "DuplicateNotice", map[string]any{"label": "Design Tokens"})
		mustClick(t, tt, open)
		tt.Type("design tokens")
		check()
		for range 2 {
			tt.Key(0, ui.KeyEnter)
			check(want)
		}
		tt.Key(0, ui.KeyEscape)
		check()
		mustClick(t, tt, open)
		tt.Type("design tokens")
		check()
		for range 2 {
			mustClick(t, tt, add)
			check(want)
		}
		tt.Type(" " + locale)
		check()
		mustClick(t, tt, add)
		check()
	}
}

func TestTagEditableEscapeFromConfirm(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tag-06")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("Pending tag")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Add") {
		t.Fatal("Tab did not focus the inline Add button")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("New Tag") || tt.HasText("Pending tag") || s.Tags.Forms[5].Editing.Peek() || s.Tags.Forms[5].Draft.Peek() != "" {
		t.Fatal("Escape on Add did not cancel the inline edit")
	}
}

func TestTagTransferKeepsSummaryAndSettingsBelowWrappedRows(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Tag-07")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(locale)
			tt.Advance(time.Second)
			bounds := func(role ui.AccessRole, name string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q (%v)", name, role)
				}
				return info.Bounds
			}
			summary := bounds(ui.RoleStatus, "")
			restoreName := tagCopy(locale, "TransferReset")
			restore := bounds(ui.RoleButton, restoreName)
			label := tagCopy(locale, "TransferLongWrap")
			sql := tagCopy(locale, "TransferSQL")
			add, remove := "Add ", "Remove "
			if locale == "zh-Hans" {
				add, remove = "添加 ", "移除 "
			}
			check := func(action string) {
				t.Helper()
				prefix := add
				if slices.Contains(s.Tags.Forms[6].TransferSelected.Peek(), "wrap-check") {
					prefix = remove
				}
				long := bounds(ui.RoleButton, prefix+label)
				if got := bounds(ui.RoleStatus, ""); got.Y != summary.Y || got.Y < long.Y+long.H {
					t.Fatalf("%s: summary %v -> %v, last tag %v", action, summary, got, long)
				}
				if got := bounds(ui.RoleButton, restoreName); got != restore {
					t.Fatalf("%s moved settings: %v -> %v", action, restore, got)
				}
			}
			for _, action := range []string{
				add + sql, remove + sql, add + sql, add + label, remove + label, tagCopy(locale, "TransferClear"), restoreName,
			} {
				mustClick(t, tt, action)
				check(action)
				tt.Advance(theme.DurationPress)
				check(action)
				tt.Advance(time.Second)
				check(action)
			}
			if !slices.Equal(s.Tags.Forms[6].TransferSelected.Peek(), defaultTransferSelection()) {
				t.Fatal("restore did not return the preset")
			}
		})
	}
}

func TestTagTransferResetsHeightOnLocaleAndWidthChanges(t *testing.T) {
	d := newTagDemo(6)
	width := ui.NewSignal[float32](576)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(width.Get)).Children(func() { renderTag(6, &d, false) })
	}, 1000, 720)
	summaryY := func() float32 {
		t.Helper()
		status, ok := tt.AccessByRole(ui.RoleStatus, "")
		if !ok {
			t.Fatal("missing transfer summary")
		}
		return status.Bounds.Y
	}
	tt.SetLocale("en")
	tt.Advance(time.Second)
	wide := summaryY()
	width.Set(532)
	tt.Advance(time.Second)
	narrow := summaryY()
	mustClick(t, tt, "Add SQL Query")
	tt.Advance(time.Second)
	wrapped := summaryY()
	if wrapped <= narrow {
		t.Fatalf("transfer did not add a line: %v to %v", narrow, wrapped)
	}
	mustClick(t, tt, "Remove SQL Query")
	tt.Frame()
	if y := summaryY(); y < wrapped {
		t.Fatalf("summary moved through a departing line: %v to %v", wrapped, y)
	}
	tt.Advance(time.Second)
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	if y := summaryY(); y != narrow {
		t.Errorf("new locale retained a previous line: %v, want %v", y, narrow)
	}
	tt.SetLocale("en")
	tt.Advance(time.Second)
	mustClick(t, tt, "Add SQL Query")
	tt.Advance(time.Second)
	mustClick(t, tt, "Remove SQL Query")
	tt.Advance(time.Second)
	width.Set(576)
	tt.Frame()
	mustClick(t, tt, "Add SQL Query")
	tt.Advance(time.Second)
	if y := summaryY(); y != wide {
		t.Errorf("transfer after widening retained a previous line: %v, want %v", y, wide)
	}
}

func TestTagRetainedNeutralSelectionAndWrappedFocus(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			d := newTagDemo(6)
			d.Reduced.Set(true)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(app)
				renderTag(6, &d, false)
			}, 220, 800)
			tt.SetLocale("en")
			tt.Frame()
			search, ok := tt.AccessByRole(ui.RoleButton, "Remove Code Search")
			if !ok {
				t.Fatal("missing selected tag")
			}
			terminal, ok := tt.AccessByRole(ui.RoleButton, "Remove Terminal")
			if !ok || terminal.Bounds.Y <= search.Bounds.Y {
				t.Fatal("selected tags did not wrap")
			}
			tok := theme.Resolve(mode, false)
			img := tt.Image()
			for offset, want := range map[int]style.Color{-5: tok.RestingSurface(tok.Surface.Inset), 12: tok.RestingSurface(tok.Surface.Raised)} {
				got := img.RGBAAt(int(search.Bounds.X)+4, int(search.Bounds.Y)+offset)
				if got.R != want.R || got.G != want.G || got.B != want.B {
					t.Fatalf("selected surface at offset %d = %v, want %v", offset, got, want)
				}
			}
			if err := tt.Focus("Remove Code Search"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyDelete)
			tt.Frame()
			if !tt.Focused("Remove Terminal") || !slices.Equal(d.TransferSelected.Peek(), []string{"terminal", "git-ops"}) {
				t.Fatal("deleting a wrapped tag lost the next target")
			}
			if !tt.HasExactText("Enabled capabilities: Terminal, Git Worktree") || tt.Timers() != 0 {
				t.Fatalf("summary or motion did not settle: %v, timers=%d", tt.Texts(), tt.Timers())
			}
			d.BrandTone.Set(true)
			tt.Frame()
			if !tt.Focused("Remove Terminal") {
				t.Fatal("changing tone lost focus")
			}
		})
	}
}

func TestTagRetainedEditorAndStableRemoval(t *testing.T) {
	d := newTagDemo(5)
	tt := newGalleryTester(t, func() { renderTag(5, &d, false) }, 350, 520)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("Draft")
	tt.Compose("稿", 1)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if !d.Editing.Peek() || len(*d.Items.Peek()) != 3 || d.Draft.Peek() != "Draft" {
		t.Fatal("composition submitted a tag")
	}
	tt.Compose("", 0)
	d.Borderless.Set(true)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.Focused(tagCopy("zh-Hans", "NewTagInputLabel")) {
		t.Fatal("editor lost focus when the presentation changed")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Draft.Peek() != "" {
		t.Fatal("native editor undo lost")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	tt.SetLocale("en")
	mustClick(t, tt, "Remove Design Tokens")
	mustClick(t, tt, "Remove Draft")
	if !tt.HasExactText("MyGo") || !tt.HasExactText("WCAG AA") || len(*d.Items.Peek()) != 2 {
		t.Fatal("removing a tag after a preceding deletion targeted the wrong entry")
	}
}

func TestTagRetainedSpinStopsAndResumes(t *testing.T) {
	d := newTagDemo(2)
	hidden := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Hidden(hidden).Children(func() { renderTag(2, &d, true) })
	}, 480, 160)
	tt.Frame()
	if tt.Timers() == 0 {
		t.Fatal("visible processing tag did not start")
	}
	hidden.Set(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("hidden preview kept the spin timer")
	}
	before := tt.Stats().Painted
	tt.Advance(time.Second)
	if tt.Stats().Painted != before {
		t.Fatal("hidden preview continued to repaint")
	}
	hidden.Set(false)
	tt.Frame()
	if tt.Timers() == 0 {
		t.Fatal("showing the preview did not resume spin")
	}
	d.Reduced.Set(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("reduced motion kept the spin timer")
	}
}

func TestTagClosableRestoreDoesNotCatchRepeatedCloseClick(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.locale = locale
			d := &s.Tags.Forms[1]
			entry, ok := LookupCatalogCode("Tag-02")
			if !ok {
				t.Fatal("missing Tag-02")
			}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 1280, 844)
			tt.SetLocale(locale)

			removePrefix := "Remove "
			if locale == "zh-Hans" {
				removePrefix = "移除"
			}
			restoreLabel := tagCopy(locale, "Restore")
			tag2Close, ok := tt.AccessByRole(ui.RoleButton, removePrefix+tagCopy(locale, "Closable2"))
			if !ok {
				t.Fatalf("missing Tag 2 close button in %s", locale)
			}
			restoreInit, hasRestoreInit := tt.AccessByRole(ui.RoleButton, restoreLabel)

			origin := tag2Close.Bounds.Center()
			tt.ClickAt(origin)
			if d.ShowTag2.Peek() {
				t.Fatal("clicking Tag 2 close did not close Tag 2")
			}

			// A second click at the exact Tag 2 close coordinate must neither restore Tag 2 nor close Tag 3.
			tt.ClickAt(origin)
			if d.ShowTag2.Peek() || !d.ShowTag3.Peek() {
				t.Fatalf("repeat click at Tag 2 close coordinate changed tags: tag2=%v tag3=%v", d.ShowTag2.Peek(), d.ShowTag3.Peek())
			}

			if !hasRestoreInit || !restoreInit.Disabled {
				t.Fatalf("restore button should stay mounted and disabled initially: present=%v disabled=%v", hasRestoreInit, restoreInit.Disabled)
			}
			if restoreInit.Bounds.Y <= tag2Close.Bounds.Y+tag2Close.Bounds.H {
				t.Fatalf("restore button %+v should sit strictly below tag row %+v", restoreInit.Bounds, tag2Close.Bounds)
			}
			restoreAfter, ok := tt.AccessByRole(ui.RoleButton, restoreLabel)
			if !ok || restoreAfter.Disabled {
				t.Fatalf("restore button should be enabled after closing Tag 2: ok=%v disabled=%v", ok, restoreAfter.Disabled)
			}
			if math.Abs(float64(restoreAfter.Bounds.X-restoreInit.Bounds.X)) > 0.5 || math.Abs(float64(restoreAfter.Bounds.Y-restoreInit.Bounds.Y)) > 0.5 {
				t.Fatalf("restore button shifted after closing Tag 2: before=%+v after=%+v", restoreInit.Bounds, restoreAfter.Bounds)
			}

			// Prevent Default still intercepts close and explicit Restore restores both closable tags.
			mustClick(t, tt, removePrefix+tagCopy(locale, "PreventDefault"))
			if d.Intercepted.Peek() != 1 || !tt.HasText(tagCopy(locale, "PreventDefault")) {
				t.Fatalf("Prevent Default close did not intercept: count=%d", d.Intercepted.Peek())
			}
			mustClick(t, tt, removePrefix+tagCopy(locale, "Closable3"))
			if d.ShowTag3.Peek() {
				t.Fatal("Tag 3 did not close")
			}
			mustClick(t, tt, restoreLabel)
			if !d.ShowTag2.Peek() || !d.ShowTag3.Peek() {
				t.Fatalf("Restore did not restore both tags: tag2=%v tag3=%v", d.ShowTag2.Peek(), d.ShowTag3.Peek())
			}
			if r, ok := tt.AccessByRole(ui.RoleButton, restoreLabel); !ok || !r.Disabled {
				t.Fatalf("restore button should disable again once all tags are open: ok=%v disabled=%v", ok, r.Disabled)
			}
		})
	}
}

func TestTagClosableWrappedRestore(t *testing.T) {
	for _, preview := range []bool{false, true} {
		t.Run(fmt.Sprintf("preview=%t", preview), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Tag-02")
			view, width, d := s.View, float32(400), &s.Tags.Forms[1]
			if preview {
				width, d = 320, &s.Tags.Previews[1]
				view = func() { ui.Current().SetTheme(theme.Theme(false)); previewTag(s, 1) }
			}
			tt := newGalleryTester(t, view, width, 900)
			tt.SetLocale("en")
			btn := func(label string) ui.AccessInfo {
				t.Helper()
				b, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return b
			}
			close3 := btn("Remove Tag 3").Bounds.Center()
			if close3.Y <= btn("Remove Tag 2").Bounds.Center().Y {
				t.Fatal("expected the last tag to wrap")
			}
			const label = "Restore closed tags"
			before := btn(label).Bounds
			tt.ClickAt(close3)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Tag 3"); ok || d.ShowTag3.Peek() {
				t.Fatal("closed tag still available")
			}
			if restore := btn(label); restore.Disabled || restore.Bounds != before {
				t.Fatalf("restore moved or stayed disabled: %v -> %v", before, restore.Bounds)
			}
			tt.ClickAt(close3)
			if d.ShowTag3.Peek() || !d.ShowTag2.Peek() {
				t.Fatal("repeated click changed the tags")
			}
			tt.ClickAt(before.Center())
			if !d.ShowTag3.Peek() || !btn(label).Disabled {
				t.Fatal("restore did not reset the tags")
			}
			btn("Remove Tag 3")
		})
	}
}
