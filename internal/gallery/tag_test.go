package gallery

import (
	"fmt"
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

	// Navigating away and back preserves in-progress draft and Escape cancels cleanly.
	mustClick(t, tt, "New Tag")
	tt.Type("InProgressDraft")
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

func TestTagCodeCacheZeroAllocOnInteractiveMutations(t *testing.T) {
	for i := range 7 {
		d := newTagDemo(i)
		before := tagCode(i, &d, "en")
		// Mutate interactive fields that do not belong to demo settings.
		d.Intercepted.Set(d.Intercepted.Peek() + 3)
		d.ShowTag2.Set(false)
		d.Checked[1].Set(!d.Checked[1].Peek())
		d.Draft.Set(fmt.Sprintf("draft-%d", i))
		d.TransferSelected.Set(append(d.TransferSelected.Peek(), "browser"))
		if allocs := testing.AllocsPerRun(50, func() { tagCode(i, &d, "en") }); allocs != 0 {
			t.Fatalf("tagCode(%d) allocated on interactive state change: %g", i, allocs)
		}
		d.Disabled.Set(true)
		after := tagCode(i, &d, "en")
		if after == before || !strings.Contains(after, ".Disabled(true)") {
			t.Fatalf("tagCode(%d) did not invalidate on Disabled setting change: %s", i, after)
		}
		if i == 2 {
			d.Spin.Set(false)
			if afterSpin := tagCode(i, &d, "en"); afterSpin == before || !strings.Contains(afterSpin, "Spin: prop.Flag(false)") {
				t.Fatalf("tagCode(2) did not invalidate on Spin setting change: %s", afterSpin)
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
			if !tt.Focused("Remove Terminal") || !strings.Contains(tagCode(6, &d, "en"), "Tone: func() tag.Tone { return tag.TagBrand }") {
				t.Fatal("changing tone lost focus or left stale code")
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
